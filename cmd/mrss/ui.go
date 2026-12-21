package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

//go:embed ui.html
var uiPage []byte

// session is the archive the UI is editing. orig is the file as opened,
// kept so every change can be undone and diffed.
type session struct {
	mu   sync.Mutex
	name string
	orig []byte
	a    *archive.Archive
	g    *gm300.Archive // the open file when it is a GM300-family one; a is then nil
	dir  string         // where Save writes, beside the opened file
	job  *job           // the radio read or write running, or the last one
	// from[i] is the mode, as opened, that mode i came from (-1: added),
	// so the list of changes follows modes through Add and Delete.
	from []int
	sim  *radio.Sim // with -sim: a simulated radio on port "simulator"
}

func ui(args []string) error {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8225", "listen address (keep it on localhost)")
	sim := fs.Bool("sim", false, "offer a simulated radio, loaded with ARCHIVE's codeplug, to try reading and writing")
	dir := fs.String("dir", ".", "where reads and backups are saved when no archive is given")
	open := fs.Bool("open", true, "open the page in the default browser")
	if err := fs.Parse(args); err != nil {
		return err
	}
	s := &session{dir: *dir}
	if fs.NArg() > 0 {
		b, err := os.ReadFile(fs.Arg(0))
		if err != nil {
			return err
		}
		if err := s.open(filepath.Base(fs.Arg(0)), b); err != nil {
			return err
		}
		s.dir = filepath.Dir(fs.Arg(0))
	}
	if *sim {
		if s.a == nil {
			return errors.New("-sim needs a 1225 ARCHIVE to load the simulated radio with")
		}
		s.sim = radio.NewSim(s.a.Codeplug)
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://%s/", ln.Addr())
	fmt.Printf("mrss ui: open %s  (Ctrl+C to stop)\n", url)
	if *open {
		if err := openBrowser(url); err != nil {
			fmt.Printf("mrss ui: could not open a browser (%v); open the address above\n", err)
		}
	}
	return http.Serve(ln, s.handler())
}

// handler is the whole server: the pages and what they call.
func (s *session) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store") // the page follows the open file
		s.mu.Lock()
		page := uiPage
		if s.g != nil {
			page = gmPage
		}
		s.mu.Unlock()
		w.Write(page)
	})
	mux.HandleFunc("GET /api/archive", s.get)
	mux.HandleFunc("POST /api/open", s.upload)
	mux.HandleFunc("POST /api/mode", s.editMode)
	mux.HandleFunc("POST /api/revert", s.revert)
	mux.HandleFunc("POST /api/save", s.save)
	mux.HandleFunc("GET /api/download", s.download)
	mux.HandleFunc("POST /api/radiowide", s.radioWide)
	mux.HandleFunc("POST /api/modeop", s.modeOp)
	mux.HandleFunc("POST /api/scan", s.setScan)
	mux.HandleFunc("POST /api/accessories", s.setAcc)
	mux.HandleFunc("POST /api/battery", s.setBattery)
	mux.HandleFunc("POST /api/repeater", s.setRepeater)
	mux.HandleFunc("POST /api/phones", s.setPhones)
	mux.HandleFunc("POST /api/signalling", s.setSignalling)
	mux.HandleFunc("GET /api/ports", s.ports)
	mux.HandleFunc("GET /api/job", s.getJob)
	mux.HandleFunc("POST /api/radio/read", s.readRadioUI)
	mux.HandleFunc("POST /api/radio/write", s.writeRadioUI)
	mux.HandleFunc("POST /api/job/confirm", s.confirmJob)
	mux.HandleFunc("GET /api/gm300", s.getGM)
	mux.HandleFunc("POST /api/gm300/edit", s.editGM)
	mux.HandleFunc("POST /api/gm300/revert", s.revertGM)
	mux.HandleFunc("POST /api/gm300/save", s.saveGM)
	return localOnly(mux)
}

