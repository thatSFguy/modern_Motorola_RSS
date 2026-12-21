package gm300

import (
	"errors"
	"fmt"
	"slices"
)

// The Mode Utility screen's COPY, MOVE and DELETE, as RSS's saves show
// them, but for one thing. After a move RSS renumbers the scan lists only, and
// after a delete those and Priority 2. The rest (Priority 2, a call's revert
// mode, the emergency revert mode) keep their number, which is then another
// mode's. mrss makes them all follow their mode.

// CopyMode gives mode to all settings of mode from but its name. With
// scanList the target takes the source's place in the copied list; without,
// the target's own list is emptied.
func (a *Archive) CopyMode(from, to int, scanList bool) error {
	_, b, err := a.opModes(from, to)
	if err != nil || from == to {
		return err
	}
	src, dst := b[3+modeLen*(from-1):][:modeLen], b[3+modeLen*(to-1):][:modeLen]
	copy(dst[mName+1:], src[mName+1:])
	l := word(dst[mScan:])
	switch {
	case !scanList:
		l = 0
	case l != 0 && from <= maxScan && to <= maxScan:
		l = l&^scanBit(from) | scanBit(to)
	}
	setWord(dst[mScan:], l)
	setSum(b, 2)
	return nil
}

// MoveMode moves mode from to place to; those between close up.
func (a *Archive) MoveMode(from, to int) error {
	_, b, err := a.opModes(from, to)
	if err != nil {
		return err
	}
	order := make([]int, 0, int(b[1])) // the old numbers in their new places
	for i := range int(b[1]) {
		if i+1 != from {
			order = append(order, i+1)
		}
	}
	order = slices.Insert(order, to-1, from)
	old := slices.Clone(b)
	for i, o := range order {
		copy(b[3+modeLen*i:], old[3+modeLen*(o-1):3+modeLen*o])
	}
	return a.renumber(b, order)
}

// DeleteMode takes mode i (1 is the first) out. The modes after it move up
// and the settings that name them follow; those naming it name none.
func (a *Archive) DeleteMode(i int) error {
	at, b, err := a.opModes(i, i)
	if err != nil {
		return err
	}
	n := int(b[1])
	if n == 1 {
		return errors.New("the last mode cannot be deleted")
	}
	if err := a.shift(at+3+modeLen*i, -modeLen); err != nil {
		return err
	}
	b = a.Image[at : at+len(b)-modeLen]
	b[1]--
	var order []int
	for o := range n {
		if o+1 != i {
			order = append(order, o+1)
		}
	}
	return a.renumber(b, order)
}

// opModes is the modes block, with what an operation on modes needs checked.
func (a *Archive) opModes(from, to int) (at int, b []byte, err error) {
	if at, b, err = a.modeBlock(); err != nil {
		return 0, nil, err
	}
	for _, m := range []int{from, to} {
		if m < 1 || m > int(b[1]) {
			return 0, nil, fmt.Errorf("mode %d: the codeplug has %d", m, b[1])
		}
	}
	// renumber changes these, so they must be readable before anything is.
	if sum(a.Image[rwAt:rwSum+1]) != 0 {
		return 0, nil, errors.New("radio-wide block: wrong checksum")
	}
	if _, err := a.Calls(); err != nil {
		return 0, nil, err
	}
	if _, _, err := a.block(slotScan, typeScan, scanLen); err != nil && !errors.Is(err, errNone) {
		return 0, nil, fmt.Errorf("scan options: %w", err)
	}
	return at, b, nil
}

// renumber follows modes that changed places: order holds the old numbers
// in their new places. b is the modes block.
func (a *Archive) renumber(b []byte, order []int) error {
	for r := b[3:]; len(r) > 0; r = r[modeLen:] {
		was, is := word(r[mScan:]), uint16(0)
		for i, o := range order {
			if i < maxScan && o <= maxScan && was&(0x8000>>(o-1)) != 0 {
				is |= 0x8000 >> i
			}
		}
		setWord(r[mScan:], is)
	}
	setSum(b, 2)
	is := func(was int) int { return slices.Index(order, was) + 1 } // 0, none, for a deleted mode
	if _, s, err := a.block(slotScan, typeScan, scanLen); err == nil && s[4] != 0xff {
		s[4] = byte(is(int(s[4])+1) - 1)
		setSum(s, scanLen-1)
	}
	if _, c, err := a.block(slotCalls, typeCalls, 0); err == nil {
		for e := c[3:]; len(e) > 0; e = e[callLen:] {
			e[cRev] = byte(is(int(e[cRev])))
		}
		setSum(c, 2)
	}
	e := &a.Image[rwEmergency]
	*e = *e&0xc0 | byte(is(int(*e&0x3f)))
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}
