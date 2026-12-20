package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

// untestedArchive is testArchive turned into an M33DGC90J2AA: a model
// mrss edits but has never read from or written to a radio (same band,
// so only the model differs).
func untestedArchive(t *testing.T) *archive.Archive {
	t.Helper()
	a, err := archive.Decode(testArchive(t))
	if err != nil {
		t.Fatal(err)
	}
	a.Codeplug[0x0a], a.Codeplug[0x0b], a.Codeplug[0x0c] = 0x0c, 0x0a, '1'
	copy(a.Trailer[6:], "M33DGC90J2AA")
	return a
}

// useSim points the read and write commands at sim instead of a port.
func useSim(t *testing.T, sim *radio.Sim) {
	t.Helper()
	old := openPort
	openPort = func(string) (radio.Port, error) { return simPort{sim}, nil }
	t.Cleanup(func() { openPort = old })
}

func simImage(t *testing.T, sim *radio.Sim) [radio.CodeplugSize]byte {
	t.Helper()
	img, err := radio.ReadCodeplug(simPort{sim}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return img.Codeplug
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// testedArchive is testArchive decoded: an M43DGC90J2AA.
func testedArchive(t *testing.T) *archive.Archive {
	t.Helper()
	a, err := archive.Decode(testArchive(t))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// otherTOT is cp with the radio-wide time-out timer at 30 s, as a radio
// that differs from the archive about to be written.
func otherTOT(t *testing.T, cp [radio.CodeplugSize]byte) [radio.CodeplugSize]byte {
	t.Helper()
	c, err := codeplug.Parse(cp[:])
	if err != nil {
		t.Fatal(err)
	}
	w := c.RadioWide()
	w.TOT = 30
	if err := c.SetRadioWide(w); err != nil {
		t.Fatal(err)
	}
	return cp
}

// TestReadRefusesUntested: mrss read saves no archive of a model nobody
// has read from a radio, unless -untested says this is that first test.
func TestReadRefusesUntested(t *testing.T) {
	dir := t.TempDir()
	useSim(t, radio.NewSim(untestedArchive(t).Codeplug))

	out := filepath.Join(dir, "MREAD")
	err := readRadio([]string{"sim", out})
	if err == nil || !strings.Contains(err.Error(), "has not been tried on a radio") {
		t.Fatalf("read of an untested model: %v", err)
	}
	if exists(out) {
		t.Error("an archive was saved despite the refusal")
	}
	if !exists(out + ".bin") {
		t.Error("the raw read was not kept")
	}

	out = filepath.Join(dir, "MREAD2")
	if err := readRadio([]string{"-untested", "sim", out}); err != nil {
		t.Fatalf("read -untested: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	a, err := archive.Decode(b)
	if err != nil || a.Codeplug[0x0b] != 0x0a {
		t.Errorf("read -untested saved %v, model byte %#02x", err, a.Codeplug[0x0b])
	}
}

// TestReadRefusesUnknown: model bytes mrss does not know are a model
// nobody has tried, so the read is refused too; -untested with -model
// saves it.
func TestReadRefusesUnknown(t *testing.T) {
	dir := t.TempDir()
	a := testedArchive(t)
	a.Codeplug[0x0a], a.Codeplug[0x0b], a.Codeplug[0x0c] = 0x0c, 0x7f, '1'
	useSim(t, radio.NewSim(a.Codeplug))

	out := filepath.Join(dir, "MREAD")
	err := readRadio([]string{"-model", "M43DGC90J2AA", "sim", out})
	if err == nil || !strings.Contains(err.Error(), "has not read this model from a radio") {
		t.Fatalf("read of unknown model bytes: %v", err)
	}
	if exists(out) || !exists(out+".bin") {
		t.Errorf("archive saved %v, raw kept %v", exists(out), exists(out+".bin"))
	}
	out = filepath.Join(dir, "MREAD2")
	if err := readRadio([]string{"-untested", "-model", "M43DGC90J2AA", "sim", out}); err != nil || !exists(out) {
		t.Errorf("read -untested -model: %v", err)
	}

	// The UI has no override: it refuses.
	s := &session{dir: t.TempDir(), sim: radio.NewSim(a.Codeplug)}
	do(t, uiMux(s), "POST", "/api/radio/read", `{"port":"simulator"}`)
	if st, msg := waitState(t, s); st != "error" || !strings.Contains(msg, "has not read this model") {
		t.Errorf("UI read of unknown model bytes: %s %q", st, msg)
	}
}

// TestReadTested: the same read of the tested model is saved, so the
// refusal above is the model's doing and not the simulator's.
func TestReadTested(t *testing.T) {
	useSim(t, radio.NewSim(testedArchive(t).Codeplug))
	out := filepath.Join(t.TempDir(), "MREAD")
	if err := readRadio([]string{"sim", out}); err != nil {
		t.Fatal(err)
	}
	if !exists(out) {
		t.Error("no archive saved")
	}
}

// TestWriteRefusesUntested: mrss write refuses an untested model before
// it touches the radio: no read, no backup, nothing written.
func TestWriteRefusesUntested(t *testing.T) {
	dir := t.TempDir()
	a := untestedArchive(t)
	src := filepath.Join(dir, "MNEW")
	if err := os.WriteFile(src, a.Encode(0x5a), 0o644); err != nil {
		t.Fatal(err)
	}
	radioCP := otherTOT(t, a.Codeplug) // so a write would change the radio
	sim := radio.NewSim(radioCP)
	useSim(t, sim)

	err := writeRadio([]string{"-y", "sim", src})
	if err == nil || !strings.Contains(err.Error(), "has not been tried on a radio") {
		t.Fatalf("write of an untested model: %v", err)
	}
	if got := simImage(t, sim); !bytes.Equal(got[:], radioCP[:]) {
		t.Error("the radio was changed")
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Errorf("files beside the archive: %v (want only MNEW: no backup read)", files)
	}
}

// TestWriteTested: the tested model is written through the same path.
func TestWriteTested(t *testing.T) {
	dir := t.TempDir()
	a := testedArchive(t)
	radioCP := otherTOT(t, a.Codeplug)
	sim := radio.NewSim(radioCP)
	useSim(t, sim)
	src := filepath.Join(dir, "MNEW")
	os.WriteFile(src, a.Encode(0x5a), 0o644)
	if err := writeRadio([]string{"-y", "sim", src}); err != nil {
		t.Fatal(err)
	}
	if got := simImage(t, sim); !bytes.Equal(got[radio.WriteFrom:], a.Codeplug[radio.WriteFrom:]) {
		t.Error("the radio does not match the archive after the write")
	}
}

// waitState polls the UI's job until it leaves "running".
func waitState(t *testing.T, s *session) (string, string) {
	t.Helper()
	h := uiMux(s)
	for i := 0; i < 300; i++ {
		_, v := do(t, h, "GET", "/api/job", "")
		if st, _ := v["state"].(string); st != "running" {
			msg, _ := v["message"].(string)
			return st, msg
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("job still running")
	return "", ""
}

// TestUIRefusesUntested: the page's radio connection refuses an untested
// model both ways.
func TestUIRefusesUntested(t *testing.T) {
	a := untestedArchive(t)

	// Read: the radio is read but nothing is saved or opened.
	dir := t.TempDir()
	s := &session{dir: dir, sim: radio.NewSim(a.Codeplug)}
	h := uiMux(s)
	if code, v := do(t, h, "POST", "/api/radio/read", `{"port":"simulator"}`); code != 200 {
		t.Fatalf("read: %d %v", code, v)
	}
	st, msg := waitState(t, s)
	if st != "error" || !strings.Contains(msg, "has not been tried on a radio") {
		t.Errorf("UI read of an untested model: %s %q", st, msg)
	}
	if files, _ := os.ReadDir(dir); len(files) != 0 || s.a != nil {
		t.Errorf("after the refused read: files %v, open %v", files, s.a != nil)
	}

	// Write: refused before the backup read, radio unchanged.
	dir = t.TempDir()
	s = &session{dir: dir}
	if err := s.open("MNEW", a.Encode(0x5a)); err != nil {
		t.Fatal(err)
	}
	radioCP := otherTOT(t, a.Codeplug)
	s.sim = radio.NewSim(radioCP)
	h = uiMux(s)
	if code, v := do(t, h, "POST", "/api/radio/write", `{"port":"simulator"}`); code != 200 {
		t.Fatalf("write: %d %v", code, v)
	}
	st, msg = waitState(t, s)
	if st != "error" || !strings.Contains(msg, "has not been tried on a radio") {
		t.Errorf("UI write of an untested model: %s %q", st, msg)
	}
	if got := simImage(t, s.sim); !bytes.Equal(got[:], radioCP[:]) {
		t.Error("the radio was changed")
	}
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Errorf("files after the refused write: %v (no backup read expected)", files)
	}
}
