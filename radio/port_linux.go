package radio

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func setTermios(fd, baud int) error {
	sp := uint32(syscall.B1200)
	if baud == 9600 {
		sp = syscall.B9600
	}
	var t syscall.Termios
	t.Cflag = sp | syscall.CS7 | syscall.PARENB | syscall.CREAD | syscall.CLOCAL
	t.Ispeed, t.Ospeed = sp, sp
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1
	return ioctl(fd, syscall.TCSETS, uintptr(unsafe.Pointer(&t)))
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
