package codeplug

import (
	"errors"
	"fmt"
	"slices"
)

// Battery Options, the P1225's F3 screen (docs/MODELS.md, "P1225
// settings"), decoded from RSS 3.2 saves of two portables.
const (
	batteryByte = 0x59
	battStatus  = 0x80
	battLight   = 0x40
	battTone    = 0x08
	battType    = 0x30 // bits 4–5
	battOffset  = 0x03 // bits 0–1
)

// BatteryTypes, BatteryOffsets and LowBatteries are the screen's choices,
// by code.
var (
	BatteryTypes   = []string{"NiCad", "FM NiCad", "NiMH", "FM NiMH"}
	BatteryOffsets = []string{"0.0", "0.05", "0.10", "0.15"}
	LowBatteries   = []string{"Off", "Light", "Tone", "Lght/Tone"}
)

// battThresholds are the bytes RSS writes at battThresholdAt for each
// battery type, the same on an LCD and an LED portable.
var (
	battThresholdAt = []int{0x52, 0x53, 0x55, 0x56, 0x58}
	battThresholds  = [][5]byte{
		{0x7a, 0x6d, 0x7e, 0x74, 0x92},
		{0x6d, 0x63, 0x79, 0x72, 0x91},
		{0x7b, 0x6e, 0x81, 0x75, 0x92},
		{0x6e, 0x64, 0x7c, 0x73, 0x91},
	}
)

// Battery is the P1225's Battery Options screen.
type Battery struct {
	StatusIndicator bool   `json:"statusIndicator"`
	Type            string `json:"type"`
	Offset          string `json:"offset"` // volts
	LowBattery      string `json:"lowBattery"`
}

var errNotPortable = errors.New("Battery Options are a portable (P1225) screen")

// Battery decodes the Battery Options screen of a portable.
func (c *Codeplug) Battery() (Battery, error) {
	if c.Model.Product != Portable {
		return Battery{}, errNotPortable
	}
	b := c.img[batteryByte]
	low := 0
	if b&battLight != 0 {
		low |= 1
	}
	if b&battTone != 0 {
		low |= 2
	}
	return Battery{
		StatusIndicator: b&battStatus != 0,
		Type:            BatteryTypes[b&battType>>4],
		Offset:          BatteryOffsets[b&battOffset],
		LowBattery:      LowBatteries[low],
	}, nil
}

// SetBattery sets the Battery Options screen. A new battery type also
// writes that type's thresholds, as RSS does. Bits mrss does not know are
// kept; the radio-wide check byte is fixed.
func (c *Codeplug) SetBattery(n Battery) error {
	old, err := c.Battery()
	if err != nil {
		return err
	}
	t := slices.Index(BatteryTypes, n.Type)
	o := slices.Index(BatteryOffsets, n.Offset)
	l := slices.Index(LowBatteries, n.LowBattery)
	switch {
	case t < 0:
		return fmt.Errorf("battery type %q: one of %v", n.Type, BatteryTypes)
	case o < 0:
		return fmt.Errorf("battery offset %q: one of %v", n.Offset, BatteryOffsets)
	case l < 0:
		return fmt.Errorf("low battery %q: one of %v", n.LowBattery, LowBatteries)
	}
	b := c.img[batteryByte] &^ (battStatus | battLight | battTone | battType | battOffset)
	if n.StatusIndicator {
		b |= battStatus
	}
	if l&1 != 0 {
		b |= battLight
	}
	if l&2 != 0 {
		b |= battTone
	}
	c.img[batteryByte] = b | byte(t)<<4 | byte(o)
	if n.Type != old.Type {
		for i, at := range battThresholdAt {
			c.img[at] = battThresholds[t][i]
		}
	}
	c.fixHeader()
	return nil
}

// Fields lists the Battery Options in RSS's screen order.
func (b Battery) Fields() []Field {
	return []Field{
		{"indicator", "Battery status indicator", onOff(b.StatusIndicator)},
		{"type", "Battery type", b.Type},
		{"offset", "Battery offset (V)", b.Offset},
		{"low", "Low battery", b.LowBattery},
	}
}
