package gm300

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// The radio-wide block and the address table at its end. Each address is
// a block's place in the radio: 0x7800 is image offset 0x200; 0 means the
// radio has no such block (docs/gm300/CODEPLUG.md).
const (
	rwAt      = 0x12 // the bytes 0x12-0x76 sum to 0
	rwSum     = 0x76
	rwOpts1   = 0x64 // 0x80 handset
	rwMonitor = 0x66 // 0x6a with Forced Monitor, else 0
	rwOpts2   = 0x67 // 0x01 TOT rekey 6.0 s, 0x02 forced monitor

	slotModes = 0x6a
	slotSig   = 0x6c
	slotScan  = 0x6e
	slotCalls = 0x72
	slotAcc   = 0x74
	lastSlot  = 0x74

	// Two lists that other signalling than MDC-1200 uses. Their addresses
	// are in the block of timers (sigwide.go).
	slotList1 = timersAt + 5
	slotList2 = timersAt + 7

	radioBase = 0x7800
	imageBase = 0x200

	typeScan  = 0x10
	typeCalls = 0x30
	typeAcc   = 0x50

	scanLen  = 13
	accLen   = 22
	callLen  = 12
	callType = 0x2e

	maxCallName = 100 // RSS takes 1-100
)

func sum(b []byte) (s byte) {
	for _, c := range b {
		s += c
	}
	return s
}

// setSum makes b sum to 0 with the check byte at i.
func setSum(b []byte, i int) {
	b[i] = 0
	b[i] = -sum(b)
}

func (a *Archive) slot(at int) int { return int(a.Image[at])<<8 | int(a.Image[at+1]) }

func (a *Archive) setSlot(at, v int) { a.Image[at], a.Image[at+1] = byte(v>>8), byte(v) }

var errNone = errors.New("the codeplug has none")

// block is the block SLOT points to, n bytes long (or, with n 0, the call
// list's length from its entry count), its type and checksum checked.
func (a *Archive) block(slot int, typ byte, n int) (at int, b []byte, err error) {
	if a.slot(slot) == 0 {
		return 0, nil, errNone
	}
	at = a.slot(slot) - radioBase + imageBase
	if at < imageBase || at+3 > Size {
		return 0, nil, fmt.Errorf("block address %#04x is outside the codeplug", a.slot(slot))
	}
	if n == 0 {
		n = 3 + callLen*int(a.Image[at+1])
	}
	if at+n > Size || a.Image[at] != typ {
		return 0, nil, fmt.Errorf("no block of type %#02x at %#x", typ, at)
	}
	b = a.Image[at : at+n]
	if sum(b) != 0 {
		return 0, nil, fmt.Errorf("block %#02x at %#x: wrong checksum", typ, at)
	}
	return at, b, nil
}

func setBits(b *byte, mask byte, on bool) {
	*b &^= mask
	if on {
		*b |= mask
	}
}

// RadioWide is the Radio Wide screen's options.
type RadioWide struct {
	TOTRekey      bool // TOT Rekey Time: 6.0 s, the only value besides Off
	ForcedMonitor bool
	Handset       bool
}

// RadioWide reads the radio-wide options.
func (a *Archive) RadioWide() (RadioWide, error) {
	if sum(a.Image[rwAt:rwSum+1]) != 0 {
		return RadioWide{}, errors.New("radio-wide block: wrong checksum")
	}
	return RadioWide{TOTRekey: a.Image[rwOpts2]&1 != 0, ForcedMonitor: a.Image[rwOpts2]&2 != 0,
		Handset: a.Image[rwOpts1]&0x80 != 0}, nil
}

// SetRadioWide writes the radio-wide options.
func (a *Archive) SetRadioWide(n RadioWide) error {
	old, err := a.RadioWide()
	if err != nil {
		return err
	}
	setBits(&a.Image[rwOpts2], 1, n.TOTRekey)
	setBits(&a.Image[rwOpts2], 2, n.ForcedMonitor)
	setBits(&a.Image[rwOpts1], 0x80, n.Handset)
	if n.ForcedMonitor != old.ForcedMonitor {
		a.Image[rwMonitor] = 0
		if n.ForcedMonitor {
			a.Image[rwMonitor] = 0x6a
		}
	}
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}

// ScanSpeeds are RSS's Scan Speed choices.
var ScanSpeeds = []string{"Normal", "Slow", "Fast"}

var speedByte = map[string]byte{"Normal": 0x43, "Slow": 0x00, "Fast": 0x84}

