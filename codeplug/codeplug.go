// Package codeplug reads and edits the codeplug of a Radius M1225 VHF
// radio (models M43…, 150–174 MHz), as found in an RSS archive.
//
// The codeplug holds a run of blocks from 0x6C. Each block is
//
//	[type][count][check][count entries]
//
// and its bytes, check included, sum to zero mod 256. Known types:
// 0x2F modes (channels), 15 bytes each; 0x5A (unknown), 22 bytes each;
// 0x5E aliases, 8 characters each. See docs/CODEPLUG.md.
package codeplug

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	firstBlock = 0x6c

	TypeModes   = 0x2f
	TypeUnknown = 0x5a
	TypeAliases = 0x5e
)

var entrySize = map[byte]int{TypeModes: 15, TypeUnknown: 22, TypeAliases: 8}

// Block is one block of the codeplug.
type Block struct {
	At    int // offset of the type byte
	Type  byte
	Count int
	Size  int // bytes per entry
}

func (b Block) data() (int, int) { return b.At + 3, b.At + 3 + b.Count*b.Size }

// Codeplug is a view on a codeplug image; edits change the image.
type Codeplug struct {
	img    []byte
	Blocks []Block
}

// Parse finds the blocks in img (the 640-byte image from an archive).
// It stops at the first block of unknown type, and fails if a known
// block does not sum to zero, so a misread layout is never edited.
func Parse(img []byte) (*Codeplug, error) {
	c := &Codeplug{img: img}
	if len(img) < firstBlock {
		return nil, errors.New("codeplug too short")
	}
	if s := sum(img[headerStart:firstBlock]); s != 0 {
		return nil, fmt.Errorf("radio-wide area 0x13–0x6b does not sum to zero (%#02x)", s)
	}
	for o := firstBlock; o+3 <= len(img); {
		t := img[o]
		size, ok := entrySize[t]
		if !ok {
			break
		}
		b := Block{At: o, Type: t, Count: int(img[o+1]), Size: size}
		_, end := b.data()
		if end > len(img) {
			return nil, fmt.Errorf("block %#02x at %#03x runs past the end", t, o)
		}
		if s := sum(img[o:end]); s != 0 {
			return nil, fmt.Errorf("block %#02x at %#03x does not sum to zero (%#02x)", t, o, s)
		}
		c.Blocks = append(c.Blocks, b)
		o = end
	}
	if c.block(TypeModes) == nil {
		return nil, errors.New("no mode block at 0x6c: not an M1225 codeplug this tool knows")
	}
	return c, nil
}

func sum(b []byte) byte {
	var s byte
	for _, c := range b {
		s += c
	}
	return s
}

func (c *Codeplug) block(t byte) *Block {
	for i := range c.Blocks {
		if c.Blocks[i].Type == t {
			return &c.Blocks[i]
		}
	}
	return nil
}

// fix sets b's check byte so the block sums to zero again.
func (c *Codeplug) fix(b *Block) {
	_, end := b.data()
	c.img[b.At+2] = 0
	c.img[b.At+2] = -sum(c.img[b.At:end])
}

// Aliases are the names shown on the radio's display.
func (c *Codeplug) Aliases() []string {
	b := c.block(TypeAliases)
	if b == nil {
		return nil
	}
	start, _ := b.data()
	out := make([]string, b.Count)
	for i := range out {
		out[i] = strings.TrimRight(string(c.img[start+8*i:start+8*i+8]), " ")
	}
	return out
}

// Mode is one channel record.
type Mode struct {
	Index      int    // 0-based position in the mode block
	AliasIndex int    // index into Aliases, -1 if none
	Alias      string // from the alias table, by the record's alias index
	RX         int64  // Hz; 0 when not set
	TX         int64  // Hz; 0 when not set (receive only)
	// Narrow is 12.5 kHz channel spacing; otherwise 20/25/30 kHz.
	Narrow bool
	Raw    [15]byte
}

// IF is the receiver's first IF: the receive word holds the local
// oscillator, IF above the receive frequency.
const IF = 44_850_000

const (
	aliasByte  = 0
	rxWord     = 1
	txWord     = 4
	narrowByte = 13
	narrowBit  = 0x08
)

