// Command prodpanel is the background service and its command line.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/diegobarreramilla/prod_panel/internal/app"
	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/ipc"
	"github.com/diegobarreramilla/prod_panel/internal/version"
)

const usage = `Uso: prodpanel <orden>

  daemon          Ejecuta el servicio en primer plano
  login           Conecta GitHub con el navegador (--private: también repos
                  privados; --token: pega un token en su lugar)
  logout          Borra el token
  status [--json] Muestra los datos actuales
  set <clave> <v> Cambia una opción, p. ej. set panel.theme nord
  refresh         Consulta GitHub ahora
  task [orden]    Tareas: ls, add, done, undo, rm (prodpanel task help)
  demo            Imprime datos de ejemplo en JSON
  version         Muestra la versión
`

func main() {
	log.SetFlags(0)
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "daemon":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if len(os.Args) > 2 && os.Args[2] == "--with-parent" {
			// The panel started us and holds our input open: end when it does.
			go func() {
				io.Copy(io.Discard, os.Stdin)
				stop()
			}()
		}
		err = app.Run(ctx)
	case "login":
		err = login(os.Args[2:])
		if slices.Contains(os.Args[2:], "--pause") {
			// In a window of its own, which closes when we end.
			if err != nil {
				fmt.Printf("prodpanel: %v\n", err)
			}
			fmt.Print("Pulsa Intro para cerrar.")
			bufio.NewReader(os.Stdin).ReadString('\n')
		}
	case "version", "--version":
		fmt.Println("ProdPanel", version.Version)
	case "logout":
		if err = github.DeleteToken(); err == nil {
			ipc.Send(ipc.SocketPath(), "reload-token")
			fmt.Println("Desconectado de este equipo. Para revocar el acceso: https://github.com/settings/applications")
		}
	case "status":
		err = status(len(os.Args) > 2 && os.Args[2] == "--json")
	case "refresh":
		if ipc.Send(ipc.SocketPath(), "refresh") != nil {
			err = errNotRunning
		}
	case "set":
		if len(os.Args) != 4 {
			fmt.Fprint(os.Stderr, usage)
			os.Exit(2)
		}
		err = set(os.Args[2], os.Args[3])
	case "task", "tasks":
		err = task(os.Args[2:])
	case "demo":
		err = json.NewEncoder(os.Stdout).Encode(app.Demo(time.Now()))
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if errors.Is(err, ipc.ErrRunning) {
		log.Printf("prodpanel: %v", err)
		os.Exit(3) // the panel then leaves the running one alone
	}
	if err != nil {
		log.Fatalf("prodpanel: %v", err)
	}
}

var errNotRunning = func() error {
	if runtime.GOOS == "windows" {
		return errors.New("el servicio no está en marcha: abre ProdPanel desde el menú Inicio")
	}
	return errors.New("el servicio no está en marcha (systemctl --user start prodpanel)")
}()

// login connects GitHub. In a terminal, through the browser: GitHub shows the
// code typed there and hands this program a token. With --token, or a token
// piped in, it keeps one created by hand.
func login(args []string) error {
	fd := int(os.Stdin.Fd())
	if !slices.Contains(args, "--token") && term.IsTerminal(fd) {
		return deviceLogin(slices.Contains(args, "--private"))
	}
	var tok string
	if term.IsTerminal(fd) {
		fmt.Println("Crea un token (classic) en https://github.com/settings/tokens/new")
		fmt.Println("  · read:user  para actividad pública")
		fmt.Println("  · repo       solo si quieres ver también repos privados (incluye escritura)")
		fmt.Print("Token: ")
		b, err := term.ReadPassword(fd)
		fmt.Println()
		if err != nil {
			return err
		}
		tok = string(b)
	} else {
		tok, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
	if tok = strings.TrimSpace(tok); tok == "" {
		return errors.New("token vacío")
	}
	d, err := github.Fetch(context.Background(), github.Endpoint, tok, time.Now())
	if err != nil {
		return err
	}
	return saveLogin(tok, d.Login)
}

func saveLogin(tok, user string) error {
	if err := github.SaveToken(tok); err != nil {
		return fmt.Errorf("no se pudo guardar en el llavero: %w", err)
	}
	ipc.Send(ipc.SocketPath(), "reload-token") // fine if the daemon is stopped
	fmt.Printf("Conectado como %s\n", user)
	return nil
}

func deviceLogin(private bool) error {
	if dir, err := config.Dir(); err == nil {
		if c, err := config.Load(filepath.Join(dir, "config.toml")); err == nil {
			private = private || c.GitHub.Private
		}
	}
	scope := github.ScopePublic
	if private {
		scope = github.ScopePrivate
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dc, err := github.StartLogin(ctx, github.GitHubDevice, scope, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Abre %s y escribe este código:\n\n    %s\n\n", dc.URL, dc.UserCode)
	openURL(dc.URL)
	fmt.Println("Esperando a que lo autorices en GitHub… (Ctrl+C para cancelar)")
	tok, err := github.FinishLogin(ctx, github.GitHubDevice, dc)
	switch {
	case errors.Is(err, github.ErrDenied):
		return errors.New("no se autorizó en GitHub")
	case errors.Is(err, github.ErrExpired):
		return errors.New("el código caducó; vuelve a ejecutar prodpanel login")
	case err != nil:
		return err
	}
	d, err := github.Fetch(ctx, github.Endpoint, tok, time.Now())
	if err != nil {
		return err
	}
	return saveLogin(tok, d.Login)
}

// openURL tries the browser; the address is printed anyway.
func openURL(u string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		exec.Command("open", u).Start()
	default:
		exec.Command("xdg-open", u).Start()
	}
}

// set accepts JSON (4, true, ["a"]) or, failing that, plain text.
func set(key, value string) error {
	dir, err := config.Dir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "config.toml")
	if _, err := config.Load(path); err != nil {
		return err
	}
	if err = config.Set(path, key, []byte(value)); errors.Is(err, config.ErrType) {
		quoted, _ := json.Marshal(value)
		if config.Set(path, key, quoted) == nil {
			return nil
		}
	}
	return err
}

func status(raw bool) error {
	b, err := ipc.Snapshot(ipc.SocketPath())
	if err != nil {
		return errNotRunning
	}
	if raw {
		os.Stdout.Write(b)
		return nil
	}
	var s app.Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	fmt.Printf("Hoy       %s de %s\n", hm(s.Focus.Today), hm(s.Focus.Goal))
	if s.Focus.Project != "" {
		fmt.Printf("Ahora     %s\n", s.Focus.Project)
	}
	fmt.Printf("Commits   %d hoy\n", s.CommitsToday)
	if g := s.GitHub.Data; g != nil {
		fmt.Printf("PR        %d aceptados (30 días), %d abiertos, %d por revisar\n", g.Merged, g.Open, g.Review)
	}
	fmt.Printf("GitHub    %s %s\n", s.GitHub.Status, strings.TrimSpace(s.GitHub.ErrorCode+" "+s.GitHub.Error))
	if s.ConfigError != "" {
		fmt.Printf("Config    %s\n", s.ConfigError)
	}
	return nil
}

func hm(sec int) string { return fmt.Sprintf("%dh %02dm", sec/3600, sec%3600/60) }
