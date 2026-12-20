package codeplug

import (
	"errors"
	"fmt"
	"strings"
)

// The phone list (RSS F7) is an optional block of type 0x40, 10 bytes an
// entry, placed before the aliases; slot 0x63 holds its radio address.
// An entry is
//
//	[display][digits][8 bytes of digits, two a byte, high nibble first]
//
// with 0 written as 0xA, * as 0xB, # as 0xC, and 0xF after the last digit.
// display is 0x00+n to show "phone entry n", 0xC0+n to show the number,
// 0x40+a to show alias a of the alias table (n the entry's number, from
// 1). Checked against RSS 3.2 saves MPH3, MPA–MPF, MPN, MPS, MPB2, MP0,
// MPMAX. Deleting an entry renumbers those after it.
const (
	TypePhone  = 0x40
	phoneSlot  = 0x63
	phoneLen   = 10
	maxDigits  = 16
	phoneEntry = 0x00
	phoneAlias = 0x40
	phoneNum   = 0xc0
)

// MaxPhones is the most entries RSS allows (its Add greys out at 9).
var MaxPhones = 9

// PhoneShows are RSS's LCD Phone Display choices.
var PhoneShows = []string{"Phone Entry", "Phone Num", "Alias"}

// Phone is one phone list entry. Alias is an index into Aliases() and
// counts only when Show is "Alias".
type Phone struct {
	Number string `json:"number"`
	Show   string `json:"show"`
	Alias  int    `json:"alias"`
}

// Phones returns the phone list (none when the block is absent).
func (c *Codeplug) Phones() []Phone {
	b := c.block(TypePhone)
	if b == nil {
		return nil
	}
	start, _ := b.data()
	var out []Phone
	for i := 0; i < b.Count; i++ {
		r := c.img[start+phoneLen*i : start+phoneLen*(i+1)]
		p := Phone{Show: "Phone Entry"}
		switch r[0] & 0xc0 {
		case phoneNum:
			p.Show = "Phone Num"
		case phoneAlias:
			p.Show = "Alias"
			p.Alias = int(r[0] & 0x3f)
		}
		var sb strings.Builder
		for k := 0; k < int(r[1]) && k < maxDigits; k++ {
			d := r[2+k/2] >> 4
			if k%2 == 1 {
				d = r[2+k/2] & 0x0f
			}
			sb.WriteByte(" 1234567890*#"[min(int(d), 12)])
		}
		p.Number = sb.String()
		out = append(out, p)
	}
	return out
}

// encodePhone builds entry n (from 0).
func encodePhone(n int, p Phone, aliases int) ([]byte, error) {
	r := make([]byte, phoneLen)
	for i := range r[2:] {
		r[2+i] = 0xff
	}
	switch p.Show {
	case "Phone Entry", "":
		r[0] = phoneEntry | byte(n+1)
	case "Phone Num":
		r[0] = phoneNum | byte(n+1)
	case "Alias":
		if p.Alias < 0 || p.Alias >= aliases {
			return nil, fmt.Errorf("phone %d: alias %d does not exist", n+1, p.Alias+1)
		}
		r[0] = phoneAlias | byte(p.Alias)
	default:
		return nil, fmt.Errorf("phone %d: display %q: RSS offers %v", n+1, p.Show, PhoneShows)
	}
	if p.Number == "" || len(p.Number) > maxDigits {
		return nil, fmt.Errorf("phone %d: a number has 1 to %d digits", n+1, maxDigits)
	}
	r[1] = byte(len(p.Number))
	for k, ch := range p.Number {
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
			return nil, fmt.Errorf("phone %d: %q: digits, * and # only", n+1, p.Number)
		}
		if k%2 == 0 {
			r[2+k/2] = d<<4 | 0x0f
		} else {
			r[2+k/2] = r[2+k/2]&0xf0 | d
		}
	}
	return r, nil
}

// SetPhones replaces the phone list. An empty list removes the block, as
// RSS does when the last entry is deleted.
func (c *Codeplug) SetPhones(list []Phone) error {
	if err := c.notOnRepeater("the Phone List"); err != nil {
		return err
	}
	if len(list) > MaxPhones {
		return fmt.Errorf("RSS allows %d phone numbers", MaxPhones)
	}
	var data []byte
	for i, p := range list {
		r, err := encodePhone(i, p, len(c.Aliases()))
		if err != nil {
			return err
		}
		data = append(data, r...)
	}
	before := append([]byte(nil), c.img...)
	undo := func(err error) error {
		copy(c.img, before)
		c.reparse()
		return err
	}
	if old := c.block(TypePhone); old != nil {
		size := 3 + old.Count*phoneLen
		c.putBE16(phoneSlot, 0)
		if err := c.shift(old.At+size, -size); err != nil {
			return undo(err)
		}
		if err := c.reparse(); err != nil {
			return undo(err)
		}
	}
	if len(list) > 0 {
		ab := c.block(TypeAliases)
		if ab == nil {
			return undo(errors.New("no alias block to put the phone list before"))
		}
		at := ab.At
		if err := c.shift(at, 3+len(data)); err != nil {
			return undo(err)
		}
		c.img[at], c.img[at+1] = TypePhone, byte(len(list))
		copy(c.img[at+3:], data)
		c.putBE16(phoneSlot, radioBase+at)
		if err := c.reparse(); err != nil {
			return undo(err)
		}
	}
	return nil
}

// PhoneChanges lists how the phone list differs between a and b.
func PhoneChanges(a, b *Codeplug) []string {
	pa, pb := a.Phones(), b.Phones()
	var out []string
	if len(pa) != len(pb) {
		out = append(out, fmt.Sprintf("Phone numbers: %d -> %d", len(pa), len(pb)))
	}
	for i := range max(len(pa), len(pb)) {
		x, y := "(none)", "(none)"
		if i < len(pa) {
			x = a.PhoneText(pa[i])
		}
		if i < len(pb) {
			y = b.PhoneText(pb[i])
		}
		if x != y {
			out = append(out, fmt.Sprintf("Phone %d: %s -> %s", i+1, x, y))
		}
	}
	return out
}

// PhoneText is how mrss shows an entry.
func (c *Codeplug) PhoneText(p Phone) string {
	s := p.Number + " (shows " + p.Show
	if p.Show == "Alias" {
		if a := c.Aliases(); p.Alias < len(a) {
			s += " " + strings.TrimSpace(a[p.Alias])
		}
	}
	return s + ")"
}
