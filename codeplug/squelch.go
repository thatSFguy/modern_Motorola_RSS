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
//   - bytes 9–10: TX code. TPL: round(165600 / tone), a third of RX's
//     constant (R1225: 175000). DPL as RX.
//   - byte 12: the types. RX: TPL 0x04, DPL 0x28, inverted DPL 0x0C.
//     TX: TPL 0x01, DPL 0x02, inverted DPL 0x13.
//   - byte 11 bit 0x08 is set with some RX TPL tones (rxTPLBitCodes).

// rxTPLBitCodes are the RX TPL tones for which RSS 3.2 sets byte 11 bit
// 0x08: every tone up to 114.8 Hz, 179.9, 203.5, 206.5, 225.7, 229.1,
// 250.3 and 254.1. A save per tone on the R1225 (TestTonesMatchRSS), and
// the M1225 agreed on the 20 tried; its meaning is unknown.
var rxTPLBitCodes = map[string]bool{
	"XZ": true, "WZ": true, "XA": true, "WA": true, "XB": true, "WB": true, "YZ": true, "YA": true, "YB": true,
	"ZZ": true, "ZA": true, "ZB": true, "1Z": true, "1A": true, "1B": true, "2Z": true, "2A": true,
	"6B": true, "M1": true, "8Z": true, "M4": true, "9Z": true, "M7": true, "0Z": true,
}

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
	{254.1, "0Z"}, // last in RSS 3.2's list on the M1225 and R1225 (saves MT42, RT42)
}

// R1225 RX TPL words: round(525000 / tone), not 496800 (RSS saves of
// 67.0, 69.3, 136.5 and 254.1 Hz allow 524979–525045).
const rptRXTPLK = 525000

// Tones are the TPL tones RSS offers for this model.
func (c *Codeplug) Tones() []float64 {
	var out []float64
	for _, t := range c.tpl() {
		out = append(out, t.Hz)
	}
	return out
}

func (c *Codeplug) tpl() []struct {
	Hz   float64
	Code string
} {
	return TPL // the same on every model RSS 3.2 was seen with
}

// rxK is the RX TPL word constant: round(rxK / tone).
func (c *Codeplug) rxK() float64 {
	if c.Model.Product == Repeater {
		return rptRXTPLK
	}
	return 496800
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

// toneCode is the tone's two-character code, or "" when not in TPL.
func toneCode(hz float64) string {
	for _, t := range TPL {
		if math.Abs(t.Hz-hz) < 0.05 {
			return t.Code
		}
	}
	return ""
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

func (c *Codeplug) squelchOf(r [15]byte) (rx, tx Squelch) {
	tones := c.tpl()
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
			for _, t := range tones {
				if int(math.Round(k/t.Hz)) == word {
					q.Tone = t.Hz
				}
			}
		case "DPL", "INV.DPL":
			q.Code = fmt.Sprintf("%03o", word)
		}
		return q
	}
	rx = dec(r[sqByte]&rxSqMask, rxSqBits, int(r[rxCode])<<8|int(r[rxCode+1]), c.rxK())
	tx = dec(r[sqByte]&txSqMask, txSqBits, int(r[txCode])<<8|int(r[txCode+1]), c.rxK()/3)
	return rx, tx
}

// word is a squelch's code word; k is 496800 for RX (525000 on an R1225)
// and a third of that for TX; tones are the model's.
func (q Squelch) word(k float64, tones []struct {
	Hz   float64
	Code string
}) (int, error) {
	switch q.Type {
	case "CSQ":
		return 0, nil
	case "TPL":
		for _, t := range tones {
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
	rw, err := rx.word(c.rxK(), c.tpl())
	if err != nil {
		return fmt.Errorf("RX: %w", err)
	}
	tw, err := tx.word(c.rxK()/3, c.tpl())
	if err != nil {
		return fmt.Errorf("TX: %w", err)
	}
	start, _ := b.data()
	r := c.img[start+c.modeLen()*i:]
	r[rxCode], r[rxCode+1] = byte(rw>>8), byte(rw)
	r[txCode], r[txCode+1] = byte(tw>>8), byte(tw)
	r[sqByte] = r[sqByte]&^(rxSqMask|txSqMask) | rxSqBits[rx.Type] | txSqBits[tx.Type]
	r[optByte] &^= rxTPLBit
	if rx.Type == "TPL" && rxTPLBitCodes[toneCode(rx.Tone)] {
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
	// Repeater (R1225) only: the two-digit Alias the repeater shows (byte
	// 0, two BCD digits; RSS stores a blank one as 00 and "7" as 70) and
	// the per-mode Time Out Timer, 0–255 s (byte 14).
	RptAlias string `json:"rptAlias,omitempty"`
	RptTOT   int    `json:"rptTot,omitempty"`
}

const rptTOTByte = 14

// bcdAlias is the R1225 alias in byte b.
func bcdAlias(b byte) string { return fmt.Sprintf("%x", b>>4) + fmt.Sprintf("%x", b&0x0f) }

// parseBCDAlias reads an R1225 alias as RSS's Alias box takes it: up to two
// digits, the missing ones 0.
func parseBCDAlias(s string) (byte, error) {
	s = strings.TrimSpace(s)
	if len(s) > 2 || strings.Trim(s, "0123456789") != "" {
		return 0, fmt.Errorf("alias %q: an R1225 alias is two digits", s)
	}
	s = (s + "00")[:2]
	return (s[0]-'0')<<4 | (s[1] - '0'), nil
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

func optionsOf(r [15]byte, p Product) ModeOptions {
	o := ModeOptions{
		BusyInhibit: r[sqByte]&busyBit != 0,
		XPand:       r[optByte]&xpandBit != 0,
		PowerHigh:   r[optByte]&powerBit != 0,
	}
	switch p {
	case Portable:
		o.VOX = r[narrowByte]&voxBit != 0
		o.BatterySaver = BatterySavers[r[optByte]&saverMask>>4]
	case Repeater:
		o.RptAlias, o.RptTOT = bcdAlias(r[aliasByte]), int(r[rptTOTByte])
	default:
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
	r := c.img[start+c.modeLen()*i:]
	portable, rpt := c.Model.Product == Portable, c.Model.Product == Repeater
	old := optionsOf([15]byte(r[:15]), c.Model.Product)
	saver := slices.Index(BatterySavers, o.BatterySaver)
	var alias byte
	if rpt {
		var err error
		if alias, err = parseBCDAlias(o.RptAlias); err != nil {
			return err
		}
	}
	switch {
	case rpt && (o.Local || o.VOX || o.BatterySaver != ""):
		return errors.New("an R1225 has no Local/Distance, VOX or battery saver")
	case rpt && o.BusyInhibit != old.BusyInhibit:
		return errors.New("an R1225 has no TX Inhibit on Busy (RSS greys it)")
	case rpt && (o.RptTOT < 0 || o.RptTOT > 255):
		return fmt.Errorf("time-out timer %d s: RSS allows 0–255", o.RptTOT)
	case !rpt && (o.RptAlias != "" || o.RptTOT != 0):
		return errors.New("the two-digit alias and per-mode time-out timer are R1225 settings")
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
	btn := func(name string) bool {
		return !rpt && (w.ButtonA == name || w.ButtonB == name || w.ButtonC == name)
	}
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
	switch {
	case portable:
		r[optByte] = r[optByte]&^saverMask | byte(saver)<<4
		set(narrowByte, voxBit, o.VOX)
	case rpt:
		r[aliasByte], r[rptTOTByte] = alias, byte(o.RptTOT)
	default:
		set(optByte, localBit, o.Local)
	}
	c.fix(b)
	return nil
}
