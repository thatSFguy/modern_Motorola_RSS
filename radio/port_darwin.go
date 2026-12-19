package radio

import (
	"path/filepath"
	"syscall"
	"unsafe"
)

// setTermios: on macOS the speed fields hold the baud rate itself.
func setTermios(fd, baud int) error {
	var t syscall.Termios
	t.Cflag = syscall.CS7 | syscall.PARENB | syscall.CREAD | syscall.CLOCAL
	t.Ispeed, t.Ospeed = uint64(baud), uint64(baud)
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1
	return ioctl(fd, syscall.TIOCSETA, uintptr(unsafe.Pointer(&t)))
}

// ListPorts lists USB serial ports. macOS names each twice, tty.* and
// cu.*; cu.* opens without waiting for carrier detect, so those are
// listed. It does not open them.
func ListPorts() []PortInfo {
	var out []PortInfo
	for _, pat := range []string{"/dev/cu.usbserial*", "/dev/cu.usbmodem*", "/dev/cu.PL2303*", "/dev/cu.SLAB*", "/dev/cu.wchusbserial*"} {
		names, _ := filepath.Glob(pat)
		for _, n := range names {
			out = append(out, PortInfo{n, ""})
		}
	}
	return out
}
