package codeplug

import (
	"errors"
	"fmt"
	"slices"
)

// The R1225's Radio Wide screen (General Options), decoded from RSS 3.2
// saves of Motorola's R1225 training archive with one change each
// (docs/MODELS.md, "R1225 settings"). It shares the mobile's header bytes
// but not their meaning: 0x43, the mobile's time-out timer, holds the hang
// time (an R1225 has a timer per mode).
const (
	rptEnByte   = 0x3f // RPT EN button: 0x00 Null/Opt Board Button, 0x05 Repeater Enable
	rptFlags    = 0x42 // 0x80 monitor, 0x40 courtesy beep, 0x20 AND/STD, bits 0–2 operation mode
	rptOpMask   = 0x07
	rptCourtesy = 0x40
	rptHang     = 0x43 // bits 0–2 hang time (s), 0x20 CWID, 0x10 permanent on-hook
	rptHangMask = 0x07
	rptCWID     = 0x20
	rptOnHook   = 0x10
	rptAudio    = 0x46 // 0x80 repeater audio Flat, 0x20 handset, 0x10 internal speaker mute
	rptFlat     = 0x80
	rptMute     = 0x10
	rptDPL      = 0x47 // 0x01 Flat TX DPL polarity
	rptDPLBit   = 0x01
)

// OperationModes are the R1225's Operation Mode choices, by code.
var OperationModes = []string{"Base-Station", "Uni-Directional Repeater", "Bi-Directional Repeater",
	"Linked Repeater", "Repeater w/Ext Controller"}

// RptEnButtons are the RPT EN button's choices; rptEnCode their codes.
var (
	RptEnButtons = []string{"Null/Opt Board Button", "Repeater Enable"}
	rptEnCode    = []byte{0x00, 0x05}
)

// RepeaterWide is the R1225's Radio Wide screen.
type RepeaterWide struct {
	Monitor         bool   `json:"monitor"` // power up in monitor; false is standard
	AndStd          bool   `json:"andStd"`  // unmute/mute AND/STD; false is AND/OR
	Operation       string `json:"operation"`
	AudioFlat       bool   `json:"audioFlat"` // repeater audio mode Flat; false is EIA
	Handset         bool   `json:"handset"`
	CWID            bool   `json:"cwid"` // CWID signalling; its tab is CWIDSettings
	CWIDSettings    *CWID  `json:"cwidSettings,omitempty"`
	CourtesyBeep    bool   `json:"courtesyBeep"`
	PermanentOnHook bool   `json:"permanentOnHook"`
	SpeakerMute     bool   `json:"speakerMute"` // internal speaker mute
	FlatTxDPL       bool   `json:"flatTxDPL"`   // flat TX DPL polarity
	HangTime        int    `json:"hangTime"`    // seconds, 0–7
	RptEnButton     string `json:"rptEnButton"`
	BoardType       string `json:"boardType"`
}

// notOnRepeater refuses a mobile or portable screen on an R1225: RSS
// greys Battery Options, Phone List and Scan there, and gives it its own
// Radio Wide, alias and time-out timer; mrss has not checked its External
// Accessories or Signalling screens against an R1225 save.
func (c *Codeplug) notOnRepeater(what string) error {
	if c.Model.Product == Repeater {
		return fmt.Errorf("%s: not on an R1225 in mrss (see docs/MODELS.md)", what)
	}
	return nil
}

var errNotRepeater = errors.New("this is the R1225's Radio Wide screen; the model is not an R1225")

// RepeaterWide decodes an R1225's Radio Wide screen. A code mrss does not know
// shows as "unknown 0x..", and SetRepeaterWide then refuses to change it.
func (c *Codeplug) RepeaterWide() (RepeaterWide, error) {
	if c.Model.Product != Repeater {
		return RepeaterWide{}, errNotRepeater
	}
	img := c.img
	r := RepeaterWide{
		Monitor: img[rptFlags]&flagMonitor != 0, AndStd: img[rptFlags]&flagAndStd != 0,
		CourtesyBeep: img[rptFlags]&rptCourtesy != 0,
		AudioFlat:    img[rptAudio]&rptFlat != 0, Handset: img[rptAudio]&handsetBit != 0,
		SpeakerMute: img[rptAudio]&rptMute != 0, FlatTxDPL: img[rptDPL]&rptDPLBit != 0,
		CWID: img[rptHang]&rptCWID != 0, PermanentOnHook: img[rptHang]&rptOnHook != 0,
		HangTime: int(img[rptHang] & rptHangMask),
	}
	if r.CWID {
		r.CWIDSettings = c.cwid()
	}
	r.Operation = fmt.Sprintf("unknown %#02x", img[rptFlags]&rptOpMask)
	if op := int(img[rptFlags] & rptOpMask); op < len(OperationModes) {
		r.Operation = OperationModes[op]
	}
	r.RptEnButton = fmt.Sprintf("unknown %#02x", img[rptEnByte])
	if i := slices.Index(rptEnCode, img[rptEnByte]); i >= 0 {
		r.RptEnButton = RptEnButtons[i]
	}
	r.BoardType = fmt.Sprintf("unknown %#02x", img[boardByte])
	if i := slices.Index(boardCode, img[boardByte]); i >= 0 {
		r.BoardType = BoardTypes[i]
	}
	return r, nil
}

