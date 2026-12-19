package radio

import (
	"bytes"
	"time"
)

// Sim is a simulated radio on a simulated cable: it echoes, answers
// only at the session's speed, and keeps a memory that writes change.
// For tests and for trying the UI without a radio (mrss ui -sim).
type Sim struct {
	mem      map[uint16]byte
	speed    int // the port's
	session  int // the radio's: 1200 or 9600
	in, out  bytes.Buffer
	reads    int
	commands []byte
	written  []uint16
}

// NewSim returns a radio holding codeplug cp.
func NewSim(cp [CodeplugSize]byte) *Sim {
	f := &Sim{mem: map[uint16]byte{}, session: slow}
	for i, v := range cp {
		f.mem[uint16(CodeplugAddr+i)] = v
	}
	f.mem[0x103f] = 0xcb
	return f
}

func (f *Sim) SetSpeed(b int) error { f.speed = b; return nil }
func (f *Sim) Close() error         { return nil }
func (f *Sim) Read(b []byte) (int, error) {
	n, _ := f.out.Read(b)
	if n == 0 {
		time.Sleep(time.Millisecond) // like a port's read timeout, briefly
	}
	return n, nil
}

func (f *Sim) Write(b []byte) (int, error) {
	f.out.Write(b) // the cable's echo
	f.in.Write(b)
	raw := f.in.Bytes()
	if len(raw) < 13 || raw[0] != lead {
		return len(b), nil
	}
	// Frame length: 6 bytes, plus the payload for commands that carry one.
	d := raw[1:]
	nb := func(i int) byte { return (d[2*i]-'0')<<4 | (d[2*i+1] - '0') }
	cmd, n := nb(1), nb(2)
	total := 6
	if cmd == cmdSpeed || cmd == cmdWrite {
		total += int(n)
	}
	if len(d) < 2*total {
		return len(b), nil
	}
	r, err := parse(d[:2*total])
	f.in.Reset()
	if err != nil || f.speed != f.session {
		return len(b), nil // garbled, or at the wrong speed: silence
	}
	f.commands = append(f.commands, cmd)
	send := func(cmd, n byte, addr uint16, payload []byte) {
		fr := frame(cmd, n, addr, payload)
		fr[0] = reply
		f.out.Write(fr)
	}
	addr := uint16(r[3])<<8 | uint16(r[4])
	switch cmd {
	case cmdHello:
		send(ack, 0, 0, nil)
	case cmdSpeed:
		send(ack, 0, 0, nil)
		f.session = fast
	case cmdRead:
		p := []byte{0}
		for i := 0; i < int(n)-1; i++ {
			p = append(p, f.mem[addr+uint16(i)])
		}
		f.reads++
		send(readData, n, addr, p)
	case cmdWrite:
		for i, v := range r[6 : 5+int(n)] {
			f.mem[addr+uint16(i)] = v
			f.written = append(f.written, addr+uint16(i))
		}
		send(ack, 0, 0, nil)
	case cmdBye:
		send(ack, 0, 0, nil)
		f.out.WriteByte(0)
		f.session = slow
	}
	return len(b), nil
}
