package gm300

import (
	"strings"
	"testing"
)

func shownSigWide(t *testing.T, s string) SigWide {
	t.Helper()
	v := func(l string) string { return shown(t, s, l) }
	n := func(l string) int { return int(num(t, v(l))) }
	w := SigWide{VoiceEncode: v("Voice Selcall Encode") == "Y", AlertEncode: v("Call Alert Encode") == "Y", CheckEncode: v("Radio Check Encode") == "Y",
		LowBattery: v("Low Battery") == "Y", Emergency: v("Emergency Alarm"), AutoReset: n("Auto Reset Timer (s)"), PTTRepeat: n("PTT Repeat Timer (s)"),
		TxHold: num(t, v("Tx Hold Time (s)")), ListTimeout: n("Call List Time Out (s)"), SelectV: v("Select V Sidetones") == "Enabled"}
	if w.Emergency != "None" && v("Revert Mode") != "None" {
		w.Revert = n("Revert Mode")
	}
	return w
}

// TestSigWideMatchesRSS: what RSS's screen showed, set on the base, gives
// RSS's file.
func TestSigWideMatchesRSS(t *testing.T) {
	load, saves := oracle(t)
	n := 0
	for _, l := range saves {
		if !strings.Contains(l.Screen, "SIGNALLING RADIO WIDE") {
			continue
		}
		a, want := load("base"), load(l.Name)
		w := shownSigWide(t, l.Screen)
		if got, err := want.SigWide(); err != nil || got != w {
			t.Errorf("%s reads\n%+v %v, RSS shows\n%+v", l.Name, got, err, w)
		}
		if err := a.SetSigWide(w); err != nil {
			t.Errorf("%s: %v", l.Name, err)
			continue
		}
		sameImage(t, l.Name, a, want)
		n++
	}
	if n < 17 {
		t.Errorf("only %d saves compared", n)
	}
}

func TestSigWideLimits(t *testing.T) {
	good := SigWide{VoiceEncode: true, AlertEncode: true, CheckEncode: true, Emergency: "Standard", AutoReset: 7, PTTRepeat: 7, TxHold: 0.151, ListTimeout: 15}
	a := synthetic(t)
	if w, err := a.SigWide(); err != nil || w != good {
		t.Fatalf("%+v %v", w, err)
	}
	for name, set := range map[string]func(*SigWide){
		"max": func(w *SigWide) { w.AutoReset, w.PTTRepeat, w.ListTimeout, w.TxHold = 60, 60, 255, 1.071 },
		"off": func(w *SigWide) { w.AutoReset, w.PTTRepeat, w.ListTimeout, w.TxHold = 0, 0, 0, 0 },
		"rest": func(w *SigWide) {
			w.Emergency, w.Revert, w.LowBattery, w.SelectV, w.AlertEncode = "Silent", 1, true, true, false
		},
		"none": func(w *SigWide) { w.Emergency = "None" },
	} {
		a, w := synthetic(t), good
		set(&w)
		if err := a.SetSigWide(w); err != nil {
			t.Errorf("%s: %v", name, err)
		} else if got, err := a.SigWide(); err != nil || got != w {
			t.Errorf("%s: reads back %+v %v", name, got, err)
		}
	}
	for name, set := range map[string]func(*SigWide){
		"reset 61": func(w *SigWide) { w.AutoReset = 61 }, "repeat -1": func(w *SigWide) { w.PTTRepeat = -1 },
		"list 256": func(w *SigWide) { w.ListTimeout = 256 }, "hold 1.2": func(w *SigWide) { w.TxHold = 1.2 },
		"revert 2": func(w *SigWide) { w.Revert = 2 }, "alarm": func(w *SigWide) { w.Emergency = "Loud" },
		"revert without alarm": func(w *SigWide) { w.Emergency, w.Revert = "None", 1 },
	} {
		a, w := synthetic(t), good
		before := a.Image
		set(&w)
		if err := a.SetSigWide(w); err == nil || a.Image != before {
			t.Errorf("%s: %v, changed %v", name, err, a.Image != before)
		}
	}
	a.Image[timersAt] = 0xff
	if _, err := a.SigWide(); err != ErrNoSigWide {
		t.Errorf("without the timers: %v", err)
	}
}
