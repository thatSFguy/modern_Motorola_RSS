// Command mrss works with Motorola Radius 1225 codeplugs without RSS.
package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
)

// version is set by the release build (-ldflags "-X main.version=v1.2.3").
var version = "dev"

const usage = `usage:
  mrss                           the browser UI (same as mrss ui), for double-clicking
  mrss version                   which release this is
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
  mrss squelch ARCHIVE OUT MODE RX [TX]   RX/TX: csq, tpl:67.0, dpl:023 or inv:023; no TX = as RX
  mrss options ARCHIVE OUT MODE KEY=on|off...   busy (TX inhibit on busy / busy lockout),
                                     xpand, high (power), local; a P1225: vox=on saver=Off|Short|Medium|Long
                                     (instead of local)
  mrss scanchannel ARCHIVE OUT MODE   P1225: make a mode a Scan channel (mrss set makes it Conventional)
  mrss battery ARCHIVE OUT KEY=VALUE...   P1225 Battery Options: indicator=on type=NiMH offset=0.05
                                     low=Off|Light|Tone|Lght/Tone
  mrss scan ARCHIVE OUT KEY=VALUE...   the Scan screen: list=1,3,5|all|none talkback=on
                                     activetone=on priority=none|single|dual prio=MODE
                                     priotone=on hang=SECONDS sample=SECONDS
  mrss accessories ARCHIVE OUT KEY=VALUE...   External Accessories: type=remote delay=2.5
                                     rxaudio=flat|muted extmic=on|off txflat=pre|post
                                     pinN=FUNCTION pinN.dir=in|out pinN.debounce=on pinN.level=high
                                     (N: 4 6 8 9 12 14; FUNCTION by unique prefix, e.g. pin4=csq)
  mrss settings ARCHIVE                print the archive's settings as JSON (read only; for other
                                     programs, such as a Plexport node's dashboard)
  mrss phones ARCHIVE OUT ENTRY...|none   replace the Phone List: NUMBER, NUMBER:num
                                     (show the number) or NUMBER:alias=NAME; digits * #
  mrss signalling ARCHIVE OUT KEY=VALUE...   edit DTMF/Phone system 1 (system=N for another):
                                     access=* deaccess=# sidetone=on shortsidetone=on
                                     automonitor=on nooverridebcl=on duration=297ms|continuous
                                     interval=66ms pretime=0.495 pause=1.9965 (RSS cannot add one)
  mrss phonesys ARCHIVE OUT MODE N   mode MODE uses DTMF/Phone system N as its Phone Sys (0: none)
  mrss tot ARCHIVE OUT SECONDS        set the transmit time-out timer (0-255 s)
  mrss radiowide ARCHIVE OUT KEY=VALUE...   set Radio Wide options, e.g. b=Phone color=green
                                     (keys as in show: a b c scan unmute startup tot rekey
                                     csq handset color channels powerup protocol board;
                                     a P1225 has sidevoice and accessories instead of
                                     scan startup handset color channels)
  mrss read [-v] [-model M] [-untested] PORT OUT   read a radio into a new RSS archive (read only;
                                     a model not yet tried on a radio needs -untested)
  mrss ui [-addr 127.0.0.1:8225] [-open=false] [-sim] [ARCHIVE]   edit in a browser (opened for you), modelled on RSS
  mrss dump ARCHIVE              the plain codeplug as hex
  mrss decrypt ARCHIVE OUT       write the plain archive (700 bytes; GM300 family: 2560)
  mrss encrypt PLAIN OUT [KEY]   scramble a plain archive as RSS would (KEY 1-255, default 0x5a)
`

// main hands the arguments to run, which the tests call too.
func main() { os.Exit(run(os.Args[1:])) }

// run is the command line: argv without the program name, and the exit code.
func run(argv []string) int {
	if len(argv) == 0 {
		// Started with no arguments, as a double-click does: open the UI.
		argv = []string{"ui"}
	}
	if len(argv) == 1 && (argv[0] == "version" || argv[0] == "-version" || argv[0] == "--version") {
		fmt.Println("mrss", version)
		return 0
	}
	if len(argv) < 2 && argv[0] != "ui" {
		fmt.Fprint(os.Stderr, usage+gm300Usage)
		return 2
	}
	args := argv[1:]
	if ok, err := gm300Cmd(argv[0], args); ok {
		if err != nil {
			fmt.Fprintln(os.Stderr, "mrss:", err)
			return 1
		}
		return 0
	}
	var err error
	switch argv[0] {
	case "info":
		err = info(args)
	case "show":
		err = show(args)
	case "settings":
		err = settingsJSON(args, os.Stdout)
	case "narrow":
		err = spacing(args, true)
	case "wide":
		err = spacing(args, false)
	case "set":
		err = setFreq(args)
	case "alias":
		err = setAlias(args)
	case "accessories":
		err = accCmd(args)
	case "scan":
		err = scanCmd(args)
	case "phones":
		err = phonesCmd(args)
	case "signalling":
		err = signallingCmd(args)
	case "phonesys":
		err = phoneSysCmd(args)
	case "squelch":
		err = squelchCmd(args)
	case "options":
		err = optionsCmd(args)
	case "scanchannel":
		err = scanChannelCmd(args)
	case "battery":
		err = batteryCmd(args)
	case "add", "delete", "copy", "display":
		err = modeOp(argv[0], args)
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
		fmt.Fprint(os.Stderr, usage+gm300Usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mrss:", err)
		return 1
	}
	return 0
}

func load(p string) (*archive.Archive, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	a, err := archive.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, notYet(b, err))
	}
	return a, nil
}