// Scan is the Radio-Wide Scan Options screen.
type Scan struct {
	Priority2   int     // the Priority 2 Mode, 0 for Off
	SampleRate  float64 // Priority Sampling Rate, 0.5-4.2 s
	OneShotPL   bool    // Priority Sampling Method: 1 Shot PL, else Continuous
	ChannelTone bool    // Priority Channel Tone
	Speed       string  // one of ScanSpeeds
	HangTime    float64 // 0.0-4.1 s
	UserPri2    bool    // User PRI 2 Allowed
	TalkBack    bool
}

// Scan reads the scan options. Its check byte is the block's last, unlike
// the other blocks' (+2).
func (a *Archive) Scan() (Scan, error) {
	_, b, err := a.block(slotScan, typeScan, scanLen)
	if err != nil {
		return Scan{}, fmt.Errorf("scan options: %w", err)
	}
	s := Scan{SampleRate: tenth(float64(b[2]) / 60), HangTime: tenth(float64(int(b[3])-6) / 60),
		OneShotPL: b[5]&0x40 != 0, ChannelTone: b[5]&2 != 0, UserPri2: b[5]&1 != 0, TalkBack: b[5]&0x10 != 0}
	if b[4] != 0xff {
		s.Priority2 = int(b[4]) + 1
	}
	for n, v := range speedByte {
		if b[1] == v {
			s.Speed = n
		}
	}
	if s.Speed == "" {
		return Scan{}, fmt.Errorf("scan speed %#02x is not known", b[1])
	}
	return s, nil
}

func tenth(f float64) float64 { return math.Round(f*10) / 10 }

// SetScan writes the scan options. As in RSS, the Priority 2 mode is on
// every mode's scan list that is not empty.
func (a *Archive) SetScan(n Scan) error {
	_, b, err := a.block(slotScan, typeScan, scanLen)
	if err != nil {
		return fmt.Errorf("scan options: %w", err)
	}
	speed, ok := speedByte[n.Speed]
	switch {
	case !ok:
		return fmt.Errorf("scan speed %q: want one of %v", n.Speed, ScanSpeeds)
	case !(n.SampleRate >= 0.5 && n.SampleRate <= 4.2) || !isTenth(n.SampleRate):
		return fmt.Errorf("priority sampling rate %v s: want 0.5-4.2 in tenths", n.SampleRate)
	case !(n.HangTime >= 0 && n.HangTime <= 4.1) || !isTenth(n.HangTime):
		return fmt.Errorf("scan hang time %v s: want 0.0-4.1 in tenths", n.HangTime)
	case n.Priority2 < 0 || n.Priority2 > a.modes():
		return fmt.Errorf("priority 2 mode %d: the codeplug has %d (0 is Off)", n.Priority2, a.modes())
	}
	if was := int(b[4]+1) & 0xff; was != n.Priority2 {
		_, ms, err := a.modeBlock()
		if err != nil {
			return err
		}
		for i := 1; i <= int(ms[1]); i++ {
			l := ms[3+modeLen*(i-1)+mScan:]
			if v := word(l); v != 0 {
				if was != i { // a mode stays on its own list
					v &^= scanBit(was)
				}
				setWord(l, v|scanBit(n.Priority2))
			}
		}
		setSum(ms, 2)
	}
	b[1] = speed
	b[2] = byte(math.Round(n.SampleRate * 60))
	b[3] = byte(math.Round(n.HangTime*60) + 6)
	b[4] = byte(n.Priority2 - 1) // Off is 0xff
	setBits(&b[5], 0x40, n.OneShotPL)
	setBits(&b[5], 0x02, n.ChannelTone)
	setBits(&b[5], 0x01, n.UserPri2)
	setBits(&b[5], 0x10, n.TalkBack)
	setSum(b, scanLen-1)
	return nil
}

func isTenth(f float64) bool { return math.Abs(f*10-math.Round(f*10)) < 1e-6 }

// CallTypes are the Call List's ID types.
var CallTypes = []string{"INDIVIDUAL", "ALL CALL", "FLEET", "GROUP"}

// Call is one Call List entry.
type Call struct {
	Name        int    // Display Name, a number
	System      int    // signalling system
	Revert      int    // Revert Mode, 0 for None
	Acknowledge bool   // Acknowledge Expected (RSS: Individual only)
	StripPL     bool   //
	Type        string // one of CallTypes
	ID          string // Individual: four digits; Fleet: one; Group: the group's two
	Fleet       string // Group: the fleet's digit
	// Other names the signalling of an entry that is not MDC-1200, whose ID
	// and type of call mrss does not know. Such an entry is kept as it is.
	Other string
}

