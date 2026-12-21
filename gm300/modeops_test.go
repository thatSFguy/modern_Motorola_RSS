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
		refs := strings.HasPrefix(l.Name, "mr_") // batch_refs.py: settings that name a mode, too
		if !refs && !strings.HasPrefix(l.Name, "mm_") || len(l.Extra) == 0 {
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
		run := l.Extra[len(l.Extra)-1]
		if refs {
			run = l.Extra[2]
		}
		utility := strings.Contains(run, "MODE UTILITY")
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
		if refs {
			setRefs(t, a, 3, 2, 3, 3)
		}
		if utility {
			if err := runUtility(t, a, run); err != nil {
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
		if refs { // RSS leaves these numbers as they were; mrss follows the modes
			var r [4]int
			for i, f := range []struct {
				screen int
				label  string
			}{{4, "Priority 2 Mode"}, {5, "REVERT MODE"}, {6, "REVERT MODE"}, {7, "Revert Mode"}} {
				if v := shown(t, l.Extra[f.screen], f.label); v != "None" && v != "Off" {
					r[i] = int(num(t, v))
				}
			}
			t.Logf("%s: RSS leaves Priority 2, the calls' and the emergency's revert modes at %v", l.Name, r)
			// and Priority 2 is on every list in use
			was, _ := a.Scan()
			_, b, _ := a.modeBlock()
			for m := b[3:]; len(m) > 0; m = m[modeLen:] {
				if l := word(m[mScan:]); l != 0 && r[0] != 0 {
					setWord(m[mScan:], l&^(0x8000>>(was.Priority2-1))|0x8000>>(r[0]-1))
				}
			}
			setSum(b, 2)
			setRefs(t, a, r[0], r[1], r[2], r[3])
		}
		sameImage(t, l.Name, a, want)
		n++
	}
	if n < 5 {
		t.Errorf("only %d saves compared", n)
	}
}

// setRefs writes the numbers of the settings that name a mode: Priority 2,
// two calls' revert modes and the emergency's. Any number, as RSS may leave
// one past the last mode.
func setRefs(t *testing.T, a *Archive, pri2, call1, call2, emergency int) {
	t.Helper()
	_, s, err := a.block(slotScan, typeScan, scanLen)
	if err != nil {
		t.Fatal(err)
	}
	s[4] = byte(pri2 - 1)
	setSum(s, scanLen-1)
	_, c, err := a.block(slotCalls, typeCalls, 0)
	if err != nil {
		t.Fatal(err)
	}
	c[3+cRev], c[3+callLen+cRev] = byte(call1), byte(call2)
	setSum(c, 2)
	a.Image[rwEmergency] = a.Image[rwEmergency]&0xc0 | byte(emergency)
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
}

// TestRefsFollow: the settings that name a mode still name it after a move
// or a delete, and none when it is gone.
func TestRefsFollow(t *testing.T) {
	for name, c := range map[string]struct {
		op   func(*Archive) error
		want [4]int
		list []int // of the mode that was 4
	}{
		"move 1 to 3": {func(a *Archive) error { return a.MoveMode(1, 3) }, [4]int{2, 1, 2, 2}, []int{1, 2, 4}},
		"move 4 to 2": {func(a *Archive) error { return a.MoveMode(4, 2) }, [4]int{4, 3, 4, 4}, []int{2, 3, 4}},
		"move 2 to 2": {func(a *Archive) error { return a.MoveMode(2, 2) }, [4]int{3, 2, 3, 3}, []int{2, 3, 4}},
		"delete 2":    {func(a *Archive) error { return a.DeleteMode(2) }, [4]int{2, 0, 2, 2}, []int{2, 3}},
		"delete 3":    {func(a *Archive) error { return a.DeleteMode(3) }, [4]int{0, 2, 0, 0}, []int{2, 3}},
		"copy 1 to 3": {func(a *Archive) error { return a.CopyMode(1, 3, true) }, [4]int{3, 2, 3, 3}, []int{2, 3, 4}},
		"copy 4 to 1": {func(a *Archive) error { return a.CopyMode(4, 1, true) }, [4]int{3, 2, 3, 3}, []int{2, 3, 4}},
	} {
		a := synthetic(t)
		a.Image[modelAt], a.Image[familyAt], a.Image[bandAt] = 0x93, 0x1b, 0x49
		setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
		m := testMode
		if err := a.SetMode(0, m); err != nil {
			t.Fatal(err)
		}
		for i := 1; i < 4; i++ {
			if err := a.AddMode(i, 1, i+1); err != nil {
				t.Fatal(err)
			}
		}
		m.Name, m.ScanList = 4, []int{2, 3, 4}
		for _, err := range []error{a.SetMode(3, m), a.AddCall(), a.AddCall()} {
			if err != nil {
				t.Fatal(err)
			}
		}
		setRefs(t, a, 3, 2, 3, 3)
		if err := c.op(a); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		s, err1 := a.Scan()
		cs, err2 := a.Calls()
		w, err3 := a.SigWide()
		ms, err4 := a.Modes()
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			t.Errorf("%s: %v %v %v %v", name, err1, err2, err3, err4)
			continue
		}
		if got := [4]int{s.Priority2, cs[0].Revert, cs[1].Revert, w.Revert}; got != c.want {
			t.Errorf("%s: settings name modes %v, want %v", name, got, c.want)
		}
		if name == "copy 4 to 1" && !reflect.DeepEqual(ms[0].ScanList, []int{1, 2, 3}) {
			t.Errorf("%s: the copy scans %v", name, ms[0].ScanList)
		}
		for _, m := range ms {
			if m.Name == 4 && !reflect.DeepEqual(m.ScanList, c.list) {
				t.Errorf("%s: scan list %v, want %v", name, m.ScanList, c.list)
			}
		}
	}
	a := testArchive(t)
	if a.DeleteMode(1) == nil || a.MoveMode(1, 2) == nil || a.CopyMode(0, 1, false) == nil {
		t.Error("an impossible mode operation was done")
	}
}