// notYet replaces a 1225 decode error with the file's family, when it is
// another one.
func notYet(b []byte, err error) error {
	if f := archive.Identify(b); f != "" {
		return fmt.Errorf("this is %s, which this command does not work on (run mrss alone for the ones that do)", f)
	}
	return err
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
	hexDump(a.Codeplug[:])
	return nil
}

// hexDump prints b as rows of 16 bytes with their offset and ASCII.
func hexDump(b []byte) {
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

// editable refuses an archive of a model mrss does not edit yet (see
// codeplug/models.go): the model comes from codeplug bytes 0x0A–0x0C, as
// RSS finds it.
func editable(a *archive.Archive) error {
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		return err
	}
	return c.Model.Editable()
}

func show(args []string) error {
	a, err := load(args[0])
	if err != nil {
		return err
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		return err
	}
	in := a.Info()
	fmt.Printf("%s  serial %s  model %s  saved %s\n", args[0], a.Serial(), in.Model, in.Date)
	if err := c.Model.Editable(); err != nil {
		fmt.Printf("note: %v.\nOnly the frequencies below are known to be right; the rest is read as an M1225's.\n", err)
	}
	rpt := c.Model.Product == codeplug.Repeater
	fmt.Println("Radio Wide:")
	fields := c.RadioWide().Fields()
	if r, err := c.RepeaterWide(); err == nil {
		fields = r.Fields()
	}
	for _, f := range fields {
		fmt.Printf("  %-22s %-24s (%s)\n", f.Label, f.Value, f.Key)
	}
	if r, err := c.RepeaterWide(); err == nil && r.CWIDSettings != nil {
		fmt.Println("CWID Signalling:")
		for _, f := range cwidFields(*r.CWIDSettings) {
			fmt.Printf("  %-22s %-24s (%s)\n", f.Label, f.Value, f.Key)
		}
	}
	fmt.Println()
	if rpt { // RSS greys Phone List and Scan; External Accessories and Signalling are unchecked
		fmt.Println("(R1225: External Accessories and Signalling are not shown: not yet checked on an R1225)")
	}
	if rpt {
		fmt.Println()
	} else if b, err := c.Battery(); err == nil {
		fmt.Println("Battery Options (F3):")
		for _, f := range b.Fields() {
			fmt.Printf("  %-26s %-12s (%s)\n", f.Label, f.Value, f.Key)
		}
	} else {
		fmt.Println("External Accessories (F4):")
		for _, l := range accText(c) {
			fmt.Println("  " + l)
		}
	}
	fmt.Println()
	if !rpt {
		showOthers(c)
	}
	fmt.Println(" #  alias       RX MHz      TX MHz    spacing   RX squelch     TX squelch     options")
	for _, m := range c.Modes() {
		sp := "25 kHz"
		if m.Narrow {
			sp = "12.5 kHz"
		}
		name := m.Alias
		switch {
		case rpt:
			name = m.RptAlias
		case m.AliasIndex < 0:
			name = "(number)"
		}
		if m.Scan {
			fmt.Printf("%2d  %-8s %10s  %10s   %-8s  %-14s %-14s %s\n", m.Index+1, name, "scan", "-", "", "", "",
				strings.Join(optionWords(m), " "))
			continue
		}
		fmt.Printf("%2d  %-8s %10s  %10s   %-8s  %-14s %-14s %s\n", m.Index+1, name, mhz(m.RX), mhz(m.TX), sp,
			m.RXSq, m.TXSq, strings.Join(optionWords(m), " "))
	}
	return nil
}

