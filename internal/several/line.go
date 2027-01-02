// SPDX-License-Identifier: GPL-3.0-or-later

package several

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
	"judoshiaigo/internal/wire"
)

// What the two programs put in a request to each other.
const (
	Cookie     = "judoshiaigo"
	About      = "X-Judoshiaigo-Copy" // what belongs to the copy
	Screen     = "X-Judoshiaigo-Screen"
	usualPort  = "4390"
	mostAnswer = 64 << 20
	mostKept   = 300
)

// line is the connection to the main computer.
type line struct {
	Peer            // the main computer
	password string // never on the disk: after a restart it is asked for
	key      string
	stop     context.CancelFunc

	beat  Beat
	up    bool
	why   string    // what to do about it, when it is not up
	last  time.Time // when it answered
	copy  *Meta     // the latest that is here
	other *Peer     // someone else runs it now
	kept  map[string]kept
}

// kept is an answer to look at while the main computer is away.
type kept struct {
	head http.Header
	body []byte
}

// saved is what is remembered over a restart.
type saved struct {
	Peer
	ID string `json:"id"`
}

func (k *Keeper) remember() string { return filepath.Join(k.Dir, "connected.json") }

func (k *Keeper) meta(id string) (*Meta, error) {
	b, err := os.ReadFile(filepath.Join(k.Dir, filepath.Base(id)+".json"))
	if err != nil {
		return nil, err
	}
	m := &Meta{}
	return m, json.Unmarshal(b, m)
}

// again goes back to the main computer we had when the program stopped.
func (k *Keeper) again() {
	b, err := os.ReadFile(k.remember())
	var s saved
	if err != nil || json.Unmarshal(b, &s) != nil || s.Addr == "" {
		return
	}
	l := &line{Peer: s.Peer, why: "password", kept: map[string]kept{}}
	if m, err := k.meta(s.ID); err == nil {
		l.copy, l.last, l.beat = m, time.UnixMilli(m.At), Beat{ID: m.ID, File: m.File, Extra: m.Keep.Extra, Still: m.Keep.Still, Format: m.Keep.Format}
	}
	k.start(l)
}

// start keeps the line going until it is stopped.
func (k *Keeper) start(l *line) {
	ctx, stop := context.WithCancel(k.done)
	l.stop = stop
	k.mu.Lock()
	k.line, k.stopped, k.took = l, nil, nil
	k.mu.Unlock()
	go k.run(ctx, l)
}

// usable is the copy, if it is of the competition that the main computer has or had last. Call with the lock held.
func (l *line) usable() *Meta {
	if l.copy == nil || l.beat.ID != "" && l.beat.ID != l.copy.ID {
		return nil
	}
	return l.copy
}

// Connected tells whether we work in the competition of another computer.
func (k *Keeper) Connected() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.line != nil
}

// Via is where our scales, boards and clocks find the competition while we are connected.
func (k *Keeper) Via() string {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.line == nil || !k.line.up || k.line.beat.File == "" {
		return ""
	}
	ip, _, _ := net.SplitHostPort(k.line.Addr)
	return net.JoinHostPort(ip, fmt.Sprint(wire.Port))
}

// Theirs are the settings of the main computer that its competition is shown with.
func (k *Keeper) Theirs() (shiai.Settings, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.line == nil {
		return shiai.Settings{}, false
	}
	b := k.line.beat
	return shiai.Settings{Extra: b.Extra, Still: b.Still, Format: b.Format}, true
}

// failure is an answer that was a no.
type failure struct {
	code int
	text string
}

func (f failure) Error() string { return f.text }

func (k *Keeper) post(ctx context.Context, at, key string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	q, err := http.NewRequestWithContext(ctx, http.MethodPost, at, bytes.NewReader(b))
	if err != nil {
		return err
	}
	q.Header.Set("Content-Type", "application/json")
	return k.fetch(q, key, out)
}

func (k *Keeper) fetch(q *http.Request, key string, out any) error {
	q.Header.Set("X-Forwarded-For", "127.0.0.1") // never someone at that computer itself
	if key != "" {
		q.AddCookie(&http.Cookie{Name: Cookie, Value: key})
	}
	r, err := k.web.Do(q)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if r.StatusCode != http.StatusOK {
		var e struct{ Error string }
		_ = json.Unmarshal(b, &e)
		return failure{r.StatusCode, e.Error}
	}
	return json.Unmarshal(b, out)
}

