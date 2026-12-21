package codeplug

import (
	"fmt"
	"math"
	"strings"
)

// Signalling systems (RSS F6) are the optional block of type 0x5A, 22
// bytes a system, after the modes; slot 0x61 holds its radio address.
// RSS 3.2 edits the systems a codeplug has but offers no way to add one:
// the bench radio has none, MM-RADIO one DTMF/PHONE system. Byte map,
// from RSS saves SG2–SG4, SG7, SGC–SGI (one field changed in each):
//
//	0       the type: 0x29 DTMF/PHONE, 0x2B QCII, 0x2D Generic (from RSS's
//	        DLL, which reads the rest by it; only 0x29 was ever seen)
//	1       0 in MM-RADIO: not changed by any field (kept)
//	2       pause duration, 16.5 ms units
//	3       pretime, 16.5 ms units
//	4       0
//	5       0x40 sidetone, 0x20 short sidetone
//	6, 7    0
//	8–11    access code, deaccess code at 12–15: up to 8 digits, as the
//	        phone list (0 as 0xA, * 0xB, # 0xC), padded with 0xF
//	16      TX tone duration, 16.5 ms units; 0 = continuous
//	17      TX tone interval, 16.5 ms units
//	18      0
//	19      0x80 auto monitor, 0x10 do not override busy channel lockout
//	20, 21  0
//
// A mode uses a system as its Phone Sys through byte 14 of its record:
// 0x40 for system 1 (RSS save SGM), 0 for none.
const (
	sigLen       = 22
	sigUnit      = 0.0165 // seconds
	phoneSysByte = 14
)

// DTMF is a DTMF/PHONE signalling system. Times are in seconds;
// Duration 0 means continuous tones.
type DTMF struct {
	// Other is empty for a DTMF/PHONE system. For another type it is its
	// name; mrss does not know those, and the other fields are zero.
	Other         string  `json:"other,omitempty"`
	Access        string  `json:"access"`
	Deaccess      string  `json:"deaccess"`
	Sidetone      bool    `json:"sidetone"`
	ShortSidetone bool    `json:"shortSidetone"`
	AutoMonitor   bool    `json:"autoMonitor"`
	NoOverrideBCL bool    `json:"noOverrideBCL"`
	Duration      float64 `json:"duration"`
	Interval      float64 `json:"interval"`
	Pretime       float64 `json:"pretime"`
	Pause         float64 `json:"pause"`
}

func digitsOf(b []byte) string {
	var sb strings.Builder
	for k := 0; k < 2*len(b); k++ {
		d := b[k/2] >> 4
		if k%2 == 1 {
			d = b[k/2] & 0x0f
		}
		if d == 0xf {
			break
		}
		sb.WriteByte(" 1234567890*#  "[d])
	}
	return sb.String()
}

func putDigits(b []byte, s string) error {
	if len(s) > 2*len(b) {
		return fmt.Errorf("%q: at most %d digits", s, 2*len(b))
	}
	for i := range b {
		b[i] = 0xff
	}
	for k, ch := range s {
		var d byte
		switch {
		case ch == '0':
			d = 0xa
		case ch >= '1' && ch <= '9':
			d = byte(ch - '0')
		case ch == '*':
			d = 0xb
		case ch == '#':
			d = 0xc
		default:
			return fmt.Errorf("%q: digits, * and # only", s)
		}
		if k%2 == 0 {
			b[k/2] = d<<4 | 0x0f
		} else {
			b[k/2] = b[k/2]&0xf0 | d
		}
	}
	return nil
}

// units turns seconds into 16.5 ms steps as RSS rounds them.
func units(s float64, what string, zeroOK bool) (byte, error) {
	u := math.Floor(s/sigUnit + 0.5)
	if (u == 0 && zeroOK) || (u >= 1 && u <= 255) {
		return byte(u), nil
	}
	return 0, fmt.Errorf("%s %.4f s: give %.4f to %.4f s", what, s, sigUnit, 255*sigUnit)
}

func round4(x float64) float64 { return math.Round(x*1e4) / 1e4 }

// otherType names a system that is not DTMF/PHONE.
func otherType(b byte) string {
	switch b {
	case 0x29:
		return ""
	case 0x2b:
		return "QCII"
	case 0x2d:
		return "Generic"
	}
	return fmt.Sprintf("type 0x%02x", b)
}