// showOthers prints the Phone List, Signalling and Scan screens.
func showOthers(c *codeplug.Codeplug) {
	fmt.Println("Phone List (F7):")
	for _, l := range phoneText(c) {
		fmt.Println("  " + l)
	}
	fmt.Println()
	fmt.Println("Signalling (F6):")
	for _, l := range sigText(c) {
		fmt.Println("  " + l)
	}
	fmt.Println()
	fmt.Println("Scan (F8):")
	if c.Model.Product == codeplug.Portable {
		fmt.Println("  (not shown: not yet checked on a portable)")
	}
	for _, l := range scanText(c) {
		if c.Model.Product == codeplug.Portable {
			break
		}
		fmt.Println("  " + l)
	}
	fmt.Println()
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
	if err := editable(a); err != nil {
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
	if err := editable(a); err != nil {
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
			if f != 0 && !c.Model.Band.In(f) {
				fmt.Fprintf(os.Stderr, "warning: %s MHz is outside %s; RSS calls that out of range\n", mhz(f), c.Model.Band)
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
		if r, err := c.RepeaterWide(); err == nil {
			return repeaterWide(c, r, args[2:])
		}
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
		list := codeplug.Buttons
		if w.Portable {
			list = codeplug.PortableButtons
		}
		if b, err = choose(v, list...); err == nil {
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
	case "sidevoice":
		w.VoxBeep, err = is("Beep Side", "Voice Side")
		if err != nil {
			w.VoxBeep, err = is("beep", "voice")
		}
	case "accessories":
		w.Accessories, err = choose(v, codeplug.PortableAccessories...)
	default:
		if w.Portable {
			return fmt.Errorf("unknown key %q: a b c unmute tot rekey csq sidevoice accessories powerup protocol board", k)
		}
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

// optionWords lists a mode's options for show and the write preview.
func optionWords(m codeplug.Mode) []string {
	w := []string{map[bool]string{true: "high", false: "low"}[m.PowerHigh]}
	if m.RptAlias != "" { // a repeater
		return append(w, "alias="+m.RptAlias, fmt.Sprintf("tot=%ds", m.RptTOT))
	}
	if m.BatterySaver != "" { // a portable
		w = append(w, "saver-"+strings.ToLower(m.BatterySaver))
		if m.VOX {
			w = append(w, "vox")
		}
	} else {
		w = append(w, map[bool]string{true: "local", false: "distance"}[m.Local])
	}
	if m.BusyInhibit {
		if m.RXSq.Type == "CSQ" {
			w = append(w, "tx-inhibit-on-busy")
		} else {
			w = append(w, "busy-lockout")
		}
	}
	if m.XPand {
		w = append(w, "x-pand")
	}
	return w
}

// parseSquelch reads csq, tpl:67.0 (or tpl:67), dpl:023, inv:023.
func parseSquelch(s string) (codeplug.Squelch, error) {
	kind, val, _ := strings.Cut(strings.ToLower(s), ":")
	switch kind {
	case "csq":
		return codeplug.Squelch{Type: "CSQ"}, nil
	case "tpl":
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return codeplug.Squelch{}, fmt.Errorf("%q: tpl needs a tone in Hz, e.g. tpl:100.0", s)
		}
		return codeplug.Squelch{Type: "TPL", Tone: f}, nil
	case "dpl", "inv":
		if val == "" {
			return codeplug.Squelch{}, fmt.Errorf("%q: needs a code, e.g. %s:023", s, kind)
		}
		t := map[string]string{"dpl": "DPL", "inv": "INV.DPL"}[kind]
		return codeplug.Squelch{Type: t, Code: fmt.Sprintf("%03s", val)}, nil
	}
	return codeplug.Squelch{}, fmt.Errorf("%q: squelch is csq, tpl:HZ, dpl:CODE or inv:CODE", s)
}

func squelchCmd(args []string) error {
	if len(args) != 4 && len(args) != 5 {
		return errors.New("squelch ARCHIVE OUT MODE RX [TX]")
	}
	rx, err := parseSquelch(args[3])
	if err != nil {
		return err
	}
	tx := rx
	if len(args) == 5 {
		if tx, err = parseSquelch(args[4]); err != nil {
			return err
		}
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		i, err := pick(ms, args[2])
		if err != nil {
			return err
		}
		if err := c.SetSquelch(i, rx, tx); err != nil {
			return err
		}
		m := c.Modes()[i]
		fmt.Printf("mode %d: RX %s, TX %s\n", i+1, m.RXSq, m.TXSq)
		return nil
	})
}

func optionsCmd(args []string) error {
	if len(args) < 4 {
		return errors.New("options ARCHIVE OUT MODE KEY=on|off...")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		i, err := pick(ms, args[2])
		if err != nil {
			return err
		}
		o := ms[i].ModeOptions
		for _, kv := range args[3:] {
			k, v, _ := strings.Cut(strings.ToLower(kv), "=")
			if k == "alias" { // R1225
				o.RptAlias = v
				continue
			}
			if k == "tot" { // R1225
				if o.RptTOT, err = strconv.Atoi(strings.TrimSuffix(v, "s")); err != nil {
					return fmt.Errorf("tot: %q is not a number of seconds", v)
				}
				continue
			}
			if k == "saver" {
				if o.BatterySaver, err = choose(v, codeplug.BatterySavers...); err != nil {
					return fmt.Errorf("saver: %w", err)
				}
				continue
			}
			on := v == "on" || v == "yes" || v == "true" || v == "1"
			if !on && v != "off" && v != "no" && v != "false" && v != "0" {
				return fmt.Errorf("%q: give on or off", kv)
			}
			switch k {
			case "busy":
				o.BusyInhibit = on
			case "xpand":
				o.XPand = on
			case "high", "power":
				o.PowerHigh = on
			case "local":
				o.Local = on
			case "vox":
				o.VOX = on
			default:
				return fmt.Errorf("%q: options are busy, xpand, high and local (a P1225: vox and saver instead of local; an R1225: alias=NN tot=SECONDS, no busy or local)", kv)
			}
		}
		if err := c.SetOptions(i, o); err != nil {
			return err
		}
		if o.BusyInhibit && !c.Modes()[i].BusyInhibit {
			fmt.Println("note: busy is off: RSS turns it off when the battery saver is on")
		}
		fmt.Printf("mode %d: %s\n", i+1, strings.Join(optionWords(c.Modes()[i]), " "))
		return nil
	})
}

func scanText(c *codeplug.Codeplug) []string {
	s := c.Scan()
	on := map[bool]string{true: "on", false: "off"}
	list := "none"
	if len(s.List) > 0 {
		list = strings.Trim(strings.ReplaceAll(fmt.Sprint(s.List), " ", ","), "[]")
	}
	out := []string{
		fmt.Sprintf("Scan list (list)        %s", list),
		fmt.Sprintf("Scan talkback           %s", on[s.TalkBack]),
		fmt.Sprintf("Active channel tone     %s", on[s.ActiveTone]),
		fmt.Sprintf("Scan hang time (hang)   %.3f s", s.HangTime),
		fmt.Sprintf("Priority type           %s", s.Priority),
	}
	if s.Priority != "Non-priority" {
		out = append(out,
			fmt.Sprintf("Priority one channel    mode %d (prio)", s.PriorityMode),
			fmt.Sprintf("Priority sampling rate  %.3f s (sample)", s.SampleRate),
			fmt.Sprintf("Priority channel tone   %s (priotone)", on[s.PriorityTone]))
	}
	if !c.ScanAvailable() {
		out = append(out, "(RSS shows the Scan screen only with a scan button: set scan= on the Radio Wide screen)")
	}
	return out
}

func scanCmd(args []string) error {
	if len(args) < 3 {
		return errors.New("scan ARCHIVE OUT KEY=VALUE...")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		s := c.Scan()
		for _, kv := range args[2:] {
			k, v, ok := strings.Cut(strings.ToLower(kv), "=")
			if !ok {
				return fmt.Errorf("%q: give KEY=VALUE", kv)
			}
			flag := func() (bool, error) {
				switch v {
				case "on", "yes", "true", "1":
					return true, nil
				case "off", "no", "false", "0":
					return false, nil
				}
				return false, fmt.Errorf("%q: give on or off", kv)
			}
			secs := func() (float64, error) {
				f, err := strconv.ParseFloat(strings.TrimSuffix(v, "s"), 64)
				if err != nil {
					return 0, fmt.Errorf("%q: give seconds", kv)
				}
				return f, nil
			}
			var err error
			switch k {
			case "list":
				s.List = nil
				switch v {
				case "none":
				case "all":
					for n := 1; n <= min(len(ms), 16); n++ {
						s.List = append(s.List, n)
					}
				default:
					for _, p := range strings.Split(v, ",") {
						n, err := pick(ms, p)
						if err != nil {
							return err
						}
						s.List = append(s.List, n+1)
					}
				}
			case "talkback":
				s.TalkBack, err = flag()
			case "activetone":
				s.ActiveTone, err = flag()
			case "priotone":
				s.PriorityTone, err = flag()
			case "hang":
				s.HangTime, err = secs()
			case "sample":
				s.SampleRate, err = secs()
			case "priority":
				t, ok := map[string]string{"none": "Non-priority", "non": "Non-priority", "single": "Single Priority", "dual": "Dual Priority"}[v]
				if !ok {
					return fmt.Errorf("%q: priority is none, single or dual", kv)
				}
				s.Priority = t
			case "prio":
				n, err := pick(ms, v)
				if err != nil {
					return err
				}
				s.PriorityMode = n + 1
			default:
				return fmt.Errorf("%q: keys are list talkback activetone priority prio priotone hang sample", kv)
			}
			if err != nil {
				return err
			}
		}
		if err := c.SetScan(s); err != nil {
			return err
		}
		for _, l := range scanText(c) {
			fmt.Println(l)
		}
		return nil
	})
}

func accText(c *codeplug.Codeplug) []string {
	a := c.Accessories()
	yes := map[bool]string{true: "yes", false: "no"}
	out := []string{
		fmt.Sprintf("Acc external (type)       %s (custom: %s)", a.Type, yes[a.Custom]),
		fmt.Sprintf("Power-up delay (delay)    %.1f s", a.PowerUpDelay),
		fmt.Sprintf("RX audio output (rxaudio) %s", map[bool]string{true: "Unmuted/Flat (pin 11, unsquelched)", false: "Muted/De-emphasized"}[a.RXUnmuted]),
		fmt.Sprintf("External mic (extmic)     %s", map[bool]string{true: "External Mic. Audio", false: "No External Mic."}[a.ExtMic]),
		fmt.Sprintf("TX flat audio (txflat)    %s", map[bool]string{true: "Post limiter", false: "Pre limiter"}[a.TXPost]),
	}
	for _, p := range a.Pins {
		dir := map[bool]string{true: "output", false: "input"}[p.Output]
		deb := ""
		if !p.Output {
			deb = ", debounce " + map[bool]string{true: "on", false: "off"}[p.Debounce]
		}
		out = append(out, fmt.Sprintf("Pin %-2d %-18s %s, %s%s, active %s", p.Pin, fmt.Sprintf("(pin%d)", p.Pin), p.Function, dir, deb,
			map[bool]string{true: "high", false: "low"}[p.ActiveHigh]))
	}
	return out
}

func accCmd(args []string) error {
	if len(args) < 3 {
		return errors.New("accessories ARCHIVE OUT KEY=VALUE...")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		a := c.Accessories()
		// The type first: it loads a preset that other keys then change.
		rest := args[2:]
		for _, kv := range rest {
			k, v, _ := strings.Cut(kv, "=")
			if strings.EqualFold(k, "type") {
				t, err := choose(v, codeplug.AccTypes...)
				if err != nil {
					return fmt.Errorf("type: %w", err)
				}
				a.Type = t
				if err := c.SetAccessories(a); err != nil {
					return err
				}
				a = c.Accessories()
			}
		}
		for _, kv := range rest {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("%q: give KEY=VALUE", kv)
			}
			k, lv := strings.ToLower(k), strings.ToLower(v)
			pick2 := func(a, b string) (bool, error) {
				switch lv {
				case a, "on", "yes", "true":
					return true, nil
				case b, "off", "no", "false":
					return false, nil
				}
				return false, fmt.Errorf("%q: give %s or %s", kv, a, b)
			}
			var err error
			switch {
			case k == "type":
			case k == "delay":
				a.PowerUpDelay, err = strconv.ParseFloat(strings.TrimSuffix(lv, "s"), 64)
			case k == "rxaudio":
				a.RXUnmuted, err = pick2("flat", "muted")
			case k == "extmic":
				a.ExtMic, err = pick2("on", "off")
			case k == "txflat":
				a.TXPost, err = pick2("post", "pre")
			case strings.HasPrefix(k, "pin"):
				name, field, _ := strings.Cut(strings.TrimPrefix(k, "pin"), ".")
				n, perr := strconv.Atoi(name)
				i := slices.IndexFunc(a.Pins, func(p codeplug.Pin) bool { return p.Pin == n })
				if perr != nil || i < 0 {
					return fmt.Errorf("%q: pins are 4 6 8 9 12 14", kv)
				}
				p := &a.Pins[i]
				switch field {
				case "":
					list := codeplug.InputFunctions
					if p.Output {
						list = codeplug.OutputFunctions
					}
					p.Function, err = choose(v, list...)
				case "dir":
					var out bool
					if out, err = pick2("out", "in"); err == nil && out != p.Output {
						p.Output, p.Function = out, "Null" // RSS's list changes with the direction
						if out {
							p.Debounce = false
						}
					}
				case "debounce":
					p.Debounce, err = pick2("on", "off")
				case "level":
					p.ActiveHigh, err = pick2("high", "low")
				default:
					return fmt.Errorf("%q: pin keys are pinN, pinN.dir, pinN.debounce, pinN.level", kv)
				}
			default:
				return fmt.Errorf("%q: keys are type delay rxaudio extmic txflat pinN...", kv)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", kv, err)
			}
		}
		if err := c.SetAccessories(a); err != nil {
			return err
		}
		for _, l := range accText(c) {
			fmt.Println(l)
		}
		return nil
	})
}

