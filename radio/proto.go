// Package radio reads a Radius M1225 over its programming cable, as RSS
// 3.2 does. It only reads: there is no write here yet. See
// docs/PROTOCOL.md for the frames, taken from a capture of RSS reading a
// radio.
package radio

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Port is a serial port the radio is on.
type Port interface {
	// SetSpeed sets the baud rate; the format is always 7 data bits,
	// even parity, 1 stop bit, with DTR and RTS on.
	SetSpeed(baud int) error
	Write(b []byte) (int, error)
	// Read returns what has arrived, waiting at most about 100 ms;
	// it returns 0, nil when nothing came.
	Read(b []byte) (int, error)
	Close() error
}

const (
	lead  = 0x04 // starts every frame the computer sends
	reply = 0x1c // starts every frame the radio sends

	cmdHello = 0x21 // start a session; answered with ack
	cmdBye   = 0x23 // end it; answered with ack, then a 0x00
	cmdSpeed = 0x2e // data 0x19 moves the link to 9600 baud
	cmdRead  = 0x79 // read n-1 bytes at an address
	ack      = 0x24
	readData = 0x38

	slow = 1200
	fast = 9600

	// The codeplug as RSS archives it: 640 bytes at 0x2D80.
	CodeplugAddr = 0x2d80
	CodeplugSize = 0x280
	chunk        = 48
)

// The radio sends hex digits A–F as : ; < = > ?, i.e. '0'+n.
var enc = strings.NewReplacer("A", ":", "B", ";", "C", "<", "D", "=", "E", ">", "F", "?")

// frame builds [00 cmd n addrH addrL payload... check] as digits after
// the lead byte. The check makes the bytes sum to zero.
func frame(cmd, n byte, addr uint16, payload []byte) []byte {
	b := append([]byte{0, cmd, n, byte(addr >> 8), byte(addr)}, payload...)
	var s byte
	for _, c := range b {
		s += c
	}
	b = append(b, -s)
	return append([]byte{lead}, enc.Replace(fmt.Sprintf("%X", b))...)
}

// parse decodes a reply frame (without its lead byte) and checks its sum.
func parse(digits []byte) ([]byte, error) {
	if len(digits)%2 != 0 || len(digits) < 12 {
		return nil, fmt.Errorf("reply %q: bad length", digits)
	}
	out := make([]byte, len(digits)/2)
	var s byte
	for i := range out {
		hi, lo := digits[2*i]-'0', digits[2*i+1]-'0'
		if hi > 15 || lo > 15 {
			return nil, fmt.Errorf("reply %q: not digits", digits)
		}
		out[i] = hi<<4 | lo
		s += out[i]
	}
	if s != 0 {
		return nil, fmt.Errorf("reply %q: checksum", digits)
	}
	return out, nil
}

// Conn is a session with a radio.
type Conn struct {
	p     Port
	speed int
	// Log, if set, gets every frame sent and received.
	Log func(dir string, b []byte)
	// Paced sends one byte at a time and waits for its echo, as RSS
	// does. Writes use it.
	Paced bool
}

var ErrNoAnswer = errors.New("no answer from the radio: check the cable, that the radio is on, and the port")

// exchange sends one frame and returns the radio's reply. The cable
// echoes every byte sent, so the echo is read and checked first.
func (c *Conn) exchange(cmd, n byte, addr uint16, payload []byte, want int) ([]byte, error) {
	f := frame(cmd, n, addr, payload)
	if c.Log != nil {
		c.Log("TX", f)
	}
	// Echo, then the reply: lead byte plus 2 digits per byte.
	need := len(f) + 1 + 2*want
	buf := make([]byte, 0, need)
	tmp := make([]byte, 256)
	if c.Paced {
		for i := range f {
			if _, err := c.p.Write(f[i : i+1]); err != nil {
				return nil, err
			}
			end := time.Now().Add(300 * time.Millisecond)
			for len(buf) <= i && time.Now().Before(end) {
				// Ask for just the bytes due: on Windows a larger read
				// waits out the 20 ms gap timer after every echo.
				k, err := c.p.Read(tmp[:i+1-len(buf)])
				if err != nil {
					return nil, err
				}
				buf = append(buf, tmp[:k]...)
			}
			if len(buf) <= i || buf[i] != f[i] {
				return nil, fmt.Errorf("echo %q does not match what was sent", buf)
			}
		}
	} else if _, err := c.p.Write(f); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(time.Duration(need)*10*time.Millisecond + 1500*time.Millisecond)
	for len(buf) < need && time.Now().Before(deadline) {
		k, err := c.p.Read(tmp[:min(len(tmp), need-len(buf))])
		if err != nil {
			return nil, err
		}
		buf = append(buf, tmp[:k]...)
	}
	if !bytes.HasPrefix(buf, f) {
		if len(buf) == 0 {
			return nil, errors.New("no echo: the cable is not answering (port, adapter, or cable power)")
		}
		return nil, fmt.Errorf("echo %q does not match what was sent", buf[:min(len(buf), len(f))])
	}
	r := buf[len(f):]
	if c.Log != nil {
		c.Log("RX", r)
	}
	if len(r) == 0 {
		return nil, ErrNoAnswer
	}
	if r[0] != reply || len(r) < need-len(f) {
		return nil, fmt.Errorf("reply %q: short or malformed", r)
	}
	return parse(r[1 : 1+2*want])
}

