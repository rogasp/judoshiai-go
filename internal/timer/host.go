// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judotimer/comm.c in JudoShiai, see NOTICE.

// Package timer stands between the screens that run the clocks and JudoShiai. The rules of the clock
// are in the page of the screen that runs it (engine.js), so that it goes on when the network is
// gone. Here is what the others need: JudoShiai the results, the other screens and the programs that
// listen to a JudoTimer what the clock shows.
package timer

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"judoshiaigo/internal/info"
	"judoshiaigo/internal/link"
	"judoshiaigo/internal/wire"
)

const (
	// Mats is how many JudoShiai has.
	Mats = 20

	resendAfter = 14 * time.Second // JudoTimer's own patience
	silentAfter = 12 * time.Second
	maxState    = 24 << 10
	keepIDs     = 200
)

var (
	ErrMat   = errors.New("mat")
	ErrTaken = errors.New("taken")
	ErrState = errors.New("state")
)

// Extras are what JudoTimer does not have. All are off until the organiser turns them on.
type Extras struct {
	Panel bool `json:"panel"`
	Board bool `json:"board"`
	Undo  bool `json:"undo"`
	Times bool `json:"times"`
	Flags bool `json:"flags"`
	// Judogi: a match waits for the judogi control. (deviation D-87)
	Judogi bool `json:"judogi"`
	// Public: the menu can open the screen of the audience. (deviation D-218)
	Public bool `json:"public"`
}

// State is what we need to understand of what the page keeps. The rest is passed on as it is.
type State struct {
	Cur    wire.NextMatch `json:"cur"`
	Pts    [2][5]int32    `json:"pts"`
	Total  float64        `json:"total"`
	El     float64        `json:"el"`
	Run    bool           `json:"run"`
	Hold   bool           `json:"hold"`
	Hel    float64        `json:"hel"`
	Pins   [4]float64     `json:"pins"`
	Who    int32          `json:"who"`
	Score  int32          `json:"score"`
	Wait   []struct{ Who, Score int32 }
	Rest   bool   `json:"rest"`
	Flags  int32  `json:"restFlags"`
	Screen string `json:"screen"`
	// Switched: the first of the two is the second in the match. A JudoTimer keeps that to itself, except when
	// it names the winner. Results already have it right.
	Switched bool `json:"switched"`
}

// Said is what the page shows in words, in its own language.
type Said struct {
	Text     string `json:"text"`
	Big      string `json:"big"`
	Winner   int32  `json:"winner"`
	Hikiwake string `json:"hikiwake"` // the word, when nobody won
}

// Report is one message from the screen that runs a clock.
type Report struct {
	Mat   int             `json:"mat"`
	ID    string          `json:"id"`
	Epoch int             `json:"epoch"`
	Seq   int64           `json:"seq"`
	State json.RawMessage `json:"state"`
	Said  Said            `json:"said"`
}

// View is what a screen is told about its mat.
type View struct {
	Light   link.Light      `json:"light"`
	Waiting int             `json:"waiting"` // messages JudoShiai has not got yet
	Rev     int64           `json:"rev"`
	Epoch   int             `json:"epoch"`
	Owned   bool            `json:"owned"`  // a screen runs this clock
	Yours   bool            `json:"yours"`  // and it is this one
	Silent  bool            `json:"silent"` // it has not been heard for a while
	Next    *wire.NextMatch `json:"next"`
	NextNo  int64           `json:"nextNo"`
	Seq     int64           `json:"seq"`
	State   json.RawMessage `json:"state,omitempty"`
	Age     float64         `json:"age"` // seconds since the state was true
	Port    int             `json:"port,omitempty"`
	// Flags has the flag of each country in Next, when they are turned on.
	Flags map[string]string `json:"flags,omitempty"`
}

type mat struct {
	next   *wire.NextMatch
	nextNo int64

	owner string
	epoch int
	heard time.Time

	seq   int64
	raw   json.RawMessage
	state State
	said  Said
	at    time.Time

	result *wire.Result // sent, but JudoShiai has not moved on from the match
	sent   time.Time

	out *labels
}

// Host has the clocks of all the mats, with one connection to JudoShiai.
type Host struct {
	Allowed  func() Extras
	Revision func() int64
	// Open gives programs that listen to a JudoTimer a way in, and its port. Nil: they cannot.
	Open func(mat int) (Listener, int, error)

	link *link.Link
	now  func() time.Time
	ctx  context.Context
	once sync.Once

	mu    sync.Mutex
	light link.Light
	mats  [Mats + 1]mat
	done  []string // results already taken care of
	watch map[chan struct{}]struct{}
}

// New makes the host. Nothing is connected until a screen asks for a mat.
func New(ctx context.Context, address func() string) *Host {
	h := &Host{light: link.Yellow, now: time.Now, ctx: ctx, watch: map[chan struct{}]struct{}{},
		Allowed: func() Extras { return Extras{} }, Revision: func() int64 { return 0 }}
	h.link = link.New(rand.Int32N(1<<30)+1, wire.AppTimer, address, h.got, h.lamp)
	return h
}

// Sender is the number all the clocks here have in what they send.
func (h *Host) Sender() int32 { return h.link.Sender }

func (h *Host) lamp(l link.Light) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.light = l
	h.tell()
}

