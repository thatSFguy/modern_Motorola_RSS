package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/thatSFguy/modernize_Motorola_RSS/archive"
	"github.com/thatSFguy/modernize_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modernize_Motorola_RSS/radio"
)

// knownModels maps codeplug bytes 0x0A–0x0C to the model RSS writes in
// the archive trailer, as seen in archives RSS saved. RSS's own rule is
// not decoded yet, so anything else needs -model.
var knownModels = map[[3]byte]string{
	{0x0c, 0x02, '1'}: "M43DGC90J2AA",
	{0x11, 0x09, '1'}: "M34DGC90E2AA",
	{0x11, 0x08, '1'}: "M44DGC90E2AA",
}

// readRadio reads the codeplug from a radio and saves it as an RSS archive.
// It sends only the commands RSS sends when reading.
func readRadio(args []string) error {
	fs := flag.NewFlagSet("read", flag.ContinueOnError)
	model := fs.String("model", "", "model number for the archive, when mrss does not know it")
	verbose := fs.Bool("v", false, "print every frame")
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
	p, err := radio.OpenPort(port)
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
	var a archive.Archive
	a.Codeplug = img.Codeplug
	m := *model
	if m == "" {
		var key [3]byte
		copy(key[:], img.Codeplug[0x0a:0x0d])
		m = knownModels[key]
	}
	if m == "" {
		os.WriteFile(out+".bin", img.Codeplug[:], 0o644)
		return fmt.Errorf("read OK, but model bytes % x are new to mrss: raw image saved as %s.bin; run again with -model (the model on the radio's label)", img.Codeplug[0x0a:0x0d], out)
	}
	if len(m) != 12 {
		return fmt.Errorf("model %q: RSS models are 12 characters", m)
	}
	var t bytes.Buffer
	t.WriteString("JKAS01")
	t.WriteString(m)
	t.WriteString(time.Now().Format("Jan 02 2006"))
	t.WriteByte(0)
	copy(a.Trailer[:], t.Bytes())
	// The radio holds RSS's key and header check bytes too; keep the
	// image as read and let Encode set both for this file.
	b := a.Encode(newKey())
	if _, err := archive.Decode(b); err != nil {
		return err
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("read serial %s (%s) in %s; saved %s\n", a.Serial(), m, time.Since(start).Round(time.Second), out)
	if _, err := codeplug.Parse(a.Codeplug[:]); err != nil {
		fmt.Printf("note: mrss cannot list this codeplug's modes: %v\n", err)
	}
	return nil
}
