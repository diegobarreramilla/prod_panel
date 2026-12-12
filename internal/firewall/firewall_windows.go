package firewall

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Check looks at the inbound rules on this program. The port does not
// matter: the rule ProdPanel adds is for the program.
func Check(port int) (State, error) {
	exe, err := os.Executable()
	if err != nil {
		return State{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := powershell(ctx, winCheckScript(exe)).Output()
	if err != nil {
		return State{}, err
	}
	return parseWinCheck(string(out))
}

// Allow opens the port to local networks as administrator; UAC asks first.
func Allow(ctx context.Context, port int) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	err = powershell(ctx, winElevateScript(winAllowScript(exe, port))).Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == winCancelled {
		return ErrCancelled
	}
	return err
}

// Command: on Windows, the UAC prompt is the way; there is nothing better
// to type.
func Command(State, int) string { return "" }

func powershell(ctx context.Context, script string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", psEncode(script))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd
}
