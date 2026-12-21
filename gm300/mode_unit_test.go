package gm300

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// testArchive is a synthetic archive of a 16-mode UHF radio with one mode,
// stored as RSS stores one: Name 1, Rx and Tx 465.275 MHz, TPL 192.8 both
// ways, TOT 60 s.
func testArchive(t *testing.T) *Archive {
	t.Helper()
	var a Archive
	for i := range a.Image {
		a.Image[i] = 0xff
	}
	clear(a.Image[:rwSum+1])
	copy(a.Image[:], "TEST000001")
	a.Image[modelAt], a.Image[familyAt], a.Image[bandAt] = 0x93, 0x1b, 0x49
	a.setSlot(slotModes, radioBase)
	b := a.Image[mode1At : mode1At+3+modeLen]
	copy(b, []byte{typeModes, 1, 0, 1, 0x30, 0xf9, 0x30, 0xf9, 0x09, 0xd9, 0x04, 0xec, 0x35, 0, 0, 60, 0, 0, 0, 0, 0})
	setSum(b, 2)
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return &a
}

var testMode = Mode{Name: 1, Rx: 465_275_000, Tx: 465_275_000, TOT: 60,
	RxSq: Squelch{Type: "TPL", Tone: 192.8}, TxSq: Squelch{Type: "TPL", Tone: 192.8}}

func TestModeRead(t *testing.T) {
	a := testArchive(t)
	if m, err := a.Modes(); err != nil || len(m) != 1 || !reflect.DeepEqual(m[0], testMode) {
		t.Errorf("%+v %v", m, err)
	}
	if m, ok := a.Model(); !ok || m.Number != "M04GMC29C3" || m.Modes != 16 || m.Family() != "GM300" {
		t.Errorf("model %+v", m)
	}
	a.Image[mode1At+3+mTOT]++
	if _, err := a.Modes(); err == nil {
		t.Error("modes that do not sum to 0 were accepted")
	}
}

// TestModeSet checks each change touches only its own bytes, the check
// byte aside, and reads back.
func TestModeSet(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(*Mode)
		want map[int]byte // offset in the mode: byte
	}{
		{"rx 450", func(m *Mode) { m.Rx = 450_000_000 }, map[int]byte{mRx: 0x25, mRx + 1: 0x0a}},
		{"rx near 1.944 MHz x 236", func(m *Mode) { m.Rx = 458_785_000 }, map[int]byte{mRx: 0x2b, mRx + 1: 0xe7, mSqFlag: 0x65}},
		{"rx 6.25 kHz", func(m *Mode) { m.Rx = 462_562_500 }, map[int]byte{mRx: 0xa5, mRx + 1: 0x95}},
		{"rx 6.25 kHz, flagged by RSS's arithmetic", func(m *Mode) { m.Rx = 465_262_500 }, map[int]byte{mRx: 0xa7, mRx + 1: 0x45, mSqFlag: 0x65}},
		{"tx 470", func(m *Mode) { m.Tx = 470_000_000 }, map[int]byte{mTx: 0x34, mTx + 1: 0xaa}},
		{"receive only", func(m *Mode) { m.Tx = 0 }, map[int]byte{mTx: 0xff, mTx + 1: 0xff}},
		{"tot 255", func(m *Mode) { m.TOT = 255 }, map[int]byte{mTOT: 255}},
		{"bcl local", func(m *Mode) { m.BCL, m.Local = true, true }, map[int]byte{mOpts: 5}},
		{"tone 67", func(m *Mode) { m.RxSq.Tone = 67 }, map[int]byte{mRxCode: 0x1c, mRxCode + 1: 0x56, mOpts: 8}},
		{"csq", func(m *Mode) { m.RxSq, m.TxSq = Squelch{Type: "CSQ"}, Squelch{Type: "CSQ"} },
			map[int]byte{mRxCode: 0, mRxCode + 1: 0, mTxCode: 0, mTxCode + 1: 0, mSqFlag: 0x30}},
		{"dpl", func(m *Mode) {
			m.RxSq, m.TxSq = Squelch{Type: "DPL", Code: "023"}, Squelch{Type: "INV.DPL", Code: "754"}
		},
			map[int]byte{mRxCode: 0, mRxCode + 1: 0x13, mTxCode: 1, mTxCode + 1: 0xec, mSqFlag: 0x2a}},
		{"inv rx", func(m *Mode) { m.RxSq = Squelch{Type: "INV.DPL", Code: "023"} }, map[int]byte{mRxCode: 0, mRxCode + 1: 0x13, mSqFlag: 0x19}},
		{"scan list", func(m *Mode) { m.ScanList = []int{1} }, map[int]byte{mScan: 0x80}},
	} {
		a := testArchive(t)
		before := a.Image
		m := testMode
		c.set(&m)
		if err := a.SetMode(0, m); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got, err := a.Modes(); err != nil || !reflect.DeepEqual(got[0], m) {
			t.Errorf("%s: reads back %+v %v", c.name, got, err)
		}
		for i := range a.Image {
			o := i - mode1At - 3
			want, ok := c.want[o]
			if !ok {
				want = before[i]
			}
			if o != -1 && a.Image[i] != want {
				t.Errorf("%s: mode byte %#x is %#02x, want %#02x", c.name, o, a.Image[i], want)
			}
		}
	}
}

