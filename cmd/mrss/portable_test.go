package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
)

// portableArchive is testArchive as a 16-channel VHF P1225 (P93ZPD90C2AA),
// with a second mode, so one can become a Scan channel.
func portableArchive(t *testing.T) []byte {
	t.Helper()
	a, err := archive.Decode(testArchive(t))
	if err != nil {
		t.Fatal(err)
	}
	copy(a.Trailer[6:], "P93ZPD90C2AA")
	cp := a.Codeplug[:]
	cp[0x0a], cp[0x0b], cp[0x0c] = 0x0d, 0x0c, '2'
	cp[0x12] = 0
	for _, b := range cp[:0x12] {
		cp[0x12] -= b
	}
	// The layout fields Add needs, as in TestUIModeOps.
	const base = 0x2d80
	modes, aliases, end := 0x6c, 0x6c+3+15, 0x6c+3+15+3+8
	for _, f := range [][2]int{{0x5c, end}, {0x5f, base + modes}, {0x67, base + aliases}} {
		cp[f[0]], cp[f[0]+1] = byte(f[1]>>8), byte(f[1])
	}
	for i := end; i < 0x26b; i++ {
		cp[i] = 0xff
	}
	var sum byte
	for _, b := range cp[0x13:0x6b] {
		sum += b
	}
	cp[0x6b] = -sum
	c, err := codeplug.Parse(cp)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AddMode(); err != nil {
		t.Fatal(err)
	}
	return a.Encode(0x5a)
}

func portableSession(t *testing.T) (*session, http.Handler) {
	t.Helper()
	s := &session{dir: t.TempDir()}
	if err := s.open("MPORT", portableArchive(t)); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/archive", s.get)
	mux.HandleFunc("POST /api/mode", s.editMode)
	mux.HandleFunc("POST /api/radiowide", s.radioWide)
	mux.HandleFunc("POST /api/battery", s.setBattery)
	mux.HandleFunc("POST /api/accessories", s.setAcc)
	return s, localOnly(mux)
}

func TestUIPortable(t *testing.T) {
	s, h := portableSession(t)
	_, v := do(t, h, "GET", "/api/archive", "")
	if v["portable"] != true || v["channelType"] != true || v["battery"] == nil || v["acc"] != nil || v["maxModes"] != 16.0 {
		t.Fatalf("state: portable %v channelType %v battery %v acc %v maxModes %v",
			v["portable"], v["channelType"], v["battery"], v["acc"], v["maxModes"])
	}
	for _, b := range v["choices"].(map[string]any)["buttons"].([]any) {
		if b == "Scan/NuisDel" || b == "LCD BackLight" {
			t.Errorf("button choice %v on a portable", b)
		}
	}

	code, v := do(t, h, "POST", "/api/battery", `{"statusIndicator":true,"type":"NiMH","offset":"0.05","lowBattery":"Tone"}`)
	if code != 200 || len(v["battChanges"].([]any)) == 0 {
		t.Fatalf("battery: %d %v", code, v)
	}
	if b := v["battery"].(map[string]any); b["type"] != "NiMH" || b["offset"] != "0.05" {
		t.Errorf("battery after: %v", b)
	}
	if code, _ := do(t, h, "POST", "/api/battery", `{"type":"Lithium","offset":"0.0","lowBattery":"Off"}`); code != 400 {
		t.Error("an unknown battery type accepted")
	}
	if code, _ := do(t, h, "POST", "/api/accessories", `{}`); code != 400 {
		t.Error("External Accessories accepted on a portable")
	}

	// Mode 2 becomes a Scan channel; then mode 1 may not.
	code, v = do(t, h, "POST", "/api/mode", `{"n":2,"scan":true,"aliasIndex":-1,"options":{"powerHigh":true,"batterySaver":"Long","vox":true}}`)
	if code != 200 {
		t.Fatalf("scan channel: %d %v", code, v)
	}
	m := v["modes"].([]any)[1].(map[string]any)
	if o := m["options"].(map[string]any); m["scan"] != true || o["batterySaver"] != "Long" || o["vox"] != true {
		t.Errorf("mode 2: %v", m)
	}
	if code, _ := do(t, h, "POST", "/api/mode", `{"n":1,"scan":true,"aliasIndex":0}`); code != 400 {
		t.Error("the last Conventional channel became Scan")
	}
	code, v = do(t, h, "POST", "/api/mode", `{"n":2,"rx":"155.5","tx":"155.5","aliasIndex":-1}`)
	if m := v["modes"].([]any)[1].(map[string]any); code != 200 || m["scan"] == true || m["rx"] != "155.50000" {
		t.Errorf("back to Conventional: %d %v", code, m)
	}

	w := v["wide"].(map[string]any)
	w["accessories"], w["voxBeep"], w["buttonA"] = "Speaker Mic", true, "Hi/Low Power"
	body, _ := json.Marshal(w)
	code, v = do(t, h, "POST", "/api/radiowide", string(body))
	if w := v["wide"].(map[string]any); code != 200 || w["accessories"] != "Speaker Mic" || w["buttonA"] != "Hi/Low Power" {
		t.Errorf("radio wide: %d %v", code, v)
	}
	if !strings.Contains(strings.Join(func() (o []string) {
		for _, c := range v["wideChanges"].([]any) {
			o = append(o, c.(string))
		}
		return
	}(), "\n"), "Accessories: Auto Sense -> Speaker Mic") {
		t.Errorf("wide changes: %v", v["wideChanges"])
	}
	if _, err := codeplug.Parse(s.a.Codeplug[:]); err != nil {
		t.Error(err)
	}
}

