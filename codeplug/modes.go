package codeplug

import (
	"errors"
	"fmt"
	"strings"
)

// The codeplug after 0x6C is a run of blocks (modes, then optional ones,
// then aliases) and an optional talkaround table, packed back to back up
// to 0x5C–0x5D ("used end"); the rest is 0xFF. The radio-wide area holds
// their radio addresses in 2-byte slots at 0x5F–0x6A: 0x5F modes, 0x61 the
// 0x5A block, 0x67 aliases, 0x69 talkaround (0x63 and 0x65 seen only as 0).
// Adding or deleting a mode shifts what follows and those addresses, as
// RSS 3.2 does (checked against its archives: MADD, MDEL, MTADD, MTDEL).
const (
	slotFirst = 0x5f
	slotLast  = 0x69
)

// shift moves the bytes from at up to the used end by delta, fixing the
// address slots and the used end. Space freed at the end becomes 0xFF.
func (c *Codeplug) shift(at, delta int) error {
	end := c.be16(usedEnd)
	if end < at || end > copyright {
		return fmt.Errorf("codeplug layout not understood (used end %#x)", end)
	}
	if delta > 0 {
		if end+delta > copyright {
			return errors.New("the codeplug is full")
		}
		for _, x := range c.img[end : end+delta] {
			if x != 0xff {
				return fmt.Errorf("the space after the used end %#x is not free", end)
			}
		}
	}
	copy(c.img[at+delta:end+delta], c.img[at:end])
	for i := end + delta; i < end; i++ {
		c.img[i] = 0xff
	}
	for s := slotFirst; s <= slotLast; s += 2 {
		if a := c.be16(s); a != 0 && a-radioBase >= at {
			c.putBE16(s, a+delta)
		}
	}
	c.putBE16(usedEnd, end+delta)
	return nil
}

// reparse fixes every block's check, the talkaround table's and the
// radio-wide check, then refreshes the block list.
func (c *Codeplug) reparse() error {
	for o := firstBlock; o+3 <= len(c.img); {
		size, ok := entrySize[c.img[o]]
		if !ok {
			break
		}
		if c.img[o] == TypeModes && c.Model.Product == Repeater {
			size = rptRecLen
		}
		b := Block{At: o, Type: c.img[o], Count: int(c.img[o+1]), Size: size}
		_, end := b.data()
		if end > len(c.img) {
			break
		}
		c.fix(&b)
		o = end
	}
	if at := c.talkaroundAt(); at > 0 {
		c.fixTalkaround(at)
	}
	c.fixHeader()
	n, err := Parse(c.img)
	if err != nil {
		return fmt.Errorf("after the change: %w", err)
	}
	c.Blocks = n.Blocks
	return nil
}

// AddMode adds a mode after the last, as RSS's Add does: a copy of mode 1
// shown by number (Display Default) instead of an alias. It returns the
// new mode's index.
func (c *Codeplug) AddMode() (int, error) {
	b := c.block(TypeModes)
	n := b.Count
	if max := c.Model.MaxModes; max > 0 && n >= max {
		return 0, fmt.Errorf("a %s holds %d modes", c.Model.Number, max)
	}
	if max := c.RadioWide().Channels; c.Model.MaxModes == 0 && n >= max { // not reached on an R1225: MaxModes 16
		return 0, fmt.Errorf("the radio holds %d modes (Radio wide: maximum channels)", max)
	}
	start, end := b.data()
	before := append([]byte(nil), c.img...)
	undo := func(err error) (int, error) { copy(c.img, before); c.reparse(); return 0, err }
	if err := c.shift(end, c.modeLen()); err != nil {
		return undo(err)
	}
	copy(c.img[end:end+c.modeLen()], c.img[start:start+c.modeLen()])
	c.img[end] = byte(n + 1) // Display Default: the mode number
	if c.Model.Product == Repeater {
		// An R1225's alias: the mode number as two BCD digits (RSS
		// gave the second mode 02).
		c.img[end] = byte((n+1)/10<<4 | (n+1)%10)
	}
	c.img[b.At+1] = byte(n + 1)
	if at := c.talkaroundAt(); at != 0 {
		if err := c.shift(at+3*n, 3); err != nil {
			return undo(err)
		}
		copy(c.img[at+3*n:], c.img[at:at+3]) // mode 1's entry: same RX
	}
	if err := c.reparse(); err != nil {
		return undo(err)
	}
	return n, nil
}

// DeleteMode removes mode i, as RSS's Delete does. Its alias leaves the
// alias table if no other mode shows it, and the others are renumbered.
func (c *Codeplug) DeleteMode(i int) error {
	b := c.block(TypeModes)
	n := b.Count
	if i < 0 || i >= n {
		return fmt.Errorf("mode %d: there are %d", i+1, n)
	}
	if n == 1 {
		return errors.New("the radio needs at least one mode")
	}
	before := append([]byte(nil), c.img...)
	undo := func(err error) error { copy(c.img, before); c.reparse(); return err }
	start, _ := b.data()
	alias := int(c.img[start+c.modeLen()*i]) - 0x40
	if at := c.talkaroundAt(); at != 0 {
		if err := c.shift(at+3*i+3, -3); err != nil {
			return undo(err)
		}
	}
	if err := c.shift(start+c.modeLen()*(i+1), -c.modeLen()); err != nil {
		return undo(err)
	}
	c.img[b.At+1] = byte(n - 1)
	rpt := c.Model.Product == Repeater
	for j := i; j < n-1; j++ { // modes shown by number move up one
		r := start + c.modeLen()*j
		switch {
		case rpt:
			// An R1225 mode that moves up takes its new number as its
			// alias, whatever it was (RSS: 45 became 01).
			c.img[r] = byte((j+1)/10<<4 | (j+1)%10)
		case c.img[r] == byte(j+2):
			c.img[r] = byte(j + 1)
		}
	}
	if err := c.reparse(); err != nil {
		return undo(err)
	}
	if rpt { // byte 0 is no alias-table index
		return nil
	}
	if err := c.dropAlias(alias); err != nil {
		return undo(err)
	}
	return nil
}

