//go:build linux || darwin

package radio

import (
	"fmt"
	"syscall"
	"unsafe"
)

type unixPort struct{ fd int }

// OpenPort opens a serial device such as /dev/ttyUSB0.
func OpenPort(name string) (Port, error) {
	fd, err := syscall.Open(name, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	p := &unixPort{fd}
	if err := p.SetSpeed(slow); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	lines := uint32(syscall.TIOCM_DTR | syscall.TIOCM_RTS)
	if err := ioctl(fd, syscall.TIOCMBIS, uintptr(unsafe.Pointer(&lines))); err != nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("%s: raising DTR/RTS: %w", name, err)
	}
	return p, nil
}

func ioctl(fd int, req, arg uintptr) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, arg); e != 0 {
		return e
	}
	return nil
}

// SetSpeed sets the port to baud, 7 data bits, even parity, as the
// radio talks; reads wait up to 100 ms. setTermios is per system.
func (p *unixPort) SetSpeed(baud int) error {
	if baud != 1200 && baud != 9600 {
		return fmt.Errorf("baud %d not supported", baud)
	}
	return setTermios(p.fd, baud)
}

func (p *unixPort) Write(b []byte) (int, error) { return syscall.Write(p.fd, b) }

func (p *unixPort) Read(b []byte) (int, error) {
	n, err := syscall.Read(p.fd, b)
	if err == syscall.EINTR || err == syscall.EAGAIN {
		return 0, nil
	}
	return max(n, 0), err
}

func (p *unixPort) Close() error { return syscall.Close(p.fd) }

// PortInfo names a serial port and, when the system says, what it is.
type PortInfo struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}
