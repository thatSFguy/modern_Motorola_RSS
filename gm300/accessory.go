package gm300

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	aExt    = 6    // External Accessory, extTypes' index + 1
	aDelay  = 7    // power-up delay
	aCustom = 8    // 0x80 once a pin is changed by hand
	aSum    = 9    // the block's check byte
	aPins   = 0x0a // two bytes a pin, in pinOrder: flags, function

	pinOut      = 0x80
	pinHigh     = 0x40
	pinDebounce = 0x20
)

// pinOrder is the order of the pins in the block; Pins are in RSS's.
var pinOrder = []int{6, 9, 8, 12, 14, 4}

// AccPins are the connector's pins, as RSS lists them.
var AccPins = []int{4, 6, 8, 9, 12, 14}

type pinFunc struct {
	name   string
	out    bool
	code   byte
	preset bool // only an accessory type sets it; RSS does not list it
}

// pinFuncs are the pin functions, in RSS's order.
var pinFuncs = []pinFunc{
	{"NULL 1", false, 0x00, false}, {"Clear To Send", true, 0x06, false}, {"CSQ Detect", true, 0x03, false},
	{"PL/DPL & CSQ Det", true, 0x02, false}, {"External Alarm", true, 0x01, false}, {"NULL 2", true, 0x00, false},
	{"Ext. Call Button", false, 0x19, false}, {"Request To Send", false, 0x18, false}, {"Auto PTT", false, 0x17, false},
	{"Mic Off Hook", false, 0x16, false}, {"Channel Select 5", false, 0x12, false}, {"Channel Select 4", false, 0x11, false},
	{"Channel Select 3", false, 0x10, false}, {"Channel Select 2", false, 0x0f, false}, {"Channel Select 1", false, 0x0e, false},
	{"Special Off Hook", false, 0x0c, false}, {"Rx Audio Mute", false, 0x0b, false}, {"Tx Audio Mute", false, 0x07, false},
	{"TOC Disable", false, 0x04, false}, {"Tx PL Inhibit", false, 0x03, false}, {"Emergency Switch", false, 0x01, false},
	{"PA Switch", false, 0x02, true}, {"Page PTT", false, 0x06, true}, {"Patch Inhibit", true, 0x05, true},
}

// PinFuncs are the functions RSS offers for a pin: pin 4 is an output, 6
// and 9 are inputs, 8 and 12 either; 14 follows the accessory type.
func PinFuncs(pin int) (out []string) {
	for _, f := range pinFuncs {
		if !f.preset && (pin == 8 || pin == 12 || pin == 4 && f.out || (pin == 6 || pin == 9) && !f.out) {
			out = append(out, f.name)
		}
	}
	return out
}

