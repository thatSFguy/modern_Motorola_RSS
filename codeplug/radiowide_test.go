package codeplug_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modernize_Motorola_RSS/archive"
	"github.com/thatSFguy/modernize_Motorola_RSS/codeplug"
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

// TestRadioWideMatchesRSS replays archives RSS 3.2 saved, each with one
// Radio Wide field changed from MREAD: mrss, told the same settings,
// must write the same radio-wide bytes. The archives carry a radio's
// serial number, so they are not in the repo: set MRSS_RSS_ARCHIVES to
// a folder holding MREAD and the others.
func TestRadioWideMatchesRSS(t *testing.T) {
	dir := os.Getenv("MRSS_RSS_ARCHIVES")
	if dir == "" {
		t.Skip("MRSS_RSS_ARCHIVES not set")
	}
	base := load(t, filepath.Join(dir, "MREAD"))
	files, _ := filepath.Glob(filepath.Join(dir, "M*"))
	n := 0
	for _, f := range files {
		switch filepath.Base(f) {
		case "MREAD", "MA2R", "MADD", "MADD6", "MADDC", "MDEL", "MCPY", "MTADD", "MTDEL", "MALIAS", "MALIAS2", "MALIAS3":
			continue // these change modes too: see TestModesMatchRSS
		}
		rss := load(t, f)
		if rss.Serial() != base.Serial() {
			continue
		}
		c, err := codeplug.Parse(rss.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		want := c.RadioWide()
		for _, v := range []string{want.ButtonA, want.ButtonB, want.ButtonC, want.ScanButton, want.BoardType} {
			if strings.HasPrefix(v, "unknown") {
				t.Errorf("%s: %s", filepath.Base(f), v)
			}
		}
		mine := base.Codeplug
		mc, _ := codeplug.Parse(mine[:])
		if err := mc.SetRadioWide(want); err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
			continue
		}
		same(t, filepath.Base(f), mine[:], rss.Codeplug[:])
		n++
	}
	t.Logf("%d archives match RSS", n)

	// With Talkaround on (MA2), RSS retuned mode 6 (MA2R)
	// and, separately, set button A back to Hi/Low Power (MA2X).
	ta := load(t, filepath.Join(dir, "MA2"))
	if r := filepath.Join(dir, "MA2R"); exists(r) {
		got := ta.Codeplug
		c, _ := codeplug.Parse(got[:])
		if err := c.SetFreq(5, 151_880_000, 151_820_000); err != nil {
			t.Fatal(err)
		}
		same(t, "MA2R", got[:], load(t, r).Codeplug[:])
	}
	if r := filepath.Join(dir, "MA2X"); exists(r) {
		got := ta.Codeplug
		c, _ := codeplug.Parse(got[:])
		w := c.RadioWide()
		w.ButtonA, w.TalkaroundCSQ = "Hi/Low Power", false
		if err := c.SetRadioWide(w); err != nil {
			t.Fatal(err)
		}
		same(t, "MA2X", got[:], load(t, r).Codeplug[:])
	}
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
	dir := os.Getenv("MRSS_RSS_ARCHIVES")
	if dir == "" {
		t.Skip("MRSS_RSS_ARCHIVES not set")
	}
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
	for _, k := range cases {
		if !exists(filepath.Join(dir, k.want)) {
			t.Logf("%s: not there, skipped", k.want)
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
