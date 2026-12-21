package gm300

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// SigWide is the SIGNALLING RADIO WIDE screen.
type SigWide struct {
	VoiceEncode bool // Voice Selcall Encode
	AlertEncode bool // Call Alert Encode
	CheckEncode bool // Radio Check Encode
	LowBattery  bool
	Emergency   string  // Emergency Alarm, one of Emergencies
	Revert      int     // the emergency's Revert Mode, 0 for None
	AutoReset   int     // Auto Reset Timer, s
	PTTRepeat   int     // PTT Repeat Timer, s
	TxHold      float64 // Tx Hold Time, s
	ListTimeout int     // Call List Time Out, s
	SelectV     bool    // Select V Sidetones
}

// Emergencies are RSS's Emergency Alarm choices.
var Emergencies = []string{"None", "Standard", "Silent"}

var emergencyBits = []byte{0, 0x80, 0xc0}

const (
	rwEmergency = 0x65 // 0xc0 the alarm, the rest its revert mode
	encodeBits  = 0xe0 // of rwOpts2: 0x80 voice, 0x40 call alert, 0x20 radio check

	timersAt  = 0x77 // a block of its own, right after the radio-wide one
	typeTimer = 0x56
	timersLen = 17

	tReset   = 3  // s
	tRepeat  = 4  // s
	tHold    = 11 // 4.2 ms, in threes
	tSelectV = 12 // 0x80
	tList    = 15 // s
	tBattery = 16 // 0x71 on, 0 off
	battery  = 0x71
	holdUnit = 0.0042
)

// ErrNoSigWide: the block with the timers is not there. Every archive seen
// has it, but not every model of the family was seen.
var ErrNoSigWide = errors.New("the archive has no signalling timers where mrss knows them")

func (a *Archive) timers() ([]byte, error) {
	b := a.Image[timersAt : timersAt+timersLen]
	if b[0] != typeTimer || b[1] != timersLen {
		return nil, ErrNoSigWide
	}
	if sum(b) != 0 {
		return nil, errors.New("signalling timers: wrong checksum")
	}
	return b, nil
}

func holdTime(v byte) float64 { return math.Round(float64(v)*holdUnit*1000) / 1000 }

// SigWide reads the signalling settings that hold for the whole radio.
func (a *Archive) SigWide() (SigWide, error) {
	if sum(a.Image[rwAt:rwSum+1]) != 0 {
		return SigWide{}, errors.New("radio-wide block: wrong checksum")
	}
	t, err := a.timers()
	if err != nil {
		return SigWide{}, err
	}
	o, e := a.Image[rwOpts2], a.Image[rwEmergency]
	k := slices.Index(emergencyBits, e&0xc0)
	if k < 0 {
		return SigWide{}, fmt.Errorf("emergency alarm %#02x is not known", e)
	}
	return SigWide{VoiceEncode: o&0x80 != 0, AlertEncode: o&0x40 != 0, CheckEncode: o&0x20 != 0, LowBattery: t[tBattery] != 0,
		Emergency: Emergencies[k], Revert: int(e & 0x3f), AutoReset: int(t[tReset]), PTTRepeat: int(t[tRepeat]),
		TxHold: holdTime(t[tHold]), ListTimeout: int(t[tList]), SelectV: t[tSelectV]&0x80 != 0}, nil
}

// SetSigWide writes them.
func (a *Archive) SetSigWide(n SigWide) error {
	was, err := a.SigWide()
	if err != nil {
		return err
	}
	k := slices.Index(Emergencies, n.Emergency)
	switch {
	case k < 0:
		return fmt.Errorf("emergency alarm %q: want one of %v", n.Emergency, Emergencies)
	case n.Revert < 0 || n.Revert > a.modes():
		return fmt.Errorf("emergency revert mode %d: the codeplug has %d modes (0 is None)", n.Revert, a.modes())
	case k == 0 && n.Revert != 0:
		return errors.New("without an emergency alarm there is no revert mode")
	}
	b := append([]byte(nil), a.Image[timersAt:timersAt+timersLen]...)
	for _, t := range []struct {
		name      string
		at        int
		was, want int
	}{{"auto reset timer", tReset, was.AutoReset, n.AutoReset}, {"PTT repeat timer", tRepeat, was.PTTRepeat, n.PTTRepeat},
		{"call list time out", tList, was.ListTimeout, n.ListTimeout}} {
		l := timerLimits[t.at]
		if t.want != t.was && (t.want < l[0] || t.want > l[1]) {
			return fmt.Errorf("%s %d s: RSS takes %d-%d", t.name, t.want, l[0], l[1])
		}
		b[t.at] = byte(t.want)
	}
	if n.TxHold != was.TxHold {
		u := math.Round(n.TxHold/holdUnit/3) * 3
		l := timerLimits[tHold]
		if !(u >= float64(l[0]) && u <= float64(l[1])) || math.Abs(holdTime(byte(u))-n.TxHold) > 0.0065 {
			return fmt.Errorf("tx hold time %g s: RSS takes %g-%g in steps of 0.0126", n.TxHold, holdTime(byte(l[0])), holdTime(byte(l[1])))
		}
		b[tHold] = byte(u)
	}
	if n.LowBattery != was.LowBattery {
		b[tBattery] = 0
		if n.LowBattery {
			b[tBattery] = battery
		}
	}
	setBits(&b[tSelectV], 0x80, n.SelectV)
	setSum(b, 2)
	copy(a.Image[timersAt:], b)
	a.Image[rwEmergency] = emergencyBits[k] | byte(n.Revert)
	setBits(&a.Image[rwOpts2], 0x80, n.VoiceEncode)
	setBits(&a.Image[rwOpts2], 0x40, n.AlertEncode)
	setBits(&a.Image[rwOpts2], 0x20, n.CheckEncode)
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}

// timerLimits are RSS's limits, as stored; 0 is Off.
var timerLimits = map[int][2]int{tReset: {0, 60}, tRepeat: {0, 60}, tList: {0, 255}, tHold: {0, 255}}
