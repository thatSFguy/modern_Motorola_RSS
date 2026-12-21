package gm300

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// System is one MDC-1200 signalling system: the SIGNAL SYSTEM screen.
// Times are as RSS shows them, to 0.1 s.
type System struct {
	ID          string // four hex digits
	Squelch     bool   // Signalling Squelch
	Group       string // Group ID, three hex digits: a fleet and its group
	CallType    string // one of SystemCalls
	ManualReset bool   // Alert Tone Reset: Manual, else Automatic
	PLRequired  bool   // PL/DPL Required
	Horn        string // Horn/Lights, one of HornLights
	HornDelay   int    // Horn/Lights Delay, 0-15 s in fives; RSS shows it unless Horn is No
	DOSHoldoff  float64
	PTTID       string // one of PTTIDs
	Sidetone    bool   // PTT Sidetone
	ShortTone   bool   // PTT Short Sidetone
	Pretime     float64
	RetryWait   float64 // Fixed Retry Wait
	Display     bool    // Decode Display
	Console     bool
	ACKPretime  float64
	// Other names a system that is not MDC-1200. mrss does not know its
	// settings, keeps them, and leaves the other fields empty.
	Other string
}

// sigTypes are RSS's signalling types, by the first byte of a system and of
// a call list entry, as it showed those of a radio with all six.
var sigTypes = map[byte]string{0x28: "Select V", 0x29: "DTMF-Phone", 0x2b: "QCII", 0x2c: "DTMF", 0x2d: "STAR", sysMDC: "MDC-1200"}

func sigTypeName(b byte) string {
	if n := sigTypes[b]; n != "" {
		return n
	}
	return fmt.Sprintf("type %02X", b)
}

var (
	// PTTIDs are RSS's PTT ID choices.
	PTTIDs = []string{"No", "Pre", "Post", "Both"}
	// SystemCalls are RSS's Call Type choices.
	SystemCalls = []string{"Call Alert", "Call Alert/Voice"}
	// HornLights are RSS's Horn/Lights choices.
	HornLights = []string{"No", "Permanent", "Selectable"}

	pttIDBits = []byte{0, 0x80, 0x10, 0x90}
	callBits  = []byte{0, 1}
	hornBits  = []byte{0, 0x10, 0x80}
)

const (
	typeSig = 0x5a // the signalling block
	sysLen  = 23   // bytes per system
	sysMDC  = 0x2e // the entry's type: MDC-1200

	yACK   = 1 // 3 per 0.1 s
	yDOS   = 2 // 6 per 0.1 s
	yPre   = 3 // 6 per 0.1 s
	yRetry = 4 // 6 per step of 0.402 s
	yOpts  = 5 // 0x90 PTT ID, 0x40 sidetone, 0x20 short sidetone, 4 PL required, 2 squelch
	yCall  = 6 // 0x40 manual reset, 1 call type
	yDisp  = 7 // 0x80 display, 8 console
	yHorn  = 8 // 0x90 horn/lights, 3 its delay, 5 s a step
	yID    = 9
	yGroup = 11 // E, the fleet, the group
)

func (a *Archive) sigBlock() ([]byte, error) {
	s := a.slot(slotSig)
	if s == 0 {
		return nil, errNone
	}
	at := s - radioBase + imageBase
	if at < imageBase || at+3 > Size {
		return nil, fmt.Errorf("block address %#04x is outside the codeplug", s)
	}
	_, b, err := a.block(slotSig, typeSig, 3+sysLen*int(a.Image[at+1]))
	return b, err
}

// Systems reads the signalling systems.
func (a *Archive) Systems() ([]System, error) {
	b, err := a.sigBlock()
	if errors.Is(err, errNone) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("signalling: %w", err)
	}
	var out []System
	for e := b[3:]; len(e) > 0; e = e[sysLen:] {
		if e[0] != sysMDC {
			out = append(out, System{Other: sigTypeName(e[0])})
			continue
		}
		if e[yGroup]>>4 != 0xe {
			return nil, fmt.Errorf("signalling system %d: group %02x%02x is not known", len(out)+1, e[yGroup], e[yGroup+1])
		}
		name := func(v byte, bits []byte, names []string) string { return names[max(0, slices.Index(bits, v))] }
		out = append(out, System{
			ID: fmt.Sprintf("%02X%02X", e[yID], e[yID+1]), Group: fmt.Sprintf("%X%02X", e[yGroup]&15, e[yGroup+1]),
			Squelch: e[yOpts]&2 != 0, PLRequired: e[yOpts]&4 != 0, Sidetone: e[yOpts]&0x40 != 0, ShortTone: e[yOpts]&0x20 != 0,
			PTTID:       name(e[yOpts]&0x90, pttIDBits, PTTIDs),
			CallType:    name(e[yCall]&1, callBits, SystemCalls),
			ManualReset: e[yCall]&0x40 != 0, Display: e[yDisp]&0x80 != 0, Console: e[yDisp]&8 != 0,
			Horn: name(e[yHorn]&0x90, hornBits, HornLights), HornDelay: 5 * int(e[yHorn]&3),
			DOSHoldoff: tenths(e[yDOS], 6, 1), Pretime: tenths(e[yPre], 6, 1),
			RetryWait: tenths(e[yRetry], 6, 4.02), ACKPretime: tenths(e[yACK], 3, 1),
		})
	}
	return out, nil
}

// tenths is the time a byte holds, of steps of per, each n tenths of a
// second; shown to 0.1 s.
func tenths(v byte, per int, n float64) float64 {
	return math.Round(float64(v)/float64(per)*n) / 10
}

