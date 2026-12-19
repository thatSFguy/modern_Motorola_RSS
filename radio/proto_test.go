package radio

import (
	"bytes"
	"testing"
)

// Frames RSS 3.2 sent and the radio answered, from a capture
// (docs/PROTOCOL.md). Data-free ones only: no codeplug bytes here.
func TestFrameMatchesRSS(t *testing.T) {
	for _, c := range []struct {
		got  []byte
		want string
	}{
		{frame(cmdHello, 0, 0, nil), "\x040021000000=?"},
		{frame(cmdRead, 2, 0x2d8c, nil), "\x040079022=8<<<"},
		{frame(cmdRead, 2, 0x103f, nil), "\x04007902103?36"},
		{frame(cmdSpeed, 2, 0, []byte{0, 0x19}), "\x04002>0200000019;7"},
		{frame(cmdRead, 0x31, 0x2d80, nil), "\x040079312=80:9"},
		{frame(cmdRead, 0x11, 0x2ff0, nil), "\x040079112??057"},
		{frame(cmdBye, 0, 0, nil), "\x040023000000=="},
	} {
		if string(c.got) != c.want {
			t.Errorf("frame %q, RSS sent %q", c.got, c.want)
		}
	}
	r, err := parse([]byte("0024000000=<"))
	if err != nil || r[1] != ack {
		t.Errorf("ack: % x %v", r, err)
	}
	if _, err := parse([]byte("0024000000=;")); err == nil {
		t.Error("bad checksum accepted")
	}
}

// fakeRadio answers like the radio: echo from the cable, replies only
// at the speed the session is at, 0x00 after bye.
type fakeRadio struct {
	mem      map[uint16]byte
	speed    int // the port's
	session  int // the radio's: 1200 or 9600
	in, out  bytes.Buffer
	reads    int
	commands []byte
	written  []uint16
}

func newFake() *fakeRadio {
	f := &fakeRadio{mem: map[uint16]byte{}, session: slow}
	for i := 0; i < CodeplugSize; i++ {
		f.mem[uint16(CodeplugAddr+i)] = byte(i * 7)
	}
	f.mem[CodeplugAddr+0x0c] = '1'
	f.mem[0x103f] = 0xcb
	return f
}

func (f *fakeRadio) SetSpeed(b int) error { f.speed = b; return nil }
func (f *fakeRadio) Close() error         { return nil }
func (f *fakeRadio) Read(b []byte) (int, error) {
	n, _ := f.out.Read(b)
	return n, nil
}

func (f *fakeRadio) Write(b []byte) (int, error) {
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

func TestReadCodeplug(t *testing.T) {
	f := newFake()
	img, err := ReadCodeplug(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range img.Codeplug {
		if img.Codeplug[i] != f.mem[uint16(CodeplugAddr+i)] {
			t.Fatalf("byte %#x: %#x, radio has %#x", i, img.Codeplug[i], f.mem[uint16(CodeplugAddr+i)])
		}
	}
	if img.Kind != '1' || img.At103F != 0xcb {
		t.Errorf("kind %q at103f %#x", img.Kind, img.At103F)
	}
	if f.session != slow || f.speed != slow {
		t.Errorf("left at %d/%d baud", f.session, f.speed)
	}
	// Only hello, reads, speed and bye: nothing else ever goes to a radio.
	for _, c := range f.commands {
		if c != cmdHello && c != cmdRead && c != cmdSpeed && c != cmdBye {
			t.Errorf("sent command %#02x", c)
		}
	}
	if f.commands[len(f.commands)-1] != cmdBye {
		t.Error("session not closed")
	}
}

func TestNoRadio(t *testing.T) {
	f := newFake()
	f.session = 4800 // never answers
	if _, err := ReadCodeplug(f, nil); err == nil {
		t.Fatal("read succeeded with no radio")
	}
}

func TestWriteCodeplug(t *testing.T) {
	f := newFake()
	img, err := ReadCodeplug(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	cp := img.Codeplug
	cp[0x43] = 15
	cp[0x200] = 0x55
	cp[0x10], cp[0x12] = 0x99, 0x98 // an archive's own key and sum
	if err := WriteCodeplug(f, &cp, nil); err != nil {
		t.Fatal(err)
	}
	if f.mem[CodeplugAddr+0x43] != 15 || f.mem[CodeplugAddr+0x200] != 0x55 {
		t.Error("write did not land")
	}
	for _, a := range f.written {
		if a < CodeplugAddr+WriteFrom || a >= CodeplugAddr+CodeplugSize {
			t.Fatalf("wrote %#04x, outside codeplug 0x3A–0x27F", a)
		}
	}
	if len(f.written) != CodeplugSize-WriteFrom {
		t.Errorf("wrote %d bytes, want %d", len(f.written), CodeplugSize-WriteFrom)
	}
	if f.session != slow {
		t.Error("left at 9600")
	}
	back, err := ReadCodeplug(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := SameRadio(&back.Codeplug, &cp); err != nil {
		t.Error(err)
	}
}

func TestWriteRefusesOtherRadio(t *testing.T) {
	f := newFake()
	img, _ := ReadCodeplug(f, nil)
	cp := img.Codeplug
	cp[3] ^= 1 // another serial number
	if err := SameRadio(&img.Codeplug, &cp); err == nil {
		t.Error("SameRadio accepted another serial")
	}
	f.written = nil
	if err := WriteCodeplug(f, &cp, nil); err == nil {
		t.Fatal("wrote another radio's codeplug")
	}
	if len(f.written) != 0 {
		t.Errorf("%d bytes written before refusing", len(f.written))
	}
	cp = img.Codeplug
	cp[0x20] ^= 1 // alignment area differs
	if err := SameRadio(&img.Codeplug, &cp); err == nil {
		t.Error("SameRadio accepted a different 0x20")
	}
}
