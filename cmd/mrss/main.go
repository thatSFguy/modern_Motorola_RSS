// Command mrss works with Motorola Radius 1225 codeplugs without RSS.
package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/thatSFguy/modernize_Motorola_RSS/archive"
	"github.com/thatSFguy/modernize_Motorola_RSS/codeplug"
)

const usage = `usage:
  mrss info ARCHIVE...           serial, model, date and comment
  mrss show ARCHIVE              every mode: alias, RX, TX, channel spacing
  mrss narrow ARCHIVE OUT MODE...  set modes to 12.5 kHz spacing, write a new archive
  mrss wide ARCHIVE OUT MODE...    set modes to 20/25/30 kHz spacing
                                 (MODE is a number from show, or an alias)
  mrss set ARCHIVE OUT MODE RX [TX]   retune a mode (MHz; TX defaults to RX, 0 = receive only)
  mrss alias ARCHIVE OUT MODE NAME    rename the alias a mode shows
  mrss write [-y] [-backup DIR] PORT ARCHIVE   program a radio: reads and saves it first,
                                     refuses another radio's archive, reads back after
  mrss add ARCHIVE OUT               add a mode, as RSS's Add: a copy of mode 1 showing its number
  mrss delete ARCHIVE OUT MODE        delete a mode (its alias goes if no other mode shows it)
  mrss copy ARCHIVE OUT FROM TO       overwrite mode TO with mode FROM
  mrss display ARCHIVE OUT MODE NAME|number   show an alias (new names are added) or the mode number
  mrss tot ARCHIVE OUT SECONDS        set the transmit time-out timer (0-255 s)
  mrss radiowide ARCHIVE OUT KEY=VALUE...   set Radio Wide options, e.g. b=Phone color=green
                                     (keys as in show: a b c scan unmute startup tot rekey
                                     csq handset color channels powerup protocol board)
  mrss read [-v] [-model M] PORT OUT   read a radio into a new RSS archive (read only)
  mrss ui [-addr 127.0.0.1:8225] [ARCHIVE]   edit in a browser, modelled on RSS's Mode screen
  mrss dump ARCHIVE              the plain codeplug as hex
  mrss decrypt ARCHIVE OUT       write the plain 700-byte archive
  mrss encrypt PLAIN OUT [KEY]   scramble a plain archive as RSS would (KEY 1-255, default 0x5a)
`

func main() {
	if len(os.Args) < 2 || (len(os.Args) < 3 && os.Args[1] != "ui") {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	args := os.Args[2:]
	var err error
	switch os.Args[1] {
	case "info":
		err = info(args)
	case "show":
		err = show(args)
	case "narrow":
		err = spacing(args, true)
	case "wide":
		err = spacing(args, false)
	case "set":
		err = setFreq(args)
	case "alias":
		err = setAlias(args)
	case "add", "delete", "copy", "display":
		err = modeOp(os.Args[1], args)
	case "radiowide":
		err = radioWide(args)
	case "tot":
		err = setTOT(args)
	case "write":
		err = writeRadio(args)
	case "read":
		err = readRadio(args)
	case "ui":
		err = ui(args)
	case "dump":
		err = dump(args)
	case "decrypt":
		err = decrypt(args)
	case "encrypt":
		err = encrypt(args)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mrss:", err)
		os.Exit(1)
	}
}

func load(p string) (*archive.Archive, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	a, err := archive.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return a, nil
}

func info(args []string) error {
	for _, p := range args {
		a, err := load(p)
		if err != nil {
			return err
		}
		in := a.Info()
		fmt.Printf("%s\n  serial  %s\n  model   %s\n  saved   %s\n  comment %q\n", p, a.Serial(), in.Model, in.Date, in.Comment)
	}
	return nil
}

func dump(args []string) error {
	a, err := load(args[0])
	if err != nil {
		return err
	}
	b := a.Codeplug[:]
	for o := 0; o < len(b); o += 16 {
		row := b[o:min(o+16, len(b))]
		txt := make([]byte, len(row))
		for i, c := range row {
			txt[i] = '.'
			if c >= 0x20 && c < 0x7f {
				txt[i] = c
			}
		}
		fmt.Printf("%03x: % x  %s\n", o, row, txt)
	}
	return nil
}

func decrypt(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("decrypt needs ARCHIVE and OUT")
	}
	a, err := load(args[0])
	if err != nil {
		return err
	}
	return os.WriteFile(args[1], a.Encode(0), 0o644)
}