// extTypes are the External Accessory choices, in RSS's order, with the
// twelve pin bytes choosing each one sets.
var extTypes = []struct {
	name string
	pins [12]byte
}{
	{"Public Address", [12]byte{0x00, 0x00, 0x60, 0x01, 0x00, 0x00, 0x00, 0x00, 0x20, 0x02, 0xc0, 0x01}},
	{"Remote", [12]byte{0x00, 0x00, 0x60, 0x01, 0x00, 0x00, 0x00, 0x00, 0x20, 0x16, 0xc0, 0x01}},
	{"General I/O", [12]byte{0x00, 0x00, 0x60, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xc0, 0x01}},
	{"Phone Patch", [12]byte{0x00, 0x03, 0x60, 0x01, 0x80, 0x02, 0x80, 0x05, 0x80, 0x03, 0xc0, 0x01}},
	{"Paging Encoder", [12]byte{0x00, 0x06, 0x60, 0x01, 0x00, 0x07, 0x00, 0x03, 0x00, 0x00, 0xc0, 0x01}},
	{"RPB50 Interface", [12]byte{0x00, 0x03, 0x00, 0x00, 0x00, 0x00, 0x80, 0x03, 0x60, 0x16, 0x80, 0x00}},
	{"Radius RICK-Tx", [12]byte{0x40, 0x00, 0x60, 0x01, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0xc0, 0x00}},
	{"Radius RICK-Rx", [12]byte{0x40, 0x00, 0x60, 0x01, 0x80, 0x02, 0x40, 0x00, 0x40, 0x00, 0xc0, 0x01}},
	{"Community PA", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x20, 0x02, 0xc0, 0x03}},
	{"Community Rmt", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x20, 0x16, 0xc0, 0x03}},
	{"Phn Base PA-Tx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x20, 0x02, 0xc0, 0x03}},
	{"Phn Base PA-Rx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x80, 0x02, 0x20, 0x02, 0xc0, 0x03}},
	{"Phn Base Rmt-Tx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x20, 0x16, 0xc0, 0x03}},
	{"Phn Base Rmt-Rx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x80, 0x02, 0x20, 0x16, 0xc0, 0x03}},
	{"Phn Rmt PA-Tx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x20, 0x02, 0xc0, 0x00}},
	{"Phn Rmt PA-Rx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x80, 0x02, 0x20, 0x02, 0xc0, 0x03}},
	{"Phn Rmt Rmt-Tx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x20, 0x16, 0xc0, 0x00}},
	{"Phn Rmt Rmt-Rx", [12]byte{0x40, 0x00, 0x40, 0x00, 0x40, 0x00, 0x80, 0x02, 0x40, 0x00, 0xc0, 0x03}},
}

// ExtTypes are the External Accessory choices, in RSS's order.
func ExtTypes() (out []string) {
	for _, e := range extTypes {
		out = append(out, e.name)
	}
	return out
}

// AccPin is one pin of the accessory connector.
type AccPin struct {
	Pin      int
	Function string
	Output   bool // follows the function
	Debounce bool
	High     bool // Active Level
}

// Accessory is the Accessory Connector screen.
type Accessory struct {
	External string  // one of ExtTypes
	Custom   bool    // a pin was changed by hand since the type was chosen
	Delay    float64 // Power-Up Delay, seconds, 0-4.301 in steps of 0.017
	Pins     []AccPin
}

// Accessory reads the accessory connector's settings.
func (a *Archive) Accessory() (Accessory, error) {
	_, b, err := a.accBlock()
	if err != nil {
		return Accessory{}, err
	}
	if b[aExt] < 1 || int(b[aExt]) > len(extTypes) {
		return Accessory{}, fmt.Errorf("external accessory %#02x is not known", b[aExt])
	}
	out := Accessory{External: extTypes[b[aExt]-1].name, Custom: b[aCustom]&0x80 != 0, Delay: delaySeconds(b[aDelay])}
	for _, pin := range AccPins {
		p := b[pinAt(pin):]
		v := AccPin{Pin: pin, Output: p[0]&pinOut != 0, Debounce: p[0]&pinDebounce != 0, High: p[0]&pinHigh != 0}
		for _, f := range pinFuncs {
			if f.out == v.Output && f.code == p[1] {
				v.Function = f.name
			}
		}
		if v.Function == "" {
			v.Function = fmt.Sprintf("? (%#02x)", p[1])
		}
		out.Pins = append(out.Pins, v)
	}
	return out, nil
}

// SetExternal chooses the external accessory. Like RSS, it sets every pin
// to that type's, clears Custom and puts the delay back to 0.187 s.
func (a *Archive) SetExternal(name string) error {
	_, b, err := a.accBlock()
	if err != nil {
		return err
	}
	for i, e := range extTypes {
		if e.name == name {
			b[aExt], b[aDelay] = byte(i+1), defaultDelay
			b[aCustom] &^= 0x80
			copy(b[aPins:], e.pins[:])
			setSum(b, aSum)
			return nil
		}
	}
	return fmt.Errorf("external accessory %q: want one of %s", name, strings.Join(ExtTypes(), ", "))
}

// SetDelay sets the power-up delay; RSS steps it by 0.017 s.
func (a *Archive) SetDelay(s float64) error {
	_, b, err := a.accBlock()
	if err != nil {
		return err
	}
	n := math.Round(s / delayStep)
	if !(n >= 0 && n <= 253) || math.Abs(s-n*delayStep) > 0.0005 {
		return fmt.Errorf("power-up delay %v s: want 0 to 4.301 in steps of 0.017", s)
	}
	b[aDelay] = byte(n) + 1
	setSum(b, aSum)
	return nil
}

// SetPin changes one pin (p.Output is ignored: it follows the function).
// Any change sets Custom, which RSS clears only when a type is chosen.
func (a *Archive) SetPin(p AccPin) error {
	_, b, err := a.accBlock()
	if err != nil {
		return err
	}
	i := pinAt(p.Pin)
	if i < 0 {
		return fmt.Errorf("pin %d: want one of %v", p.Pin, AccPins)
	}
	old, err := a.Accessory()
	if err != nil {
		return err
	}
	flags, code := b[i]&pinOut, b[i+1]
	for _, o := range old.Pins {
		if o.Pin != p.Pin || o.Function == p.Function {
			continue
		}
		if !slices.Contains(PinFuncs(p.Pin), p.Function) {
			if p.Pin == 14 {
				return errors.New("pin 14's function follows the external accessory")
			}
			return fmt.Errorf("pin %d: function %q: want one of %s", p.Pin, p.Function, strings.Join(PinFuncs(p.Pin), ", "))
		}
		for _, f := range pinFuncs {
			if f.name == p.Function {
				code = f.code
				flags = 0
				setBits(&flags, pinOut, f.out)
			}
		}
	}
	setBits(&flags, pinDebounce, p.Debounce)
	setBits(&flags, pinHigh, p.High)
	if b[i] == flags && b[i+1] == code {
		return nil
	}
	b[i], b[i+1] = flags, code
	b[aCustom] |= 0x80
	setSum(b, aSum)
	return nil
}

const (
	delayStep    = 0.017
	defaultDelay = 0x0c // 0.187 s
)

func delaySeconds(v byte) float64 { return math.Round(float64(int(v)-1)*17) / 1000 }

func (a *Archive) accBlock() (int, []byte, error) {
	at, b, err := a.block(slotAcc, typeAcc, accLen)
	if err != nil {
		err = fmt.Errorf("accessory connector: %w", err)
	}
	return at, b, err
}

func pinAt(pin int) int {
	for i, p := range pinOrder {
		if p == pin {
			return aPins + 2*i
		}
	}
	return -1
}
