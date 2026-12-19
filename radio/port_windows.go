package radio

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procSetCommState   = kernel32.NewProc("SetCommState")
	procSetCommTimeout = kernel32.NewProc("SetCommTimeouts")
	procEscapeComm     = kernel32.NewProc("EscapeCommFunction")
	procPurgeComm      = kernel32.NewProc("PurgeComm")
)

// dcb is Windows' DCB structure.
type dcb struct {
	DCBlength  uint32
	BaudRate   uint32
	Flags      uint32
	wReserved  uint16
	XonLim     uint16
	XoffLim    uint16
	ByteSize   byte
	Parity     byte
	StopBits   byte
	XonChar    byte
	XoffChar   byte
	ErrorChar  byte
	EofChar    byte
	EvtChar    byte
	wReserved1 uint16
}

type commTimeouts struct {
	ReadIntervalTimeout, ReadTotalTimeoutMultiplier, ReadTotalTimeoutConstant uint32
	WriteTotalTimeoutMultiplier, WriteTotalTimeoutConstant                    uint32
}

type winPort struct{ h syscall.Handle }

// OpenPort opens a COM port such as COM27.
func OpenPort(name string) (Port, error) {
	if !strings.HasPrefix(name, `\\.\`) {
		name = `\\.\` + name
	}
	p16, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(p16, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &winPort{h}
	// Reads return what has arrived within 100 ms.
	to := commTimeouts{ReadIntervalTimeout: 20, ReadTotalTimeoutConstant: 100, WriteTotalTimeoutConstant: 2000}
	if r, _, e := procSetCommTimeout.Call(uintptr(h), uintptr(unsafe.Pointer(&to))); r == 0 {
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("%s: SetCommTimeouts: %w", name, e)
	}
	if err := p.SetSpeed(slow); err != nil {
		syscall.CloseHandle(h)
		return nil, err
	}
	return p, nil
}

func (p *winPort) SetSpeed(baud int) error {
	d := dcb{BaudRate: uint32(baud), ByteSize: 7, Parity: 2 /* EVEN */, StopBits: 0 /* 1 */}
	d.DCBlength = uint32(unsafe.Sizeof(d))
	// fBinary, fParity, DTR_CONTROL_ENABLE (bits 4-5 = 1), RTS_CONTROL_ENABLE (bits 12-13 = 1)
	d.Flags = 1 | 1<<1 | 1<<4 | 1<<12
	if r, _, e := procSetCommState.Call(uintptr(p.h), uintptr(unsafe.Pointer(&d))); r == 0 {
		return fmt.Errorf("SetCommState %d baud: %w", baud, e)
	}
	const setRTS, setDTR = 3, 5
	procEscapeComm.Call(uintptr(p.h), setDTR)
	procEscapeComm.Call(uintptr(p.h), setRTS)
	return nil
}

func (p *winPort) Write(b []byte) (int, error) {
	var n uint32
	err := syscall.WriteFile(p.h, b, &n, nil)
	return int(n), err
}

func (p *winPort) Read(b []byte) (int, error) {
	var n uint32
	err := syscall.ReadFile(p.h, b, &n, nil)
	return int(n), err
}

func (p *winPort) Close() error {
	const purgeAll = 0xf
	procPurgeComm.Call(uintptr(p.h), purgeAll)
	return syscall.CloseHandle(p.h)
}