func encrypt(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("encrypt needs PLAIN and OUT")
	}
	key := uint64(0x5a)
	if len(args) > 2 {
		var err error
		if key, err = strconv.ParseUint(args[2], 0, 8); err != nil || key == 0 {
			return fmt.Errorf("key must be 1 to 255")
		}
	}
	a, err := load(args[0])
	if err != nil {
		return err
	}
	return os.WriteFile(args[1], a.Encode(byte(key)), 0o644)
}

// vhf is the only model family whose frequencies this tool decodes.
func vhf(a *archive.Archive) error {
	if m := a.Info().Model; !strings.HasPrefix(m, "M43") {
		return fmt.Errorf("model %s: only M43 (VHF 150-174 MHz) M1225s are known", m)
	}
	return nil
}

func show(args []string) error {
	a, err := load(args[0])
	if err != nil {
		return err
	}
	if err := vhf(a); err != nil {
		return err
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		return err
	}
	in := a.Info()
	fmt.Printf("%s  serial %s  model %s  saved %s\n", args[0], a.Serial(), in.Model, in.Date)
	fmt.Println("Radio Wide:")
	for _, f := range c.RadioWide().Fields() {
		fmt.Printf("  %-22s %-22s (%s)\n", f.Label, f.Value, f.Key)
	}
	fmt.Println()
	fmt.Println(" #  alias       RX MHz      TX MHz    spacing   record")
	for _, m := range c.Modes() {
		sp := "25 kHz"
		if m.Narrow {
			sp = "12.5 kHz"
		}
		note := ""
		if m.TX != 0 && m.TX != m.RX {
			note = "  (split)"
		}
		fmt.Printf("%2d  %-8s %10s  %10s   %-8s  % x%s\n", m.Index+1, m.Alias, mhz(m.RX), mhz(m.TX), sp, m.Raw[7:], note)
	}
	return nil
}

func mhz(hz int64) string {
	if hz <= 0 {
		return "-"
	}
	return strconv.FormatFloat(float64(hz)/1e6, 'f', 4, 64)
}

func spacing(args []string, narrow bool) error {
	if len(args) < 3 {
		return fmt.Errorf("needs ARCHIVE, OUT and at least one MODE")
	}
	if _, err := os.Stat(args[1]); err == nil {
		return fmt.Errorf("%s exists: not overwriting", args[1])
	}
	a, err := load(args[0])
	if err != nil {
		return err
	}
	if err := vhf(a); err != nil {
		return err
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		return err
	}
	modes := c.Modes()
	for _, sel := range args[2:] {
		i, err := pick(modes, sel)
		if err != nil {
			return err
		}
		if err := c.SetNarrow(i, narrow); err != nil {
			return err
		}
		fmt.Printf("mode %d %s\n", i+1, modes[i].Alias)
	}
	if _, err := codeplug.Parse(a.Codeplug[:]); err != nil {
		return fmt.Errorf("edit left a bad codeplug, nothing written: %w", err)
	}
	return os.WriteFile(args[1], a.Encode(newKey()), 0o644)
}

func pick(modes []codeplug.Mode, sel string) (int, error) {
	if n, err := strconv.Atoi(sel); err == nil {
		if n < 1 || n > len(modes) {
			return 0, fmt.Errorf("mode %d: there are %d", n, len(modes))
		}
		return n - 1, nil
	}
	found := -1
	for _, m := range modes {
		if strings.EqualFold(m.Alias, sel) {
			if found >= 0 {
				return 0, fmt.Errorf("alias %s names more than one mode: use the number", sel)
			}
			found = m.Index
		}
	}
	if found < 0 {
		return 0, fmt.Errorf("no mode named %s", sel)
	}
	return found, nil
}

