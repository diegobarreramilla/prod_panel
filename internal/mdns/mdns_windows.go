package mdns

import (
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// On Windows 10 1903 and later, through the system's own DNS-SD service
// (dnsapi.dll), which answers for the PC on port 5353.
var (
	dnsapi                   = windows.NewLazySystemDLL("dnsapi.dll")
	procDnsServiceConstruct  = dnsapi.NewProc("DnsServiceConstructInstance")
	procDnsServiceRegister   = dnsapi.NewProc("DnsServiceRegister")
	procDnsServiceDeRegister = dnsapi.NewProc("DnsServiceDeRegister")
	registerDone             = syscall.NewCallback(func(status uint32, ctx, instance uintptr) uintptr { return 0 })
)

const (
	dnsQueryRequestVersion1 = 1
	dnsRequestPending       = 9506
)

// DNS_SERVICE_REGISTER_REQUEST
type registerRequest struct {
	Version        uint32
	InterfaceIndex uint32
	Instance       uintptr
	Callback       uintptr
	Context        uintptr
	Credentials    uintptr
	UnicastEnabled int32
}

// DNS_SERVICE_CANCEL
type cancel struct{ reserved uintptr }

type winEntry struct {
	req    registerRequest
	cancel cancel
	keys   []*uint16 // kept alive while Windows may read them
	values []*uint16
}

func announce(name string, port int, txt []string) (io.Closer, error) {
	if err := procDnsServiceRegister.Find(); err != nil {
		return nil, errors.New("mdns: this Windows has no DNS-SD service")
	}
	host, err := os.Hostname()
	if err != nil {
		return nil, err
	}
	e := &winEntry{}
	for _, t := range txt {
		k, v, _ := strings.Cut(t, "=")
		e.keys = append(e.keys, windows.StringToUTF16Ptr(k))
		e.values = append(e.values, windows.StringToUTF16Ptr(v))
	}
	instance, _, _ := procDnsServiceConstruct.Call(
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name+"."+Service+".local"))),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(host+".local"))),
		0, 0, // addresses: the PC's own
		uintptr(port), 0, 0,
		uintptr(len(e.keys)), uintptr(unsafe.Pointer(&e.keys[0])), uintptr(unsafe.Pointer(&e.values[0])))
	if instance == 0 {
		return nil, errors.New("mdns: DnsServiceConstructInstance failed")
	}
	e.req = registerRequest{Version: dnsQueryRequestVersion1, Instance: instance, Callback: registerDone}
	if r, _, _ := procDnsServiceRegister.Call(uintptr(unsafe.Pointer(&e.req)), uintptr(unsafe.Pointer(&e.cancel))); r != dnsRequestPending {
		return nil, syscall.Errno(r)
	}
	return e, nil
}

// Close withdraws the announcement. The instance is left to the process:
// freeing it while the withdrawal is pending would be unsafe, and it is a
// few bytes once per unpairing.
func (e *winEntry) Close() error {
	if r, _, _ := procDnsServiceDeRegister.Call(uintptr(unsafe.Pointer(&e.req)), 0); r != dnsRequestPending && r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
