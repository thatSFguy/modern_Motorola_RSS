package codeplug

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

// The blocks of a bench M43DGC90J2AA (no serial number in them), saved by
// RSS 3.2, with its non-public modes deleted by mrss.
const benchBlocks = "2f0aef40906df59a89af0000000080000000419061169a7dcf00000000800000" +
	"0042917116984daf000000008040000043920df59a89af000000008000000047" +
	"9215f59a89af0000000080000000449225b598f9ce000000008100000045923d" +
	"b59911ce0000000081000000469255b59929ce0000000081000000481059f699" +
	"fdae0000000081000000490051f689a1ae00000000810000005a01372900791e" +
	"00000000bfffffffcfffffff1204001000005e0a7053494d504c455820415052" +
	"53202020204752504b543120204752504b543220204d555253312020204d5552" +
	"53322020204d555253332020204752504b543320204d555253342020204d5552" +
	"5335202020"

func benchImage(t *testing.T) []byte {
	t.Helper()
	b, err := hex.DecodeString(benchBlocks)
	if err != nil {
		t.Fatal(err)
	}
	img := bytes.Repeat([]byte{0xff}, 0x280)
	clear(img[:firstBlock]) // a radio-wide area that sums to zero
	copy(img[firstBlock:], b)
	return img
}

