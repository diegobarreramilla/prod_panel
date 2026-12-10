package tracker

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/diegobarreramilla/prod_panel/internal/gitlocal"
)

// Watcher follows each root with a single recursive watch. One per folder, as
// on Linux, would keep every folder open, and Windows refuses to rename or
// delete the parents of an open folder.
type Watcher struct {
	beat  BeatFunc
	roots chan []string
	files chan string
	repos map[string]string // lower-case path -> path
}

func NewWatcher(beat BeatFunc) *Watcher {
	return &Watcher{beat: beat, roots: make(chan []string, 1), files: make(chan string, 1024)}
}

// SetRoots replaces the folders being watched.
func (w *Watcher) SetRoots(r []string) {
	select {
	case <-w.roots:
	default:
	}
	w.roots <- r
}

func (w *Watcher) Run(ctx context.Context) error {
	var roots []string
	stop := func() {}
	defer func() { stop() }()
	tick := time.NewTicker(rescanEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case roots = <-w.roots:
			stop()
			w.discover(roots)
			var err error
			if stop, err = w.watch(roots); err != nil {
				return err
			}
		case <-tick.C:
			w.discover(roots)
		case f := <-w.files:
			w.handle(f)
		}
	}
}

func (w *Watcher) discover(roots []string) {
	w.repos = map[string]string{}
	for _, r := range gitlocal.Discover(roots) {
		w.repos[strings.ToLower(r)] = r
	}
}

func (w *Watcher) watch(roots []string) (stop func(), err error) {
	quit, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return func() {}, err
	}
	done := make(chan struct{})
	for _, r := range roots {
		go func() {
			if err := w.follow(r, quit); err != nil {
				log.Printf("watch %s: %v", r, err)
			}
			done <- struct{}{}
		}()
	}
	return func() {
		windows.SetEvent(quit)
		for range roots {
			<-done
		}
		windows.CloseHandle(quit)
	}, nil
}

// follow reports the changes below root until quit is signalled.
func (w *Watcher) follow(root string, quit windows.Handle) error {
	name, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return err
	}
	dir, err := windows.CreateFile(name, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(dir)
	ready, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(ready)

	words := make([]uint32, 16<<10) // 64 KiB, aligned as the API requires
	buf := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(words)*4)
	ov := &windows.Overlapped{HEvent: ready}
	for {
		if err := windows.ReadDirectoryChanges(dir, &buf[0], uint32(len(buf)), true,
			windows.FILE_NOTIFY_CHANGE_FILE_NAME|windows.FILE_NOTIFY_CHANGE_LAST_WRITE, nil, ov, 0); err != nil {
			return err
		}
		which, err := windows.WaitForMultipleObjects([]windows.Handle{quit, ready}, false, windows.INFINITE)
		var n uint32
		if err != nil || which == windows.WAIT_OBJECT_0 {
			// The buffer must not be released while the system may write to it.
			windows.CancelIoEx(dir, ov)
			windows.GetOverlappedResult(dir, ov, &n, true)
			return err
		}
		err = windows.GetOverlappedResult(dir, ov, &n, false)
		if err != nil && !errors.Is(err, windows.ERROR_NOTIFY_ENUM_DIR) {
			return err
		}
		for _, f := range changed(buf[:n]) { // none if too many changes to list
			select {
			case w.files <- filepath.Join(root, f):
			default: // a build or checkout; more will follow
			}
		}
	}
}

// changed lists the files in a chain of FILE_NOTIFY_INFORMATION.
func changed(b []byte) []string {
	var out []string
	const header = 12
	for len(b) > header {
		info := (*windows.FileNotifyInformation)(unsafe.Pointer(&b[0]))
		if header+int(info.FileNameLength) > len(b) {
			break
		}
		if info.Action != windows.FILE_ACTION_REMOVED && info.Action != windows.FILE_ACTION_RENAMED_OLD_NAME {
			out = append(out, windows.UTF16ToString(unsafe.Slice(&info.FileName, info.FileNameLength/2)))
		}
		if info.NextEntryOffset == 0 || int(info.NextEntryOffset) >= len(b) {
			break
		}
		b = b[info.NextEntryOffset:]
	}
	return out
}

func (w *Watcher) handle(file string) {
	project := ""
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if p, ok := w.repos[strings.ToLower(dir)]; ok {
			project = p
			break
		}
		if dir == filepath.Dir(dir) {
			return
		}
	}
	rel := file[len(project)+1:]
	if strings.EqualFold(rel, `.git\logs\HEAD`) {
		w.beat(project, time.Now(), true)
		return
	}
	parts := strings.Split(rel, `\`)
	for _, dir := range parts[:len(parts)-1] {
		if gitlocal.SkipDir(dir) {
			return
		}
	}
	if noise(parts[len(parts)-1]) {
		return
	}
	// A folder "changes" whenever something inside it does.
	if st, err := os.Stat(file); err == nil && !st.IsDir() {
		w.beat(project, time.Now(), false)
	}
}
