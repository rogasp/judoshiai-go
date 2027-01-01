// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judojudogi/main.c and comm.c in JudoShiai, see NOTICE.

// Package judogi is JudoJudogi: look up an athlete by ID, and mark the judogi as right or wrong before the match.
// All the screens share one connection to JudoShiai.
package judogi

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"judoshiaigo/internal/info"
	"judoshiaigo/internal/link"
	"judoshiaigo/internal/wire"
)

const (
	rows        = 3  // what is shown, and all that JudoShiai lets anyone mark
	known       = 10 // where a name is looked for
	mats        = 20
	most        = 50 // screens
	keep        = 10 * time.Minute
	late        = 3 * time.Second // an answer that has not come turns the lamp yellow
	patience    = 10 * time.Second
	firstPerson = 10
)

// Extras are what JudoJudogi does not have. All are off until the organiser turns them on.
type Extras struct {
	Touch bool `json:"touch"`
}

// What the line above the matches says.
const (
	Nobody  = ""        // "?"
	Known   = "known"   // the name
	NotSoon = "soon"    // no match soon
	Unknown = "unknown" // neither a number nor a name (an extra function)
	Several = "several" // names to choose from (the same extra function)
)

// View is all a screen shows.
type View struct {
	Light  link.Light     `json:"light"`
	Rev    int64          `json:"rev"`
	Alpha  bool           `json:"alpha"`
	Mats   [][]info.Soon  `json:"mats"` // every mat; the screen shows its own
	What   string         `json:"what"`
	Name   string         `json:"name"`
	Judogi int            `json:"judogi"` // of the one chosen, as the answer said
	Index  int32          `json:"index"`  // the one chosen: yellow
	Serial int            `json:"serial"` // another question or answer
	Hits   []info.Checked `json:"hits,omitempty"`
}

// screen is one page that is open.
type screen struct {
	id     string
	shown  []int // the mats
	asked  time.Time
	busy   bool // no answer yet
	what   string
	saved  wire.EditCompetitor
	serial int
	hits   []info.Checked

	open int
	left time.Time
}

// Host holds the screens.
type Host struct {
	Allowed  func() Extras
	Revision func() int64

	board *info.Board

	mu      sync.Mutex
	screens map[string]*screen
}

// New makes the host. It is connected only while a page is open: JudoShiai has room for 32 programs in all.
func New(address func() string) *Host {
	h := &Host{Allowed: func() Extras { return Extras{} }, Revision: func() int64 { return 0 }, screens: map[string]*screen{}}
	h.board = info.NewJudogi(func() string {
		if !h.used() {
			return ""
		}
		return address()
	})
	h.board.Edit = h.got
	return h
}

// Sender is the number all the screens have in what they send.
func (h *Host) Sender() int32 { return h.board.Sender() }

// Run until ctx ends.
func (h *Host) Run(ctx context.Context) { h.board.Run(ctx) }

func (h *Host) used() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, s := range h.screens {
		if s.open == 0 && time.Since(s.left) > keep {
			delete(h.screens, id)
		}
	}
	return len(h.screens) > 0
}

var (
	errFull   = errors.New("full")
	errScreen = errors.New("station")
)

// Watch opens a screen, and gives a channel that gets a signal at every change.
func (h *Host) Watch(name string) (<-chan struct{}, func(), error) {
	h.mu.Lock()
	s := h.screens[name]
	if s == nil {
		if len(h.screens) >= most {
			h.mu.Unlock()
			return nil, nil, errFull
		}
		s = &screen{}
		h.screens[name] = s
	}
	s.open++
	h.mu.Unlock()
	changed, stop := h.board.Watch()
	return changed, func() {
		stop()
		h.mu.Lock()
		defer h.mu.Unlock()
		s.open--
		s.left = time.Now()
	}, nil
}

// View is how a screen looks now.
func (h *Host) View(name string) View {
	light, alpha := h.board.Light()
	v := View{Light: light, Alpha: alpha, Rev: h.Revision(), Mats: h.board.Soon(rows)}
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.screens[name]
	if s == nil {
		return v
	}
	if v.Light == link.Green && s.busy && time.Since(s.asked) > late { // deviation D-02
		v.Light = link.Yellow
	}
	v.What, v.Serial, v.Index, v.Hits = s.what, s.serial, s.saved.Index, s.hits
	if s.what == Known {
		v.Name = strings.TrimSpace(s.saved.Last + " " + s.saved.First)
		switch {
		case s.saved.MatchFlags&wire.JudogiOK != 0:
			v.Judogi = 1
		case s.saved.MatchFlags&wire.JudogiNOK != 0:
			v.Judogi = 2
		}
	}
	return v
}

func (s *screen) clear(what string) {
	s.saved, s.what, s.hits, s.busy, s.asked = wire.EditCompetitor{}, what, nil, false, time.Time{}
	s.serial++
}

// do something on a screen, and show it.
func (h *Host) do(name string, f func(*screen) error) error {
	defer h.board.Tell() // after the lock
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.screens[name]
	if s == nil {
		return errScreen
	}
	return f(s)
}

