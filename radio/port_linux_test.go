package radio

import (
	"bytes"
	"fmt"
	"path/filepath"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// pty opens a pseudo-terminal: a port the test holds both ends of. It
// has no modem lines, so OpenPort refuses it; the port is made directly.
func pty(t *testing.T) (master int, port *unixPort, name string) {
	t.Helper()
	m, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Skipf("no pseudo-terminals here: %v", err)
	}
	t.Cleanup(func() { syscall.Close(m) })
	var n, unlock uint32
	if err := ioctl(m, syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); err != nil {
		t.Fatal(err)
	}
	if err := ioctl(m, syscall.TIOCGPTN, uintptr(unsafe.Pointer(&n))); err != nil {
		t.Fatal(err)
	}
	name = fmt.Sprintf("/dev/pts/%d", n)
	fd, err := syscall.Open(name, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	return m, &unixPort{fd}, name
}

func TestPort(t *testing.T) {
	m, p, name := pty(t)
	for _, baud := range []int{1200, 9600} {
		if err := p.SetSpeed(baud); err != nil {
			t.Fatal(err)
		}
		var s syscall.Termios
		if err := ioctl(p.fd, syscall.TCGETS, uintptr(unsafe.Pointer(&s))); err != nil {
			t.Fatal(err)
		}
		want := map[int]uint32{1200: syscall.B1200, 9600: syscall.B9600}[baud]
		// A pseudo-terminal keeps 8 bits whatever it is asked, so CS7 and
		// PARENB are not looked at. Raw: no echo, no line at a time, no
		// changed line ends. 0x100f is CBAUD.
		if s.Cflag&0x100f != want || s.Lflag != 0 || s.Iflag != 0 || s.Oflag != 0 || s.Cc[syscall.VMIN] != 0 || s.Cc[syscall.VTIME] != 1 {
			t.Errorf("%d baud: %+v", baud, s)
		}
	}
	if err := p.SetSpeed(4800); err == nil {
		t.Error("4800 baud accepted")
	}

	// Bytes pass both ways unchanged, line ends and control bytes too.
	msg := []byte{0x04, '0', '?', 0x0d, 0x0a, 0x03, 0x1c, 0x7f}
	got := make([]byte, 100)
	if n, err := p.Write(msg); n != len(msg) || err != nil {
		t.Fatal(n, err)
	}
	if n, err := syscall.Read(m, got); err != nil || !bytes.Equal(got[:n], msg) {
		t.Errorf("sent %x, arrived %x %v", msg, got[:n], err)
	}
	syscall.Write(m, msg)
	if n, err := p.Read(got); err != nil || !bytes.Equal(got[:n], msg) {
		t.Errorf("read %x %v, want %x", got[:n], err, msg)
	}

	// A silent line is no bytes and no error, after about 100 ms.
	start := time.Now()
	if n, err := p.Read(got); n != 0 || err != nil || time.Since(start) < 50*time.Millisecond || time.Since(start) > 5*time.Second {
		t.Errorf("silence: %d bytes, %v, after %v", n, err, time.Since(start))
	}
	if err := p.Close(); err != nil {
		t.Error(err)
	}
	if _, err := p.Read(got); err == nil {
		t.Error("a closed port was read")
	}

	if q, err := OpenPort(name); err == nil {
		q.Close()
		t.Error("a port without DTR and RTS was opened: the cable is powered by them")
	}
	for _, n := range []string{filepath.Join(t.TempDir(), "none"), "/dev/null"} {
		if q, err := OpenPort(n); err == nil {
			q.Close()
			t.Errorf("%s opened as a port", n)
		}
	}
}

// TestReadOverPort reads a simulated radio through a real serial port of
// the system's.
func TestReadOverPort(t *testing.T) {
	m, p, _ := pty(t)
	var cp [CodeplugSize]byte
	for i := range cp {
		cp[i] = byte(i * 7)
	}
	sim := NewSim(cp)
	sim.AnySpeed = true // the port's speed does not reach the other end
	go func() {
		in, out := make([]byte, 256), make([]byte, 1024)
		for {
			n, err := syscall.Read(m, in)
			if err != nil {
				return // the port was closed
			}
			sim.Write(in[:n])
			for {
				k, _ := sim.Read(out)
				if k == 0 {
					break
				}
				syscall.Write(m, out[:k])
			}
		}
	}()
	defer p.Close()
	img, err := ReadCodeplug(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if img.Codeplug != cp {
		t.Error("the codeplug read is not the radio's")
	}
}
