// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, Copyright 2006-2023 Hannu Jokinen.

// Package weigh is JudoWeight: look up an athlete by ID, take the weight, send it to JudoShiai.
package weigh

import (
	"context"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"judoshiaigo/internal/wire"
)

// late is when an answer that has not come turns the lamp yellow.
const late = 3 * time.Second

// firstIndex is JudoShiai's first real athlete. Lower numbers have other meanings.
const firstIndex = 10

// View is all a screen shows. It holds no more about the athlete than JudoWeight shows.
type View struct {
	Light   Light  `json:"light"`
	Waiting int    `json:"waiting"` // messages not sent yet
	Serial  int    `json:"serial"`  // goes up each time another athlete is shown
	Busy    bool   `json:"busy"`
	Name    string `json:"name"`
	Weight  string `json:"weight"`
	Real    string `json:"real"`
	Control int    `json:"control"` // 0 not checked, 1 OK, 2 NOK
	Scale   string `json:"scale"`
	Answer  *Seen  `json:"answer"`
	Found   *Found `json:"found"`
	Rev     int64  `json:"rev"` // of the settings
}

// Found is the answer to a search by last name.
type Found struct {
	Name string  `json:"name"` // what was searched for
	Hits []Match `json:"hits"`
	Full bool    `json:"full"` // there may be more
}

// Match is one athlete in the list.
type Match struct {
	Index    int32  `json:"index"`
	Last     string `json:"last"`
	Rest     string `json:"rest"`
	Club     string `json:"club"`
	Category string `json:"category"`
}

// Seen is the big confirmation.
type Seen struct {
	Name     string `json:"name"`
	Club     string `json:"club"`
	Weight   string `json:"weight"`
	Category string `json:"category"`
	Moved    bool   `json:"moved"` // another category than the one entered in: red
	Control  int    `json:"control"`
}

// Station is one screen where athletes are weighed. Each has its own connection, as each JudoWeight
// has: JudoShiai sends every answer to all of them.
type Station struct {
	mu      sync.Mutex
	view    View
	link    *link
	host    *Host
	savedID string
	picked  int32 // chosen in the list: no one else will do
	search  string
	saved   wire.EditCompetitor
	asked   time.Time // waiting for an athlete since
	sent    int       // weights not confirmed yet
	sentAt  time.Time
	watch   map[chan struct{}]bool
	left    time.Time
	stop    context.CancelFunc
}

func newStation(h *Host) *Station {
	ctx, stop := context.WithCancel(context.Background())
	s := &Station{host: h, stop: stop, watch: map[chan struct{}]bool{}, left: time.Now(),
		view: View{Light: Yellow, Name: "?", Scale: "---"}}
	s.link = &link{sender: rand.Int32N(1<<30) + 1, address: h.address, kick: make(chan struct{}, 1), got: s.got,
		changed: func(l Light) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.view.Light = l
			s.tell()
		}}
	go s.link.run(ctx)
	go func() { // the lamp and the queue change with time too
		t := time.NewTicker(500 * time.Millisecond)
		defer t.Stop()
		last := s.View()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if v := s.View(); v.Light != last.Light || v.Waiting != last.Waiting {
					last = v
					s.mu.Lock()
					s.tell()
					s.mu.Unlock()
				}
			}
		}
	}()
	return s
}

// View is how the screen looks now.
func (s *Station) View() View {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.view
	v.Waiting = s.link.waiting()
	v.Rev = s.host.Revision()
	overdue := func(t time.Time) bool { return !t.IsZero() && time.Since(t) > late }
	if v.Light == Green && (overdue(s.asked) || (s.sent > 0 && overdue(s.sentAt))) {
		v.Light = Yellow
	}
	return v
}

func (s *Station) tell() {
	for c := range s.watch {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// Watch gives a channel that gets a signal at every change.
func (s *Station) Watch() (<-chan struct{}, func()) {
	c := make(chan struct{}, 1)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.watch[c] = true
	return c, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.watch, c)
		s.left = time.Now()
	}
}

func (s *Station) idle(after time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.watch) == 0 && time.Since(s.left) > after && s.link.waiting() == 0
}

// Enter asks JudoShiai for the athlete with this ID.
func (s *Station) Enter(id string) {
	// JudoShiai puts the ID between quotation marks in a database question, as it is.
	id = wire.Cut(strings.TrimSpace(strings.ReplaceAll(id, `"`, "")), 20)
	if id == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ask(id, 0)
}

// Pick asks for an athlete from the list. JudoShiai can only be asked by ID, and tries the number
// after that. The plus sign keeps an athlete whose ID happens to be the same number out of the way.
func (s *Station) Pick(index int32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if index < firstIndex || !s.host.Settings().Search {
		return false
	}
	s.ask("+"+strconv.Itoa(int(index)), index)
	return true
}

// Search asks for athletes by the start of the last name.
func (s *Station) Search(name string) bool {
	name = wire.Cut(strings.TrimSpace(name), wire.NameSize)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.host.Settings().Search || utf8.RuneCountInString(name) < 2 || s.view.Light != Green {
		return false // an old search must not wait in line
	}
	s.search = name
	return s.link.send(wire.Message{Type: wire.TypeLookup, Lookup: &wire.Lookup{Name: name}})
}