const (
	cName = 1
	cRev  = 2
	cSys  = 3
	cOpts = 4 // 0x80 acknowledge, 0x40 strip PL
	cAck  = 6 // 0x02 acknowledge too
	cID   = 10
)

// Calls reads the call list; none is an empty list.
func (a *Archive) Calls() ([]Call, error) {
	_, b, err := a.block(slotCalls, typeCalls, 0)
	if errors.Is(err, errNone) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("call list: %w", err)
	}
	var out []Call
	for e := b[3:]; len(e) > 0; e = e[callLen:] {
		if e[0] != callType {
			out = append(out, Call{Name: int(e[cName]), System: int(e[cSys]), Revert: int(e[cRev]), Other: sigTypeName(e[0])})
			continue
		}
		c := Call{Name: int(e[cName]), System: int(e[cSys]), Revert: int(e[cRev]),
			Acknowledge: e[cOpts]&0x80 != 0, StripPL: e[cOpts]&0x40 != 0}
		id := fmt.Sprintf("%02X%02X", e[cID], e[cID+1])
		switch {
		case id == "FFFF":
			c.Type = "ALL CALL"
		case id[0] == 'E' && id[2:] == "FF":
			c.Type, c.ID = "FLEET", id[1:2]
		case id[0] == 'E':
			c.Type, c.Fleet, c.ID = "GROUP", id[1:2], id[2:]
		default:
			c.Type, c.ID = "INDIVIDUAL", id
		}
		out = append(out, c)
	}
	return out, nil
}

// word is the entry's ID as stored: E<fleet>FF is a fleet, E<fleet><group>
// a group and FFFF all call, so an individual ID cannot start with E or F.
func (c Call) word() (uint16, error) {
	hex := func(s string, n int) error {
		if len(s) != n {
			return fmt.Errorf("%q: want %d digits", s, n)
		}
		_, err := strconv.ParseUint(s, 16, 16)
		return err
	}
	var s string
	var err error
	switch c.Type {
	case "INDIVIDUAL":
		if s, err = c.ID, hex(c.ID, 4); err == nil && (s[0] > '9' && s[0]|0x20 >= 'e') {
			err = fmt.Errorf("%q: E and F start fleet, group and all-call IDs", s)
		}
		if err == nil && s == "0000" {
			err = errors.New("RSS refuses 0000")
		}
	case "ALL CALL":
		s = "FFFF"
	case "FLEET":
		s, err = "E"+c.ID+"FF", hex(c.ID, 1)
	case "GROUP":
		if err = hex(c.Fleet, 1); err == nil {
			err = hex(c.ID, 2)
		}
		if s = "E" + c.Fleet + c.ID; err == nil && (c.ID == "FF" || c.ID == "ff") {
			err = errors.New("group FF is the whole fleet")
		}
	default:
		err = fmt.Errorf("ID type %q: want one of %v", c.Type, CallTypes)
	}
	if err != nil {
		return 0, fmt.Errorf("ID: %w", err)
	}
	w, err := strconv.ParseUint(s, 16, 16)
	return uint16(w), err
}

// SetCall changes entry i (0 is the first).
func (a *Archive) SetCall(i int, n Call) error {
	calls, err := a.Calls()
	if err != nil {
		return err
	}
	if i < 0 || i >= len(calls) {
		return fmt.Errorf("call list entry %d: the codeplug has %d", i+1, len(calls))
	}
	if calls[i].Other != "" || n.Other != "" {
		return fmt.Errorf("call list entry %d is for %s signalling, which mrss does not know how to change", i+1, calls[i].Other)
	}
	w, err := n.word()
	switch {
	case err != nil:
		return err
	case n.Name < 1 || n.Name > maxCallName:
		return fmt.Errorf("display name %d: want 1-%d", n.Name, maxCallName)
	case n.System != calls[i].System:
		return errors.New("changing an entry's signalling system is not known yet")
	case n.Revert < 0 || n.Revert > a.modes():
		return fmt.Errorf("revert mode %d: the codeplug has %d modes (0 is None)", n.Revert, a.modes())
	case n.Acknowledge && n.Type != "INDIVIDUAL":
		return fmt.Errorf("acknowledge is for an individual call, not %s", n.Type)
	}
	_, b, _ := a.block(slotCalls, typeCalls, 0)
	e := b[3+callLen*i:]
	e[cName], e[cRev] = byte(n.Name), byte(n.Revert)
	setBits(&e[cOpts], 0x80, n.Acknowledge)
	setBits(&e[cOpts], 0x40, n.StripPL)
	setBits(&e[cAck], 0x02, n.Acknowledge)
	e[cID], e[cID+1] = byte(w>>8), byte(w)
	setSum(b, 2)
	return nil
}