// newKey draws a key byte as RSS does on every save: random, never 0.
func newKey() byte {
	var b [1]byte
	for b[0] == 0 {
		rand.Read(b[:])
	}
	return b[0]
}

// edit loads an archive, applies fn to its codeplug, and writes OUT.
func edit(in, out string, fn func(*codeplug.Codeplug, []codeplug.Mode) error) error {
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s exists: not overwriting", out)
	}
	a, err := load(in)
	if err != nil {
		return err
	}
	if err := vhf(a); err != nil {
		return err
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		return err
	}
	if err := fn(c, c.Modes()); err != nil {
		return err
	}
	if _, err := codeplug.Parse(a.Codeplug[:]); err != nil {
		return fmt.Errorf("edit left a bad codeplug, nothing written: %w", err)
	}
	return os.WriteFile(out, a.Encode(newKey()), 0o644)
}

func parseMHz(s string) (int64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a frequency in MHz", s)
	}
	return int64(f*1e6 + 0.5), nil
}

func setFreq(args []string) error {
	if len(args) < 4 {
		return fmt.Errorf("set needs ARCHIVE OUT MODE RX [TX]")
	}
	rx, err := parseMHz(args[3])
	if err != nil {
		return err
	}
	tx := rx
	if len(args) > 4 {
		if tx, err = parseMHz(args[4]); err != nil {
			return err
		}
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		i, err := pick(ms, args[2])
		if err != nil {
			return err
		}
		for _, f := range []int64{rx, tx} {
			if f != 0 && !codeplug.InBand(f) {
				fmt.Fprintf(os.Stderr, "warning: %s MHz is outside 150-174 MHz; RSS calls that out of range\n", mhz(f))
			}
		}
		if err := c.SetFreq(i, rx, tx); err != nil {
			return err
		}
		fmt.Printf("mode %d %s: rx %s tx %s\n", i+1, ms[i].Alias, mhz(rx), mhz(tx))
		return nil
	})
}

func setAlias(args []string) error {
	if len(args) != 4 {
		return fmt.Errorf("alias needs ARCHIVE OUT MODE NAME")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		i, err := pick(ms, args[2])
		if err != nil {
			return err
		}
		if ms[i].AliasIndex < 0 {
			return fmt.Errorf("mode %d has no alias", i+1)
		}
		return c.SetAlias(ms[i].AliasIndex, strings.ToUpper(args[3]))
	})
}

func setTOT(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("tot needs ARCHIVE OUT SECONDS")
	}
	sec, err := strconv.Atoi(args[2])
	if err != nil {
		return fmt.Errorf("%q is not a number of seconds", args[2])
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		old := c.TOT()
		if err := c.SetTOT(sec); err != nil {
			return err
		}
		fmt.Printf("time-out timer %d s -> %d s\n", old, sec)
		return nil
	})
}

// radioWide sets Radio Wide options by key=value; values match RSS's
// wording, case ignored, and a unique start of a choice is enough.
func radioWide(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("radiowide needs ARCHIVE OUT KEY=VALUE...")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		old := c.RadioWide()
		w := old
		csqGiven := false
		for _, kv := range args[2:] {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("%q: give KEY=VALUE", kv)
			}
			csqGiven = csqGiven || strings.EqualFold(k, "csq")
			if err := setWide(&w, strings.ToLower(k), v); err != nil {
				return err
			}
		}
		ta := func(w codeplug.RadioWide) bool {
			return w.ButtonA == "Talkaround" || w.ButtonB == "Talkaround" || w.ButtonC == "Talkaround"
		}
		if ta(w) && !ta(old) && !csqGiven {
			w.TalkaroundCSQ = true // as RSS does when Talkaround is added
		}
		if !ta(w) {
			w.TalkaroundCSQ = false
		}
		if err := c.SetRadioWide(w); err != nil {
			return err
		}
		ch := codeplug.Changes(old, c.RadioWide())
		if len(ch) == 0 {
			fmt.Println("no change")
		}
		for _, l := range ch {
			fmt.Println(l)
		}
		return nil
	})
}

