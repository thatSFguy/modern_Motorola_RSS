package codeplug

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// External Accessories (RSS F4): the rear accessory connector. Established
// on 2026-12-19 from 30 RSS 3.2 saves, one setting changed in each (see
// TestModesMatchRSS):
//
//	0x46       0x08 external mic audio, 0x02 RX audio unmuted/flat
//	           (pin 11), 0x01 TX flat audio post-limiter (pin 5); 0x20 is
//	           the handset (Radio Wide)
//	0x52       accessory type (accTypeCode: 1, 2, 3, 8); 0x80 once a pin
//	           is changed from the type's preset (RSS shows Acc Custom: Yes).
//	           Choosing a type loads its preset into every pin.
//	0x53       power-up delay, 16.5 ms units (0.1–4.2 s)
//	0x54–0x59  one byte per pin (pinByte): 0x80 output, 0x40 active high,
//	           0x20 debounce, low bits the function's place in its list
type Accessories struct {
	Type         string  `json:"type"`         // one of AccTypes
	Custom       bool    `json:"custom"`       // pins changed from the type's preset
	PowerUpDelay float64 `json:"powerUpDelay"` // seconds
	RXUnmuted    bool    `json:"rxUnmuted"`    // RX audio output Unmuted/Flat; false is Muted/De-emphasized
	ExtMic       bool    `json:"extMic"`       // External Mic. Audio; false is No External Mic.
	TXPost       bool    `json:"txPost"`       // TX flat audio input Post limiter; false is Pre
	Pins         []Pin   `json:"pins"`
}

// Pin is one programmable accessory pin.
type Pin struct {
	Pin        int    `json:"pin"`      // connector pin number
	Function   string `json:"function"` // from OutputFunctions or InputFunctions
	Output     bool   `json:"output"`
	Debounce   bool   `json:"debounce"` // inputs only
	ActiveHigh bool   `json:"activeHigh"`
}

// AccTypes are RSS's Acc External choices, in its order.
var AccTypes = []string{"General I/O", "Remote", "Phone Patch", "Public Address"}

// accTypeCode is each type's value in 0x52 (RSS saves: Public Address is 8).
var accTypeCode = map[string]byte{"General I/O": 1, "Remote": 2, "Phone Patch": 3, "Public Address": 8}

// OutputFunctions and InputFunctions are RSS's lists for output and input
// pins; a pin byte's low bits are the place in its list.
var (
	OutputFunctions = []string{"Null", "External Alarm", "PL/DPL - CSQ Detect", "CSQ Detect"}
	InputFunctions  = []string{"Null", "External PTT", "I/O Hook", "Rx Audio Mute", "Public Address"}
)

// AccPins are the programmable pins in RSS's order, with where each is kept
// and which directions it allows.
var AccPins = []struct {
	Pin       int
	At        int
	CanOutput bool
	CanInput  bool
}{
	{4, 0x59, true, false},
	{6, 0x54, false, true},
	{8, 0x56, true, true},
	{9, 0x55, false, true},
	{12, 0x57, true, true},
	{14, 0x58, true, true},
}

const (
	audioByte   = 0x46
	rxFlatBit   = 0x02
	extMicBit   = 0x08
	txPostBit   = 0x01
	accType     = 0x52
	accCustom   = 0x80
	accDelay    = 0x53
	pinOut      = 0x80
	pinHigh     = 0x40
	pinDebounce = 0x20
	pinFunc     = 0x1f
)

// Accessories reads the External Accessories screen.
func (c *Codeplug) Accessories() Accessories {
	a := Accessories{
		Type:         fmt.Sprintf("unknown %#02x", c.img[accType]&^accCustom),
		Custom:       c.img[accType]&accCustom != 0,
		PowerUpDelay: math.Round(float64(c.img[accDelay])*scanTick*10) / 10,
		RXUnmuted:    c.img[audioByte]&rxFlatBit != 0,
		ExtMic:       c.img[audioByte]&extMicBit != 0,
		TXPost:       c.img[audioByte]&txPostBit != 0,
	}
	for name, code := range accTypeCode {
		if c.img[accType]&^accCustom == code {
			a.Type = name
		}
	}
	for _, p := range AccPins {
		b := c.img[p.At]
		pin := Pin{Pin: p.Pin, Output: b&pinOut != 0, Debounce: b&pinDebounce != 0, ActiveHigh: b&pinHigh != 0}
		list := InputFunctions
		if pin.Output {
			list = OutputFunctions
		}
		if f := int(b & pinFunc); f < len(list) {
			pin.Function = list[f]
		} else {
			pin.Function = fmt.Sprintf("unknown %d", f)
		}
		a.Pins = append(a.Pins, pin)
	}
	return a
}