func TestModes(t *testing.T) {
	c, err := Parse(benchImage(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		alias  string
		rx, tx int64
	}{
		{"SIMPLEX", 146_520_000, 146_520_000},
		{"APRS", 144_390_000, 144_390_000},
		{"GRPKT1", 145_070_000, 145_090_000},
		{"GRPKT2", 147_560_000, 146_520_000},
		{"GRPKT3", 147_580_000, 146_520_000},
		{"MURS1", 151_820_000, 151_820_000},
		{"MURS2", 151_880_000, 151_880_000},
		{"MURS3", 151_940_000, 151_940_000},
		{"MURS4", 154_570_000, 154_570_000},
		{"MURS5", 154_600_000, 154_600_000},
	}
	ms := c.Modes()
	if len(ms) != len(want) {
		t.Fatalf("%d modes, want %d", len(ms), len(want))
	}
	for i, w := range want {
		m := ms[i]
		if m.Alias != w.alias || m.RX != w.rx || m.TX != w.tx || m.Narrow {
			t.Errorf("mode %d: %q rx %d tx %d narrow %v; want %q rx %d tx %d wide",
				i+1, m.Alias, m.RX, m.TX, m.Narrow, w.alias, w.rx, w.tx)
		}
	}
}

func TestSetNarrow(t *testing.T) {
	img := benchImage(t)
	orig := bytes.Clone(img)
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{7, 8, 9} {
		if err := c.SetNarrow(i, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Parse(img); err != nil {
		t.Fatalf("edited codeplug no longer parses: %v", err)
	}
	ms := c.Modes()
	for i, m := range ms {
		if m.Narrow != (i >= 7) {
			t.Errorf("mode %d narrow %v", i+1, m.Narrow)
		}
	}
	// Only the three narrow bytes and the block check may change.
	changed := 0
	for i := range img {
		if img[i] != orig[i] {
			changed++
		}
	}
	if changed != 4 {
		t.Errorf("%d bytes changed, want 4", changed)
	}
	for _, i := range []int{7, 8, 9} {
		if err := c.SetNarrow(i, false); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(img, orig) {
		t.Error("setting wide again did not restore the image")
	}
	if c.SetNarrow(10, true) == nil {
		t.Error("mode 11 of 10 accepted")
	}
}

func TestParseRejectsBadCheck(t *testing.T) {
	img := benchImage(t)
	img[firstBlock+10] ^= 1
	if _, err := Parse(img); err == nil {
		t.Fatal("a mode block that does not sum to zero was accepted")
	}
}

func TestSynthEmpty(t *testing.T) {
	if Synth([]byte{0xff, 0xff, 0xff}) != 0 || Synth([]byte{0xee, 0xee, 0xee}) != -1 {
		t.Fatal("special words")
	}
}

// Retuning a mode to the frequencies it already has must reproduce RSS's
// bytes exactly: words, VCO code, spur flag and block check.
func TestSetFreqReproducesRSS(t *testing.T) {
	img := benchImage(t)
	orig := bytes.Clone(img)
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range c.Modes() {
		if err := c.SetFreq(m.Index, m.RX, m.TX); err != nil {
			t.Fatalf("mode %d: %v", m.Index+1, err)
		}
	}
	if !bytes.Equal(img, orig) {
		for i := range img {
			if img[i] != orig[i] {
				t.Errorf("byte %#03x: %#02x, RSS has %#02x", i, img[i], orig[i])
			}
		}
	}
}

func TestSetFreq(t *testing.T) {
	c, err := Parse(benchImage(t))
	if err != nil {
		t.Fatal(err)
	}
	// GRPKT2: transmit on its own frequency.
	if err := c.SetFreq(3, 147_560_000, 147_560_000); err != nil {
		t.Fatal(err)
	}
	m := c.Modes()[3]
	if m.RX != 147_560_000 || m.TX != 147_560_000 {
		t.Fatalf("got rx %d tx %d", m.RX, m.TX)
	}
	for _, f := range []int64{162_550_000, 155_212_500, 173_993_750, 150_002_500} {
		if err := c.SetFreq(0, f, f); err != nil {
			t.Fatalf("%d: %v", f, err)
		}
		if m := c.Modes()[0]; m.RX != f || m.TX != f {
			t.Errorf("%d: decodes back as rx %d tx %d", f, m.RX, m.TX)
		}
	}
	if c.SetFreq(0, 146_521_000, 146_521_000) == nil {
		t.Error("146.521 MHz (not on a step) accepted")
	}
	if c.SetFreq(0, 220_000_000, 0) == nil {
		t.Error("220 MHz accepted")
	}
	if err := c.SetFreq(0, 162_400_000, 0); err != nil {
		t.Fatal(err)
	}
	if m := c.Modes()[0]; m.TX != 0 {
		t.Errorf("receive-only mode has tx %d", m.TX)
	}
}

func TestSetAlias(t *testing.T) {
	img := benchImage(t)
	c, _ := Parse(img)
	if err := c.SetAlias(0, "BENCH"); err != nil {
		t.Fatal(err)
	}
	if a := c.Aliases()[0]; a != "BENCH" {
		t.Fatalf("alias %q", a)
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	if c.SetAlias(0, "TOOLONGNAME") == nil {
		t.Error("9-character alias accepted")
	}
}

func TestSquelch(t *testing.T) {
	img, c := benchLayout(t)
	cases := []struct{ rx, tx Squelch }{
		{Squelch{Type: "TPL", Tone: 103.5}, Squelch{Type: "TPL", Tone: 103.5}},
		{Squelch{Type: "CSQ"}, Squelch{Type: "TPL", Tone: 94.8}},
		{Squelch{Type: "DPL", Code: "754"}, Squelch{Type: "INV.DPL", Code: "023"}},
		{Squelch{Type: "INV.DPL", Code: "411"}, Squelch{Type: "DPL", Code: "143"}},
		{Squelch{Type: "CSQ"}, Squelch{Type: "CSQ"}},
	}
	for _, k := range cases {
		if err := c.SetSquelch(1, k.rx, k.tx); err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(img); err != nil {
			t.Fatal(err)
		}
		m := c.Modes()[1]
		if m.RXSq != k.rx || m.TXSq != k.tx {
			t.Errorf("set %v/%v, read %v/%v", k.rx, k.tx, m.RXSq, m.TXSq)
		}
	}
	// RSS's word for TPL 103.5 is 0x12C0 RX, 0x0640 TX.
	c.SetSquelch(1, cases[0].rx, cases[0].tx)
	if r := c.Modes()[1].Raw; r[7] != 0x12 || r[8] != 0xc0 || r[9] != 0x06 || r[10] != 0x40 {
		t.Errorf("TPL 103.5 words: % x", r[7:11])
	}
	before := append([]byte(nil), img...)
	for _, bad := range []Squelch{{Type: "TPL", Tone: 100.1}, {Type: "DPL", Code: "024"}, {Type: "XYZ"}} {
		if c.SetSquelch(1, bad, Squelch{Type: "CSQ"}) == nil {
			t.Errorf("%v accepted", bad)
		}
	}
	if !bytes.Equal(img, before) {
		t.Error("a refused squelch changed the codeplug")
	}
}

func TestOptions(t *testing.T) {
	img, c := benchLayout(t)
	o := c.Modes()[2].ModeOptions
	o.BusyInhibit, o.XPand = !o.BusyInhibit, !o.XPand
	if err := c.SetOptions(2, o); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	if got := c.Modes()[2].ModeOptions; got != o {
		t.Errorf("set %+v, read %+v", o, got)
	}
	// The bench layout has Hi/Low Power and Local/Distance buttons.
	p := o
	p.PowerHigh = !p.PowerHigh
	if c.SetOptions(2, p) == nil {
		t.Error("power changed with a Hi/Low Power button")
	}
	p = o
	p.Local = !p.Local
	if c.SetOptions(2, p) == nil {
		t.Error("Local/Distance changed with its button")
	}
}

func TestSetModeAlias(t *testing.T) {
	img, c := benchLayout(t)
	want := c.Aliases()[2]
	if err := c.SetModeAlias(0, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	if m := c.Modes()[0]; m.Alias != want {
		t.Errorf("mode 1 alias %d %q, want %q", m.AliasIndex, m.Alias, want)
	}
	if c.SetModeAlias(0, 99) == nil {
		t.Error("alias 99 accepted")
	}
}

// RSS 3.2 changed only 0x43 (0x3C to 0x0F) and 0x6B (0x2B to 0x58) when
// the time-out timer went from 60 to 15 s.
func TestSetTOT(t *testing.T) {
	img := benchImage(t)
	img[totByte] = 60
	img[headerCheck] = 0x2b
	img[0x60] -= sum(img[0x3a:firstBlock]) // make 0x3A–0x6B sum to zero
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	if c.TOT() != 60 {
		t.Fatalf("TOT %d", c.TOT())
	}
	if err := c.SetTOT(15); err != nil {
		t.Fatal(err)
	}
	if img[totByte] != 0x0f || img[headerCheck] != 0x58 {
		t.Errorf("0x43=%#x 0x6b=%#x, RSS wrote 0x0f 0x58", img[totByte], img[headerCheck])
	}
	if _, err := Parse(img); err != nil {
		t.Error(err)
	}
	if c.SetTOT(256) == nil {
		t.Error("256 s accepted")
	}
}

// RSS checks the serial number and the two radio-wide areas one by one, so
// two wrong areas that cancel out must be refused too.
func TestFixedAreaChecks(t *testing.T) {
	for _, a := range fixedAreas {
		img := benchImage(t)
		img[a.start+1]++
		if _, err := Parse(img); err == nil || !strings.Contains(err.Error(), a.name) {
			t.Errorf("%s area with a wrong sum: %v", a.name, err)
		}
	}
	img := benchImage(t)
	img[0x20]++
	img[0x50]--
	if _, err := Parse(img); err == nil {
		t.Error("errors in the two radio-wide areas that cancel out were accepted")
	}
}

func TestRadioWideRules(t *testing.T) {
	img := benchImage(t)
	// The bench radio's settings: A Hi/Low, B LCD, C Local, scan Null.
	copy(img[0x3e:], []byte{0x00, 0x12, 0x08, 0x0a, 0x09, 0x3c})
	img[0x46] = 0x08
	img[headerCheck] = 0
	img[headerCheck] = -sum(img[headerStart:firstBlock])
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	w := c.RadioWide()
	if w.ButtonA != "Hi/Low Power" || w.ButtonB != "LCD BackLight" || w.ButtonC != "Local/Distance" ||
		w.ScanButton != "Null/Opt Board Button" || w.AndStd || w.Green || w.Channels != 24 || w.TOT != 60 || w.BoardType != "None" {
		t.Fatalf("decoded %+v", w)
	}
	bad := map[string]func(*RadioWide){
		"duplicate":   func(w *RadioWide) { w.ButtonC = "LCD BackLight" },
		"no room":     func(w *RadioWide) { w.ButtonC = "Talkaround"; w.TalkaroundCSQ = true },
		"start high":  func(w *RadioWide) { w.ButtonA = "Volume Set"; w.StartHigh = true },
		"csq":         func(w *RadioWide) { w.TalkaroundCSQ = true },
		"tot":         func(w *RadioWide) { w.TOT = 300 },
		"channels":    func(w *RadioWide) { w.Channels = 22 },
		"scan":        func(w *RadioWide) { w.ScanButton = "Scan" },
		"button name": func(w *RadioWide) { w.ButtonB = "Light" },
	}
	for name, f := range bad {
		x := w
		f(&x)
		before := string(img)
		if c.SetRadioWide(x) == nil {
			t.Errorf("%s: accepted", name)
		}
		if string(img) != before {
			t.Errorf("%s: refused but changed the image", name)
		}
	}
	// Two Null buttons are fine; MOOIS 2.0 brings Full Serial with it.
	w.ButtonB, w.ButtonC, w.MOOIS2, w.Green = Buttons[0], Buttons[0], true, true
	if err := c.SetRadioWide(w); err != nil {
		t.Fatal(err)
	}
	if got := c.RadioWide(); got.BoardType != "Full Serial Interface" || !got.Green || got.ButtonC != Buttons[0] {
		t.Errorf("after set: %+v", got)
	}
	if img[0x5a] != 0x53 {
		t.Errorf("0x5a = %#x, RSS writes 0x53", img[0x5a])
	}
	if _, err := Parse(img); err != nil {
		t.Error(err)
	}
}

func TestTalkaroundRoundTrip(t *testing.T) {
	img := benchImage(t)
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	end := 0
	for _, b := range c.Blocks {
		if _, e := b.data(); e+1 > end {
			end = e + 1 // past the block's data and its trailing byte
		}
	}
	for end < len(img) && img[end] != 0xff {
		end++
	}
	copy(img[0x3e:], []byte{0x00, 0x12, 0x08, 0x0a, 0x09, 0x3c})
	c.putBE16(usedEnd, end)
	c.fixHeader()
	orig := append([]byte(nil), img...)

	w := c.RadioWide()
	w.ButtonA, w.StartHigh, w.TalkaroundCSQ = "Talkaround", false, true
	if err := c.SetRadioWide(w); err != nil {
		t.Fatal(err)
	}
	at := c.talkaroundAt()
	n := len(c.Modes())
	if at != end || sum(img[at:at+3*n+1]) != 0 || c.be16(usedEnd) != end+3*n+1 {
		t.Fatalf("table at %#x (want %#x), used end %#x", at, end, c.be16(usedEnd))
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	m := c.Modes()[0]
	if err := c.SetFreq(0, 151_880_000, m.TX); err != nil {
		t.Fatal(err)
	}
	want, _ := EncodeSynth(151_880_000)
	if !bytes.Equal(img[at:at+3], want) || sum(img[at:at+3*n+1]) != 0 || img[0x6f+13]&7 != bands[2].vcoCode(151_880_000) {
		t.Errorf("retune did not follow: entry % x, want % x", img[at:at+3], want)
	}
	if err := c.SetFreq(0, m.RX, m.TX); err != nil {
		t.Fatal(err)
	}
	w = c.RadioWide()
	w.ButtonA, w.TalkaroundCSQ = "Hi/Low Power", false
	if err := c.SetRadioWide(w); err != nil {
		t.Fatal(err)
	}
	// RSS leaves each mode's VCO code in byte 13 (TestRadioWideMatchesRSS).
	for i, m := range c.Modes() {
		o := 0x6f + 15*i + 13
		if img[o]&7 != bands[2].vcoCode(m.RX) {
			t.Errorf("mode %d: byte 13 is %#02x after Talkaround", i+1, img[o])
		}
		img[o] = img[o]&^7 | orig[o]&7
	}
	img[0x6e] = orig[0x6e]
	if !bytes.Equal(img, orig) {
		t.Error("removing Talkaround changed more than the VCO bits")
	}
}

// benchLayout is benchImage with the radio-wide area filled in as RSS
// would: buttons, the used end and the block address slots.
func benchLayout(t *testing.T) ([]byte, *Codeplug) {
	img := benchImage(t)
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	copy(img[0x3e:], []byte{0x00, 0x12, 0x08, 0x0a, 0x09, 0x3c})
	end := 0
	for _, b := range c.Blocks {
		if _, e := b.data(); e > end {
			end = e
		}
		switch b.Type {
		case TypeModes:
			c.putBE16(0x5f, radioBase+b.At)
		case TypeSignalling:
			c.putBE16(0x61, radioBase+b.At)
		case TypeAliases:
			c.putBE16(0x67, radioBase+b.At)
		}
	}
	for end < len(img) && img[end] != 0xff {
		end++
	}
	c.putBE16(usedEnd, end)
	c.fixHeader()
	return img, c
}

func TestAddDeleteCopy(t *testing.T) {
	img, c := benchLayout(t)
	orig := append([]byte(nil), img...)
	n := len(c.Modes())
	i, err := c.AddMode()
	if err != nil {
		t.Fatal(err)
	}
	ms := c.Modes()
	if i != n || len(ms) != n+1 || ms[i].RX != ms[0].RX || ms[i].AliasIndex != -1 {
		t.Fatalf("added %d: %+v", i, ms[len(ms)-1])
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	// A new alias for it, then back to the number: the table is as before.
	if err := c.SetModeNewAlias(i, "NEWCH"); err != nil {
		t.Fatal(err)
	}
	if a := c.Aliases(); a[len(a)-1] != "NEWCH" || c.Modes()[i].Alias != "NEWCH" {
		t.Fatalf("new alias: %v", a)
	}
	if err := c.SetModeAlias(i, -1); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteMode(i); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img, orig) {
		t.Error("add, alias, back and delete did not restore the codeplug")
	}
	// Copy, and the limit of maximum channels.
	if err := c.CopyMode(0, 1); err != nil {
		t.Fatal(err)
	}
	if m := c.Modes(); m[1].Raw != m[0].Raw {
		t.Error("copy did not copy")
	}
	for len(c.Modes()) < 24 {
		if _, err := c.AddMode(); err != nil {
			t.Fatalf("mode %d: %v", len(c.Modes())+1, err)
		}
	}
	if _, err := c.AddMode(); err == nil {
		t.Error("a 25th mode was added")
	}
	before := append([]byte(nil), img...)
	if c.DeleteMode(99) == nil || !bytes.Equal(img, before) {
		t.Error("bad delete accepted or changed the image")
	}
}

func TestScan(t *testing.T) {
	img, c := benchLayout(t)
	s := c.Scan()
	s.List = []int{2, 3, 4}
	s.Priority, s.PriorityMode, s.SampleRate, s.HangTime = "Dual Priority", 2, 1.5, 3
	s.TalkBack, s.PriorityTone = true, true
	if err := c.SetScan(s); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	got := c.Scan()
	// The priority channel leaves the list, as in RSS.
	if fmt.Sprint(got.List) != "[3 4]" || got.Priority != "Dual Priority" || got.PriorityMode != 2 ||
		got.SampleRate != 1.502 || got.HangTime != 3.003 || !got.TalkBack || !got.PriorityTone || got.ActiveTone {
		t.Errorf("read back %+v", got)
	}
	before := append([]byte(nil), img...)
	bad := []func(*Scan){
		func(s *Scan) { s.HangTime = 5 },
		func(s *Scan) { s.HangTime = 0 },
		func(s *Scan) { s.SampleRate = 0.5 },
		func(s *Scan) { s.List = append(s.List, 17) },
		func(s *Scan) { s.List = []int{2, 3}; s.PriorityMode = 3 }, // dual with one left
		func(s *Scan) { s.Priority = "Triple" },
		func(s *Scan) { s.PriorityMode = 99 },
	}
	for i, f := range bad {
		s := c.Scan()
		f(&s)
		if c.SetScan(s) == nil {
			t.Errorf("bad scan %d accepted", i)
		}
	}
	if !bytes.Equal(img, before) {
		t.Error("a refused scan changed the codeplug")
	}
	s = c.Scan()
	s.Priority = "Non-priority"
	if err := c.SetScan(s); err != nil {
		t.Fatal(err)
	}
	if g := c.Scan(); g.PriorityMode != 0 || g.SampleRate != 0 || g.PriorityTone || img[0x47] != 0xff || img[0x4f] != 0xff {
		t.Errorf("non-priority: %+v", g)
	}
}

func TestAccessories(t *testing.T) {
	img, c := benchLayout(t)
	// As the bench radio: General I/O, every pin Null.
	copy(img[0x52:], []byte{0x01, 0x97, 0x00, 0x00, 0x80, 0x00, 0x00, 0xc0})
	c.fixHeader()
	a := c.Accessories()
	a.RXUnmuted, a.TXPost, a.PowerUpDelay = true, true, 1.2
	a.Pins[0].Function = "CSQ Detect"
	a.Pins[2].Output, a.Pins[2].Function, a.Pins[2].Debounce = false, "External PTT", true
	if err := c.SetAccessories(a); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(img); err != nil {
		t.Fatal(err)
	}
	got := c.Accessories()
	a.Custom = true
	if fmt.Sprint(got) != fmt.Sprint(a) {
		t.Errorf("set %+v\nread %+v", a, got)
	}
	before := append([]byte(nil), img...)
	bad := []func(*Accessories){
		func(a *Accessories) { a.Pins[0].Output = false },          // pin 4 is output only
		func(a *Accessories) { a.Pins[1].Function = "CSQ Detect" }, // an output function on an input
		func(a *Accessories) { a.PowerUpDelay = 5 },
		func(a *Accessories) { a.Type = "Modem" },
		func(a *Accessories) { a.Pins = a.Pins[:5] },
	}
	for i, f := range bad {
		a := c.Accessories()
		f(&a)
		if c.SetAccessories(a) == nil {
			t.Errorf("bad accessories %d accepted", i)
		}
	}
	if !bytes.Equal(img, before) {
		t.Error("refused accessories changed the codeplug")
	}
}

// TestWordsRoundTrip re-encodes every synthesizer word in every archive
// under MRSS_ARCHIVES and MRSS_RSS_MODELS: what RSS stored must be what
// mrss would store for the frequency it decodes to.
func TestWordsRoundTrip(t *testing.T) {
	n, set := 0, false
	for _, env := range []string{"MRSS_ARCHIVES", "MRSS_RSS_ARCHIVES", "MRSS_RSS_MODELS"} {
		dir := testenv.Lookup(t, env)
		if dir == "" {
			continue
		}
		set = true
		files, _ := filepath.Glob(filepath.Join(dir, "*"))
		for _, f := range files {
			if strings.HasPrefix(filepath.Base(f), "MS") {
				continue // a base made by changing model bytes: its words are another band's
			}
			b, err := os.ReadFile(f)
			if err != nil || len(b) != archive.Size {
				continue
			}
			a, err := archive.Decode(b)
			if err != nil {
				continue
			}
			c, err := Parse(a.Codeplug[:])
			if err != nil {
				continue
			}
			for _, m := range c.Modes() {
				if m.RX > 0 && c.accepts(m.RX) == nil { // out of band: RSS would not make it
					w, err := c.rxWordFor(m.RX, m.Raw[rxWord:rxWord+3])
					if err != nil || !bytes.Equal(w, m.Raw[rxWord:rxWord+3]) {
						t.Errorf("%s (%s) mode %d RX %d: stored % x, mrss % x %v", f, c.Model.Number, m.Index+1, m.RX, m.Raw[rxWord:rxWord+3], w, err)
					}
					n++
				}
				if m.TX > 0 && c.accepts(m.TX) == nil {
					w, err := EncodeSynth(m.TX)
					if err != nil || !bytes.Equal(w, m.Raw[txWord:txWord+3]) {
						t.Errorf("%s (%s) mode %d TX %d: stored % x, mrss % x %v", f, c.Model.Number, m.Index+1, m.TX, m.Raw[txWord:txWord+3], w, err)
					}
					n++
				}
			}
		}
	}
	if !set {
		t.Skip("no archives: set MRSS_ARCHIVES, MRSS_RSS_ARCHIVES or MRSS_RSS_MODELS")
	}
	if n == 0 {
		t.Fatal("no words compared: the folders hold no 1225 archives")
	}
	t.Logf("%d words", n)
}