func TestPortableCLI(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "MPORT")
	if err := os.WriteFile(src, portableArchive(t), 0o644); err != nil {
		t.Fatal(err)
	}
	out := func(n string) string { return filepath.Join(dir, n) }
	steps := []struct {
		f    func([]string) error
		args []string
	}{
		{optionsCmd, []string{src, out("M1"), "1", "vox=on", "saver=short"}},
		{batteryCmd, []string{out("M1"), out("M2"), "type=fm nimh", "offset=0.1", "low=off", "indicator=on"}},
		{radioWide, []string{out("M2"), out("M3"), "accessories=speaker", "sidevoice=voice", "a=nuisance"}},
		{scanChannelCmd, []string{out("M3"), out("M4"), "2"}},
	}
	for _, s := range steps {
		if err := s.f(s.args); err != nil {
			t.Fatalf("%v: %v", s.args, err)
		}
	}
	a, err := load(out("M4"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		t.Fatal(err)
	}
	m := c.Modes()
	b, _ := c.Battery()
	w := c.RadioWide()
	if !m[0].VOX || m[0].BatterySaver != "Short" || !m[1].Scan ||
		b != (codeplug.Battery{StatusIndicator: true, Type: "FM NiMH", Offset: "0.10", LowBattery: "Off"}) ||
		w.Accessories != "Speaker Mic" || w.VoxBeep || w.ButtonA != "Nuisance Delete" {
		t.Errorf("after the edits: modes %+v %+v, battery %+v, wide %+v", m[0].ModeOptions, m[1].Scan, b, w)
	}
	for _, bad := range [][]string{
		{"battery", out("M4"), out("X1"), "offset=0.2"},
		{"options", out("M4"), out("X2"), "1", "local=on"},
		{"radiowide", out("M4"), out("X3"), "channels=24"},
		{"accessories", out("M4"), out("X4"), "delay=2"},
		{"scan", out("M4"), out("X5"), "hang=2"},
	} {
		f := map[string]func([]string) error{"battery": batteryCmd, "options": optionsCmd, "radiowide": radioWide,
			"accessories": accCmd, "scan": scanCmd}[bad[0]]
		if f(bad[1:]) == nil {
			t.Errorf("%v accepted", bad)
		}
	}

	var j bytes.Buffer
	if err := settingsJSON([]string{out("M4")}, &j); err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	json.Unmarshal(j.Bytes(), &d)
	if d["battery"] == nil || d["accessories"] != nil {
		t.Errorf("settings: battery %v, accessories %v", d["battery"], d["accessories"])
	}
}