// SetAccessories writes the External Accessories screen. A pin change
// marks the setup custom, as RSS does; choosing another type loads that
// type's preset pins (AccPresets).
func (c *Codeplug) SetAccessories(a Accessories) error {
	if err := c.notOnRepeater("External Accessories"); err != nil {
		return err
	}
	if c.Model.Product == Portable {
		return errors.New("a portable (P1225) has no External Accessories screen (RSS greys it)")
	}
	old := c.Accessories()
	code := c.img[accType] &^ accCustom // kept, even one not understood
	if a.Type != old.Type {
		var ok bool
		if code, ok = accTypeCode[a.Type]; !ok {
			return fmt.Errorf("accessory type %q: RSS offers %v", a.Type, AccTypes)
		}
	}
	if len(a.Pins) != len(AccPins) {
		return fmt.Errorf("give all %d accessory pins", len(AccPins))
	}
	var pins [6]byte
	for i, p := range AccPins {
		q := a.Pins[i]
		if q.Pin != p.Pin {
			return fmt.Errorf("pin %d is not where pin %d belongs", q.Pin, p.Pin)
		}
		if q.Output && !p.CanOutput || !q.Output && !p.CanInput {
			return fmt.Errorf("pin %d cannot be an %s", p.Pin, map[bool]string{true: "output", false: "input"}[q.Output])
		}
		list := InputFunctions
		if q.Output {
			list = OutputFunctions
		}
		f := slices.Index(list, q.Function)
		if f < 0 {
			return fmt.Errorf("pin %d: %q is not an %s function (%v)", p.Pin, q.Function,
				map[bool]string{true: "output", false: "input"}[q.Output], list)
		}
		b := byte(f)
		if q.Output {
			b |= pinOut
		} else if q.Debounce {
			b |= pinDebounce
		}
		if q.ActiveHigh {
			b |= pinHigh
		}
		pins[i] = b
	}
	delay := c.img[accDelay]
	if a.PowerUpDelay != old.PowerUpDelay {
		d := int(math.Floor(a.PowerUpDelay/scanTick + 0.5))
		if a.PowerUpDelay < 0.1 || a.PowerUpDelay > 4.2 {
			return fmt.Errorf("power-up delay %.1f s: RSS allows 0.1–4.2", a.PowerUpDelay)
		}
		delay = byte(d)
	}
	custom := c.img[accType] & accCustom
	if a.Type != old.Type {
		// As RSS: a new type loads its preset into every pin and is no
		// longer custom. Pin changes in the same call are ignored.
		pins = AccPresets[a.Type]
		custom = 0
	} else {
		for i, p := range AccPins {
			if pins[i] != c.img[p.At] {
				custom = accCustom
			}
		}
	}
	for i, p := range AccPins {
		c.img[p.At] = pins[i]
	}
	c.img[accType] = code | custom
	c.img[accDelay] = delay
	au := c.img[audioByte] &^ (rxFlatBit | extMicBit | txPostBit)
	if a.RXUnmuted {
		au |= rxFlatBit
	}
	if a.ExtMic {
		au |= extMicBit
	}
	if a.TXPost {
		au |= txPostBit
	}
	c.img[audioByte] = au
	c.fixHeader()
	return nil
}

// AccPresets are the pin bytes, in AccPins order, RSS loads for each type
// (from RSS saves ME1, MY8, MY9, MZ1, MZ2).
var AccPresets = map[string][6]byte{
	"General I/O":    {0xc0, 0x00, 0x80, 0x00, 0x00, 0x00},
	"Remote":         {0xc0, 0x00, 0x80, 0x00, 0x00, 0x22}, // pin 14 I/O Hook, debounce
	"Phone Patch":    {0xc0, 0x00, 0x82, 0x00, 0x00, 0x83}, // pin 8 PL/DPL - CSQ Detect, pin 14 CSQ Detect
	"Public Address": {0xc0, 0x00, 0x00, 0x00, 0x00, 0x24}, // pin 8 input, pin 14 Public Address, debounce
}

// AccChanges lists what differs between two External Accessories screens.
func AccChanges(a, b Accessories) []string {
	var out []string
	add := func(label string, x, y any) {
		if fmt.Sprint(x) != fmt.Sprint(y) {
			out = append(out, fmt.Sprintf("%s: %v -> %v", label, x, y))
		}
	}
	add("Acc external", a.Type, b.Type)
	add("Power-up delay", fmt.Sprintf("%.1f s", a.PowerUpDelay), fmt.Sprintf("%.1f s", b.PowerUpDelay))
	add("Accessory RX audio", map[bool]string{true: "Unmuted/Flat", false: "Muted/De-emphasized"}[a.RXUnmuted],
		map[bool]string{true: "Unmuted/Flat", false: "Muted/De-emphasized"}[b.RXUnmuted])
	add("External mic", map[bool]string{true: "External Mic. Audio", false: "No External Mic."}[a.ExtMic],
		map[bool]string{true: "External Mic. Audio", false: "No External Mic."}[b.ExtMic])
	add("TX flat audio input", map[bool]string{true: "Post", false: "Pre"}[a.TXPost], map[bool]string{true: "Post", false: "Pre"}[b.TXPost])
	for i := range min(len(a.Pins), len(b.Pins)) {
		if a.Pins[i] != b.Pins[i] {
			add(fmt.Sprintf("Accessory pin %d", a.Pins[i].Pin), a.Pins[i].text(), b.Pins[i].text())
		}
	}
	return out
}

func (p Pin) text() string {
	s := p.Function + ", " + map[bool]string{true: "output", false: "input"}[p.Output]
	if !p.Output && p.Debounce {
		s += ", debounce"
	}
	return s + ", active " + map[bool]string{true: "high", false: "low"}[p.ActiveHigh]
}
