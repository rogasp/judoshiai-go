// SPDX-License-Identifier: GPL-3.0-or-later
// Follows etc/js/weight.js in JudoShiai, see NOTICE.

package weigh

// deviation D-116, all of this file: changing competitors at the scale. JudoShiai has it on its web page,
// but not in JudoWeight. The messages are the same.

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"judoshiaigo/internal/wire"
)

// patience is how long an answer from JudoShiai may take.
const patience = 5 * time.Second

var (
	errClosed  = errors.New("closed")  // the function is off, or the password is missing
	errContact = errors.New("contact") // no connection, or no answer
	errNobody  = errors.New("nobody")
	errName    = errors.New("name")
	errUnsure  = errors.New("unsure") // sent, but it does not look like it
)

// wait is someone who waits for an answer.
type wait struct {
	fits func(wire.Message) bool
	came chan wire.Message
}

func (s *Station) answered(m wire.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for w := range s.waits {
		if w.fits(m) {
			delete(s.waits, w)
			w.came <- m
		}
	}
}

// question sends a message and waits for the answer. Nothing is kept in line while JudoShiai is away: the
// one at the screen has to know at once.
func (s *Station) question(m wire.Message, fits func(wire.Message) bool) (wire.Message, error) {
	if s.View().Light == Red {
		return wire.Message{}, errContact
	}
	w := &wait{fits, make(chan wire.Message, 1)}
	s.mu.Lock()
	s.waits[w] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.waits, w)
	}()
	if !s.link.Send(m) {
		return wire.Message{}, errContact
	}
	select {
	case a := <-w.came:
		return a, nil
	case <-time.After(patience):
		return wire.Message{}, errContact
	}
}

func (s *Station) get(id string) (wire.EditCompetitor, error) {
	number, _ := strconv.Atoi(leadingNumber(id))
	a, err := s.question(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Operation: wire.OpGetByID, ID: id}}, func(m wire.Message) bool {
		e := m.Edit
		return e != nil && e.Operation == wire.OpGet && (e.Index == 0 || e.ID == id || int(e.Index) == number)
	})
	if err != nil {
		return wire.EditCompetitor{}, err
	}
	if a.Edit.Index < firstIndex {
		return wire.EditCompetitor{}, errNobody
	}
	return *a.Edit, nil
}

func (s *Station) look(name string) ([]wire.Hit, error) {
	name = wire.Cut(name, wire.NameSize)
	a, err := s.question(wire.Message{Type: wire.TypeLookup, Lookup: &wire.Lookup{Name: name}}, func(m wire.Message) bool {
		return m.Lookup != nil && m.Lookup.Name == name
	})
	if err != nil {
		return nil, err
	}
	return a.Lookup.Hits, nil
}

// Unlock takes the password once for each screen.
func (s *Station) Unlock(word string) bool {
	sum := s.host.Settings().Password
	if !s.host.Word(word, sum) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key = sum
	return true
}

// Trusted tells whether there is a password and this screen has given it.
func (s *Station) Trusted() bool {
	sum := s.host.Settings().Password
	s.mu.Lock()
	defer s.mu.Unlock()
	return sum != 0 && s.key == sum
}

func (s *Station) mayChange() bool {
	now := s.host.Settings()
	return now.Edit && (now.Password == 0 || s.Trusted())
}

// Competitor is what the form shows. What is nil when it comes back is not changed.
type Competitor struct {
	Last        *string `json:"last,omitempty"`
	First       *string `json:"first,omitempty"`
	BirthYear   *int32  `json:"birthYear,omitempty"`
	Belt        *int32  `json:"belt,omitempty"`
	Club        *string `json:"club,omitempty"`
	Country     *string `json:"country,omitempty"`
	RegCategory *string `json:"regCategory,omitempty"`
	Weight      *string `json:"weight,omitempty"`
	Seeding     *int32  `json:"seeding,omitempty"`
	ClubSeeding *int32  `json:"clubSeeding,omitempty"`
	ID          *string `json:"id,omitempty"`
	CoachID     *string `json:"coachID,omitempty"`
	Gender      *int    `json:"gender,omitempty"`
	Control     *int    `json:"control,omitempty"`
	HansokuMake *bool   `json:"hansokuMake,omitempty"`
	Comment     *string `json:"comment,omitempty"`
}

// Form is someone open for changes.
type Form struct {
	Index    int32      `json:"index"`
	Category string     `json:"category"`
	BeltName string     `json:"beltName"`
	Is       Competitor `json:"is"`
}

func which(v, one, two int32) *int {
	n := 0
	switch {
	case v&one != 0:
		n = 1
	case v&two != 0:
		n = 2
	}
	return &n
}

func form(e wire.EditCompetitor) Form {
	weight, out := Text(int(e.Weight)), e.Deleted&wire.HansokuMake != 0
	return Form{Index: e.Index, Category: e.Category, BeltName: e.BeltStr, Is: Competitor{Last: &e.Last, First: &e.First, BirthYear: &e.BirthYear, Belt: &e.Belt, Club: &e.Club,
		Country: &e.Country, RegCategory: &e.RegCategory, Weight: &weight, Seeding: &e.Seeding, ClubSeeding: &e.ClubSeeding, ID: &e.ID, CoachID: &e.CoachID,
		Gender: which(e.Deleted, wire.Male, wire.Female), Control: which(e.Deleted, wire.JudogiOK, wire.JudogiNOK), HansokuMake: &out, Comment: &e.Comment}}
}

