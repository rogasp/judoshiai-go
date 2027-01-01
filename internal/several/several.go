// SPDX-License-Identifier: GPL-3.0-or-later

// Package several lets other computers work in the competition of the main computer, and take it over when it has stopped.
//
// There is one file, and the main computer has it. What is done on a connected computer is sent to the main computer's
// own pages, so there is one set of rules and one order of things. A connected computer gets a copy of the file after each
// change. Nobody takes over by himself: someone has to say so.
//
// A competition has a number that goes up each time it is taken over. Computers that have worked together know a secret,
// and ask each other for that number: a main computer that finds a higher one running has been replaced, and stops.
package several

// deviation D-151, all of this package

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

const (
	ending    = ".several.json"
	mostPeers = 20
	keptFrom  = 5 // competitions of other computers that there are copies of
)

// Times that a test makes shorter.
var (
	hold    = 4 * time.Second // how long the main computer waits with an answer when nothing is new
	silent  = 7 * time.Second // after this there is no contact
	retry   = 2 * time.Second
	looking = 4 * time.Second // between the questions to those we have worked with
	quick   = 1500 * time.Millisecond
)

// Peer is another computer.
type Peer struct {
	Node string `json:"node"` // made up the first time the program is used for this
	Name string `json:"name"`
	Addr string `json:"addr"` // address and port
}

// bond is what belongs to a competition, beside its file.
type bond struct {
	ID     string `json:"id"`
	Term   int64  `json:"term"`
	Secret string `json:"secret"`
	Peers  []Peer `json:"peers"`
	Left   *Peer  `json:"left,omitempty"` // who took it over: this file has been left behind
	Top    int64  `json:"top,omitempty"`  // the highest term heard of, when it was left
}

// Meta comes with each copy: all that is needed to go on from it, and is not in the file itself.
type Meta struct {
	bond
	Main    Peer           `json:"main"`
	File    string         `json:"file"`
	Draw    int            `json:"draw"`
	Set     int64          `json:"set"`
	Written int64          `json:"written"`
	At      int64          `json:"at"` // when it came here, in milliseconds
	Keep    shiai.Settings `json:"keep"`
	Clubs   []shiai.Club   `json:"clubs"`
}

// Beat is what the main computer tells the connected ones, at each change and all the time.
type Beat struct {
	Rev     int64        `json:"rev"`
	Set     int64        `json:"set"`
	ID      string       `json:"id"` // of the competition
	File    string       `json:"file"`
	Bad     string       `json:"bad"`
	Written int64        `json:"written"`
	Extra   shiai.Extras `json:"extra"`
	Still   bool         `json:"still"`
	Format  shiai.Format `json:"format"`
}

// Join is how a computer presents itself, with the password.
type Join struct {
	Password, Node, Name, Build string
	Port                        int
}

// Joined is the answer.
type Joined struct {
	Node string `json:"node"`
	Name string `json:"name"`
	Key  string `json:"key"`
}

// client is a computer that is connected to us.
type client struct {
	Peer
	seen    time.Time
	written int64
	at      time.Time // of its copy
}

// Options are what it works with.
type Options struct {
	Dir   string // for the copies of others' competitions
	Name  string // of this computer
	Port  int
	Lan   bool   // whether others can reach us
	Build string // the same on all the computers, or they do not work together
	Main  *shiai.Host
	Host  *weigh.Host
}

// Keeper is all of it on this computer.
type Keeper struct {
	Options
	node string
	web  *http.Client
	done context.Context

	mu      sync.Mutex
	own     *bond // of the competition that is open here, nil until someone has connected
	file    string
	clients map[string]*client
	anyway  string   // the file that is opened though it is old
	joined  int64    // goes up when someone new is there: the others have to know
	line    *line    // to the main computer, nil when we are not connected
	stopped *stopped // another computer has taken over from us
	took    *took
}

type stopped struct {
	Peer
	file string
	at   time.Time
}

type took struct {
	from string
	at   time.Time // of the copy
	file string
}

