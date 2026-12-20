package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

// writeRadio programs a radio from an archive, the safe way round:
// read and save the radio first, refuse another radio's archive, show
// what will change and ask, write as RSS does, then read back and compare.
func writeRadio(args []string) error {
	fs := flag.NewFlagSet("write", flag.ContinueOnError)
	yes := fs.Bool("y", false, "do not ask before writing")
	backupDir := fs.String("backup", "", "where to save the read taken before writing (default: beside ARCHIVE)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return fmt.Errorf("write needs PORT and ARCHIVE, e.g. mrss write /dev/ttyUSB0 MNEW")
	}
	port, src := fs.Arg(0), fs.Arg(1)
	want, err := load(src)
	if err != nil {
		return err
	}
	dir := *backupDir
	if dir == "" {
		dir = filepath.Dir(src)
	}
	p, err := radio.OpenPort(port)
	if err != nil {
		return err
	}
	defer p.Close()

	fmt.Fprintln(os.Stderr, "reading the radio first, for a backup")
	plan, err := prepareWrite(p, want, dir, progress("reading"))
	if plan != nil && plan.backup != "" {
		fmt.Printf("backup of the radio as it was: %s\n", plan.backup)
	}
	if err != nil {
		return err
	}
	if len(plan.changes) == 0 {
		fmt.Println("the radio already matches the archive: nothing to write")
		return nil
	}
	fmt.Printf("writing %s to radio %s will change:\n", src, want.Serial())
	for _, c := range plan.changes {
		fmt.Println("  " + c)
	}
	if !*yes {
		fmt.Print("type yes to write: ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(line) != "yes" {
			return fmt.Errorf("not written")
		}
	}
	if _, err := writeAndCheck(p, want, plan.backup, progress("writing")); err != nil {
		return err
	}
	fmt.Println("written and read back: the radio matches the archive")
	return nil
}

// writePlan is what prepareWrite found.
type writePlan struct {
	before  *radio.Image
	backup  string   // the read, saved as an archive
	changes []string // what writing will change, in words
}

// prepareWrite checks want, reads the radio and saves that read in dir,
// refuses another radio's archive, and lists what writing would change.
// The radio is not written.
func prepareWrite(p radio.Port, want *archive.Archive, dir string, prog func(int, int)) (*writePlan, error) {
	if err := editable(want); err != nil {
		return nil, err
	}
	c, err := codeplug.Parse(want.Codeplug[:])
	if err != nil {
		return nil, fmt.Errorf("the archive's codeplug: %w: not writing it", err)
	}
	if err := c.Model.Radio(); err != nil {
		return nil, err
	}
	before, err := radio.ReadCodeplug(p, prog)
	if err != nil {
		return nil, err
	}
	plan := &writePlan{before: before}
	if plan.backup, err = saveRead(&before.Codeplug, want.Info().Model, dir, "MB"); err != nil {
		return nil, fmt.Errorf("saving the backup: %w", err)
	}
	if err := radio.SameRadio(&before.Codeplug, &want.Codeplug); err != nil {
		return plan, err
	}
	plan.changes = describe(&before.Codeplug, &want.Codeplug)
	return plan, nil
}

// writeAndCheck writes want and reads the radio back to compare. The
// caller has run prepareWrite on this radio first.
func writeAndCheck(p radio.Port, want *archive.Archive, backup string, prog func(int, int)) (*radio.Image, error) {
	if err := radio.WriteCodeplug(p, &want.Codeplug, prog); err != nil {
		return nil, fmt.Errorf("%w; the radio may be part-written: write it again, or restore %s", err, backup)
	}
	after, err := radio.ReadCodeplug(p, prog)
	if err != nil {
		return nil, fmt.Errorf("written, but the read-back failed: %w; read the radio again to check", err)
	}
	for i := radio.WriteFrom; i < radio.CodeplugSize; i++ {
		if after.Codeplug[i] != want.Codeplug[i] {
			return after, fmt.Errorf("read-back differs at codeplug %#03x (%#02x, want %#02x): write again, or restore %s", i, after.Codeplug[i], want.Codeplug[i], backup)
		}
	}
	return after, nil
}