func phoneText(c *codeplug.Codeplug) []string {
	ps := c.Phones()
	if len(ps) == 0 {
		return []string{"(none)"}
	}
	var out []string
	for i, p := range ps {
		out = append(out, fmt.Sprintf("%2d  %s", i+1, c.PhoneText(p)))
	}
	return out
}

func phonesCmd(args []string) error {
	if len(args) < 3 {
		return errors.New("phones ARCHIVE OUT ENTRY...|none")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		var list []codeplug.Phone
		for _, e := range args[2:] {
			if strings.EqualFold(e, "none") {
				continue
			}
			num, how, _ := strings.Cut(e, ":")
			p := codeplug.Phone{Number: num, Show: "Phone Entry"}
			switch k, v, _ := strings.Cut(how, "="); strings.ToLower(k) {
			case "", "entry":
			case "num", "number":
				p.Show = "Phone Num"
			case "alias":
				p.Show, p.Alias = "Alias", -1
				for i, a := range c.Aliases() {
					if strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(v)) {
						p.Alias = i
					}
				}
				if p.Alias < 0 {
					return fmt.Errorf("%q: no alias %q (the alias table has %s)", e, v, strings.Join(c.Aliases(), ", "))
				}
			default:
				return fmt.Errorf("%q: give NUMBER, NUMBER:num or NUMBER:alias=NAME", e)
			}
			list = append(list, p)
		}
		if err := c.SetPhones(list); err != nil {
			return err
		}
		for _, l := range phoneText(c) {
			fmt.Println(l)
		}
		return nil
	})
}

