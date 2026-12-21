package gm300

import (
	"reflect"
	"testing"
)

// signalling is synthetic's archive with the system RSS ships: MDC-1200,
// ID 1111.
func signalling(t *testing.T) *Archive {
	t.Helper()
	a := synthetic(t)
	at := a.slot(slotSig) - radioBase + imageBase
	copy(a.Image[at+3:], []byte{0x2e, 0x0c, 0, 0x1e, 0, 0x60, 0x40, 0x88, 2, 0x11, 0x11, 0xe0, 0, 0, 0, 0x80})
	setSum(a.Image[at:at+3+sysLen], 2)
	return a
}

var shipped = System{ID: "1111", Group: "000", CallType: "Call Alert", ManualReset: true, Horn: "No", HornDelay: 10, PTTID: "No", Sidetone: true,
	ShortTone: true, Pretime: 0.5, Display: true, Console: true, ACKPretime: 0.4}

func TestSystem(t *testing.T) {
	if s, err := signalling(t).Systems(); err != nil || len(s) != 1 || s[0] != shipped {
		t.Fatalf("%+v %v", s, err)
	}
	for name, c := range map[string]struct {
		set  func(*System)
		want map[int]byte
	}{
		"id":        {func(s *System) { s.ID = "2abc" }, map[int]byte{9: 0x2a, 10: 0xbc}},
		"group":     {func(s *System) { s.Group = "123" }, map[int]byte{11: 0xe1, 12: 0x23}},
		"times":     {func(s *System) { s.DOSHoldoff, s.Pretime, s.RetryWait, s.ACKPretime = 4.2, 0.9, 2.8, 0.3 }, map[int]byte{2: 0xfc, 3: 0x36, 4: 0x2a, 1: 9}},
		"retry max": {func(s *System) { s.RetryWait = 16.9 }, map[int]byte{4: 0xfc}},
		"ptt":       {func(s *System) { s.PTTID, s.Sidetone = "Both", false }, map[int]byte{5: 0xb0}},
		"flags":     {func(s *System) { s.Squelch, s.PLRequired, s.ShortTone = true, true, false }, map[int]byte{5: 0x46}},
		"call":      {func(s *System) { s.CallType, s.ManualReset = "Call Alert/Voice", false }, map[int]byte{6: 1}},
		"display":   {func(s *System) { s.Display, s.Console = false, false }, map[int]byte{7: 0}},
		"horn":      {func(s *System) { s.Horn = "Selectable" }, map[int]byte{8: 0x82}},
		"delay":     {func(s *System) { s.Horn, s.HornDelay = "Permanent", 15 }, map[int]byte{8: 0x13}},
	} {
		a := signalling(t)
		at, before := a.slot(slotSig)-radioBase+imageBase+3, a.Image
		s := shipped
		c.set(&s)
		if err := a.SetSystem(0, s); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for i := range a.Image {
			want, ok := c.want[i-at]
			if !ok {
				want = before[i]
			}
			if i != at-1 && a.Image[i] != want {
				t.Errorf("%s: entry byte %d is %#02x, want %#02x", name, i-at, a.Image[i], want)
			}
		}
		if s.ID == "2abc" {
			s.ID = "2ABC"
		}
		if got, err := a.Systems(); err != nil || got[0] != s {
			t.Errorf("%s: reads back %+v %v", name, got, err)
		}
	}
	for name, set := range map[string]func(*System){
		"id 0000": func(s *System) { s.ID = "0000" }, "id E001": func(s *System) { s.ID = "E001" }, "id 12": func(s *System) { s.ID = "12" },
		"group 1FF": func(s *System) { s.Group = "1FF" }, "group 12": func(s *System) { s.Group = "12" }, "group xyz": func(s *System) { s.Group = "xyz" },
		"ptt": func(s *System) { s.PTTID = "Maybe" }, "call": func(s *System) { s.CallType = "Shout" }, "horn": func(s *System) { s.Horn = "Loud" },
		"delay 20": func(s *System) { s.HornDelay = 20 }, "delay 7": func(s *System) { s.HornDelay = 7 },
		"dos 4.3": func(s *System) { s.DOSHoldoff = 4.3 }, "dos -1": func(s *System) { s.DOSHoldoff = -1 }, "pretime 0": func(s *System) { s.Pretime = 0 },
		"pretime .55": func(s *System) { s.Pretime = 0.55 }, "retry 1": func(s *System) { s.RetryWait = 1 }, "ack 9": func(s *System) { s.ACKPretime = 9 },
	} {
		a := signalling(t)
		before := a.Image
		s := shipped
		set(&s)
		if err := a.SetSystem(0, s); err == nil || a.Image != before {
			t.Errorf("%s: %v, changed %v", name, err, a.Image != before)
		}
	}
	a := signalling(t)
	if a.SetSystem(1, shipped) == nil {
		t.Error("a second system was set")
	}
	at := a.slot(slotSig) - radioBase + imageBase
	a.Image[at+3]++
	setSum(a.Image[at:at+3+sysLen], 2)
	before := a.Image
	if s, err := a.Systems(); err != nil || len(s) != 1 || s[0].Other == "" || (s[0] != System{Other: s[0].Other}) {
		t.Errorf("a system of another type reads %+v %v", s, err)
	}
	if a.SetSystem(0, shipped) == nil || a.AddCall() == nil || a.Image != before {
		t.Error("a system of another type was changed, or a call added for it")
	}
	a.setSlot(slotSig, 0)
	if s, err := a.Systems(); s != nil || err != nil {
		t.Errorf("no signalling block: %v %v", s, err)
	}
}

func TestAddSystem(t *testing.T) {
	a := signalling(t)
	a.Image[modelAt], a.Image[familyAt], a.Image[bandAt] = 0x93, 0x1b, 0x49
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	was, _ := a.Modes()
	copy(a.Image[:10], "123TSS4321")
	for n := 2; n <= maxSystems; n++ {
		if err := a.AddSystem(); err != nil {
			t.Fatal(err)
		}
		s, err := a.Systems()
		if err != nil || len(s) != n || s[0] != shipped || s[n-1].ID != "4321" || s[n-1].PTTID != "Pre" {
			t.Fatalf("%d systems: %+v %v", n, s, err)
		}
	}
	if a.AddSystem() == nil {
		t.Error("a sixteenth system was added")
	}
	if ms, err := a.Modes(); err != nil || len(ms) != 1 || !reflect.DeepEqual(ms, was) {
		t.Errorf("modes now %+v %v", ms, err)
	}
	a = signalling(t)
	copy(a.Image[:10], "123TSS0000") // no usable ID
	if err := a.AddSystem(); err != nil {
		t.Fatal(err)
	}
	if s, _ := a.Systems(); s[1].ID != "1111" {
		t.Errorf("ID %s", s[1].ID)
	}
	a.setSlot(slotSig, 0)
	if a.AddSystem() == nil {
		t.Error("added to a codeplug without systems")
	}
}
