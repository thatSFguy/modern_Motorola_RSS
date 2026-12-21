package gm300

import (
	"bytes"
	"testing"
)

// synthetic is a made-up archive with the blocks the screens need: one
// mode, a signalling system, scan options and an accessory connector.
func synthetic(t *testing.T) *Archive {
	t.Helper()
	a := new(Archive)
	for i := imageBase; i < Size; i++ {
		a.Image[i] = 0xff
	}
	at := imageBase
	put := func(slot, sumAt int, b ...byte) {
		copy(a.Image[at:], b)
		setSum(a.Image[at:at+len(b)], sumAt)
		a.setSlot(slot, at-imageBase+radioBase)
		at += len(b)
	}
	put(slotModes, 2, append([]byte{0x2f, 1, 0, 1}, make([]byte, 17)...)...)
	put(slotSig, 2, append([]byte{0x5a, 1, 0, sysMDC, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xe0}, make([]byte, 11)...)...)
	put(slotScan, scanLen-1, typeScan, 0x43, 54, 156, 0xff, 0x10, 0, 0, 0, 0, 0xff, 0xff, 0)
	put(slotAcc, aSum, append([]byte{typeAcc, 6, 0, 0, 0, 0, 1, defaultDelay, 0, 0}, extTypes[0].pins[:]...)...)
	a.Image[rwOpts2], a.Image[rwEmergency] = 0xe0, 0x80
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	copy(a.Image[timersAt:], []byte{0x56, 17, 0, 7, 7, 0, 0, 0, 0, 0, 0, 0x24, 4, 0, 0, 15, 0})
	setSum(a.Image[timersAt:timersAt+timersLen], 2)
	return a
}

