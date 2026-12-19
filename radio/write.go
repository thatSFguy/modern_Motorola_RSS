package radio

import (
	"bytes"
	"fmt"
)

const (
	cmdWrite = 0x59

	// RSS writes codeplug 0x3A–0x27F and never 0x00–0x39: serial number,
	// model and what look like alignment values.
	WriteFrom  = 0x3a
	writeChunk = 16
)

// Identity is what RSS checks before writing ("Verifying radio"): the
// codeplug's first 0x3A bytes, except 0x10 and 0x12, which an archive
// rewrites when it is saved (its scramble key and header checksum).
func SameRadio(radio, archive *[CodeplugSize]byte) error {
	for i := 0; i < WriteFrom; i++ {
		if i == 0x10 || i == 0x12 {
			continue
		}
		if radio[i] != archive[i] {
			if i < 10 {
				return fmt.Errorf("this archive is from radio %s, the radio is %s", archive[:10], radio[:10])
			}
			return fmt.Errorf("codeplug byte %#02x is %#02x in the radio and %#02x in the archive: refusing, as RSS would", i, radio[i], archive[i])
		}
	}
	return nil
}

// WriteCodeplug writes codeplug bytes 0x3A–0x27F, 16 at a time, as RSS
// does. It first reads the radio's identity bytes and refuses if they do
// not match cp. The caller must have read and saved the radio first.
func WriteCodeplug(p Port, cp *[CodeplugSize]byte, progress func(done, total int)) (err error) {
	c, err := Open(p)
	if err != nil {
		return err
	}
	c.Paced = true
	if err := c.start(); err != nil {
		return err
	}
	defer func() {
		if cerr := c.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("ending the session: %w", cerr)
		}
	}()
	id, err := c.read(CodeplugAddr, 10)
	if err != nil {
		return err
	}
	if !bytes.Equal(id, cp[:10]) {
		return fmt.Errorf("this archive is from radio %s, the radio is %s", cp[:10], id)
	}
	for _, a := range []int{0x0b, 0x0c, 0x0d} {
		b, err := c.read(uint16(CodeplugAddr+a), 1)
		if err != nil {
			return err
		}
		if b[0] != cp[a] {
			return fmt.Errorf("codeplug byte %#02x differs between radio and archive: refusing", a)
		}
	}
	if err := c.goFast(); err != nil {
		return err
	}
	total := CodeplugSize - WriteFrom
	for off := WriteFrom; off < CodeplugSize; off += writeChunk {
		n := min(writeChunk, CodeplugSize-off)
		payload := append([]byte{0}, cp[off:off+n]...)
		r, err := c.call(cmdWrite, byte(n+1), uint16(CodeplugAddr+off), payload, 6)
		if err != nil {
			return fmt.Errorf("write at codeplug %#03x: %w", off, err)
		}
		if r[1] != ack {
			return fmt.Errorf("write at codeplug %#03x: radio answered %#02x", off, r[1])
		}
		if progress != nil {
			progress(off+n-WriteFrom, total)
		}
	}
	return nil
}
