package codeplug

import (
	"fmt"
	"slices"
	"strings"
)

// An R1225's CWID Signalling tab, decoded from RSS 3.2 saves (docs/MODELS.md,
// "R1225 settings"). It is a 15-byte area that RSS adds when CWID
// Signalling is ticked and removes when it is cleared; address slot 0x67
// points to it. Byte 0 holds the choices, byte 1 is 0x20 in every save
// (kept), bytes 2–13 the text and byte 14 a check: the area sums to zero.
const (
	cwidSlot     = 0x67
	cwidLen      = 15
	cwidTextAt   = 2
	cwidTextLen  = 12
	cwid15Min    = 0x80
	cwidInterr   = 0x40
	cwidFreqMask = 0x30 // bits 4–5: CWIDFrequencies
	cwidMuted    = 0x08
	cwidPLStrip  = 0x04
	cwidOpMask   = 0x03 // 1 Always, 2 Only w/Rep Activity
)

// CWIDFrequencies are the tone choices, Hz, by code; CWIDOperations the
// operation choices, from code 1.
var (
	CWIDFrequencies = []int{750, 1000, 1250, 1500}
	CWIDOperations  = []string{"Always", "Only w/Rep Activity"}
	// cwidDefault is the area RSS adds: 1500 Hz, only with repeater
	// activity, 15 minutes, unmuted, interruptible by PTT, no text.
	cwidDefault = []byte{0xf2, 0x20, ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' '}
)

// CWIDDefault is what RSS sets when CWID Signalling is ticked.
func CWIDDefault() CWID {
	return CWID{Frequency: 1500, Operation: CWIDOperations[1], Interval: 15, Interruptible: true}
}

// CWID is the CWID Signalling tab.
type CWID struct {
	Frequency     int    `json:"frequency"` // Hz
	Operation     string `json:"operation"`
	Text          string `json:"text"`     // up to 12 of A–Z, 0–9 and /
	Interval      int    `json:"interval"` // minutes: 10 or 15
	SpeakerMuted  bool   `json:"speakerMuted"`
	PLStrip       bool   `json:"plStrip"`
	Interruptible bool   `json:"interruptible"` // by PTT
}

func (c *Codeplug) cwidAt() int {
	if a := c.be16(cwidSlot); a != 0 {
		return a - radioBase
	}
	return 0
}

// cwid decodes the CWID area; nil when there is none.
func (c *Codeplug) cwid() *CWID {
	at := c.cwidAt()
	if at == 0 || at+cwidLen > copyright {
		return nil
	}
	b := c.img[at]
	w := CWID{Frequency: CWIDFrequencies[b&cwidFreqMask>>4], Interval: 10,
		SpeakerMuted: b&cwidMuted != 0, PLStrip: b&cwidPLStrip != 0, Interruptible: b&cwidInterr != 0}
	if b&cwid15Min != 0 {
		w.Interval = 15
	}
	w.Operation = fmt.Sprintf("unknown %d", b&cwidOpMask)
	if op := int(b & cwidOpMask); op >= 1 && op <= len(CWIDOperations) {
		w.Operation = CWIDOperations[op-1]
	}
	t := c.img[at+cwidTextAt : at+cwidTextAt+cwidTextLen]
	if i := slices.Index(t, 0xff); i >= 0 {
		t = t[:i]
	}
	w.Text = strings.TrimRight(string(t), " ")
	return &w
}

// setCWID turns the CWID area on (with RSS's defaults), off, or rewrites
// it. The caller fixes the radio-wide check.
func (c *Codeplug) setCWID(n *CWID) error {
	at := c.cwidAt()
	switch {
	case n == nil && at != 0:
		c.putBE16(cwidSlot, 0)
		return c.shift(at+cwidLen, -cwidLen)
	case n == nil:
		return nil
	case at == 0:
		at = c.be16(usedEnd)
		if err := c.shift(at, cwidLen); err != nil {
			return err
		}
		copy(c.img[at:], cwidDefault)
		c.putBE16(cwidSlot, radioBase+at)
		c.fixCWID(at)
		if *n == *c.cwid() {
			return nil
		}
	}
	f := slices.Index(CWIDFrequencies, n.Frequency)
	op := slices.Index(CWIDOperations, n.Operation)
	text := strings.ToUpper(n.Text)
	switch {
	case f < 0:
		return fmt.Errorf("CWID frequency %d Hz: one of %v", n.Frequency, CWIDFrequencies)
	case op < 0:
		return fmt.Errorf("CWID operation %q: one of %v", n.Operation, CWIDOperations)
	case n.Interval != 10 && n.Interval != 15:
		return fmt.Errorf("CWID interval %d minutes: 10 or 15", n.Interval)
	case len(text) > cwidTextLen:
		return fmt.Errorf("CWID %q: RSS keeps 12 characters", n.Text)
	case strings.Trim(text, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/") != "":
		return fmt.Errorf("CWID %q: letters, digits and / only", n.Text)
	}
	b := c.img[at]&^(cwid15Min|cwidInterr|cwidFreqMask|cwidMuted|cwidPLStrip|cwidOpMask) | byte(f)<<4 | byte(op+1)
	for _, x := range []struct {
		on  bool
		bit byte
	}{{n.Interval == 15, cwid15Min}, {n.Interruptible, cwidInterr}, {n.SpeakerMuted, cwidMuted}, {n.PLStrip, cwidPLStrip}} {
		if x.on {
			b |= x.bit
		}
	}
	c.img[at] = b
	t := c.img[at+cwidTextAt : at+cwidTextAt+cwidTextLen]
	for i := range t {
		switch {
		case text == "":
			t[i] = ' ' // as RSS stores no text
		case i < len(text):
			t[i] = text[i]
		default:
			t[i] = 0xff
		}
	}
	c.fixCWID(at)
	return nil
}

func (c *Codeplug) fixCWID(at int) {
	c.img[at+cwidLen-1] = 0
	c.img[at+cwidLen-1] = -sum(c.img[at : at+cwidLen])
}
