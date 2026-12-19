package codeplug

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// The blocks of a bench M43DGC90J2AA (no serial number in them), saved by
// RSS 3.2. The frequencies are known from the bench notes.
const benchBlocks = "2f0aef40906df59a89af0000000080000000419061169a7dcf00000000800000" +
	"0042917116984daf000000008040000043920df59a89af000000008000000047" +
	"9215f59a89af0000000080000000449225b598f9ce000000008100000045923d" +
	"b59911ce0000000081000000469255b59929ce0000000081000000481059f699" +
	"fdae0000000081000000490051f689a1ae00000000810000005a01372900791e" +
	"00000000bfffffffcfffffff1204001000005e0a7053494d504c455820415052" +
	"53202020204752504b543120204752504b543220204d555253312020204d5552" +
	"53322020204d555253332020204752504b543320204d555253342020204d5552" +
	"5335202020"

func benchImage(t *testing.T) []byte {
	t.Helper()
	b, err := hex.DecodeString(benchBlocks)
	if err != nil {
		t.Fatal(err)
	}
	img := bytes.Repeat([]byte{0xff}, 0x280)
	copy(img[firstBlock:], b)
	return img
}

func TestModes(t *testing.T) {
	c, err := Parse(benchImage(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		alias  string
		rx, tx int64
	}{
		{"SIMPLEX", 146_520_000, 146_520_000},
		{"APRS", 144_390_000, 144_390_000},
		{"GRPKT1", 145_070_000, 145_090_000},
		{"GRPKT2", 147_560_000, 146_520_000},
		{"GRPKT3", 147_580_000, 146_520_000},
		{"MURS1", 151_820_000, 151_820_000},
		{"MURS2", 151_880_000, 151_880_000},
		{"MURS3", 151_940_000, 151_940_000},
		{"MURS4", 154_570_000, 154_570_000},
		{"MURS5", 154_600_000, 154_600_000},
	}
	ms := c.Modes()
	if len(ms) != len(want) {
		t.Fatalf("%d modes, want %d", len(ms), len(want))
	}
	for i, w := range want {
		m := ms[i]
		if m.Alias != w.alias || m.RX != w.rx || m.TX != w.tx || m.Narrow {
			t.Errorf("mode %d: %q rx %d tx %d narrow %v; want %q rx %d tx %d wide",
				i+1, m.Alias, m.RX, m.TX, m.Narrow, w.alias, w.rx, w.tx)
		}
	}
}

func TestSetNarrow(t *testing.T) {
	img := benchImage(t)
	orig := bytes.Clone(img)
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{10, 11, 12} {
		if err := c.SetNarrow(i, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Parse(img); err != nil {
		t.Fatalf("edited codeplug no longer parses: %v", err)
	}
	ms := c.Modes()
	for i, m := range ms {
		if m.Narrow != (i >= 10) {
			t.Errorf("mode %d narrow %v", i+1, m.Narrow)
		}
	}
	// Only the three narrow bytes and the block check may change.
	changed := 0
	for i := range img {
		if img[i] != orig[i] {
			changed++
		}
	}
	if changed != 4 {
		t.Errorf("%d bytes changed, want 4", changed)
	}
	for _, i := range []int{10, 11, 12} {
		if err := c.SetNarrow(i, false); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(img, orig) {
		t.Error("setting wide again did not restore the image")
	}
	if c.SetNarrow(13, true) == nil {
		t.Error("mode 14 of 13 accepted")
	}
}

func TestParseRejectsBadCheck(t *testing.T) {
	img := benchImage(t)
	img[firstBlock+10] ^= 1
	if _, err := Parse(img); err == nil {
		t.Fatal("a mode block that does not sum to zero was accepted")
	}
}

func TestSynthEmpty(t *testing.T) {
	if Synth([]byte{0xff, 0xff, 0xff}) != 0 || Synth([]byte{0xee, 0xee, 0xee}) != -1 {
		t.Fatal("special words")
	}
}
