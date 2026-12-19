package radio

import "testing"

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

type fakeRadio = Sim

func newFake() *fakeRadio {
	var cp [CodeplugSize]byte
	for i := range cp {
		cp[i] = byte(i * 7)
	}
	cp[0x0c] = '1'
	return NewSim(cp)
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
