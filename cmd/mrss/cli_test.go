package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
)

// cli runs mrss as the shell would, and returns what it printed and its
// exit code.
func cli(t *testing.T, args ...string) (out, errOut string, code int) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	done := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); done <- b }()
	out = stdout(t, func() { code = run(args) })
	os.Stderr = old
	w.Close()
	return out, string(<-done), code
}

// cliDir is a folder with MTEST, and MSIG: the same with a DTMF/PHONE
// system between the modes and the aliases.
func cliDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	b := laidOutArchive(t)
	os.WriteFile(filepath.Join(dir, "MTEST"), b, 0o644)
	a, err := archive.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	cp := a.Codeplug[:]
	sys := make([]byte, 22)
	copy(sys, []byte{0x29, 0, 0x79, 0x1e})
	copy(sys[8:], []byte{0xbf, 0xff, 0xff, 0xff, 0xcf, 0xff, 0xff, 0xff, 0x12, 0x04, 0, 0x10})
	const sig = 0x6c + 3 + 15
	for i := sig; i < sig+3+22+3+8; i++ {
		cp[i] = 0
	}
	al := block(cp, sig, codeplug.TypeSignalling, sys)
	end := block(cp, al, codeplug.TypeAliases, []byte("TEST    "))
	for _, f := range [][2]int{{0x5c, end}, {0x61, 0x2d80 + sig}, {0x67, 0x2d80 + al}} {
		cp[f[0]], cp[f[0]+1] = byte(f[1]>>8), byte(f[1])
	}
	cp[0x6b] = 0
	var s byte
	for _, c := range cp[0x13:0x6b] {
		s += c
	}
	cp[0x6b] = -s
	os.WriteFile(filepath.Join(dir, "MSIG"), a.Encode(0x5a), 0o644)
	return dir
}