// call is exchange with up to three tries.
func (c *Conn) call(cmd, n byte, addr uint16, payload []byte, want int) ([]byte, error) {
	var err error
	for try := 0; try < 3; try++ {
		var r []byte
		if r, err = c.exchange(cmd, n, addr, payload, want); err == nil {
			return r, nil
		}
		time.Sleep(200 * time.Millisecond)
		drain(c.p)
	}
	return nil, err
}

func drain(p Port) {
	tmp := make([]byte, 256)
	for {
		if k, _ := p.Read(tmp); k == 0 {
			return
		}
	}
}

func (c *Conn) setSpeed(baud int) error {
	if err := c.p.SetSpeed(baud); err != nil {
		return err
	}
	c.speed = baud
	time.Sleep(50 * time.Millisecond)
	drain(c.p)
	return nil
}

// Open starts a session: hello at 1200 baud, then the switch to 9600.
func Open(p Port) (*Conn, error) {
	c := &Conn{p: p}
	if err := c.setSpeed(slow); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Conn) start() error {
	r, err := c.call(cmdHello, 0, 0, nil, 6)
	if err != nil {
		return fmt.Errorf("hello: %w", err)
	}
	if r[1] != ack {
		return fmt.Errorf("hello: radio answered %#02x", r[1])
	}
	return nil
}

func (c *Conn) goFast() error {
	r, err := c.call(cmdSpeed, 2, 0, []byte{0, 0x19}, 6)
	if err != nil {
		return fmt.Errorf("speed change: %w", err)
	}
	if r[1] != ack {
		return fmt.Errorf("speed change: radio answered %#02x", r[1])
	}
	return c.setSpeed(fast)
}

// read reads n bytes (at most 48) at addr.
func (c *Conn) read(addr uint16, n int) ([]byte, error) {
	r, err := c.call(cmdRead, byte(n+1), addr, nil, 6+n+1)
	if err != nil {
		return nil, fmt.Errorf("read %#04x: %w", addr, err)
	}
	if r[1] != readData || int(r[2]) != n+1 || uint16(r[3])<<8|uint16(r[4]) != addr {
		return nil, fmt.Errorf("read %#04x: reply % x is for something else", addr, r[:5])
	}
	return r[6 : 6+n], nil
}

// Close ends the session; the radio goes back to 1200 baud and normal use.
func (c *Conn) Close() error {
	_, err := c.call(cmdBye, 0, 0, nil, 6)
	drain(c.p)
	c.p.SetSpeed(slow)
	return err
}

// Image is what a read returns.
type Image struct {
	Codeplug [CodeplugSize]byte
	Kind     byte // codeplug byte 0x0C: '1' mobile, '2' portable, '3' other
	At103F   byte // RSS reads this byte before the codeplug; meaning unknown
}

// ReadCodeplug reads the 640-byte codeplug the way RSS does, ending the
// session even when the read fails.
func ReadCodeplug(p Port, progress func(done, total int)) (img *Image, err error) {
	c, err := Open(p)
	if err != nil {
		return nil, err
	}
	return c.ReadCodeplug(progress)
}

func (c *Conn) ReadCodeplug(progress func(done, total int)) (img *Image, err error) {
	if err := c.start(); err != nil {
		return nil, err
	}
	defer func() {
		if cerr := c.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("ending the session: %w", cerr)
		}
	}()
	img = new(Image)
	b, err := c.read(CodeplugAddr+0x0c, 1)
	if err != nil {
		return nil, err
	}
	img.Kind = b[0]
	if b, err = c.read(0x103f, 1); err != nil {
		return nil, err
	}
	img.At103F = b[0]
	if err := c.goFast(); err != nil {
		return nil, err
	}
	for off := 0; off < CodeplugSize; off += chunk {
		n := min(chunk, CodeplugSize-off)
		b, err := c.read(uint16(CodeplugAddr+off), n)
		if err != nil {
			return nil, err
		}
		copy(img.Codeplug[off:], b)
		if progress != nil {
			progress(off+n, CodeplugSize)
		}
	}
	if img.Codeplug[0x0c] != img.Kind {
		return nil, errors.New("the codeplug changed during the read: try again")
	}
	return img, nil
}
