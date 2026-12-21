package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

// testArchive builds a one-mode archive of an M43DGC90J2AA (the model
// tried on a radio), alias TEST on 151.94 MHz.
func testArchive(t *testing.T) []byte {
	t.Helper()
	var a archive.Archive
	copy(a.Trailer[:], "JKAS01M43DGC90J2AADec 18 2026TEST\x00")
	cp := a.Codeplug[:]
	copy(cp, "TESTSERIAL")
	cp[0x0a], cp[0x0b], cp[0x0c] = 0x0c, 0x02, '1'
	for _, b := range cp[:0x12] {
		cp[0x12] -= b
	}
	rx, err := codeplug.EncodeSynth(151_940_000 + codeplug.IF)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := codeplug.EncodeSynth(151_940_000)
	if err != nil {
		t.Fatal(err)
	}
	o := 0x6c
	rec := append(append(append([]byte{0x40}, rx...), tx...), 0, 0, 0, 0, 0x81, 0, 0, 0)
	o = block(cp, o, codeplug.TypeModes, rec)
	block(cp, o, codeplug.TypeAliases, []byte("TEST    "))
	b := a.Encode(0x5a)
	if _, err := archive.Decode(b); err != nil {
		t.Fatal(err)
	}
	return b
}

func block(cp []byte, o int, typ byte, entry []byte) int {
	cp[o], cp[o+1] = typ, 1
	copy(cp[o+3:], entry)
	var s byte
	for _, c := range cp[o : o+3+len(entry)] {
		s += c
	}
	cp[o+2] = -s
	return o + 3 + len(entry)
}

func do(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:8225"
	r.Header.Set("X-Mrss", "1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var v map[string]any
	json.Unmarshal(w.Body.Bytes(), &v)
	return w.Code, v
}

func TestUI(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "MTEST")
	orig := testArchive(t)
	os.WriteFile(src, orig, 0o644)
	s := &session{dir: dir}
	if err := s.open("MTEST", orig); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/mode", s.editMode)
	mux.HandleFunc("POST /api/save", s.save)
	mux.HandleFunc("POST /api/revert", s.revert)
	h := localOnly(mux)

	code, v := do(t, h, "POST", "/api/mode", `{"n":1,"rx":"151.94","tx":"151.94","narrow":true,"aliasIndex":0,"aliasName":"murs3"}`)
	if code != 200 || v["changed"] != true {
		t.Fatalf("edit: %d %v", code, v)
	}
	m := v["modes"].([]any)[0].(map[string]any)
	if m["narrow"] != true || m["alias"] != "MURS3" || m["was"] == nil {
		t.Errorf("mode after edit: %v", m)
	}
	// A bad edit changes nothing.
	if code, _ := do(t, h, "POST", "/api/mode", `{"n":1,"rx":"180","tx":"","narrow":false,"aliasIndex":0}`); code != 400 {
		t.Errorf("180 MHz accepted: %d", code)
	}
	if code, _ := do(t, h, "POST", "/api/save", `{"name":"MTEST"}`); code != 400 {
		t.Error("save overwrote the opened file")
	}
	if code, _ := do(t, h, "POST", "/api/save", `{"name":"radio"}`); code != 400 {
		t.Error("save accepted a name RSS will not list")
	}
	if code, v := do(t, h, "POST", "/api/save", `{"name":"MNEW"}`); code != 200 {
		t.Fatalf("save: %d %v", code, v)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "MNEW"))
	a, err := archive.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		t.Fatal(err)
	}
	if ms := c.Modes(); !ms[0].Narrow || ms[0].Alias != "MURS3" || ms[0].RX != 151_940_000 {
		t.Errorf("saved mode: %+v", ms[0])
	}
	if now, _ := os.ReadFile(src); string(now) != string(orig) {
		t.Error("the opened file changed")
	}
	if _, v := do(t, h, "POST", "/api/revert", ``); v["changed"] != false {
		t.Errorf("revert: %v", v)
	}

	r := httptest.NewRequest("POST", "/api/revert", nil)
	r.Host = "evil.example"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("non-local Host answered: %d", w.Code)
	}
}

