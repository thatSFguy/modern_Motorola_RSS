package gm300

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

// shown is the value RSS's screen shows after LABEL.
func shown(t *testing.T, screen, label string) string {
	t.Helper()
	m := regexp.MustCompile(regexp.QuoteMeta(label) + `[^.\n]*?\.{2,}(\S+(?: \S+)*)`).FindStringSubmatch(screen)
	if m == nil {
		t.Fatalf("no %q on the screen", label)
	}
	return m[1]
}

func num(t *testing.T, s string) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// pinRow is a row of RSS's accessory table.
var pinRow = regexp.MustCompile(`(?m)^ +(\d+) {3,}(\S+(?: \S+)*) {2,}(Output|Input) +(Yes|No) +(High|Low)`)

// TestScreensMatchRSS takes each save of tools/gm300vm/batch_screens.py
// (and the earlier rw_, scan_, call_ and acc_ ones): the settings are read
// from the text of RSS's own screen as it was saved, set on the base
// through this package, and must give the file RSS saved; reading that
// file must give the same settings. MRSS_GM300_ORACLE is the folder.
func TestScreensMatchRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_GM300_ORACLE")
	load := func(name string) *Archive {
		b, err := os.ReadFile(filepath.Join(dir, name+".bin"))
		if err != nil {
			t.Fatal(err)
		}
		a, err := Decode(b)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return a
	}
	f, err := os.Open(filepath.Join(dir, "log.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	n := map[string]int{}
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var l struct{ Name, Screen string }
		if err := json.Unmarshal(lines.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		kind, _, _ := strings.Cut(l.Name, "_")
		kind = map[string]string{"rw": "rw", "sc": "scan", "scan": "scan", "cl": "call", "call": "call", "ac": "acc", "acc": "acc"}[kind]
		if kind == "" {
			continue
		}
		a, want := load("base"), load(l.Name)
		var err error
		switch kind {
		case "rw":
			s := RadioWide{TOTRekey: shown(t, l.Screen, "TOT Rekey Time") == "6.0",
				ForcedMonitor: shown(t, l.Screen, "Forced Monitor") == "On", Handset: shown(t, l.Screen, "Handset") == "Y"}
			if got, e := want.RadioWide(); got != s || e != nil {
				t.Errorf("%s: read %+v %v, RSS shows %+v", l.Name, got, e, s)
			}
			err = a.SetRadioWide(s)
		case "scan":
			s := Scan{SampleRate: num(t, shown(t, l.Screen, "Priority Sampling Rate")),
				OneShotPL:   shown(t, l.Screen, "Priority Sampling Method") == "1 Shot PL",
				ChannelTone: shown(t, l.Screen, "Priority Channel Tone") == "Y",
				Speed:       shown(t, l.Screen, "Scan Speed"), HangTime: num(t, shown(t, l.Screen, "Scan Hang Time")),
				UserPri2: shown(t, l.Screen, "User PRI 2 Allowed") == "Y", TalkBack: shown(t, l.Screen, "Scan Talk Back") == "Y"}
			if p := shown(t, l.Screen, "Priority 2 Mode"); p != "Off" {
				s.Priority2 = int(num(t, p))
			}
			if got, e := want.Scan(); got != s || e != nil {
				t.Errorf("%s: read %+v %v, RSS shows %+v", l.Name, got, e, s)
			}
			err = a.SetScan(s)
		case "call":
			// The saves that change the list's length: Add and Delete.
			ops := map[string]string{"cl_add": "+", "cl_del1": "-", "cl_del2": "--", "cl_del2add": "--+", "cl_100": strings.Repeat("+", 98)}[l.Name]
			for _, o := range ops {
				if o == '+' {
					err = a.AddCall()
				} else {
					err = a.DeleteCall(0)
				}
				if err != nil {
					t.Fatalf("%s: %v", l.Name, err)
				}
			}
			if l.Name == "cl_del2" {
				break // no entry left to show
			}
			c := Call{Name: int(num(t, shown(t, l.Screen, "DISPLAY NAME"))), Acknowledge: shown(t, l.Screen, "ACKNOWLEDGE") == "Y",
				StripPL: shown(t, l.Screen, "STRIP PL") == "Y", Type: shown(t, l.Screen, "ID TYPE")}
			sys, _, _ := strings.Cut(shown(t, l.Screen, "SIGNALLING SYSTEM"), " ")
			c.System = int(num(t, sys))
			if r := shown(t, l.Screen, "REVERT MODE"); r != "NONE" {
				c.Revert = int(num(t, r))
			}
			switch c.Type {
			case "INDIVIDUAL":
				c.ID = shown(t, l.Screen, "    ID.")
			case "FLEET":
				c.ID = shown(t, l.Screen, "FLEET ID")
			case "GROUP":
				c.Fleet, c.ID = shown(t, l.Screen, "FLEET ID"), shown(t, l.Screen, "GROUP ID")
			}
			i := int(num(t, shown(t, l.Screen, "ENTRY NUMBER"))) - 1
			got, e := want.Calls()
			if e != nil || i >= len(got) || got[i] != c {
				t.Errorf("%s: read %+v %v, RSS shows entry %d as %+v", l.Name, got, e, i+1, c)
			}
			err = a.SetCall(i, c)
		case "acc":
			rows := strings.Split(l.Screen, "\n")
			_, ext, _ := strings.Cut(rows[9], "EXT Accessory:")
			ext, custom, _ := strings.Cut(ext, "Custom:")
			_, d, _ := strings.Cut(l.Screen, "Power-Up Delay (sec) : ")
			s := Accessory{External: strings.TrimSpace(ext), Custom: strings.TrimSpace(custom) == "Y", Delay: num(t, strings.Fields(d)[0])}
			for _, m := range pinRow.FindAllStringSubmatch(l.Screen, -1) {
				s.Pins = append(s.Pins, AccPin{Pin: int(num(t, m[1])), Function: m[2], Output: m[3] == "Output", Debounce: m[4] == "Yes", High: m[5] == "High"})
			}
			got, e := want.Accessory()
			if e != nil || got.External != s.External || got.Custom != s.Custom || got.Delay != s.Delay || len(s.Pins) != 6 {
				t.Errorf("%s: read %+v %v, RSS shows %+v", l.Name, got, e, s)
			}
			for i := range s.Pins {
				if got.Pins[i] != s.Pins[i] {
					t.Errorf("%s: read %+v, RSS shows %+v", l.Name, got.Pins[i], s.Pins[i])
				}
			}
			if s.External != "Public Address" {
				err = a.SetExternal(s.External)
			}
			for _, p := range s.Pins {
				if err == nil {
					err = a.SetPin(p)
				}
			}
			if err == nil {
				err = a.SetDelay(s.Delay)
			}
			if l.Name == "ac_back" { // changed and changed back: Custom stays
				p := s.Pins[2]
				p.High = !p.High
				a.SetPin(p)
				err = a.SetPin(s.Pins[2])
			}
		}
		if err != nil {
			t.Errorf("%s: %v", l.Name, err)
			continue
		}
		n[kind]++
		for i := range a.Image {
			if i != keyAt && i != sumAt && a.Image[i] != want.Image[i] {
				t.Errorf("%s: byte %#x is %#02x, RSS saved %#02x", l.Name, i, a.Image[i], want.Image[i])
			}
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if n["rw"] < 4 || n["scan"] < 15 || n["call"] < 17 || n["acc"] < 50 {
		t.Errorf("too few saves compared: %v", n)
	}
	t.Logf("saves compared: %v", n)
}