// CopyMode overwrites mode to with mode from, as RSS's Copy does. Like
// RSS it leaves the overwritten mode's alias in the table, even unused.
func (c *Codeplug) CopyMode(from, to int) error {
	if err := c.notOnRepeater("Copy (not yet checked against RSS)"); err != nil {
		return err
	}
	b := c.block(TypeModes)
	if from < 0 || from >= b.Count || to < 0 || to >= b.Count {
		return fmt.Errorf("modes %d and %d: there are %d", from+1, to+1, b.Count)
	}
	start, _ := b.data()
	copy(c.img[start+c.modeLen()*to:start+c.modeLen()*to+c.modeLen()], c.img[start+c.modeLen()*from:start+c.modeLen()*from+c.modeLen()])
	if at := c.talkaroundAt(); at != 0 {
		copy(c.img[at+3*to:at+3*to+3], c.img[at+3*from:at+3*from+3])
	}
	c.fixModesAndTable()
	return nil
}

func (c *Codeplug) fixModesAndTable() {
	c.fix(c.block(TypeModes))
	if at := c.talkaroundAt(); at != 0 {
		c.fixTalkaround(at)
	}
	c.fixHeader()
}

// dropAlias removes alias a from the table if no mode or phone entry
// shows it, and
// renumbers the modes' references, as RSS does when a mode stops using an
// alias (deleted, set to another alias, or to Display Default).
func (c *Codeplug) dropAlias(a int) error {
	ab := c.block(TypeAliases)
	if ab == nil || a < 0 || a >= ab.Count {
		return nil
	}
	mb := c.block(TypeModes)
	start, _ := mb.data()
	for j := 0; j < mb.Count; j++ {
		if int(c.img[start+c.modeLen()*j])-0x40 == a {
			return nil
		}
	}
	pb := c.block(TypePhone)
	var ps int
	if pb != nil {
		ps, _ = pb.data()
		for j := 0; j < pb.Count; j++ {
			if x := c.img[ps+phoneLen*j]; x&0xc0 == phoneAlias && int(x&0x3f) == a {
				return nil // a phone entry shows it
			}
		}
	}
	as, _ := ab.data()
	if err := c.shift(as+8*a+8, -8); err != nil {
		return err
	}
	c.img[ab.At+1]--
	for j := 0; j < mb.Count; j++ {
		r := start + c.modeLen()*j
		if x := int(c.img[r]) - 0x40; x > a && x < ab.Count {
			c.img[r]--
		}
	}
	if pb != nil { // the phone block lies before the aliases: not moved
		for j := 0; j < pb.Count; j++ {
			if x := &c.img[ps+phoneLen*j]; *x&0xc0 == phoneAlias && int(*x&0x3f) > a {
				*x--
			}
		}
	}
	return c.reparse()
}

// SetModeAlias makes mode i show alias n of the alias table, or its mode
// number when n is -1 (RSS's Display Default). An alias no mode shows any
// more leaves the table, as in RSS.
func (c *Codeplug) SetModeAlias(i, n int) error {
	if err := c.notOnRepeater("the alias table (an R1225 alias is two digits, per mode)"); err != nil {
		return err
	}
	b := c.block(TypeModes)
	if i < 0 || i >= b.Count {
		return fmt.Errorf("mode %d: there are %d", i+1, b.Count)
	}
	if n < -1 || n >= len(c.Aliases()) {
		return fmt.Errorf("alias %d does not exist", n)
	}
	start, _ := b.data()
	r := start + c.modeLen()*i
	old := int(c.img[r]) - 0x40
	if n == -1 {
		c.img[r] = byte(i + 1)
	} else {
		c.img[r] = byte(0x40 + n)
	}
	before := append([]byte(nil), c.img...)
	if err := c.reparse(); err != nil {
		return err
	}
	if old != n {
		if err := c.dropAlias(old); err != nil {
			copy(c.img, before)
			c.reparse()
			return err
		}
	}
	return nil
}

// SetModeNewAlias adds name to the end of the alias table and makes mode
// i show it. RSS keeps one alias per name: an existing name is reused.
func (c *Codeplug) SetModeNewAlias(i int, name string) error {
	if err := c.notOnRepeater("the alias table (an R1225 alias is two digits, per mode)"); err != nil {
		return err
	}
	if err := checkAlias(name); err != nil {
		return err
	}
	for k, a := range c.Aliases() {
		if a == strings.TrimRight(name, " ") {
			return c.SetModeAlias(i, k)
		}
	}
	ab := c.block(TypeAliases)
	if ab == nil {
		return errors.New("this codeplug has no alias table")
	}
	before := append([]byte(nil), c.img...)
	_, end := ab.data()
	if err := c.shift(end, 8); err != nil {
		return err
	}
	copy(c.img[end:end+8], fmt.Sprintf("%-8s", name))
	c.img[ab.At+1]++
	n := ab.Count // the new alias's index
	if err := c.reparse(); err != nil {
		copy(c.img, before)
		c.reparse()
		return err
	}
	if err := c.SetModeAlias(i, n); err != nil {
		copy(c.img, before)
		c.reparse()
		return err
	}
	return nil
}