// localOnly refuses requests whose Host is not a loopback name, so a web
// page elsewhere cannot reach the editor by DNS rebinding.
func localOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			http.Error(w, "mrss ui answers on localhost only", http.StatusForbidden)
			return
		}
		// Every change goes through the page's own fetch, which adds this
		// header. Another site cannot add it without a CORS preflight,
		// which is never answered, so it cannot make this write a radio.
		if r.Method != http.MethodGet && r.Header.Get("X-Mrss") != "1" {
			http.Error(w, "missing X-Mrss header", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (s *session) open(name string, b []byte) error {
	if len(b) == gm300.Size {
		return s.openGM(name, b)
	}
	a, err := archive.Decode(b)
	if err != nil {
		return notYet(b, err)
	}
	if err := editable(a); err != nil {
		return err
	}
	if _, err := codeplug.Parse(a.Codeplug[:]); err != nil {
		return err
	}
	s.name, s.orig, s.a, s.g = name, append([]byte(nil), b...), a, nil
	s.resetOrigin()
	return nil
}

type modeJSON struct {
	N          int                  `json:"n"`
	AliasIndex int                  `json:"aliasIndex"`
	Alias      string               `json:"alias"`
	RX         string               `json:"rx"`
	TX         string               `json:"tx"`
	Narrow     bool                 `json:"narrow"`
	RXSq       codeplug.Squelch     `json:"rxSq"`
	TXSq       codeplug.Squelch     `json:"txSq"`
	Options    codeplug.ModeOptions `json:"options"`
	PhoneSys   int                  `json:"phoneSys"`
	Scan       bool                 `json:"scan,omitempty"` // a P1225 Scan channel
	Raw        string               `json:"raw"`
	Changed    bool                 `json:"changed"`
	Was        *wasJSON             `json:"was,omitempty"`   // as opened, when changed
	Added      bool                 `json:"added,omitempty"` // not among the modes as opened
	WasN       int                  `json:"wasN,omitempty"`  // its number as opened, if it moved
}

type wasJSON struct {
	Alias    string               `json:"alias"`
	RX       string               `json:"rx"`
	TX       string               `json:"tx"`
	Narrow   bool                 `json:"narrow"`
	RXSq     string               `json:"rxSq"`
	TXSq     string               `json:"txSq"`
	Options  codeplug.ModeOptions `json:"options"`
	PhoneSys int                  `json:"phoneSys"`
}

type stateJSON struct {
	Open    bool       `json:"open"`
	GM300   bool       `json:"gm300,omitempty"` // a GM300-family file is open: the page at / is another
	Name    string     `json:"name,omitempty"`
	Dir     string     `json:"dir,omitempty"`
	Serial  string     `json:"serial,omitempty"`
	Model   string     `json:"model,omitempty"`
	Date    string     `json:"date,omitempty"`
	Comment string     `json:"comment,omitempty"`
	Aliases []string   `json:"aliases"`
	Modes   []modeJSON `json:"modes,omitempty"`
	Changed bool       `json:"changed"`
	TOT     int        `json:"tot"`
	WasTOT  int        `json:"wasTot"` // as opened

	Acc          *codeplug.Accessories  `json:"acc,omitempty"`
	AccChanges   []string               `json:"accChanges,omitempty"`
	Phones       []codeplug.Phone       `json:"phones"`
	PhoneChanges []string               `json:"phoneChanges,omitempty"`
	MaxPhones    int                    `json:"maxPhones"`
	Signalling   []codeplug.DTMF        `json:"signalling"`
	SigChanges   []string               `json:"sigChanges,omitempty"`
	Scan         *codeplug.Scan         `json:"scan,omitempty"`
	ScanChanges  []string               `json:"scanChanges,omitempty"`
	ScanOK       bool                   `json:"scanOK"`            // RSS would open the Scan screen (a scan button is set)
	WasModes     int                    `json:"wasModes"`          // as opened
	Deleted      []string               `json:"deleted,omitempty"` // modes as opened that are gone
	Select       int                    `json:"select,omitempty"`  // mode for the page to show, after add/delete/copy
	MaxModes     int                    `json:"maxModes"`
	Wide         *codeplug.RadioWide    `json:"wide,omitempty"`
	Portable     bool                   `json:"portable"`
	Repeater     *codeplug.RepeaterWide `json:"repeater,omitempty"` // an R1225's Radio Wide
	RptChanges   []string               `json:"rptChanges,omitempty"`
	Product      string                 `json:"product,omitempty"` // M1225, P1225
	FreqMHz      [2]float64             `json:"freqMHz"`           // what mrss accepts
	RatedMHz     [2]float64             `json:"ratedMHz"`          // the band RSS enforces; outside it RSS warns
	ChannelType  bool                   `json:"channelType"`       // the Mode screen offers Channel Type (16-channel P1225)
	Battery      *codeplug.Battery      `json:"battery,omitempty"` // a portable's Battery Options (F3)
	BattChanges  []string               `json:"battChanges,omitempty"`
	WideChanges  []string               `json:"wideChanges,omitempty"` // since opened
	Choices      map[string][]string    `json:"choices,omitempty"`
}

// state describes the session; the caller holds s.mu.
func (s *session) state() stateJSON {
	if s.a == nil {
		return stateJSON{GM300: s.g != nil}
	}
	c, _ := codeplug.Parse(s.a.Codeplug[:])
	o, _ := archive.Decode(s.orig)
	oc, _ := codeplug.Parse(o.Codeplug[:])
	om := oc.Modes()
	in := s.a.Info()
	st := stateJSON{Open: true, Name: s.name, Dir: s.dir, Serial: s.a.Serial(), Model: in.Model,
		Date: in.Date, Comment: in.Comment, Aliases: c.Aliases(), Changed: s.a.Codeplug != o.Codeplug, TOT: c.TOT(), WasTOT: oc.TOT()}
	if st.Aliases == nil {
		st.Aliases = []string{} // the page lists them: an archive may have none
	}
	st.Product = c.Model.Product.String()
	wide := c.RadioWide()
	st.MaxModes = wide.Channels
	if c.Model.MaxModes > 0 {
		st.MaxModes = c.Model.MaxModes
	}
	band := c.Model.Band
	st.RatedMHz = [2]float64{float64(band.Lo) / 1e6, float64(band.Hi) / 1e6}
	st.FreqMHz = st.RatedMHz
	if c.Model.Product == codeplug.Mobile && !band.UHF {
		st.FreqMHz = [2]float64{codeplug.MinHz / 1e6, codeplug.MaxHz / 1e6}
	}
	buttons := codeplug.Buttons
	if r, err := c.RepeaterWide(); err == nil {
		or, _ := oc.RepeaterWide()
		st.Repeater = &r
		for i, f := range r.Fields() {
			if was := or.Fields()[i]; was.Value != f.Value {
				st.RptChanges = append(st.RptChanges, fmt.Sprintf("%s: %s -> %s", f.Label, was.Value, f.Value))
			}
		}
	} else if b, err := c.Battery(); err == nil {
		ob, _ := oc.Battery()
		st.Portable, st.ChannelType, st.Battery = true, c.Model.MaxModes != 2, &b
		for i, f := range b.Fields() {
			if was := ob.Fields()[i]; was.Value != f.Value {
				st.BattChanges = append(st.BattChanges, fmt.Sprintf("%s: %s -> %s", f.Label, was.Value, f.Value))
			}
		}
		// Scan/NuisDel's code is not known: offered only when already set.
		buttons = slices.DeleteFunc(slices.Clone(codeplug.PortableButtons), func(b string) bool { return b == "Scan/NuisDel" })
	} else {
		acc := c.Accessories()
		st.Acc, st.AccChanges = &acc, codeplug.AccChanges(oc.Accessories(), acc)
	}
	st.Phones, st.PhoneChanges, st.MaxPhones = c.Phones(), codeplug.PhoneChanges(oc, c), codeplug.MaxPhones
	st.Signalling, st.SigChanges = c.Signalling(), codeplug.SignallingChanges(oc.Signalling(), c.Signalling())
	if st.Signalling == nil {
		st.Signalling = []codeplug.DTMF{}
	}
	if st.Phones == nil {
		st.Phones = []codeplug.Phone{}
	}
	scan := c.Scan()
	st.Scan, st.ScanChanges, st.ScanOK = &scan, codeplug.ScanChanges(oc.Scan(), scan), c.ScanAvailable()
	st.Wide, st.WideChanges = &wide, codeplug.Changes(oc.RadioWide(), wide)
	if st.Repeater != nil { // its own Radio Wide; RSS greys Scan
		st.Wide, st.WideChanges, st.Scan, st.ScanChanges, st.ScanOK = nil, nil, nil, nil, false
	}
	st.Choices = map[string][]string{"buttons": buttons, "accessories": codeplug.PortableAccessories,
		"batterySavers": codeplug.BatterySavers, "operations": codeplug.OperationModes, "rptEn": codeplug.RptEnButtons, "cwidOps": codeplug.CWIDOperations, "batteryTypes": codeplug.BatteryTypes,
		"batteryOffsets": codeplug.BatteryOffsets, "lowBattery": codeplug.LowBatteries, "scan": codeplug.ScanButtons, "board": codeplug.BoardTypes,
		"squelch": codeplug.SquelchTypes, "priority": codeplug.PriorityTypes, "phoneShows": codeplug.PhoneShows,
		"accTypes": codeplug.AccTypes, "outFns": codeplug.OutputFunctions, "inFns": codeplug.InputFunctions, "tpl": tplNames(c), "dpl": codeplug.DPL}
	ms := c.Modes()
	from := s.from
	if len(from) != len(ms) { // not tracked: compare by position
		from = make([]int, len(ms))
		for i := range from {
			from[i] = i
			if i >= len(om) {
				from[i] = -1
			}
		}
	}
	kept := make([]bool, len(om))
	for i, m := range ms {
		mj := modeJSON{N: i + 1, AliasIndex: m.AliasIndex, Alias: m.Alias,
			RX: freqText(m.RX), TX: freqText(m.TX), Narrow: m.Narrow, RXSq: m.RXSq, TXSq: m.TXSq,
			Options: m.ModeOptions, PhoneSys: m.PhoneSys(), Scan: m.Scan, Raw: fmt.Sprintf("% x", m.Raw)}
		if from[i] < 0 || from[i] >= len(om) {
			mj.Changed, mj.Added = true, true
		} else {
			was := om[from[i]]
			kept[from[i]] = true
			// Byte 0 is the alias's place in the table, which moves when
			// another alias is dropped: compare the name instead.
			if string(m.Raw[1:]) != string(was.Raw[1:]) || m.Alias != was.Alias || (m.AliasIndex < 0) != (was.AliasIndex < 0) {
				mj.Changed = true
				mj.Was = &wasJSON{was.Alias, freqText(was.RX), freqText(was.TX), was.Narrow,
					was.RXSq.String(), was.TXSq.String(), was.ModeOptions, was.PhoneSys()}
			}
			if from[i] != i {
				mj.WasN = from[i] + 1
			}
		}
		st.Modes = append(st.Modes, mj)
	}
	for k, gone := range kept {
		if !gone {
			st.Deleted = append(st.Deleted, fmt.Sprintf("%d %s", k+1, om[k].Alias))
		}
	}
	st.WasModes = len(om)
	return st
}

func freqText(hz int64) string {
	if hz <= 0 {
		return ""
	}
	return fmt.Sprintf("%.5f", float64(hz)/1e6)
}

func reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(v)
}

func (s *session) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply(w, s.state(), nil)
}