// find makes an address of what was typed. The name is looked up once: the other program only knows itself by number.
func find(ctx context.Context, typed string) (string, error) {
	typed = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(typed), "http://"), "/main")
	typed = strings.TrimSuffix(typed, "/")
	host, port, err := net.SplitHostPort(typed)
	if err != nil {
		host, port = strings.Trim(typed, "[]"), usualPort
	}
	if host == "" {
		return "", shiai.Problem{Text: "Write the address of the main computer"}
	}
	ctx, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	all, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(all) == 0 {
		return "", shiai.Problem{Text: "There is no computer with that address", About: host}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].IP.To4() != nil && all[j].IP.To4() == nil })
	return net.JoinHostPort(all[0].String(), port), nil
}

func (k *Keeper) join(ctx context.Context, addr, password string) (Joined, error) {
	ctx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	var out Joined
	err := k.post(ctx, "http://"+addr+"/several/join", "", Join{Password: password, Node: k.node, Name: k.Name, Build: k.Build, Port: k.Port}, &out)
	var f failure
	if errors.As(err, &f) {
		if f.text == "" {
			return out, shiai.Problem{Text: "There is no JudoShiaiGO that can be connected to at that address"}
		}
		text, about, _ := strings.Cut(f.text, "|")
		return out, shiai.Problem{Text: text, About: about}
	}
	if err != nil {
		return out, shiai.Problem{Text: "No contact with that address", About: addr}
	}
	out.Name = clean(out.Name)
	return out, nil
}

// Connect starts to work in the competition of another computer. What is open here is closed.
func (k *Keeper) Connect(ctx context.Context, typed, password string) error {
	if !k.on() && !k.Connected() {
		return shiai.Problem{Text: "The function is off"}
	}
	if !k.Lan {
		return shiai.Problem{Text: "Start this program with --lan first: the other computers have to reach it"}
	}
	addr, err := find(ctx, typed)
	if err != nil {
		return err
	}
	j, err := k.join(ctx, addr, password)
	if err != nil {
		return err
	}
	if err := k.Main.Close(); err != nil {
		log.Printf("closing: %v", err)
	}
	k.hangUp()
	p := Peer{Node: j.Node, Name: j.Name, Addr: addr}
	if err := write(k.remember(), saved{Peer: p}); err != nil {
		log.Printf("the connection is not remembered: %v", err)
	}
	k.start(&line{Peer: p, password: password, key: j.Key, last: time.Now(), kept: map[string]kept{}})
	// The page is to have something to show when it asks.
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		k.mu.Lock()
		up := k.line != nil && k.line.up
		k.mu.Unlock()
		if up {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil
}

func (k *Keeper) hangUp() {
	k.mu.Lock()
	l := k.line
	k.line = nil
	k.mu.Unlock()
	if l != nil {
		l.stop()
	}
}

// Disconnect goes back to being a computer of its own, with nothing open.
func (k *Keeper) Disconnect(ctx context.Context) error {
	k.mu.Lock()
	l := k.line
	k.mu.Unlock()
	k.hangUp()
	if l != nil && l.key != "" {
		ctx, stop := context.WithTimeout(ctx, quick)
		defer stop()
		var out any
		_ = k.post(ctx, "http://"+l.Addr+"/several/leave", l.key, struct{}{}, &out)
	}
	defer k.Main.Again()
	if err := os.Remove(k.remember()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// run asks for what is new, again and again. The questions are what shows that both are there.
func (k *Keeper) run(ctx context.Context, l *line) {
	fresh := make(chan struct{}, 1)
	go k.copies(ctx, l, fresh)
	tried := false // the password, since it last worked
	for ctx.Err() == nil {
		k.mu.Lock()
		key, rev, set, password := l.key, l.beat.Rev, l.beat.Set, l.password
		if !l.up {
			rev, set = -1, -1
		}
		k.mu.Unlock()
		var b Beat
		var err error = failure{http.StatusUnauthorized, ""}
		if key != "" {
			c, stop := context.WithTimeout(ctx, silent)
			q, _ := http.NewRequestWithContext(c, http.MethodGet, fmt.Sprintf("http://%s/several/next?rev=%d&set=%d", l.Addr, rev, set), nil)
			err = k.fetch(q, key, &b)
			stop()
		}
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			tried = false
			k.mu.Lock()
			news := !l.up || l.beat != b
			if l.beat.File != b.File && l.up {
				clear(l.kept)
			}
			l.beat, l.up, l.why, l.last, l.other = b, true, "", time.Now(), nil
			k.mu.Unlock()
			if news {
				k.Main.Again()
			}
			select {
			case fresh <- struct{}{}:
			default:
			}
			if b.File == "" {
				k.others(ctx, l)
			}
			continue
		}
		var f failure
		said := errors.As(err, &f)
		if said && f.code == http.StatusUnauthorized && password != "" && !tried {
			tried = true // once: wrong passwords shut everyone out for a while
			j, e := k.join(ctx, l.Addr, password)
			if e == nil && j.Node == l.Node {
				k.mu.Lock()
				l.key = j.Key
				k.mu.Unlock()
				continue
			}
			if !strings.HasPrefix(e0(e), "Wrong password!") {
				tried = false // it has just started, and has nothing open yet
				k.lost(l, e0(e))
				k.others(ctx, l)
				pause(ctx, retry)
				continue
			}
		}
		switch {
		case said && f.code == http.StatusUnauthorized:
			k.lost(l, "password")
		case said:
			k.lost(l, f.text)
		default:
			k.lost(l, "")
		}
		k.others(ctx, l)
		pause(ctx, retry)
	}
}

func e0(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func (k *Keeper) lost(l *line, why string) {
	k.mu.Lock()
	news := l.up || l.why != why
	l.up, l.why = false, why
	k.mu.Unlock()
	if news {
		k.Main.Again()
	}
}

// others looks for a computer that has taken over, when the main computer does not run the competition.
func (k *Keeper) others(ctx context.Context, l *line) {
	k.mu.Lock()
	m := l.copy
	k.mu.Unlock()
	if m == nil {
		return
	}
	var now *Peer
	for _, f := range k.ask(ctx, m.bond, false, slices.Concat(m.Peers, []Peer{l.Peer})) {
		if f.Running && f.Node != l.Node && f.Term >= m.Term {
			now = &f.Peer
			break
		}
	}
	k.mu.Lock()
	news := (now == nil) != (l.other == nil) || now != nil && *now != *l.other
	l.other = now
	k.mu.Unlock()
	if news {
		k.Main.Again()
	}
}

/* the copies (deviation D-152) */

func (k *Keeper) copies(ctx context.Context, l *line, fresh <-chan struct{}) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-fresh:
		}
		k.mu.Lock()
		need := l.beat.File != "" && l.beat.ID != "" && (l.usable() == nil || l.copy.Written != l.beat.Written || l.copy.Set != l.beat.Set || l.copy.Main.Node != l.Node)
		k.mu.Unlock()
		if !need {
			continue
		}
		if err := k.take(ctx, l); err != nil {
			if ctx.Err() == nil {
				log.Printf("no copy from %s: %v", l.Name, err)
			}
			pause(ctx, retry)
			continue
		}
		k.Main.Again()
		pause(ctx, 300*time.Millisecond) // many changes in a row: the last one is what counts
	}
}

