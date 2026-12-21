package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
)

// gmServer serves the UI with a made-up GM300 archive open.
func gmServer(t *testing.T) (*session, func(method, path string, body any) (int, []byte)) {
	t.Helper()
	b, err := os.ReadFile(gmTestFile(t))
	if err != nil {
		t.Fatal(err)
	}
	s := &session{dir: t.TempDir()}
	if err := s.open("gm.804", b); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.handler())
	t.Cleanup(srv.Close)
	return s, func(method, path string, body any) (int, []byte) {
		t.Helper()
		j, ok := body.([]byte)
		if !ok {
			j, _ = json.Marshal(body)
		}
		r, _ := http.NewRequest(method, srv.URL+path, bytes.NewReader(j))
		r.Header.Set("X-Mrss", "1")
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, out
	}
}

func TestGM300UI(t *testing.T) {
	s, call := gmServer(t)
	var st gmState
	edit := func(c gmChange) {
		t.Helper()
		st = gmState{}
		if code, b := call("POST", "/api/gm300/edit", c); code != 200 || json.Unmarshal(b, &st) != nil {
			t.Fatalf("%s: %d %s", c.Op, code, b)
		}
	}
	if _, b := call("GET", "/", nil); !bytes.Contains(b, []byte("/api/gm300/edit")) {
		t.Error("the page is not the GM300 one")
	}
	if code, b := call("GET", "/api/gm300", nil); code != 200 || json.Unmarshal(b, &st) != nil || st.Changed || st.Family != "GM300" || len(st.Modes) != 1 {
		t.Fatalf("state: %d %s", code, b)
	}
	for _, p := range gm300.AccPins {
		if st.PinFuncs[p] == nil {
			t.Errorf("pin %d: null functions break the page", p)
		}
	}
	m := st.Modes[0]
	m.Rx, m.Tx = 460_000_000, 0
	m.RxSq = gm300.Squelch{Type: "DPL", Code: "023"}
	edit(gmChange{Op: "mode", Mode: m})
	if st.Modes[0].Rx != m.Rx || st.Modes[0].RxSq != m.RxSq || !st.Changed || len(st.Changes) != 2 {
		t.Errorf("mode: %+v, changes %q", st.Modes[0], st.Changes)
	}
	edit(gmChange{Op: "addMode", After: 1, Name: 5})
	if len(st.Modes) != 2 || st.Modes[1].Name != 5 {
		t.Errorf("addMode: %+v", st.Modes)
	}
	first := st.Modes[0].Name
	edit(gmChange{Op: "moveMode", I: 0, To: 2})
	if st.Modes[0].Name != 5 || st.Modes[1].Name != first {
		t.Errorf("moveMode: %+v", st.Modes)
	}
	edit(gmChange{Op: "copyMode", I: 1, To: 1, Scans: true})
	if st.Modes[0].Name != 5 || !reflect.DeepEqual(st.Modes[0].ScanList, st.Modes[1].ScanList) || st.Modes[0].TOT != st.Modes[1].TOT {
		t.Errorf("copyMode: %+v", st.Modes)
	}
	edit(gmChange{Op: "deleteMode", I: 0})
	if len(st.Modes) != 1 || st.Modes[0].Name != first {
		t.Errorf("deleteMode: %+v", st.Modes)
	}
	edit(gmChange{Op: "addMode", After: 1, Name: 5})
	sc := st.Scan
	sc.TalkBack = !sc.TalkBack
	edit(gmChange{Op: "scan", Scan: sc})
	edit(gmChange{Op: "wide", Wide: gm300.RadioWide{Handset: true}})
	if st.Scan != sc || !st.Wide.Handset {
		t.Errorf("scan %+v, wide %+v", st.Scan, st.Wide)
	}
	edit(gmChange{Op: "external", Acc: gm300.Accessory{External: "Remote"}})
	acc := st.Acc
	acc.Delay, acc.Pins[0].High = 0.17, !acc.Pins[0].High
	edit(gmChange{Op: "acc", Acc: acc})
	if st.Acc.External != "Remote" || !st.Acc.Custom || st.Acc.Delay != 0.17 || st.Acc.Pins[0] != acc.Pins[0] {
		t.Errorf("accessory %+v", st.Acc)
	}
	y := st.Systems[0]
	y.PTTID, y.RetryWait = "Pre", 2.8
	edit(gmChange{Op: "system", Sys: y})
	if st.Systems[0] != y {
		t.Errorf("system %+v", st.Systems)
	}
	edit(gmChange{Op: "addCall"})
	c := st.Calls[0]
	c.ID = "2ABC"
	edit(gmChange{Op: "call", Call: c})
	if st.Calls[0] != c {
		t.Errorf("call %+v", st.Calls)
	}

	// Refused changes leave the archive alone.
	before := s.g.Image
	bad := m
	bad.Rx = -1
	halfway := acc
	halfway.Delay, halfway.Pins = 0.34, []gm300.AccPin{{Pin: 5, Function: "x"}}
	for _, c := range []any{gmChange{Op: "mode", Mode: bad}, gmChange{Op: "mode", I: 7, Mode: m}, gmChange{Op: "acc", Acc: halfway},
		gmChange{Op: "deleteCall", I: 3}, gmChange{Op: "nonsense"}, []byte("{")} {
		if code, b := call("POST", "/api/gm300/edit", c); code != 400 || s.g.Image != before {
			t.Errorf("%+v: %d %s", c, code, b)
		}
	}

	// Save writes a new file, never over another, and only a DOS name.
	for _, name := range []string{"new.804", "NEW.804", "../x", "toolongname", ""} {
		code, b := call("POST", "/api/gm300/save", map[string]string{"Name": name})
		if (code == 200) != (name == "new.804") {
			t.Errorf("save %q: %d %s", name, code, b)
		}
	}
	saved, err := gmLoad(filepath.Join(s.dir, "NEW.804"))
	if err != nil {
		t.Fatal(err)
	}
	if ms, err := saved.Modes(); err != nil || len(ms) != 2 || ms[0].Rx != m.Rx {
		t.Errorf("saved %+v %v", ms, err)
	}
	edit(gmChange{Op: "deleteCall"})
	if code, b := call("POST", "/api/gm300/revert", nil); code != 200 || json.Unmarshal(b, &st) != nil || len(st.Modes) != 1 {
		t.Errorf("revert: %d %s", code, b)
	}

	// The 1225's parts of the server do not touch it, and opening another
	// family's file changes the page.
	if code, b := call("POST", "/api/save", map[string]string{"name": "MX"}); code != 400 {
		t.Errorf("1225 save: %d %s", code, b)
	}
	if _, b := call("GET", "/api/archive", nil); !bytes.Contains(b, []byte(`"open":false,"gm300":true`)) {
		t.Errorf("1225 state: %s", b)
	}
	if code, _ := call("POST", "/api/open?name=x", make([]byte, gm300.Size)); code != 400 || s.g == nil {
		t.Errorf("a damaged file: %d, open %v", code, s.g != nil)
	}
	if code, b := call("POST", "/api/open?name=MTEST", untestedArchive(t).Encode(0x5a)); code != 200 || s.g != nil {
		t.Errorf("a 1225 file: %d %s", code, b)
	}
	if _, b := call("GET", "/", nil); bytes.Contains(b, []byte("/api/gm300/edit")) {
		t.Error("the page stayed the GM300 one")
	}
	for _, p := range []string{"edit", "revert", "save"} {
		if code, _ := call("POST", "/api/gm300/"+p, map[string]string{}); code != 400 {
			t.Errorf("%s with a 1225 file open: %d", p, code)
		}
	}
}

