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

// PortInfo names a serial port and, when the system says, what it is.
type PortInfo struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

var procRegEnumValue = syscall.NewLazyDLL("advapi32.dll").NewProc("RegEnumValueW")

// ListPorts lists COM ports from HKLM\HARDWARE\DEVICEMAP\SERIALCOMM,
// where Windows records the ports present now. It does not open them:
// opening a port can reset devices such as ESP32 boards.
func ListPorts() []PortInfo {
	var h syscall.Handle
	key, _ := syscall.UTF16PtrFromString(`HARDWARE\DEVICEMAP\SERIALCOMM`)
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, key, 0, syscall.KEY_READ, &h) != nil {
		return nil
	}
	defer syscall.RegCloseKey(h)
	var out []PortInfo
	for i := 0; ; i++ {
		name := make([]uint16, 256)
		data := make([]uint16, 64)
		nameLen, dataLen := uint32(len(name)), uint32(2*len(data))
		var typ uint32
		r, _, _ := procRegEnumValue.Call(uintptr(h), uintptr(i), uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&nameLen)),
			0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&dataLen)))
		if r != 0 {
			break // ERROR_NO_MORE_ITEMS, or anything else
		}
		// The value name is the driver's device, e.g. \Device\ProlificSerial0.
		out = append(out, PortInfo{syscall.UTF16ToString(data), syscall.UTF16ToString(name[:nameLen])})
	}
	return out
}
