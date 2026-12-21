package gm300

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// The utility a save used, as its screen shows it.
func runUtility(t *testing.T, a *Archive, s string) error {
	n := func(label string) int { return int(num(t, shown(t, s, label))) }
	switch u := shown(t, s, "UTILITY"); u {
	case "COPY MODE":
		return a.CopyMode(n("Mode To Copy From"), n("Mode To Copy To"), shown(t, s, "Copy Scan List") == "Y")
	case "MOVE MODE":
		return a.MoveMode(n("Mode To Move"), n("Insert At Mode"))
	case "DELETE MODE":
		return a.DeleteMode(n("Mode To Delete"))
	default:
		return fmt.Errorf("utility %q", u)
	}
}

// shownList is the scan list on a MODE SLAVED SCAN LIST screen.
func shownList(s string) (l []int) {
	for _, r := range scanRow.FindAllStringSubmatch(s, -1) {
		var n int
		fmt.Sscan(r[1], &n)
		l = append(l, n)
	}
	return l
}

// TestModeOpsMatchRSS repeats the scan lists and mode utilities of RSS's
// saves (batch_modes.py: those with extra screens).
func TestModeOpsMatchRSS(t *testing.T) {
	load, saves := oracle(t)
	n := 0
	for _, l := range saves {
		if !strings.HasPrefix(l.Name, "mm_") || len(l.Extra) == 0 {
			continue
		}
		a, want := load("base"), load(l.Name)
		for i := 1; i < 4; i++ {
			if err := a.AddMode(i, 1, i+1); err != nil {
				t.Fatal(err)
			}
		}
		// the modes as batch_modes.py set them before the utility
		ms, err := a.Modes()
		if err != nil {
			t.Fatal(err)
		}
		utility := strings.Contains(l.Extra[len(l.Extra)-1], "MODE UTILITY")
		for i := range ms {
			if utility {
				ms[i].TOT = 10 * (i + 1)
			}
			if utility || i > 0 {
				ms[i].Rx = 454_000_000 + int64(i)*1_000_000
			}
		}
		for _, x := range l.Extra {
			if strings.Contains(x, "SLAVED SCAN LIST") {
				var m int
				fmt.Sscan(strings.TrimSpace(x[strings.Index(x, "MODE 0")+5:]), &m)
				ms[m-1].ScanList = shownList(x)
			}
		}
		for i, m := range ms {
			if err := a.SetMode(i, m); err != nil {
				t.Fatal(err)
			}
		}
		if utility {
			if err := runUtility(t, a, l.Extra[len(l.Extra)-1]); err != nil {
				t.Errorf("%s: %v", l.Name, err)
				continue
			}
		}
		got, err := want.Modes()
		if err != nil || len(got) != len(l.Screens) {
			t.Errorf("%s: %d modes, %v; RSS shows %d", l.Name, len(got), err, len(l.Screens))
			continue
		}
		for i, s := range l.Screens {
			m := shownMode(t, s)
			m.ScanList = got[i].ScanList // not on this screen
			if !reflect.DeepEqual(got[i], m) {
				t.Errorf("%s: mode %d reads\n%+v, RSS shows\n%+v", l.Name, i+1, got[i], m)
			}
		}
		sameImage(t, l.Name, a, want)
		n++
	}
	if n < 5 {
		t.Errorf("only %d saves compared", n)
	}
}
