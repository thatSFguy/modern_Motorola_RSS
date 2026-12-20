package gm300

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

func TestFreqWord(t *testing.T) {
	for _, c := range []struct {
		hz int64
		w  uint16
	}{ // seen in RSS saves (docs/gm300/CODEPLUG.md)
		{465275000, 0x30f9}, {462562500, 0xa595}, {462550000, 0x2ed8}, {462587500, 0xa599},
		{467562500, 0xa8b5}, {450000000, 0x250a}, {470000000, 0x34aa}, {465280000, 0x30fa},
	} {
		w, err := freqWord(c.hz)
		if err != nil || w != c.w {
			t.Errorf("%d Hz: got %#04x %v, want %#04x", c.hz, w, err, c.w)
		}
		if got := freqHz(c.w); got != c.hz {
			t.Errorf("%#04x: got %d Hz, want %d", c.w, got, c.hz)
		}
	}
	if _, err := freqWord(462563000); err == nil {
		t.Errorf("off-grid frequency accepted")
	}
}

func TestTPLWords(t *testing.T) {
	for _, c := range []struct {
		hz     float64
		rx, tx uint16
	}{
		{192.8, 0x09d9, 0x04ec}, {186.2, 0x0a32, 0x0519}, {179.9, 0x0a8e, 0x0547}, {173.8, 0x0aec, 0x0576},
		{162.2, 0x0bb4, 0x05da}, {136.5, 0x0de8, 0x06f4}, {97.4, 0x137e, 0x09bf},
	} {
		if got := tplHz(rxTone / float64(c.rx)); got != c.hz {
			t.Errorf("rx %#04x: %v, want %v", c.rx, got, c.hz)
		}
		if got := tplHz(txTone / float64(c.tx)); got != c.hz {
			t.Errorf("tx %#04x: %v, want %v", c.tx, got, c.hz)
		}
	}
}

// TestOracle applies each change to RSS's base save and compares with the
// file RSS saved after making the same change on its Mode screen. Set
// MRSS_GM300_ORACLE to the folder (archives/gm300-oracle: base.bin and one
// NAME.bin per change).
func TestOracle(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_GM300_ORACLE")
	read := func(name string) *Archive {
		b, err := os.ReadFile(filepath.Join(dir, name+".bin"))
		if err != nil {
			t.Fatal(err)
		}
		a, err := Decode(b)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return a
	}
	// The expected frequencies are read from the expected file's own
	// word, so no channel is written into the test.
	cases := map[string]func(m, want Mode) error{
		"tot030":     func(m, _ Mode) error { return m.SetTOT(30) },
		"tot000":     func(m, _ Mode) error { return m.SetTOT(0) },
		"bcl_y":      func(m, _ Mode) error { m.SetBCL(true); return nil },
		"local":      func(m, _ Mode) error { m.SetLocal(true); return nil },
		"rx462562":   func(m, w Mode) error { return m.SetRx(w.RxHz()) },
		"tx462562":   func(m, w Mode) error { return m.SetTx(w.TxHz()) },
		"tx45000000": func(m, w Mode) error { return m.SetTx(w.TxHz()) },
		"tx46756250": func(m, w Mode) error { return m.SetTx(w.TxHz()) },
		"tx46528750": func(m, w Mode) error { return m.SetTx(w.TxHz()) },
	}
	for _, f := range []string{"rx46255000", "rx46257500", "rx46260000", "rx46258750", "rx46256500", "rx46756250",
		"rx45000000", "rx45500000", "rx46000000", "rx46500000", "rx47000000", "rx46528750", "rx46526250", "rx46528000"} {
		cases[f] = func(m, w Mode) error { return m.SetRx(w.RxHz()) }
	}
	// 6.25 kHz-step frequencies: refused until the rule for the bits RSS
	// sometimes changes with them is known.
	refused := map[string]bool{"rx462562": true, "tx462562": true, "tx46756250": true, "tx46528750": true,
		"rx46258750": true, "rx46756250": true, "rx46528750": true, "rx46526250": true}
	for name, change := range cases {
		if _, err := os.Stat(filepath.Join(dir, name+".bin")); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		a, want := read("base"), read(name)
		m, err := a.Mode1()
		if err != nil {
			t.Fatal(err)
		}
		wm, err := want.Mode1()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := change(m, wm); err != nil {
			if refused[name] {
				continue
			}
			t.Errorf("%s: %v", name, err)
			continue
		}
		if refused[name] {
			t.Errorf("%s: a 6.25 kHz-step frequency was accepted", name)
		}
		a.Image[keyAt], a.Image[sumAt] = want.Image[keyAt], want.Image[sumAt]
		if !bytes.Equal(a.Image[:], want.Image[:]) {
			for i := range a.Image {
				if a.Image[i] != want.Image[i] {
					t.Errorf("%s: byte %#x is %#02x, RSS saved %#02x", name, i, a.Image[i], want.Image[i])
				}
			}
		}
	}
	// Decoding the squelch RSS saved.
	for name, want := range map[string]string{"base": "TPL 192.8", "rxcode_down": "TPL 186.2", "rxcode_down20": "TPL 97.4", "rxsq_down": "CSQ"} {
		m, _ := read(name).Mode1()
		q, err := m.RxSquelch()
		if err != nil || q.String() != want {
			t.Errorf("%s: Rx squelch %v %v, want %s", name, q, err, want)
		}
	}
}
