package gm300

import (
	"strings"
	"testing"
)

// shownSystem is the system a SIGNAL SYSTEM screen shows.
func shownSystem(t *testing.T, s string) System {
	t.Helper()
	v := func(l string) string { return shown(t, s, l) }
	return System{ID: v("  ID"), Squelch: v("Signalling Squelch") == "Y", Group: v("Group ID"), CallType: v("Call Type"),
		ManualReset: v("Alert Tone Reset") == "Manual", PLRequired: v("PL/DPL Required") == "Y", Horn: v("Horn/Lights"),
		DOSHoldoff: num(t, v("DOS Holdoff (s)")), PTTID: v("PTT ID"), Sidetone: v("PTT Sidetone") == "Y",
		ShortTone: v("PTT Short Sidetone") == "Y", Pretime: num(t, v("  Pretime (s)")), RetryWait: num(t, v("Fixed Retry Wait (s)")),
		Display: v("Decode Display") == "Y", Console: v("Console") == "Y", ACKPretime: num(t, v("ACK Pretime (s)"))}
}

// TestSystemsMatchRSS: what RSS's screen showed, set on the base, gives
// RSS's file.
func TestSystemsMatchRSS(t *testing.T) {
	load, saves := oracle(t)
	n := 0
	for _, l := range saves {
		if !strings.HasPrefix(l.Name, "sg_") || !strings.Contains(l.Screen, "Signalling Squelch") {
			continue
		}
		a, want := load("base"), load(l.Name)
		got, err := want.Systems()
		if err != nil || len(got) != 1 {
			t.Errorf("%s: %d systems, %v", l.Name, len(got), err)
			continue
		}
		s := shownSystem(t, l.Screen)
		if got[0] != s {
			t.Errorf("%s reads\n%+v, RSS shows\n%+v", l.Name, got[0], s)
		}
		if err := a.SetSystem(0, s); err != nil {
			t.Errorf("%s: %v", l.Name, err)
			continue
		}
		sameImage(t, l.Name, a, want)
		n++
	}
	if n < 26 {
		t.Errorf("only %d saves compared", n)
	}
	t.Logf("%d saves", n)
}
