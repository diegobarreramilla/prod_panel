// Command prodcore builds the phone's core as a C shared library:
//
//	go build -buildmode=c-shared -o libprodcore.so ./cmd/prodcore
//
// The app sends command lines and receives snapshots, as prodpanel-ui does
// with the daemon (see internal/mobile). Strings are UTF-8 and NUL-ended; the
// library copies what it is given and owns what it passes to the callback,
// which must copy it before returning.
package main

/*
#include <stdlib.h>

// The app's callback: one snapshot, as JSON, and the app's own pointer.
typedef void (*pp_emit_fn)(const char *json, void *ctx);

static void pp_call(pp_emit_fn fn, const char *json, void *ctx) { fn(json, ctx); }
*/
import "C"

import (
	"sync"
	"unsafe"

	"github.com/diegobarreramilla/prod_panel/internal/mobile"
)

var (
	mu   sync.Mutex
	core *mobile.Core
)

// pp_start opens the data in dir and starts the core, which calls emit with
// every snapshot from its own thread. It returns NULL, or an error the
// caller frees with pp_free. Only one core runs at a time.
//
//export pp_start
func pp_start(dir, name *C.char, emit C.pp_emit_fn, ctx unsafe.Pointer) *C.char {
	mu.Lock()
	defer mu.Unlock()
	if core != nil {
		return C.CString("already started")
	}
	k, err := mobile.Start(C.GoString(dir), C.GoString(name), func(b []byte) {
		s := C.CString(string(b))
		defer C.free(unsafe.Pointer(s))
		C.pp_call(emit, s, ctx)
	})
	if err != nil {
		return C.CString(err.Error())
	}
	core = k
	return nil
}

// pp_send queues a command line; see mobile.Core.Send.
//
//export pp_send
func pp_send(line *C.char) {
	mu.Lock()
	k := core
	mu.Unlock()
	if k != nil {
		k.Send(C.GoString(line))
	}
}

// pp_stop ends the core; after it returns, emit is no longer called.
//
//export pp_stop
func pp_stop() {
	mu.Lock()
	defer mu.Unlock()
	if core != nil {
		core.Stop()
		core = nil
	}
}

// pp_free frees a string returned by the library.
//
//export pp_free
func pp_free(s *C.char) { C.free(unsafe.Pointer(s)) }

func main() {}
