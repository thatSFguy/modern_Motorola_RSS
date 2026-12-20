package codeplug

import (
	"errors"
	"fmt"
	"slices"
)

// Radio Wide (RSS's F2 screen), decoded by changing one field at a time
// in RSS 3.2 and diffing the archives it saved (docs/CODEPLUG.md).
const (
	scanByte   = 0x3e // Scan button
	buttonA    = 0x3f // option buttons A, B, C: one code each
	flagsByte  = 0x42
	handsetB   = 0x46
	scanProgB  = 0x49
	boardByte  = 0x5a
	handsetBit = 0x20
	scanProg   = 0x10 // in 0x49: the Scan button also programs the scan list
	scanCode   = 0x85
	mooisTwo   = 0x40
)

// Bits of byte 0x42. 0x02 is not known and is kept as it is.
const (
	flag24Channels = 0x01
	flagTalkCSQ    = 0x04
	flagAmber      = 0x08
	flagStartHigh  = 0x10
	flagAndStd     = 0x20
	flagRekey      = 0x40
	flagMonitor    = 0x80
)

// Option button functions, in RSS's list order, with their codes.
var Buttons = []string{"Null/Opt Board Button", "Local/Distance", "Talkaround",
	"Volume Set", "Mon/VolSet", "Hi/Low Power", "Phone Repertoire", "LCD BackLight"}

var buttonCode = map[string]byte{
	"Null/Opt Board Button": 0x00, "Volume Set": 0x04, "LCD BackLight": 0x08,
	"Talkaround": 0x09, "Local/Distance": 0x0a, "Phone Repertoire": 0x0c,
	"Hi/Low Power": 0x12, "Mon/VolSet": 0x83,
}

// PortableButtons are a portable's (P1225) option button choices, in RSS's
// list order; portableButtonCode their codes. Scan/NuisDel has no code
// yet: RSS would not save it without a scan list, so mrss does not set it.
var PortableButtons = []string{"Null/Opt Board Button", "Talkaround", "Opt Board Disable", "Volume Set",
	"Mon/VolSet", "Hi/Low Power", "Tight/Loose Squelch", "Nuisance Delete", "Scan/NuisDel", "Mem"}

var portableButtonCode = map[string]byte{
	"Null/Opt Board Button": 0x00, "Talkaround": 0x09, "Opt Board Disable": 0x0e, "Volume Set": 0x04,
	"Mon/VolSet": 0x83, "Hi/Low Power": 0x12, "Tight/Loose Squelch": 0x11, "Nuisance Delete": 0x06, "Mem": 0x0d,
}

// PortableAccessories are a portable's Accessories choices, by code (0x46 bits
// 4–5). On a mobile, bit 0x20 of that byte is Handset.
var PortableAccessories = []string{"Auto Sense", "Speaker Mic", "Headset Only"}

const (
	accMask    = 0x30 // handsetB, portable
	voxBeepBit = 0x01 // flagsByte, portable: VOX SideVoice Beep Side (a mobile's 24 channels)
)

// ScanButtons are the Scan button's choices, in RSS's list order.
var ScanButtons = []string{"Scan/NuisDel", "Scan/NuisDel/Prog", "Null/Opt Board Button"}

// BoardTypes are the option board types; MOOIS 2.0 needs Full Serial.
var BoardTypes = []string{"None", "Simple SelCall", "Simple Decoder Code", "Full Serial Interface"}

var boardCode = []byte{0x00, 0x01, 0x02, 0x13}