// Enter asks for the athlete with this ID. shown is the mats on the screen: only their matches count.
func (h *Host) Enter(name, id string, shown []int) error {
	touch, all := h.Allowed().Touch, h.board.Soon(known)
	// JudoShiai puts the ID between quotation marks in a database question, as it is. (deviation D-07)
	id = wire.Cut(strings.TrimSpace(strings.ReplaceAll(id, `"`, "")), 20)
	if id == "" {
		return nil
	}
	return h.do(name, func(s *screen) error {
		s.clear(Nobody) // deviation D-82
		s.shown = shown
		if touch && byName(s, id, all) {
			return nil
		}
		s.id, s.asked, s.busy = id, time.Now(), true
		h.board.Send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Operation: wire.OpGetByID, ID: id}})
		return nil
	})
}

// byName looks for a name among the matches to come. (deviation D-86)
func byName(s *screen, text string, all [][]info.Soon) bool {
	if utf8.RuneCountInString(text) < 2 || strings.ContainsFunc(text, unicode.IsDigit) {
		return false
	}
	text = strings.ToLower(text)
	var soon []info.Checked
	later := false
	for mat, list := range all {
		if !slices.Contains(s.shown, mat+1) {
			continue
		}
		for n, m := range list {
			for _, p := range []*info.Checked{m.Blue, m.White} {
				if p == nil || !strings.Contains(strings.ToLower(p.First+" "+p.Last+" "+p.First), text) {
					continue
				}
				if n >= rows {
					later = true
				} else if !slices.ContainsFunc(soon, func(o info.Checked) bool { return o.Index == p.Index }) {
					soon = append(soon, *p)
				}
			}
		}
	}
	switch {
	case len(soon) == 1:
		s.choose(soon[0])
	case len(soon) > 1:
		s.what, s.hits = Several, soon
	case later:
		s.what = NotSoon
	default:
		return false
	}
	return true
}

func (s *screen) choose(p info.Checked) {
	s.clear(Known)
	s.saved = wire.EditCompetitor{Index: p.Index, Last: p.Last, First: p.First, Club: p.Club, MatchFlags: [...]int32{0, wire.JudogiOK, wire.JudogiNOK}[p.Judogi]}
}

// Pick chooses someone in the matches without asking JudoShiai: an answer would be shown on every scale in the
// hall, and the number can be the ID of another athlete. (deviation D-86)
func (h *Host) Pick(name string, index int32, shown []int) error {
	touch, all := h.Allowed().Touch, h.board.Soon(rows)
	return h.do(name, func(s *screen) error {
		if !touch || index < firstPerson {
			return errors.New("off")
		}
		s.shown = shown
		for mat, list := range all {
			for _, m := range list {
				for _, p := range []*info.Checked{m.Blue, m.White} {
					if p != nil && p.Index == index && slices.Contains(shown, mat+1) {
						s.choose(*p)
						return nil
					}
				}
			}
		}
		s.clear(NotSoon)
		return nil
	})
}

// Set tells JudoShiai about the one chosen. False when nobody is.
func (h *Host) Set(name string, index int32, ok bool) (sent bool, err error) {
	err = h.do(name, func(s *screen) error {
		// index is the one the page showed: a press that was on its way when another was chosen does nothing.
		if s.saved.Index < firstPerson || s.saved.Index != index {
			return nil
		}
		m := s.saved
		m.Operation = wire.OpSetJudogi
		if m.MatchFlags &^= wire.JudogiOK | wire.JudogiNOK; ok {
			m.MatchFlags |= wire.JudogiOK
		} else {
			m.MatchFlags |= wire.JudogiNOK
		}
		if sent = h.board.Send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &m}); sent {
			s.clear(Nobody)
		}
		return nil
	})
	return sent, err
}

// Again asks JudoShiai for all the matches once more, as the right button does in JudoJudogi.
func (h *Host) Again() bool { return h.board.Again() }

func (h *Host) got(e wire.EditCompetitor) {
	if e.Operation != wire.OpGet {
		return
	}
	touch, all := h.Allowed().Touch, h.board.Soon(rows)
	defer h.board.Tell()
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.screens {
		if s.asked.IsZero() || time.Since(s.asked) > patience { // deviation D-82
			continue
		}
		switch {
		case e.Index == 0: // deviation D-83
			// Most likely ours, but it can be for a scale that asked at the same time. So we go on listening.
			if s.busy, s.serial = false, s.serial+1; touch {
				s.what = Unknown
			}
		case wire.Atoi(s.id) != e.Index && s.id != e.ID:
		case soon(e.Index, s.shown, all):
			s.clear(Known)
			s.saved = e
		default:
			s.clear(NotSoon)
		}
	}
}

func soon(index int32, shown []int, all [][]info.Soon) bool {
	for mat, list := range all {
		for _, m := range list {
			if slices.Contains(shown, mat+1) && (m.Blue != nil && m.Blue.Index == index || m.White != nil && m.White.Index == index) {
				return true
			}
		}
	}
	return false
}
