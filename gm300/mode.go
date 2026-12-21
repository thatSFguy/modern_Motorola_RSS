package gm300

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
)

// The modes block: type 0x2f, how many modes, the check byte, then 18
// bytes per mode (docs/gm300/CODEPLUG.md). Read from GM300.EXE's own
// encoder and proven on its saves.
const (
	mode1At = 0x200 // the modes block, in every archive seen

	typeModes = 0x2f
	modeLen   = 18

	// Offsets in a mode's 18 bytes.
	mName   = 0  // the number shown as the mode's name
	mRx     = 1  // Rx frequency word, big-endian
	mTx     = 3  // Tx frequency word; 0xffff receive only
	mRxCode = 5  // Rx squelch code word
	mTxCode = 7  // Tx squelch code word
	mSqFlag = 9  // squelch types, and the spur flag
	mOpts   = 10 // 0x08 Rx tone in toneFlag, 0x04 busy channel lockout, 0x01 local
	mTOT    = 12 // time-out timer, seconds
	mRxSys  = 13 // Rx signalling system, 0 none
	mTxSys  = 14 // Tx signalling system
	mPhone  = 15 // phone signalling system, in the high four bits
	mScan   = 16 // scan list: two bytes, mode 1 the first one's top bit

	sqTxTPL    = 0x01
	sqTxDPL    = 0x02
	sqTxNormal = 0x10 // clear: inverted transmit DPL, or the spur flag set
	sqRxTPL    = 0x04
	sqRxDPL    = 0x08
	sqRx20     = 0x20 // normal or inverted receive DPL, by band (inv20)
	sqSpur     = 0x40 // receiving near a multiple of 1.944 MHz (spur)

	optTone  = 0x08
	optBCL   = 0x04
	optLocal = 0x01

	maxScan = 16 // the modes a scan list can hold
)

// Mode is one mode's settings.
type Mode struct {
	Name     int
	Rx, Tx   int64 // Hz; Tx 0 is receive only
	RxSq     Squelch
	TxSq     Squelch
	BCL      bool // Busy Channel Lockout
	Local    bool // Local, else DX
	TOT      int  // seconds, 0 off
	RxSystem int  // signalling systems, 0 none
	TxSystem int
	Phone    int
	ScanList []int // modes 1-16 on this mode's scan list
}

// Squelch is a mode's receive or transmit squelch.
type Squelch struct {
	Type string  // one of SquelchTypes
	Tone float64 // TPL
	Code string  // DPL and INV.DPL: three octal digits
}

// SquelchTypes are RSS's squelch types.
var SquelchTypes = []string{"CSQ", "TPL", "DPL", "INV.DPL"}

func (q Squelch) String() string {
	switch q.Type {
	case "TPL":
		return fmt.Sprintf("TPL %.1f", q.Tone)
	case "DPL", "INV.DPL":
		return q.Type + " " + q.Code
	}
	return q.Type
}

// band is how a model stores frequencies: Hz = base + word * 5000, or
// base625 + (word & 0x7fff) * 6250 with the word's top bit set. The
// constants are GM300.EXE's.
type band struct {
	base, base625 int64
	spur          int64 // half the width of the spur flag's window, Hz
	inv20         bool  // sqRx20 means inverted receive DPL; on UHF, normal
	low, high     int64 // the model's range, Hz
}

// bands is by the band code: radio-wide byte 0x12, masked with 0x1b.
var bands = map[byte]band{
	0x00: {base: 136_000_000, base625: 136_000_000, spur: 15000, inv20: true}, // 136-162
	0x08: {base: 136_000_000, base625: 136_000_000, spur: 15000, inv20: true}, // 146-174
	0x01: {base: 402_590_000, base625: 402_431_250, spur: 12500},              // 403-433
	0x09: {base: 402_590_000, base625: 402_431_250, spur: 12500},              // 438-470
	0x11: {base: 402_590_000, base625: 402_431_250, spur: 12500},              // 465-495
	0x19: {base: 402_590_000, base625: 402_431_250, spur: 12500},              // 490-520
	0x0b: {spur: 1000, inv20: true},                                           // 36-42
	0x03: {spur: 1000, inv20: true},                                           // 29.6-36
	0x13: {spur: 1000, inv20: true},                                           // 42-50
}

const (
	modelAt  = 0x0b
	familyAt = 0x0c
	shiftAt  = 0x0e // not 0: a special range, with other bases
	bandAt   = 0x12
)

