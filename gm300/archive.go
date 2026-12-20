// Package gm300 reads and writes the archive files of Motorola's Radius
// GM300 Radio Service Software (DOS, 1992-1994), which programs the
// GM300, M10, M120, M130 mobiles and the GR300 repeater.
//
// An archive is 2560 bytes: the radio's serial number in plain text, then
// an image scrambled with the same running-key XOR as the 1225 RSS (see
// docs/gm300/ARCHIVE.md for where it was found in GM300.EXE).
package gm300

import (
	"fmt"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
)

const (
	// Size is the length of an archive file.
	Size = 2560

	serialLen = 10   // the radio's serial number, plain text, never scrambled
	keyAt     = 0x10 // the key byte; 0 means the file is not scrambled
	sumAt     = 0x11 // checksum of bytes 0 to 0x10
)

// Archive is a decoded archive file.
type Archive struct {
	// Image is the plain file. Byte 0x10 holds the key the file was
	// scrambled with and 0x11 the header checksum, not radio settings.
	Image [Size]byte
}

// Decode unscrambles an archive file.
func Decode(b []byte) (*Archive, error) {
	if len(b) != Size {
		return nil, fmt.Errorf("GM300 archive is %d bytes, want %d", len(b), Size)
	}
	for _, c := range b[:serialLen] {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
			return nil, fmt.Errorf("GM300 archive does not start with a serial number")
		}
	}
	a := new(Archive)
	copy(a.Image[:], b)
	archive.Scramble(a.Image[:], false)
	if got, want := a.Image[sumAt], headerSum(a.Image[:]); got != want {
		return nil, fmt.Errorf("header checksum is %#02x, want %#02x: not a GM300 archive, or damaged", got, want)
	}
	return a, nil
}

// Encode scrambles the archive with key, as GM300 RSS does when it saves
// one, and returns the file. RSS draws a key from rand() seeded with the
// time and redraws 0; a key of 0 writes the file unscrambled, which RSS
// reads back as such. Encode sets the key and header checksum in a.Image.
func (a *Archive) Encode(key byte) []byte {
	a.Image[keyAt] = key
	a.Image[sumAt] = headerSum(a.Image[:])
	out := make([]byte, Size)
	copy(out, a.Image[:])
	archive.Scramble(out, true)
	return out
}

// Key is the key byte the file was scrambled with.
func (a *Archive) Key() byte { return a.Image[keyAt] }

// Serial is the radio's serial number, as RSS names its archives.
func (a *Archive) Serial() string { return string(a.Image[:serialLen]) }

// headerSum is the checksum RSS stores at 0x11: the two's complement of
// the sum of bytes 0 to 0x10, key byte included (GM300.EXE, the routine
// at file offset 0x507c).
func headerSum(b []byte) byte {
	var s byte
	for _, c := range b[:sumAt] {
		s += c
	}
	return -s
}
