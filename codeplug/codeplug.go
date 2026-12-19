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
	Index int    // 0-based position in the mode block
	Alias string // from the alias table, by the record's alias index
	RX    int64  // Hz; 0 when not set
	TX    int64  // Hz; 0 when not set (receive only)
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
		if a := int(m.Raw[aliasByte]) - 0x40; a >= 0 && a < len(aliases) {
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