// maxCalls is the longest list seen saved by RSS, whose Add showed no
// limit. What a radio holds is not known.
const maxCalls = 100

// shift moves everything from image offset at by delta bytes, and the
// block addresses with it. Moving down drops the bytes before at.
func (a *Archive) shift(at, delta int) error {
	if delta > 0 {
		if _, err := a.timers(); err != nil && !errors.Is(err, ErrNoSigWide) {
			return err // its check is made anew below
		}
		for _, c := range a.Image[Size-delta:] {
			if c != 0xff && c != 0 {
				return errors.New("no room left in the archive")
			}
		}
	}
	tail := append([]byte(nil), a.Image[at:]...)
	copy(a.Image[at+delta:], tail)
	for i := Size + delta; i < Size; i++ {
		a.Image[i] = 0xff
	}
	for s := slotModes; s <= lastSlot; s += 2 {
		if v := a.slot(s); v != 0 && v-radioBase+imageBase >= at {
			a.setSlot(s, v+delta)
		}
	}
	if t := a.Image[timersAt : timersAt+timersLen]; t[0] == typeTimer && t[1] == timersLen {
		for _, s := range []int{slotList1, slotList2} {
			if v := a.slot(s); v != 0 && v-radioBase+imageBase >= at {
				a.setSlot(s, v+delta)
			}
		}
		setSum(t, 2)
	}
	return nil
}

// AddCall appends an entry as RSS does: named after its number, individual
// ID 1111, on signalling system 1.
func (a *Archive) AddCall() error {
	calls, err := a.Calls()
	if err != nil {
		return err
	}
	if len(calls) >= maxCalls {
		return fmt.Errorf("the call list has %d entries, the most mrss makes", len(calls))
	}
	if ss, err := a.Systems(); err != nil {
		return err
	} else if len(ss) == 0 {
		return errors.New("a call list needs a signalling system")
	} else if ss[0].Other != "" {
		return fmt.Errorf("a new entry is for signalling system 1, and that is %s, not MDC-1200", ss[0].Other)
	}
	if sum(a.Image[rwAt:rwSum+1]) != 0 {
		return errors.New("radio-wide block: wrong checksum")
	}
	e := []byte{callType, byte(len(calls) + 1), 0, 1, 0x80, 0, 0x83, 0x0d, 0x80, 0x15, 0x11, 0x11}
	at, b, err := a.block(slotCalls, typeCalls, 0)
	if errors.Is(err, errNone) { // a new list goes before the accessory block
		if at, _, err = a.block(slotAcc, typeAcc, accLen); err != nil {
			return fmt.Errorf("accessory connector: %w", err)
		}
		if err := a.shift(at, 3+callLen); err != nil {
			return err
		}
		a.setSlot(slotCalls, at-imageBase+radioBase)
		a.Image[at], a.Image[at+1] = typeCalls, 0
		b = a.Image[at : at+3]
	} else if err := a.shift(at+len(b), callLen); err != nil {
		return err
	}
	copy(a.Image[at+len(b):], e)
	a.Image[at+1]++
	setSum(a.Image[at:at+len(b)+callLen], 2)
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}

// DeleteCall removes entry i; the others keep their names. Without
// entries there is no list.
func (a *Archive) DeleteCall(i int) error {
	calls, err := a.Calls()
	if err != nil {
		return err
	}
	if i < 0 || i >= len(calls) {
		return fmt.Errorf("call list entry %d: the codeplug has %d", i+1, len(calls))
	}
	if sum(a.Image[rwAt:rwSum+1]) != 0 {
		return errors.New("radio-wide block: wrong checksum")
	}
	at, b, _ := a.block(slotCalls, typeCalls, 0)
	if len(calls) == 1 {
		a.setSlot(slotCalls, 0)
		err = a.shift(at+len(b), -len(b))
	} else {
		err = a.shift(at+3+callLen*(i+1), -callLen)
		a.Image[at+1]--
		setSum(a.Image[at:at+len(b)-callLen], 2)
	}
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return err
}
