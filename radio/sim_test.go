package radio

import (
	"bytes"
	"testing"
)

// fixedSpeed is a port whose speed never changes, like a VM's serial
// port on a socket: SetSpeed is ignored.
type fixedSpeed struct{ *Sim }

func (fixedSpeed) SetSpeed(int) error { return nil }

// TestSimAnySpeedTrace reads the simulator over a link that carries no
// baud rate, with line noise first, and checks the trace of commands.
func TestSimAnySpeedTrace(t *testing.T) {
	// Without AnySpeed the 9600-baud part of the read would go unanswered.
	f := newFake()
	f.AnySpeed = true
	f.SetSpeed(slow)
	f.Write([]byte{0x00, 0xff}) // noise as the port opens
	f.out.Reset()               // its echo
	var cmds []byte
	var read bytes.Buffer
	var speed []byte
	f.Trace = func(cmd byte, addr uint16, data []byte) {
		cmds = append(cmds, cmd)
		switch {
		case cmd == cmdRead && addr >= CodeplugAddr:
			read.Write(data)
		case cmd == cmdSpeed:
			speed = data
		}
	}
	img, err := ReadCodeplug(fixedSpeed{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cmds[0] != cmdHello || cmds[len(cmds)-1] != cmdBye || !bytes.Equal(speed, []byte{0x19}) {
		t.Errorf("trace: % x, speed data % x", cmds, speed)
	}
	// The trace holds the 1-byte kind read at 0x2D8C, then the codeplug.
	if got := read.Bytes()[1:]; !bytes.Equal(got, img.Codeplug[:]) {
		t.Errorf("traced reads (%d bytes) are not the codeplug", len(got))
	}
}

// TestSimPoke: a simulated radio of another family keeps its memory
// elsewhere, and answers reads and writes there.
func TestSimPoke(t *testing.T) {
	f := NewSim([CodeplugSize]byte{})
	f.AnySpeed = true
	f.Poke(0xb600, []byte{1, 2, 3})
	f.Write(frame(cmdRead, 3, 0xb601, nil))
	got := make([]byte, 100)
	n, _ := f.Read(got)
	want := append(frame(cmdRead, 3, 0xb601, nil), frame(readData, 3, 0xb601, []byte{0, 2, 3})...)
	want[len(frame(cmdRead, 3, 0xb601, nil))] = reply
	if !bytes.Equal(got[:n], want) {
		t.Errorf("answered %q, want %q", got[:n], want)
	}
	if b := f.Peek(0xb600, 3); !bytes.Equal(b, []byte{1, 2, 3}) {
		t.Errorf("memory %x", b)
	}
}
