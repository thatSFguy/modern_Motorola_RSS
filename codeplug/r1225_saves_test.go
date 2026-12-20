package codeplug_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

// r1225Saves are RSS 3.2 saves of Motorola's R1225 training archive (MR44,
// M44GRC90C2AA) with one setting changed (tools/rssvm/batch_r1225.py),
// each with the same change made through mrss.
var r1225Saves = []struct {
	name, base string
	do         func(*codeplug.Codeplug) error
}{
	{"RAL2", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "9" })},
	{"RAL3", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "7" })},
	{"RAL4", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "70" })},
	{"RAL5", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "99" })},
	{"RAL6", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "00" })},
	{"RAL7", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "" })},
	{"RAL8", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptAlias = "45" })},
	{"RTO1", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptTOT = 30 })},
	{"RTO2", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptTOT = 255 })},
	{"RTO3", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.RptTOT = 1 })},
	{"RXP1", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.XPand = true })},
	{"RPL1", "MR44", rptMode(func(o *codeplug.ModeOptions) { o.PowerHigh = false })},
	{"RADD", "MR44", func(c *codeplug.Codeplug) error { _, err := c.AddMode(); return err }},
	{"RA45", "RADD", func(c *codeplug.Codeplug) error {
		o := c.Modes()[1].ModeOptions
		o.RptAlias, o.RptTOT = "45", 9
		return c.SetOptions(1, o)
	}},
	{"RDL1", "RA45", func(c *codeplug.Codeplug) error { return c.DeleteMode(0) }},
	{"RNAR", "MR44", func(c *codeplug.Codeplug) error { return c.SetNarrow(0, true) }},
	// Squelch: RSS's save decoded by mrss and set on the base again.
	{"RSQ1", "MR44", resquelch("RSQ1")},
	{"RSQ2", "MR44", resquelch("RSQ2")},

	{"RWPM", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.Monitor = true })},
	{"RWUM", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.AndStd = true })},
	{"RWOM0", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.Operation = "Base-Station" })},
	{"RWOM2", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.Operation = "Bi-Directional Repeater" })},
	{"RWOM3", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.Operation = "Linked Repeater" })},
	{"RWOM4", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.Operation = "Repeater w/Ext Controller" })},
	{"RWOMU", "RWOM0", rptWide(func(r *codeplug.RepeaterWide) { r.Operation = "Uni-Directional Repeater" })},
	{"RWE6X", "RWE6", rptWide(func(r *codeplug.RepeaterWide) { r.CWID = false })},
	{"RWE6", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.CWID = true })},
	{"RCF0", "RWE6", cwid(func(w *codeplug.CWID) { w.Frequency = 750 })},
	{"RCF1", "RWE6", cwid(func(w *codeplug.CWID) { w.Frequency = 1000 })},
	{"RCF2", "RWE6", cwid(func(w *codeplug.CWID) { w.Frequency = 1250 })},
	{"RCOA", "RWE6", cwid(func(w *codeplug.CWID) { w.Operation = "Always" })},
	{"RCT1", "RWE6", cwid(func(w *codeplug.CWID) { w.Text = "ab1cd" })},
	{"RCT2", "RWE6", cwid(func(w *codeplug.CWID) { w.Text = "W/1234567890" })},
	{"RCI10", "RWE6", cwid(func(w *codeplug.CWID) { w.Interval = 10 })},
	{"RCSM", "RWE6", cwid(func(w *codeplug.CWID) { w.SpeakerMuted = true })},
	{"RCPL", "RWE6", cwid(func(w *codeplug.CWID) { w.PLStrip = true })},
	{"RCIP", "RWE6", cwid(func(w *codeplug.CWID) { w.Interruptible = false })},
	{"RWAF", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.AudioFlat = true })},
	{"RWE5", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.Handset = true })},
	{"RWE7", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.CourtesyBeep = true })},
	{"RWE8", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.PermanentOnHook = true })},
	{"RWE9", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.SpeakerMute = true })},
	{"RWE10", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.FlatTxDPL = false })},
	{"RWH1", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.HangTime = 1 })},
	{"RWH2", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.HangTime = 2 })},
	{"RWH4", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.HangTime = 4 })},
	{"RWHE", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.HangTime = 7 })},
	{"RWRN", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.RptEnButton = "Null/Opt Board Button" })},
	{"RWB1", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.BoardType = "Simple SelCall" })},
	{"RWB2", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.BoardType = "Simple Decoder Code" })},
	{"RWB3", "MR44", rptWide(func(r *codeplug.RepeaterWide) { r.BoardType = "Full Serial Interface" })},
}

