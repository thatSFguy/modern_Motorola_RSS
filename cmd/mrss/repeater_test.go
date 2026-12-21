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

// repeaterArchive is a synthetic VHF R1225 (M43GRC90C2AA): one 16-byte
// mode, alias 01, on 151.94 MHz in and 156.94 MHz out.
func repeaterArchive(t *testing.T) []byte {
	t.Helper()
	var a archive.Archive
	copy(a.Trailer[:], "JKAS01M43GRC90C2AADec 20 2026TEST\x00")
	cp := a.Codeplug[:]
	copy(cp, "TESTSERIAL")
	cp[0x0a], cp[0x0b], cp[0x0c] = 0x0f, 0x02, '3'
	for _, b := range cp[:0x12] {
		cp[0x12] -= b
	}
	const base = 0x2d80
	end := 0x6c + 3 + 16
	cp[0x5c], cp[0x5d] = byte(end>>8), byte(end)
	cp[0x5f], cp[0x60] = byte((base+0x6c)>>8), byte((base+0x6c)&0xff)
	cp[0x3f], cp[0x42], cp[0x47] = 0x05, 0x01, 0x01 // Repeater Enable, Uni-Directional, flat DPL
	for i := end; i < 0x26b; i++ {
		cp[i] = 0xff
	}
	block(cp, 0x6c, codeplug.TypeModes, []byte{0x01, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x80, 0, 0, 0, 0})
	var s byte
	for _, b := range cp[0x13:0x6b] {
		s += b
	}
	cp[0x6b] = -s
	c, err := codeplug.Parse(cp)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SetFreq(0, 151_940_000, 156_940_000); err != nil {
		t.Fatal(err)
	}
	return a.Encode(0x5a)
}

func TestUIRepeater(t *testing.T) {
	s := &session{dir: t.TempDir()}
	if err := s.open("MRPT", repeaterArchive(t)); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/archive", s.get)
	mux.HandleFunc("POST /api/mode", s.editMode)
	mux.HandleFunc("POST /api/modeop", s.modeOp)
	mux.HandleFunc("POST /api/repeater", s.setRepeater)
	mux.HandleFunc("POST /api/radiowide", s.radioWide)
	h := localOnly(mux)

	_, v := do(t, h, "GET", "/api/archive", "")
	if v["repeater"] == nil || v["wide"] != nil || v["acc"] != nil || v["scan"] != nil || v["product"] != "R1225" {
		t.Fatalf("state: repeater %v wide %v acc %v scan %v", v["repeater"], v["wide"], v["acc"], v["scan"])
	}
	tones := v["choices"].(map[string]any)["tpl"].([]any)
	if tones[len(tones)-1] != "254.1 0Z" {
		t.Errorf("last R1225 tone %v", tones[len(tones)-1])
	}

	code, v := do(t, h, "POST", "/api/mode", `{"n":1,"rx":"151.94","tx":"156.94","aliasIndex":-1,
		"rxSq":{"type":"TPL","tone":254.1},"txSq":{"type":"CSQ"},
		"options":{"powerHigh":true,"rptAlias":"7","rptTot":120}}`)
	if code != 200 {
		t.Fatalf("mode: %d %v", code, v)
	}
	m := v["modes"].([]any)[0].(map[string]any)
	if o := m["options"].(map[string]any); o["rptAlias"] != "70" || o["rptTot"] != 120.0 || m["rxSq"].(map[string]any)["tone"] != 254.1 {
		t.Errorf("mode 1: %v", m)
	}
	if code, _ := do(t, h, "POST", "/api/mode", `{"n":1,"rx":"151.94","tx":"156.94","aliasIndex":-1,"options":{"rptAlias":"A1"}}`); code != 400 {
		t.Error("a letter accepted in an R1225 alias")
	}

	r := v["repeater"].(map[string]any)
	r["operation"], r["hangTime"], r["cwid"] = "Base-Station", 5, true
	r["cwidSettings"] = map[string]any{"text": "TEST1", "frequency": 750, "operation": "Always", "interval": 10, "interruptible": true}
	b, _ := json.Marshal(r)
	code, v = do(t, h, "POST", "/api/repeater", string(b))
	if code != 200 {
		t.Fatalf("repeater: %d %v", code, v)
	}
	r = v["repeater"].(map[string]any)
	if w := r["cwidSettings"].(map[string]any); r["operation"] != "Base-Station" || r["hangTime"] != 5.0 || w["text"] != "TEST1" || w["frequency"] != 750.0 {
		t.Errorf("repeater after: %v", r)
	}
	if code, _ := do(t, h, "POST", "/api/radiowide", `{"tot":30}`); code != 400 {
		t.Error("the mobile Radio Wide accepted on an R1225")
	}

	// Add, then delete mode 1: the mode that moves up becomes 01, as RSS.
	if code, v = do(t, h, "POST", "/api/modeop", `{"op":"add"}`); code != 200 {
		t.Fatalf("add: %d %v", code, v)
	}
	if a := v["modes"].([]any)[1].(map[string]any)["options"].(map[string]any)["rptAlias"]; a != "02" {
		t.Errorf("added mode's alias %v", a)
	}
	if code, v = do(t, h, "POST", "/api/modeop", `{"op":"delete","n":1}`); code != 200 {
		t.Fatalf("delete: %d %v", code, v)
	}
	ms := v["modes"].([]any)
	if len(ms) != 1 || ms[0].(map[string]any)["options"].(map[string]any)["rptAlias"] != "01" {
		t.Errorf("after delete: %v", ms)
	}
	c, err := codeplug.Parse(s.a.Codeplug[:])
	if err != nil {
		t.Fatal(err)
	}
	if rw, _ := c.RepeaterWide(); rw.CWIDSettings == nil || rw.CWIDSettings.Text != "TEST1" {
		t.Errorf("CWID after add and delete: %+v", rw.CWIDSettings)
	}
}

