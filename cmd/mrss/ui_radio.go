package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

// job is a radio read or write running in the background; the page
// polls GET /api/job for its progress.
type job struct {
	mu      sync.Mutex
	Kind    string   `json:"kind"`  // "read" or "write"
	State   string   `json:"state"` // running, confirm, done, error, cancelled
	Step    string   `json:"step"`
	Done    int      `json:"done"`
	Total   int      `json:"total"`
	Message string   `json:"message"`
	Changes []string `json:"changes,omitempty"`
	Backup  string   `json:"backup,omitempty"`
	confirm chan bool
}

func (j *job) set(f func(*job)) {
	j.mu.Lock()
	defer j.mu.Unlock()
	f(j)
}

func (j *job) progress(step string) func(int, int) {
	return func(done, total int) { j.set(func(j *job) { j.Step, j.Done, j.Total = step, done, total }) }
}

func (j *job) fail(err error) { j.set(func(j *job) { j.State, j.Message = "error", err.Error() }) }

// simPort lets the simulator outlive each operation's Close.
type simPort struct{ *radio.Sim }

func (simPort) Close() error { return nil }

const simName = "simulator"

func (s *session) openPort(name string) (radio.Port, error) {
	if s.sim != nil && name == simName {
		return simPort{s.sim}, nil
	}
	return radio.OpenPort(name)
}

func (s *session) ports(w http.ResponseWriter, r *http.Request) {
	ps := radio.ListPorts()
	if s.sim != nil {
		ps = append([]radio.PortInfo{{Name: simName, Label: "a simulated radio (mrss ui -sim)"}}, ps...)
	}
	if ps == nil {
		ps = []radio.PortInfo{}
	}
	reply(w, map[string]any{"ports": ps}, nil)
}

