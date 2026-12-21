package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
)

const gm300Usage = `  GM300-family archives (GM300, M10, M120, M130, GR300; files only, no radio) take:
  mrss show ARCHIVE                  everything mrss reads
  mrss set|squelch|delete            as above
  mrss copy ARCHIVE OUT FROM TO [scanlist]   give mode TO all of FROM but its name; its scan
                                     list is emptied unless you ask for FROM's
  mrss move ARCHIVE OUT FROM TO      move mode FROM to place TO; scan lists follow
  mrss alias ARCHIVE OUT MODE N      a mode's name, a number 1-99
  mrss add ARCHIVE OUT [FROM [AFTER [N]]]   a new mode: a copy of mode FROM (1), after
                                     mode AFTER (the last), named N
  mrss options ARCHIVE OUT MODE KEY=VALUE...   busy=on local=on tot=SECONDS rxsys=N txsys=N
                                     scanlist=1,3|all|none
  mrss scan ARCHIVE OUT KEY=VALUE... pri2=MODE|0 sample=SECONDS oneshot=on channeltone=on
                                     speed=Normal|Slow|Fast hang=SECONDS userpri2=on talkback=on
  mrss radiowide ARCHIVE OUT KEY=on|off...   rekey monitor handset
  mrss accessories ARCHIVE OUT KEY=VALUE...  type=NAME delay=SECONDS pinN=FUNCTION
                                     pinN.debounce=on pinN.level=high (N: 4 6 8 9 12 14)
  mrss calls ARCHIVE OUT add|delete=N|N KEY=VALUE...   the Call List: name=1-100 system=N
                                     revert=MODE ack=on strippl=on
                                     type=individual|all|fleet|group id=1234 fleet=1
  mrss signalling ARCHIVE OUT add    a new signalling system, as RSS makes it
  mrss signalling ARCHIVE OUT KEY=VALUE...   the MDC-1200 system (system=N for another):
                                     id=1111 group=FGG ptt=no|pre|post|both sidetone=on
                                     shortsidetone=on squelch=on pl=on call=alert|voice
                                     reset=manual|automatic display=on console=on
                                     horn=no|permanent|selectable horndelay=0|5|10|15
                                     dos=SECONDS pretime=SECONDS retry=SECONDS ack=SECONDS
  mrss sigwide ARCHIVE OUT KEY=VALUE...   signalling for the whole radio: voice=on alert=on
                                     check=on lowbattery=on emergency=no|standard|silent
                                     revert=MODE|0 reset=SECONDS repeat=SECONDS
                                     hold=SECONDS list=SECONDS selectv=on
`

// gm300Edits are the commands that change a GM300-family archive.
var gm300Edits = map[string]func(*gm300.Archive, []string) error{
	"set": gmSet, "squelch": gmSquelch, "alias": gmName, "add": gmAdd,
	"copy": gmCopy, "move": gmMove, "delete": gmDelete,
	"options": gmOptions, "scan": gmScan, "radiowide": gmWide,
	"accessories": gmAcc, "calls": gmCalls, "signalling": gmSig, "sigwide": gmSigWide,
}

// gmEdit reads in, changes it and writes out, a new file.
func gmEdit(in, out string, fn func(*gm300.Archive) error) error {
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s exists: not overwriting", out)
	}
	a, err := gmLoad(in)
	if err != nil {
		return err
	}
	if err := fn(a); err != nil {
		return err
	}
	if _, err := a.Modes(); err != nil {
		return fmt.Errorf("edit left a bad codeplug, nothing written: %w", err)
	}
	return os.WriteFile(out, a.Encode(newKey()), 0o644)
}

func gmLoad(p string) (*gm300.Archive, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	a, err := gm300.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return a, nil
}