func rptMode(f func(*codeplug.ModeOptions)) func(*codeplug.Codeplug) error {
	return func(c *codeplug.Codeplug) error {
		o := c.Modes()[0].ModeOptions
		f(&o)
		return c.SetOptions(0, o)
	}
}

func rptWide(f func(*codeplug.RepeaterWide)) func(*codeplug.Codeplug) error {
	return func(c *codeplug.Codeplug) error {
		r, err := c.RepeaterWide()
		if err != nil {
			return err
		}
		f(&r)
		return c.SetRepeaterWide(r)
	}
}

var loadSave func(string) *archive.Archive

// resquelch sets mode 1's squelch to what mrss reads in RSS's save NAME.
func resquelch(name string) func(*codeplug.Codeplug) error {
	return func(c *codeplug.Codeplug) error {
		w, err := codeplug.Parse(loadSave(name).Codeplug[:])
		if err != nil {
			return err
		}
		m := w.Modes()[0]
		return c.SetSquelch(0, m.RXSq, m.TXSq)
	}
}

func cwid(f func(*codeplug.CWID)) func(*codeplug.Codeplug) error {
	return rptWide(func(r *codeplug.RepeaterWide) {
		w := *r.CWIDSettings
		f(&w)
		r.CWIDSettings = &w
	})
}

// TestR1225MatchesRSS makes each change on the base through mrss and checks
// the codeplug, header included, is the one RSS saved.
func TestR1225MatchesRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_RSS_MODELS")
	loadSave = func(n string) *archive.Archive { return load(t, filepath.Join(dir, n)) }
	for _, s := range r1225Saves {
		b := load(t, filepath.Join(dir, s.base))
		want := load(t, filepath.Join(dir, s.name))
		c, err := codeplug.Parse(b.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", s.base, err)
		}
		if err := s.do(c); err != nil {
			t.Errorf("%s: %v", s.name, err)
			continue
		}
		for i := 0x13; i < len(b.Codeplug); i++ {
			if b.Codeplug[i] != want.Codeplug[i] {
				t.Errorf("%s: codeplug %#03x is %02x, RSS saved %02x", s.name, i, b.Codeplug[i], want.Codeplug[i])
			}
		}
	}
	t.Logf("%d saves compared", len(r1225Saves))
}

// TestTonesMatchRSS replays RSS's tone saves (batch_r1225.py): each RX
// (or, for RX…, TX) TPL tone set on mode 1 of the R1225 (R…, base MR44)
// or the M1225 (M…, base MM43). They show byte 11 bit 0x08 follows the
// tone. Names ending in Hz×10 (RY, MY, RZ, RX) must decode to that tone.
func TestTonesMatchRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_RSS_MODELS")
	loadSave = func(n string) *archive.Archive { return load(t, filepath.Join(dir, n)) }
	names, _ := filepath.Glob(filepath.Join(dir, "[RM][TYZX][0-9]*"))
	names = append(names, filepath.Join(dir, "RSQ8"), filepath.Join(dir, "RSQ9"))
	n := 0
	for _, p := range names {
		name := filepath.Base(p)
		base := map[byte]string{'R': "MR44", 'M': "MM43"}[name[0]]
		b := load(t, filepath.Join(dir, base))
		want := load(t, p)
		c, err := codeplug.Parse(b.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", base, err)
		}
		if strings.ContainsRune("YZX", rune(name[1])) {
			w, err := codeplug.Parse(want.Codeplug[:])
			if err != nil {
				t.Fatal(err)
			}
			sq := w.Modes()[0].RXSq
			if name[1] == 'X' {
				sq = w.Modes()[0].TXSq
			}
			if hz, _ := strconv.Atoi(name[2:]); sq.Type != "TPL" || int(sq.Tone*10+0.5) != hz {
				t.Errorf("%s reads as %v", name, sq)
			}
		}
		if err := resquelch(name)(c); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for i := 0x13; i < len(b.Codeplug); i++ {
			if b.Codeplug[i] != want.Codeplug[i] {
				t.Errorf("%s: codeplug %#03x is %02x, RSS saved %02x", name, i, b.Codeplug[i], want.Codeplug[i])
			}
		}
		n++
	}
	if n < 40 {
		t.Errorf("only %d tone saves", n)
	}
	t.Logf("%d tone saves compared", n)
}