// RadioWide is the F2 screen. Portable Options do not apply to a mobile.
type RadioWide struct {
	ButtonA       string `json:"buttonA"`
	ButtonB       string `json:"buttonB"`
	ButtonC       string `json:"buttonC"`
	ScanButton    string `json:"scanButton"`
	AndStd        bool   `json:"andStd"`    // unmute/mute AND/STD; false is AND/OR
	StartHigh     bool   `json:"startHigh"` // start-up power Hi (needs a Hi/Low Power button)
	TOT           int    `json:"tot"`       // seconds, 0–255
	TOTRekey      bool   `json:"totRekey"`
	TalkaroundCSQ bool   `json:"talkaroundCSQ"` // needs a Talkaround button
	Handset       bool   `json:"handset"`
	Green         bool   `json:"green"` // display colour; false is amber
	Channels      int    `json:"channels"`
	Monitor       bool   `json:"monitor"` // power up in monitor; false is standard
	MOOIS2        bool   `json:"moois2"`  // option board protocol MOOIS 2.0; false is 1.0
	BoardType     string `json:"boardType"`
	// A portable (P1225): RSS greys the mobile options (scan button,
	// start-up power, handset, colour, channels), and shows VOX SideVoice
	// and Accessories instead. Channels is 0 and ScanButton empty there.
	Portable    bool   `json:"portable,omitempty"`
	VoxBeep     bool   `json:"voxBeep,omitempty"` // VOX SideVoice Beep Side; false is Voice Side
	Accessories string `json:"accessories,omitempty"`
}

func buttonName(b byte) string { return codeName(buttonCode, b) }

func codeName(codes map[string]byte, b byte) string {
	for n, c := range codes {
		if c == b {
			return n
		}
	}
	return fmt.Sprintf("unknown %#02x", b)
}

// RadioWide decodes the F2 screen. A code mrss does not know shows as
// "unknown 0x..", and SetRadioWide then refuses to change that field.
func (c *Codeplug) RadioWide() RadioWide {
	img := c.img
	f := img[flagsByte]
	w := RadioWide{
		ButtonA: buttonName(img[buttonA]), ButtonB: buttonName(img[buttonA+1]), ButtonC: buttonName(img[buttonA+2]),
		AndStd: f&flagAndStd != 0, StartHigh: f&flagStartHigh != 0, TOT: int(img[totByte]),
		TOTRekey: f&flagRekey != 0, TalkaroundCSQ: f&flagTalkCSQ != 0, Handset: img[handsetB]&handsetBit != 0,
		Green: f&flagAmber == 0, Channels: 20, Monitor: f&flagMonitor != 0,
		MOOIS2: img[boardByte]&mooisTwo != 0,
	}
	if f&flag24Channels != 0 {
		w.Channels = 24
	}
	switch {
	case img[scanByte] == 0:
		w.ScanButton = ScanButtons[2]
	case img[scanByte] == scanCode && img[scanProgB]&scanProg != 0:
		w.ScanButton = ScanButtons[1]
	case img[scanByte] == scanCode:
		w.ScanButton = ScanButtons[0]
	default:
		w.ScanButton = fmt.Sprintf("unknown %#02x", img[scanByte])
	}
	w.BoardType = fmt.Sprintf("unknown %#02x", img[boardByte]&^mooisTwo)
	if i := slices.Index(boardCode, img[boardByte]&^mooisTwo); i >= 0 {
		w.BoardType = BoardTypes[i]
	}
	if c.Model.Product == Portable {
		w.Portable = true
		w.ButtonA = codeName(portableButtonCode, img[buttonA])
		w.ButtonB = codeName(portableButtonCode, img[buttonA+1])
		w.ButtonC = codeName(portableButtonCode, img[buttonA+2])
		w.ScanButton, w.Channels, w.Handset = "", 0, false
		w.VoxBeep = f&voxBeepBit != 0
		w.Accessories = fmt.Sprintf("unknown %#02x", img[handsetB]&accMask)
		if a := int(img[handsetB]&accMask) >> 4; a < len(PortableAccessories) {
			w.Accessories = PortableAccessories[a]
		}
	}
	return w
}