// gmPick reads a mode number and returns the modes and its index.
func gmPick(a *gm300.Archive, s string) ([]gm300.Mode, int, error) {
	ms, err := a.Modes()
	if err != nil {
		return nil, 0, err
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > len(ms) {
		return nil, 0, fmt.Errorf("mode %s: give 1-%d", s, len(ms))
	}
	return ms, n - 1, nil
}

func gmSet(a *gm300.Archive, args []string) error {
	if len(args) != 2 && len(args) != 3 {
		return errors.New("set ARCHIVE OUT MODE RX [TX]")
	}
	ms, i, err := gmPick(a, args[0])
	if err != nil {
		return err
	}
	m := ms[i]
	if m.Rx, err = parseMHz(args[1]); err != nil {
		return err
	}
	m.Tx = m.Rx
	if len(args) == 3 {
		if m.Tx, err = parseMHz(args[2]); err != nil {
			return err
		}
	}
	return gmPut(a, i, m)
}

func gmSquelch(a *gm300.Archive, args []string) error {
	if len(args) != 2 && len(args) != 3 {
		return errors.New("squelch ARCHIVE OUT MODE RX [TX]")
	}
	ms, i, err := gmPick(a, args[0])
	if err != nil {
		return err
	}
	m := ms[i]
	for k, p := range []*gm300.Squelch{&m.RxSq, &m.TxSq} {
		q, err := parseSquelch(args[min(k+1, len(args)-1)])
		if err != nil {
			return err
		}
		*p = gm300.Squelch{Type: q.Type, Tone: q.Tone, Code: q.Code}
	}
	return gmPut(a, i, m)
}

func gmName(a *gm300.Archive, args []string) error {
	if len(args) != 2 {
		return errors.New("alias ARCHIVE OUT MODE N")
	}
	ms, i, err := gmPick(a, args[0])
	if err != nil {
		return err
	}
	m := ms[i]
	if m.Name, err = strconv.Atoi(args[1]); err != nil {
		return fmt.Errorf("%q: a GM300 mode's name is a number, 1-99", args[1])
	}
	return gmPut(a, i, m)
}

func gmAdd(a *gm300.Archive, args []string) error {
	ms, err := a.Modes()
	if err != nil {
		return err
	}
	v := []int{1, len(ms), 0}
	if len(args) > len(v) {
		return errors.New("add ARCHIVE OUT [FROM [AFTER [N]]]")
	}
	for i, s := range args {
		if v[i], err = strconv.Atoi(s); err != nil {
			return fmt.Errorf("%q: give a number", s)
		}
	}
	if len(args) < 3 {
		v[2] = v[1] + 1
	}
	if err := a.AddMode(v[1], v[0], v[2]); err != nil {
		return err
	}
	if ms, err = a.Modes(); err != nil {
		return err
	}
	fmt.Println(gmModeText(v[1]+1, ms[v[1]]))
	return nil
}

// gmNums reads the mode numbers a command takes, and no more.
func gmNums(args []string, n int, usage string) ([]int, error) {
	if len(args) != n {
		return nil, errors.New(usage)
	}
	v := make([]int, n)
	for i, s := range args {
		var err error
		if v[i], err = strconv.Atoi(s); err != nil {
			return nil, fmt.Errorf("%q: give a mode number", s)
		}
	}
	return v, nil
}

// gmList prints every mode, after a command that renumbers them.
func gmList(a *gm300.Archive, err error) error {
	if err != nil {
		return err
	}
	ms, err := a.Modes()
	for i, m := range ms {
		fmt.Println(gmModeText(i+1, m))
	}
	return err
}

func gmCopy(a *gm300.Archive, args []string) error {
	scan := len(args) == 3 && args[2] == "scanlist"
	if scan {
		args = args[:2]
	}
	v, err := gmNums(args, 2, "copy ARCHIVE OUT FROM TO [scanlist]")
	if err != nil {
		return err
	}
	return gmList(a, a.CopyMode(v[0], v[1], scan))
}

func gmMove(a *gm300.Archive, args []string) error {
	v, err := gmNums(args, 2, "move ARCHIVE OUT FROM TO")
	if err != nil {
		return err
	}
	return gmList(a, a.MoveMode(v[0], v[1]))
}

func gmDelete(a *gm300.Archive, args []string) error {
	v, err := gmNums(args, 1, "delete ARCHIVE OUT MODE")
	if err != nil {
		return err
	}
	return gmList(a, a.DeleteMode(v[0]))
}

func gmOptions(a *gm300.Archive, args []string) error {
	if len(args) < 2 {
		return errors.New("options ARCHIVE OUT MODE KEY=VALUE...")
	}
	ms, i, err := gmPick(a, args[0])
	if err != nil {
		return err
	}
	m := ms[i]
	err = keyValues(args[1:], func(k, v string) (err error) {
		switch k {
		case "busy":
			m.BCL, err = onOff(v)
		case "local":
			m.Local, err = onOff(v)
		case "tot":
			m.TOT, err = strconv.Atoi(v)
		case "rxsys":
			m.RxSystem, err = strconv.Atoi(v)
		case "txsys":
			m.TxSystem, err = strconv.Atoi(v)
		case "scanlist":
			m.ScanList = nil
			switch v {
			case "none":
			case "all":
				for n := range ms {
					m.ScanList = append(m.ScanList, n+1)
				}
			default:
				for _, s := range strings.Split(v, ",") {
					n, err := strconv.Atoi(s)
					if err != nil {
						return err
					}
					if !slices.Contains(m.ScanList, n) {
						m.ScanList = append(m.ScanList, n)
					}
				}
				slices.Sort(m.ScanList)
			}
		default:
			return errors.New("keys are busy local tot rxsys txsys scanlist")
		}
		return err
	})
	if err != nil {
		return err
	}
	return gmPut(a, i, m)
}

// gmPut writes mode i and prints it as stored.
func gmPut(a *gm300.Archive, i int, m gm300.Mode) error {
	if err := a.SetMode(i, m); err != nil {
		return err
	}
	ms, err := a.Modes()
	if err != nil {
		return err
	}
	fmt.Println(gmModeText(i+1, ms[i]))
	return nil
}

func gmScan(a *gm300.Archive, args []string) error {
	s, err := a.Scan()
	if err != nil {
		return err
	}
	err = keyValues(args, func(k, v string) (err error) {
		switch k {
		case "pri2":
			s.Priority2, err = strconv.Atoi(v)
		case "sample":
			s.SampleRate, err = seconds(v)
		case "oneshot":
			s.OneShotPL, err = onOff(v)
		case "channeltone":
			s.ChannelTone, err = onOff(v)
		case "speed":
			s.Speed, err = choose(v, gm300.ScanSpeeds...)
		case "hang":
			s.HangTime, err = seconds(v)
		case "userpri2":
			s.UserPri2, err = onOff(v)
		case "talkback":
			s.TalkBack, err = onOff(v)
		default:
			return errors.New("keys are pri2 sample oneshot channeltone speed hang userpri2 talkback")
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := a.SetScan(s); err != nil {
		return err
	}
	fmt.Println(gmScanText(s))
	return nil
}

func gmWide(a *gm300.Archive, args []string) error {
	w, err := a.RadioWide()
	if err != nil {
		return err
	}
	err = keyValues(args, func(k, v string) (err error) {
		switch k {
		case "rekey":
			w.TOTRekey, err = onOff(v)
		case "monitor":
			w.ForcedMonitor, err = onOff(v)
		case "handset":
			w.Handset, err = onOff(v)
		default:
			return errors.New("keys are rekey monitor handset")
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := a.SetRadioWide(w); err != nil {
		return err
	}
	fmt.Println(gmWideText(w))
	return nil
}

func gmSigWide(a *gm300.Archive, args []string) error {
	w, err := a.SigWide()
	if err != nil {
		return err
	}
	err = keyValues(args, func(k, v string) (err error) {
		switch k {
		case "voice":
			w.VoiceEncode, err = onOff(v)
		case "alert":
			w.AlertEncode, err = onOff(v)
		case "check":
			w.CheckEncode, err = onOff(v)
		case "lowbattery":
			w.LowBattery, err = onOff(v)
		case "emergency":
			w.Emergency, err = choose(v, gm300.Emergencies...)
		case "revert":
			w.Revert, err = strconv.Atoi(v)
		case "reset":
			w.AutoReset, err = strconv.Atoi(v)
		case "repeat":
			w.PTTRepeat, err = strconv.Atoi(v)
		case "hold":
			w.TxHold, err = seconds(v)
		case "list":
			w.ListTimeout, err = strconv.Atoi(v)
		case "selectv":
			w.SelectV, err = onOff(v)
		default:
			return errors.New("keys are voice alert check lowbattery emergency revert reset repeat hold list selectv")
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := a.SetSigWide(w); err != nil {
		return err
	}
	if w, err = a.SigWide(); err == nil {
		fmt.Println(gmSigWideText(w))
	}
	return err
}

func gmAcc(a *gm300.Archive, args []string) error {
	// The type first: it sets every pin, which other keys then change.
	slices.SortStableFunc(args, func(x, y string) int {
		t := func(s string) int {
			if strings.HasPrefix(strings.ToLower(s), "type=") {
				return 0
			}
			return 1
		}
		return t(x) - t(y)
	})
	err := keyValues(args, func(k, v string) error {
		switch {
		case k == "type":
			t, err := choose(v, gm300.ExtTypes()...)
			if err != nil {
				return err
			}
			return a.SetExternal(t)
		case k == "delay":
			s, err := seconds(v)
			if err != nil {
				return err
			}
			return a.SetDelay(s)
		case strings.HasPrefix(k, "pin"):
			name, field, _ := strings.Cut(k[3:], ".")
			c, err := a.Accessory()
			if err != nil {
				return err
			}
			i := slices.IndexFunc(c.Pins, func(p gm300.AccPin) bool { return strconv.Itoa(p.Pin) == name })
			if i < 0 {
				return errors.New("pins are 4 6 8 9 12 14")
			}
			p := c.Pins[i]
			switch field {
			case "":
				p.Function, err = choose(v, gm300.PinFuncs(p.Pin)...)
			case "debounce":
				p.Debounce, err = onOff(v)
			case "level":
				var l string
				l, err = choose(v, "High", "Low")
				p.High = l == "High"
			default:
				err = errors.New("pin keys are pinN pinN.debounce pinN.level")
			}
			if err != nil {
				return err
			}
			return a.SetPin(p)
		}
		return errors.New("keys are type delay pinN")
	})
	if err != nil {
		return err
	}
	c, err := a.Accessory()
	if err != nil {
		return err
	}
	fmt.Print(gmAccText(c))
	return nil
}

func gmCalls(a *gm300.Archive, args []string) error {
	if len(args) == 0 {
		return errors.New("calls ARCHIVE OUT add|delete=N|N KEY=VALUE...")
	}
	cs, err := a.Calls()
	if err != nil {
		return err
	}
	entry := func(s string) (int, error) {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > len(cs) {
			return 0, fmt.Errorf("call %q: the list has %d", s, len(cs))
		}
		return n - 1, nil
	}
	i := len(cs)
	if d, ok := strings.CutPrefix(args[0], "delete="); ok {
		if len(args) > 1 {
			return errors.New("delete=N takes nothing else")
		}
		if i, err = entry(d); err != nil {
			return err
		}
		if err := a.DeleteCall(i); err != nil {
			return err
		}
	} else {
		if args[0] == "add" {
			if err := a.AddCall(); err != nil {
				return err
			}
			if cs, err = a.Calls(); err != nil {
				return err
			}
		} else if i, err = entry(args[0]); err != nil {
			return err
		}
		c, change := cs[i], len(args) > 1 || args[0] != "add"
		set := func(k, v string) (err error) {
			switch k {
			case "name":
				c.Name, err = strconv.Atoi(v)
			case "system":
				c.System, err = strconv.Atoi(v)
			case "revert":
				c.Revert, err = strconv.Atoi(v)
			case "ack":
				c.Acknowledge, err = onOff(v)
			case "strippl":
				c.StripPL, err = onOff(v)
			case "type":
				if c.Type, err = choose(v, gm300.CallTypes...); c.Type != "INDIVIDUAL" {
					c.Acknowledge = false // as RSS
				}
			case "id":
				c.ID = strings.ToUpper(v)
			case "fleet":
				c.Fleet = strings.ToUpper(v)
			default:
				err = errors.New("keys are name system revert ack strippl type id fleet")
			}
			return err
		}
		if change {
			if err := keyValues(args[1:], set); err != nil {
				return err
			}
			if err := a.SetCall(i, c); err != nil {
				return err
			}
		}
	}
	if cs, err = a.Calls(); err != nil {
		return err
	}
	for i, c := range cs {
		fmt.Println(gmCallText(i+1, c))
	}
	return nil
}

func gmSig(a *gm300.Archive, args []string) error {
	ss, err := a.Systems()
	if err != nil {
		return err
	}
	if len(args) == 1 && args[0] == "add" {
		if err := a.AddSystem(); err != nil {
			return err
		}
		if ss, err = a.Systems(); err == nil {
			fmt.Println(gmSigText(len(ss), ss[len(ss)-1]))
		}
		return err
	}
	i := 0
	if len(args) > 0 {
		if v, ok := strings.CutPrefix(strings.ToLower(args[0]), "system="); ok {
			if i, err = strconv.Atoi(v); err != nil {
				return fmt.Errorf("%s: give a number", args[0])
			}
			i, args = i-1, args[1:]
		}
	}
	if i < 0 || i >= len(ss) {
		return fmt.Errorf("signalling system %d: the codeplug has %d", i+1, len(ss))
	}
	n := ss[i]
	err = keyValues(args, func(k, v string) (err error) {
		switch k {
		case "id":
			n.ID = strings.ToUpper(v)
		case "group":
			n.Group = strings.ToUpper(v)
		case "ptt":
			n.PTTID, err = choose(v, gm300.PTTIDs...)
		case "sidetone":
			n.Sidetone, err = onOff(v)
		case "shortsidetone":
			n.ShortTone, err = onOff(v)
		case "squelch":
			n.Squelch, err = onOff(v)
		case "pl":
			n.PLRequired, err = onOff(v)
		case "call":
			if v, err = choose(v, "alert", "voice"); err == nil {
				n.CallType = map[string]string{"alert": gm300.SystemCalls[0], "voice": gm300.SystemCalls[1]}[v]
			}
		case "reset":
			v, err = choose(v, "manual", "automatic")
			n.ManualReset = v == "manual"
		case "display":
			n.Display, err = onOff(v)
		case "console":
			n.Console, err = onOff(v)
		case "horn":
			n.Horn, err = choose(v, gm300.HornLights...)
		case "horndelay":
			n.HornDelay, err = strconv.Atoi(v)
		case "dos":
			n.DOSHoldoff, err = seconds(v)
		case "pretime":
			n.Pretime, err = seconds(v)
		case "retry":
			n.RetryWait, err = seconds(v)
		case "ack":
			n.ACKPretime, err = seconds(v)
		default:
			return errors.New("keys are id group ptt sidetone shortsidetone squelch pl call reset display console horn horndelay dos pretime retry ack")
		}
		return err
	})
	if err != nil {
		return err
	}
	if err := a.SetSystem(i, n); err != nil {
		return err
	}
	fmt.Println(gmSigText(i+1, n))
	return nil
}

func gmSigText(n int, s gm300.System) string {
	if s.Other != "" {
		return fmt.Sprintf("signalling %d: %s (not decoded)", n, s.Other)
	}
	reset := "automatic"
	if s.ManualReset {
		reset = "manual"
	}
	return fmt.Sprintf("signalling %d: MDC-1200  id %s  group %s  ptt id %s  sidetone %s  short sidetone %s  squelch %s  pl required %s  %s  reset %s  display %s  console %s  horn/lights %s  horn delay %ds  dos %gs  pretime %gs  retry %gs  ack %gs",
		n, s.ID, s.Group, s.PTTID, onOffText(s.Sidetone), onOffText(s.ShortTone), onOffText(s.Squelch), onOffText(s.PLRequired), s.CallType,
		reset, onOffText(s.Display), onOffText(s.Console), s.Horn, s.HornDelay, s.DOSHoldoff, s.Pretime, s.RetryWait, s.ACKPretime)
}

// keyValues calls set for each KEY=VALUE, the key in lower case.
func keyValues(kvs []string, set func(k, v string) error) error {
	if len(kvs) == 0 {
		return errors.New("give KEY=VALUE")
	}
	for _, kv := range kvs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return fmt.Errorf("%q: give KEY=VALUE", kv)
		}
		if err := set(strings.ToLower(k), v); err != nil {
			return fmt.Errorf("%s: %w", kv, err)
		}
	}
	return nil
}

func onOff(v string) (bool, error) {
	switch strings.ToLower(v) {
	case "on", "yes", "true", "1":
		return true, nil
	case "off", "no", "false", "0":
		return false, nil
	}
	return false, errors.New("give on or off")
}

func seconds(v string) (float64, error) {
	f, err := strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(v), "s"), 64)
	if err != nil {
		return 0, errors.New("give seconds")
	}
	return f, nil
}

func onOffText(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// gmShow prints everything mrss reads.
func gmShow(a *gm300.Archive) error {
	ls, err := gmLines(a)
	if err != nil {
		return err
	}
	if m, ok := a.Model(); ok {
		fmt.Printf("%s %s, %d W, %.1f-%.1f MHz, holds %d modes\n", m.Family(), m.Number, m.Watts, float64(m.Low)/10, float64(m.High)/10, m.Modes)
	}
	for _, l := range ls {
		fmt.Println(l)
	}
	return nil
}

// gmLines describes every setting mrss reads, a line each. The UI lists
// the lines that differ as the changes.
func gmLines(a *gm300.Archive) ([]string, error) {
	var ls []string
	ms, err := a.Modes()
	if err != nil {
		return nil, err
	}
	for i, m := range ms {
		ls = append(ls, gmModeText(i+1, m))
	}
	w, err := a.RadioWide()
	if err != nil {
		return nil, err
	}
	s, err := a.Scan()
	if err != nil {
		return nil, err
	}
	c, err := a.Accessory()
	if err != nil {
		return nil, err
	}
	cs, err := a.Calls()
	if err != nil {
		return nil, err
	}
	ss, err := a.Systems()
	if err != nil {
		return nil, err
	}
	ls = append(ls, gmWideText(w), gmScanText(s))
	switch sw, err := a.SigWide(); {
	case err == nil:
		ls = append(ls, gmSigWideText(sw))
	case !errors.Is(err, gm300.ErrNoSigWide):
		return nil, err
	}
	for i, y := range ss {
		ls = append(ls, gmSigText(i+1, y))
	}
	ls = append(ls, strings.Split(strings.TrimSuffix(gmAccText(c), "\n"), "\n")...)
	for i, c := range cs {
		ls = append(ls, gmCallText(i+1, c))
	}
	return ls, nil
}

func gmModeText(n int, m gm300.Mode) string {
	tx := "receive only"
	if m.Tx != 0 {
		tx = freqText(m.Tx)
	}
	s := fmt.Sprintf("mode %2d  name %d  rx %s %s  tx %s %s  tot %d", n, m.Name, freqText(m.Rx), m.RxSq, tx, m.TxSq, m.TOT)
	if m.BCL {
		s += "  busy lockout"
	}
	if m.Local {
		s += "  local"
	}
	if m.RxSystem != 0 || m.TxSystem != 0 {
		s += fmt.Sprintf("  signalling rx %d tx %d", m.RxSystem, m.TxSystem)
	}
	if m.Phone != 0 {
		s += fmt.Sprintf("  phone %d", m.Phone)
	}
	if len(m.ScanList) > 0 {
		s += "  scans " + strings.Trim(strings.ReplaceAll(fmt.Sprint(m.ScanList), " ", ","), "[]")
	}
	return s
}

func gmWideText(w gm300.RadioWide) string {
	return fmt.Sprintf("radio wide: rekey %s  monitor %s  handset %s", onOffText(w.TOTRekey), onOffText(w.ForcedMonitor), onOffText(w.Handset))
}

func gmSigWideText(w gm300.SigWide) string {
	return fmt.Sprintf("signalling: voice selcall encode %s  call alert encode %s  radio check encode %s  low battery %s  emergency %s  emergency revert %d  auto reset %ds  ptt repeat %ds  tx hold %gs  call list timeout %ds  select v sidetones %s",
		onOffText(w.VoiceEncode), onOffText(w.AlertEncode), onOffText(w.CheckEncode), onOffText(w.LowBattery), w.Emergency, w.Revert,
		w.AutoReset, w.PTTRepeat, w.TxHold, w.ListTimeout, onOffText(w.SelectV))
}

func gmScanText(s gm300.Scan) string {
	return fmt.Sprintf("scan: pri2 %d  sample %gs  oneshot %s  channeltone %s  speed %s  hang %gs  userpri2 %s  talkback %s",
		s.Priority2, s.SampleRate, onOffText(s.OneShotPL), onOffText(s.ChannelTone), s.Speed, s.HangTime, onOffText(s.UserPri2), onOffText(s.TalkBack))
}

func gmAccText(c gm300.Accessory) string {
	var b strings.Builder
	custom := ""
	if c.Custom {
		custom = " (changed by hand)"
	}
	fmt.Fprintf(&b, "accessory: %s%s  delay %gs\n", c.External, custom, c.Delay)
	for _, p := range c.Pins {
		dir, level := "in", "low"
		if p.Output {
			dir = "out"
		}
		if p.High {
			level = "high"
		}
		fmt.Fprintf(&b, "  pin %-2d %-3s %s  debounce %s  level %s\n", p.Pin, dir, p.Function, onOffText(p.Debounce), level)
	}
	return b.String()
}

func gmCallText(n int, c gm300.Call) string {
	if c.Other != "" {
		return fmt.Sprintf("call %d  name %d  %s (not decoded)  system %d  revert %d", n, c.Name, c.Other, c.System, c.Revert)
	}
	id := c.ID
	if c.Type == "GROUP" {
		id = "fleet " + c.Fleet + " group " + c.ID
	}
	return fmt.Sprintf("call %d  name %d  %s %s  system %d  revert %d  ack %s  strippl %s", n, c.Name, c.Type, id, c.System, c.Revert, onOffText(c.Acknowledge), onOffText(c.StripPL))
}