// saveRead saves a codeplug read from a radio as an RSS archive named
// prefix plus the time, e.g. MB063111, in dir. It never overwrites.
func saveRead(cp *[radio.CodeplugSize]byte, model, dir, prefix string) (string, error) {
	a, err := newArchive(cp, model)
	if err != nil {
		return "", err
	}
	for i := 0; ; i++ {
		name := prefix + time.Now().Format("150405")
		if i > 0 {
			name = fmt.Sprintf("%s%05d", prefix[:min(len(prefix), 3)], time.Now().UnixMilli()%100000)
		}
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(err) && i < 3 {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(a.Encode(newKey()))
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return path, err
	}
}

func progress(what string) func(int, int) {
	return func(done, total int) {
		fmt.Fprintf(os.Stderr, "\r%s %3d/%d bytes", what, done, total)
		if done == total {
			fmt.Fprintln(os.Stderr)
		}
	}
}

// describe lists what writing want over have would change, in words
// where mrss knows the bytes and as offsets where it does not.
func describe(have, want *[radio.CodeplugSize]byte) []string {
	var out []string
	hc, herr := codeplug.Parse(append([]byte(nil), have[:]...))
	wc, werr := codeplug.Parse(append([]byte(nil), want[:]...))
	known := map[int]bool{0x3e: true, 0x3f: true, 0x40: true, 0x41: true, 0x42: true, 0x43: true, 0x6b: true,
		0x5c: true, 0x5d: true, 0x69: true, 0x6a: true} // talkaround: used end, table address
	if herr == nil && werr == nil {
		out = append(out, codeplug.Changes(hc.RadioWide(), wc.RadioWide())...)
		out = append(out, codeplug.ScanChanges(hc.Scan(), wc.Scan())...)
		out = append(out, codeplug.AccChanges(hc.Accessories(), wc.Accessories())...)
		out = append(out, codeplug.PhoneChanges(hc, wc)...)
		out = append(out, codeplug.SignallingChanges(hc.Signalling(), wc.Signalling())...)
		for o := 0x52; o <= 0x59; o++ {
			known[o] = true
		}
		for _, o := range []int{0x47, 0x48, 0x4c, 0x4d, 0x4f} {
			known[o] = true
		}
		if have[0x46]&^0x2b == want[0x46]&^0x2b { // handset; accessory audio
			known[0x46] = true
		}
		if have[0x49]&^0xfa == want[0x49]&^0xfa { // 0x10 scan button, the rest Scan screen
			known[0x49] = true
		}
		if have[0x5a]&^0x53 == want[0x5a]&^0x53 {
			known[0x5a] = true
		}
		hm, wm := hc.Modes(), wc.Modes()
		if len(hm) != len(wm) {
			out = append(out, fmt.Sprintf("number of modes %d -> %d", len(hm), len(wm)))
		}
		name := func(m codeplug.Mode) string {
			if m.AliasIndex < 0 {
				return "(shows its number)"
			}
			return m.Alias
		}
		for i := range max(len(hm), len(wm)) {
			switch {
			case i >= len(wm):
				out = append(out, fmt.Sprintf("mode %d %s removed", i+1, name(hm[i])))
				continue
			case i >= len(hm):
				out = append(out, fmt.Sprintf("mode %d added: %s, RX/TX %s/%s", i+1, name(wm[i]), mhz(wm[i].RX), mhz(wm[i].TX)))
				continue
			}
			// Bits 0-2 of byte 13 follow Talkaround and RX; not news.
			hr, wr := hm[i].Raw, wm[i].Raw
			hr[13] &^= 7
			wr[13] &^= 7
			if hr == wr && hm[i].Alias == wm[i].Alias {
				continue
			}
			var d []string
			if name(hm[i]) != name(wm[i]) {
				d = append(d, fmt.Sprintf("alias %s -> %s", name(hm[i]), name(wm[i])))
			}
			if hm[i].RX != wm[i].RX || hm[i].TX != wm[i].TX {
				d = append(d, fmt.Sprintf("RX/TX %s/%s -> %s/%s", mhz(hm[i].RX), mhz(hm[i].TX), mhz(wm[i].RX), mhz(wm[i].TX)))
			}
			if hm[i].Narrow != wm[i].Narrow {
				d = append(d, map[bool]string{true: "-> 12.5 kHz", false: "-> 25 kHz"}[wm[i].Narrow])
			}
			if hm[i].RXSq != wm[i].RXSq {
				d = append(d, fmt.Sprintf("RX squelch %s -> %s", hm[i].RXSq, wm[i].RXSq))
			}
			if hm[i].TXSq != wm[i].TXSq {
				d = append(d, fmt.Sprintf("TX squelch %s -> %s", hm[i].TXSq, wm[i].TXSq))
			}
			if hm[i].ModeOptions != wm[i].ModeOptions {
				d = append(d, fmt.Sprintf("options %s -> %s", strings.Join(optionWords(hm[i]), " "), strings.Join(optionWords(wm[i]), " ")))
			}
			if len(d) == 0 {
				d = append(d, "other bytes of its record")
			}
			out = append(out, fmt.Sprintf("mode %d %s: %s", i+1, name(wm[i]), strings.Join(d, "; ")))
		}
		// The layout (block addresses, used end) follows the modes and
		// aliases, and the talkaround table follows the modes' RX.
		for o := 0x5c; o <= 0x6a; o++ {
			known[o] = true
		}
		for k, cp := range []*[radio.CodeplugSize]byte{have, want} {
			if at := talkTable(cp); at != 0 {
				for o := at; o <= at+3*len([][]codeplug.Mode{hm, wm}[k]); o++ {
					known[o] = true
				}
			}
		}
		he, we := int(have[0x5c])<<8|int(have[0x5d]), int(want[0x5c])<<8|int(want[0x5d])
		for o := min(he, we); o < max(he, we) && o < radio.CodeplugSize; o++ {
			known[o] = true // used in one, free in the other
		}
		for _, c := range []*codeplug.Codeplug{hc, wc} {
			for _, b := range c.Blocks {
				if b.Type == codeplug.TypeModes || b.Type == codeplug.TypeAliases {
					for o := b.At; o < b.At+3+b.Count*b.Size; o++ {
						known[o] = true
					}
				}
			}
		}
		// Other blocks only moved if their bytes are the same.
		for _, hb := range hc.Blocks {
			for _, wb := range wc.Blocks {
				if hb.Type != wb.Type || hb.Type == codeplug.TypeModes || hb.Type == codeplug.TypeAliases {
					continue
				}
				hs, he := hb.At, hb.At+3+hb.Count*hb.Size
				ws, we := wb.At, wb.At+3+wb.Count*wb.Size
				if string(have[hs:he]) == string(want[ws:we]) {
					for o := hs; o < he; o++ {
						known[o] = true
					}
					for o := ws; o < we; o++ {
						known[o] = true
					}
				}
			}
		}
	}
	var other []string
	for i := radio.WriteFrom; i < radio.CodeplugSize; i++ {
		if have[i] != want[i] && !known[i] {
			other = append(other, fmt.Sprintf("%#03x", i))
		}
	}
	if len(other) > 0 {
		out = append(out, "bytes mrss cannot name yet: "+strings.Join(other, " "))
	}
	return out
}

// talkTable is where the talkaround table sits in cp, or 0.
func talkTable(cp *[radio.CodeplugSize]byte) int {
	if a := int(cp[0x69])<<8 | int(cp[0x6a]); a >= radio.CodeplugAddr && a < radio.CodeplugAddr+radio.CodeplugSize {
		return a - radio.CodeplugAddr
	}
	return 0
}