// choose matches v against choices: exact or a unique start, case ignored.
func choose(v string, choices ...string) (string, error) {
	var hit []string
	for _, c := range choices {
		if strings.EqualFold(c, v) {
			return c, nil
		}
		if strings.HasPrefix(strings.ToLower(c), strings.ToLower(v)) {
			hit = append(hit, c)
		}
	}
	if len(hit) == 1 {
		return hit[0], nil
	}
	return "", fmt.Errorf("%q: choose one of %s", v, strings.Join(choices, ", "))
}

func setWide(w *codeplug.RadioWide, k, v string) error {
	is := func(yes, no string) (bool, error) {
		c, err := choose(v, yes, no)
		return c == yes, err
	}
	var err error
	switch k {
	case "a", "b", "c":
		var b string
		if b, err = choose(v, codeplug.Buttons...); err == nil {
			*map[string]*string{"a": &w.ButtonA, "b": &w.ButtonB, "c": &w.ButtonC}[k] = b
		}
	case "scan":
		w.ScanButton, err = choose(v, codeplug.ScanButtons...)
	case "unmute":
		w.AndStd, err = is("AND/STD", "AND/OR")
	case "startup":
		w.StartHigh, err = is("Hi", "Low")
	case "tot":
		w.TOT, err = strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(v), "s"))
	case "rekey":
		w.TOTRekey, err = is("on", "off")
	case "csq":
		w.TalkaroundCSQ, err = is("on", "off")
	case "handset":
		w.Handset, err = is("on", "off")
	case "color", "colour":
		w.Green, err = is("Green", "Amber")
	case "channels":
		w.Channels, err = strconv.Atoi(v)
	case "powerup":
		w.Monitor, err = is("Monitor", "Standard")
	case "protocol":
		w.MOOIS2, err = is("MOOIS 2.0", "MOOIS 1.0")
		if err != nil {
			w.MOOIS2, err = is("2.0", "1.0")
		}
	case "board":
		w.BoardType, err = choose(v, codeplug.BoardTypes...)
	default:
		return fmt.Errorf("unknown key %q: a b c scan unmute startup tot rekey csq handset color channels powerup protocol board", k)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", k, err)
	}
	return nil
}

// modeOp runs the Mode screen's Add, Delete and Copy, and Display Type.
func modeOp(op string, args []string) error {
	need := map[string]int{"add": 2, "delete": 3, "copy": 4, "display": 4}[op]
	if len(args) != need {
		return fmt.Errorf("%s needs %d arguments; see mrss with no arguments", op, need)
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		switch op {
		case "add":
			i, err := c.AddMode()
			if err == nil {
				fmt.Printf("added mode %d (a copy of mode 1, showing its number)\n", i+1)
			}
			return err
		case "delete":
			i, err := pick(ms, args[2])
			if err != nil {
				return err
			}
			if err := c.DeleteMode(i); err != nil {
				return err
			}
			fmt.Printf("deleted mode %d; modes after it move up one\n", i+1)
			return nil
		case "copy":
			from, err := pick(ms, args[2])
			if err != nil {
				return err
			}
			to, err := pick(ms, args[3])
			if err != nil {
				return err
			}
			return c.CopyMode(from, to)
		}
		i, err := pick(ms, args[2])
		if err != nil {
			return err
		}
		name := strings.ToUpper(args[3])
		if strings.EqualFold(name, "number") || strings.EqualFold(name, "default") {
			return c.SetModeAlias(i, -1)
		}
		return c.SetModeNewAlias(i, name)
	})
}
