package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
)

// gmPage edits GM300-family archives; the page at / is this one while
// such a file is open.
//
//go:embed gm300.html
var gmPage []byte

// openGM opens a GM300-family archive in place of what was open.
func (s *session) openGM(name string, b []byte) error {
	a, err := gm300.Decode(b)
	if err != nil {
		return err
	}
	if _, err := gmLines(a); err != nil {
		return err
	}
	s.name, s.orig, s.a, s.g = name, append([]byte(nil), b...), nil, a
	return nil
}

type gmState struct {
	Name, Dir, Serial string
	Model             gm300.Model
	Family            string
	Changed           bool
	Changes           []string // lines of mrss show that differ: "- was", "+ is"
	Modes             []gm300.Mode
	Scan              gm300.Scan
	Wide              gm300.RadioWide
	Acc               gm300.Accessory
	Calls             []gm300.Call
	Systems           []gm300.System
	SigWide           *gm300.SigWide // null when the archive has none
	Choices           map[string][]string
	Tones             []float64
	PinFuncs          map[int][]string
}

func (s *session) gmState() (st gmState, err error) {
	if s.g == nil {
		return st, errors.New("no GM300 archive open")
	}
	a := s.g
	o, err := gm300.Decode(s.orig)
	if err != nil {
		return st, err
	}
	was, err := gmLines(o)
	if err != nil {
		return st, err
	}
	is, err := gmLines(a)
	if err != nil {
		return st, err
	}
	st = gmState{Name: s.name, Dir: s.dir, Serial: a.Serial(), Tones: gm300.Tones, PinFuncs: map[int][]string{},
		Choices: map[string][]string{"squelch": gm300.SquelchTypes, "dpl": gm300.DPLCodes, "speed": gm300.ScanSpeeds,
			"ext": gm300.ExtTypes(), "callTypes": gm300.CallTypes,
			"ptt": gm300.PTTIDs, "sysCalls": gm300.SystemCalls, "horn": gm300.HornLights, "emergency": gm300.Emergencies}}
	for _, l := range was {
		if !slices.Contains(is, l) {
			st.Changes = append(st.Changes, "- "+l)
		}
	}
	for _, l := range is {
		if !slices.Contains(was, l) {
			st.Changes = append(st.Changes, "+ "+l)
		}
	}
	st.Changed = len(st.Changes) > 0
	for _, p := range gm300.AccPins {
		st.PinFuncs[p] = append([]string{}, gm300.PinFuncs(p)...) // never null in JSON
	}
	st.Model, _ = a.Model()
	st.Family = st.Model.Family()
	// gmLines read all of these without an error.
	st.Modes, _ = a.Modes()
	st.Scan, _ = a.Scan()
	st.Wide, _ = a.RadioWide()
	st.Acc, _ = a.Accessory()
	st.Calls, _ = a.Calls()
	if st.Calls == nil {
		st.Calls = []gm300.Call{}
	}
	if w, err := a.SigWide(); err == nil {
		st.SigWide = &w
	}
	st.Systems, _ = a.Systems()
	if st.Systems == nil {
		st.Systems = []gm300.System{}
	}
	return st, nil
}

func (s *session) getGM(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.gmState()
	reply(w, st, err)
}

// gmChange is one change from the page. I is the entry it is about, from 0.
type gmChange struct {
	Op      string
	I       int
	After   int  // addMode: the mode it goes after, 0 for the front
	To      int  // moveMode, copyMode: the other mode, from 1
	Scans   bool // copyMode: the scan list too
	Name    int
	Mode    gm300.Mode
	Scan    gm300.Scan
	Wide    gm300.RadioWide
	Call    gm300.Call
	Sys     gm300.System
	SigWide gm300.SigWide
	Acc     gm300.Accessory
}

func (c gmChange) apply(a *gm300.Archive) error {
	switch c.Op {
	case "mode":
		return a.SetMode(c.I, c.Mode)
	case "addMode":
		return a.AddMode(c.After, c.I+1, c.Name)
	case "copyMode":
		return a.CopyMode(c.I+1, c.To, c.Scans)
	case "moveMode":
		return a.MoveMode(c.I+1, c.To)
	case "deleteMode":
		return a.DeleteMode(c.I + 1)
	case "scan":
		return a.SetScan(c.Scan)
	case "wide":
		return a.SetRadioWide(c.Wide)
	case "call":
		return a.SetCall(c.I, c.Call)
	case "system":
		return a.SetSystem(c.I, c.Sys)
	case "addSystem":
		return a.AddSystem()
	case "sigWide":
		return a.SetSigWide(c.SigWide)
	case "addCall":
		return a.AddCall()
	case "deleteCall":
		return a.DeleteCall(c.I)
	case "external":
		return a.SetExternal(c.Acc.External)
	case "acc":
		was, err := a.Accessory()
		if err != nil {
			return err
		}
		if c.Acc.Delay != was.Delay {
			if err := a.SetDelay(c.Acc.Delay); err != nil {
				return err
			}
		}
		for i, p := range c.Acc.Pins {
			if i < len(was.Pins) {
				p.Output = was.Pins[i].Output // it follows the function
				if p == was.Pins[i] {
					continue
				}
			}
			if err := a.SetPin(p); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unknown change %q", c.Op)
}

func (s *session) editGM(w http.ResponseWriter, r *http.Request) {
	var c gmChange
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&c); err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.g == nil {
		reply(w, nil, errors.New("no GM300 archive open"))
		return
	}
	a := *s.g // a change that fails half way leaves nothing behind
	if err := c.apply(&a); err != nil {
		reply(w, nil, err)
		return
	}
	if _, err := gmLines(&a); err != nil {
		reply(w, nil, fmt.Errorf("not changed: %w", err))
		return
	}
	s.g = &a
	st, err := s.gmState()
	reply(w, st, err)
}

func (s *session) revertGM(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.g != nil {
		s.g, _ = gm300.Decode(s.orig)
	}
	st, err := s.gmState()
	reply(w, st, err)
}

var dosName = regexp.MustCompile(`^[A-Z0-9_-]{1,8}(\.[A-Z0-9_-]{1,3})?$`)

func (s *session) saveGM(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req); err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.g == nil {
		reply(w, nil, errors.New("no GM300 archive open"))
		return
	}
	name := strings.ToUpper(req.Name)
	if !dosName.MatchString(name) {
		reply(w, nil, errors.New("give a DOS file name: up to 8 letters or digits, and an extension of up to 3"))
		return
	}
	p := filepath.Join(s.dir, name)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		reply(w, nil, fmt.Errorf("%s already exists or cannot be written: pick another name; nothing is overwritten", p))
		return
	}
	a := *s.g
	_, err = f.Write(a.Encode(newKey()))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	reply(w, map[string]string{"path": p, "at": time.Now().Format("15:04:05")}, err)
}
