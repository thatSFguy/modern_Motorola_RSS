package gm300

import (
	"bytes"
	"testing"
)

// testArchive is a synthetic archive whose first mode is set up the way
// RSS stores one (docs/gm300/CODEPLUG.md): Name 1, Rx and Tx 465.275 MHz,
// TPL 192.8 both ways, TOT 60 s, options byte 0x08 (an unknown bit, kept).
func testArchive(t *testing.T) *Archive {
	t.Helper()
	var a Archive
	copy(a.Image[:], "TEST000001")
	r := a.Image[mode1At : mode1At+modeSize]
	copy(r[mName:], []byte{1, 0x30, 0xf9, 0x30, 0xf9, 0x09, 0xd9, 0x04, 0xec, sqRxCoded | sqTxCoded, 0x08, 0, 60})
	Mode{r}.fix()
	return &a
}

func mode1(t *testing.T, a *Archive) Mode {
	t.Helper()
	m, err := a.Mode1()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestModeRead(t *testing.T) {
	a := testArchive(t)
	if a.Serial() != "TEST000001" {
		t.Errorf("serial %q", a.Serial())
	}
	m := mode1(t, a)
	if m.Name() != 1 || m.RxHz() != 465_275_000 || m.TxHz() != 465_275_000 || m.TOT() != 60 || m.BCL() || m.Local() {
		t.Errorf("name %d rx %d tx %d tot %d bcl %v local %v", m.Name(), m.RxHz(), m.TxHz(), m.TOT(), m.BCL(), m.Local())
	}
	for _, q := range []func() (Squelch, error){m.RxSquelch, m.TxSquelch} {
		if s, err := q(); err != nil || s.String() != "TPL 192.8" {
			t.Errorf("squelch %v %v", s, err)
		}
	}

	a.Image[mode1At+mTOT]++
	if _, err := a.Mode1(); err == nil {
		t.Error("a mode record that does not sum to 0 was accepted")
	}
}

// TestModeSet checks each setter changes only its own bytes and the
// record checksum.
func TestModeSet(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(Mode) error
		want map[int]byte // record offset: byte, besides the checksum
	}{
		{"rx 450", func(m Mode) error { return m.SetRx(450_000_000) }, map[int]byte{mRx: 0x25, mRx + 1: 0x0a}},
		{"tx 470", func(m Mode) error { return m.SetTx(470_000_000) }, map[int]byte{mTx: 0x34, mTx + 1: 0xaa}},
		{"tot 30", func(m Mode) error { return m.SetTOT(30) }, map[int]byte{mTOT: 30}},
		{"tot 0", func(m Mode) error { return m.SetTOT(0) }, map[int]byte{mTOT: 0}},
		{"bcl", func(m Mode) error { m.SetBCL(true); return nil }, map[int]byte{mOpts: 0x0c}},
		{"local", func(m Mode) error { m.SetLocal(true); return nil }, map[int]byte{mOpts: 0x09}},
		{"bcl off", func(m Mode) error { m.SetBCL(false); return nil }, map[int]byte{}},
	} {
		a := testArchive(t)
		before := append([]byte(nil), a.Image[:]...)
		m := mode1(t, a)
		if err := c.set(m); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !m.sumOK() {
			t.Errorf("%s: checksum not fixed", c.name)
		}
		for i := range a.Image {
			o := i - mode1At
			want, ok := c.want[o]
			switch {
			case o == mSum:
			case ok && a.Image[i] != want:
				t.Errorf("%s: record +%#x is %#02x, want %#02x", c.name, o, a.Image[i], want)
			case !ok && a.Image[i] != before[i]:
				t.Errorf("%s: byte %#x changed", c.name, i)
			}
		}
	}
	m := mode1(t, testArchive(t))
	m.SetBCL(true)
	m.SetLocal(true)
	if !m.BCL() || !m.Local() {
		t.Error("BCL and Local do not read back")
	}
}

// TestModeRefuse: what mrss does not know how to store is refused, and
// the record is left as it was.
func TestModeRefuse(t *testing.T) {
	for name, set := range map[string]func(Mode) error{
		"6.25 kHz rx": func(m Mode) error { return m.SetRx(462_562_500) },
		"6.25 kHz tx": func(m Mode) error { return m.SetTx(467_562_500) },
		"off grid":    func(m Mode) error { return m.SetRx(462_551_000) },
		"below word":  func(m Mode) error { return m.SetRx(400_000_000) },
		"above word":  func(m Mode) error { return m.SetTx(600_000_000) },
		"tot 255":     func(m Mode) error { return m.SetTOT(255) },
		"tot -1":      func(m Mode) error { return m.SetTOT(-1) },
	} {
		a := testArchive(t)
		before := a.Image
		if err := set(mode1(t, a)); err == nil {
			t.Errorf("%s: accepted", name)
		}
		if !bytes.Equal(a.Image[:], before[:]) {
			t.Errorf("%s: the archive changed", name)
		}
	}
}

func TestSquelchKinds(t *testing.T) {
	for _, c := range []struct {
		flags      byte
		rx, tx     uint16
		rxS, txS   string
		rxErr, txE bool
	}{
		{0, 0, 0, "CSQ", "CSQ", false, false},
		{sqTxCoded, 0, 0x09bf, "CSQ", "TPL 97.4", false, false},
		{sqRxCoded | sqTxCoded, 0, 0, "", "", true, true}, // coded, no tone: DPL, not decoded
		{0, 0x137e, 0, "", "CSQ", true, false},            // a tone with the coded bit clear
	} {
		a := testArchive(t)
		m := mode1(t, a)
		m.b[mSqFlag] = c.flags
		m.setWord(mRxCode, c.rx)
		m.setWord(mTxCode, c.tx)
		rq, rerr := m.RxSquelch()
		tq, terr := m.TxSquelch()
		if (rerr != nil) != c.rxErr || (!c.rxErr && rq.String() != c.rxS) {
			t.Errorf("flags %#x rx %#x: %v %v", c.flags, c.rx, rq, rerr)
		}
		if (terr != nil) != c.txE || (!c.txE && tq.String() != c.txS) {
			t.Errorf("flags %#x tx %#x: %v %v", c.flags, c.tx, tq, terr)
		}
	}
}