func (s *session) upload(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		reply(w, nil, err)
		return
	}
	name := filepath.Base(r.URL.Query().Get("name"))
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.open(name, b); err != nil {
		reply(w, nil, err)
		return
	}
	reply(w, s.state(), nil)
}

type modeEdit struct {
	N          int                   `json:"n"`
	RX         string                `json:"rx"`
	TX         string                `json:"tx"`
	Narrow     bool                  `json:"narrow"`
	AliasIndex int                   `json:"aliasIndex"`
	AliasName  *string               `json:"aliasName"` // rename the alias itself (every mode using it)
	NewAlias   *string               `json:"newAlias"`  // show a new alias (added to the table)
	RXSq       *codeplug.Squelch     `json:"rxSq"`
	TXSq       *codeplug.Squelch     `json:"txSq"`
	Options    *codeplug.ModeOptions `json:"options"`
	PhoneSys   *int                  `json:"phoneSys"`
	Scan       bool                  `json:"scan"` // make it a P1225 Scan channel; false with RX makes it Conventional
}

// tplNames are the model's tones as RSS lists them.
func tplNames(c *codeplug.Codeplug) []string {
	var n []string
	for _, hz := range c.Tones() {
		n = append(n, codeplug.ToneName(hz))
	}
	return n
}

// editMode applies one mode's form to a copy of the codeplug and keeps
// the copy only if every step succeeds and the result still parses.
func (s *session) editMode(w http.ResponseWriter, r *http.Request) {
	var e modeEdit
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&e); err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.a == nil {
		reply(w, nil, errors.New("no archive open"))
		return
	}
	work := *s.a
	err := func() error {
		c, err := codeplug.Parse(work.Codeplug[:])
		if err != nil {
			return err
		}
		i := e.N - 1
		ms := c.Modes()
		if i < 0 || i >= len(ms) {
			return fmt.Errorf("mode %d: there are %d", e.N, len(ms))
		}
		if e.Scan {
			if !ms[i].Scan {
				if err := c.SetScanChannel(i); err != nil {
					return err
				}
			}
		} else {
			rx, err := parseMHz(e.RX)
			if err != nil {
				return fmt.Errorf("RX: %w", err)
			}
			var tx int64
			if strings.TrimSpace(e.TX) != "" {
				if tx, err = parseMHz(e.TX); err != nil {
					return fmt.Errorf("TX: %w", err)
				}
			}
			if rx != ms[i].RX || tx != ms[i].TX {
				if err := c.SetFreq(i, rx, tx); err != nil {
					return err
				}
			}
		}
		if e.Narrow != ms[i].Narrow {
			if err := c.SetNarrow(i, e.Narrow); err != nil {
				return err
			}
		}
		if !e.Scan && e.RXSq != nil && e.TXSq != nil && (*e.RXSq != ms[i].RXSq || *e.TXSq != ms[i].TXSq) {
			if err := c.SetSquelch(i, *e.RXSq, *e.TXSq); err != nil {
				return err
			}
		}
		if e.Options != nil && *e.Options != ms[i].ModeOptions {
			if err := c.SetOptions(i, *e.Options); err != nil {
				return err
			}
		}
		if e.PhoneSys != nil && *e.PhoneSys != ms[i].PhoneSys() {
			if err := c.SetPhoneSys(i, *e.PhoneSys); err != nil {
				return err
			}
		}
		// Rename first: switching alias may drop one and renumber the rest.
		if e.AliasName != nil && e.NewAlias == nil && e.AliasIndex >= 0 && e.AliasIndex < len(c.Aliases()) {
			name := strings.ToUpper(strings.TrimSpace(*e.AliasName))
			if name != c.Aliases()[e.AliasIndex] {
				if err := c.SetAlias(e.AliasIndex, name); err != nil {
					return err
				}
			}
		}
		switch {
		case e.NewAlias != nil:
			if err := c.SetModeNewAlias(i, strings.ToUpper(strings.TrimSpace(*e.NewAlias))); err != nil {
				return err
			}
		case e.AliasIndex != ms[i].AliasIndex:
			if err := c.SetModeAlias(i, e.AliasIndex); err != nil {
				return err
			}
		}
		_, err = codeplug.Parse(work.Codeplug[:])
		return err
	}()
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

