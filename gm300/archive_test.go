package gm300

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

// The vector was made with an independent Python model of GM300.EXE's
// routine (file offset 0xb816), with the GM300's checksum at 0x11.
const (
	vecPlain  = "544553543030303030310a0b0c0d0e0f5afa12131415161718191a1b1c1d1e1f202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f"
	vecCipher = "544553543030303030315387b6891b0b5a5545a84aaed7df828285773139633d6d8a47880878b8ed803e34d0149c8838318da1d72e9d6cae305c876f5f579d48"
)

func TestScrambleVector(t *testing.T) {
	plain, _ := hex.DecodeString(vecPlain)
	want, _ := hex.DecodeString(vecCipher)
	if headerSum(plain) != plain[sumAt] {
		t.Fatalf("vector's header sum")
	}
	b := bytes.Clone(plain)
	archive.Scramble(b, true)
	if !bytes.Equal(b, want) {
		t.Fatalf("encrypt:\n got %x\nwant %x", b, want)
	}
}

func TestRoundTrip(t *testing.T) {
	var a Archive
	copy(a.Image[:], "TEST000001")
	for i := serialLen; i < Size; i++ {
		a.Image[i] = byte(i * 7)
	}
	for _, key := range []byte{0, 1, 0x7f, 0x80, 0xff} {
		f := a.Encode(key)
		if key == 0 && !bytes.Equal(f, a.Image[:]) {
			t.Errorf("key 0 should write the image unscrambled")
		}
		b, err := Decode(f)
		if err != nil {
			t.Fatalf("key %#x: %v", key, err)
		}
		if b.Image != a.Image || b.Key() != key {
			t.Errorf("key %#x: round trip differs", key)
		}
	}
	f := a.Encode(0x42)
	f[100] ^= 1 // past the header: decodes, since only the header is summed
	if _, err := Decode(f); err != nil {
		t.Errorf("damaged body: %v", err)
	}
	f[0] = 'U' // plain serial byte: the header sum is off by one
	if _, err := Decode(f); err == nil {
		t.Errorf("damaged header accepted")
	}
	if _, err := Decode(f[:Size-1]); err == nil {
		t.Errorf("short file accepted")
	}
}

// TestRSSArchives decodes every archive GM300 RSS saved and re-encodes it
// with its own key: the result must be the same file, byte for byte. Set
// MRSS_GM300_ARCHIVES to a folder of them (they hold serial numbers, so
// they are not in the repo).
func TestRSSArchives(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_GM300_ARCHIVES")
	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil || len(b) != Size {
			continue
		}
		a, err := Decode(b)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
			continue
		}
		if got := a.Encode(a.Key()); !bytes.Equal(got, b) {
			t.Errorf("%s: re-encoded file differs", filepath.Base(f))
		}
		n++
	}
	if n == 0 {
		t.Fatalf("no %d-byte archives in %s", Size, dir)
	}
	t.Logf("%d archives round-tripped", n)
}
