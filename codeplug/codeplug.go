// Package codeplug reads and edits the codeplug of a Radius 1225 series
// radio, as found in an RSS archive. The layout was worked out on the
// M1225 VHF (M43…, 150–174 MHz); models.go lists the other models and how
// far each is understood.
//
// The codeplug holds a run of blocks from 0x6C. Each block is
//
//	[type][count][check][count entries]
//
// and its bytes, check included, sum to zero mod 256. Known types:
// 0x2F modes (channels), 15 bytes each; 0x5A signalling systems, 22 bytes
// each; 0x40 the phone list, 10 bytes each;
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

	TypeModes      = 0x2f
	TypeSignalling = 0x5a
	TypeAliases    = 0x5e
)

var entrySize = map[byte]int{TypeModes: 15, TypeSignalling: 22, TypePhone: phoneLen, TypeAliases: 8}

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
	// Model is the radio model, from codeplug bytes 0x0A–0x0C.
	Model *Model
}

// fixedAreas are the parts before the blocks. Each ends in its own check
// byte (0x12, 0x39, 0x6B) and sums to zero, as RSS checks them.
var fixedAreas = []struct {
	name       string
	start, end int
}{
	{"serial number", 0x00, 0x13},
	{"first radio-wide", 0x13, 0x3a},
	{"second radio-wide", 0x3a, firstBlock},
}

// Parse finds the blocks in img (the 640-byte image from an archive).
// It stops at the first block of unknown type, and fails if a known
// block does not sum to zero, so a misread layout is never edited.
func Parse(img []byte) (*Codeplug, error) {
	c := &Codeplug{img: img}
	if len(img) < firstBlock {
		return nil, errors.New("codeplug too short")
	}
	m, err := ModelOf(img)
	if err != nil {
		if img[0x0a]|img[0x0b]|img[0x0c] != 0 {
			return nil, err
		}
		m = ModelByNumber("M43DGC90J2AA") // a synthetic image with no model bytes (tests)
	}
	c.Model = m
	for _, a := range fixedAreas {
		if s := sum(img[a.start:a.end]); s != 0 {
			return nil, fmt.Errorf("%s area %#02x–%#02x does not sum to zero (%#02x)", a.name, a.start, a.end-1, s)
		}
	}
	for o := firstBlock; o+3 <= len(img); {
		t := img[o]
		size, ok := entrySize[t]
		if !ok {
			break
		}
		if t == TypeModes && m.Product == Repeater {
			size = rptRecLen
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

// rptRecLen is an R1225 mode record's length: the 15 bytes of the other
// models and one more (0 in every RSS save so far). RSS's Add on an R1225
// moved the used end by 16.
const rptRecLen = 16

// modeLen is the length of one mode record in this codeplug.
func (c *Codeplug) modeLen() int { return c.block(TypeModes).Size }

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
	RXSq   Squelch // RX squelch type and code
	TXSq   Squelch // TX squelch type and code
	// Scan is a P1225 Scan channel (Channel Type Scan): no frequencies,
	// receive word EEEEEE and transmit word FFFFFF.
	Scan bool
	ModeOptions
	Raw [15]byte
}

// IF is the receiver's first IF (1225RSS.DLL global 0x1d6, set at
// seg2:1638). The receive word holds the local oscillator: IF above the
// receive frequency on VHF, IF below it on UHF (seg2:2b5f).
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
		copy(m.Raw[:], c.img[start+c.modeLen()*i:])
		m.AliasIndex = -1
		if c.Model.Product == Repeater {
			// Byte 0 is the repeater's two-digit alias, not an alias table
			// index: ModeOptions.RptAlias.
		} else if a := int(m.Raw[aliasByte]) - 0x40; a >= 0 && a < len(aliases) {
			m.AliasIndex = a
			m.Alias = aliases[a]
		}
		m.RX = c.rxFreq(m.Raw[rxWord : rxWord+3])
		m.TX = synthB(m.Raw[txWord:txWord+3], c.Model.Band.UHF)
		m.Narrow = m.Raw[narrowByte]&narrowBit != 0
		m.RXSq, m.TXSq = c.squelchOf(m.Raw)
		m.ModeOptions = optionsOf(m.Raw, c.Model.Product)
		m.Scan = c.Model.Product == Portable && m.RX == -1
	}
	return out
}