func sigText(c *codeplug.Codeplug) []string {
	l := c.Signalling()
	if len(l) == 0 {
		return []string{"(none: RSS cannot add a system)"}
	}
	var out []string
	for i, d := range l {
		if d.Other != "" {
			out = append(out, fmt.Sprintf("%d  %s  (not decoded)", i+1, d.Other))
			continue
		}
		dur := fmt.Sprintf("%.1f ms", d.Duration*1000)
		if d.Duration == 0 {
			dur = "continuous"
		}
		var used []string
		for _, m := range c.Modes() {
			if m.PhoneSys() == i+1 {
				used = append(used, strconv.Itoa(m.Index+1))
			}
		}
		if len(used) == 0 {
			used = []string{"none"}
		}
		out = append(out, fmt.Sprintf("%d  DTMF/PHONE  access %q  deaccess %q  (Phone Sys of modes: %s)", i+1, d.Access, d.Deaccess, strings.Join(used, " ")),
			fmt.Sprintf("   TX tones %s, interval %.1f ms, pretime %.4f s, pause %.4f s", dur, d.Interval*1000, d.Pretime, d.Pause),
			fmt.Sprintf("   sidetone %v, short sidetone %v, auto monitor %v, do not override BCL %v", d.Sidetone, d.ShortSidetone, d.AutoMonitor, d.NoOverrideBCL))
	}
	return out
}