// Modes decodes every channel record.
func (c *Codeplug) Modes() []Mode {
	b := c.block(TypeModes)
	start, _ := b.data()
	aliases := c.Aliases()
	out := make([]Mode, b.Count)
	for i := range out {
		m := &out[i]
		m.Index = i
		copy(m.Raw[:], c.img[start+15*i:])
		m.AliasIndex = -1
		if a := int(m.Raw[aliasByte]) - 0x40; a >= 0 && a < len(aliases) {
			m.AliasIndex = a
			m.Alias = aliases[a]
		}
		if lo := Synth(m.Raw[rxWord : rxWord+3]); lo > 0 {
			m.RX = lo - IF
		}
		m.TX = Synth(m.Raw[txWord : txWord+3])
		m.Narrow = m.Raw[narrowByte]&narrowBit != 0
	}
	return out
}

// SetNarrow sets mode i's channel spacing and fixes the block check.
func (c *Codeplug) SetNarrow(i int, narrow bool) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	start, _ := b.data()
	p := &c.img[start+15*i+narrowByte]
	if narrow {
		*p |= narrowBit
	} else {
		*p &^= narrowBit
	}
	c.fix(b)
	return nil
}

// Synth decodes a 3-byte synthesizer word to the frequency it tunes, in
// Hz, as 1225RSS.DLL does for VHF (seg2:2868 and seg2:29b0). It returns
// 0 for an empty word (FFFFFF) and -1 for EEEEEE, which RSS treats
// specially.
//
//	bits 23–22 r: reference divider; 16.8 MHz / 7, 8 or 7.5506
//	bits 21–20 s: channel step 6.25, 5, 3.75 or 2.5 kHz
//	bit  19    m: prescaler, 4 when set, else 8
//	bits 18–9  N: fractional numerator, over (reference / step)
//	bits  8–5  B, bits 4–0 A: the integer divider
//
//	f = ref × (N/(ref/step) + 16 − B + (33 − A)·P − 6)
func Synth(w []byte) int64 {
	v := uint32(w[0])<<16 | uint32(w[1])<<8 | uint32(w[2])
	switch v {
	case 0xffffff:
		return 0
	case 0xeeeeee:
		return -1
	}
	r := v >> 22 & 3
	s := v >> 20 & 3
	m := v >> 19 & 1
	n := float64(v >> 9 & 0x3ff)
	bb := float64(v >> 5 & 0xf)
	a := float64(v & 0x1f)

	div := 7.550561797752809 // r = 1 or 3
	switch r {
	case 0:
		div = 7
	case 2:
		div = 8
	}
	ref := 16_800_000 / div
	step := [4]float64{6250, 5000, 3750, 2500}[s]
	p := 8.0
	if m == 1 {
		p = 4
	}
	x := n/(ref/step) + 16 - bb + (33-a)*p - 6
	return int64(math.Floor(x*ref*1e-5*1e5 + 0.5))
}

// Limits this tool accepts for a frequency. The bench radios carry
// 144.39 MHz, below the 150–174 MHz model range, so RSS accepts some
// out-of-band entries; Band reports what is outside 150–174.
const (
	MinHz = 136_000_000
	MaxHz = 174_000_000
)

// InBand reports whether hz is inside the M43's 150–174 MHz range.
func InBand(hz int64) bool { return hz >= 150_000_000 && hz <= 174_000_000 }

var steps = [4]int64{6250, 5000, 3750, 2500}

// refs in the order RSS tries them (1225RSS.DLL seg2:16a4), with the
// code stored in bits 23–22.
var refs = [3]struct {
	hz   int64
	code uint32
}{{2_100_000, 2}, {2_400_000, 0}, {2_225_000, 1}}

// pickRef is RSS's reference choice for a synthesized frequency: the
// first reference whose multiple-fraction is clear of 0, ½ and 1 by 5%,
// then by 2%, else 2.1 MHz.
func pickRef(f int64) int {
	for _, w := range [2][4]float64{{0.05, 0.45, 0.55, 0.95}, {0.02, 0.48, 0.52, 0.98}} {
		for i, r := range refs {
			q := float64(f) / float64(r.hz)
			fr := q - math.Trunc(q)
			if (fr > w[0] && fr < w[1]) || (fr > w[2] && fr < w[3]) {
				return i
			}
		}
	}
	return 0
}