func (s *session) getJob(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	j := s.job
	s.mu.Unlock()
	if j == nil {
		reply(w, map[string]string{"state": "none"}, nil)
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	reply(w, j, nil)
}

// startJob starts kind unless a job is running; the caller holds s.mu.
func (s *session) startJob(kind string) (*job, error) {
	if s.job != nil {
		s.job.mu.Lock()
		busy := s.job.State == "running" || s.job.State == "confirm"
		s.job.mu.Unlock()
		if busy {
			return nil, errors.New("the radio is busy with another read or write")
		}
	}
	s.job = &job{Kind: kind, State: "running", Step: "opening the port", confirm: make(chan bool, 1)}
	return s.job, nil
}

func portArg(r *http.Request) (string, error) {
	var req struct {
		Port string `json:"port"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req); err != nil {
		return "", err
	}
	if req.Port == "" {
		return "", errors.New("choose the port the programming cable is on")
	}
	return req.Port, nil
}

// readRadioUI reads the radio, saves the read as MR+time beside the
// session's files, and opens it.
func (s *session) readRadioUI(w http.ResponseWriter, r *http.Request) {
	port, err := portArg(r)
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	if s.a != nil && s.changed() {
		s.mu.Unlock()
		reply(w, nil, errors.New("save or undo your changes first: a read replaces what is open"))
		return
	}
	model := ""
	if s.a != nil {
		model = s.a.Info().Model
	}
	j, err := s.startJob("read")
	dir := s.dir
	s.mu.Unlock()
	if err != nil {
		reply(w, nil, err)
		return
	}
	go func() {
		p, err := s.openPort(port)
		if err != nil {
			j.fail(err)
			return
		}
		defer p.Close()
		img, err := radio.ReadCodeplug(p, j.progress("reading"))
		if err != nil {
			j.fail(err)
			return
		}
		if err := readAllowed(img.Codeplug[:]); err != nil {
			j.fail(fmt.Errorf("read, but not saved: %w", err))
			return
		}
		m := ""
		if _, err := newArchive(&img.Codeplug, ""); err != nil {
			m = model // the model is not one mrss knows: use the open archive's
		}
		path, err := saveRead(&img.Codeplug, m, dir, "MR")
		if err != nil {
			j.fail(fmt.Errorf("read OK, but saving it: %w", err))
			return
		}
		b, err := os.ReadFile(path)
		if err == nil {
			s.mu.Lock()
			err = s.open(filepath.Base(path), b)
			s.mu.Unlock()
		}
		if err != nil {
			j.fail(fmt.Errorf("read and saved as %s, but opening it: %w", path, err))
			return
		}
		j.set(func(j *job) {
			j.State, j.Backup = "done", path
			j.Message = fmt.Sprintf("Read radio %s and saved it as %s.", string(img.Codeplug[:10]), path)
		})
	}()
	reply(w, map[string]string{"state": "running"}, nil)
}

// writeRadioUI writes what is open to the radio: read and save the radio
// first, refuse another radio's archive, list the changes and wait for
// the page to confirm, write, read back, and save the read-back.
func (s *session) writeRadioUI(w http.ResponseWriter, r *http.Request) {
	port, err := portArg(r)
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	if s.a == nil {
		s.mu.Unlock()
		reply(w, nil, errors.New("open an archive or read the radio first"))
		return
	}
	want := *s.a // what the page shows now; later edits do not change it
	dir := s.dir
	j, err := s.startJob("write")
	s.mu.Unlock()
	if err != nil {
		reply(w, nil, err)
		return
	}
	go func() {
		p, err := s.openPort(port)
		if err != nil {
			j.fail(err)
			return
		}
		defer p.Close()
		j.set(func(j *job) { j.Step = "reading the radio for a backup" })
		plan, err := prepareWrite(p, &want, dir, j.progress("reading the radio for a backup"))
		if plan != nil {
			j.set(func(j *job) { j.Backup = plan.backup })
		}
		if err != nil {
			j.fail(err)
			return
		}
		if len(plan.changes) == 0 {
			j.set(func(j *job) {
				j.State = "done"
				j.Message = "The radio already matches: nothing written. Its read is saved as " + plan.backup + "."
			})
			return
		}
		j.set(func(j *job) { j.State, j.Changes, j.Step = "confirm", plan.changes, "waiting for you" })
		select {
		case ok := <-j.confirm:
			if !ok {
				j.set(func(j *job) { j.State, j.Message = "cancelled", "Not written. The radio is unchanged." })
				return
			}
		case <-time.After(10 * time.Minute):
			j.set(func(j *job) { j.State, j.Message = "cancelled", "No answer in 10 minutes: not written." })
			return
		}
		j.set(func(j *job) { j.State, j.Step = "running", "writing" })
		after, err := writeAndCheck(p, &want, plan.backup, j.progress("writing, then reading back"))
		if err != nil {
			j.fail(err)
			return
		}
		path, err := saveRead(&after.Codeplug, want.Info().Model, dir, "MW")
		msg := fmt.Sprintf("Written and read back: the radio matches. Backup of the radio before: %s.", plan.backup)
		if err == nil {
			// What is open is now what is in the radio.
			if b, rerr := os.ReadFile(path); rerr == nil {
				s.mu.Lock()
				if s.a != nil && s.a.Codeplug == want.Codeplug {
					s.open(filepath.Base(path), b)
				}
				s.mu.Unlock()
			}
			msg += " The radio as written: " + path + "."
		}
		j.set(func(j *job) { j.State, j.Message = "done", msg })
	}()
	reply(w, map[string]string{"state": "running"}, nil)
}

func (s *session) confirmJob(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Write bool `json:"write"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256)).Decode(&req); err != nil {
		reply(w, nil, err)
		return
	}
	s.mu.Lock()
	j := s.job
	s.mu.Unlock()
	if j == nil {
		reply(w, nil, errors.New("no write is waiting"))
		return
	}
	j.mu.Lock()
	waiting := j.State == "confirm"
	j.mu.Unlock()
	if !waiting {
		reply(w, nil, errors.New("no write is waiting"))
		return
	}
	select {
	case j.confirm <- req.Write:
	default:
	}
	reply(w, map[string]bool{"ok": true}, nil)
}

