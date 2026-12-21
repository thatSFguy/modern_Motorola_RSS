package codeplug

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestSpecTables holds docs/spec to the code: every model, tone and DPL
// code is there as the code has it, and nothing more.
func TestSpecTables(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile("../docs/spec/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	files := map[Product]string{Mobile: "M1225.md", Portable: "P1225.md", Repeater: "R1225.md"}
	want := map[Product]int{}
	for _, m := range Models() {
		ch := "20/24"
		if m.MaxModes != 0 {
			ch = fmt.Sprint(m.MaxModes)
		}
		dash := func(s string) string { return strings.NewReplacer(" MHz", "", " - ", "–", "-", "–").Replace(s) }
		row := fmt.Sprintf("| %s | %02X %02X %02X | %s | %d–%d | %s | %s |", m.Number, m.Code[0], m.Code[1], m.Code[2],
			dash(m.Label), m.Band.Lo/1e6, m.Band.Hi/1e6, ch, dash(m.Power))
		if !strings.Contains(read(files[m.Product]), row) {
			t.Errorf("%s has no row %s", files[m.Product], row)
		}
		want[m.Product]++
	}
	for p, f := range files {
		if n := len(regexp.MustCompile(`(?m)^\| [MP]\d\d\w{9} \|`).FindAllString(read(f), -1)); n != want[p] {
			t.Errorf("%s lists %d models, the code %d", f, n, want[p])
		}
	}

	common := read("1225-common.md")
	var got []string
	for _, m := range regexp.MustCompile(`(\d+\.\d) (\w\w)(\*?)`).FindAllStringSubmatch(between(t, common, "The 42 TPL tones", "The DPL codes:"), -1) {
		got = append(got, strings.Join(m[1:], " "))
	}
	var tones []string
	for _, x := range TPL {
		star := ""
		if rxTPLBitCodes[x.Code] {
			star = "*"
		}
		tones = append(tones, fmt.Sprintf("%.1f %s %s", x.Hz, x.Code, star))
	}
	if strings.Join(got, ",") != strings.Join(tones, ",") {
		t.Errorf("TPL tones in 1225-common.md:\n%v\nin the code:\n%v", got, tones)
	}
	if got := strings.Fields(between(t, common, "The DPL codes:", "### Synthesizer")); strings.Join(got, " ") != strings.Join(DPL, " ") {
		t.Errorf("DPL codes in 1225-common.md:\n%v\nin the code:\n%v", got, DPL)
	}
}

// between is the text of s after a and before b.
func between(t *testing.T, s, a, b string) string {
	t.Helper()
	_, s, ok := strings.Cut(s, a)
	s, _, ok2 := strings.Cut(s, b)
	if !ok || !ok2 {
		t.Fatalf("no text between %q and %q", a, b)
	}
	return s
}