// EncodeSynth is the inverse of Synth: the word RSS stores for a
// synthesizer frequency f (Hz). rx selects the receive word, whose
// prescaler is 8 (the transmit word's is 4). f is the synthesized
// frequency, so for receive it is the RX frequency plus IF.
func EncodeSynth(f int64, rx bool) ([]byte, error) {
	ri := pickRef(f)
	ref := refs[ri].hz
	s := -1
	for i, st := range steps {
		if f%st == 0 && ref%st == 0 {
			s = i
			break
		}
	}
	if s < 0 {
		return nil, fmt.Errorf("%.5f MHz is not a multiple of 6.25, 5, 3.75 or 2.5 kHz", float64(f)/1e6)
	}
	p, m := int64(4), uint32(1)
	if rx {
		p, m = 8, 0
	}
	k := f / ref
	n := (f - k*ref) / steps[s]
	b := 16 - p + ((10-k)%p+p)%p
	a := 33 - (k-10+b)/p
	if a < 0 || a > 31 || n > 1023 {
		return nil, fmt.Errorf("%.5f MHz cannot be synthesized", float64(f)/1e6)
	}
	v := refs[ri].code<<22 | uint32(s)<<20 | m<<19 | uint32(n)<<9 | uint32(b)<<5 | uint32(a)
	return []byte{byte(v >> 16), byte(v >> 8), byte(v)}, nil
}

// vcoBands are the transmit VCO steering bands (1225RSS.DLL data
// 0x356/0x3a6, codes at 0x20c): the code goes in byte 11, bits 0–2.
var vcoBands = [10][3]float64{
	{145.0, 147.6, 0}, {147.6, 151.2, 0}, {151.2, 154.8, 1}, {154.8, 158.4, 2},
	{158.4, 162.0, 3}, {162.0, 165.6, 4}, {165.6, 169.2, 5}, {169.2, 172.8, 6},
	{172.8, 176.41, 7}, {176.41, 184.0, 7},
}

func vcoCode(tx int64) byte {
	m := float64(tx) * 1e-6
	for _, b := range vcoBands {
		if m >= b[0] && m < b[1] {
			return byte(b[2])
		}
	}
	return 0
}

// spurFlag is byte 12 bit 0x40: set when the receive frequency is within
// 15 kHz of a harmonic of ~1.9874 MHz (seg2:2ee0).
func spurFlag(rx int64) byte {
	off := int64(15000)
	if rx >= 403_000_000 {
		off = 12500
	}
	di := int64(float64(rx) * 1e-6 * 0.5032206119162641)
	lo, hi := di*1987399, (di+1)*1987001
	if hi > rx+off && rx-off > lo {
		return 0
	}
	return 0x40
}

const (
	vcoByte  = 11
	spurByte = 12
)

// SetFreq retunes mode i. tx 0 makes it receive-only (FFFFFF).
func (c *Codeplug) SetFreq(i int, rx, tx int64) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	for _, f := range []int64{rx, tx} {
		if f != 0 && (f < MinHz || f > MaxHz) {
			return fmt.Errorf("%.5f MHz is outside %d–%d MHz", float64(f)/1e6, MinHz/1_000_000, MaxHz/1_000_000)
		}
	}
	if rx == 0 {
		return errors.New("a mode needs a receive frequency")
	}
	rw, err := EncodeSynth(rx+IF, true)
	if err != nil {
		return fmt.Errorf("RX: %w", err)
	}
	tw := []byte{0xff, 0xff, 0xff}
	if tx != 0 {
		if tw, err = EncodeSynth(tx, false); err != nil {
			return fmt.Errorf("TX: %w", err)
		}
	}
	if c.talkaroundAt() != 0 {
		if _, err := EncodeSynth(rx, false); err != nil {
			return fmt.Errorf("talkaround on %.5f MHz: %w", float64(rx)/1e6, err)
		}
	}
	start, _ := b.data()
	r := c.img[start+15*i : start+15*i+15]
	copy(r[rxWord:], rw)
	copy(r[txWord:], tw)
	if tx != 0 {
		r[vcoByte] = r[vcoByte]&^7 | vcoCode(tx)
	}
	r[spurByte] = r[spurByte]&^0x40 | spurFlag(rx)
	if at := c.talkaroundAt(); at != 0 {
		if err := c.talkEntry(at, i, rx); err != nil {
			return err
		}
		c.fixTalkaround(at)
	}
	c.fix(b)
	return nil
}

