package gm300

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

var scanRow = regexp.MustCompile(`(?m)^ +(\d\d) +\d+ +(Pri 1|Pri 2|Non Pri|\S+)`)

// shownMode reads a mode from the text of RSS's Mode screen.
func shownMode(t *testing.T, s string) Mode {
	t.Helper()
	n := func(label string) int {
		if v := shown(t, s, label); v != "Off" {
			return int(num(t, v))
		}
		return 0
	}
	hz := func(label string) int64 {
		w, f, _ := strings.Cut(shown(t, s, label), ".")
		v, err := strconv.ParseInt(w+(f + "000000")[:6], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	sq := func(side string) Squelch {
		q := Squelch{Type: shown(t, s, side+" Squelch Type")}
		if q.Type == "CSQ" {
			return q
		}
		code := strings.Fields(shown(t, s, side+" Squelch Code"))[0]
		switch {
		case code == "Blank":
			q.Type = "CSQ" // DPL with no code yet saves as CSQ
		case q.Type == "TPL":
			q.Tone = num(t, code)
		default:
			q.Code = code
		}
		return q
	}
	m := Mode{Rx: hz("Rx Frequency"), Tx: hz("Tx Frequency"), RxSq: sq("Rx"), TxSq: sq("Tx"),
		Local: shown(t, s, "Local/Distance") == "Local", TOT: n("Time Out Timer"),
		RxSystem: n("Rx Signalling System"), TxSystem: n("Tx Signalling System"), Phone: n("Phone Signalling System")}
	bcl := "Busy Channel Lockout"
	if !strings.Contains(s, bcl) {
		bcl = "Tx Inhibit on Busy" // with receive CSQ
	}
	m.BCL = shown(t, s, bcl) == "Y"
	name := regexp.MustCompile(`Name\.+(\d+)`).FindStringSubmatch(s)
	m.Name = int(num(t, name[1]))
	return m
}

type modeSave struct {
	Name, Screen   string
	Base           string // the archive it was made from, "" for base
	Screens, Extra []string
}

func oracle(t *testing.T) (func(string) *Archive, []modeSave) {
	t.Helper()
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
	var out []modeSave
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var l modeSave
		if err := json.Unmarshal(lines.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		out = append(out, l)
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return load, out
}

func sameImage(t *testing.T, name string, a, want *Archive) {
	t.Helper()
	bad := 0
	for i := range a.Image {
		if i != keyAt && i != sumAt && a.Image[i] != want.Image[i] {
			if bad++; bad < 12 {
				t.Errorf("%s: byte %#x is %#02x, RSS saved %#02x", name, i, a.Image[i], want.Image[i])
			}
		}
	}
}

// TestModesMatchRSS sets what RSS's Mode screen showed for each of its
// saves (tools/gm300vm/batch_mode1.py, batch_mode2.py, batch_modes.py) on
// the base, and must get RSS's file byte for byte; reading that file must
// give what the screen showed.
func TestModesMatchRSS(t *testing.T) {
	load, saves := oracle(t)
	files, modes := 0, 0
	for _, l := range saves {
		screens := l.Screens
		if screens == nil && strings.Contains(l.Screen, "CHANGE/VIEW:MODE ") {
			screens = []string{l.Screen}
		}
		if len(screens) == 0 || len(l.Extra) > 0 {
			continue // extra: scan lists and utilities, in TestModeOpsMatchRSS
		}
		if l.Base == "" {
			l.Base = "base"
		}
		a, want := load(l.Base), load(l.Name)
		got, err := want.Modes()
		if err != nil || len(got) != len(screens) {
			t.Errorf("%s: %d modes, %v; RSS shows %d", l.Name, len(got), err, len(screens))
			continue
		}
		for i, s := range screens {
			m := shownMode(t, s)
			if !reflect.DeepEqual(got[i], m) {
				t.Errorf("%s: mode %d reads\n%+v, RSS shows\n%+v", l.Name, i+1, got[i], m)
			}
			if i > 0 {
				if err := a.AddMode(i, 1, i+1); err != nil {
					t.Fatal(err)
				}
			}
			modes++
		}
		for i, s := range screens {
			if err := a.SetMode(i, shownMode(t, s)); err != nil {
				t.Errorf("%s: %v", l.Name, err)
			}
		}
		if l.Base != "base" { // RSS's text in the free space, which its own base has already
			end := a.slot(slotAcc) - radioBase + imageBase + accLen
			copy(a.Image[0x88:imageBase], want.Image[0x88:])
			copy(a.Image[end:], want.Image[end:])
		}
		sameImage(t, l.Name, a, want)
		files++
	}
	if files < 39 {
		t.Errorf("only %d saves compared", files)
	}
	t.Logf("%d saves, %d modes", files, modes)
}
