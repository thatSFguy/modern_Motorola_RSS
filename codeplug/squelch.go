package codeplug

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Squelch, as RSS 3.2's Mode screen sets it. Established from 22 RSS saves
// of mode 1 with one squelch or option changed (see TestSquelchMatchesRSS):
//
//   - bytes 7–8: RX code. TPL: round(496800 / tone). DPL: the code's
//     octal value (754 → 0x01EC).
//   - bytes 9–10: TX code. TPL: round(165600 / tone). DPL as RX.
//   - byte 12: the types. RX: TPL 0x04, DPL 0x28, inverted DPL 0x0C.
//     TX: TPL 0x01, DPL 0x02, inverted DPL 0x13.
//   - byte 11 bit 0x08 is set with RX TPL.

// SquelchTypes are RSS's choices, in its order.
var SquelchTypes = []string{"CSQ", "TPL", "DPL", "INV.DPL"}

// Squelch is one direction's squelch. Tone is in Hz for TPL; Code is the
// DPL code as RSS shows it, in octal digits (e.g. 23 for 023).
type Squelch struct {
	Type string  `json:"type"`
	Tone float64 `json:"tone,omitempty"`
	Code string  `json:"code,omitempty"` // DPL, three octal digits
}

func (q Squelch) String() string {
	switch q.Type {
	case "TPL":
		return fmt.Sprintf("TPL %s", ToneName(q.Tone))
	case "DPL", "INV.DPL":
		return q.Type + " " + q.Code
	}
	return q.Type
}

// TPL is RSS 3.2's tone list with Motorola's two-character codes, in its
// order (read from its Squelch Code list).
var TPL = []struct {
	Hz   float64
	Code string
}{
	{67.0, "XZ"}, {69.3, "WZ"}, {71.9, "XA"}, {74.4, "WA"}, {77.0, "XB"}, {79.7, "WB"},
	{82.5, "YZ"}, {85.4, "YA"}, {88.5, "YB"}, {91.5, "ZZ"}, {94.8, "ZA"}, {97.4, "ZB"},
	{100.0, "1Z"}, {103.5, "1A"}, {107.2, "1B"}, {110.9, "2Z"}, {114.8, "2A"}, {118.8, "2B"},
	{123.0, "3Z"}, {127.3, "3A"}, {131.8, "3B"}, {136.5, "4Z"}, {141.3, "4A"}, {146.2, "4B"},
	{151.4, "5Z"}, {156.7, "5A"}, {162.2, "5B"}, {167.9, "6Z"}, {173.8, "6A"}, {179.9, "6B"},
	{186.2, "7Z"}, {192.8, "7A"}, {203.5, "M1"}, {206.5, "8Z"}, {210.7, "M2"}, {218.1, "M3"},
	{225.7, "M4"}, {229.1, "9Z"}, {233.6, "M5"}, {241.8, "M6"}, {250.3, "M7"},
}

// ToneName is a tone as RSS lists it, e.g. "67.0 XZ".
func ToneName(hz float64) string {
	for _, t := range TPL {
		if math.Abs(t.Hz-hz) < 0.05 {
			return fmt.Sprintf("%.1f %s", t.Hz, t.Code)
		}
	}
	return fmt.Sprintf("%.1f", hz)
}

// DPL is RSS 3.2's list of DPL codes (from 1225RSS.DLL, in its order).
var DPL = []string{"023", "025", "026", "031", "032", "043", "047", "051", "054",
	"065", "071", "072", "073", "074", "114", "115", "116", "125", "131", "132", "134",
	"143", "152", "155", "156", "162", "165", "172", "174", "205", "223", "226", "243",
	"244", "245", "251", "261", "263", "265", "271", "306", "311", "315", "331", "343",
	"346", "351", "364", "365", "371", "411", "412", "413", "423", "431", "432", "445",
	"464", "465", "466", "503", "506", "516", "532", "546", "565", "606", "612", "624",
	"627", "631", "632", "645", "654", "662", "664", "703", "712", "723", "731", "732",
	"734", "743", "754"}