func (k *Keeper) take(ctx context.Context, l *line) error {
	ctx, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+l.Addr+"/several/copy", nil)
	if err != nil {
		return err
	}
	k.mu.Lock()
	key := l.key
	k.mu.Unlock()
	q.Header.Set("X-Forwarded-For", "127.0.0.1")
	q.AddCookie(&http.Cookie{Name: Cookie, Value: key})
	r, err := k.web.Do(q)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, shiai.Biggest+1))
	if err != nil {
		return err
	}
	if len(b) > shiai.Biggest {
		return errors.New("too big")
	}
	about, err := base64.StdEncoding.DecodeString(r.Header.Get(About))
	if err != nil {
		return err
	}
	m := &Meta{}
	if err := json.Unmarshal(about, m); err != nil {
		return err
	}
	if m.ID == "" || filepath.Base(m.ID) != m.ID || strings.ContainsAny(m.ID, `/\.:`) {
		return errors.New("no name")
	}
	m.Main.Addr, m.Main.Name, m.At = l.Addr, clean(m.Main.Name), time.Now().UnixMilli()
	if err := shiai.Keep(filepath.Join(k.Dir, m.ID+".shi"), b); err != nil {
		return err
	}
	if err := write(filepath.Join(k.Dir, m.ID+".json"), m); err != nil {
		return err
	}
	k.mu.Lock()
	first := l.copy == nil || l.copy.ID != m.ID
	l.copy = m
	k.mu.Unlock()
	var out any
	_ = k.post(ctx, "http://"+l.Addr+"/several/have", key, map[string]int64{"written": m.Written}, &out) // only for show there
	if first {
		k.tidy(m.ID)
		return write(k.remember(), saved{l.Peer, m.ID})
	}
	return nil
}

