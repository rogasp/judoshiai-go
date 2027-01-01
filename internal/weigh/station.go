// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, see NOTICE.

// Package weigh is JudoWeight: look up an athlete by ID, take the weight, send it to JudoShiai.
package weigh

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"judoshiaigo/internal/link"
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
	Reading int    `json:"reading"` // goes up with each weight from the scale
	Cable   string `json:"cable"`   // how the scale is, empty when it is not in use here
	Device  string `json:"device"`
	Answer  *Seen  `json:"answer"`
	Found   *Found `json:"found"`
	Ask     any    `json:"ask"` // the category is wrong: what to choose from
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
	Label    Label  `json:"label"`
}

// Label is what a template for the label can have that is not above.
type Label struct {
	First   string `json:"first"`
	Last    string `json:"last"`
	Club    string `json:"club"`
	Country string `json:"country"`
}

// Station is one screen where athletes are weighed. Each has its own connection, as each JudoWeight
// has: JudoShiai sends every answer to all of them.
type Station struct {
	mu      sync.Mutex
	view    View
	link    *link.Link
	host    *Host
	savedID string
	picked  int32 // chosen in the list: no one else will do
	search  string
	saved   wire.EditCompetitor
	asked   time.Time // waiting for an athlete since
	sent    int       // weights not confirmed yet
	sentAt  time.Time
	weighed int32 // the one the big confirmation is about
	watch   map[chan struct{}]bool
	left    time.Time
	stop    context.CancelFunc

	cable  *Cable
	shown  map[string]bool // what the scale has said since this athlete came
	key    uint32          // the password given on this screen
	waits  map[*wait]bool
	form   int32 // who is open in the form for changes
	saving sync.Mutex
}

func newStation(h *Host) *Station {
	ctx, stop := context.WithCancel(context.Background())
	s := &Station{host: h, stop: stop, watch: map[chan struct{}]bool{}, left: time.Now(),
		view: View{Light: Yellow, Name: "?"}, shown: map[string]bool{}, waits: map[*wait]bool{}}
	s.cable = newCable(s.SetScale)
	scale, _ := s.cable.Watch()
	s.link = link.New(rand.Int32N(1<<30)+1, wire.AppWeight, h.address, s.got,
		func(l Light) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.view.Light = l
			s.tell()
		})
	go s.link.Run(ctx)
	go func() { // the lamp and the queue change with time too
		t := time.NewTicker(500 * time.Millisecond)
		defer t.Stop()
		last := s.View()
		for {
			select {
			case <-ctx.Done():
				return
			case <-scale:
				s.mu.Lock()
				s.tell()
				s.mu.Unlock()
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
	v.Waiting = s.link.Waiting()
	v.Rev = s.host.Revision()
	c := s.cable.View()
	v.Scale, v.Reading, v.Cable, v.Device = c.Weight, c.Reading, c.State, c.Device
	// deviation D-02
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
	return len(s.watch) == 0 && time.Since(s.left) > after && s.link.Waiting() == 0
}

// Enter asks JudoShiai for the athlete with this ID.
func (s *Station) Enter(id string) {
	// JudoShiai puts the ID between quotation marks in a database question, as it is. (deviation D-07)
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

// Search asks for athletes by the start of the last name. (deviation D-08)
func (s *Station) Search(name string) bool {
	name = wire.Cut(strings.TrimSpace(name), wire.NameSize)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.host.Settings().Search || utf8.RuneCountInString(name) < 2 || s.view.Light != Green {
		return false // an old search must not wait in line
	}
	s.search = name
	return s.link.Send(wire.Message{Type: wire.TypeLookup, Lookup: &wire.Lookup{Name: name}})
}

func (s *Station) found(l wire.Lookup) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.search == "" || l.Name != s.search { // another scale's, or an older one
		return
	}
	s.search = ""
	f := &Found{Name: l.Name, Hits: matched(l.Hits), Full: len(l.Hits) == wire.Hits}
	s.view.Found = f
	s.tell()
}

func matched(hits []wire.Hit) []Match {
	all := []Match{}
	for _, h := range hits {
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
		all = append(all, m)
	}
	return all
}

func (s *Station) ask(id string, picked int32) {
	// JudoWeight keeps the previous athlete here until the answer comes. A quick OK would then give
	// that person the weight 0, so we forget them at once. (deviation D-05)
	s.saved = wire.EditCompetitor{}
	s.savedID, s.picked, s.asked = id, picked, time.Now()
	s.search, s.view.Found, s.view.Ask = "", nil, nil
	s.view.Name, s.view.Weight, s.view.Real, s.view.Control, s.view.Busy = "?", "?", Text(s.host.Correct(0)), 0, true
	s.view.Serial++
	s.shown = map[string]bool{s.cable.View().Weight: true}
	s.link.Send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Operation: wire.OpGetByID, ID: id}})
	s.tell()
}

// OK sends the weight. False when there is no athlete to give it to.
func (s *Station) OK(weight string, control int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saved.Index < firstIndex || s.host.Settings().NoManual && weight != s.view.Weight && !s.shown[weight] {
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
	if !s.link.Send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &m}) {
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
	s.answered(m)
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
				Label: Label{e.First, e.Last, e.Club, e.Country},
				Moved: e.RegCategory != "" && e.EstimCategory != "" && e.RegCategory != e.EstimCategory}
			s.weighed = e.Index
			s.view.Ask = s.placed()
		}
		s.tell()
		return
	}
	// JudoWeight also takes answers to questions other scales asked. That could wipe what is being
	// typed here, so an answer counts only while we wait for one. (deviation D-06)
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

// placed corrects the confirmation when the main program is this one and knows more (deviation D-09).
func (s *Station) placed() any {
	if s.host.Own() == "" {
		return nil
	}
	in, red, ask, ok := s.host.Placed(s.weighed)
	if ok {
		a := *s.view.Answer // a page may be reading the old one
		a.Category, a.Moved = in, red
		s.view.Answer = &a
	}
	return ask
}

// Decide answers the question on this screen. A screen decides only about the one it has just weighed,
// and once: the page says what was chosen, never for whom.
func (s *Station) Decide(to string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.view.Ask == nil || s.host.Own() == "" {
		return errors.New("nothing to decide")
	}
	if err := s.host.Decide(s.view.Ask, to); err != nil {
		s.view.Ask = s.placed() // what is true now
		s.tell()
		return err
	}
	s.placed()
	s.view.Ask = nil
	s.tell()
	return nil
}

// SetScale remembers what the scale says. It may have changed when OK is pressed, and with No manual edit
// any weight it has said for this athlete is right.
func (s *Station) SetScale(weight string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.shown) < 1000 {
		s.shown[weight] = true
	}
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