// setTenths stores s when it differs from what is there, so that a byte
// between RSS's steps stays until its time is changed.
func setTenths(b *byte, name string, s, low, high float64, per int, n float64) error {
	if tenths(*b, per, n) == s {
		return nil
	}
	k := math.Round(s * 10 / n)
	v := byte(int(k) * per)
	if !(s >= low && s <= high) || tenths(v, per, n) != s {
		return fmt.Errorf("%s %g s: RSS takes %g-%g in steps of about %.1f", name, s, low, high, n/10)
	}
	*b = v
	return nil
}

// SetSystem changes system i (0 is the first).
func (a *Archive) SetSystem(i int, n System) error {
	was, err := a.Systems()
	if err != nil {
		return err
	}
	if i < 0 || i >= len(was) {
		return fmt.Errorf("signalling system %d: the codeplug has %d", i+1, len(was))
	}
	if was[i].Other != "" || n.Other != "" {
		return fmt.Errorf("signalling system %d is %s, which mrss does not know how to change", i+1, was[i].Other)
	}
	b, err := a.sigBlock()
	if err != nil {
		return err
	}
	e := append([]byte(nil), b[3+sysLen*i:3+sysLen*(i+1)]...)
	ptt, call, horn := slices.Index(PTTIDs, n.PTTID), slices.Index(SystemCalls, n.CallType), slices.Index(HornLights, n.Horn)
	switch {
	case ptt < 0:
		return fmt.Errorf("PTT ID %q: want one of %v", n.PTTID, PTTIDs)
	case call < 0:
		return fmt.Errorf("call type %q: want one of %v", n.CallType, SystemCalls)
	case horn < 0:
		return fmt.Errorf("horn/lights %q: want one of %v", n.Horn, HornLights)
	case n.HornDelay < 0 || n.HornDelay > 15 || n.HornDelay%5 != 0:
		return fmt.Errorf("horn/lights delay %d s: want 0, 5, 10 or 15", n.HornDelay)
	}
	if !strings.EqualFold(n.ID, was[i].ID) {
		w, err := Call{Type: "INDIVIDUAL", ID: n.ID}.word()
		if err != nil {
			return err
		}
		e[yID], e[yID+1] = byte(w>>8), byte(w)
	}
	if !strings.EqualFold(n.Group, was[i].Group) {
		g, err := strconv.ParseUint(n.Group, 16, 12)
		if err != nil || len(n.Group) != 3 || g&0xff == 0xff {
			return fmt.Errorf("group ID %q: want a fleet digit and a two-digit group, not FF", n.Group)
		}
		e[yGroup], e[yGroup+1] = 0xe0|byte(g>>8), byte(g)
	}
	for _, t := range []error{
		setTenths(&e[yDOS], "DOS holdoff", n.DOSHoldoff, 0, 4.2, 6, 1),
		setTenths(&e[yPre], "pretime", n.Pretime, 0.1, 4.2, 6, 1),
		setTenths(&e[yRetry], "fixed retry wait", n.RetryWait, 0, 16.9, 6, 4.02),
		setTenths(&e[yACK], "ACK pretime", n.ACKPretime, 0.1, 4.2, 3, 1),
	} {
		if t != nil {
			return t
		}
	}
	setBits(&e[yOpts], 0x90, false)
	e[yOpts] |= pttIDBits[ptt]
	setBits(&e[yOpts], 0x40, n.Sidetone)
	setBits(&e[yOpts], 0x20, n.ShortTone)
	setBits(&e[yOpts], 4, n.PLRequired)
	setBits(&e[yOpts], 2, n.Squelch)
	setBits(&e[yCall], 0x40, n.ManualReset)
	setBits(&e[yCall], 1, call == 1)
	setBits(&e[yDisp], 0x80, n.Display)
	setBits(&e[yDisp], 8, n.Console)
	setBits(&e[yHorn], 0x93, false)
	e[yHorn] |= hornBits[horn] | byte(n.HornDelay/5)
	copy(b[3+sysLen*i:], e)
	setSum(b, 2)
	return nil
}

// AddSystem appends a system as RSS does. Its ID is the last four digits
// of the radio's serial number.
func (a *Archive) AddSystem() error {
	ss, err := a.Systems()
	if err != nil {
		return err
	}
	if len(ss) == 0 {
		return errors.New("the codeplug has no signalling system to add to: RSS has not been seen making the first")
	}
	if len(ss) >= maxSystems {
		return fmt.Errorf("the codeplug has %d signalling systems, the most a mode can name", len(ss))
	}
	if sum(a.Image[rwAt:rwSum+1]) != 0 {
		return errors.New("radio-wide block: wrong checksum")
	}
	id := []byte{0x11, 0x11}
	if s := a.Serial(); len(s) >= 4 {
		var w uint16
		if w, err = (Call{Type: "INDIVIDUAL", ID: s[len(s)-4:]}).word(); err == nil {
			setWord(id, w)
		}
	}
	b, err := a.sigBlock()
	if err != nil {
		return err
	}
	at := a.slot(slotSig) - radioBase + imageBase
	if err := a.shift(at+len(b), sysLen); err != nil {
		return err
	}
	b = a.Image[at : at+len(b)+sysLen]
	e := b[len(b)-sysLen:]
	copy(e, newSystem)
	copy(e[yID:], id)
	b[1]++
	setSum(b, 2)
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}

const maxSystems = 15

// newSystem is what RSS's Add makes, without its ID.
var newSystem = []byte{sysMDC, 0x0c, 0x1e, 0x1e, 0, 0xe0, 0x40, 0, 0x82, 0, 0, 0xe0, 0, 0, 0, 0x80, 0, 0, 0, 0, 0, 0, 0}