// tidy keeps the copies of the latest competitions only.
func (k *Keeper) tidy(id string) {
	all, _ := filepath.Glob(filepath.Join(k.Dir, "*.shi"))
	at := func(p string) time.Time {
		if i, err := os.Stat(p); err == nil {
			return i.ModTime()
		}
		return time.Time{}
	}
	slices.SortFunc(all, func(a, b string) int { return at(b).Compare(at(a)) })
	for _, p := range all[min(keptFrom, len(all)):] {
		if name := strings.TrimSuffix(filepath.Base(p), ".shi"); name != id {
			k.drop(name)
		}
	}
}

func (k *Keeper) drop(id string) {
	_ = os.Remove(filepath.Join(k.Dir, id+".shi"))
	_ = os.Remove(filepath.Join(k.Dir, id+".json"))
}

/* to take over (deviation D-153) */

// TakeOver makes this the main computer, with the latest copy. Someone has said that the other one is off.
func (k *Keeper) TakeOver(ctx context.Context, by shiai.Source) error {
	k.mu.Lock()
	l := k.line
	var m *Meta
	if l != nil && l.usable() != nil {
		c := *l.copy
		m = &c
	}
	running := l != nil && l.up && l.beat.File != ""
	k.mu.Unlock()
	if m == nil {
		return shiai.Problem{Text: "There is no copy of the competition here"}
	}
	if running {
		return shiai.Problem{Text: "The main computer still runs the competition. Close it there first.", About: l.Name}
	}
	for _, f := range k.ask(ctx, m.bond, false, slices.Concat(m.Peers, []Peer{l.Peer})) {
		if f.Running {
			return shiai.Problem{Text: "The main computer still runs the competition. Close it there first.", About: f.Name}
		}
		m.Term = max(m.Term, f.Term)
	}
	b, err := os.ReadFile(filepath.Join(k.Dir, m.ID+".shi"))
	if err != nil {
		return shiai.Problem{Text: "There is no copy of the competition here"}
	}
	name, err := k.Main.Bring(m.File, b)
	if err != nil {
		return err
	}
	next := m.bond
	next.Term++
	next.Left, next.Top = nil, 0
	next.Peers = append(slices.DeleteFunc(slices.Clone(m.Peers), func(p Peer) bool { return p.Node == k.node || p.Node == l.Node }), l.Peer)
	if err := write(k.path(name), next); err != nil {
		return shiai.Problem{Text: "Not saved", About: err.Error()}
	}
	// What the main computer had chosen goes on here, with the password that the others know.
	if err := k.Host.Change(func(s *weigh.Settings) error {
		t := m.Keep
		t.File, t.System = s.Main.File, s.Main.System
		s.Main = t
		return nil
	}); err != nil {
		return err
	}
	if err := k.Main.KeepClubs(m.Clubs); err != nil { // with the abbreviations, or the sheets would change
		return err
	}
	k.Main.Rewrite()
	if err := k.Main.Open(name, m.Draw); err != nil {
		return err
	}
	k.hangUp()
	k.mu.Lock()
	k.took = &took{l.Name, time.UnixMilli(m.At), name}
	k.mu.Unlock()
	_ = os.Remove(k.remember())
	k.drop(m.ID)
	k.Main.Warn("Taken over from|" + l.Name + ", " + time.UnixMilli(m.At).Format(time.TimeOnly))
	k.Main.Note(by, shiai.Entry{Kind: "Tournament", What: "taken over", About: l.Name})
	return nil
}

/* what is asked of the main computer */

const (
	errAway = "No contact with the main computer. Nothing was changed."
	errHow  = "The main computer did not answer. Look if it was saved."
)