func waitJob(t *testing.T, h http.Handler, want ...string) map[string]any {
	t.Helper()
	for i := 0; i < 500; i++ {
		_, v := do(t, h, "GET", "/api/job", "")
		for _, w := range want {
			if v["state"] == w {
				return v
			}
		}
		if v["state"] == "error" {
			t.Fatalf("job failed: %v", v["message"])
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("job never reached %v", want)
	return nil
}

func uiMux(s *session) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/radiowide", s.radioWide)
	mux.HandleFunc("GET /api/job", s.getJob)
	mux.HandleFunc("POST /api/radio/read", s.readRadioUI)
	mux.HandleFunc("POST /api/radio/write", s.writeRadioUI)
	mux.HandleFunc("POST /api/job/confirm", s.confirmJob)
	mux.HandleFunc("GET /api/ports", s.ports)
	return localOnly(mux)
}

func TestUIRadio(t *testing.T) {
	dir := t.TempDir()
	orig := testArchive(t)
	s := &session{dir: dir}
	if err := s.open("MTEST", orig); err != nil {
		t.Fatal(err)
	}
	s.sim = radio.NewSim(s.a.Codeplug)
	h := uiMux(s)

	if _, v := do(t, h, "GET", "/api/ports", ""); !strings.Contains(fmt.Sprint(v["ports"]), simName) {
		t.Errorf("ports: %v", v)
	}
	if code, v := do(t, h, "POST", "/api/radiowide", `{"tot":20}`); code != 200 || v["tot"] != 20.0 {
		t.Fatalf("radiowide: %d %v", code, v)
	}
	if code, v := do(t, h, "POST", "/api/radiowide", `{"buttonB":"Volume Set","buttonC":"Volume Set"}`); code != 400 {
		t.Errorf("duplicate buttons accepted: %v", v)
	}
	if code, v := do(t, h, "POST", "/api/radiowide", `{"buttonC":"Talkaround"}`); code != 400 {
		t.Errorf("talkaround accepted: %v", v)
	}
	// A read now would throw away the edit.
	if code, _ := do(t, h, "POST", "/api/radio/read", `{"port":"simulator"}`); code != 400 {
		t.Error("read allowed over unsaved changes")
	}

	// Write: backup read, then the changes, then nothing until confirmed.
	if code, v := do(t, h, "POST", "/api/radio/write", `{"port":"simulator"}`); code != 200 {
		t.Fatalf("write: %d %v", code, v)
	}
	v := waitJob(t, h, "confirm")
	if !strings.Contains(fmt.Sprint(v["changes"]), "Time-out timer: 0 s -> 20 s") {
		t.Errorf("changes: %v", v["changes"])
	}
	if code, _ := do(t, h, "POST", "/api/radio/write", `{"port":"simulator"}`); code != 400 {
		t.Error("second write started while one waits")
	}
	if _, err := os.Stat(v["backup"].(string)); err != nil {
		t.Errorf("backup: %v", err)
	}
	do(t, h, "POST", "/api/job/confirm", `{"write":true}`)
	v = waitJob(t, h, "done")
	img, err := radio.ReadCodeplug(simPort{s.sim}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if img.Codeplug[0x43] != 20 {
		t.Errorf("radio TOT %d after write", img.Codeplug[0x43])
	}
	if s.changed() || !strings.HasPrefix(s.name, "MW") {
		t.Errorf("after write: open %s, changed %v", s.name, s.changed())
	}

	// Read: saves MR..., opens it.
	do(t, h, "POST", "/api/radio/read", `{"port":"simulator"}`)
	waitJob(t, h, "done")
	if !strings.HasPrefix(s.name, "MR") || s.a.Codeplug[0x43] != 20 {
		t.Errorf("after read: %s tot %d", s.name, s.a.Codeplug[0x43])
	}

	// Cancel leaves the radio alone.
	do(t, h, "POST", "/api/radiowide", `{"tot":30}`)
	do(t, h, "POST", "/api/radio/write", `{"port":"simulator"}`)
	waitJob(t, h, "confirm")
	do(t, h, "POST", "/api/job/confirm", `{"write":false}`)
	waitJob(t, h, "cancelled")
	img, _ = radio.ReadCodeplug(simPort{s.sim}, nil)
	if img.Codeplug[0x43] != 20 {
		t.Error("cancelled write changed the radio")
	}

	// Another radio's archive is refused before anything is written.
	other := s.a.Codeplug
	other[0] ^= 1
	s.sim = radio.NewSim(other)
	do(t, h, "POST", "/api/radio/write", `{"port":"simulator"}`)
	for i := 0; ; i++ {
		_, v = do(t, h, "GET", "/api/job", "")
		if v["state"] == "error" {
			break
		}
		if v["state"] == "confirm" || i > 300 {
			t.Fatalf("write to another radio got to %v", v["state"])
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(v["message"].(string), "from radio") {
		t.Errorf("refusal: %v", v["message"])
	}

	// No header, no write: another web page cannot start one.
	r := httptest.NewRequest("POST", "/api/radio/write", strings.NewReader(`{"port":"simulator"}`))
	r.Host = "127.0.0.1:8225"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("write without X-Mrss: %d", w.Code)
	}
}

// laidOutArchive is testArchive with the fields RSS keeps for the layout
// (used end, block addresses, header check) and the accessory defaults, so
// that blocks can be added, moved and removed.
func laidOutArchive(t *testing.T) []byte {
	t.Helper()
	b := testArchive(t)
	a, err := archive.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	// The layout fields RSS keeps: the used end and the block addresses.
	cp := a.Codeplug[:]
	const base = 0x2d80
	modes, aliases, end := 0x6c, 0x6c+3+15, 0x6c+3+15+3+8
	for _, f := range [][2]int{{0x5c, end}, {0x5f, base + modes}, {0x67, base + aliases}} {
		cp[f[0]], cp[f[0]+1] = byte(f[1]>>8), byte(f[1])
	}
	for i := end; i < 0x26b; i++ {
		cp[i] = 0xff
	}
	copy(cp[0x52:], []byte{0x01, 0x97, 0x00, 0x00, 0x80, 0x00, 0x00, 0xc0}) // General I/O, pins Null
	var s byte
	for _, c := range cp[0x13:0x6b] {
		s += c
	}
	cp[0x6b] = -s
	return a.Encode(0x5a)
}

// TestUIModeOps adds, re-aliases, copies and deletes modes through the
// page's endpoints and checks the list of changes follows them.
func TestUIModeOps(t *testing.T) {
	b := laidOutArchive(t)

	ses := &session{dir: t.TempDir()}
	if err := ses.open("MTEST", b); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/mode", ses.editMode)
	mux.HandleFunc("POST /api/modeop", ses.modeOp)
	mux.HandleFunc("POST /api/scan", ses.setScan)
	mux.HandleFunc("POST /api/accessories", ses.setAcc)
	mux.HandleFunc("POST /api/phones", ses.setPhones)
	mux.HandleFunc("POST /api/signalling", ses.setSignalling)
	h := localOnly(mux)

	code, v := do(t, h, "POST", "/api/modeop", `{"op":"add"}`)
	if code != 200 || v["select"] != 2.0 || len(v["modes"].([]any)) != 2 {
		t.Fatalf("add: %d %v", code, v)
	}
	if m := v["modes"].([]any)[1].(map[string]any); m["added"] != true || m["aliasIndex"] != -1.0 {
		t.Errorf("added mode: %v", m)
	}
	code, v = do(t, h, "POST", "/api/mode", `{"n":2,"rx":"151.82","tx":"151.82","narrow":false,"aliasIndex":-1,"newAlias":"murs1"}`)
	if code != 200 || v["modes"].([]any)[1].(map[string]any)["alias"] != "MURS1" {
		t.Fatalf("new alias: %d %v", code, v)
	}
	if code, v = do(t, h, "POST", "/api/modeop", `{"op":"copy","n":2,"to":1}`); code != 200 {
		t.Fatalf("copy: %d %v", code, v)
	}
	// RSS's Copy leaves the overwritten mode's alias in the table.
	if al := v["aliases"].([]any); len(al) != 2 || al[1] != "MURS1" {
		t.Errorf("aliases after copy: %v", al)
	}
	code, v = do(t, h, "POST", "/api/modeop", `{"op":"delete","n":1}`)
	if code != 200 || len(v["modes"].([]any)) != 1 || fmt.Sprint(v["deleted"]) != "[1 TEST]" {
		t.Fatalf("delete: %d %v", code, v)
	}
	if m := v["modes"].([]any)[0].(map[string]any); m["added"] != true {
		t.Errorf("remaining mode should be the added one: %v", m)
	}
	if code, _ := do(t, h, "POST", "/api/modeop", `{"op":"delete","n":1}`); code != 400 {
		t.Error("deleted the last mode")
	}
	if code, _ := do(t, h, "POST", "/api/modeop", `{"op":"rename"}`); code != 400 {
		t.Error("unknown op accepted")
	}
	// Squelch and options through the form.
	code, v = do(t, h, "POST", "/api/mode", `{"n":1,"rx":"151.82","tx":"151.82","narrow":false,"aliasIndex":1,`+
		`"rxSq":{"type":"TPL","tone":100},"txSq":{"type":"INV.DPL","code":"754"},`+
		`"options":{"busyInhibit":true,"xpand":true,"powerHigh":false,"local":true}}`)
	if code != 200 {
		t.Fatalf("squelch: %d %v", code, v)
	}
	m := v["modes"].([]any)[0].(map[string]any)
	if fmt.Sprint(m["rxSq"], m["txSq"], m["options"]) != "map[tone:100 type:TPL] map[code:754 type:INV.DPL] map[busyInhibit:true local:true powerHigh:false xpand:true]" {
		t.Errorf("after squelch: %v %v %v", m["rxSq"], m["txSq"], m["options"])
	}
	if code, _ := do(t, h, "POST", "/api/mode", `{"n":1,"rx":"151.82","tx":"151.82","narrow":false,"aliasIndex":1,`+
		`"rxSq":{"type":"DPL","code":"024"},"txSq":{"type":"CSQ"}}`); code != 400 {
		t.Error("DPL 024 accepted")
	}
	// The Scan screen.
	code, v = do(t, h, "POST", "/api/scan", `{"talkBack":true,"priority":"Non-priority","hangTime":2,"list":[1]}`)
	if code != 200 || fmt.Sprint(v["scan"].(map[string]any)["list"]) != "[1]" || len(v["scanChanges"].([]any)) == 0 {
		t.Fatalf("scan: %d %v", code, v)
	}
	if code, _ := do(t, h, "POST", "/api/scan", `{"priority":"Non-priority","hangTime":9}`); code != 400 {
		t.Error("hang time 9 s accepted")
	}
	// External accessories: unsquelched flat audio and a CSQ detect output.
	pins := `[{"pin":4,"function":"CSQ Detect","output":true,"activeHigh":true},{"pin":6,"function":"Null"},` +
		`{"pin":8,"function":"Null","output":true},{"pin":9,"function":"Null"},{"pin":12,"function":"Null"},{"pin":14,"function":"Null"}]`
	code, v = do(t, h, "POST", "/api/accessories", `{"type":"General I/O","powerUpDelay":2.5,"rxUnmuted":true,"extMic":true,"pins":`+pins+`}`)
	if code != 200 {
		t.Fatalf("accessories: %d %v", code, v)
	}
	if ch := fmt.Sprint(v["accChanges"]); !strings.Contains(ch, "Unmuted/Flat") || !strings.Contains(ch, "CSQ Detect") {
		t.Errorf("accessory changes: %s", ch)
	}
	if code, _ := do(t, h, "POST", "/api/accessories", `{"type":"General I/O","powerUpDelay":2.5,"pins":[]}`); code != 400 {
		t.Error("accessories without pins accepted")
	}

	// Phone list: two entries, then none.
	code, v = do(t, h, "POST", "/api/phones", `[{"number":"5551234","show":"Phone Entry"},{"number":"*12#","show":"Phone Num"}]`)
	if code != 200 || len(v["phones"].([]any)) != 2 || !strings.Contains(fmt.Sprint(v["phoneChanges"]), "*12# (shows Phone Num)") {
		t.Fatalf("phones: %d %v", code, v)
	}
	if code, _ := do(t, h, "POST", "/api/phones", `[{"number":"12a","show":"Phone Entry"}]`); code != 400 {
		t.Error("a phone number with a letter accepted")
	}
	// No signalling systems here: RSS cannot add one, nor can the UI.
	if code, _ := do(t, h, "POST", "/api/signalling", `[{"access":"*"}]`); code != 400 {
		t.Error("a signalling system added")
	}
	code, v = do(t, h, "POST", "/api/phones", `[]`)
	if code != 200 || len(v["phones"].([]any)) != 0 {
		t.Fatalf("no phones: %d %v", code, v)
	}
}

func TestSettingsJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "MTEST")
	if err := os.WriteFile(p, testArchive(t), 0o644); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := settingsJSON([]string{p}, &b); err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err := json.Unmarshal(b.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"serial", "tot_s", "accessories", "modes", "radio_wide", "scan", "phones", "signalling"} {
		if _, ok := d[k]; !ok {
			t.Errorf("no %q in %s", k, b.String())
		}
	}
	m := d["modes"].([]any)[0].(map[string]any)
	if m["rx_hz"].(float64) <= 0 || m["n"] != 1.0 {
		t.Errorf("mode 1: %v", m)
	}
	if _, ok := d["accessories"].(map[string]any)["rxUnmuted"]; !ok {
		t.Error("no accessories.rxUnmuted")
	}
}