// TestShiftMovesLists: the two lists that other signalling than MDC-1200
// uses, whose addresses are in the block of timers, move with the blocks.
func TestShiftMovesLists(t *testing.T) {
	a := synthetic(t)
	a.Image[modelAt], a.Image[familyAt], a.Image[bandAt] = 0x93, 0x1b, 0x49
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	at := a.slot(slotAcc) - radioBase + imageBase + accLen
	l1, l2 := []byte{0x57, 1, 0, 0x11, 0xff, 0xff, 0xff, 6, 0x77}, []byte{0x58, 1, 0, 0x95, 0xff, 0xff, 0xff, 0x0a, 0x80, 0x80, 0, 0, 0}
	copy(a.Image[at:], l1)
	copy(a.Image[at+len(l1):], l2)
	a.setSlot(slotList1, at-imageBase+radioBase)
	a.setSlot(slotList2, at+len(l1)-imageBase+radioBase)
	setSum(a.Image[timersAt:timersAt+timersLen], 2)
	check := func(what string) {
		t.Helper()
		for _, c := range []struct {
			slot int
			want []byte
		}{{slotList1, l1}, {slotList2, l2}} {
			p := a.slot(c.slot) - radioBase + imageBase
			if !bytes.Equal(a.Image[p:p+len(c.want)], c.want) {
				t.Errorf("%s: the list of slot %#x is lost: % x", what, c.slot, a.Image[p:p+len(c.want)])
			}
		}
		if _, err := a.SigWide(); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	for _, s := range []struct {
		what string
		do   func() error
	}{{"add mode", func() error { return a.AddMode(1, 1, 2) }}, {"add call", a.AddCall}, {"delete mode", func() error { return a.DeleteMode(1) }},
		{"delete call", func() error { return a.DeleteCall(0) }}} {
		if err := s.do(); err != nil {
			t.Fatalf("%s: %v", s.what, err)
		}
		check(s.what)
	}
	a.Image[timersAt+3]++ // a block that is wrong already is not mended by accident
	if a.AddMode(1, 1, 2) == nil {
		t.Error("moved the blocks of an archive with a bad timers block")
	}
}

func TestCallList(t *testing.T) {
	a := synthetic(t)
	before := a.Image
	if c, err := a.Calls(); len(c) != 0 || err != nil {
		t.Fatalf("calls: %v %v", c, err)
	}
	for i := 0; i < 3; i++ {
		if err := a.AddCall(); err != nil {
			t.Fatal(err)
		}
	}
	want := Call{Name: 100, System: 1, Revert: 1, StripPL: true, Type: "GROUP", Fleet: "2", ID: "34"}
	if err := a.SetCall(1, want); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteCall(0); err != nil {
		t.Fatal(err)
	}
	c, err := a.Calls()
	if err != nil || len(c) != 2 || c[0] != want || c[1].Name != 3 || c[1].ID != "1111" || !c[1].Acknowledge {
		t.Errorf("calls: %+v %v", c, err)
	}
	if acc, err := a.Accessory(); err != nil || acc.External != "Public Address" {
		t.Errorf("the accessory block after the list moved it: %+v %v", acc, err)
	}
	ok := Call{Name: 1, System: 1, Type: "INDIVIDUAL", ID: "1234"}
	for name, f := range map[string]func(*Call){
		"name 0":           func(c *Call) { c.Name = 0 },
		"name 101":         func(c *Call) { c.Name = 101 },
		"ID 0000":          func(c *Call) { c.ID = "0000" },
		"ID E123":          func(c *Call) { c.ID = "E123" },
		"ID f123":          func(c *Call) { c.ID = "f123" },
		"ID 12":            func(c *Call) { c.ID = "12" },
		"ID 12G4":          func(c *Call) { c.ID = "12G4" },
		"group FF":         func(c *Call) { c.Type, c.Fleet, c.ID = "GROUP", "1", "FF" },
		"fleet 12":         func(c *Call) { c.Type, c.ID = "FLEET", "12" },
		"no type":          func(c *Call) { c.Type = "" },
		"all call ack":     func(c *Call) { c.Type, c.Acknowledge = "ALL CALL", true },
		"revert to mode 2": func(c *Call) { c.Revert = 2 },
		"system 2":         func(c *Call) { c.System = 2 },
	} {
		n, was := ok, a.Image
		f(&n)
		if a.SetCall(0, n) == nil {
			t.Errorf("%s accepted", name)
		}
		if a.Image != was {
			t.Errorf("%s: refused, but the archive changed", name)
		}
	}
	for i := 0; i < 2; i++ {
		if err := a.DeleteCall(0); err != nil {
			t.Fatal(err)
		}
	}
	if a.Image != before {
		t.Error("adding and deleting every entry does not give the archive back")
	}
	if a.DeleteCall(0) == nil || a.SetCall(0, ok) == nil {
		t.Error("an entry that is not there was accepted")
	}
	for i := 0; i < maxCalls; i++ {
		if err := a.AddCall(); err != nil {
			t.Fatal(err)
		}
	}
	if a.AddCall() == nil {
		t.Errorf("entry %d accepted", maxCalls+1)
	}
}

func TestScanAndRadioWide(t *testing.T) {
	a := synthetic(t)
	s := Scan{Priority2: 1, SampleRate: 4.2, OneShotPL: true, Speed: "Fast", HangTime: 0, UserPri2: true}
	if err := a.SetScan(s); err != nil {
		t.Fatal(err)
	}
	if got, err := a.Scan(); got != s || err != nil {
		t.Errorf("scan %+v %v, want %+v", got, err, s)
	}
	was := a.Image
	for name, f := range map[string]func(*Scan){
		"rate 0.4": func(s *Scan) { s.SampleRate = 0.4 }, "rate 4.3": func(s *Scan) { s.SampleRate = 4.3 },
		"rate 1.25": func(s *Scan) { s.SampleRate = 1.25 }, "hang 4.2": func(s *Scan) { s.HangTime = 4.2 },
		"hang -0.1": func(s *Scan) { s.HangTime = -0.1 }, "speed": func(s *Scan) { s.Speed = "fast" },
		"priority 2": func(s *Scan) { s.Priority2 = 2 },
	} {
		n := s
		f(&n)
		if a.SetScan(n) == nil {
			t.Errorf("scan %s accepted", name)
		}
	}
	if a.Image != was {
		t.Error("refused, but the archive changed")
	}
	for _, w := range []RadioWide{{true, true, true}, {}} {
		if err := a.SetRadioWide(w); err != nil {
			t.Fatal(err)
		}
		if got, err := a.RadioWide(); got != w || err != nil {
			t.Errorf("radio wide %+v %v, want %+v", got, err, w)
		}
	}
	a.Image[rwOpts2] ^= 1
	if a.SetRadioWide(RadioWide{}) == nil || a.AddCall() == nil {
		t.Error("a wrong radio-wide checksum was accepted")
	}
}

func TestAccessory(t *testing.T) {
	a := synthetic(t)
	if len(ExtTypes()) != 18 || len(PinFuncs(4)) != 5 || len(PinFuncs(6)) != 16 || len(PinFuncs(8)) != 21 || len(PinFuncs(14)) != 0 {
		t.Errorf("choices: %d types, pins %d %d %d %d", len(ExtTypes()), len(PinFuncs(4)), len(PinFuncs(6)), len(PinFuncs(8)), len(PinFuncs(14)))
	}
	if err := a.SetPin(AccPin{Pin: 8, Function: "CSQ Detect", High: true}); err != nil {
		t.Fatal(err)
	}
	if err := a.SetDelay(4.301); err != nil {
		t.Fatal(err)
	}
	c, err := a.Accessory()
	if err != nil || !c.Custom || c.Delay != 4.301 || c.Pins[2] != (AccPin{8, "CSQ Detect", true, false, true}) {
		t.Errorf("accessory %+v %v", c, err)
	}
	was := append([]byte(nil), a.Image[:]...)
	for _, p := range []AccPin{{Pin: 4, Function: "NULL 1"}, {Pin: 6, Function: "CSQ Detect"}, {Pin: 14, Function: "NULL 1"},
		{Pin: 8, Function: "Page PTT"}, {Pin: 5, Function: "NULL 1"}} {
		if a.SetPin(p) == nil {
			t.Errorf("pin %d %s accepted", p.Pin, p.Function)
		}
	}
	for _, d := range []float64{-0.017, 0.01, 4.318} {
		if a.SetDelay(d) == nil {
			t.Errorf("delay %v accepted", d)
		}
	}
	if a.SetExternal("Radio") == nil {
		t.Error("an unknown accessory type accepted")
	}
	if !bytes.Equal(was, a.Image[:]) {
		t.Error("refused, but the archive changed")
	}
	if err := a.SetExternal("Remote"); err != nil {
		t.Fatal(err)
	}
	if c, _ := a.Accessory(); c.Custom || c.Delay != 0.187 || c.Pins[5].Function != "Mic Off Hook" {
		t.Errorf("after choosing a type: %+v", c)
	}
}