func (s *session) revert(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.a == nil {
		reply(w, nil, errors.New("no archive open"))
		return
	}
	s.a, _ = archive.Decode(s.orig)
	s.resetOrigin()
	reply(w, s.state(), nil)
}

// rssName is a file name RSS's Read Archive dialog will list: 8.3, no
// extension, starting with M.
func rssName(n string) error {
	if len(n) < 1 || len(n) > 8 || (n[0] != 'M' && n[0] != 'm') {
		return fmt.Errorf("%q: RSS lists archives named M plus up to 7 letters or digits", n)
	}
	for _, c := range n {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return fmt.Errorf("%q: letters, digits, - and _ only", n)
		}
	}
	return nil
}

// save writes the edited archive beside the opened one under a new
// name. It never overwrites, so the opened file stays as the backup.
func (s *session) save(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req); err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.a == nil {
		reply(w, nil, errors.New("no archive open"))
		return
	}
	name := strings.ToUpper(req.Name)
	if err := rssName(name); err != nil {
		reply(w, nil, err)
		return
	}
	p := filepath.Join(s.dir, name)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		reply(w, nil, fmt.Errorf("%s already exists or cannot be written: pick another name; nothing is overwritten", p))
		return
	}
	_, err = f.Write(s.a.Encode(newKey()))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	reply(w, map[string]string{"path": p, "at": time.Now().Format("15:04:05")}, nil)
}

func (s *session) download(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.a == nil {
		http.Error(w, "no archive open", http.StatusBadRequest)
		return
	}
	name := strings.ToUpper(r.URL.Query().Get("name"))
	if err := rssName(name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(s.a.Encode(newKey()))
}

// resetOrigin marks every mode as its own original; the caller holds s.mu.
func (s *session) resetOrigin() {
	s.from = nil
	if s.a == nil {
		return
	}
	if c, err := codeplug.Parse(s.a.Codeplug[:]); err == nil {
		s.from = make([]int, len(c.Modes()))
		for i := range s.from {
			s.from[i] = i
		}
	}
}
