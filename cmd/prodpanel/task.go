package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/app"
	"github.com/diegobarreramilla/prod_panel/internal/ipc"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
)

const taskUsage = `Uso: prodpanel task [orden]

  (nada), ls                Lista las tareas
  add <texto> [opciones]    Añade una tarea
      -p alta|media|baja    Prioridad
      -d hoy|mañana|AAAA-MM-DD
                            Fecha límite
      -t HH:MM              Hora límite (con -d; sin ella, hoy)
  done <id>                 La marca como hecha
  undo <id>                 La vuelve a dejar pendiente
  rm <id>                   La borra
`

var priorities = map[string]int{"": 0, "ninguna": 0, "none": 0, "0": 0,
	"baja": 1, "low": 1, "1": 1, "media": 2, "medium": 2, "2": 2, "alta": 3, "high": 3, "3": 3}

func task(args []string) error {
	verb := "ls"
	if len(args) > 0 {
		verb, args = args[0], args[1:]
	}
	switch verb {
	case "ls", "list":
		return listTasks()
	case "add":
		t, err := parseTask(args, time.Now())
		if err != nil {
			return err
		}
		b, _ := json.Marshal(t)
		return sendTask("add " + string(b))
	case "done", "undo", "rm", "delete":
		if len(args) != 1 {
			break
		}
		id, err := strconv.ParseInt(strings.TrimPrefix(args[0], "#"), 10, 64)
		if err != nil {
			return fmt.Errorf("id no válido: %s", args[0])
		}
		if verb == "rm" {
			verb = "delete"
		}
		return sendTask(fmt.Sprintf("%s %d", verb, id))
	case "help", "-h", "--help":
		fmt.Print(taskUsage)
		return nil
	}
	fmt.Fprint(os.Stderr, taskUsage)
	os.Exit(2)
	return nil
}

func sendTask(cmd string) error {
	if ipc.Send(ipc.SocketPath(), "task "+cmd) != nil {
		return errNotRunning
	}
	return nil
}

// parseTask reads "add" arguments: words are the text, flags the rest.
func parseTask(args []string, now time.Time) (store.Task, error) {
	var t store.Task
	var words []string
	var day, hour string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a != "-p" && a != "-d" && a != "-t" {
			words = append(words, a)
			continue
		}
		if i+1 == len(args) {
			return t, fmt.Errorf("falta el valor de %s", a)
		}
		i++
		switch v := strings.ToLower(args[i]); a {
		case "-p":
			p, ok := priorities[v]
			if !ok {
				return t, fmt.Errorf("prioridad no válida: %s (alta, media o baja)", args[i])
			}
			t.Priority = p
		case "-d":
			day = v
		case "-t":
			hour = v
		}
	}
	t.Text = strings.Join(words, " ")
	switch day {
	case "hoy", "today":
		day = now.Format(time.DateOnly)
	case "mañana", "manana", "tomorrow":
		day = now.AddDate(0, 0, 1).Format(time.DateOnly)
	case "":
		if hour != "" {
			day = now.Format(time.DateOnly)
		}
	}
	if _, err := time.Parse(time.DateOnly, day); day != "" && err != nil {
		return t, fmt.Errorf("fecha no válida: %s (hoy, mañana o AAAA-MM-DD)", day)
	}
	if hour != "" {
		h, err := time.Parse("15:04", hour)
		if err != nil {
			return t, fmt.Errorf("hora no válida: %s (HH:MM)", hour)
		}
		day += "T" + h.Format("15:04")
	}
	t.Due = day
	if strings.TrimSpace(t.Text) == "" {
		return t, errors.New("escribe el texto de la tarea")
	}
	return t, tasks.Clean(&t)
}

func listTasks() error {
	b, err := ipc.Snapshot(ipc.SocketPath())
	if err != nil {
		return errNotRunning
	}
	var s app.Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if len(s.Tasks) == 0 {
		fmt.Println("No hay tareas. Añade una: prodpanel task add \"texto\" -p alta -d mañana")
		return nil
	}
	marks := []string{" ", "!", "!!", "!!!"}
	for _, t := range s.Tasks {
		box := "[ ]"
		if t.Done != 0 {
			box = "[x]"
		}
		due := strings.Replace(t.Due, "T", " ", 1)
		fmt.Printf("%4d  %s %-3s  %-16s  %s\n", t.ID, box, marks[t.Priority], due, t.Text)
	}
	return nil
}