func signallingCmd(args []string) error {
	if len(args) < 3 {
		return errors.New("signalling ARCHIVE OUT KEY=VALUE...")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		l := c.Signalling()
		n := 1
		for _, kv := range args[2:] {
			if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "system") {
				var err error
				if n, err = strconv.Atoi(v); err != nil {
					return fmt.Errorf("%q: give a number", kv)
				}
			}
		}
		if n < 1 || n > len(l) {
			return fmt.Errorf("system %d: the codeplug has %d (RSS cannot add one)", n, len(l))
		}
		d := l[n-1]
		for _, kv := range args[2:] {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("%q: give KEY=VALUE", kv)
			}
			lv := strings.ToLower(v)
			onoff := func() (bool, error) {
				switch lv {
				case "on", "yes", "true":
					return true, nil
				case "off", "no", "false":
					return false, nil
				}
				return false, fmt.Errorf("%q: give on or off", kv)
			}
			secs := func() (float64, error) {
				if ms, ok := strings.CutSuffix(lv, "ms"); ok {
					f, err := strconv.ParseFloat(ms, 64)
					return f / 1000, err
				}
				return strconv.ParseFloat(strings.TrimSuffix(lv, "s"), 64)
			}
			var err error
			switch strings.ToLower(k) {
			case "system":
			case "access":
				d.Access = v
			case "deaccess":
				d.Deaccess = v
			case "sidetone":
				d.Sidetone, err = onoff()
			case "shortsidetone":
				d.ShortSidetone, err = onoff()
			case "automonitor":
				d.AutoMonitor, err = onoff()
			case "nooverridebcl":
				d.NoOverrideBCL, err = onoff()
			case "duration":
				if lv == "continuous" {
					d.Duration = 0
				} else {
					d.Duration, err = secs()
				}
			case "interval":
				d.Interval, err = secs()
			case "pretime":
				d.Pretime, err = secs()
			case "pause":
				d.Pause, err = secs()
			default:
				return fmt.Errorf("%q: unknown key", kv)
			}
			if err != nil {
				return fmt.Errorf("%q: %w", kv, err)
			}
		}
		if err := c.SetSignalling(n-1, d); err != nil {
			return err
		}
		for _, l := range sigText(c) {
			fmt.Println(l)
		}
		return nil
	})
}

func phoneSysCmd(args []string) error {
	if len(args) != 4 {
		return errors.New("phonesys ARCHIVE OUT MODE N")
	}
	mode, err1 := strconv.Atoi(args[2])
	n, err2 := strconv.Atoi(args[3])
	if err1 != nil || err2 != nil {
		return errors.New("phonesys ARCHIVE OUT MODE N: numbers")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		return c.SetPhoneSys(mode-1, n)
	})
}