// SetScanChannel makes P1225 mode i a Scan channel, as RSS's Channel Type
// Scan does: its frequencies are cleared. RSS needs one Conventional mode
// left. SetFreq makes it Conventional again.
func (c *Codeplug) SetScanChannel(i int) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	if c.Model.Product != Portable {
		return errors.New("Channel Type Scan is a portable (P1225) setting")
	}
	if c.Model.MaxModes == 2 {
		return errors.New("the 2-channel P1225 models have no Channel Type (RSS does not offer it)")
	}
	conv := 0
	for _, m := range c.Modes() {
		if !m.Scan && m.Index != i {
			conv++
		}
	}
	if conv == 0 {
		return errors.New("a P1225 needs at least one Conventional channel (RSS refuses otherwise)")
	}
	start, _ := b.data()
	r := c.img[start+c.modeLen()*i:]
	copy(r[rxWord:], []byte{0xee, 0xee, 0xee})
	copy(r[txWord:], []byte{0xff, 0xff, 0xff})
	c.fix(b)
	return nil
}

// SetNarrow sets mode i's channel spacing and fixes the block check.
func (c *Codeplug) SetNarrow(i int, narrow bool) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	start, _ := b.data()
	p := &c.img[start+c.modeLen()*i+narrowByte]
	if narrow {
		*p |= narrowBit
	} else {
		*p &^= narrowBit
	}
	c.fix(b)
	return nil
}

// Synth decodes a VHF 3-byte synthesizer word to the frequency it tunes,
// in Hz, as 1225RSS.DLL does (seg2:2868 and seg2:29b0). It returns 0 for
// an empty word (FFFFFF) and -1 for EEEEEE, which RSS treats specially.
//
//	bits 23–22 r: reference divider; 16.8 MHz / 7, 8 or 7.5506
//	bits 21–20 s: channel step 6.25, 5, 3.75 or 2.5 kHz
//	bit  19    m: prescaler select (VHF: 4 when set, else 8; UHF: 12)
//	bits 18–9  N: fractional numerator, over (reference / step)
//	bits  8–5  B, bits 4–0 A: the integer divider
//
//	f = ref × (N/(ref/step) + 16 − B + (33 − A)·P − 6)
func Synth(w []byte) int64 { return synthB(w, false) }

// synthB is Synth for either band. The prescaler comes from the band's
// nibble pair (seg2:329c: 0x48 VHF, 0xCC UHF), the nibble picked by m and
// mapped to P at seg2:27fc.
func synthB(w []byte, uhf bool) int64 {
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
	switch {
	case uhf:
		p = 12
	case m == 1:
		p = 4
	}
	x := n/(ref/step) + 16 - bb + (33-a)*p - 6
	return int64(math.Floor(x*ref*1e-5*1e5 + 0.5))
}

// synthIntN decodes the R1225 UHF receiver's integer-N word (seg2:2904
// and seg2:2b8a): bits 23–22 the step code, bit 20 the prescaler (64 when
// set, else 128), bits 18–8 N, bits 7–1 A; f = (N·P + A) × step.
func synthIntN(w []byte) int64 {
	v := uint32(w[0])<<16 | uint32(w[1])<<8 | uint32(w[2])
	switch v {
	case 0xffffff:
		return 0
	case 0xeeeeee:
		return -1
	}
	p := int64(128)
	if v>>20&1 == 1 {
		p = 64
	}
	n := int64(v >> 8 & 0x7ff)
	a := int64(v >> 1 & 0x7f)
	return (n*p + a) * steps[v>>22&3]
}