func plug(t *testing.T, p string) *codeplug.Codeplug {
	t.Helper()
	a, err := load(p)
	if err != nil {
		t.Fatal(err)
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestCLIEdits runs each editing command and reads the file it wrote.
func TestCLIEdits(t *testing.T) {
	dir := cliDir(t)
	csq := codeplug.Squelch{Type: "CSQ"}
	for _, k := range []struct {
		name, in, args string // args without ARCHIVE and OUT
		ok             func(c *codeplug.Codeplug) bool
	}{
		{"narrow", "MTEST", "1", func(c *codeplug.Codeplug) bool { return c.Modes()[0].Narrow }},
		{"wide", "narrow", "test", func(c *codeplug.Codeplug) bool { return !c.Modes()[0].Narrow }},
		{"set", "MTEST", "1 151.82", func(c *codeplug.Codeplug) bool {
			m := c.Modes()[0]
			return m.RX == 151_820_000 && m.TX == 151_820_000
		}},
		{"set", "MTEST", "TEST 151.88 154.57", func(c *codeplug.Codeplug) bool {
			m := c.Modes()[0]
			return m.RX == 151_880_000 && m.TX == 154_570_000
		}},
		{"set", "MTEST", "1 151.88 0", func(c *codeplug.Codeplug) bool { return c.Modes()[0].TX <= 0 }},
		{"alias", "MTEST", "1 murs3", func(c *codeplug.Codeplug) bool { return c.Modes()[0].Alias == "MURS3" }},
		{"tot", "MTEST", "90", func(c *codeplug.Codeplug) bool { return c.TOT() == 90 }},
		{"squelch", "MTEST", "1 tpl:100 inv:23", func(c *codeplug.Codeplug) bool {
			m := c.Modes()[0]
			return m.RXSq == codeplug.Squelch{Type: "TPL", Tone: 100} && m.TXSq == codeplug.Squelch{Type: "INV.DPL", Code: "023"}
		}},
		{"squelch", "MTEST", "1 dpl:754", func(c *codeplug.Codeplug) bool {
			m := c.Modes()[0]
			return m.RXSq == codeplug.Squelch{Type: "DPL", Code: "754"} && m.TXSq == m.RXSq
		}},
		{"squelch", "squelch", "1 csq", func(c *codeplug.Codeplug) bool { m := c.Modes()[0]; return m.RXSq == csq && m.TXSq == csq }},
		{"options", "MTEST", "1 busy=on xpand=yes high=off local=1", func(c *codeplug.Codeplug) bool {
			o := c.Modes()[0].ModeOptions
			return o.BusyInhibit && o.XPand && !o.PowerHigh && o.Local
		}},
		{"add", "MTEST", "", func(c *codeplug.Codeplug) bool { return len(c.Modes()) == 2 && c.Modes()[1].AliasIndex < 0 }},
		{"display", "add", "2 murs1", func(c *codeplug.Codeplug) bool { return c.Modes()[1].Alias == "MURS1" }},
		{"copy", "display", "murs1 1", func(c *codeplug.Codeplug) bool { return c.Modes()[0].Alias == "MURS1" }},
		{"delete", "display", "test", func(c *codeplug.Codeplug) bool { return len(c.Modes()) == 1 && c.Modes()[0].Alias == "MURS1" }},
		{"display", "MTEST", "1 number", func(c *codeplug.Codeplug) bool { return c.Modes()[0].AliasIndex < 0 }},
		{"scan", "add", "list=1,2 talkback=on activetone=on priority=single prio=1 priotone=on hang=2s sample=1.5", func(c *codeplug.Codeplug) bool {
			s := c.Scan()
			return s.TalkBack && s.ActiveTone && s.PriorityTone && s.Priority == "Single Priority" && s.PriorityMode == 1 &&
				s.HangTime > 1.98 && s.HangTime < 2.02 && s.SampleRate > 1.48 && s.SampleRate < 1.52
		}},
		{"scan", "add", "list=all hang=1", func(c *codeplug.Codeplug) bool { return len(c.Scan().List) == 2 }},
		{"scan", "MTEST", "list=none hang=1", func(c *codeplug.Codeplug) bool { return len(c.Scan().List) == 0 }},
		{"accessories", "MTEST", "delay=3 type=remote rxaudio=flat extmic=on txflat=post", func(c *codeplug.Codeplug) bool {
			a := c.Accessories()
			return a.Type == "Remote" && a.RXUnmuted && a.ExtMic && a.TXPost && a.PowerUpDelay == 3 &&
				a.Pins[5].Function == "I/O Hook" && a.Pins[5].Debounce
		}},
		{"accessories", "MTEST", "pin4=csq pin8.dir=in pin8=public pin8.debounce=on pin8.level=high", func(c *codeplug.Codeplug) bool {
			a := c.Accessories()
			p := a.Pins[2]
			return a.Custom && a.Pins[0].Function == "CSQ Detect" && p.Pin == 8 && !p.Output && p.Debounce && p.ActiveHigh &&
				p.Function == "Public Address"
		}},
		{"phones", "MTEST", "5551234 *12#:num 911:alias=test", func(c *codeplug.Codeplug) bool {
			p := c.Phones()
			return len(p) == 3 && p[0].Number == "5551234" && p[0].Show == "Phone Entry" && p[1].Number == "*12#" &&
				p[1].Show == "Phone Num" && p[2].Show == "Alias" && p[2].Alias == 0
		}},
		{"phones", "phones", "none", func(c *codeplug.Codeplug) bool { return len(c.Phones()) == 0 }},
		{"signalling", "MSIG", "system=1 access=12* deaccess=9 sidetone=on shortsidetone=on automonitor=on nooverridebcl=off duration=continuous interval=82.5ms pretime=0.495 pause=2.013s", func(c *codeplug.Codeplug) bool {
			d := c.Signalling()[0]
			return d.Access == "12*" && d.Deaccess == "9" && d.Sidetone && d.ShortSidetone && d.AutoMonitor && !d.NoOverrideBCL &&
				d.Duration == 0 && d.Interval == 0.0825 && d.Pretime == 0.495 && d.Pause == 2.013
		}},
		{"phonesys", "MSIG", "1 1", func(c *codeplug.Codeplug) bool { return c.Modes()[0].PhoneSys() == 1 }},
		{"radiowide", "MTEST", "a=talk b=lcd c=hi scan=scan/nuisdel/prog unmute=and/std startup=hi tot=15s rekey=on handset=on color=green channels=20 powerup=monitor protocol=2.0", func(c *codeplug.Codeplug) bool {
			w := c.RadioWide()
			return w.ButtonA == "Talkaround" && w.TalkaroundCSQ && w.ButtonB == "LCD BackLight" && w.ButtonC == "Hi/Low Power" &&
				w.ScanButton == "Scan/NuisDel/Prog" && w.AndStd && w.StartHigh && w.TOT == 15 && w.TOTRekey && w.Handset &&
				w.Green && w.Channels == 20 && w.Monitor && w.MOOIS2
		}},
	} {
		t.Run(k.name+" "+k.args, func(t *testing.T) {
			in, out := filepath.Join(dir, k.in), filepath.Join(dir, k.name)
			tmp := out + ".new"
			before, _ := os.ReadFile(in)
			_, e, code := cli(t, append([]string{k.name, in, tmp}, strings.Fields(k.args)...)...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, e)
			}
			if c := plug(t, tmp); !k.ok(c) {
				t.Errorf("wrong result: %+v %+v %+v", c.Modes(), c.RadioWide(), c.Accessories())
			}
			if after, _ := os.ReadFile(in); !bytes.Equal(before, after) {
				t.Error("the input file changed")
			}
			// An existing OUT is never overwritten.
			if _, _, code := cli(t, append([]string{k.name, in, tmp}, strings.Fields(k.args)...)...); code != 1 {
				t.Errorf("overwrote OUT: exit %d", code)
			}
			os.Rename(tmp, out) // the next case may build on it
		})
	}
}

// TestCLIRefuses: a bad command line exits non-zero, says why, and writes
// nothing.
func TestCLIRefuses(t *testing.T) {
	dir := cliDir(t)
	in, sig, out := filepath.Join(dir, "MTEST"), filepath.Join(dir, "MSIG"), filepath.Join(dir, "OUT")
	for _, l := range []string{
		"narrow IN OUT", "narrow IN OUT 9", "narrow IN OUT nobody",
		"set IN OUT 1", "set IN OUT 1 x", "set IN OUT 1 151.82 x", "set IN OUT 9 151.82",
		"alias IN OUT 1", "alias IN OUT 1 MUCHTOOLONG", "alias IN OUT 9 A",
		"tot IN OUT", "tot IN OUT x", "tot IN OUT 256",
		"squelch IN OUT 1", "squelch IN OUT 1 tpl:x", "squelch IN OUT 1 dpl", "squelch IN OUT 1 dpl:024", "squelch IN OUT 1 pl:100",
		"squelch IN OUT 1 csq x", "squelch IN OUT 9 csq", "squelch IN OUT 1 tpl:68",
		"options IN OUT 1", "options IN OUT 1 busy=maybe", "options IN OUT 1 what=on", "options IN OUT 9 busy=on",
		"delete IN OUT 1", "delete IN OUT", "delete IN OUT 9", "copy IN OUT 1 9", "copy IN OUT 9 1", "display IN OUT 9 A",
		"scan IN OUT", "scan IN OUT hang", "scan IN OUT hang=x", "scan IN OUT hang=9", "scan IN OUT list=9", "scan IN OUT talkback=x",
		"scan IN OUT hang=1 list=1 priority=dual", "scan IN OUT priority=x", "scan IN OUT prio=9", "scan IN OUT what=1",
		"accessories IN OUT", "accessories IN OUT delay", "accessories IN OUT delay=9", "accessories IN OUT type=x",
		"accessories IN OUT pin5=null", "accessories IN OUT pin4.what=1", "accessories IN OUT rxaudio=x", "accessories IN OUT what=1",
		"phones IN OUT", "phones IN OUT 12a", "phones IN OUT 12:what", "phones IN OUT 12:alias=nobody", "phones IN OUT 1 2 3 4 5 6 7 8 9 10",
		"signalling IN OUT", "signalling IN OUT sidetone=on", "signalling SIG OUT system=2", "signalling SIG OUT system=x",
		"signalling SIG OUT sidetone", "signalling SIG OUT sidetone=x", "signalling SIG OUT pause=x", "signalling SIG OUT what=1",
		"signalling SIG OUT access=123456789",
		"phonesys IN OUT 1", "phonesys IN OUT x 1", "phonesys IN OUT 1 1", "phonesys SIG OUT 9 1",
		"radiowide IN OUT", "radiowide IN OUT a", "radiowide IN OUT a=x", "radiowide IN OUT what=1", "radiowide IN OUT tot=300",
		"decrypt IN", "encrypt IN", "encrypt IN OUT 0", "encrypt IN OUT 256", "settings IN OUT",
		"info NONE", "show NONE", "dump NONE", "settings NONE", "decrypt NONE OUT", "encrypt NONE OUT",
	} {
		args := strings.Fields(l)
		for i := range args {
			switch args[i] {
			case "IN":
				args[i] = in
			case "SIG":
				args[i] = sig
			case "OUT":
				args[i] = out
			case "NONE":
				args[i] = filepath.Join(dir, "NONE")
			}
		}
		if _, e, code := cli(t, args...); code != 1 || !strings.HasPrefix(e, "mrss: ") {
			t.Errorf("%s: exit %d, %q", l, code, e)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s: wrote OUT", l)
			os.Remove(out)
		}
	}
	for _, args := range [][]string{{"show"}, {"nonsense", in}} {
		if _, e, code := cli(t, args...); code != 2 || !strings.Contains(e, "usage:") {
			t.Errorf("%v: exit %d, %q", args, code, e)
		}
	}
	// Outside the band RSS warns; mrss writes the file and says so.
	if _, e, code := cli(t, "set", in, out, "1", "146.52"); code != 0 || !strings.Contains(e, "out of range") {
		t.Errorf("out of band: exit %d, %q", code, e)
	}
}

// TestCLIReads covers the commands that only print or convert.
func TestCLIReads(t *testing.T) {
	dir := cliDir(t)
	in, sig := filepath.Join(dir, "MTEST"), filepath.Join(dir, "MSIG")
	want := func(out, name string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if !strings.Contains(out, p) {
				t.Errorf("%s: no %q in:\n%s", name, p, out)
			}
		}
	}
	out, _, code := cli(t, "version")
	want(out, "version", "mrss "+version)
	if code != 0 {
		t.Errorf("version: exit %d", code)
	}
	out, _, _ = cli(t, "info", in, sig)
	want(out, "info", in, sig, "serial  TESTSERIAL", "model   M43DGC90J2AA", "Dec 18 2026")

	busy := filepath.Join(dir, "busy")
	if _, e, code := cli(t, "options", in, busy, "1", "busy=on", "xpand=on"); code != 0 {
		t.Fatal(e)
	}
	out, _, _ = cli(t, "show", busy)
	want(out, "show", "TEST", "151.9400", "25 kHz", "CSQ", "tx-inhibit-on-busy x-pand", "(none: RSS cannot add a system)",
		"General I/O (custom: no)", "Phone List (F7):\n  (none)")
	phoned, scanned := filepath.Join(dir, "phoned"), filepath.Join(dir, "scanned")
	if _, e, code := cli(t, "phones", sig, phoned, "5551234"); code != 0 {
		t.Fatal(e)
	}
	if _, e, code := cli(t, "scan", phoned, scanned, "list=1", "hang=1", "priority=single", "prio=1"); code != 0 {
		t.Fatal(e)
	}
	out, _, _ = cli(t, "show", scanned)
	want(out, "show with systems", `access "*"  deaccess "#"`, "5551234", "Priority one channel    mode 1")
	rpt := filepath.Join(dir, "MRPT")
	os.WriteFile(rpt, repeaterArchive(t), 0o644)
	out, _, _ = cli(t, "show", rpt)
	want(out, "show an R1225", "Repeater Enable", "alias=01", "not yet checked on an R1225")
	port := filepath.Join(dir, "MPORT")
	os.WriteFile(port, portableArchive(t), 0o644)
	out, _, _ = cli(t, "show", port)
	want(out, "show a P1225", "Battery Options (F3):", "not yet checked on a portable")

	out, _, _ = cli(t, "dump", in)
	if n := strings.Count(out, "\n"); n != 640/16 {
		t.Errorf("dump: %d lines", n)
	}
	want(out, "dump", "000: 54 45 53 54", "TESTSERIAL")

	out, _, _ = cli(t, "settings", in)
	var doc settingsDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil || len(doc.Modes) != 1 || doc.Modes[0].RXHz != 151_940_000 {
		t.Errorf("settings: %v %+v", err, doc)
	}

	// decrypt, then encrypt with the archive's own key: the same file.
	plain, again, other := filepath.Join(dir, "plain"), filepath.Join(dir, "again"), filepath.Join(dir, "other")
	for _, a := range [][]string{{"decrypt", in, plain}, {"encrypt", plain, again}, {"encrypt", plain, other, "0x21"}} {
		if _, e, code := cli(t, a...); code != 0 {
			t.Fatalf("%v: %s", a, e)
		}
	}
	b0, _ := os.ReadFile(in)
	b1, _ := os.ReadFile(again)
	b2, _ := os.ReadFile(other)
	bp, _ := os.ReadFile(plain)
	if !bytes.Equal(b0, b1) || bytes.Equal(b0, b2) || !bytes.Contains(bp, []byte("TESTSERIAL")) {
		t.Error("decrypt and encrypt do not round-trip")
	}
}