// TestModeRefuse: what cannot be stored is refused, and the archive is
// left as it was.
func TestModeRefuse(t *testing.T) {
	for name, set := range map[string]func(*Mode){
		"off grid":     func(m *Mode) { m.Rx = 462_551_000 },
		"below range":  func(m *Mode) { m.Rx = 437_995_000 },
		"above range":  func(m *Mode) { m.Tx = 470_005_000 },
		"no rx":        func(m *Mode) { m.Rx = 0 },
		"tot 256":      func(m *Mode) { m.TOT = 256 },
		"tot -1":       func(m *Mode) { m.TOT = -1 },
		"name 0":       func(m *Mode) { m.Name = 0 },
		"name 100":     func(m *Mode) { m.Name = 100 },
		"no system":    func(m *Mode) { m.RxSystem = 1 },
		"odd tone":     func(m *Mode) { m.RxSq.Tone = 100.1 },
		"odd DPL":      func(m *Mode) { m.TxSq = Squelch{Type: "DPL", Code: "024"} },
		"odd type":     func(m *Mode) { m.TxSq = Squelch{Type: "PL"} },
		"scan of none": func(m *Mode) { m.ScanList = []int{2} },
	} {
		a := testArchive(t)
		before := a.Image
		m := testMode
		set(&m)
		if err := a.SetMode(0, m); err == nil {
			t.Errorf("%s: accepted", name)
		}
		if a.Image != before {
			t.Errorf("%s: the archive changed", name)
		}
	}
	if err := testArchive(t).SetMode(1, testMode); err == nil {
		t.Error("a mode past the last was set")
	}
}

// TestUnknownStored: a stored mode mrss cannot read is an error, not a guess.
func TestUnknownStored(t *testing.T) {
	for name, set := range map[string]func(*Archive, []byte){
		"TPL and DPL":        func(_ *Archive, r []byte) { r[mSqFlag] |= sqRxDPL },
		"a code, no type":    func(_ *Archive, r []byte) { r[mSqFlag] &^= sqRxTPL },
		"no such tone":       func(_ *Archive, r []byte) { r[mRxCode] = 0x20 },
		"no such DPL":        func(_ *Archive, r []byte) { r[mSqFlag] = 0x39 },
		"an unknown model":   func(a *Archive, _ []byte) { a.Image[modelAt] = 0 },
		"an unknown band":    func(a *Archive, _ []byte) { a.Image[bandAt] = 0x42 },
		"the special ranges": func(a *Archive, _ []byte) { a.Image[shiftAt] = 1 },
	} {
		a := testArchive(t)
		b := a.Image[mode1At : mode1At+3+modeLen]
		set(a, b[3:])
		setSum(b, 2)
		if m, err := a.Modes(); err == nil {
			t.Errorf("%s: read as %+v", name, m)
		}
	}
}

func TestFrequencyWords(t *testing.T) {
	uhf := bands[0x09]
	uhf.low, uhf.high = 0, 1e9
	for hz, want := range map[int64]uint16{465_275_000: 0x30f9, 462_562_500: 0xa595, 462_550_000: 0x2ed8, 450_000_000: 0x250a, 470_000_000: 0x34aa} {
		if w, err := uhf.word(hz); err != nil || w != want || uhf.hz(w) != hz {
			t.Errorf("%d: %#x %v, want %#x", hz, w, err, want)
		}
	}
}

func TestAddMode(t *testing.T) {
	a := testArchive(t)
	copy(a.Image[mode1At+3+modeLen:], []byte("next"))
	m := testMode
	m.ScanList = []int{1}
	if err := a.SetMode(0, m); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < 16; i++ {
		if err := a.AddMode(i, 1, i+1); err != nil {
			t.Fatal(err)
		}
	}
	got, err := a.Modes()
	if err != nil || len(got) != 16 || got[15].Name != 16 || len(got[15].ScanList) != 0 || len(got[0].ScanList) != 1 {
		t.Errorf("%d modes, %v, last %+v", len(got), err, got[len(got)-1])
	}
	if sum(a.Image[rwAt:rwSum+1]) != 0 || !bytes.Equal(a.Image[mode1At+3+16*modeLen:][:4], []byte("next")) {
		t.Error("what follows the modes was not moved whole")
	}
	if err := a.AddMode(1, 1, 17); err == nil || !strings.Contains(err.Error(), "16") {
		t.Errorf("a 17th mode: %v", err)
	}
	for _, c := range [][3]int{{2, 1, 2}, {-1, 1, 2}, {1, 0, 2}, {1, 1, 0}, {1, 1, 100}} {
		if err := testArchive(t).AddMode(c[0], c[1], c[2]); err == nil {
			t.Errorf("AddMode%v accepted", c)
		}
	}
}