func (a *Archive) band() (band, error) {
	code := a.Image[bandAt] & 0x1b
	b, ok := bands[code]
	m, known := a.Model()
	if !known {
		return b, fmt.Errorf("family byte %#02x, model byte %#02x: not a model of GM300 RSS", a.Image[familyAt], a.Image[modelAt])
	}
	if !ok || a.Image[shiftAt] != 0 {
		return b, fmt.Errorf("%s: band code %#02x, range byte %#02x: mrss does not know how it stores frequencies", m.Number, code, a.Image[shiftAt])
	}
	if m.code >= 0xd1 && m.code <= 0xdc { // the 385 MHz models
		b.base, b.base625 = 384_810_000, 384_968_750
	}
	b.low, b.high = m.Low*100_000, m.High*100_000
	return b, nil
}

func (b band) hz(w uint16) int64 {
	if w&0x8000 != 0 {
		return b.base625 + int64(w&0x7fff)*6250
	}
	return b.base + int64(w)*5000
}

// word stores a frequency; RSS uses the 5 kHz step whenever it fits.
func (b band) word(hz int64) (uint16, error) {
	if hz < b.low || hz > b.high {
		return 0, fmt.Errorf("%.5f MHz is outside the radio's range, %.1f-%.1f MHz", float64(hz)/1e6, float64(b.low)/1e6, float64(b.high)/1e6)
	}
	if v := hz - b.base; v%5000 == 0 {
		return uint16(v / 5000), nil
	}
	if v := hz - b.base625; v%6250 == 0 {
		return uint16(v/6250) | 0x8000, nil
	}
	return 0, fmt.Errorf("%.5f MHz is on neither the 5 nor the 6.25 kHz step", float64(hz)/1e6)
}

// nearSpur is RSS's test for sqSpur: is the receive frequency close to a
// multiple of 1.944 MHz (100 parts per million either way)? For the 6.25
// kHz step RSS leaves the word's top bit in, so it tests a frequency
// 204.8 MHz lower than the mode's. mrss does as RSS does.
func (b band) nearSpur(w uint16) bool {
	f := b.base + int64(w)*5000
	if w&0x8000 != 0 {
		f = b.base625 + int64(int16(w))*6250
	}
	n := f / 1_944_000
	return f-b.spur <= n*1_944_194 || f+b.spur >= (n+1)*1_943_806
}

// Tones are the TPL tones RSS offers.
var Tones = []float64{67.0, 69.3, 71.9, 74.4, 77.0, 79.7, 82.5, 85.4, 88.5, 91.5, 94.8, 97.4, 100.0,
	103.5, 107.2, 110.9, 114.8, 118.8, 123.0, 127.3, 131.8, 136.5, 141.3, 146.2, 151.4, 156.7, 162.2,
	167.9, 173.8, 179.9, 186.2, 192.8, 203.5, 206.5, 210.7, 218.1, 225.7, 229.1, 233.6, 241.8, 250.3, 254.1}

// toneFlag: receive tones that set optTone, besides those up to 114.8 Hz.
var toneFlag = []float64{179.9, 203.5, 206.5, 225.7, 229.1, 250.3, 254.1}

// DPLCodes are the codes RSS offers.
var DPLCodes = []string{"023", "025", "026", "031", "032", "043", "047", "051", "054", "065", "071", "072",
	"073", "074", "114", "115", "116", "125", "131", "132", "134", "143", "152", "155", "156", "162", "165",
	"172", "174", "205", "223", "226", "243", "244", "245", "251", "261", "263", "265", "271", "306", "311",
	"315", "331", "343", "346", "351", "364", "365", "371", "411", "412", "413", "423", "431", "432", "445",
	"464", "465", "466", "503", "506", "516", "532", "546", "565", "606", "612", "624", "627", "631", "632",
	"645", "654", "662", "664", "703", "712", "723", "731", "732", "734", "743", "754"}

// TPL code words: Rx 486000/Hz, Tx half that, rounded.
const (
	rxTone = 486000
	txTone = 243000
)

// squelch decodes one side: the code word, whether TPL and DPL are
// flagged, and whether the DPL is inverted.
func squelch(w uint16, tpl, dpl, inv bool, k float64) (Squelch, error) {
	switch {
	case tpl && dpl:
		return Squelch{}, errors.New("squelch flagged both TPL and DPL")
	case tpl:
		best := 0.0
		for _, t := range Tones {
			if uint16(math.Round(k/t)) == w {
				best = t
			}
		}
		if best == 0 {
			return Squelch{}, fmt.Errorf("TPL code %#04x is no tone of RSS's list", w)
		}
		return Squelch{Type: "TPL", Tone: best}, nil
	case dpl:
		if w > 0o777 {
			return Squelch{}, fmt.Errorf("DPL code %#04x", w)
		}
		q := Squelch{Type: "DPL", Code: fmt.Sprintf("%03o", w)}
		if inv {
			q.Type = "INV.DPL"
		}
		return q, nil
	case w != 0:
		return Squelch{}, fmt.Errorf("squelch code %#04x without a type", w)
	}
	return Squelch{Type: "CSQ"}, nil
}