// radioWide edits the Radio Wide screen. The body is a RadioWide; fields
// left out keep their values.
func (s *session) radioWide(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.a == nil {
		reply(w, nil, errors.New("no archive open"))
		return
	}
	work := *s.a
	c, err := codeplug.Parse(work.Codeplug[:])
	if err != nil {
		reply(w, nil, err)
		return
	}
	want := c.RadioWide()
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&want); err != nil {
		reply(w, nil, err)
		return
	}
	if err := c.SetRadioWide(want); err != nil {
		reply(w, nil, err)
		return
	}
	if _, err := codeplug.Parse(work.Codeplug[:]); err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

// changed reports unsaved edits; the caller holds s.mu.
func (s *session) changed() bool {
	o, err := archive.Decode(s.orig)
	return err != nil || o.Codeplug != s.a.Codeplug
}

// modeOp is the Mode screen's Add, Delete and Copy buttons.
func (s *session) modeOp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Op string `json:"op"` // add, delete, copy
		N  int    `json:"n"`  // delete: the mode; copy: from
		To int    `json:"to"` // copy: to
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
	work := *s.a
	c, err := codeplug.Parse(work.Codeplug[:])
	if err != nil {
		reply(w, nil, err)
		return
	}
	sel := 0
	switch req.Op {
	case "add":
		sel, err = c.AddMode()
		sel++
	case "delete":
		err = c.DeleteMode(req.N - 1)
		sel = min(req.N, len(c.Modes()))
	case "copy":
		err = c.CopyMode(req.N-1, req.To-1)
		sel = req.To
	default:
		err = fmt.Errorf("unknown mode operation %q", req.Op)
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	switch req.Op {
	case "add":
		s.from = append(s.from, -1)
	case "delete":
		if i := req.N - 1; i >= 0 && i < len(s.from) {
			s.from = append(s.from[:i:i], s.from[i+1:]...)
		}
	}
	st := s.state()
	st.Select = sel
	reply(w, st, nil)
}

// setScan takes the whole Scan screen.
func (s *session) setScan(w http.ResponseWriter, r *http.Request) {
	var sc codeplug.Scan
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&sc); err != nil {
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
	c, err := codeplug.Parse(work.Codeplug[:])
	if err == nil {
		err = c.SetScan(sc)
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

// setAcc takes the whole External Accessories screen.
func (s *session) setAcc(w http.ResponseWriter, r *http.Request) {
	var a codeplug.Accessories
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&a); err != nil {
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
	c, err := codeplug.Parse(work.Codeplug[:])
	if err == nil {
		err = c.SetAccessories(a)
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

func (s *session) setBattery(w http.ResponseWriter, r *http.Request) {
	var b codeplug.Battery
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&b); err != nil {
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
	c, err := codeplug.Parse(work.Codeplug[:])
	if err == nil {
		err = c.SetBattery(b)
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

func (s *session) setRepeater(w http.ResponseWriter, r *http.Request) {
	var n codeplug.RepeaterWide
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&n); err != nil {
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
	c, err := codeplug.Parse(work.Codeplug[:])
	if err == nil {
		err = c.SetRepeaterWide(n)
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

func (s *session) setPhones(w http.ResponseWriter, r *http.Request) {
	var list []codeplug.Phone
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&list); err != nil {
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
	c, err := codeplug.Parse(work.Codeplug[:])
	if err == nil {
		err = c.SetPhones(list)
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}

// setSignalling takes the whole list of systems; RSS cannot add or remove
// one, so the count must match.
func (s *session) setSignalling(w http.ResponseWriter, r *http.Request) {
	var list []codeplug.DTMF
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&list); err != nil {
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
	c, err := codeplug.Parse(work.Codeplug[:])
	if err == nil && len(list) != len(c.Signalling()) {
		err = fmt.Errorf("the codeplug has %d signalling systems; RSS cannot add or remove one", len(c.Signalling()))
	}
	for i := 0; err == nil && i < len(list); i++ {
		if list[i] != c.Signalling()[i] {
			err = c.SetSignalling(i, list[i])
		}
	}
	if err == nil {
		_, err = codeplug.Parse(work.Codeplug[:])
	}
	if err != nil {
		reply(w, nil, err)
		return
	}
	s.a = &work
	reply(w, s.state(), nil)
}