// TestUIFiles uploads an archive to the page and downloads it again.
func TestUIFiles(t *testing.T) {
	s := &session{dir: t.TempDir()}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/upload", s.upload)
	mux.HandleFunc("GET /api/download", s.download)
	h := localOnly(mux)
	get := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = "127.0.0.1:8225"
		r.Header.Set("X-Mrss", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get("/api/download?name=MTEST"); w.Code != 400 {
		t.Errorf("download with nothing open: %d", w.Code)
	}
	if code, _ := do(t, h, "POST", "/api/upload?name=MBAD", "not an archive"); code != 400 {
		t.Errorf("a file that is no archive: %d", code)
	}
	b := testArchive(t)
	if code, v := do(t, h, "POST", "/api/upload?name=../../MTEST", string(b)); code != 200 || len(v["modes"].([]any)) != 1 {
		t.Fatalf("upload: %d %v", code, v)
	}
	w := get("/api/download?name=mnew")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), `"MNEW"`) {
		t.Fatalf("download: %d %v", w.Code, w.Header())
	}
	was, _ := archive.Decode(b)
	got, err := archive.Decode(w.Body.Bytes())
	if err != nil || !bytes.Equal(got.Codeplug[0x13:], was.Codeplug[0x13:]) {
		t.Errorf("downloaded archive: %v, or another codeplug", err)
	}
	if w := get("/api/download?name=not/a/name"); w.Code != 400 {
		t.Errorf("bad download name: %d", w.Code)
	}
}

// TestOtherSignallingTypes: a system that is not DTMF/PHONE is named, not
// read as one, and neither the command nor the page changes it.
func TestOtherSignallingTypes(t *testing.T) {
	dir := cliDir(t)
	b, err := os.ReadFile(filepath.Join(dir, "MSIG"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := archive.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	const at = 0x6c + 3 + 15 // the signalling block
	a.Codeplug[at+3] = 0x2b
	a.Codeplug[at+2] -= 2
	in := filepath.Join(dir, "MQCII")
	os.WriteFile(in, a.Encode(0x5a), 0o644)
	c := plug(t, in)
	l := c.Signalling()
	if len(l) != 1 || l[0] != (codeplug.DTMF{Other: "QCII"}) {
		t.Fatalf("read as %+v", l)
	}
	if out, _, _ := cli(t, "show", in); !strings.Contains(out, "QCII  (not decoded)") {
		t.Errorf("show does not name it:\n%s", out)
	}
	if err := c.SetSignalling(0, codeplug.DTMF{Interval: .1, Pretime: .1, Pause: .1}); err == nil {
		t.Error("a QCII system was changed as if DTMF/PHONE")
	}
}
