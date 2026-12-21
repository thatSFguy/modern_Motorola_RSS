package codeplug

import (
	"bytes"
	"testing"
)

// portable is the bench image with a P94ZPD90C2AA's model bytes, so mrss
// reads it as a P1225 (synthetic: no RSS save involved; see
// TestP1225MatchesRSS for those).
func portable(t *testing.T) ([]byte, *Codeplug) {
	t.Helper()
	img := benchImage(t)
	img[0x0a], img[0x0b], img[0x0c] = 0x0d, 0x0d, '2'
	img[0x12] -= sum(img[:0x13])
	c, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	if c.Model.Product != Portable {
		t.Fatalf("model %s", c.Model.Number)
	}
	return img, c
}

func TestPortableOptions(t *testing.T) {
	img, c := portable(t)
	o := c.Modes()[0].ModeOptions
	if o.BatterySaver == "" || o.Local {
		t.Fatalf("decoded %+v", o)
	}
	o.VOX, o.BatterySaver = true, "Long"
	o.BusyInhibit = true // RSS turns it off with the battery saver
	if err := c.SetOptions(0, o); err != nil {
		t.Fatal(err)
	}
	got := c.Modes()[0].ModeOptions
	if !got.VOX || got.BatterySaver != "Long" || got.BusyInhibit {
		t.Errorf("after set: %+v", got)
	}
	if _, err := Parse(img); err != nil {
		t.Error(err)
	}
	got.BusyInhibit = true
	if c.SetOptions(0, got) == nil {
		t.Error("busy inhibit accepted with the battery saver on")
	}
	got.BusyInhibit, got.Local = false, true
	if c.SetOptions(0, got) == nil {
		t.Error("Local/Distance accepted on a portable")
	}
	got.Local, got.BatterySaver = false, "Sometimes"
	if c.SetOptions(0, got) == nil {
		t.Error("an unknown battery saver accepted")
	}

	m := benchC(t)
	mo := m.Modes()[0].ModeOptions
	mo.VOX = true
	if m.SetOptions(0, mo) == nil {
		t.Error("VOX accepted on a mobile")
	}
}

func TestScanChannel(t *testing.T) {
	_, c := portable(t)
	n := len(c.Modes())
	if n < 2 {
		t.Fatalf("%d modes", n)
	}
	for i := 0; i < n-1; i++ {
		if err := c.SetScanChannel(i); err != nil {
			t.Fatal(err)
		}
	}
	if !c.Modes()[0].Scan || c.Modes()[n-1].Scan {
		t.Error("scan flags")
	}
	if c.SetScanChannel(n-1) == nil {
		t.Error("the last Conventional channel was made Scan")
	}
	if c.SetSquelch(0, Squelch{Type: "CSQ"}, Squelch{Type: "CSQ"}) == nil {
		t.Error("squelch set on a Scan channel")
	}
	if err := c.SetFreq(0, 450_000_000, 450_000_000); err != nil {
		t.Fatal(err)
	}
	if c.Modes()[0].Scan {
		t.Error("SetFreq left a Scan channel")
	}
	if benchC(t).SetScanChannel(0) == nil {
		t.Error("Scan channel accepted on a mobile")
	}
	img := benchImage(t)
	img[0x0a], img[0x0b], img[0x0c] = 0x0e, 0x10, '2' // P93ZRC90A2AA: 2 channels
	img[0x12] -= sum(img[:0x13])
	a, err := Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	if a.SetScanChannel(0) == nil {
		t.Error("Scan channel accepted on a 2-channel P1225")
	}
	if a.ScanAvailable() || a.SetScan(a.Scan()) == nil || a.SetAccessories(a.Accessories()) == nil {
		t.Error("Scan screen or External Accessories offered on a portable")
	}
}

func TestPortableRadioWide(t *testing.T) {
	img, c := portable(t)
	before := append([]byte(nil), img...)
	w := c.RadioWide()
	if !w.Portable || w.Channels != 0 || w.ScanButton != "" || w.Accessories == "" {
		t.Fatalf("decoded %+v", w)
	}
	w.Accessories, w.VoxBeep, w.ButtonA = "Speaker Mic", !w.VoxBeep, "Mem"
	if err := c.SetRadioWide(w); err != nil {
		t.Fatal(err)
	}
	got := c.RadioWide()
	if got.Accessories != "Speaker Mic" || got.VoxBeep != w.VoxBeep || got.ButtonA != "Mem" {
		t.Errorf("after set: %+v", got)
	}
	// Only the button, the two settings' bits and the check byte moved.
	for i := range img {
		switch i {
		case buttonA, flagsByte, handsetB, headerCheck:
		default:
			if img[i] != before[i] {
				t.Errorf("byte %#x changed", i)
			}
		}
	}
	if img[flagsByte]^before[flagsByte] != voxBeepBit || img[handsetB]&accMask != 0x10 {
		t.Errorf("0x42 %#x>%#x, 0x46 %#x", before[flagsByte], img[flagsByte], img[handsetB])
	}
	for name, f := range map[string]func(*RadioWide){
		"Scan/NuisDel":  func(w *RadioWide) { w.ButtonB = "Scan/NuisDel" },
		"a mobile list": func(w *RadioWide) { w.ButtonB = "LCD BackLight" },
		"channels":      func(w *RadioWide) { w.Channels = 24 },
		"handset":       func(w *RadioWide) { w.Handset = true },
		"accessories":   func(w *RadioWide) { w.Accessories = "Bluetooth" },
	} {
		w := c.RadioWide()
		f(&w)
		if c.SetRadioWide(w) == nil {
			t.Errorf("%s accepted on a portable", name)
		}
	}
	m := benchC(t)
	mw := m.RadioWide()
	mw.Accessories = "Speaker Mic"
	if m.SetRadioWide(mw) == nil {
		t.Error("accessories accepted on a mobile")
	}
}

func TestBattery(t *testing.T) {
	img, c := portable(t)
	b, err := c.Battery()
	if err != nil {
		t.Fatal(err)
	}
	thresholds := func() []byte { return []byte{img[0x52], img[0x53], img[0x55], img[0x56], img[0x58]} }
	was := thresholds()
	b.StatusIndicator, b.Offset, b.LowBattery = true, "0.15", "Tone"
	if err := c.SetBattery(b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(thresholds(), was) {
		t.Error("thresholds changed without a type change")
	}
	b.Type = "NiMH"
	if err := c.SetBattery(b); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.Battery(); got != b {
		t.Errorf("read back %+v, want %+v", got, b)
	}
	if !bytes.Equal(thresholds(), []byte{0x7b, 0x6e, 0x81, 0x75, 0x92}) {
		t.Errorf("NiMH thresholds % x", thresholds())
	}
	if img[batteryByte]&^0x04 != 0x80|0x08|0x20|0x03 {
		t.Errorf("0x59 is %#x", img[batteryByte])
	}
	if _, err := Parse(img); err != nil {
		t.Error(err)
	}
	b.Offset = "0.2"
	if c.SetBattery(b) == nil {
		t.Error("offset 0.2 accepted")
	}
	if _, err := benchC(t).Battery(); err == nil {
		t.Error("Battery Options on a mobile")
	}
}

func benchC(t *testing.T) *Codeplug {
	t.Helper()
	c, err := Parse(benchImage(t))
	if err != nil {
		t.Fatal(err)
	}
	return c
}
