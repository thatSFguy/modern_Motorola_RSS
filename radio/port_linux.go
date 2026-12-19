package radio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

var speeds = map[int]uint32{1200: syscall.B1200, 9600: syscall.B9600}

func (p *unixPort) SetSpeed(baud int) error {
	sp, ok := speeds[baud]
	if !ok {
		return fmt.Errorf("baud %d not supported", baud)
	}
	var t syscall.Termios
	t.Cflag = sp | syscall.CS7 | syscall.PARENB | syscall.CREAD | syscall.CLOCAL
	t.Ispeed, t.Ospeed = sp, sp
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1 // reads wait up to 100 ms
	return ioctl(p.fd, syscall.TCSETS, uintptr(unsafe.Pointer(&t)))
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

// ListPorts lists USB serial ports. It does not open them: opening a
// port can reset devices such as ESP32 boards.
func ListPorts() []PortInfo {
	var out []PortInfo
	for _, pat := range []string{"/dev/ttyUSB*", "/dev/ttyACM*"} {
		names, _ := filepath.Glob(pat)
		for _, n := range names {
			base := filepath.Base(n)
			label := ""
			for _, rel := range []string{"device/../product", "device/../../product"} {
				if b, err := os.ReadFile(filepath.Join("/sys/class/tty", base, rel)); err == nil {
					label = strings.TrimSpace(string(b))
					break
				}
			}
			out = append(out, PortInfo{n, label})
		}
	}
	return out
}
