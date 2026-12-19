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
	"strings"
	"sync"
	"time"

	"github.com/thatSFguy/modernize_Motorola_RSS/archive"
	"github.com/thatSFguy/modernize_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modernize_Motorola_RSS/radio"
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
	dir  string     // where Save writes, beside the opened file
	job  *job       // the radio read or write running, or the last one
	sim  *radio.Sim // with -sim: a simulated radio on port "simulator"
}

func ui(args []string) error {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8225", "listen address (keep it on localhost)")
	sim := fs.Bool("sim", false, "offer a simulated radio, loaded with ARCHIVE's codeplug, to try reading and writing")
	dir := fs.String("dir", ".", "where reads and backups are saved when no archive is given")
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
			return errors.New("-sim needs an ARCHIVE to load the simulated radio with")
		}
		s.sim = radio.NewSim(s.a.Codeplug)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiPage)
	})
	mux.HandleFunc("GET /api/archive", s.get)
	mux.HandleFunc("POST /api/open", s.upload)
	mux.HandleFunc("POST /api/mode", s.editMode)
	mux.HandleFunc("POST /api/revert", s.revert)
	mux.HandleFunc("POST /api/save", s.save)
	mux.HandleFunc("GET /api/download", s.download)
	mux.HandleFunc("POST /api/radiowide", s.radioWide)
	mux.HandleFunc("GET /api/ports", s.ports)
	mux.HandleFunc("GET /api/job", s.getJob)
	mux.HandleFunc("POST /api/radio/read", s.readRadioUI)
	mux.HandleFunc("POST /api/radio/write", s.writeRadioUI)
	mux.HandleFunc("POST /api/job/confirm", s.confirmJob)
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	fmt.Printf("mrss ui: open http://%s/\n", ln.Addr())
	return http.Serve(ln, localOnly(mux))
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
	a, err := archive.Decode(b)
	if err != nil {
		return err
	}
	if err := vhf(a); err != nil {
		return err
	}
	if _, err := codeplug.Parse(a.Codeplug[:]); err != nil {
		return err
	}
	s.name, s.orig, s.a = name, append([]byte(nil), b...), a
	return nil
}

type modeJSON struct {
	N          int      `json:"n"`
	AliasIndex int      `json:"aliasIndex"`
	Alias      string   `json:"alias"`
	RX         string   `json:"rx"`
	TX         string   `json:"tx"`
	Narrow     bool     `json:"narrow"`
	RXTone     float64  `json:"rxTone"`
	TXTone     float64  `json:"txTone"`
	ToneKnown  bool     `json:"toneKnown"`
	Raw        string   `json:"raw"`
	Changed    bool     `json:"changed"`
	Was        *wasJSON `json:"was,omitempty"` // as opened, when changed
}

type wasJSON struct {
	Alias  string `json:"alias"`
	RX     string `json:"rx"`
	TX     string `json:"tx"`
	Narrow bool   `json:"narrow"`
}

type stateJSON struct {
	Open    bool       `json:"open"`
	Name    string     `json:"name,omitempty"`
	Dir     string     `json:"dir,omitempty"`
	Serial  string     `json:"serial,omitempty"`
	Model   string     `json:"model,omitempty"`
	Date    string     `json:"date,omitempty"`
	Comment string     `json:"comment,omitempty"`
	Aliases []string   `json:"aliases,omitempty"`
	Modes   []modeJSON `json:"modes,omitempty"`
	Changed bool       `json:"changed"`
	TOT     int        `json:"tot"`
	WasTOT  int        `json:"wasTot"` // as opened

	Wide        *codeplug.RadioWide `json:"wide,omitempty"`
	WideChanges []string            `json:"wideChanges,omitempty"` // since opened
	Choices     map[string][]string `json:"choices,omitempty"`
}

// state describes the session; the caller holds s.mu.
func (s *session) state() stateJSON {
	if s.a == nil {
		return stateJSON{}
	}
	c, _ := codeplug.Parse(s.a.Codeplug[:])
	o, _ := archive.Decode(s.orig)
	oc, _ := codeplug.Parse(o.Codeplug[:])
	om := oc.Modes()
	in := s.a.Info()
	st := stateJSON{Open: true, Name: s.name, Dir: s.dir, Serial: s.a.Serial(), Model: in.Model,
		Date: in.Date, Comment: in.Comment, Aliases: c.Aliases(), Changed: s.a.Codeplug != o.Codeplug, TOT: c.TOT(), WasTOT: oc.TOT()}
	wide := c.RadioWide()
	st.Wide, st.WideChanges = &wide, codeplug.Changes(oc.RadioWide(), wide)
	st.Choices = map[string][]string{"buttons": codeplug.Buttons, "scan": codeplug.ScanButtons, "board": codeplug.BoardTypes}
	for i, m := range c.Modes() {
		rx, tx, ok := m.Tones()
		was := om[i]
		ch := m.Raw != was.Raw || m.Alias != was.Alias
		mj := modeJSON{N: i + 1, AliasIndex: m.AliasIndex, Alias: m.Alias,
			RX: freqText(m.RX), TX: freqText(m.TX), Narrow: m.Narrow, RXTone: rx, TXTone: tx,
			ToneKnown: ok, Raw: fmt.Sprintf("% x", m.Raw), Changed: ch}
		if ch {
			mj.Was = &wasJSON{was.Alias, freqText(was.RX), freqText(was.TX), was.Narrow}
		}
		st.Modes = append(st.Modes, mj)
	}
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
	N          int     `json:"n"`
	RX         string  `json:"rx"`
	TX         string  `json:"tx"`
	Narrow     bool    `json:"narrow"`
	AliasIndex int     `json:"aliasIndex"`
	AliasName  *string `json:"aliasName"` // rename the alias itself (every mode using it)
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
		if e.Narrow != ms[i].Narrow {
			if err := c.SetNarrow(i, e.Narrow); err != nil {
				return err
			}
		}
		if e.AliasIndex != ms[i].AliasIndex {
			if err := c.SetModeAlias(i, e.AliasIndex); err != nil {
				return err
			}
		}
		if e.AliasName != nil {
			name := strings.ToUpper(strings.TrimSpace(*e.AliasName))
			if name != c.Aliases()[e.AliasIndex] {
				if err := c.SetAlias(e.AliasIndex, name); err != nil {
					return err
				}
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
