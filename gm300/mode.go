package gm300

import (
	"fmt"
	"math"
)

// The mode record, as far as decoded (docs/gm300/CODEPLUG.md). Only the
// first mode's record, at 0x200, has been seen; its fields are relative to
// the record's start.
const (
	mode1At = 0x200

	mLen    = 0x00 // record length (0x2f)
	mSum    = 0x02 // record checksum: the record's bytes sum to 0
	mName   = 0x03 // the number shown as the mode's Name
	mRx     = 0x04 // Rx frequency word, big-endian
	mTx     = 0x06 // Tx frequency word
	mRxCode = 0x08 // Rx squelch code word
	mTxCode = 0x0a // Tx squelch code word
	mSqFlag = 0x0c // bit 0 Tx coded, bit 2 Rx coded
	mOpts   = 0x0d // 0x04 busy channel lockout, 0x01 local
	mTOT    = 0x0f // time-out timer, seconds

	sqTxCoded = 0x01
	sqRxCoded = 0x04
	optBCL    = 0x04
	optLocal  = 0x01
)

// Mode is one mode record in an archive's image.
type Mode struct{ b []byte }

// Mode1 is the first mode's record.
func (a *Archive) Mode1() (Mode, error) {
	n := int(a.Image[mode1At+mLen])
	if n < 0x10 || mode1At+n > Size {
		return Mode{}, fmt.Errorf("mode record length %#x is not one mrss knows", n)
	}
	m := Mode{a.Image[mode1At : mode1At+n]}
	if !m.sumOK() {
		return Mode{}, fmt.Errorf("mode record checksum is wrong: damaged archive")
	}
	return m, nil
}

func (m Mode) sumOK() bool {
	var s byte
	for _, c := range m.b {
		s += c
	}
	return s == 0
}

// fix recomputes the record checksum, as RSS does on every change.
func (m Mode) fix() {
	m.b[mSum] = 0
	var s byte
	for _, c := range m.b {
		s += c
	}
	m.b[mSum] = -s
}

func (m Mode) word(at int) uint16       { return uint16(m.b[at])<<8 | uint16(m.b[at+1]) }
func (m Mode) setWord(at int, w uint16) { m.b[at], m.b[at+1] = byte(w>>8), byte(w) }

// The frequency word, seen for a UHF GM300 (450-470 MHz): on the 5 kHz
// grid, kHz/5 - 80518; otherwise on the 6.25 kHz grid, 0x8000 | (kHz/6.25
// - 64389). RSS picks the 5 kHz form whenever it fits.
const (
	base5k   = 80518
	base625k = 64389
)

// freqHz decodes a frequency word.
func freqHz(w uint16) int64 {
	if w&0x8000 != 0 {
		return (int64(w&0x7fff) + base625k) * 6250
	}
	return (int64(w) + base5k) * 5000
}

// freqWord encodes a frequency, or fails if it is on neither grid or
// outside what the word holds.
func freqWord(hz int64) (uint16, error) {
	var v int64
	var flag uint16
	switch {
	case hz%5000 == 0:
		v = hz/5000 - base5k
	case hz%6250 == 0:
		v, flag = hz/6250-base625k, 0x8000
	default:
		return 0, fmt.Errorf("%.5f MHz is on neither the 5 nor the 6.25 kHz step", float64(hz)/1e6)
	}
	if v < 0 || v > 0x7fff {
		return 0, fmt.Errorf("%.5f MHz is outside what this radio's frequency word holds", float64(hz)/1e6)
	}
	return uint16(v) | flag, nil
}

// RxHz and TxHz are the mode's frequencies.
func (m Mode) RxHz() int64 { return freqHz(m.word(mRx)) }
func (m Mode) TxHz() int64 { return freqHz(m.word(mTx)) }

// SetRx and SetTx retune the mode.
func (m Mode) SetRx(hz int64) error { return m.setFreq(mRx, hz) }
func (m Mode) SetTx(hz int64) error { return m.setFreq(mTx, hz) }