// settingsDoc is mrss settings' output: what another program (a Plexport
// node checking the radio it drives) needs, with stable JSON names.
type settingsDoc struct {
	Serial      string                 `json:"serial"`
	Model       string                 `json:"model"`
	Saved       string                 `json:"saved"`
	TOT         int                    `json:"tot_s"`                 // transmit time-out, seconds; 0 = none
	Accessories *codeplug.Accessories  `json:"accessories,omitempty"` // not on a portable
	Battery     *codeplug.Battery      `json:"battery,omitempty"`     // a portable's Battery Options
	Modes       []settingsMode         `json:"modes"`
	Wide        *codeplug.RadioWide    `json:"radio_wide,omitempty"` // not on an R1225
	Repeater    *codeplug.RepeaterWide `json:"repeater,omitempty"`   // an R1225's Radio Wide
	Scan        *codeplug.Scan         `json:"scan,omitempty"`       // not on an R1225
	Phones      []codeplug.Phone       `json:"phones"`
	Signalling  []codeplug.DTMF        `json:"signalling"`
}

type settingsMode struct {
	N        int                  `json:"n"`
	Alias    string               `json:"alias"` // "" when the mode shows its number
	RXHz     int64                `json:"rx_hz"`
	TXHz     int64                `json:"tx_hz"` // 0: receive only
	Narrow   bool                 `json:"narrow"`
	RXSq     codeplug.Squelch     `json:"rx_squelch"`
	TXSq     codeplug.Squelch     `json:"tx_squelch"`
	Options  codeplug.ModeOptions `json:"options"`
	PhoneSys int                  `json:"phone_sys"`
}

func settingsJSON(args []string, w io.Writer) error {
	if len(args) != 1 {
		return errors.New("settings ARCHIVE")
	}
	a, err := load(args[0])
	if err != nil {
		return err
	}
	if err := editable(a); err != nil {
		return err
	}
	c, err := codeplug.Parse(a.Codeplug[:])
	if err != nil {
		return err
	}
	in := a.Info()
	d := settingsDoc{Serial: a.Serial(), Model: in.Model, Saved: in.Date, TOT: c.TOT(),
		Phones: c.Phones(), Signalling: c.Signalling(), Modes: []settingsMode{}}
	if r, err := c.RepeaterWide(); err == nil {
		// The timer is per mode; RSS greys the phone list, and mrss has not
		// checked signalling or accessories on an R1225.
		d.Repeater, d.TOT, d.Phones, d.Signalling = &r, 0, nil, nil
	} else {
		w, sc := c.RadioWide(), c.Scan()
		d.Wide, d.Scan = &w, &sc
	}
	if d.Repeater != nil {
		// no accessories
	} else if b, err := c.Battery(); err == nil {
		d.Battery = &b
	} else {
		acc := c.Accessories()
		d.Accessories = &acc
	}
	if d.Phones == nil {
		d.Phones = []codeplug.Phone{}
	}
	if d.Signalling == nil {
		d.Signalling = []codeplug.DTMF{}
	}
	for _, m := range c.Modes() {
		d.Modes = append(d.Modes, settingsMode{N: m.Index + 1, Alias: m.Alias, RXHz: m.RX, TXHz: m.TX, Narrow: m.Narrow,
			RXSq: m.RXSq, TXSq: m.TXSq, Options: m.ModeOptions, PhoneSys: m.PhoneSys()})
	}
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(d)
}

func scanChannelCmd(args []string) error {
	if len(args) != 3 {
		return errors.New("scanchannel ARCHIVE OUT MODE")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, ms []codeplug.Mode) error {
		i, err := pick(ms, args[2])
		if err != nil {
			return err
		}
		if err := c.SetScanChannel(i); err != nil {
			return err
		}
		fmt.Printf("mode %d: Scan channel (no frequencies; mrss set makes it Conventional)\n", i+1)
		return nil
	})
}

func batteryCmd(args []string) error {
	if len(args) < 3 {
		return errors.New("battery ARCHIVE OUT KEY=VALUE...")
	}
	return edit(args[0], args[1], func(c *codeplug.Codeplug, _ []codeplug.Mode) error {
		old, err := c.Battery()
		if err != nil {
			return err
		}
		b := old
		for _, kv := range args[2:] {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("%q: give KEY=VALUE", kv)
			}
			switch strings.ToLower(k) {
			case "indicator":
				var on string
				on, err = choose(v, "on", "off")
				b.StatusIndicator = on == "on"
			case "type":
				b.Type, err = choose(v, codeplug.BatteryTypes...)
			case "offset":
				// 0.1 is 0.10: by value, not by the start of the text.
				f, perr := strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(v), "v"), 64)
				i := int(math.Round(f / 0.05))
				if perr != nil || i < 0 || i >= len(codeplug.BatteryOffsets) || math.Abs(f-float64(i)*0.05) > 1e-9 {
					err = fmt.Errorf("%q: one of %s V", v, strings.Join(codeplug.BatteryOffsets, ", "))
				} else {
					b.Offset = codeplug.BatteryOffsets[i]
				}
			case "low":
				b.LowBattery, err = choose(v, codeplug.LowBatteries...)
			default:
				return fmt.Errorf("unknown key %q: indicator type offset low", k)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
		if err := c.SetBattery(b); err != nil {
			return err
		}
		nf, of := b.Fields(), old.Fields()
		changed := false
		for i := range nf {
			if nf[i].Value != of[i].Value {
				fmt.Printf("%s: %s -> %s\n", nf[i].Label, of[i].Value, nf[i].Value)
				changed = true
			}
		}
		if !changed {
			fmt.Println("no change")
		}
		return nil
	})
}