// SetRadioWide sets the F2 screen, with the rules RSS enforces, and fixes
// the radio-wide check byte. Bits mrss does not know are kept.
func (c *Codeplug) SetRadioWide(w RadioWide) error {
	if err := c.notOnRepeater("the mobile Radio Wide screen (an R1225 has its own: SetRepeaterWide)"); err != nil {
		return err
	}
	old := c.RadioWide()
	portable := old.Portable
	codes := buttonCode
	if portable {
		codes = portableButtonCode
		if w.ScanButton != old.ScanButton || w.StartHigh != old.StartHigh || w.Handset != old.Handset ||
			w.Green != old.Green || w.Channels != old.Channels {
			return errors.New("a portable has no scan button, start-up power, handset, display colour or channel count setting (RSS greys the mobile options)")
		}
		if w.Accessories != old.Accessories && !slices.Contains(PortableAccessories, w.Accessories) {
			return fmt.Errorf("accessories: %q is not a choice", w.Accessories)
		}
	} else if w.VoxBeep || w.Accessories != "" {
		return errors.New("VOX SideVoice and Accessories are portable (P1225) settings")
	}
	btn := []string{w.ButtonA, w.ButtonB, w.ButtonC}
	was := []string{old.ButtonA, old.ButtonB, old.ButtonC}
	for i, b := range btn {
		if b == was[i] {
			continue
		}
		if portable && b == "Scan/NuisDel" {
			return fmt.Errorf("option button %c: mrss does not know Scan/NuisDel's code yet; use RSS", 'A'+i)
		}
		if _, ok := codes[b]; !ok {
			return fmt.Errorf("option button %c: %q is not a choice", 'A'+i, b)
		}
	}
	for i := range btn {
		for j := i + 1; j < len(btn); j++ {
			if btn[i] == btn[j] && btn[i] != Buttons[0] {
				return fmt.Errorf("option buttons %c and %c are both %s: only %s may repeat", 'A'+i, 'A'+j, btn[i], Buttons[0])
			}
		}
	}
	if !portable && w.StartHigh && !slices.Contains(btn, "Hi/Low Power") {
		return errors.New("start-up power Hi needs an option button set to Hi/Low Power")
	}
	if w.TalkaroundCSQ && !slices.Contains(btn, "Talkaround") {
		return errors.New("Talkaround CSQ needs an option button set to Talkaround")
	}
	if w.ScanButton != old.ScanButton && !slices.Contains(ScanButtons, w.ScanButton) {
		return fmt.Errorf("scan button: %q is not a choice", w.ScanButton)
	}
	if w.TOT < 0 || w.TOT > 255 {
		return fmt.Errorf("time-out timer %d s: RSS allows 0–255", w.TOT)
	}
	if !portable && w.Channels != 20 && w.Channels != 24 {
		return fmt.Errorf("maximum channels %d: 20 or 24", w.Channels)
	}
	if w.MOOIS2 {
		w.BoardType = BoardTypes[3] // RSS fixes the type at Full Serial
	}
	bi := slices.Index(BoardTypes, w.BoardType)
	if w.BoardType != old.BoardType && bi < 0 {
		return fmt.Errorf("option board type: %q is not a choice", w.BoardType)
	}

	hadTA, wantTA := slices.Contains(was, "Talkaround"), slices.Contains(btn, "Talkaround")
	if wantTA && !hadTA {
		if err := c.addTalkaround(); err != nil { // checks room before changing anything
			return err
		}
	} else if hadTA && !wantTA {
		c.removeTalkaround()
	}
	img := c.img
	for i, b := range btn {
		if b != was[i] {
			img[buttonA+i] = codes[b]
		}
	}
	if w.ScanButton != old.ScanButton {
		img[scanByte] = scanCode
		img[scanProgB] &^= scanProg
		switch w.ScanButton {
		case ScanButtons[1]:
			img[scanProgB] |= scanProg
		case ScanButtons[2]:
			img[scanByte] = 0
		}
	}
	type flag struct {
		on  bool
		bit byte
	}
	flags := []flag{{w.TalkaroundCSQ, flagTalkCSQ}, {w.AndStd, flagAndStd}, {w.TOTRekey, flagRekey}, {w.Monitor, flagMonitor}}
	if portable { // the mobile options' bits are kept as they are
		flags = append(flags, flag{w.VoxBeep, voxBeepBit})
	} else {
		flags = append(flags, flag{w.Channels == 24, flag24Channels}, flag{!w.Green, flagAmber}, flag{w.StartHigh, flagStartHigh})
	}
	f := img[flagsByte]
	for _, b := range flags {
		f &^= b.bit
		if b.on {
			f |= b.bit
		}
	}
	img[flagsByte] = f
	img[totByte] = byte(w.TOT)
	if portable {
		if a := slices.Index(PortableAccessories, w.Accessories); a >= 0 {
			img[handsetB] = img[handsetB]&^accMask | byte(a)<<4
		}
	} else {
		img[handsetB] &^= handsetBit
		if w.Handset {
			img[handsetB] |= handsetBit
		}
	}
	if w.BoardType != old.BoardType || w.MOOIS2 != old.MOOIS2 {
		img[boardByte] = boardCode[bi]
		if w.MOOIS2 {
			img[boardByte] |= mooisTwo
		}
	}
	c.fixHeader()
	return nil
}

