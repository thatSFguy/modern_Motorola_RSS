package archive

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

// The vector was made with an independent Python model of the DLL's
// routine (seg2:0f94 in 1225RSS.DLL), so this checks the Go port against it.
const (
	vecPlain  = "544553543030303030310a0b0c0d0e0f5a1112131415161718191a1b1c1d1e1f202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f"
	vecCipher = "544553543030303030315387b6891b0b5abe7cc161c7cec8a9abac9858268a2644e35ee1675193c697071f3963e5930128e298c8058a47872745ee5046bc84b1"
)

func TestScrambleVector(t *testing.T) {
	plain, _ := hex.DecodeString(vecPlain)
	want, _ := hex.DecodeString(vecCipher)
	b := bytes.Clone(plain)
	Scramble(b, true)
	if !bytes.Equal(b, want) {
		t.Fatalf("encrypt:\n got %x\nwant %x", b, want)
	}
	Scramble(b, false)
	if !bytes.Equal(b, plain) {
		t.Fatalf("decrypt:\n got %x\nwant %x", b, plain)
	}
}

func TestRoundTrip(t *testing.T) {
	var a Archive
	copy(a.Codeplug[:], "869XXX0001")
	for i := serialLen; i < CodeplugSize; i++ {
		a.Codeplug[i] = byte(i * 7)
	}
	copy(a.Trailer[:], "JKAS01M43DGC90J2AANov 17 2026test\x00")
	for _, key := range []byte{0, 1, 0x7f, 0x80, 0xff} {
		f := a.Encode(key)
		if len(f) != Size {
			t.Fatalf("key %#x: %d bytes", key, len(f))
		}
		b, err := Decode(f)
		if err != nil {
			t.Fatalf("key %#x: %v", key, err)
		}
		if b.Codeplug != a.Codeplug || b.Trailer != a.Trailer {
			t.Fatalf("key %#x: round trip changed the archive", key)
		}
		if key != 0 && bytes.Equal(f[0x20:0x40], a.Codeplug[0x20:0x40]) {
			t.Fatalf("key %#x: codeplug was not scrambled", key)
		}
	}
	in := a.Info()
	if in.Model != "M43DGC90J2AA" || in.Date != "Nov 17 2026" || in.Comment != "test" || in.Product != "JKAS01" {
		t.Fatalf("info %+v", in)
	}
}

func TestDecodeRejects(t *testing.T) {
	if _, err := Decode(make([]byte, 10)); err == nil {
		t.Fatal("short file accepted")
	}
	var a Archive
	f := a.Encode(0x42)
	f[0x30] ^= 1 // not covered by the checksum: still decodes
	if _, err := Decode(f); err != nil {
		t.Fatal(err)
	}
	f[3] ^= 1 // in the header: must fail
	if _, err := Decode(f); err == nil {
		t.Fatal("damaged header accepted")
	}
}

// TestRealArchives decodes archives saved by RSS itself, and re-encodes
// each with its own key, which must give back the identical file. Point
// MRSS_ARCHIVES at a folder of them (e.g. C:\MRSS\1225 copied out of the
// VM); they are not in the repo because they carry serial numbers.
func TestRealArchives(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_ARCHIVES")
	n := 0
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := os.ReadFile(p)
		if err != nil || len(f) != Size {
			return err
		}
		a, err := Decode(f)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		if g := a.Encode(f[keyAt]); !bytes.Equal(g, f) {
			t.Errorf("%s: re-encoding gives a different file", p)
		}
		n++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatalf("no %d-byte archives in %s", Size, dir)
	}
	t.Logf("%d archives", n)
}
