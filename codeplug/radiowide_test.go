package codeplug_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

func load(t *testing.T, path string) *archive.Archive {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := archive.Decode(b)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return a
}

// wideSaves are RSS 3.2 saves with one Radio Wide field changed from
// MREAD (tools/rssvm/batch_m1225.py, group wide; MS1 and MT15 are older).
var wideSaves = []string{
	"MA0", "MA2", "MAV", "MAM", "MAP", "MB0", "MBV", "MCB0", "MCM", "MNOBTN", // option buttons
	"MA2C",                      // Talkaround, its CSQ off
	"MSCN", "MS1", "MUM", "MSU", // scan button, unmute, start-up power
	"MT15", "MTO0", "MTO255", "MRK", "MHS", // time-out timer, rekey, handset
	"MGRN", "MCH20", "MMON", "MMO2", "MBD1", "MBD2", "MBD3", // colour, channels, power up, option board
}

// TestRadioWideMatchesRSS replays wideSaves: mrss, told the settings RSS
// shows, must write the same codeplug. The archives carry a radio's serial
// number, so they are not in the repo: set MRSS_RSS_ARCHIVES to a folder
// holding MREAD and the others. A save that is missing fails the test.
func TestRadioWideMatchesRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_RSS_ARCHIVES")
	base := load(t, filepath.Join(dir, "MREAD"))
	baseWide := func() codeplug.RadioWide {
		c, err := codeplug.Parse(base.Codeplug[:])
		if err != nil {
			t.Fatal(err)
		}
		return c.RadioWide()
	}()
	n := 0
	for _, name := range wideSaves {
		f := filepath.Join(dir, name)
		if !exists(f) {
			t.Errorf("%s: missing; make it with tools/rssvm/batch_m1225.py", name)
			continue
		}
		rss := load(t, f)
		c, err := codeplug.Parse(rss.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := c.RadioWide()
		if want == baseWide {
			t.Errorf("%s: no Radio Wide field differs from MREAD: the save did not take", name)
		}
		for _, v := range []string{want.ButtonA, want.ButtonB, want.ButtonC, want.ScanButton, want.BoardType} {
			if strings.HasPrefix(v, "unknown") {
				t.Errorf("%s: %s", name, v)
			}
		}
		mine := base.Codeplug
		mc, _ := codeplug.Parse(mine[:])
		if err := mc.SetRadioWide(want); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		same(t, name, mine[:], rss.Codeplug[:])
		n++
	}
	t.Logf("%d saves replayed", n)

	// With Talkaround on (MA2): mode 6 retuned (MA2R); and button A set back
	// to Hi/Low Power, by four routes through RSS's list and screens, which
	// all leave the modes' VCO bits (MA2N, MA2X, MA2D, MA2M). MA2F retunes
	// mode 6 after that. The new frequency is taken from RSS's save.
	step := func(from, name string, do func(c, rss *codeplug.Codeplug) error) {
		t.Helper()
		got, rss := load(t, filepath.Join(dir, from)).Codeplug, load(t, filepath.Join(dir, name)).Codeplug
		c, err := codeplug.Parse(got[:])
		if err != nil {
			t.Fatal(err)
		}
		rc, err := codeplug.Parse(rss[:])
		if err != nil {
			t.Fatal(err)
		}
		if err := do(c, rc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		same(t, name, got[:], rss[:])
	}
	retune := func(c, rss *codeplug.Codeplug) error {
		m := rss.Modes()[5]
		if m.RX == c.Modes()[5].RX {
			t.Error("mode 6 was not retuned in RSS's save")
		}
		return c.SetFreq(5, m.RX, m.TX)
	}
	buttonA := func(name string, csq bool) func(c, _ *codeplug.Codeplug) error {
		return func(c, _ *codeplug.Codeplug) error {
			w := c.RadioWide()
			w.ButtonA, w.TalkaroundCSQ = name, csq
			return c.SetRadioWide(w)
		}
	}
	step("MA2", "MA2R", retune)
	for _, n := range []string{"MA2N", "MA2X", "MA2D", "MA2M"} {
		step("MA2", n, buttonA("Hi/Low Power", false))
	}
	step("MA2N", "MA2F", retune)
	// MA3 is Volume Set, reached by arrowing past Talkaround in the open
	// list: RSS applied that on the way, and its VCO bits stayed.
	step("MREAD", "MA3", func(c, rss *codeplug.Codeplug) error {
		if err := buttonA("Talkaround", true)(c, rss); err != nil {
			return err
		}
		return buttonA("Volume Set", false)(c, rss)
	})
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// same compares two codeplugs from 0x13 on: 0x10 and 0x12 are the
// archive's scrambling key and header sum, set when it is saved.
func same(t *testing.T, name string, got, want []byte) {
	t.Helper()
	for i := 0x13; i < len(want); i++ {
		if got[i] != want[i] {
			t.Errorf("%s: codeplug %#03x is %02x, RSS saved %02x", name, i, got[i], want[i])
		}
	}
}

// TestModesMatchRSS replays RSS 3.2's Add, Delete and Copy on the Mode
// screen; see TestRadioWideMatchesRSS for MRSS_RSS_ARCHIVES.
func TestModesMatchRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_RSS_ARCHIVES")
	cases := []struct {
		base, want string
		do         func(*codeplug.Codeplug) error
	}{
		{"MREAD", "MADD", func(c *codeplug.Codeplug) error { _, err := c.AddMode(); return err }},
		{"MREAD", "MADDC", func(c *codeplug.Codeplug) error {
			if err := c.CopyMode(5, 0); err != nil {
				return err
			}
			_, err := c.AddMode()
			return err
		}},
		{"MREAD", "MDEL", func(c *codeplug.Codeplug) error { return c.DeleteMode(6) }},
		{"MREAD", "MCPY", func(c *codeplug.Codeplug) error { return c.CopyMode(5, 8) }},
		{"MA2", "MTADD", func(c *codeplug.Codeplug) error { _, err := c.AddMode(); return err }},
		{"MA2", "MTDEL", func(c *codeplug.Codeplug) error { return c.DeleteMode(6) }},
		// Mode 14 (added, Display Default) set to Alias: RSS picks SIMPLEX.
		{"MADD", "MALIAS", func(c *codeplug.Codeplug) error { return c.SetModeAlias(13, 14) }},
		// Mode 13 set to Display Default, then to mode 12's alias: its own alias is dropped.
		{"MADD", "MALIAS2", func(c *codeplug.Codeplug) error { return c.SetModeAlias(12, -1) }},
		{"MADD", "MALIAS3", func(c *codeplug.Codeplug) error { return c.SetModeAlias(12, 12) }},
	}
	// Mode 1's squelch and options, one change per RSS save. MQ: RX,
	// MT: TX, MC: options (MC2 and MC3 were saves that changed nothing).
	csq := codeplug.Squelch{Type: "CSQ"}
	tpl := func(hz float64) codeplug.Squelch { return codeplug.Squelch{Type: "TPL", Tone: hz} }
	dpl := func(code string) codeplug.Squelch { return codeplug.Squelch{Type: "DPL", Code: code} }
	inv := func(code string) codeplug.Squelch { return codeplug.Squelch{Type: "INV.DPL", Code: code} }
	sq := func(rx, tx codeplug.Squelch) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error { return c.SetSquelch(0, rx, tx) }
	}
	opt := func(f func(*codeplug.ModeOptions)) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error {
			o := c.Modes()[0].ModeOptions
			f(&o)
			return c.SetOptions(0, o)
		}
	}
	both := func(a, b func(*codeplug.Codeplug) error) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error {
			if err := a(c); err != nil {
				return err
			}
			return b(c)
		}
	}
	cases = append(cases, []struct {
		base, want string
		do         func(*codeplug.Codeplug) error
	}{
		{"MREAD", "MQ1", sq(tpl(67), csq)},
		{"MREAD", "MQ2", sq(tpl(69.3), csq)},
		{"MREAD", "MQ3", sq(dpl("023"), csq)},
		{"MREAD", "MQ4", sq(dpl("043"), csq)},
		{"MREAD", "MQ5", sq(inv("023"), csq)},
		{"MREAD", "MQ7", sq(dpl("143"), csq)},
		{"MREAD", "MT1", sq(csq, tpl(67))},
		{"MREAD", "MT2", sq(csq, dpl("023"))},
		{"MREAD", "MT3", sq(csq, inv("023"))},
		{"MREAD", "MT4", sq(dpl("754"), csq)},
		{"MREAD", "MT5", sq(csq, dpl("754"))},
		{"MREAD", "MT6", sq(csq, tpl(107.2))},
		{"MREAD", "MT7", sq(tpl(107.2), csq)},
		{"MREAD", "MC4", opt(func(o *codeplug.ModeOptions) { o.BusyInhibit = true })},
		{"MREAD", "MC5", opt(func(o *codeplug.ModeOptions) { o.XPand = true })},
		{"MREAD", "MC6", both(sq(tpl(67), csq), opt(func(o *codeplug.ModeOptions) { o.XPand = true }))},
		{"MNOBTN", "MC7", opt(func(o *codeplug.ModeOptions) { o.Local = true })},
		{"MNOBTN", "MC8", opt(func(o *codeplug.ModeOptions) { o.PowerHigh = false })},
		{"MREAD", "MC9", both(sq(tpl(67), csq), opt(func(o *codeplug.ModeOptions) { o.BusyInhibit = true }))},
		{"MREAD", "MCA", both(sq(csq, dpl("023")), opt(func(o *codeplug.ModeOptions) { o.BusyInhibit = true }))},
	}...)
	// The Scan screen, from MS1 (scan button Scan/NuisDel/Prog, list 1 and 3).
	scan := func(f func(*codeplug.Scan)) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error {
			s := c.Scan()
			f(&s)
			return c.SetScan(s)
		}
	}
	list := func(s *codeplug.Scan, m ...int) { s.List = append(s.List, m...) }
	cases = append(cases, []struct {
		base, want string
		do         func(*codeplug.Codeplug) error
	}{
		{"MS1", "MS0", scan(func(s *codeplug.Scan) {})},
		{"MS1", "MSA", scan(func(s *codeplug.Scan) { s.TalkBack = true })},
		{"MS1", "MSB", scan(func(s *codeplug.Scan) { s.ActiveTone = true })},
		{"MS1", "MSC", scan(func(s *codeplug.Scan) { s.Priority = "Single Priority" })},
		{"MS1", "MSE", scan(func(s *codeplug.Scan) { s.HangTime = 2 })},
		{"MS1", "MH1", scan(func(s *codeplug.Scan) { s.HangTime = 0.1 })},
		{"MS1", "MH2", scan(func(s *codeplug.Scan) { s.HangTime = 4 })},
		{"MS1", "MP1", both(scan(func(s *codeplug.Scan) { s.Priority = "Single Priority" }),
			scan(func(s *codeplug.Scan) { s.PriorityMode = 2 }))},
		{"MS1", "MP3", scan(func(s *codeplug.Scan) { s.Priority = "Single Priority" })},
		{"MS1", "ML2", scan(func(s *codeplug.Scan) { list(s, 2) })},
		{"MS1", "ML9", scan(func(s *codeplug.Scan) { list(s, 9) })},
		{"MS1", "MLD", scan(func(s *codeplug.Scan) { list(s, 13) })},
		{"MS1", "MLA", scan(func(s *codeplug.Scan) { s.List = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13} })},
		{"MLA", "MDP", scan(func(s *codeplug.Scan) { s.Priority = "Dual Priority" })},
		{"MDP", "MPT", scan(func(s *codeplug.Scan) { s.PriorityTone = true })},
		{"MDP", "MPR", scan(func(s *codeplug.Scan) { s.SampleRate = 2 })},
		// Arrowing to 3 chose 2 on the way; RSS took both off the list.
		{"MDP", "MPC", both(scan(func(s *codeplug.Scan) { s.PriorityMode = 2 }), scan(func(s *codeplug.Scan) { s.PriorityMode = 3 }))},
		{"MDP", "MNP", scan(func(s *codeplug.Scan) { s.Priority = "Non-priority" })},
		{"ML2", "MDQ", scan(func(s *codeplug.Scan) { s.Priority = "Dual Priority" })},
	}...)
	// External Accessories, from MREAD (General I/O, all pins Null). RSS
	// rewrites the power-up delay (2.5 s: 0x97 -> 0x98) whenever focus
	// passes through it; retype covers the saves where that happened.
	acc := func(f func(*codeplug.Accessories)) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error {
			a := c.Accessories()
			f(&a)
			return c.SetAccessories(a)
		}
	}
	retype := both(acc(func(a *codeplug.Accessories) { a.PowerUpDelay = 0 + 2.6 }),
		acc(func(a *codeplug.Accessories) { a.PowerUpDelay = 2.5 }))
	pin := func(i int, f func(*codeplug.Pin)) func(*codeplug.Codeplug) error {
		return both(retype, acc(func(a *codeplug.Accessories) { f(&a.Pins[i]) }))
	}
	fn := func(i int, name string) func(*codeplug.Codeplug) error {
		return pin(i, func(p *codeplug.Pin) { p.Function = name })
	}
	cases = append(cases, []struct {
		base, want string
		do         func(*codeplug.Codeplug) error
	}{
		{"MREAD", "ME1", acc(func(a *codeplug.Accessories) { a.Type = "Remote" })},
		// Time-out timer and accessories changed together.
		{"MREAD", "MRSSREM", both(func(c *codeplug.Codeplug) error { return c.SetTOT(15) },
			both(retype, acc(func(a *codeplug.Accessories) { a.Type, a.RXUnmuted = "Remote", true })))},
		{"MREAD", "ME2", acc(func(a *codeplug.Accessories) { a.PowerUpDelay = 3 })},
		{"MREAD", "ME3", both(retype, acc(func(a *codeplug.Accessories) { a.RXUnmuted = true }))},
		{"MREAD", "ME4", both(retype, acc(func(a *codeplug.Accessories) { a.ExtMic = false }))},
		{"MREAD", "ME5", both(retype, acc(func(a *codeplug.Accessories) { a.TXPost = true }))},
		{"MREAD", "ME6", fn(0, "External Alarm")},
		{"MREAD", "ME7", retype},
		{"MREAD", "MX01", fn(0, "PL/DPL - CSQ Detect")},
		{"MREAD", "MX02", fn(0, "CSQ Detect")},
		{"MREAD", "MX03", pin(0, func(p *codeplug.Pin) { p.ActiveHigh = false })},
		{"MREAD", "MX04", fn(1, "External PTT")},
		{"MREAD", "MX05", fn(1, "Public Address")},
		{"MREAD", "MX06", pin(1, func(p *codeplug.Pin) { p.Debounce = true })},
		{"MREAD", "MX07", pin(1, func(p *codeplug.Pin) { p.ActiveHigh = true })},
		{"MREAD", "MX08", fn(2, "External Alarm")},
		{"MREAD", "MX09", pin(2, func(p *codeplug.Pin) { p.Output = false })},
		{"MREAD", "MX10", pin(2, func(p *codeplug.Pin) { p.ActiveHigh = true })},
		{"MREAD", "MX11", fn(3, "External PTT")},
		{"MREAD", "MX12", pin(3, func(p *codeplug.Pin) { p.Debounce = true })},
		{"MREAD", "MX13", pin(3, func(p *codeplug.Pin) { p.ActiveHigh = true })},
		{"MREAD", "MX14", fn(4, "External PTT")},
		{"MREAD", "MX15", pin(4, func(p *codeplug.Pin) { p.Output = true })},
		{"MREAD", "MX16", pin(4, func(p *codeplug.Pin) { p.Debounce = true })},
		{"MREAD", "MX17", pin(4, func(p *codeplug.Pin) { p.ActiveHigh = true })},
		{"MREAD", "MX18", fn(5, "I/O Hook")},
		{"MREAD", "MX19", pin(5, func(p *codeplug.Pin) { p.Output = true })},
		{"MREAD", "MX20", pin(5, func(p *codeplug.Pin) { p.Debounce = true })},
		{"MREAD", "MX21", pin(5, func(p *codeplug.Pin) { p.ActiveHigh = true })},
		{"MREAD", "MY8", acc(func(a *codeplug.Accessories) { a.Type = "Phone Patch" })},
		{"MREAD", "MY9", acc(func(a *codeplug.Accessories) { a.Type = "Public Address" })},
		// A new type replaces every pin with its preset, custom or not.
		{"MY8", "MZ1", acc(func(a *codeplug.Accessories) { a.Type = "General I/O" })},
		{"MCUST", "MZ2", acc(func(a *codeplug.Accessories) { a.Type = "Remote" })},
		{"MCUST", "MZ3", acc(func(a *codeplug.Accessories) {})},
	}...)
	// Phone list (F7). RSS's Add makes 0123456789, shown as Phone Entry.
	ph := func(f func([]codeplug.Phone) []codeplug.Phone) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error { return c.SetPhones(f(c.Phones())) }
	}
	set := func(i int, f func(*codeplug.Phone)) func(*codeplug.Codeplug) error {
		return ph(func(l []codeplug.Phone) []codeplug.Phone { f(&l[i]); return l })
	}
	sg := func(f func(*codeplug.DTMF)) func(*codeplug.Codeplug) error {
		return func(c *codeplug.Codeplug) error {
			l := c.Signalling()
			if len(l) != 1 {
				return fmt.Errorf("%d systems", len(l))
			}
			f(&l[0])
			return c.SetSignalling(0, l[0])
		}
	}
	def := codeplug.Phone{Number: "0123456789", Show: "Phone Entry"}
	cases = append(cases, []struct {
		base, want string
		do         func(*codeplug.Codeplug) error
	}{
		{"MREAD", "MPH3", ph(func([]codeplug.Phone) []codeplug.Phone { return []codeplug.Phone{def, def, def} })},
		{"MPH3", "MP0", ph(func([]codeplug.Phone) []codeplug.Phone { return nil })},
		{"MPH3", "MPA", set(0, func(p *codeplug.Phone) { p.Number = "5551234" })},
		{"MPH3", "MPD", set(0, func(p *codeplug.Phone) { p.Number = "12" })},
		{"MPH3", "MPS", set(0, func(p *codeplug.Phone) { p.Number = "*12#" })},
		{"MPH3", "MPF", set(0, func(p *codeplug.Phone) { p.Number = "1234567890123456" })},
		{"MPH3", "MPN", set(0, func(p *codeplug.Phone) { p.Show, p.Alias = "Alias", 1 })},
		{"MPH3", "MPB2", set(0, func(p *codeplug.Phone) { p.Show, p.Alias = "Alias", 0 })},
		{"MPH3", "MPN3", set(0, func(p *codeplug.Phone) { p.Show = "Phone Num" })},
		{"MPH3", "MPN4", set(1, func(p *codeplug.Phone) { p.Show = "Phone Num" })},
		{"MPH3", "MPE", ph(func(l []codeplug.Phone) []codeplug.Phone { return l[:2] })},
		// Signalling (F6): MM-RADIO's one DTMF/PHONE system.
		{"MM-RADIO", "SG2", sg(func(d *codeplug.DTMF) { d.Sidetone = true })},
		{"MM-RADIO", "SG3", sg(func(d *codeplug.DTMF) { d.ShortSidetone = true })},
		{"MM-RADIO", "SG4", sg(func(d *codeplug.DTMF) { d.AutoMonitor = true })},
		{"MM-RADIO", "SGC", sg(func(d *codeplug.DTMF) { d.NoOverrideBCL = false })},
		{"MM-RADIO", "SGD", sg(func(d *codeplug.DTMF) { d.Duration = 0 })},
		{"MM-RADIO", "SG7", sg(func(d *codeplug.DTMF) { d.Duration = 0.0825 })},
		{"MM-RADIO", "SGE", sg(func(d *codeplug.DTMF) { d.Interval = 0.0825 })},
		{"MM-RADIO", "SGF", sg(func(d *codeplug.DTMF) { d.Pretime = 0.5115 })},
		{"MM-RADIO", "SGG", sg(func(d *codeplug.DTMF) { d.Pause = 2.013 })},
		{"MM-RADIO", "SGH", sg(func(d *codeplug.DTMF) { d.Access = "12*#0" })},
		{"MM-RADIO", "SGI", sg(func(d *codeplug.DTMF) { d.Deaccess = "9" })},
		{"MM-RADIO", "SGM", func(c *codeplug.Codeplug) error { return c.SetPhoneSys(0, 1) }},
		{"MREAD", "MPMAX", ph(func([]codeplug.Phone) []codeplug.Phone {
			l := make([]codeplug.Phone, codeplug.MaxPhones)
			for i := range l {
				l[i] = def
			}
			return l
		})},
	}...)
	for _, k := range cases {
		if !exists(filepath.Join(dir, k.want)) {
			t.Errorf("%s: missing; make it with tools/rssvm/batch_m1225.py", k.want)
			continue
		}
		got := load(t, filepath.Join(dir, k.base)).Codeplug
		c, err := codeplug.Parse(got[:])
		if err != nil {
			t.Fatal(err)
		}
		if err := k.do(c); err != nil {
			t.Errorf("%s: %v", k.want, err)
			continue
		}
		same(t, k.want, got[:], load(t, filepath.Join(dir, k.want)).Codeplug[:])
	}
}
