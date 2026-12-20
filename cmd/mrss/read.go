package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

// readRadio reads the codeplug from a radio and saves it as an RSS archive.
// It sends only the commands RSS sends when reading.
func readRadio(args []string) error {
	fs := flag.NewFlagSet("read", flag.ContinueOnError)
	model := fs.String("model", "", "model number for the archive, when mrss does not know it")
	verbose := fs.Bool("v", false, "print every frame")
	untested := fs.Bool("untested", false, "save the read even if mrss has not read this model from a radio before (first tests only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("read needs PORT and OUT, e.g. mrss read /dev/ttyUSB0 MREAD (COM27 on Windows)")
	}
	port, out := fs.Arg(0), fs.Arg(1)
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s exists: not overwriting", out)
	}
	p, err := openPort(port)
	if err != nil {
		return err
	}
	defer p.Close()
	c, err := radio.Open(p)
	if err != nil {
		return err
	}
	if *verbose {
		c.Log = func(dir string, b []byte) { fmt.Fprintf(os.Stderr, "%s %q\n", dir, b) }
	}
	start := time.Now()
	img, err := c.ReadCodeplug(func(done, total int) { fmt.Fprintf(os.Stderr, "\rreading %3d/%d bytes", done, total) })
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	if !*untested {
		if err := readAllowed(img.Codeplug[:]); err != nil {
			os.WriteFile(out+".bin", img.Codeplug[:], 0o644)
			return fmt.Errorf("%v (raw image saved as %s.bin; -untested saves it as an archive, with -model if mrss does not know the model)", err, out)
		}
	}
	a, err := newArchive(&img.Codeplug, *model)
	if err != nil {
		os.WriteFile(out+".bin", img.Codeplug[:], 0o644)
		return fmt.Errorf("read OK, but %v; raw image saved as %s.bin", err, out)
	}
	m := a.Info().Model
	b := a.Encode(newKey())
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("read serial %s (%s) in %s; saved %s\n", a.Serial(), m, time.Since(start).Round(time.Second), out)
	if _, err := codeplug.Parse(a.Codeplug[:]); err != nil {
		fmt.Printf("note: mrss cannot list this codeplug's modes: %v\n", err)
	}
	return nil
}

// newArchive wraps a codeplug read from a radio as an RSS archive, today's
// date, no comment. model may be empty if mrss knows the model bytes.
func newArchive(cp *[radio.CodeplugSize]byte, model string) (*archive.Archive, error) {
	if model == "" {
		if m, err := codeplug.ModelOf(cp[:]); err == nil {
			model = m.Number // RSS's model table: the trailer RSS would write
		}
	}
	if model == "" {
		return nil, fmt.Errorf("model bytes % x are new to mrss: give -model (the model on the radio's label)", cp[0x0a:0x0d])
	}
	if len(model) != 12 {
		return nil, fmt.Errorf("model %q: RSS models are 12 characters", model)
	}
	a := &archive.Archive{Codeplug: *cp}
	var t bytes.Buffer
	t.WriteString("JKAS01")
	t.WriteString(model)
	t.WriteString(time.Now().Format("Jan 02 2006"))
	t.WriteByte(0)
	copy(a.Trailer[:], t.Bytes())
	return a, nil
}

// readAllowed reports whether a read of this codeplug may be saved as an
// archive without -untested: only models mrss has read from a radio
// before. Model bytes mrss does not know are a model nobody has tried.
func readAllowed(cp []byte) error {
	m, err := codeplug.ModelOf(cp)
	if err != nil {
		return fmt.Errorf("%v: mrss has not read this model from a radio before", err)
	}
	return m.Radio()
}

// openPort opens the radio's serial port; tests swap in the simulator.
var openPort = radio.OpenPort