// rxFreq is the receive frequency a receive word tunes, 0 when unset.
func (c *Codeplug) rxFreq(w []byte) int64 {
	var lo int64
	if c.Model.IntNRX {
		lo = synthIntN(w)
	} else {
		lo = synthB(w, c.Model.Band.UHF)
	}
	switch {
	case lo <= 0:
		return lo
	case c.Model.Band.UHF:
		return lo + IF
	}
	return lo - IF
}

// rxWordFor is the receive word RSS stores for rx; old is the word it
// replaces (the integer-N word keeps three bits RSS never sets).
func (c *Codeplug) rxWordFor(rx int64, old []byte) ([]byte, error) {
	lo := rx + IF
	if c.Model.Band.UHF {
		lo = rx - IF
	}
	if c.Model.IntNRX {
		return encodeIntN(lo, !c.Model.Band.UHF, old)
	}
	return EncodeSynth(lo)
}

// encodeIntN is the integer-N receive word for LO frequency f (seg2:2278):
// the first step that divides f, P 64 on VHF and 128 on UHF.
func encodeIntN(f int64, vhf bool, old []byte) ([]byte, error) {
	code := -1
	for i, st := range steps {
		if f%st == 0 {
			code = i
			break
		}
	}
	if code < 0 {
		return nil, fmt.Errorf("%.5f MHz is not a multiple of 6.25, 5, 3.75 or 2.5 kHz", float64(f)/1e6)
	}
	p, pbit := int64(128), byte(0)
	if vhf {
		p, pbit = 64, 0x10
	}
	t := f / steps[code]
	n, a := t/p, t%p
	if n > 0x7ff {
		return nil, fmt.Errorf("%.5f MHz cannot be synthesized", float64(f)/1e6)
	}
	return []byte{old[0]&0x28 | byte(code)<<6 | pbit | byte(n>>8)&7, byte(n), old[2]&1 | byte(a)<<1}, nil
}

// Limits this tool accepts for a frequency. The bench radios carry
// 144.39 MHz, below the 150–174 MHz model range, so RSS accepts some
// out-of-band entries; Band reports what is outside 150–174.
const (
	MinHz = 136_000_000
	MaxHz = 174_000_000
)

// InBand reports whether hz is inside the M43's 150–174 MHz range.
//
// Deprecated: use c.Model.Band.In.
func InBand(hz int64) bool { return hz >= 150_000_000 && hz <= 174_000_000 }

