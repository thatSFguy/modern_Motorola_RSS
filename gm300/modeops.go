package gm300

import (
	"errors"
	"fmt"
	"slices"
)

// The Mode Utility screen's COPY, MOVE and DELETE, as RSS's saves show them.

// CopyMode gives mode to all settings of mode from but its name and, unless
// scanList, its scan list.
func (a *Archive) CopyMode(from, to int, scanList bool) error {
	_, b, err := a.opModes(from, to)
	if err != nil {
		return err
	}
	src, dst := b[3+modeLen*(from-1):][:modeLen], b[3+modeLen*(to-1):][:modeLen]
	n := modeLen
	if !scanList {
		n = mScan
	}
	copy(dst[mName+1:n], src[mName+1:n])
	setSum(b, 2)
	return nil
}

// MoveMode moves mode from to place to; those between close up. Every
// setting that names a mode follows it.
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
	setSum(a.Image[rwAt:rwSum+1], rwSum-rwAt)
	return nil
}