func TestRepeaterCLI(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "MRPT")
	if err := os.WriteFile(src, repeaterArchive(t), 0o644); err != nil {
		t.Fatal(err)
	}
	out := func(n string) string { return filepath.Join(dir, n) }
	if err := optionsCmd([]string{src, out("M1"), "1", "alias=45", "tot=60s", "xpand=on"}); err != nil {
		t.Fatal(err)
	}
	if err := radioWide([]string{out("M1"), out("M2"), "cwid=on", "cwid.text=id/123", "cwid.freq=1000", "hang=3", "operation=bi", "rpten=null"}); err != nil {
		t.Fatal(err)
	}
	a, err := load(out("M2"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		t.Fatal(err)
	}
	o := c.Modes()[0].ModeOptions
	r, _ := c.RepeaterWide()
	if o.RptAlias != "45" || o.RptTOT != 60 || !o.XPand || r.HangTime != 3 || r.Operation != "Bi-Directional Repeater" ||
		r.RptEnButton != "Null/Opt Board Button" || r.CWIDSettings == nil || r.CWIDSettings.Text != "ID/123" || r.CWIDSettings.Frequency != 1000 {
		t.Errorf("after the edits: %+v %+v %+v", o, r, r.CWIDSettings)
	}
	for _, bad := range [][]string{
		{"tot", out("M2"), out("X1"), "30"},
		{"options", out("M2"), out("X2"), "1", "busy=on"},
		{"options", out("M2"), out("X3"), "1", "alias=123"},
		{"radiowide", out("M2"), out("X4"), "hang=8"},
		{"radiowide", out("M2"), out("X5"), "cwid.text=K!"},
		{"accessories", out("M2"), out("X6"), "delay=2"},
		{"copy", out("M2"), out("X7"), "1", "1"},
	} {
		var err error
		switch bad[0] {
		case "tot":
			err = setTOT(bad[1:])
		case "options":
			err = optionsCmd(bad[1:])
		case "radiowide":
			err = radioWide(bad[1:])
		case "accessories":
			err = accCmd(bad[1:])
		case "copy":
			err = modeOp("copy", bad[1:])
		}
		if err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
	var j bytes.Buffer
	if err := settingsJSON([]string{out("M2")}, &j); err != nil {
		t.Fatal(err)
	}
	if s := j.String(); !strings.Contains(s, `"repeater"`) || strings.Contains(s, `"radio_wide"`) || !strings.Contains(s, `"rptAlias": "45"`) {
		t.Errorf("settings: %s", s)
	}
}