func (m Mode) setFreq(at int, hz int64) error {
	if hz%5000 != 0 {
		// RSS also changes bits 4-6 of the squelch flags byte for some
		// 6.25 kHz frequencies (465.2625, 465.2875) and not others
		// (462.5625, 462.5875, 467.5625): the rule is not known yet.
		return fmt.Errorf("%.5f MHz: 6.25 kHz-step frequencies are not supported yet", float64(hz)/1e6)
	}
	w, err := freqWord(hz)
	if err != nil {
		return err
	}
	m.setWord(at, w)
	m.fix()
	return nil
}

// Name is the number the radio shows as the mode's name.
func (m Mode) Name() int { return int(m.b[mName]) }

// TOT is the transmit time-out timer in seconds.
func (m Mode) TOT() int { return int(m.b[mTOT]) }

// SetTOT sets the time-out timer. RSS accepted 0, 30 and 60; 255 is not
// confirmed, so mrss stays within 0-254 until it is.
func (m Mode) SetTOT(s int) error {
	if s < 0 || s > 254 {
		return fmt.Errorf("time-out timer %d s: want 0-254", s)
	}
	m.b[mTOT] = byte(s)
	m.fix()
	return nil
}

// BCL and Local are the Busy Channel Lockout and Local (vs DX) options.
func (m Mode) BCL() bool   { return m.b[mOpts]&optBCL != 0 }
func (m Mode) Local() bool { return m.b[mOpts]&optLocal != 0 }

func (m Mode) SetBCL(on bool) { m.setBit(mOpts, optBCL, on) }

func (m Mode) SetLocal(on bool) { m.setBit(mOpts, optLocal, on) }

func (m Mode) setBit(at int, bit byte, on bool) {
	if on {
		m.b[at] |= bit
	} else {
		m.b[at] &^= bit
	}
	m.fix()
}

// Squelch is a mode's receive or transmit squelch, as far as decoded:
// carrier (CSQ) or TPL with a tone.
type Squelch struct {
	TPL bool    // false: CSQ
	Hz  float64 // the TPL tone
}

func (q Squelch) String() string {
	if !q.TPL {
		return "CSQ"
	}
	return fmt.Sprintf("TPL %.1f", q.Hz)
}

// TPL code words: Rx round(486000/Hz), Tx round(243000/Hz).
const (
	rxTone = 486000
	txTone = 243000
)

// RxSquelch and TxSquelch decode the squelch. A coded squelch that is not
// a TPL tone (DPL) is not decoded yet and reported as an error.
func (m Mode) RxSquelch() (Squelch, error) { return m.squelch(mRxCode, sqRxCoded, rxTone) }
func (m Mode) TxSquelch() (Squelch, error) { return m.squelch(mTxCode, sqTxCoded, txTone) }

func (m Mode) squelch(at int, bit byte, k float64) (Squelch, error) {
	w := m.word(at)
	if m.b[mSqFlag]&bit == 0 && w == 0 {
		return Squelch{}, nil
	}
	if m.b[mSqFlag]&bit == 0 || w == 0 {
		return Squelch{}, fmt.Errorf("squelch flags %#02x and code %#04x: not decoded yet (DPL?)", m.b[mSqFlag], w)
	}
	return Squelch{TPL: true, Hz: tplHz(k / float64(w))}, nil
}

// tplHz snaps a decoded tone to the standard tone it came from.
func tplHz(f float64) float64 {
	best := tplTones[0]
	for _, t := range tplTones {
		if math.Abs(t-f) < math.Abs(best-f) {
			best = t
		}
	}
	return best
}

// tplTones are the standard CTCSS tones.
var tplTones = []float64{67.0, 69.3, 71.9, 74.4, 77.0, 79.7, 82.5, 85.4, 88.5, 91.5, 94.8, 97.4, 100.0,
	103.5, 107.2, 110.9, 114.8, 118.8, 123.0, 127.3, 131.8, 136.5, 141.3, 146.2, 151.4, 156.7, 162.2,
	167.9, 173.8, 179.9, 186.2, 192.8, 203.5, 210.7, 218.1, 225.7, 233.6, 241.8, 250.3}