// repeaterWide is radiowide on an R1225, whose screen is its own.
func repeaterWide(c *codeplug.Codeplug, old codeplug.RepeaterWide, kvs []string) error {
	r := old
	for _, kv := range kvs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return fmt.Errorf("%q: give KEY=VALUE", kv)
		}
		pick := func(p *bool, yes, no string) error {
			c, err := choose(v, yes, no)
			*p = c == yes
			return err
		}
		var err error
		if ck, ok := strings.CutPrefix(strings.ToLower(k), "cwid."); ok {
			if !r.CWID {
				return fmt.Errorf("%s: turn CWID on first (cwid=on)", k)
			}
			w := *r.CWIDSettings
			switch ck {
			case "freq":
				w.Frequency, err = strconv.Atoi(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(v)), "hz"))
			case "op":
				w.Operation, err = choose(v, codeplug.CWIDOperations...)
			case "text":
				w.Text = strings.ToUpper(v)
			case "interval":
				w.Interval, err = strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(v), "min"))
			case "speaker":
				err = pick(&w.SpeakerMuted, "Muted", "Unmuted")
			case "plstrip":
				err = pick(&w.PLStrip, "on", "off")
			case "ptt":
				err = pick(&w.Interruptible, "on", "off")
			default:
				err = errors.New("unknown CWID key: cwid.freq cwid.op cwid.text cwid.interval cwid.speaker cwid.plstrip cwid.ptt")
			}
			if err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
			r.CWIDSettings = &w
			continue
		}
		switch strings.ToLower(k) {
		case "powerup":
			err = pick(&r.Monitor, "Monitor", "Standard")
		case "unmute":
			err = pick(&r.AndStd, "AND/STD", "AND/OR")
		case "operation":
			r.Operation, err = choose(v, codeplug.OperationModes...)
		case "audio":
			err = pick(&r.AudioFlat, "Flat", "EIA")
		case "handset":
			err = pick(&r.Handset, "on", "off")
		case "cwid":
			err = pick(&r.CWID, "on", "off")
			if r.CWID && r.CWIDSettings == nil {
				d := codeplug.CWIDDefault() // what RSS adds; cwid.* keys after this one change it
				r.CWIDSettings = &d
			}
			if !r.CWID {
				r.CWIDSettings = nil
			}
		case "courtesy":
			err = pick(&r.CourtesyBeep, "on", "off")
		case "onhook":
			err = pick(&r.PermanentOnHook, "on", "off")
		case "speakermute":
			err = pick(&r.SpeakerMute, "on", "off")
		case "flatdpl":
			err = pick(&r.FlatTxDPL, "on", "off")
		case "hang":
			r.HangTime, err = strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(v), "s"))
		case "rpten":
			r.RptEnButton, err = choose(v, codeplug.RptEnButtons...)
		case "board":
			r.BoardType, err = choose(v, codeplug.BoardTypes...)
		default:
			err = errors.New("unknown key: powerup unmute operation audio handset cwid courtesy onhook speakermute flatdpl hang rpten board")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	if err := c.SetRepeaterWide(r); err != nil {
		return err
	}
	nf, of := r.Fields(), old.Fields()
	if r.CWIDSettings != nil {
		w := codeplug.CWIDDefault() // turned on: what differs from RSS's defaults
		if old.CWIDSettings != nil {
			w = *old.CWIDSettings
		}
		nf, of = append(nf, cwidFields(*r.CWIDSettings)...), append(of, cwidFields(w)...)
	}
	changed := false
	for i := range nf {
		if nf[i].Value != of[i].Value {
			fmt.Printf("%s: %s -> %s\n", nf[i].Label, of[i].Value, nf[i].Value)
			changed = true
		}
	}
	if !changed {
		fmt.Println("no change")
	}
	return nil
}

func cwidFields(w codeplug.CWID) []codeplug.Field {
	return []codeplug.Field{
		{Key: "cwid.freq", Label: "CWID frequency", Value: fmt.Sprintf("%d Hz", w.Frequency)},
		{Key: "cwid.op", Label: "CWID operation", Value: w.Operation},
		{Key: "cwid.text", Label: "CWID", Value: w.Text},
		{Key: "cwid.interval", Label: "CWID interval", Value: fmt.Sprintf("%d minutes", w.Interval)},
		{Key: "cwid.speaker", Label: "CWID internal speaker", Value: map[bool]string{true: "Muted", false: "Unmuted"}[w.SpeakerMuted]},
		{Key: "cwid.plstrip", Label: "PL strip", Value: map[bool]string{true: "on", false: "off"}[w.PLStrip]},
		{Key: "cwid.ptt", Label: "Interruptible by PTT", Value: map[bool]string{true: "on", false: "off"}[w.Interruptible]},
	}
}