// New is ready at once. Call it before a competition is opened.
func New(ctx context.Context, o Options) (*Keeper, error) {
	if err := os.MkdirAll(o.Dir, 0o700); err != nil {
		return nil, err
	}
	k := &Keeper{Options: o, done: ctx, clients: map[string]*client{}, web: &http.Client{
		Transport:     &http.Transport{DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext, IdleConnTimeout: 30 * time.Second, MaxIdleConnsPerHost: 8},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	k.Name = clean(o.Name)
	path := filepath.Join(o.Dir, "this.txt")
	b, err := os.ReadFile(path)
	if k.node = strings.TrimSpace(string(b)); err != nil || len(k.node) < 20 {
		k.node = rand.Text()
		if err := shiai.Whole(path, []byte(k.node+"\n")); err != nil {
			return nil, err
		}
	}
	k.again()
	go k.look(ctx)
	return k, nil
}

func clean(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsGraphic(r) && r != '|' {
			return r
		}
		return -1
	}, name)
	if r := []rune(name); len(r) > 40 {
		name = string(r[:40])
	}
	if name = strings.TrimSpace(name); name == "" {
		name = "?"
	}
	return name
}

func (k *Keeper) on() bool { return k.Host.Settings().Main.Extra.Several }

func (k *Keeper) me() Peer { return Peer{Node: k.node, Name: k.Name} }

/* the main computer */

// Opened is to be told what is open here now. Nothing when it is closed.
func (k *Keeper) Opened(file string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if file == k.file {
		return
	}
	k.file, k.own = file, nil
	if file != "" {
		k.own, k.stopped = k.read(file), nil
		k.bring()
	}
	if k.took != nil && k.took.file != file {
		k.took = nil
	}
}

// bring makes those who are connected go on with the competition that was opened now. Call with the lock held.
func (k *Keeper) bring() {
	if len(k.clients) == 0 {
		return
	}
	next := newBond()
	if k.own != nil {
		next = *k.own
	}
	for _, c := range k.clients {
		next.add(c.Peer)
	}
	if err := write(k.path(k.file), next); err != nil {
		log.Printf("the connected computers get no copies: %v", err)
		return
	}
	k.own = &next
	k.joined++
}

func newBond() bond { return bond{ID: rand.Text(), Term: 1, Secret: rand.Text() + rand.Text()} }

func (b *bond) add(p Peer) {
	b.Peers = slices.DeleteFunc(slices.Clone(b.Peers), func(o Peer) bool { return o.Node == p.Node })
	b.Peers = append(b.Peers, p)
	b.Peers = b.Peers[max(0, len(b.Peers)-mostPeers):]
}

func (k *Keeper) path(file string) string { return k.Main.Beside(file, ending) }

func (k *Keeper) read(file string) *bond { return readBond(k.path(file)) }

func readBond(path string) *bond {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	o := &bond{}
	if json.Unmarshal(b, o) != nil || o.ID == "" || o.Secret == "" {
		return nil
	}
	return o
}

func write(path string, v any) error {
	b, err := json.Marshal(v)
	if err == nil {
		err = shiai.Whole(path, b)
	}
	return err
}

