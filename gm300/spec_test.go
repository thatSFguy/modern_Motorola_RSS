package gm300

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestSpecTables holds the accessory and signalling tables of docs/spec/GM300.md to the code.
func TestSpecTables(t *testing.T) {
	b, err := os.ReadFile("../docs/spec/GM300.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, f := range pinFuncs {
		dir := map[bool]string{true: "output", false: "input"}[f.out]
		note := map[bool]string{true: "set by an accessory type only"}[f.preset]
		if row := fmt.Sprintf("| %s | %s | %02X | %s |", f.name, dir, f.code, note); !strings.Contains(doc, row) {
			t.Errorf("no row %s", row)
		}
	}
	for i, e := range extTypes {
		row := fmt.Sprintf("| %d | %s |", i+1, e.name)
		for j := 0; j < len(e.pins); j += 2 {
			row += fmt.Sprintf(" %02X %02X |", e.pins[j], e.pins[j+1])
		}
		if !strings.Contains(doc, row) {
			t.Errorf("no row %s", row)
		}
	}
	for _, f := range []struct {
		at   int
		text string
	}{{yACK, "ACK pretime"}, {yDOS, "DOS holdoff"}, {yPre, "Pretime"}, {yRetry, "Fixed retry wait"}, {yOpts, "PTT ID"},
		{yCall, "40 alert tone"}, {yDisp, "80 decode"}, {yHorn, "Horn/lights"}} {
		if row := fmt.Sprintf("| +%02X | %s", f.at, f.text); !strings.Contains(doc, row) {
			t.Errorf("no row %s", row)
		}
	}
	if n := len(regexp.MustCompile(`(?m)^\|.*\| (input|output) \|`).FindAllString(doc, -1)); n != len(pinFuncs) {
		t.Errorf("%d pin functions, the code has %d", n, len(pinFuncs))
	}
	if n := len(regexp.MustCompile(`(?m)^\| \d+ \|.*( [0-9A-F]{2} [0-9A-F]{2} \|){6}$`).FindAllString(doc, -1)); n != len(extTypes) {
		t.Errorf("%d accessory types, the code has %d", n, len(extTypes))
	}
}
