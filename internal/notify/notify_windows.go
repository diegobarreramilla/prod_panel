package notify

import (
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unicode/utf16"
)

// AppID must match the AppUserModelID of the Start menu shortcut that the
// installer creates; Windows drops toasts from unknown apps.
const AppID = "ProdPanel"

// Toasts through Windows PowerShell, which reaches WinRT without CGO. Buttons
// come later: they need an activation handler.
type toaster struct{}

func newPlatform(func(key, action string)) (Notifier, error) { return toaster{}, nil }

func (toaster) Send(n Notice) error {
	esc := func(s string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	launch := ""
	if safeURL(n.URL) {
		launch = fmt.Sprintf(` activationType="protocol" launch="%s"`, esc(n.URL))
	}
	doc := fmt.Sprintf(`<toast%s><visual><binding template="ToastGeneric"><text>%s</text><text>%s</text></binding></visual></toast>`,
		launch, esc(n.Title), esc(n.Body))
	script := `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] > $null
$x = New-Object Windows.Data.Xml.Dom.XmlDocument
$x.LoadXml('` + strings.ReplaceAll(doc, "'", "''") + `')
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('` + AppID + `').Show([Windows.UI.Notifications.ToastNotification]::new($x))`
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func (toaster) Close() error { return nil }
