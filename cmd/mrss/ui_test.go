package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modernize_Motorola_RSS/archive"
	"github.com/thatSFguy/modernize_Motorola_RSS/codeplug"
)

// testArchive builds a one-mode archive: alias TEST on 151.94 MHz.
func testArchive(t *testing.T) []byte {
	t.Helper()
	var a archive.Archive
	copy(a.Trailer[:], "JKAS01M43DGC90J2AADec 18 2026TEST\x00")
	cp := a.Codeplug[:]
	copy(cp, "TESTSERIAL")
	rx, err := codeplug.EncodeSynth(151_940_000+codeplug.IF, true)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := codeplug.EncodeSynth(151_940_000, false)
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
