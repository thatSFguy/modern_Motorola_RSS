package codeplug_test

import (
	"path/filepath"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

// p1225Saves are RSS 3.2 saves of a P1225 with one setting changed
// (tools/rssvm/batch_p1225.py), each with the base it was made from and
// the same change made through mrss.
var p1225Saves = []struct {
	name, base string
	do         func(*codeplug.Codeplug) error
}{
	{"MPCT1", "MPAD", func(c *codeplug.Codeplug) error { return c.SetScanChannel(1) }},
	{"MPVX1", "MPD", modeOpt(func(o *codeplug.ModeOptions) { o.VOX = true })},
	{"MPBS1", "MPD", modeOpt(func(o *codeplug.ModeOptions) { o.BatterySaver = "Short" })},
	{"MPBS2", "MPD", modeOpt(func(o *codeplug.ModeOptions) { o.BatterySaver = "Medium" })},
	{"MPBS3", "MPD", modeOpt(func(o *codeplug.ModeOptions) { o.BatterySaver = "Long" })},
	{"MPPL1", "MPD", modeOpt(func(o *codeplug.ModeOptions) { o.PowerHigh = false })},
	{"MQVX1", "MP93", modeOpt(func(o *codeplug.ModeOptions) { o.VOX = true })},
	// RSS clears TX Inhibit on Busy when the battery saver goes on.
	{"MQBS2", "MP93", modeOpt(func(o *codeplug.ModeOptions) { o.BatterySaver = "Medium" })},

	{"MBSI", "MPD", battery(func(b *codeplug.Battery) { b.StatusIndicator = true })},
	{"MBT1", "MPD", battery(func(b *codeplug.Battery) { b.Type = "FM NiCad" })},
	{"MBT2", "MPD", battery(func(b *codeplug.Battery) { b.Type = "NiMH" })},
	{"MBT3", "MPD", battery(func(b *codeplug.Battery) { b.Type = "FM NiMH" })},
	{"MBT0", "MBT1", battery(func(b *codeplug.Battery) { b.Type = "NiCad" })},
	{"MBO0", "MPD", battery(func(b *codeplug.Battery) { b.Offset = "0.0" })},
	{"MBO1", "MPD", battery(func(b *codeplug.Battery) { b.Offset = "0.05" })},
	{"MBO3", "MPD", battery(func(b *codeplug.Battery) { b.Offset = "0.15" })},
	{"MBL0", "MPD", battery(func(b *codeplug.Battery) { b.LowBattery = "Off" })},
	{"MBL1", "MPD", battery(func(b *codeplug.Battery) { b.LowBattery = "Light" })},
	{"MBL2", "MPD", battery(func(b *codeplug.Battery) { b.LowBattery = "Tone" })},
	{"MQBT1", "MP93", battery(func(b *codeplug.Battery) { b.Type = "FM NiCad" })},
	{"MQBT2", "MP93", battery(func(b *codeplug.Battery) { b.Type = "NiMH" })},
	{"MQBT3", "MP93", battery(func(b *codeplug.Battery) { b.Type = "FM NiMH" })},
	{"MQBT0", "MQBT1", battery(func(b *codeplug.Battery) { b.Type = "NiCad" })},

	{"MWA0", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA = "Null/Opt Board Button" })},
	// RSS ticked Talkaround CSQ with the Talkaround button.
	{"MWA1", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA, w.TalkaroundCSQ = "Talkaround", true })},
	{"MWA2", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA = "Opt Board Disable" })},
	{"MWA3", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA = "Volume Set" })},
	{"MWA5", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA = "Hi/Low Power" })},
	{"MWA6", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA = "Tight/Loose Squelch" })},
	{"MWA7", "MPD", wide(func(w *codeplug.RadioWide) { w.ButtonA = "Nuisance Delete" })},
	{"MWVS", "MPD", wide(func(w *codeplug.RadioWide) { w.VoxBeep = false })},
	{"MWAC1", "MPD", wide(func(w *codeplug.RadioWide) { w.Accessories = "Headset Only" })},
	{"MWAC2", "MPD", wide(func(w *codeplug.RadioWide) { w.Accessories = "Speaker Mic" })},
}

func modeOpt(f func(*codeplug.ModeOptions)) func(*codeplug.Codeplug) error {
	return func(c *codeplug.Codeplug) error {
		o := c.Modes()[0].ModeOptions
		f(&o)
		return c.SetOptions(0, o)
	}
}

func battery(f func(*codeplug.Battery)) func(*codeplug.Codeplug) error {
	return func(c *codeplug.Codeplug) error {
		b, err := c.Battery()
		if err != nil {
			return err
		}
		f(&b)
		return c.SetBattery(b)
	}
}

func wide(f func(*codeplug.RadioWide)) func(*codeplug.Codeplug) error {
	return func(c *codeplug.Codeplug) error {
		w := c.RadioWide()
		f(&w)
		return c.SetRadioWide(w)
	}
}

// TestP1225MatchesRSS makes each change on the base through mrss and checks
// the codeplug, header included, is the one RSS saved.
func TestP1225MatchesRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_RSS_MODELS")
	n := 0
	for _, s := range p1225Saves {
		b := load(t, filepath.Join(dir, s.base))
		want := load(t, filepath.Join(dir, s.name))
		c, err := codeplug.Parse(b.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", s.base, err)
		}
		// After the Mode screen, RSS stores the squelch codes it shows: an
		// older RSS's rounding in a training archive (MP93) is redone.
		if s.name[:2] == "MQ" && s.name[:4] != "MQBT" {
			c.SetSquelch(0, c.Modes()[0].RXSq, c.Modes()[0].TXSq)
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
		n++
	}
	t.Logf("%d saves compared", n)
}