// accepts reports whether SetFreq takes hz for this model. RSS refuses
// frequencies outside the band (seen on a 450–474 MHz M1225). On the VHF
// M1225 bands mrss has always taken 136–174 MHz, as the bench radios
// carry 144.39 MHz; that stays.
func (c *Codeplug) accepts(hz int64) error {
	b := c.Model.Band
	if c.Model.Product == Mobile && !b.UHF {
		if hz < MinHz || hz > MaxHz {
			return fmt.Errorf("%.5f MHz is outside %d–%d MHz", float64(hz)/1e6, MinHz/1_000_000, MaxHz/1_000_000)
		}
		return nil
	}
	if !b.In(hz) {
		return fmt.Errorf("%.5f MHz is outside this radio's band, %s (RSS refuses it too)", float64(hz)/1e6, b)
	}
	return nil
}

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
// synthesized frequency f (Hz; for receive, the LO). The prescaler
// follows f as RSS chooses it (seg2:1e2e): 4 below 180 MHz (m set), 8
// below 321.6 MHz, 12 below 600 MHz; B and A as seg2:1ee2 sets them.
func EncodeSynth(f int64) ([]byte, error) {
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
	var p int64
	m := uint32(0)
	switch {
	case f < 70_000_000 || f >= 600_000_000:
		return nil, fmt.Errorf("%.5f MHz is outside what mrss synthesizes", float64(f)/1e6)
	case f < 180_000_000:
		p, m = 4, 1
	case f < 321_600_000:
		p = 8
	default:
		p = 12
	}
	k := f / ref
	n := (f - k*ref) / steps[s]
	q, r := (k+6)/p, (k+6)%p
	b, a := 16-r, 33-q
	if r == 0 {
		b, a = 16-p, 34-q
	}
	if a < 0 || a > 31 || b < 0 || b > 15 || n > 1023 {
		return nil, fmt.Errorf("%.5f MHz cannot be synthesized", float64(f)/1e6)
	}
	v := refs[ri].code<<22 | uint32(s)<<20 | m<<19 | uint32(n)<<9 | uint32(b)<<5 | uint32(a)
	return []byte{byte(v >> 16), byte(v >> 8), byte(v)}, nil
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
		if f != 0 {
			if err := c.accepts(f); err != nil {
				return err
			}
		}
	}
	if rx == 0 {
		return errors.New("a mode needs a receive frequency")
	}
	start, _ := b.data()
	r := c.img[start+c.modeLen()*i : start+c.modeLen()*i+15]
	rw, err := c.rxWordFor(rx, r[rxWord:rxWord+3])
	if err != nil {
		return fmt.Errorf("RX: %w", err)
	}
	tw := []byte{0xff, 0xff, 0xff}
	if tx != 0 {
		if tw, err = EncodeSynth(tx); err != nil {
			return fmt.Errorf("TX: %w", err)
		}
	}
	if c.talkaroundAt() != 0 {
		if _, err := EncodeSynth(rx); err != nil {
			return fmt.Errorf("talkaround on %.5f MHz: %w", float64(rx)/1e6, err)
		}
	}
	copy(r[rxWord:], rw)
	copy(r[txWord:], tw)
	if tx != 0 {
		r[vcoByte] = r[vcoByte]&^7 | c.Model.Band.vcoCode(tx)
	}
	r[spurByte] = r[spurByte]&^0x40 | spurFlag(rx)
	if c.Model.Product == Repeater {
		r[talkVCO] = r[talkVCO]&^7 | c.Model.Band.rxSelect(rx)
	}
	if at := c.talkaroundAt(); at != 0 {
		if err := c.talkEntry(at, i, rx); err != nil {
			return err
		}
		c.fixTalkaround(at)
	}
	c.fix(b)
	return nil
}

func checkAlias(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("an alias needs at least one character")
	}
	if len(name) > 8 {
		return fmt.Errorf("alias %q is longer than 8 characters", name)
	}
	for _, ch := range name {
		if ch < 0x20 || ch > 0x7e {
			return fmt.Errorf("alias %q: only printable ASCII", name)
		}
	}
	return nil
}

// SetAlias renames alias n (as numbered by Mode.AliasIndex): up to 8
// characters, upper case letters, digits, space and . - / are safe.
func (c *Codeplug) SetAlias(n int, name string) error {
	if err := c.notOnRepeater("the alias table (an R1225 alias is two digits, per mode)"); err != nil {
		return err
	}
	b := c.block(TypeAliases)
	if b == nil || n < 0 || n >= b.Count {
		return fmt.Errorf("alias %d does not exist", n)
	}
	if err := checkAlias(name); err != nil {
		return err
	}
	start, _ := b.data()
	copy(c.img[start+8*n:start+8*n+8], fmt.Sprintf("%-8s", name))
	c.fix(b)
	return nil
}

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
	if err := c.notOnRepeater("the radio-wide time-out timer (an R1225 has one per mode)"); err != nil {
		return err
	}
	if sec < 0 || sec > 255 {
		return fmt.Errorf("time-out timer %d s: RSS allows 0–255", sec)
	}
	c.img[totByte] = byte(sec)
	c.fixHeader()
	return nil
}
