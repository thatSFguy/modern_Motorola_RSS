package codeplug

import "fmt"

// Talkaround: when an option button is Talkaround, RSS adds a table after
// the used part of the codeplug: for each mode, the TX synthesizer word
// for its RX frequency (talkaround transmits on the receive frequency),
// then one byte that makes the table sum to zero. 0x69–0x6A hold the
// table's radio address and 0x5C–0x5D the end of the used part, moved past
// the table. Byte 13 of each mode record gets the VCO code for its RX
// frequency in bits 0–2. Removing Talkaround undoes all of it. Checked
// against RSS 3.2: adding, removing, and retuning a mode with it on.
const (
	usedEnd   = 0x5c // 2 bytes, big endian, codeplug offset
	talkPtr   = 0x69 // 2 bytes, big endian, radio address; 0 when none
	radioBase = 0x2d80
	talkVCO   = 13 // mode record byte; bits 0–2
	copyright = 0x26b
)

func (c *Codeplug) be16(at int) int { return int(c.img[at])<<8 | int(c.img[at+1]) }

func (c *Codeplug) putBE16(at, v int) { c.img[at], c.img[at+1] = byte(v>>8), byte(v) }

// talkaroundAt is the table's codeplug offset, or 0 when there is none.
func (c *Codeplug) talkaroundAt() int {
	if a := c.be16(talkPtr); a != 0 {
		return a - radioBase
	}
	return 0
}

// talkEntry writes mode i's talkaround entry and VCO bits; the caller
// fixes the checks.
func (c *Codeplug) talkEntry(at, i int, rx int64) error {
	w, err := EncodeSynth(rx)
	if err != nil {
		return fmt.Errorf("mode %d talkaround: %w", i+1, err)
	}
	copy(c.img[at+3*i:], w)
	start, _ := c.block(TypeModes).data()
	r := c.img[start+c.modeLen()*i:]
	r[talkVCO] = r[talkVCO]&^7 | c.Model.Band.vcoCode(rx)
	return nil
}

func (c *Codeplug) fixTalkaround(at int) {
	n := int(c.img[firstBlock+1]) // the mode count, current even mid-change
	c.img[at+3*n] = 0
	c.img[at+3*n] = -sum(c.img[at : at+3*n])
}

func (c *Codeplug) addTalkaround() error {
	b := c.block(TypeModes)
	at := c.be16(usedEnd)
	size := 3*b.Count + 1
	if at < firstBlock || at+size > copyright {
		return fmt.Errorf("no room for the talkaround table at %#x", at)
	}
	for _, x := range c.img[at : at+size] {
		if x != 0xff {
			return fmt.Errorf("the space for the talkaround table at %#x is not free", at)
		}
	}
	for i, m := range c.Modes() {
		if err := c.talkEntry(at, i, m.RX); err != nil {
			return err
		}
	}
	c.fixTalkaround(at)
	c.putBE16(talkPtr, radioBase+at)
	c.putBE16(usedEnd, at+size)
	c.fix(b)
	return nil
}

func (c *Codeplug) removeTalkaround() {
	at := c.talkaroundAt()
	if at == 0 {
		return
	}
	b := c.block(TypeModes)
	size := 3*b.Count + 1
	for i := at; i < at+size; i++ {
		c.img[i] = 0xff
	}
	start, _ := b.data()
	for i := 0; i < b.Count; i++ {
		c.img[start+c.modeLen()*i+talkVCO] &^= 7
	}
	c.putBE16(talkPtr, 0)
	c.putBE16(usedEnd, at)
	c.fix(b)
}