// Forward lets the main computer answer a request from a screen here. Nothing is ever sent twice.
func (k *Keeper) Forward(w http.ResponseWriter, r *http.Request, screen string) {
	k.mu.Lock()
	l := k.line
	var key string
	up := false
	if l != nil {
		key, up = l.key, l.up
	}
	k.mu.Unlock()
	if l == nil {
		http.Error(w, "not connected", http.StatusServiceUnavailable)
		return
	}
	at, read := r.URL.RequestURI(), r.Method == http.MethodGet
	no := func(text string) {
		if read {
			k.mu.Lock()
			was, ok := l.kept[at]
			k.mu.Unlock()
			if ok {
				give(w, was.head, http.StatusOK, was.body)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": text})
	}
	if !up {
		no(errAway)
		return
	}
	most := int64(1 << 20)
	if strings.HasPrefix(r.URL.Path, "/main/import/") { // a file from the screen here
		most = shiai.Biggest
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, most))
	if err != nil {
		http.Error(w, "too much", http.StatusRequestEntityTooLarge)
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), time.Minute) // all the web pages take a while
	defer stop()
	q, err := http.NewRequestWithContext(ctx, r.Method, "http://"+l.Addr+at, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "not understood", http.StatusBadRequest)
		return
	}
	q.GetBody = nil // never again by itself
	if t := r.Header.Get("Content-Type"); t != "" {
		q.Header.Set("Content-Type", t)
	}
	q.Header.Set("X-Forwarded-For", "127.0.0.1")
	q.Header.Set(Screen, url.QueryEscape(screen))
	q.AddCookie(&http.Cookie{Name: Cookie, Value: key})
	a, err := k.web.Do(q)
	if err != nil {
		var dial *net.OpError
		if errors.As(err, &dial) && dial.Op == "dial" {
			no(errAway)
			return
		}
		no(errHow)
		return
	}
	defer a.Body.Close()
	b, err := io.ReadAll(io.LimitReader(a.Body, mostAnswer))
	if err != nil || a.StatusCode == http.StatusUnauthorized { // a page that gets 401 would load itself again and again
		if err == nil {
			no(errAway)
		} else {
			no(errHow)
		}
		return
	}
	head := http.Header{}
	for _, h := range []string{"Content-Type", "Content-Security-Policy", "Content-Disposition"} {
		if v := a.Header.Get(h); v != "" {
			head.Set(h, v)
		}
	}
	if read && a.StatusCode == http.StatusOK && len(b) < 4<<20 {
		k.mu.Lock()
		if len(l.kept) >= mostKept {
			clear(l.kept)
		}
		l.kept[at] = kept{head, b}
		k.mu.Unlock()
	}
	give(w, head, a.StatusCode, b)
}

func give(w http.ResponseWriter, head http.Header, code int, b []byte) {
	for h, v := range head {
		w.Header()[h] = v
	}
	w.WriteHeader(code)
	_, _ = w.Write(b)
}

/* what the pages show */

// State is for the window and the line at the top.
type State struct {
	Role    string   `json:"role"` // main, connected or stopped. Empty when nothing of this is going on.
	Name    string   `json:"name"`
	Lan     bool     `json:"lan"`
	Port    int      `json:"port"`
	Other   string   `json:"other,omitempty"` // the main computer, or the one that took over
	Addr    string   `json:"addr,omitempty"`
	File    string   `json:"file,omitempty"`
	Up      bool     `json:"up"`
	Why     string   `json:"why,omitempty"`
	Last    int64    `json:"last,omitempty"` // contact, when it is not up
	Copy    int64    `json:"copy,omitempty"`
	Next    *Peer    `json:"next,omitempty"`
	From    string   `json:"from,omitempty"` // taken over from
	Clients []Client `json:"clients"`
}

// Client is a computer connected to this one.
type Client struct {
	Name string `json:"name"`
	Up   bool   `json:"up"`
	Same bool   `json:"same"` // it has the file as it is now
	At   int64  `json:"at"`   // of its copy
}

// State as it is now.
func (k *Keeper) State() State {
	on, written := k.on(), k.Main.Written()
	k.mu.Lock()
	defer k.mu.Unlock()
	s := State{Name: k.Name, Lan: k.Lan, Port: k.Port, Clients: []Client{}}
	switch l := k.line; {
	case l != nil:
		s.Role, s.Other, s.Addr, s.File, s.Up, s.Why = "connected", l.Name, l.Addr, l.beat.File, l.up, l.why
		if !l.up && !l.last.IsZero() {
			s.Last = l.last.UnixMilli()
		}
		if c := l.usable(); c != nil {
			s.Copy = c.At
		}
		if l.other != nil {
			s.Next = &Peer{Name: l.other.Name, Addr: l.other.Addr}
		}
	case k.stopped != nil:
		s.Role, s.Other, s.Addr, s.File, s.Last = "stopped", k.stopped.Name, k.stopped.Addr, k.stopped.file, k.stopped.at.UnixMilli()
	case on || k.took != nil:
		s.Role = "main"
		if k.took != nil {
			s.From, s.Copy = k.took.from, k.took.at.UnixMilli()
		}
		for _, c := range k.clients {
			one := Client{Name: c.Name, Up: time.Since(c.seen) < 2*silent, Same: c.written == written}
			if !c.at.IsZero() {
				one.At = c.at.UnixMilli()
			}
			s.Clients = append(s.Clients, one)
		}
		slices.SortFunc(s.Clients, func(a, b Client) int { return strings.Compare(a.Name, b.Name) })
	}
	return s
}

// Beat is the latest from the main computer, when we are connected.
func (k *Keeper) Beat() (Beat, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.line == nil {
		return Beat{}, false
	}
	return k.line.beat, true
}
