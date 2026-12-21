package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
)

// gmTestFile writes a made-up archive of a 16-mode UHF GM300 with one mode,
// a signalling system, scan options and an accessory connector.
func gmTestFile(t *testing.T) string {
	t.Helper()
	var a gm300.Archive
	im := a.Image[:]
	for i := 0x200; i < len(im); i++ {
		im[i] = 0xff
	}
	copy(im, "TEST000001")
	im[0x0b], im[0x0c], im[0x12] = 0x93, 0x1b, 0x49
	at := 0x200
	put := func(slot, sumAt int, b ...byte) {
		var s byte
		for _, c := range b {
			s += c
		}
		b[sumAt] -= s
		copy(im[at:], b)
		addr := at - 0x200 + 0x7800 // where the radio keeps it
		im[slot], im[slot+1] = byte(addr>>8), byte(addr)
		at += len(b)
	}
	put(0x6a, 2, 0x2f, 1, 0, 1, 0x30, 0xf9, 0x30, 0xf9, 0x09, 0xd9, 0x04, 0xec, 0x35, 0, 0, 60, 0, 0, 0, 0, 0)
	put(0x6c, 2, 0x5a, 1, 0, 0x2e, 0x0c, 0, 0x1e, 0, 0x60, 0x40, 0x88, 2, 0x11, 0x11, 0xe0, 0, 0, 0, 0x80, 0, 0, 0, 0, 0, 0, 0)
	put(0x6e, 12, 0x10, 0x43, 54, 156, 0xff, 0x10, 0, 0, 0, 0, 0xff, 0xff, 0)
	put(0x74, 9, 0x50, 6, 0, 0, 0, 0, 1, 12, 0, 0, // Public Address
		0x00, 0x00, 0x60, 0x01, 0x00, 0x00, 0x00, 0x00, 0x20, 0x02, 0xc0, 0x01)
	im[0x67], im[0x65] = 0xe0, 0x80
	copy(im[0x77:], []byte{0x56, 17, 0x54, 7, 7, 0, 0, 0, 0, 0, 0, 0x24, 4, 0, 0, 15, 0}) // the signalling timers
	var s byte
	for _, c := range im[0x12:0x76] {
		s += c
	}
	im[0x76] = -s
	p := filepath.Join(t.TempDir(), "gm")
	if err := os.WriteFile(p, a.Encode(0x33), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// gmRun runs one command line on a GM300 archive and returns its output
// and the archive written.
func gmRun(t *testing.T, cmd, in string, args ...string) (string, string, int) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	code := 0
	text := stdout(t, func() { code = run(append([]string{cmd, in, out}, args...)) })
	return text, out, code
}

func TestGM300Edits(t *testing.T) {
	in := gmTestFile(t)
	orig, _ := os.ReadFile(in)
	for _, c := range []struct {
		line string // the command and what follows OUT
		want string // in the output, and in what show prints of the new file
	}{
		{"set 1 460", "rx 460.00000 TPL 192.8  tx 460.00000"},
		{"set 1 462.55625 0", "rx 462.55625 TPL 192.8  tx receive only"},
		{"squelch 1 csq dpl:023", "465.27500 CSQ  tx 465.27500 DPL 023"},
		{"squelch 1 inv:754", "465.27500 INV.DPL 754  tx 465.27500 INV.DPL 754"},
		{"alias 1 42", "mode  1  name 42"},
		{"add", "mode  2  name 2"},
		{"add 1 0 9", "mode  1  name 9"},
		{"options 1 busy=on local=on tot=0 rxsys=1 scanlist=1", "tot 0  busy lockout  local  signalling rx 1 tx 0  scans 1"},
		{"radiowide rekey=on handset=on", "rekey on  monitor off  handset on"},
		{"scan speed=fast hang=1.5 talkback=on", "speed Fast  hang 1.5s  userpri2 off  talkback on"},
		{"accessories pin4.level=low type=public delay=0.17", "pin 4  out External Alarm  debounce off  level low"},
		{"signalling id=2abc ptt=both call=voice reset=auto horn=perm dos=0.5 squelch=on", "id 2ABC  group 000  ptt id Both  sidetone on  short sidetone on  squelch on  pl required off  Call Alert/Voice  reset automatic  display on  console on  horn/lights Permanent  horn delay 10s  dos 0.5s"},
		{"signalling system=1 group=123 pl=on sidetone=off shortsidetone=off display=off console=off pretime=1 retry=2.8 ack=0.3", "group 123  ptt id No  sidetone off  short sidetone off  squelch off  pl required on"},
		{"signalling horn=perm horndelay=15", "horn/lights Permanent  horn delay 15s"},
		{"signalling add", "signalling 2: MDC-1200  id 0001"},
		{"sigwide voice=off lowbattery=on emergency=silent revert=1 hold=0.139 reset=12 selectv=on", "voice selcall encode off  call alert encode on  radio check encode on  low battery on  emergency Silent  emergency revert 1  auto reset 12s  ptt repeat 7s  tx hold 0.139s  call list timeout 15s  select v sidetones on"},
		{"calls add name=7 type=group fleet=2 id=34", "call 1  name 7  GROUP fleet 2 group 34"},
	} {
		f := strings.Fields(c.line)
		text, out, code := gmRun(t, f[0], in, f[1:]...)
		if code != 0 || !strings.Contains(text, c.want) {
			t.Errorf("%s: exit %d, printed %q", c.line, code, text)
			continue
		}
		if text = stdout(t, func() { code = run([]string{"show", out}) }); code != 0 || !strings.Contains(text, c.want) {
			t.Errorf("%s: show: exit %d, %q", c.line, code, text)
		}
	}
	if now, _ := os.ReadFile(in); string(now) != string(orig) {
		t.Error("an edit changed the archive it read")
	}
	// Copy, move and delete, on a file with a second mode.
	_, twoModes, _ := gmRun(t, "add", in)
	_, twoModes, code := gmRun(t, "options", twoModes, "2", "tot=99", "scanlist=2")
	if code != 0 {
		t.Fatal("options on mode 2 failed")
	}
	for _, c := range []struct {
		line      string
		want, not string
	}{
		{"copy 2 1", "mode  1  name 1 ", "scans 1\nmode  2"},
		{"copy 2 1 scanlist", "scans 1\nmode  2", ""},
		{"move 2 1", "scans 1\nmode  2", ""},
		{"delete 1", "scans 1\n", "mode  2"},
	} {
		f := strings.Fields(c.line)
		text, out, code := gmRun(t, f[0], twoModes, f[1:]...)
		if code != 0 || !strings.Contains(text, c.want) || !strings.Contains(text, "tot 99") || (c.not != "" && strings.Contains(text, c.not)) {
			t.Errorf("%s: exit %d, prints %q", c.line, code, text)
		}
		if _, err := os.Stat(out); err != nil {
			t.Errorf("%s: %v", c.line, err)
		}
	}
	_, two, _ := gmRun(t, "calls", in, "add")
	if text, _, code := gmRun(t, "calls", two, "delete=1"); code != 0 || strings.Contains(text, "call 1") {
		t.Errorf("delete: exit %d, %q", code, text)
	}
}

// TestGM300EditRefuse: a refused command says so and writes no file; so do
// the radio commands, which mrss does not have for this family.
func TestGM300EditRefuse(t *testing.T) {
	in := gmTestFile(t)
	for _, line := range []string{
		"set 1", "set 1 x", "set 1 155", "set 2 460", "set 1 460 x", "squelch 1", "squelch 1 pl", "squelch 1 tpl:100.1",
		"squelch 1 dpl:024", "sigwide", "sigwide revert=2", "sigwide emergency=loud", "sigwide emergency=no revert=1", "sigwide hold=x", "signalling horndelay=6", "signalling add add", "copy 1", "copy 1 2", "copy 1 x", "move 1 2", "move 1", "delete", "delete 1", "delete 3", "delete 1 2", "alias 1", "alias 1 HELLO", "alias 1 100", "alias 0 1", "add 2", "add x", "add 1 1 2 3",
		"options 1", "options 1 busy", "options 1 busy=maybe", "options 1 vox=on", "options 1 tot=300", "options 1 rxsys=4", "options 1 scanlist=2", "options 1 scanlist=x",
		"scan", "scan speed=warp", "scan nothing=1", "scan hang=x", "radiowide", "radiowide a=1", "radiowide rekey=5",
		"accessories", "accessories type=toaster", "accessories pin5=NULL", "accessories pin4.color=red", "accessories delay=x", "accessories pin4.level=5", "accessories x=1",
		"calls", "calls 1", "calls delete=1", "calls add type=x", "calls add x=1", "calls add id=0000", "calls add delete=1",
		"tot 60", "phones none",
		"signalling", "signalling id=0000", "signalling system=2 id=1", "signalling system=x id=1", "signalling x=1", "signalling ptt=x", "signalling retry=1", "signalling dos=x",
	} {
		f := strings.Fields(line)
		_, out, code := gmRun(t, f[0], in, f[1:]...)
		if _, err := os.Stat(out); code == 0 || err == nil {
			t.Errorf("%s: exit %d, file written: %v", line, code, err == nil)
		}
	}
	exists := filepath.Join(t.TempDir(), "there")
	os.WriteFile(exists, []byte("mine"), 0o644)
	if run([]string{"add", in, exists}) == 0 {
		t.Error("an existing file was overwritten")
	}
	if run([]string{"write", "-y", "/dev/null", in}) == 0 {
		t.Error("mrss write took a GM300 archive")
	}
}
