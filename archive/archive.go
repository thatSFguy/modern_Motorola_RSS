// Package archive reads and writes the archive files of Motorola's
// Radius 1225 Series Radio Service Software (RSS 3.2, 1225RSS.DLL).
//
// An archive is 700 bytes: a 640-byte codeplug image followed by a
// 60-byte trailer. Bytes 10 to 639 of the codeplug are scrambled with a
// running-key XOR; see docs/ARCHIVE.md for how it was found.
package archive

import (
	"bytes"
	"fmt"
)

const (
	// Size is the length of an archive file.
	Size = 700
	// CodeplugSize is the length of the codeplug image at the start.
	CodeplugSize = 0x280

	serialLen = 10   // the radio's serial number, plain text, never scrambled
	keyAt     = 0x10 // the key byte; 0 means the file is not scrambled
	sumAt     = 0x12 // checksum of bytes 0 to 0x11
)

// Archive is a decoded archive file.
type Archive struct {
	// Codeplug is the plain codeplug image. Byte 0x10 holds the key the
	// file was scrambled with, not a radio setting.
	Codeplug [CodeplugSize]byte
	// Trailer is the plain 60-byte trailer RSS writes after the codeplug.
	Trailer [Size - CodeplugSize]byte
}

// Decode unscrambles an archive file.
func Decode(b []byte) (*Archive, error) {
	if len(b) != Size {
		return nil, fmt.Errorf("archive is %d bytes, want %d", len(b), Size)
	}
	a := new(Archive)
	copy(a.Codeplug[:], b[:CodeplugSize])
	copy(a.Trailer[:], b[CodeplugSize:])
	Scramble(a.Codeplug[:], false)
	if got, want := a.Codeplug[sumAt], headerSum(a.Codeplug[:]); got != want {
		return nil, fmt.Errorf("header checksum is %#02x, want %#02x: not a 1225 archive, or damaged", got, want)
	}
	return a, nil
}

// Encode scrambles the archive with key, as RSS does when it saves one,
// and returns the file. RSS draws the key at random; any value but 0
// works, and 0 writes the codeplug unscrambled. Encode sets the key and
// the header checksum in a.Codeplug.
func (a *Archive) Encode(key byte) []byte {
	a.Codeplug[keyAt] = key
	a.Codeplug[sumAt] = headerSum(a.Codeplug[:])
	out := make([]byte, Size)
	copy(out, a.Codeplug[:])
	Scramble(out[:CodeplugSize], true)
	copy(out[CodeplugSize:], a.Trailer[:])
	return out
}

// Serial is the radio's serial number, as RSS names its archives.
func (a *Archive) Serial() string { return string(a.Codeplug[:serialLen]) }

// Info is what the trailer says about the archive.
type Info struct {
	Product string // "JKAS01": the RSS product code, it seems
	Model   string // e.g. "M43DGC90J2AA"
	Date    string // the day RSS saved it, e.g. "Nov 17 2026"
	Comment string // the comment typed when saving
}

// Info parses the trailer. Bytes after the comment's NUL are whatever was
// in RSS's memory and mean nothing.
func (a *Archive) Info() Info {
	t := a.Trailer[:]
	cut := func(n int) string {
		s := t[:n]
		t = t[n:]
		return string(s)
	}
	in := Info{Product: cut(6), Model: cut(12), Date: cut(11)}
	if i := bytes.IndexByte(t, 0); i >= 0 {
		t = t[:i]
	}
	in.Comment = string(t)
	return in
}

// headerSum is the checksum RSS stores at 0x12: the two's complement of
// the sum of bytes 0 to 0x11, key byte included.
func headerSum(cp []byte) byte {
	var s byte
	for _, c := range cp[:sumAt] {
		s += c
	}
	return -s
}

// Scramble runs RSS's cipher over cp in place, encrypting or decrypting.
// The GM300 RSS (DOS) uses the same cipher with the same key bytes, so
// package gm300 shares it. Byte i (from 10 on, all
// but the key byte) is XORed with the low byte of a running key k; after
// each byte k becomes (rand() + plain + k) % 256, computed in signed
// 16-bit arithmetic with C's truncating division, exactly as the DLL's
// "cwd; idiv" does. rand is Microsoft C's, seeded with 1. The key byte
// takes part in the running key but is stored plain.
func Scramble(cp []byte, encrypt bool) {
	key := cp[keyAt]
	if key == 0 {
		return
	}
	var r msRand
	r.seed = 1
	k := int16(int(key) - int(cp[9]) + int(cp[8]))
	for i := serialLen; i < len(cp); i++ {
		c := cp[i]
		plain := c
		if i != keyAt {
			if encrypt {
				cp[i] = c ^ byte(k)
			} else {
				plain = c ^ byte(k)
				cp[i] = plain
			}
		}
		k = int16(r.next()) + int16(plain) + k // wraps as 16-bit, like the DLL
		k %= 256                               // Go's % truncates like C's idiv
	}
}

// msRand is the Microsoft C runtime's rand().
type msRand struct{ seed uint32 }

func (r *msRand) next() uint16 {
	r.seed = r.seed*0x343fd + 0x269ec3
	return uint16(r.seed>>16) & 0x7fff
}