// TestPriority2MatchesRSS: RSS's scan lists after each change of Priority 2
// and of a list (batch_refs.py, mp_*).
func TestPriority2MatchesRSS(t *testing.T) {
	load, saves := oracle(t)
	n := 0
	for _, l := range saves {
		if !strings.HasPrefix(l.Name, "mp_") {
			continue
		}
		a, want := load("base"), load(l.Name)
		for i := 1; i < 4; i++ {
			if err := a.AddMode(i, 1, i+1); err != nil {
				t.Fatal(err)
			}
		}
		ms, _ := a.Modes()
		for i, m := range ms {
			m.TOT, m.Rx = 10*(i+1), 454_000_000+int64(i)*1_000_000
			if err := a.SetMode(i, m); err != nil {
				t.Fatal(err)
			}
		}
		// Each step's screens: the options if Priority 2 was set, then the
		// lists of modes 1 and 4. A list that changed with no options screen
		// before it was set by hand.
		byHand := true
		for _, x := range l.Extra {
			if !strings.Contains(x, "SLAVED SCAN LIST") {
				s, err := a.Scan()
				if err != nil {
					t.Fatal(err)
				}
				s.Priority2 = 0
				if v := shown(t, x, "Priority 2 Mode"); v != "Off" {
					s.Priority2 = int(num(t, v))
				}
				if err := a.SetScan(s); err != nil {
					t.Fatal(err)
				}
				byHand = false
				continue
			}
			i := 0
			if strings.Contains(x, "MODE 004") {
				i = 3
			}
			ms, _ := a.Modes()
			list := shownList(x)
			if !reflect.DeepEqual(ms[i].ScanList, list) {
				if !byHand {
					t.Errorf("%s: mode %d scans %v, RSS shows %v", l.Name, i+1, ms[i].ScanList, list)
				}
				ms[i].ScanList = list
				if err := a.SetMode(i, ms[i]); err != nil {
					t.Fatal(err)
				}
			}
			if i == 3 {
				byHand = true
			}
		}
		sameImage(t, l.Name, a, want)
		n++
	}
	if n == 0 {
		t.Error("no saves compared")
	}
}