// Welcome takes in a computer whose password was right, from the address ip.
func (k *Keeper) Welcome(ip string, in Join) (Joined, error) {
	if err := k.Ready(in.Build); err != nil {
		return Joined{}, err
	}
	p := Peer{Node: in.Node, Name: clean(in.Name), Addr: net.JoinHostPort(ip, fmt.Sprint(in.Port))}
	if len(p.Node) < 20 || len(p.Node) > 64 || in.Port < 1 || in.Port > 65535 {
		return Joined{}, errors.New("not understood")
	}
	if p.Node == k.node {
		return Joined{}, shiai.Problem{Text: "That is this computer"}
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.file == "" {
		return Joined{}, shiai.Problem{Text: "No competition is open there"}
	}
	next := newBond()
	if k.own != nil {
		next = *k.own
	}
	next.add(p)
	if err := write(k.path(k.file), next); err != nil {
		return Joined{}, shiai.Problem{Text: "Not saved", About: err.Error()}
	}
	if k.own == nil || !slices.Equal(k.own.Peers, next.Peers) {
		k.joined++
	}
	k.own = &next
	k.clients[p.Node] = &client{Peer: p, seen: time.Now()}
	return Joined{Node: k.node, Name: k.Name}, nil
}

// Ready tells why nobody can connect, if so. Asked before the password is, so that a wrong program is not a wrong password.
func (k *Keeper) Ready(build string) error {
	switch {
	case !k.on():
		return shiai.Problem{Text: "Several main programs is not turned on there"}
	case !k.Lan:
		return shiai.Problem{Text: "The program there was started without --lan"}
	case k.Connected():
		return shiai.Problem{Text: "That computer is itself connected to another one"}
	case build != k.Build:
		return shiai.Problem{Text: "The computers do not have the same version of the program"}
	}
	return nil
}

// Called is the name of a connected computer, for the log.
func (k *Keeper) Called(node string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	if c := k.clients[node]; c != nil {
		return c.Name
	}
	return "?"
}

// Next waits until there is something else than the connected computer knows, or a while.
func (k *Keeper) Next(ctx context.Context, node string, rev, set int64) (Beat, error) {
	if !k.on() {
		return Beat{}, shiai.Problem{Text: "Several main programs is not turned on there"}
	}
	k.mu.Lock()
	c := k.clients[node]
	if c != nil {
		c.seen = time.Now()
	}
	k.mu.Unlock()
	if c == nil {
		return Beat{}, errors.New("unknown")
	}
	changed, stop := k.Main.Watch()
	defer stop()
	over := time.NewTimer(hold)
	defer over.Stop()
	for {
		if b := k.beat(); b.Rev != rev || b.Set != set {
			return b, nil
		}
		select {
		case <-ctx.Done():
			return Beat{}, ctx.Err()
		case <-k.done.Done():
			return Beat{}, k.done.Err()
		case <-over.C:
			return k.beat(), nil
		case <-changed:
		}
	}
}

// set is the number of the settings, of the clubs and of who has joined.
func (k *Keeper) set() int64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.Host.Revision() + k.Main.Rewritten() + k.joined
}

func (k *Keeper) beat() Beat {
	v, s := k.Main.View(), k.Host.Settings().Main
	set, id := k.set(), ""
	k.mu.Lock()
	if k.own != nil {
		id = k.own.ID
	}
	k.mu.Unlock()
	return Beat{Rev: v.Rev, Set: set, ID: id, File: v.File, Bad: v.Bad, Written: k.Main.Written(), Extra: s.Extra, Still: s.Still, Format: s.Format}
}