const (
	rxCode   = 7
	txCode   = 9
	optByte  = 11
	sqByte   = 12
	rxTPLBit = 0x08 // in optByte
	rxSqMask = 0x2c
	txSqMask = 0x13
)

var rxSqBits = map[string]byte{"CSQ": 0, "TPL": 0x04, "DPL": 0x28, "INV.DPL": 0x0c}
var txSqBits = map[string]byte{"CSQ": 0, "TPL": 0x01, "DPL": 0x02, "INV.DPL": 0x13}

func squelchOf(r [15]byte) (rx, tx Squelch) {
	dec := func(bits byte, bitsOf map[string]byte, word int, k float64) Squelch {
		q := Squelch{Type: fmt.Sprintf("unknown %#02x", bits)}
		for t, b := range bitsOf {
			if b == bits {
				q.Type = t
			}
		}
		switch q.Type {
		case "TPL":
			q.Tone = math.Round(k/float64(max(word, 1))*10) / 10
			for _, t := range TPL {
				if int(math.Round(k/t.Hz)) == word {
					q.Tone = t.Hz
				}
			}
		case "DPL", "INV.DPL":
			q.Code = fmt.Sprintf("%03o", word)
		}
		return q
	}
	rx = dec(r[sqByte]&rxSqMask, rxSqBits, int(r[rxCode])<<8|int(r[rxCode+1]), 496800)
	tx = dec(r[sqByte]&txSqMask, txSqBits, int(r[txCode])<<8|int(r[txCode+1]), 165600)
	return rx, tx
}

// word is a squelch's code word; k is 496800 for RX and 165600 for TX.
func (q Squelch) word(k float64) (int, error) {
	switch q.Type {
	case "CSQ":
		return 0, nil
	case "TPL":
		for _, t := range TPL {
			if math.Abs(t.Hz-q.Tone) < 0.05 {
				return int(math.Round(k / t.Hz)), nil
			}
		}
		return 0, fmt.Errorf("TPL %.1f Hz is not one of RSS's tones", q.Tone)
	case "DPL", "INV.DPL":
		code := fmt.Sprintf("%03s", q.Code)
		if !slices.Contains(DPL, code) {
			return 0, fmt.Errorf("DPL %s is not one of RSS's codes", q.Code)
		}
		v, _ := strconv.ParseUint(code, 8, 16)
		return int(v), nil
	}
	return 0, fmt.Errorf("squelch type %q: RSS offers CSQ, TPL, DPL and INV.DPL", q.Type)
}

// SetSquelch sets mode i's RX and TX squelch and fixes the block check.
func (c *Codeplug) SetSquelch(i int, rx, tx Squelch) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	if c.Modes()[i].Scan {
		return fmt.Errorf("mode %d is a Scan channel: it has no squelch (give it frequencies first)", i+1)
	}
	rw, err := rx.word(496800)
	if err != nil {
		return fmt.Errorf("RX: %w", err)
	}
	tw, err := tx.word(165600)
	if err != nil {
		return fmt.Errorf("TX: %w", err)
	}
	start, _ := b.data()
	r := c.img[start+recLen*i:]
	r[rxCode], r[rxCode+1] = byte(rw>>8), byte(rw)
	r[txCode], r[txCode+1] = byte(tw>>8), byte(tw)
	r[sqByte] = r[sqByte]&^(rxSqMask|txSqMask) | rxSqBits[rx.Type] | txSqBits[tx.Type]
	r[optByte] &^= rxTPLBit
	if rx.Type == "TPL" {
		r[optByte] |= rxTPLBit
	}
	c.fix(b)
	return nil
}