// word is the squelch's code word.
func (q Squelch) word(k float64) (uint16, error) {
	switch q.Type {
	case "CSQ":
		return 0, nil
	case "TPL":
		if !slices.Contains(Tones, q.Tone) {
			return 0, fmt.Errorf("TPL %v Hz is not one of RSS's tones", q.Tone)
		}
		return uint16(math.Round(k / q.Tone)), nil
	case "DPL", "INV.DPL":
		if !slices.Contains(DPLCodes, q.Code) {
			return 0, fmt.Errorf("DPL %q is not one of RSS's codes", q.Code)
		}
		w, err := strconv.ParseUint(q.Code, 8, 16)
		return uint16(w), err
	}
	return 0, fmt.Errorf("squelch type %q: want one of %v", q.Type, SquelchTypes)
}

func word(b []byte) uint16       { return uint16(b[0])<<8 | uint16(b[1]) }
func setWord(b []byte, w uint16) { b[0], b[1] = byte(w>>8), byte(w) }

// modes is how many modes the codeplug has.
func (a *Archive) modes() int {
	_, b, err := a.modeBlock()
	if err != nil {
		return 0
	}
	return int(b[1])
}

func (a *Archive) modeBlock() (at int, b []byte, err error) {
	at = a.slot(slotModes) - radioBase + imageBase
	if at < imageBase || at+3 > Size {
		return 0, nil, fmt.Errorf("modes: block address %#04x is outside the codeplug", a.slot(slotModes))
	}
	if at, b, err = a.block(slotModes, typeModes, 3+modeLen*int(a.Image[at+1])); err != nil {
		err = fmt.Errorf("modes: %w", err)
	}
	return at, b, err
}

// Modes reads every mode.
func (a *Archive) Modes() ([]Mode, error) {
	_, b, err := a.modeBlock()
	if err != nil {
		return nil, err
	}
	bd, err := a.band()
	if err != nil {
		return nil, err
	}
	var out []Mode
	for r := b[3:]; len(r) > 0; r = r[modeLen:] {
		m := Mode{Name: int(r[mName]), Rx: bd.hz(word(r[mRx:])), BCL: r[mOpts]&optBCL != 0, Local: r[mOpts]&optLocal != 0,
			TOT: int(r[mTOT]), RxSystem: int(r[mRxSys]), TxSystem: int(r[mTxSys]), Phone: int(r[mPhone] >> 4)}
		if w := word(r[mTx:]); w != 0xffff {
			m.Tx = bd.hz(w)
		}
		f := r[mSqFlag]
		if m.RxSq, err = squelch(word(r[mRxCode:]), f&sqRxTPL != 0, f&sqRxDPL != 0, (f&sqRx20 != 0) == bd.inv20, rxTone); err == nil {
			m.TxSq, err = squelch(word(r[mTxCode:]), f&sqTxTPL != 0, f&sqTxDPL != 0, f&sqTxNormal == 0, txTone)
		}
		if err != nil {
			return nil, fmt.Errorf("mode %d: %w", len(out)+1, err)
		}
		for i := range maxScan {
			if word(r[mScan:])&(0x8000>>i) != 0 {
				m.ScanList = append(m.ScanList, i+1)
			}
		}
		out = append(out, m)
	}
	return out, nil
}

// SetMode writes mode i (0 is the first).
func (a *Archive) SetMode(i int, m Mode) error {
	_, b, err := a.modeBlock()
	if err != nil {
		return err
	}
	bd, err := a.band()
	if err != nil {
		return err
	}
	n := int(b[1])
	if i < 0 || i >= n {
		return fmt.Errorf("mode %d: the codeplug has %d", i+1, n)
	}
	r := append([]byte(nil), b[3+modeLen*i:3+modeLen*(i+1)]...)
	if err := m.encode(r, bd, n, a.systems()); err != nil {
		return fmt.Errorf("mode %d: %w", i+1, err)
	}
	if l := word(r[mScan:]); l != 0 { // as in RSS, with the Priority 2 mode
		if s, err := a.Scan(); err == nil {
			setWord(r[mScan:], l|scanBit(s.Priority2))
		}
	}
	copy(b[3+modeLen*i:], r)
	setSum(b, 2)
	return nil
}

// scanBit is mode n's bit in a scan list, none for 0 and past the 16th.
func scanBit(n int) uint16 {
	if n < 1 || n > maxScan {
		return 0
	}
	return 0x8000 >> (n - 1)
}