// Signalling returns the codeplug's signalling systems.
func (c *Codeplug) Signalling() []DTMF {
	b := c.block(TypeSignalling)
	if b == nil {
		return nil
	}
	start, _ := b.data()
	out := make([]DTMF, b.Count)
	for i := range out {
		r := c.img[start+sigLen*i : start+sigLen*(i+1)]
		if o := otherType(r[0]); o != "" {
			out[i] = DTMF{Other: o}
			continue
		}
		out[i] = DTMF{
			Access: digitsOf(r[8:12]), Deaccess: digitsOf(r[12:16]),
			Sidetone: r[5]&0x40 != 0, ShortSidetone: r[5]&0x20 != 0,
			AutoMonitor: r[19]&0x80 != 0, NoOverrideBCL: r[19]&0x10 != 0,
			Duration: round4(float64(r[16]) * sigUnit), Interval: round4(float64(r[17]) * sigUnit),
			Pretime: round4(float64(r[3]) * sigUnit), Pause: round4(float64(r[2]) * sigUnit),
		}
	}
	return out
}

// SetSignalling changes system i (from 0). Bits and bytes not understood
// are kept. Times round to 16.5 ms steps as RSS does.
func (c *Codeplug) SetSignalling(i int, d DTMF) error {
	if err := c.notOnRepeater("the Signalling screen"); err != nil {
		return err
	}
	b := c.block(TypeSignalling)
	if b == nil || i < 0 || i >= b.Count {
		return fmt.Errorf("signalling system %d does not exist (RSS cannot add one)", i+1)
	}
	start, _ := b.data()
	r := make([]byte, sigLen)
	copy(r, c.img[start+sigLen*i:])
	if o := otherType(r[0]); o != "" || d.Other != "" {
		return fmt.Errorf("signalling system %d is not a DTMF/PHONE one: mrss does not know how it is stored", i+1)
	}
	if err := putDigits(r[8:12], d.Access); err != nil {
		return fmt.Errorf("access code: %w", err)
	}
	if err := putDigits(r[12:16], d.Deaccess); err != nil {
		return fmt.Errorf("deaccess code: %w", err)
	}
	flag := func(at int, bit byte, on bool) {
		r[at] &^= bit
		if on {
			r[at] |= bit
		}
	}
	flag(5, 0x40, d.Sidetone)
	flag(5, 0x20, d.ShortSidetone)
	flag(19, 0x80, d.AutoMonitor)
	flag(19, 0x10, d.NoOverrideBCL)
	for _, t := range []struct {
		at   int
		s    float64
		what string
		zero bool
	}{{16, d.Duration, "TX tone duration", true}, {17, d.Interval, "TX tone interval", false},
		{3, d.Pretime, "pretime", false}, {2, d.Pause, "pause duration", false}} {
		u, err := units(t.s, t.what, t.zero)
		if err != nil {
			return err
		}
		r[t.at] = u
	}
	copy(c.img[start+sigLen*i:], r)
	c.fix(b)
	c.fixHeader()
	return nil
}

// PhoneSys is the signalling system mode i uses as its Phone Sys, from
// 1, or 0 for none.
func (m Mode) PhoneSys() int { return int(m.Raw[phoneSysByte] >> 6) }

// SetPhoneSys sets mode i's Phone Sys: n from 1, or 0 for none.
func (c *Codeplug) SetPhoneSys(i, n int) error {
	if err := c.notOnRepeater("Phone Sys"); err != nil {
		return err
	}
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	if n < 0 || n > len(c.Signalling()) || n > 3 {
		return fmt.Errorf("phone system %d does not exist (the codeplug has %d)", n, len(c.Signalling()))
	}
	start, _ := b.data()
	r := start + c.modeLen()*i + phoneSysByte
	c.img[r] = c.img[r]&0x3f | byte(n)<<6
	c.fixModesAndTable()
	return nil
}

// SignallingChanges lists how the systems differ between a and b.
func SignallingChanges(a, b []DTMF) []string {
	var out []string
	for i := range min(len(a), len(b)) {
		x, y := a[i].text(), b[i].text()
		if x != y {
			out = append(out, fmt.Sprintf("DTMF/Phone system %d: %s -> %s", i+1, x, y))
		}
	}
	return out
}

func (d DTMF) text() string {
	var on []string
	for _, f := range []struct {
		on   bool
		name string
	}{{d.Sidetone, "sidetone"}, {d.ShortSidetone, "short sidetone"}, {d.AutoMonitor, "auto monitor"}, {d.NoOverrideBCL, "do not override BCL"}} {
		if f.on {
			on = append(on, f.name)
		}
	}
	dur := fmt.Sprintf("%.1f ms", d.Duration*1000)
	if d.Duration == 0 {
		dur = "continuous"
	}
	return fmt.Sprintf("access %q deaccess %q, tones %s every %.1f ms, pretime %.4f s, pause %.4f s, [%s]",
		d.Access, d.Deaccess, dur, d.Interval*1000, d.Pretime, d.Pause, strings.Join(on, ", "))
}