// ModeOptions are the Mode screen's check boxes and per-mode choices.
type ModeOptions struct {
	// BusyInhibit is TX Inhibit on Busy; RSS calls it Busy Channel
	// LockOut when RX has TPL or DPL. Byte 12 bit 0x80.
	BusyInhibit bool `json:"busyInhibit"`
	XPand       bool `json:"xpand"`     // byte 11 bit 0x40
	PowerHigh   bool `json:"powerHigh"` // byte 11 bit 0x80; RSS greys it with a Hi/Low Power button
	Local       bool `json:"local"`     // byte 11 bit 0x10; RSS greys it with a Local/Distance button; not on a portable
	// Portable (P1225) only: VOX, byte 13 bit 0x20; Battery Saver, byte 11
	// bits 4–5 (BatterySavers). Empty and false on other models.
	VOX          bool   `json:"vox,omitempty"`
	BatterySaver string `json:"batterySaver,omitempty"`
}

// BatterySavers are the P1225's Battery Saver choices, by code.
var BatterySavers = []string{"Off", "Short", "Medium", "Long"}

const (
	busyBit   = 0x80 // sqByte
	xpandBit  = 0x40 // optByte
	powerBit  = 0x80
	localBit  = 0x10
	saverMask = 0x30 // optByte, portable
	voxBit    = 0x20 // narrowByte (13), portable
)

func optionsOf(r [15]byte, portable bool) ModeOptions {
	o := ModeOptions{
		BusyInhibit: r[sqByte]&busyBit != 0,
		XPand:       r[optByte]&xpandBit != 0,
		PowerHigh:   r[optByte]&powerBit != 0,
	}
	if portable {
		o.VOX = r[narrowByte]&voxBit != 0
		o.BatterySaver = BatterySavers[r[optByte]&saverMask>>4]
	} else {
		o.Local = r[optByte]&localBit != 0
	}
	return o
}

// SetOptions sets mode i's options. Power and Local/Distance may change
// only when no option button sets them, as in RSS.
func (c *Codeplug) SetOptions(i int, o ModeOptions) error {
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	start, _ := b.data()
	r := c.img[start+recLen*i:]
	portable := c.Model.Product == Portable
	old := optionsOf([15]byte(r[:15]), portable)
	saver := slices.Index(BatterySavers, o.BatterySaver)
	switch {
	case portable && o.Local:
		return errors.New("a portable has no Local/Distance")
	case portable && saver < 0:
		return fmt.Errorf("battery saver %q: one of %s", o.BatterySaver, strings.Join(BatterySavers, ", "))
	case portable && saver > 0 && o.BusyInhibit && o.BatterySaver == old.BatterySaver:
		return errors.New("TX Inhibit on Busy cannot be on with the battery saver on (RSS greys it)")
	case portable && saver > 0:
		o.BusyInhibit = false // as RSS does when the battery saver is turned on
	case !portable && (o.VOX || o.BatterySaver != ""):
		return errors.New("VOX and the battery saver are portable (P1225) settings")
	}
	w := c.RadioWide()
	btn := func(name string) bool { return w.ButtonA == name || w.ButtonB == name || w.ButtonC == name }
	if o.PowerHigh != old.PowerHigh && btn("Hi/Low Power") {
		return fmt.Errorf("power is set by the Hi/Low Power button; remove the button on the Radio Wide screen to set it per mode")
	}
	if o.Local != old.Local && btn("Local/Distance") {
		return fmt.Errorf("Local/Distance is set by its button; remove the button on the Radio Wide screen to set it per mode")
	}
	set := func(at int, bit byte, on bool) {
		r[at] &^= bit
		if on {
			r[at] |= bit
		}
	}
	set(sqByte, busyBit, o.BusyInhibit)
	set(optByte, xpandBit, o.XPand)
	set(optByte, powerBit, o.PowerHigh)
	if portable {
		r[optByte] = r[optByte]&^saverMask | byte(saver)<<4
		set(narrowByte, voxBit, o.VOX)
	} else {
		set(optByte, localBit, o.Local)
	}
	c.fix(b)
	return nil
}
