package codeplug

import (
	"errors"
	"fmt"
	"math"
)

// Scan is RSS's Scan screen (F8). Established on 2026-12-19 from 17 RSS
// 3.2 saves, one setting changed in each (see TestModesMatchRSS):
//
//	0x47       priority sampling rate, 16.5 ms units; 0xFF with no priority
//	0x48       scan hang time, 16.5 ms units
//	0x49       0x80 dual priority, 0x40 single priority, 0x20 scan talkback,
//	           0x08 priority channel tone, 0x02 active channel tone
//	           (0x10 belongs to the scan button: Scan/NuisDel/Prog)
//	0x4C–0x4D  scan list, big-endian: bit n-1 for mode n
//	0x4F       priority one channel (mode number); 0xFF with no priority
//
// RSS opens the screen only when the scan button is Scan/NuisDel(/Prog).
type Scan struct {
	TalkBack     bool    `json:"talkBack"`
	ActiveTone   bool    `json:"activeTone"`   // active channel tone
	Priority     string  `json:"priority"`     // one of PriorityTypes
	HangTime     float64 `json:"hangTime"`     // seconds
	SampleRate   float64 `json:"sampleRate"`   // seconds; with priority
	PriorityMode int     `json:"priorityMode"` // 1-based; 0 with no priority
	PriorityTone bool    `json:"priorityTone"` // priority channel tone
	List         []int   `json:"list"`         // modes in the scan list, 1-based
}

// PriorityTypes are RSS's choices, in its order.
var PriorityTypes = []string{"Non-priority", "Single Priority", "Dual Priority"}

const (
	scanSample   = 0x47
	scanHang     = 0x48
	scanFlags    = 0x49
	scanList     = 0x4c
	scanPriority = 0x4f

	dualBit       = 0x80
	singleBit     = 0x40
	talkBackBit   = 0x20
	prioToneBit   = 0x08
	activeTone    = 0x02
	scanTick      = 0.0165 // seconds per unit of 0x47 and 0x48
	defaultSample = 0x37   // 0.908 s, RSS's default
)

func ticks(s float64) int { return int(math.Round(s / scanTick)) }

// seconds is a time as RSS shows it: three decimals.
func seconds(t byte) float64 { return math.Round(float64(t)*scanTick*1000) / 1000 }

// Scan reads the Scan screen.
func (c *Codeplug) Scan() Scan {
	f := c.img[scanFlags]
	s := Scan{
		TalkBack:   f&talkBackBit != 0,
		ActiveTone: f&activeTone != 0,
		Priority:   PriorityTypes[0],
		HangTime:   seconds(c.img[scanHang]),
	}
	switch {
	case f&dualBit != 0:
		s.Priority = PriorityTypes[2]
	case f&singleBit != 0:
		s.Priority = PriorityTypes[1]
	}
	if s.Priority != PriorityTypes[0] {
		s.SampleRate = seconds(c.img[scanSample])
		s.PriorityMode = int(c.img[scanPriority])
		s.PriorityTone = f&prioToneBit != 0
	}
	mask := int(c.img[scanList])<<8 | int(c.img[scanList+1])
	for n := 1; n <= 16; n++ {
		if mask&(1<<(n-1)) != 0 {
			s.List = append(s.List, n)
		}
	}
	return s
}

// ScanAvailable reports whether RSS would open the Scan screen: only with
// a scan button.
//
// On a portable mrss does not offer it: there RSS ties scan to the
// Scan/NuisDel option button, whose code is not known, and the Scan
// screen's bytes have not been checked against a portable's RSS save.
func (c *Codeplug) ScanAvailable() bool {
	return c.Model.Product != Portable && c.RadioWide().ScanButton != "Null/Opt Board Button"
}