// SetAlias renames alias n (as numbered by Mode.AliasIndex): up to 8
// characters, upper case letters, digits, space and . - / are safe.
func (c *Codeplug) SetAlias(n int, name string) error {
	b := c.block(TypeAliases)
	if b == nil || n < 0 || n >= b.Count {
		return fmt.Errorf("alias %d does not exist", n)
	}
	if len(name) > 8 {
		return fmt.Errorf("alias %q is longer than 8 characters", name)
	}
	for _, ch := range name {
		if ch < 0x20 || ch > 0x7e {
			return fmt.Errorf("alias %q: only printable ASCII", name)
		}
	}
	start, _ := b.data()
	copy(c.img[start+8*n:start+8*n+8], fmt.Sprintf("%-8s", name))
	c.fix(b)
	return nil
}

// SetModeAlias points mode i at alias n of the alias table.
func (c *Codeplug) SetModeAlias(i, n int) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	if n < 0 || n >= len(c.Aliases()) {
		return fmt.Errorf("alias %d does not exist", n)
	}
	start, _ := b.data()
	c.img[start+15*i+aliasByte] = byte(0x40 + n)
	c.fix(b)
	return nil
}

// Tones guesses a mode's TPL (CTCSS) tones from bytes 7–10. This is
// inferred from two modes RSS labelled, not from the DLL: a TX word of
// 165600/tone in bytes 9–10, an RX word of 3·165600/tone in bytes 7–8,
// 0 for carrier squelch. DPL is not decoded. A result that is not
// within 0.3 Hz of a standard tone is reported as 0 with ok false.
func (m Mode) Tones() (rx, tx float64, ok bool) {
	guess := func(v int, k float64) (float64, bool) {
		if v == 0 {
			return 0, true
		}
		t := k / float64(v)
		for _, s := range CTCSS {
			if math.Abs(t-s) < 0.3 {
				return s, true
			}
		}
		return 0, false
	}
	rx, okr := guess(int(m.Raw[7])<<8|int(m.Raw[8]), 3*165600)
	tx, okt := guess(int(m.Raw[9])<<8|int(m.Raw[10]), 165600)
	return rx, tx, okr && okt
}

// CTCSS is the standard tone list RSS offers.
var CTCSS = []float64{67.0, 69.3, 71.9, 74.4, 77.0, 79.7, 82.5, 85.4, 88.5, 91.5,
	94.8, 97.4, 100.0, 103.5, 107.2, 110.9, 114.8, 118.8, 123.0, 127.3, 131.8,
	136.5, 141.3, 146.2, 151.4, 156.7, 162.2, 167.9, 173.8, 179.9, 186.2,
	192.8, 203.5, 210.7, 218.1, 225.7, 233.6, 241.8, 250.3}

// The radio-wide settings sit in 0x13–0x6B; byte 0x6B makes that range
// sum to zero (true of all 16 archives RSS saved that we have).
const (
	headerStart = 0x13
	headerCheck = 0x6b
	totByte     = 0x43 // time-out timer, seconds; RSS 3.2 shows 60 as 0x3C
)

// TOT is the transmit time-out timer in seconds.
func (c *Codeplug) TOT() int { return int(c.img[totByte]) }

// SetTOT sets the time-out timer: 0–255 seconds, as RSS 3.2 allows
// (it calls 300 out of range).
func (c *Codeplug) SetTOT(sec int) error {
	if sec < 0 || sec > 255 {
		return fmt.Errorf("time-out timer %d s: RSS allows 0–255", sec)
	}
	c.img[totByte] = byte(sec)
	c.fixHeader()
	return nil
}