// Copy is the file for a connected computer, with what belongs to it.
func (k *Keeper) Copy() (Meta, []byte, error) {
	c := k.Main.Contest()
	if c == nil || !k.on() {
		return Meta{}, nil, shiai.Problem{Text: "No competition is open"}
	}
	set := k.set() // before the rest: if it changes meanwhile there is another copy
	b, written, draw, err := c.Snapshot()
	if err != nil {
		return Meta{}, nil, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.own == nil || k.file != c.File {
		return Meta{}, nil, shiai.Problem{Text: "No competition is open"}
	}
	s := k.Host.Settings().Main
	s.File, s.System = "", nil
	return Meta{bond: *k.own, Main: k.me(), File: c.File, Draw: draw, Set: set, Written: written, Keep: s, Clubs: k.Main.Clubs()}, b, nil
}

// Got remembers that a connected computer has all of a copy.
func (k *Keeper) Got(node string, written int64) {
	k.mu.Lock()
	if c := k.clients[node]; c != nil {
		c.seen, c.written, c.at = time.Now(), written, time.Now()
	}
	k.mu.Unlock()
	k.Main.Again()
}

// Left is when a connected computer says goodbye.
func (k *Keeper) Left(node string) {
	k.mu.Lock()
	delete(k.clients, node)
	k.mu.Unlock()
	k.Main.Again()
}

/* who runs it */

// Question and Answer are exchanged by computers that have worked together. Nobody else gets an answer.
type Question struct {
	Peer
	ID      string `json:"id"`
	Nonce   string `json:"nonce"`
	Port    int    `json:"port"`
	Running bool   `json:"running"`
	Term    int64  `json:"term"`
	Sign    string `json:"sign"`
}

// Answer to a Question.
type Answer struct {
	Node    string `json:"node"`
	Name    string `json:"name"`
	Running bool   `json:"running"`
	Term    int64  `json:"term"`
	Sign    string `json:"sign"`
}

func sign(secret string, parts ...any) string {
	m := hmac.New(sha256.New, []byte(secret))
	_ = json.NewEncoder(m).Encode(parts)
	return hex.EncodeToString(m.Sum(nil))
}

func (q Question) sum(secret string) string {
	return sign(secret, "question", q.ID, q.Nonce, q.Node, q.Name, q.Port, q.Running, q.Term)
}

func (a Answer) sum(secret, id, nonce string) string {
	return sign(secret, "answer", id, nonce, a.Node, a.Name, a.Running, a.Term)
}

// before tells whether the other one goes before us. Two who took over at the same time have the same term: one of them stays.
func before(term int64, node string, mine int64, me string) bool {
	return term > mine || term == mine && node > me
}

// known is what we know about a competition, whether it is open or not. Call with the lock held.
func (k *Keeper) known(id string) (best *bond, running bool) {
	if k.own != nil && k.own.ID == id {
		return k.own, k.file != ""
	}
	if m, err := k.meta(id); err == nil {
		best = &m.bond
	}
	all, _ := filepath.Glob(filepath.Join(filepath.Dir(k.path("x")), "*"+ending))
	for _, p := range all {
		if b := readBond(p); b != nil && b.ID == id && (best == nil || b.Term > best.Term) {
			best = b
		}
	}
	return best, false
}

var errUnknown = errors.New("unknown")

// Who answers one of those we have worked with, from the address ip.
func (k *Keeper) Who(ip string, q Question) (Answer, error) {
	k.mu.Lock()
	b, running := k.known(q.ID)
	k.mu.Unlock()
	if b == nil || !hmac.Equal([]byte(q.sum(b.Secret)), []byte(q.Sign)) {
		return Answer{}, errUnknown
	}
	a := Answer{Node: k.node, Name: k.Name, Running: running, Term: b.Term}
	a.Sign = a.sum(b.Secret, q.ID, q.Nonce)
	if running && q.Running && before(q.Term, q.Node, b.Term, k.node) {
		go k.stepDown(q.ID, q.Term, Peer{Node: q.Node, Name: clean(q.Name), Addr: net.JoinHostPort(ip, fmt.Sprint(q.Port))})
	}
	return a, nil
}

type found struct {
	Peer
	Running bool
	Term    int64
}

// ask all of them at once. Those who do not answer are not in the list.
func (k *Keeper) ask(ctx context.Context, b bond, running bool, peers []Peer) []found {
	ctx, stop := context.WithTimeout(ctx, quick)
	defer stop()
	var wait sync.WaitGroup
	all := make([]*found, len(peers))
	for i, p := range peers {
		if p.Node == k.node || p.Addr == "" {
			continue
		}
		wait.Go(func() {
			q := Question{Peer: k.me(), ID: b.ID, Nonce: rand.Text(), Port: k.Port, Running: running, Term: b.Term}
			q.Sign = q.sum(b.Secret)
			var a Answer
			if err := k.post(ctx, "http://"+p.Addr+"/several/who", "", q, &a); err != nil || !hmac.Equal([]byte(a.sum(b.Secret, q.ID, q.Nonce)), []byte(a.Sign)) {
				return
			}
			p.Node, p.Name = a.Node, clean(a.Name)
			all[i] = &found{p, a.Running, a.Term}
		})
	}
	wait.Wait()
	out := []found{}
	for _, f := range all {
		if f != nil {
			out = append(out, *f)
		}
	}
	return out
}

// Old starts what Before says about a file that has been left behind. The page knows it.
const Old = "This file is older than the competition on another computer"

// Anyway lets the next opening of a file through, though it has been left behind. Someone has said so: the computer with
// the later file may be gone for good.
func (k *Keeper) Anyway(file string) {
	k.mu.Lock()
	k.anyway = file
	k.mu.Unlock()
}

// Before is asked before a competition is opened here: has someone else taken it over? Then this file lacks what was done
// afterwards, also when the other one is off or has closed it. (deviation D-154)
func (k *Keeper) Before(file string) error {
	k.mu.Lock()
	anyway := k.anyway == file
	k.anyway = ""
	k.mu.Unlock()
	b := k.read(file)
	if b == nil {
		return nil
	}
	top, later, running := max(b.Term, b.Top), b.Left, false
	for _, f := range k.ask(k.done, *b, false, b.Peers) {
		if f.Running && (b.Left != nil || before(f.Term, f.Node, b.Term, k.node)) {
			later, running = &f.Peer, true
		}
		if f.Term > top {
			if top = f.Term; !running {
				later = &f.Peer
			}
		}
	}
	k.mu.Lock()
	if o, _ := k.known(b.ID); o != nil && o.Term > top {
		top = o.Term
		if !running {
			me := k.me()
			later = &me
		}
	}
	k.mu.Unlock()
	if later == nil {
		return nil
	}
	if anyway && !running {
		b.Term, b.Left, b.Top = top+1, nil, 0
		if err := write(k.path(file), b); err != nil {
			return shiai.Problem{Text: "Not saved", About: err.Error()}
		}
		return nil
	}
	b.Left, b.Top = later, top
	if err := write(k.path(file), b); err != nil {
		log.Printf("%s: not remembered that it was taken over: %v", file, err)
	}
	k.mu.Lock()
	k.stopped = &stopped{*later, file, time.Now()}
	k.mu.Unlock()
	go k.Main.Again()
	if running {
		return shiai.Problem{Text: "Another computer runs this competition now", About: later.Name}
	}
	return shiai.Problem{Text: Old, About: later.Name}
}

// look asks those we have worked with, as long as we run a competition. A cable that was out is not a restart.
func (k *Keeper) look(ctx context.Context) {
	tick := time.NewTicker(looking)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		k.mu.Lock()
		b := k.own
		gone := false
		for _, c := range k.clients {
			if d := time.Since(c.seen); d > 2*silent && d < 2*silent+2*looking {
				gone = true // show it
			}
		}
		k.mu.Unlock()
		if gone {
			k.Main.Again()
		}
		if b == nil || k.Main.Contest() == nil {
			continue
		}
		for _, f := range k.ask(ctx, *b, true, b.Peers) {
			if f.Running && before(f.Term, f.Node, b.Term, k.node) {
				k.stepDown(b.ID, f.Term, f.Peer)
				break
			}
		}
	}
}

// stepDown closes the competition here: another computer has taken it over. The file stays. (deviation D-154)
func (k *Keeper) stepDown(id string, term int64, to Peer) {
	k.mu.Lock()
	if k.own == nil || k.own.ID != id || k.file == "" {
		k.mu.Unlock()
		return
	}
	file, b := k.file, *k.own
	b.Left, b.Top = &to, term
	if err := write(k.path(file), b); err != nil {
		log.Printf("%s: not remembered that it was taken over: %v", file, err)
	}
	k.file, k.own, k.clients = "", nil, map[string]*client{}
	k.stopped = &stopped{to, file, time.Now()}
	k.mu.Unlock()
	k.Main.Warn("Another computer runs this competition now|" + to.Name)
	if err := k.Main.Stop(); err != nil { // opened again after a restart, when the other one does not run it
		log.Printf("closing %s: %v", file, err)
	}
	k.Main.Again()
}