// TestServe starts the UI as the command does and fetches the page.
func TestServe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	failed := make(chan int, 1)
	go func() { failed <- run([]string{"ui", "-open=false", "-addr", "127.0.0.1:0", gmTestFile(t)}) }()
	line := make(chan string, 1)
	go func() {
		b := make([]byte, 200)
		n, _ := r.Read(b)
		line <- string(b[:n])
	}()
	var url string
	select {
	case l := <-line:
		os.Stdout = old
		_, l, _ = strings.Cut(l, "open ")
		url, _, _ = strings.Cut(l, " ")
	case <-failed:
		os.Stdout = old
		t.Fatal("mrss ui stopped")
	case <-time.After(10 * time.Second):
		os.Stdout = old
		t.Fatal("mrss ui did not start")
	}
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if b, _ := io.ReadAll(resp.Body); resp.StatusCode != 200 || !bytes.Contains(b, []byte("GM300")) {
		t.Errorf("%s: %d", url, resp.StatusCode)
	}
	for name, args := range map[string][]string{
		"no such file":   {"ui", "-open=false", "/no/such"},
		"port in use":    {"ui", "-open=false", "-addr", strings.Trim(strings.TrimPrefix(url, "http://"), "/")},
		"sim, no file":   {"ui", "-open=false", "-sim"},
		"unknown flag":   {"ui", "-nonsense"},
		"not an archive": {"ui", "-open=false", os.Args[0]},
	} {
		if run(args) == 0 {
			t.Errorf("%s: no error", name)
		}
	}
}
