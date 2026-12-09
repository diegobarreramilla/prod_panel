package ipc

import (
	"net"
	"os"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

// SocketPath must match socketPath() in the UI. Pipe names are shared by every
// user of the machine, hence the user name.
func SocketPath() string { return `\\.\pipe\prodpanel-` + os.Getenv("USERNAME") }

func listen(path string) (net.Listener, error) {
	if c, err := dial(path, time.Second); err == nil {
		c.Close()
		return nil, ErrRunning
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	// Only this user may connect. Fails if the pipe already exists.
	return winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: "D:P(A;;GA;;;" + user.User.Sid.String() + ")"})
}

func dial(path string, timeout time.Duration) (net.Conn, error) {
	return winio.DialPipe(path, &timeout)
}
