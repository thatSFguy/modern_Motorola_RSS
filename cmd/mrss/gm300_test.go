package main

import (
	"bytes"
	"os"
	"path/filepath"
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
	if ok, _ := gm300Cmd("show", []string{orig}); ok {
		t.Errorf("show should not be taken by the GM300 code")
	}
}