// SetScan writes the Scan screen, with RSS's rules: times in range, list
// entries among the modes, and the priority channel taken off the list
// whenever it is chosen.
func (c *Codeplug) SetScan(s Scan) error {
	if err := c.notOnRepeater("the Scan screen"); err != nil {
		return err
	}
	if c.Model.Product == Portable {
		return errors.New("the Scan screen has not been checked on a portable (P1225) yet; use RSS")
	}
	old := c.Scan()
	n := len(c.Modes())
	hang := ticks(s.HangTime)
	if s.HangTime < 0.1 || hang > 254 {
		return fmt.Errorf("scan hang time %.3f s: RSS allows 0.1–4.191", s.HangTime)
	}
	var mask int
	for _, m := range s.List {
		if m < 1 || m > min(n, 16) {
			return fmt.Errorf("scan list: mode %d does not exist (the list holds modes 1–%d)", m, min(n, 16))
		}
		mask |= 1 << (m - 1)
	}
	f := c.img[scanFlags] &^ (dualBit | singleBit | talkBackBit | prioToneBit | activeTone)
	if s.TalkBack {
		f |= talkBackBit
	}
	if s.ActiveTone {
		f |= activeTone
	}
	sample, prio := 0xff, 0xff
	switch s.Priority {
	case PriorityTypes[0]:
	case PriorityTypes[1], PriorityTypes[2]:
		f |= map[string]byte{PriorityTypes[1]: singleBit, PriorityTypes[2]: dualBit}[s.Priority]
		if s.PriorityTone {
			f |= prioToneBit
		}
		sample = ticks(s.SampleRate)
		if s.SampleRate == 0 {
			sample = defaultSample
		} else if s.SampleRate < 0.6 || sample > 254 {
			return fmt.Errorf("priority sampling rate %.3f s: RSS allows 0.6–4.191", s.SampleRate)
		}
		prio = s.PriorityMode
		if prio == 0 {
			prio = 1
		}
		if prio < 1 || prio > n {
			return fmt.Errorf("priority channel %d: there are %d modes", prio, n)
		}
		// RSS takes the priority channel off the list each time it is
		// chosen (and when priority is first turned on).
		if prio != old.PriorityMode || old.Priority == PriorityTypes[0] {
			mask &^= 1 << (prio - 1)
		}
		left := 0
		for b := mask; b != 0; b &= b - 1 {
			left++
		}
		if s.Priority == PriorityTypes[2] && left < 2 {
			return fmt.Errorf("dual priority needs at least two modes in the scan list besides the priority channel (RSS will not save with fewer)")
		}
	default:
		return fmt.Errorf("priority type %q: RSS offers Non-priority, Single Priority and Dual Priority", s.Priority)
	}
	c.img[scanFlags] = f
	c.img[scanHang] = byte(hang)
	c.img[scanSample] = byte(sample)
	c.img[scanPriority] = byte(prio)
	c.img[scanList], c.img[scanList+1] = byte(mask>>8), byte(mask)
	c.fixHeader()
	return nil
}

// ScanChanges lists what differs between two Scan screens, as
// "Label: old -> new".
func ScanChanges(a, b Scan) []string {
	var out []string
	add := func(label string, x, y any) {
		if fmt.Sprint(x) != fmt.Sprint(y) {
			out = append(out, fmt.Sprintf("%s: %v -> %v", label, x, y))
		}
	}
	onoff := func(v bool) string { return map[bool]string{true: "on", false: "off"}[v] }
	add("Scan list", listText(a.List), listText(b.List))
	add("Scan talkback", onoff(a.TalkBack), onoff(b.TalkBack))
	add("Active channel tone", onoff(a.ActiveTone), onoff(b.ActiveTone))
	add("Scan hang time", fmt.Sprintf("%.3f s", a.HangTime), fmt.Sprintf("%.3f s", b.HangTime))
	add("Priority type", a.Priority, b.Priority)
	if a.Priority != PriorityTypes[0] || b.Priority != PriorityTypes[0] {
		add("Priority one channel", a.PriorityMode, b.PriorityMode)
		add("Priority sampling rate", fmt.Sprintf("%.3f s", a.SampleRate), fmt.Sprintf("%.3f s", b.SampleRate))
		add("Priority channel tone", onoff(a.PriorityTone), onoff(b.PriorityTone))
	}
	return out
}

func listText(l []int) string {
	if len(l) == 0 {
		return "none"
	}
	s := fmt.Sprint(l)
	return "modes " + s[1:len(s)-1]
}
