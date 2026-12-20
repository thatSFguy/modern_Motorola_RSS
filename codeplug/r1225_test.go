package codeplug

import (
	"bytes"
	"testing"
)

// r1225Words are receive words RSS 3.2 saved for an R1225 retuned to each
// frequency (the MRA, MRU and MRV saves of TestModelsMatchRSS), with byte
// 13's band select. Only the words and frequencies are copied here: the
// saves themselves carry a serial number.
var r1225Words = []struct {
	model string
	rx    int64
	word  [3]byte
	third byte
}{
	{"M44GRC90C2AA", 444_005_000, [3]byte{0x42, 0x6f, 0xae}, 1},
	{"M44GRC90C2AA", 446_150_000, [3]byte{0x01, 0xf5, 0xa0}, 1},
	{"M44GRC90C2AA", 448_000_000, [3]byte{0x01, 0xf7, 0xf0}, 1},
	{"M44GRC90C2AA", 450_000_000, [3]byte{0x01, 0xfa, 0x70}, 1},
	{"M44GRC90C2AA", 452_000_000, [3]byte{0x01, 0xfc, 0xf0}, 1},
	{"M44GRC90C2AA", 456_000_000, [3]byte{0x02, 0x01, 0xf0}, 2},
	{"M44GRC90C2AA", 460_000_000, [3]byte{0x02, 0x06, 0xf0}, 2},
	{"M44GRC90C2AA", 463_000_000, [3]byte{0x02, 0x0a, 0xb0}, 2},
	{"M44GRC90C2AA", 465_000_000, [3]byte{0x02, 0x0d, 0x30}, 4},
	{"M44GRC90C2AA", 467_562_500, [3]byte{0x02, 0x10, 0x64}, 4},
	{"M44GRC90C2AA", 469_000_000, [3]byte{0x02, 0x12, 0x30}, 4},
	{"M44GRC90C2AA", 473_000_000, [3]byte{0x02, 0x17, 0x30}, 4},
	{"M43GRC90C2AA", 146_340_000, [3]byte{0x52, 0x55, 0x3c}, 1},
	{"M43GRC90C2AA", 151_820_000, [3]byte{0x52, 0x66, 0x4c}, 1},
}

// TestR1225RxWord decodes and encodes the R1225's integer-N receive word
// (synthIntN, encodeIntN) and its byte 13 band select (rxThird) at the
// points RSS saved. It runs without the saves; TestModelsMatchRSS checks
// whole codeplugs when MRSS_RSS_MODELS is set.
//
// Not covered, because no save shows them: the band-select edges between
// the points above (mrss splits the band in thirds, a guess), and the
// other R1225 models (M43GRC90C1AA, M44GRC90C4AA/C5AA, M03/M04GRC90C2AA),
// for which the integer-N word itself is assumed.
func TestR1225RxWord(t *testing.T) {
	for _, v := range r1225Words {
		m := ModelByNumber(v.model)
		if m == nil || !m.IntNRX {
			t.Fatalf("%s: not an integer-N model", v.model)
		}
		c := &Codeplug{Model: m}
		if got := c.rxFreq(v.word[:]); got != v.rx {
			t.Errorf("%s % x: decoded %d Hz, RSS showed %d", v.model, v.word, got, v.rx)
		}
		w, err := c.rxWordFor(v.rx, []byte{0, 0, 0})
		if err != nil || !bytes.Equal(w, v.word[:]) {
			t.Errorf("%s %d Hz: encoded % x %v, RSS saved % x", v.model, v.rx, w, err, v.word)
		}
		if got := m.Band.rxThird(v.rx); got != v.third {
			t.Errorf("%s %d Hz: band select %d, RSS saved %d", v.model, v.rx, got, v.third)
		}
	}
}

// TestEncodeIntN covers what the RSS points do not: the bits RSS keeps
// from the old word, the step choice, and refusals.
func TestEncodeIntN(t *testing.T) {
	// Bits 21, 19 and 0 come from the old word; the rest are replaced.
	w, err := encodeIntN(405_150_000, false, []byte{0xff, 0xff, 0xff})
	if err != nil || !bytes.Equal(w, []byte{0x29, 0xfa, 0x71}) {
		t.Errorf("kept bits: % x %v, want 29 fa 71", w, err)
	}
	// The first step that divides the LO: 3.75 kHz, then 2.5 kHz.
	for _, c := range []struct {
		f    int64
		code byte
	}{{405_150_000, 0}, {405_155_000, 1}, {405_153_750, 2}, {405_152_500, 3}} {
		w, err := encodeIntN(c.f, false, []byte{0, 0, 0})
		if err != nil || w[0]>>6 != c.code || synthIntN(w) != c.f {
			t.Errorf("%d Hz: % x %v (step code %d, decodes to %d)", c.f, w, err, w[0]>>6, synthIntN(w))
		}
	}
	if _, err := encodeIntN(405_151_000, false, []byte{0, 0, 0}); err == nil {
		t.Error("a frequency on no step was accepted")
	}
	if _, err := encodeIntN(2_000_000_000, false, []byte{0, 0, 0}); err == nil {
		t.Error("N beyond 11 bits was accepted")
	}
	// Unset and "no receive" words.
	if synthIntN([]byte{0xff, 0xff, 0xff}) != 0 || synthIntN([]byte{0xee, 0xee, 0xee}) != -1 {
		t.Error("unset words")
	}
}