func (c *Codeplug) fixHeader() {
	c.img[headerCheck] = 0
	c.img[headerCheck] = -sum(c.img[headerStart:firstBlock])
}

// Field is one Radio Wide setting in words, as RSS labels it. Key is the
// name `mrss radiowide` takes.
type Field struct{ Key, Label, Value string }

func onOff(b bool) string { return map[bool]string{true: "on", false: "off"}[b] }

// Fields lists the settings in RSS's screen order.
func (w RadioWide) Fields() []Field {
	pick := func(b bool, yes, no string) string {
		if b {
			return yes
		}
		return no
	}
	if w.Portable {
		return []Field{
			{"a", "Option button A", w.ButtonA},
			{"b", "Option button B", w.ButtonB},
			{"c", "Option button C", w.ButtonC},
			{"unmute", "Unmute/mute type", pick(w.AndStd, "AND/STD", "AND/OR")},
			{"tot", "Time-out timer", fmt.Sprintf("%d s", w.TOT)},
			{"rekey", "TOT rekey delay", onOff(w.TOTRekey)},
			{"csq", "Talkaround CSQ", onOff(w.TalkaroundCSQ)},
			{"sidevoice", "VOX sidevoice", pick(w.VoxBeep, "Beep Side", "Voice Side")},
			{"accessories", "Accessories", w.Accessories},
			{"powerup", "Power-up mode", pick(w.Monitor, "Monitor", "Standard")},
			{"protocol", "Option board protocol", pick(w.MOOIS2, "MOOIS 2.0", "MOOIS 1.0")},
			{"board", "Option board type", w.BoardType},
		}
	}
	return []Field{
		{"a", "Option button A", w.ButtonA},
		{"b", "Option button B", w.ButtonB},
		{"c", "Option button C", w.ButtonC},
		{"scan", "Scan button", w.ScanButton},
		{"unmute", "Unmute/mute type", pick(w.AndStd, "AND/STD", "AND/OR")},
		{"startup", "Start-up power", pick(w.StartHigh, "Hi", "Low")},
		{"tot", "Time-out timer", fmt.Sprintf("%d s", w.TOT)},
		{"rekey", "TOT rekey delay", onOff(w.TOTRekey)},
		{"csq", "Talkaround CSQ", onOff(w.TalkaroundCSQ)},
		{"handset", "Handset", onOff(w.Handset)},
		{"color", "Display colour", pick(w.Green, "Green", "Amber")},
		{"channels", "Maximum channels", fmt.Sprint(w.Channels)},
		{"powerup", "Power-up mode", pick(w.Monitor, "Monitor", "Standard")},
		{"protocol", "Option board protocol", pick(w.MOOIS2, "MOOIS 2.0", "MOOIS 1.0")},
		{"board", "Option board type", w.BoardType},
	}
}

// Changes lists what differs from a to b, in words.
func Changes(a, b RadioWide) []string {
	var out []string
	fa, fb := a.Fields(), b.Fields()
	for i := range fa {
		if fa[i].Value != fb[i].Value {
			out = append(out, fmt.Sprintf("%s: %s -> %s", fa[i].Label, fa[i].Value, fb[i].Value))
		}
	}
	return out
}
