package codeplug_test

import (
	"bytes"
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
		if filepath.Base(f) == "MREAD" {
			continue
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
		if strings.Contains(want.ButtonA+want.ButtonB+want.ButtonC, "Talkaround") {
			continue // needs the talkaround table: RSS only for now
		}
		mine := base.Codeplug
		mc, _ := codeplug.Parse(mine[:])
		if err := mc.SetRadioWide(want); err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
			continue
		}
		if !bytes.Equal(mine[0x13:0x6c], rss.Codeplug[0x13:0x6c]) {
			t.Errorf("%s: radio-wide bytes\n mrss % x\n  RSS % x", filepath.Base(f), mine[0x13:0x6c], rss.Codeplug[0x13:0x6c])
		}
		n++
	}
	t.Logf("%d archives match RSS", n)
}