// SetRepeaterWide sets an R1225's Radio Wide screen as RSS does, and fixes the
// radio-wide check byte. Turning CWID on adds its area with RSS's defaults
// (then CWIDSettings, if given); turning it off removes the area.
func (c *Codeplug) SetRepeaterWide(n RepeaterWide) error {
	old, err := c.RepeaterWide()
	if err != nil {
		return err
	}
	op := slices.Index(OperationModes, n.Operation)
	en := slices.Index(RptEnButtons, n.RptEnButton)
	bt := slices.Index(BoardTypes, n.BoardType)
	switch {
	case n.Operation != old.Operation && op < 0:
		return fmt.Errorf("operation mode %q: one of %v", n.Operation, OperationModes)
	case n.RptEnButton != old.RptEnButton && en < 0:
		return fmt.Errorf("RPT EN button %q: one of %v", n.RptEnButton, RptEnButtons)
	case n.BoardType != old.BoardType && bt < 0:
		return fmt.Errorf("option board type %q: one of %v", n.BoardType, BoardTypes)
	case n.HangTime < 0 || n.HangTime > 7:
		return fmt.Errorf("repeater hang time %d s: RSS offers 0–7", n.HangTime)
	}
	before := append([]byte(nil), c.img...)
	var cw *CWID
	if n.CWID {
		cw = n.CWIDSettings
		if cw == nil {
			d := CWIDDefault()
			cw = &d
		}
	}
	if err := c.setCWID(cw); err != nil {
		copy(c.img, before)
		return err
	}
	img := c.img

	set := func(at int, bit byte, on bool) {
		img[at] &^= bit
		if on {
			img[at] |= bit
		}
	}
	set(rptFlags, flagMonitor, n.Monitor)
	set(rptFlags, flagAndStd, n.AndStd)
	set(rptFlags, rptCourtesy, n.CourtesyBeep)
	if n.Operation != old.Operation {
		img[rptFlags] = img[rptFlags]&^rptOpMask | byte(op)
		// RSS zeroes the accessory power-up delay for Base-Station, and
		// puts back 9 (0.15 s, its default) when leaving it.
		switch {
		case op == 0:
			img[accDelay] = 0
		case old.Operation == OperationModes[0]:
			img[accDelay] = 9
		}
	}
	set(rptAudio, rptFlat, n.AudioFlat)
	set(rptAudio, handsetBit, n.Handset)
	set(rptAudio, rptMute, n.SpeakerMute)
	set(rptDPL, rptDPLBit, n.FlatTxDPL)
	set(rptHang, rptOnHook, n.PermanentOnHook)
	set(rptHang, rptCWID, n.CWID)
	img[rptHang] = img[rptHang]&^rptHangMask | byte(n.HangTime)
	if n.RptEnButton != old.RptEnButton {
		img[rptEnByte] = rptEnCode[en]
	}
	if n.BoardType != old.BoardType {
		img[boardByte] = boardCode[bt]
	}
	c.fixHeader()
	return nil
}

// Fields lists the R1225 Radio Wide settings in RSS's screen order.
func (r RepeaterWide) Fields() []Field {
	pick := func(b bool, yes, no string) string {
		if b {
			return yes
		}
		return no
	}
	return []Field{
		{"powerup", "Power-up mode", pick(r.Monitor, "Monitor", "Standard")},
		{"unmute", "Unmute/mute type", pick(r.AndStd, "AND/STD", "AND/OR")},
		{"operation", "Operation mode", r.Operation},
		{"audio", "Repeater audio mode", pick(r.AudioFlat, "Flat", "EIA")},
		{"handset", "Handset enable", onOff(r.Handset)},
		{"cwid", "CWID signalling", onOff(r.CWID)},
		{"courtesy", "Courtesy over beep", onOff(r.CourtesyBeep)},
		{"onhook", "Permanent on-hook", onOff(r.PermanentOnHook)},
		{"speakermute", "Internal speaker mute", onOff(r.SpeakerMute)},
		{"flatdpl", "Flat TX DPL polarity", onOff(r.FlatTxDPL)},
		{"hang", "Repeater hang time", fmt.Sprintf("%d s", r.HangTime)},
		{"rpten", "RPT EN button", r.RptEnButton},
		{"board", "Option board type", r.BoardType},
	}
}
