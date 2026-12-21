package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
)

func TestGM300Cmd(t *testing.T) {
	dir := t.TempDir()
	var a gm300.Archive
	copy(a.Image[:], "TEST000001")
	for i := 10; i < gm300.Size; i++ {
		a.Image[i] = 0xff
	}
	orig := filepath.Join(dir, "orig")
	os.WriteFile(orig, a.Encode(0x33), 0o644)
	plain, again := filepath.Join(dir, "plain"), filepath.Join(dir, "again")
	if ok, err := gm300Cmd("decrypt", []string{orig, plain}); !ok || err != nil {
		t.Fatalf("decrypt: %v %v", ok, err)
	}
	if ok, err := gm300Cmd("encrypt", []string{plain, again, "0x33"}); !ok || err != nil {
		t.Fatalf("encrypt: %v %v", ok, err)
	}
	b1, _ := os.ReadFile(orig)
	b2, _ := os.ReadFile(again)
	if !bytes.Equal(b1, b2) {
		t.Errorf("decrypt then encrypt with the same key changed the file")
	}
	if ok, _ := gm300Cmd("phones", []string{orig}); ok {
		t.Errorf("phones should not be taken by the GM300 code")
	}
}

// stdout runs f and returns what it printed.
func stdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan []byte)
	go func() { b, _ := io.ReadAll(r); done <- b }()
	f()
	os.Stdout = old
	w.Close()
	return string(<-done)
}

func TestGM300CmdOutputAndErrors(t *testing.T) {
	dir := t.TempDir()
	var a gm300.Archive
	copy(a.Image[:], "TEST000001")
	orig := filepath.Join(dir, "orig")
	os.WriteFile(orig, a.Encode(0x33), 0o644)

	out := stdout(t, func() {
		if ok, err := gm300Cmd("info", []string{orig}); !ok || err != nil {
			t.Errorf("info: %v %v", ok, err)
		}
	})
	if !strings.Contains(out, "GM300") || !strings.Contains(out, "serial  TEST000001") {
		t.Errorf("info printed %q", out)
	}
	out = stdout(t, func() {
		if ok, err := gm300Cmd("dump", []string{orig}); !ok || err != nil {
			t.Errorf("dump: %v %v", ok, err)
		}
	})
	if n := strings.Count(out, "\n"); n != gm300.Size/16 || !strings.Contains(out, "TEST000001") {
		t.Errorf("dump printed %d lines", n)
	}

	// Files of another size, and no file, go to the 1225 code.
	other := filepath.Join(dir, "other")
	os.WriteFile(other, make([]byte, 1000), 0o644)
	for _, args := range [][]string{{other}, {filepath.Join(dir, "none")}, {}} {
		if ok, _ := gm300Cmd("info", args); ok {
			t.Errorf("info %v taken by the GM300 code", args)
		}
	}

	damaged := filepath.Join(dir, "damaged")
	b := a.Encode(0x33)
	b[0] = 'U'
	os.WriteFile(damaged, b, 0o644)
	plain := filepath.Join(dir, "plain")
	for name, args := range map[string][]string{
		"info damaged":     {"info", damaged},
		"dump damaged":     {"dump", damaged},
		"decrypt damaged":  {"decrypt", damaged, plain},
		"encrypt damaged":  {"encrypt", damaged, plain},
		"decrypt one file": {"decrypt", orig},
		"encrypt one file": {"encrypt", orig},
		"key 0":            {"encrypt", orig, plain, "0"},
		"key 256":          {"encrypt", orig, plain, "256"},
		"key text":         {"encrypt", orig, plain, "x"},
	} {
		if ok, err := gm300Cmd(args[0], args[1:]); !ok || err == nil {
			t.Errorf("%s: %v %v, want an error", name, ok, err)
		}
	}
	if _, err := os.Stat(plain); err == nil {
		t.Error("a refused command wrote its output")
	}
}