func (c Competitor) to(e *wire.EditCompetitor) {
	for _, t := range []struct {
		to   *string
		from *string
	}{{&e.Last, c.Last}, {&e.First, c.First}, {&e.Club, c.Club}, {&e.Country, c.Country}, {&e.RegCategory, c.RegCategory}, {&e.ID, c.ID}, {&e.CoachID, c.CoachID}, {&e.Comment, c.Comment}} {
		if t.from != nil {
			*t.to = strings.TrimSpace(*t.from)
		}
	}
	e.ID = strings.ReplaceAll(e.ID, `"`, "") // as in Enter
	for _, t := range []struct {
		to    *int32
		from  *int32
		limit int32
	}{{&e.BirthYear, c.BirthYear, 9999}, {&e.Belt, c.Belt, 15}, {&e.Seeding, c.Seeding, 8}, {&e.ClubSeeding, c.ClubSeeding, 9999}} {
		if t.from != nil {
			*t.to = min(max(*t.from, 0), t.limit)
		}
	}
	if c.Weight != nil {
		e.Weight = int32(min(max(Grams(*c.Weight), 0), 999999)) //nolint:gosec // it fits
	}
	set := func(to *int, one, two int32) {
		if to == nil {
			return
		}
		e.Deleted &^= one | two
		switch *to {
		case 1:
			e.Deleted |= one
		case 2:
			e.Deleted |= two
		}
	}
	set(c.Gender, wire.Male, wire.Female)
	set(c.Control, wire.JudogiOK, wire.JudogiNOK)
	if c.HansokuMake != nil {
		e.Deleted &^= wire.HansokuMake
		if *c.HansokuMake {
			e.Deleted |= wire.HansokuMake
		}
	}
}

// People finds competitors by the start of the last name.
func (s *Station) People(name string) ([]Match, error) {
	if !s.mayChange() {
		return nil, errClosed
	}
	if name = strings.TrimSpace(name); name == "" {
		return []Match{}, nil
	}
	hits, err := s.look(name)
	if err != nil {
		return nil, err
	}
	return matched(hits), nil
}

// Open fetches one for the form: by ID, or with a number from People.
func (s *Station) Open(id string, index int32) (Form, error) {
	if !s.mayChange() {
		return Form{}, errClosed
	}
	id = wire.Cut(strings.TrimSpace(strings.ReplaceAll(id, `"`, "")), 20)
	if index >= firstIndex {
		id = "+" + strconv.Itoa(int(index))
	}
	if id == "" {
		return Form{}, errNobody
	}
	e, err := s.get(id)
	if err != nil {
		return Form{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.form = e.Index
	return form(e), nil
}

// Save sends the changes, for the one in the form or for someone new. JudoShiai takes the whole
// competitor and says nothing back. So the competitor is fetched again first, and only what was changed
// here is changed: someone may have been weighed meanwhile. JudoShiai's own page starts from nothing, and
// takes away Hide name. Afterwards we look whether it was saved.
func (s *Station) Save(index int32, c Competitor) (Form, error) {
	if !s.mayChange() {
		return Form{}, errClosed
	}
	s.saving.Lock()
	defer s.saving.Unlock()
	s.mu.Lock()
	open := s.form
	s.mu.Unlock()
	if index != 0 && index != open {
		return Form{}, errNobody
	}
	// Either way JudoShiai is asked first: then we know that it is there, and a new one is never sent twice
	// because the first message was kept in line.
	e, known := wire.EditCompetitor{}, map[int32]bool{}
	if index == 0 {
		if c.Last == nil || strings.TrimSpace(*c.Last) == "" {
			return Form{}, errName
		}
		hits, err := s.look(strings.TrimSpace(*c.Last))
		if err != nil {
			return Form{}, err
		}
		for _, h := range hits {
			known[h.Index] = true
		}
	} else {
		var err error
		if e, err = s.get("+" + strconv.Itoa(int(index))); err != nil {
			return Form{}, err
		}
		if e.Index != index {
			return Form{}, errNobody
		}
	}
	c.to(&e)
	if e.Last == "" {
		return Form{}, errName
	}
	e.Operation, e.Visible = wire.OpSet, 1
	sent, err := wire.Same(e) // as JudoShiai will see it
	if err != nil {
		return Form{}, err
	}
	if s.View().Light == Red || !s.link.Send(wire.Message{Type: wire.TypeEditCompetitor, Edit: &e}) {
		return Form{}, errContact
	}
	if index == 0 {
		hits, err := s.look(sent.Last)
		if err != nil {
			return Form{}, err
		}
		for _, h := range hits {
			if !known[h.Index] {
				index = h.Index
			}
		}
		if index == 0 {
			if len(hits) == wire.Hits {
				return Form{}, nil // it is further down in the list
			}
			return Form{}, errUnsure
		}
	}
	now, err := s.get("+" + strconv.Itoa(int(index)))
	if err != nil {
		return Form{}, err
	}
	a, b := now, sent
	a.Operation, a.BeltStr, a.EstimCategory, a.Category, a.MatchFlags, a.Index = b.Operation, b.BeltStr, b.EstimCategory, b.Category, b.MatchFlags, b.Index
	if b.Index != 0 && a != b {
		return Form{}, errUnsure
	}
	return form(now), nil
}