func (h *Host) got(m wire.Message) {
	if m.Next == nil || m.Next.Tatami < 1 || m.Next.Tatami > Mats {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	t := &h.mats[m.Next.Tatami]
	t.next = m.Next
	t.nextNo++
	if r := t.result; r != nil {
		if r.Category != m.Next.Category || r.Number != m.Next.Number {
			t.result = nil
		} else if h.now().Sub(t.sent) > resendAfter { // it still asks for the same match: the result was lost
			t.sent = h.now()
			h.link.Send(wire.Message{Type: wire.TypeResult, Result: r})
		}
	}
	h.tell()
}

func (h *Host) mat(n int) (*mat, error) {
	if n < 1 || n > Mats {
		return nil, ErrMat
	}
	return &h.mats[n], nil
}

// Watch starts the connection the first time, and gives a channel that gets a signal at every change.
func (h *Host) Watch() (<-chan struct{}, func()) {
	h.once.Do(func() { go h.link.Run(h.ctx) })
	c := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.watch[c] = struct{}{}
	return c, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.watch, c)
	}
}

func (h *Host) tell() {
	for c := range h.watch {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// View is how things are on one mat, for the screen id.
func (h *Host) View(n int, id string) (View, error) {
	rev, flags := h.Revision(), h.Allowed().Flags
	h.mu.Lock()
	defer h.mu.Unlock()
	t, err := h.mat(n)
	if err != nil {
		return View{}, err
	}
	v := View{Light: h.light, Waiting: h.link.Waiting(), Rev: rev, Epoch: t.epoch, Owned: t.owner != "", Yours: t.owner != "" && t.owner == id,
		Silent: h.now().Sub(t.heard) > silentAfter, Next: t.next, NextNo: t.nextNo, Seq: t.seq}
	if !v.Yours && t.raw != nil {
		v.State, v.Age = t.raw, h.now().Sub(t.at).Seconds()
	}
	if t.out != nil {
		v.Port = t.out.port
	}
	if flags && t.next != nil {
		v.Flags = map[string]string{}
		for _, name := range []string{t.next.Blue1, t.next.White1, t.next.Blue2, t.next.White2} {
			if p := strings.Split(name, "\t"); len(p) > 2 && info.Flag(p[2]) != "" {
				v.Flags[p[2]] = info.Flag(p[2])
			}
		}
	}
	return v, nil
}

// Take gives the clock of a mat to a screen. It gets it when nobody has it, when it had it before the
// page was loaded again, or when force says that someone has chosen to take over.
func (h *Host) Take(n int, id, before string, force bool) (View, error) {
	h.mu.Lock()
	t, err := h.mat(n)
	switch {
	case err != nil:
	case id == "":
		err = ErrState
	case t.owner != "" && t.owner != id && t.owner != before && !force:
		err = ErrTaken
	}
	if err != nil {
		h.mu.Unlock()
		return View{}, err
	}
	if t.owner != id {
		t.owner = id
		t.epoch++
	}
	t.heard = h.now()
	h.open(n, t)
	raw, at := t.raw, t.at
	h.tell()
	h.mu.Unlock()
	v, err := h.View(n, id)
	if raw != nil {
		v.State, v.Age = raw, h.now().Sub(at).Seconds()
	}
	return v, err
}

// Leave lets someone else have the clock.
func (h *Host) Leave(n int, id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t, err := h.mat(n)
	if err == nil && id != "" && t.owner == id {
		t.owner = ""
		h.tell()
	}
	return err
}

// Report is how the clock is now. The newest counts; a late one changes nothing.
func (h *Host) Report(r Report) error {
	var s State
	if len(r.State) > maxState || json.Unmarshal(r.State, &s) != nil {
		return ErrState
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	t, err := h.mat(r.Mat)
	if err != nil {
		return err
	}
	if t.owner != r.ID || t.epoch != r.Epoch || r.ID == "" {
		return ErrTaken
	}
	quiet := h.now().Sub(t.heard) > silentAfter
	t.heard = h.now()
	if r.Seq < t.seq {
		return nil
	}
	same := r.Seq == t.seq
	t.seq, t.raw, t.state, t.said, t.at = r.Seq, r.State, s, r.Said, h.now()
	if t.out != nil {
		t.out.kick()
	}
	if !same || quiet {
		h.tell()
	}
	return nil
}

// Result sends what a match ended with, once however many times the page asks. A screen that has lost
// the clock can only send with force, when someone has chosen to.
func (h *Host) Result(n int, id, rid string, force bool, r wire.Result) error {
	return h.once1(n, id, rid, force, func(t *mat) error {
		if r.Category < 10000 || r.Number < 1 || r.Number >= 1000 {
			return ErrState
		}
		r.Tatami = int32(n)
		if !h.link.Send(wire.Message{Type: wire.TypeResult, Result: &r}) {
			return errors.New("full")
		}
		if t.owner == id {
			t.result, t.sent = &r, h.now()
		}
		return nil
	})
}

// CancelRest tells JudoShiai that a match started before the rest was over.
func (h *Host) CancelRest(n int, id, rid string, c wire.CancelRest) error {
	return h.once1(n, id, rid, false, func(*mat) error {
		if !h.link.Send(wire.Message{Type: wire.TypeCancelRest, Cancel: &c}) {
			return errors.New("full")
		}
		return nil
	})
}

func (h *Host) once1(n int, id, rid string, force bool, do func(*mat) error) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t, err := h.mat(n)
	if err != nil {
		return err
	}
	if rid == "" || id == "" {
		return ErrState
	}
	for _, d := range h.done {
		if d == rid {
			return nil
		}
	}
	if t.owner != id && !force {
		return ErrTaken
	}
	if err := do(t); err != nil {
		return err
	}
	if h.done = append(h.done, rid); len(h.done) > keepIDs {
		h.done = h.done[1:]
	}
	h.tell()
	return nil
}