func (s *Station) found(l wire.Lookup) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.search == "" || l.Name != s.search { // another scale's, or an older one
		return
	}
	s.search = ""
	f := &Found{Name: l.Name, Hits: []Match{}, Full: len(l.Hits) == wire.Hits}
	for _, h := range l.Hits {
		m := Match{Index: h.Index}
		part := strings.SplitN(h.Full, ", ", 3)
		m.Last = part[0]
		if len(part) > 1 {
			m.Rest = part[1]
		}
		if len(part) > 2 {
			m.Club = part[2]
			if i := strings.LastIndex(m.Club, ", "); i >= 0 && !h.Cut {
				m.Club, m.Category = m.Club[:i], m.Club[i+2:]
			}
		}
		f.Hits = append(f.Hits, m)
	}
	s.view.Found = f
	s.tell()
}

func (s *Station) ask(id string, picked int32) {
	// JudoWeight keeps the previous athlete here until the answer comes. A quick OK would then give
	// that person the weight 0, so we forget them at once.
	s.saved = wire.EditCompetitor{}
	s.savedID, s.picked, s.asked = id, picked, time.Now()
	s.search, s.view.Found = "", nil
	s.view.Name, s.view.Weight, s.view.Real, s.view.Control, s.view.Busy = "?", "?", Text(s.host.Correct(0)), 0, true
	s.view.Serial++
	s.link.send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Operation: wire.OpGetByID, ID: id}})
	s.tell()
}

// OK sends the weight. False when there is no athlete to give it to.
func (s *Station) OK(weight string, control int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saved.Index < firstIndex || s.host.Settings().NoManual && weight != s.view.Weight && weight != s.view.Scale {
		return false
	}
	m := s.saved
	m.Operation = wire.OpSetWeight
	m.Weight = int32(s.host.Correct(Grams(weight)))
	m.Deleted &^= wire.JudogiOK | wire.JudogiNOK
	switch control {
	case 1:
		m.Deleted |= wire.JudogiOK
	case 2:
		m.Deleted |= wire.JudogiNOK
	}
	if !s.link.send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &m}) {
		return false
	}
	s.host.Log(m)
	s.saved = wire.EditCompetitor{}
	s.sent++
	s.sentAt = time.Now()
	s.view.Name, s.view.Weight, s.view.Real, s.view.Control, s.view.Busy = "?", "?", "?", 0, true
	s.view.Serial++
	s.tell()
	return true
}

func (s *Station) got(m wire.Message) {
	if m.Lookup != nil {
		s.found(*m.Lookup)
		return
	}
	e := m.Edit
	if e == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	number, _ := strconv.Atoi(leadingNumber(s.savedID))
	ours := s.savedID != "" && (int32(number) == e.Index || s.savedID == e.ID) && (s.picked == 0 || s.picked == e.Index)
	if e.Operation == wire.OpConfirm {
		if s.sent == 0 {
			return
		}
		s.sent, s.sentAt = s.sent-1, time.Now()
		if ours {
			s.view.Busy = !s.asked.IsZero()
			s.view.Answer = &Seen{Name: e.First + " " + e.Last, Club: e.Club + "/" + e.Country, Weight: Text(int(e.Weight)),
				Category: e.EstimCategory, Control: control(e.Deleted),
				Moved: e.RegCategory != "" && e.EstimCategory != "" && e.RegCategory != e.EstimCategory}
		}
		s.tell()
		return
	}
	// JudoWeight also takes answers to questions other scales asked. That could wipe what is being
	// typed here, so an answer counts only while we wait for one.
	if s.asked.IsZero() || e.Operation != wire.OpGet {
		return
	}
	if !ours {
		if e.Index == 0 { // a number that does not exist: JudoWeight goes on showing "?"
			s.asked, s.view.Busy = time.Time{}, false
			s.tell()
		}
		return
	}
	s.asked = time.Time{}
	s.saved = *e
	s.view.Answer = nil
	s.view.Busy = false
	s.view.Name = e.Last + " " + e.First + ", " + e.Country + "/" + e.Club + " (" + e.BeltStr + "): " + e.RegCategory
	s.view.Weight = Text(int(e.Weight))
	s.view.Real = Text(s.host.Correct(int(e.Weight)))
	s.view.Control = control(e.Deleted)
	s.view.Serial++
	s.tell()
}

// SetScale shows what the physical scale says.
func (s *Station) SetScale(grams int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.view.Scale = Text(grams)
	s.tell()
}

func control(deleted int32) int {
	switch {
	case deleted&wire.JudogiOK != 0:
		return 1
	case deleted&wire.JudogiNOK != 0:
		return 2
	}
	return 0
}

// leadingNumber is what C's atoi would read.
func leadingNumber(s string) string {
	n := 0
	if n < len(s) && (s[n] == '-' || s[n] == '+') {
		n++
	}
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return s[:n]
}

func logLine(m wire.EditCompetitor) string {
	return m.Last + " " + m.First + ", " + m.Country + "/" + m.Club + ": " + m.RegCategory + ": " +
		Text(int(m.Weight)) + " " + [...]string{"", "OK", "NOK"}[control(m.Deleted)] + " [" + strconv.Itoa(int(m.Index)) + "]"
}

func logError(what string, err error) {
	if err != nil {
		log.Printf("%s: %v", what, err)
	}
}