// systems is how many signalling systems the codeplug has.
func (a *Archive) systems() int {
	if s := a.slot(slotSig); s != 0 {
		if at := s - radioBase + imageBase; at >= imageBase && at+1 < Size {
			return int(a.Image[at+1])
		}
	}
	return 0
}

// encode writes m into the 18 bytes r, which hold the mode as it was.
func (m Mode) encode(r []byte, bd band, modes, systems int) error {
	if m.Name < 1 || m.Name > 99 {
		return fmt.Errorf("name %d: want 1-99", m.Name)
	}
	if m.TOT < 0 || m.TOT > 255 {
		return fmt.Errorf("time-out timer %d s: want 0-255", m.TOT)
	}
	for _, s := range []int{m.RxSystem, m.TxSystem, m.Phone} {
		if s < 0 || s > systems || s > 15 {
			return fmt.Errorf("signalling system %d: the codeplug has %d (0 is none)", s, systems)
		}
	}
	rx, err := bd.word(m.Rx)
	if err != nil {
		return fmt.Errorf("Rx: %w", err)
	}
	tx := uint16(0xffff)
	if m.Tx != 0 {
		if tx, err = bd.word(m.Tx); err != nil {
			return fmt.Errorf("Tx: %w", err)
		}
	}
	rxCode, err := m.RxSq.word(rxTone)
	if err != nil {
		return fmt.Errorf("Rx: %w", err)
	}
	txCode, err := m.TxSq.word(txTone)
	if err != nil {
		return fmt.Errorf("Tx: %w", err)
	}
	var scan uint16
	for _, s := range m.ScanList {
		if s < 1 || s > modes || s > maxScan {
			return fmt.Errorf("scan list: there is no mode %d", s)
		}
		scan |= 0x8000 >> (s - 1)
	}

	r[mName] = byte(m.Name)
	setWord(r[mRx:], rx)
	setWord(r[mTx:], tx)
	setWord(r[mRxCode:], rxCode)
	setWord(r[mTxCode:], txCode)
	setWord(r[mScan:], scan)
	f := byte(sqTxNormal)
	if bd.nearSpur(rx) {
		f = sqSpur
	}
	if (m.RxSq.Type == "INV.DPL") == bd.inv20 {
		f |= sqRx20
	}
	switch m.RxSq.Type {
	case "TPL":
		f |= sqRxTPL
		// RSS sets this for TPL and otherwise leaves it as it was.
		setBits(&r[mOpts], optTone, m.RxSq.Tone <= 114.8 || slices.Contains(toneFlag, m.RxSq.Tone))
	case "DPL", "INV.DPL":
		f |= sqRxDPL
	}
	switch m.TxSq.Type {
	case "TPL":
		f |= sqTxTPL
	case "DPL":
		f |= sqTxDPL | sqTxNormal
	case "INV.DPL":
		f = f&^sqTxNormal | sqTxDPL
	}
	r[mSqFlag] = f
	setBits(&r[mOpts], optBCL, m.BCL)
	setBits(&r[mOpts], optLocal, m.Local)
	r[mTOT], r[mRxSys], r[mTxSys], r[mPhone] = byte(m.TOT), byte(m.RxSystem), byte(m.TxSystem), byte(m.Phone<<4)
	return nil
}

// AddMode puts a new mode after mode after (1 is the first; 0 for the
// front), a copy of mode from without its scan list, named name.
func (a *Archive) AddMode(after, from, name int) error {
	at, b, err := a.modeBlock()
	if err != nil {
		return err
	}
	n := int(b[1])
	m, known := a.Model()
	switch {
	case !known:
		return errors.New("the model is not one of GM300 RSS's")
	case n >= m.Modes:
		return fmt.Errorf("a %s holds %d modes", m.Number, m.Modes)
	case after < 0 || after > n || from < 1 || from > n:
		return fmt.Errorf("mode %d after %d: the codeplug has %d", from, after, n)
	case name < 1 || name > 99:
		return fmt.Errorf("name %d: want 1-99", name)
	case sum(a.Image[rwAt:rwSum+1]) != 0:
		return errors.New("radio-wide block: wrong checksum")
	}
	r := append([]byte(nil), b[3+modeLen*(from-1):3+modeLen*from]...)
	r[mName] = byte(name)
	setWord(r[mScan:], 0)
	if err := a.shift(at+len(b), modeLen); err != nil {
		return err
	}
	b = a.Image[at : at+len(b)+modeLen]
	p := 3 + modeLen*after
	copy(b[p+modeLen:], append([]byte(nil), b[p:len(b)-modeLen]...))
	copy(b[p:], r)
	b[1]++
	setSum(b, 2)
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}
