// SPDX-License-Identifier: GPL-3.0-or-later
// Follows comm.c and search.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"judoshiaigo/internal/wire"
)

const (
	mostPrograms = 32 // as JudoShiai
	mostWaiting  = 64 // messages, for one that does not read
	writeLimit   = 5 * time.Second
	remindEvery  = 4 * time.Second
)

// server is what the scales, boards and clocks talk to: ours, and those that come with JudoShiai.
type server struct {
	host     *Host
	listener net.Listener
	sender   int32

	mu     sync.Mutex
	closed bool
	done   chan struct{}
	conns  map[*program]bool
}

type program struct {
	conn net.Conn
	out  chan []byte
	app  int32 // which one it is, 0 until it says
}

func newServer(h *Host, l net.Listener) *server {
	return &server{host: h, listener: l, sender: rand.Int32() | 1, done: make(chan struct{}), conns: map[*program]bool{}}
}

func (s *server) address() string {
	_, port, _ := net.SplitHostPort(s.listener.Addr().String())
	return net.JoinHostPort("127.0.0.1", port)
}

func (s *server) serve() {
	for {
		c, err := s.listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		p := &program{conn: c, out: make(chan []byte, mostWaiting)}
		s.mu.Lock()
		if s.closed || len(s.conns) >= mostPrograms {
			s.mu.Unlock()
			c.Close()
			continue
		}
		s.conns[p] = true
		s.mu.Unlock()
		go s.talk(p)
	}
}

func (s *server) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		close(s.done)
	}
	s.closed = true
	s.listener.Close()
	for p := range s.conns {
		p.conn.Close()
	}
}

func (s *server) talk(p *program) {
	gone := make(chan struct{})
	defer func() {
		close(gone)
		p.conn.Close()
		s.mu.Lock()
		delete(s.conns, p)
		s.mu.Unlock()
	}()
	go func() {
		for {
			select {
			case <-gone:
				return
			case b := <-p.out:
				_ = p.conn.SetWriteDeadline(time.Now().Add(writeLimit))
				if _, err := p.conn.Write(b); err != nil {
					p.conn.Close()
					return
				}
			}
		}
	}()
	var d wire.Decoder
	buf := make([]byte, 4096)
	for {
		n, err := p.conn.Read(buf)
		d.Feed(buf[:n], func(m wire.Message, err error) {
			if c := s.host.Contest(); err == nil && c != nil {
				s.got(p, c, m)
			}
		})
		if err != nil {
			return
		}
	}
}

func (s *server) send(b []byte, to func(*program) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for p := range s.conns {
		if !to(p) {
			continue
		}
		select {
		case p.out <- b:
		default:
			p.conn.Close() // it has stopped reading: it can come back
		}
	}
}

// tell sends what a program of that kind listens for. One that has not said what it is hears it all.
func (s *server) tell(m wire.Message) {
	m.Sender = s.sender
	to := int32(wire.AppInfo)
	if m.Type == wire.TypeNextMatch || m.Type == wire.TypeAck {
		to = wire.AppTimer
	}
	s.send(wire.Encode(m), func(p *program) bool {
		return p.app == to || p.app == 0 || to == wire.AppInfo && p.app == wire.AppJudogi
	})
}

// remind tells the clocks what is next every four seconds, as JudoShiai does.
func (s *server) remind() {
	t := time.NewTicker(remindEvery)
	defer t.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
			if c := s.host.Contest(); c != nil {
				c.again()
			}
		}
	}
}

// Every scale hears the answers, not only the one that asked: it knows its own.
func scales(p *program) bool { return p.app == wire.AppWeight }

// JudoShiai tells those who check the judogi about athletes too.
func scalesAndJudogi(p *program) bool { return p.app == wire.AppWeight || p.app == wire.AppJudogi }

// settings are what JudoShiai tells the others about its own: only what the mats are called.
func (s *server) settings(to func(*program) bool) {
	m := wire.Message{Type: wire.TypeSettings, Sender: s.sender}
	if w := s.host.writing.Load(); w != nil {
		m.Alpha = w.Letters
	}
	if to == nil {
		s.tell(m)
		return
	}
	s.send(wire.Encode(m), to)
}

func (s *server) got(p *program, c *Contest, m wire.Message) {
	only := func(o *program) bool { return o == p }
	c = c.By(s.source(p, m))
	switch {
	case m.Type == wire.TypeDummy:
		s.mu.Lock()
		p.app = m.App
		s.mu.Unlock()
	case m.Type == wire.TypeSettingsReq:
		s.settings(only)
	case m.Type == wire.TypeNameReq && m.Name != nil:
		if n := c.nameOf(m.Name.Index); n != nil {
			s.send(wire.Encode(wire.Message{Type: wire.TypeNameInfo, Sender: s.sender, Name: n}), only)
		}
	case m.Type == wire.TypeAllReq:
		c.all()
	case m.Result != nil:
		s.tell(wire.Message{Type: wire.TypeAck, Mat: m.Result.Tatami})
		if err := c.Result(ended(*m.Result)); err != nil {
			s.host.sayOf(logError, m.Result.Tatami, fmt.Sprintf("Result not saved|%d:%d: %v", m.Result.Category, m.Result.Number, err))
		}
	case m.Cancel != nil:
		if err := c.NoRest(m.Cancel.Category, m.Cancel.Number, m.Cancel.Blue != 0, m.Cancel.White != 0); err != nil {
			s.host.say(logError, err.Error())
		}
	case m.Lookup != nil:
		s.send(wire.EncodeAnswer(s.sender, wire.Lookup{Name: m.Lookup.Name, Hits: c.lookup(m.Lookup.Name)}), scales)
	case m.Edit != nil && m.Edit.Operation == wire.OpGetByID:
		out := c.byID(m.Edit.ID)
		out.Operation = wire.OpGet
		s.send(wire.Encode(wire.Message{Type: wire.TypeEditCompetitor, Sender: s.sender, Edit: &out}), scalesAndJudogi)
	case m.Edit != nil && m.Edit.Operation == wire.OpSet: // no answer, as in JudoShiai
		if err := c.set(*m.Edit); err != nil {
			s.host.say(logError, fmt.Sprintf("Not saved|%s %s: %v", m.Edit.First, m.Edit.Last, err))
		}
	case m.Edit != nil && m.Edit.Operation == wire.OpSetWeight:
		out, err := c.weighed(m.Edit.Index, m.Edit.Weight, m.Edit.Deleted)
		if err != nil { // no answer: the scale shows that it is still waiting
			s.host.say(logError, fmt.Sprintf("Weight not saved|%d: %v", m.Edit.Index, err))
			return
		}
		out.Operation = wire.OpConfirm
		s.send(wire.Encode(wire.Message{Type: wire.TypeEditCompetitor, Sender: s.sender, Edit: &out}), scalesAndJudogi)
	case m.Edit != nil && m.Edit.Operation == wire.OpSetJudogi: // no answer: the matches are told again
		if err := c.SetJudogi(m.Edit.Index, m.Edit.MatchFlags); err != nil {
			s.host.say(logError, fmt.Sprintf("Judogi control not saved|%d: %v", m.Edit.Index, err))
		}
	}
}

func ended(r wire.Result) Ended {
	return Ended{Category: r.Category, Number: r.Number, Seconds: r.Seconds, BlueScore: r.BlueScore, WhiteScore: r.WhiteScore,
		BlueVote: r.BlueVote != 0, WhiteVote: r.WhiteVote != 0, BlueHansoku: r.BlueHansoku != 0, WhiteHansoku: r.WhiteHansoku != 0, Legend: r.Legend}
}

/* what they ask for */

func (c *Contest) edit(p Person) wire.EditCompetitor {
	e := wire.EditCompetitor{Index: p.Index, Last: p.Last, First: p.First, BirthYear: p.BirthYear, Club: p.Club, RegCategory: p.RegCategory,
		Belt: p.Belt, Weight: p.Weight, Visible: p.Visible, Category: p.Category, Deleted: p.Deleted, Country: p.Country, ID: p.ID,
		Seeding: p.Seeding, ClubSeeding: p.ClubSeeding, Comment: p.Comment, CoachID: p.CoachID,
		MatchFlags: c.judogi(p.Index)}
	if g := c.grades(); p.Belt >= 0 && int(p.Belt) < len(g) {
		e.BeltStr = g[p.Belt]
	}
	return e
}

// number reads the digits a text starts with, as C does: a plus sign may stand before them, and our own scale
// sends one to ask for a number and not for an ID.
func number(s string) int32 {
	s = strings.TrimPrefix(s, "+")
	if i := strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
		s = s[:i]
	}
	n, _ := strconv.ParseInt(s, 10, 32)
	return int32(n) //nolint:gosec // read as 32 bits
}

// byID finds an athlete by ID, or else by number. A coach ID finds nobody, as in JudoShiai: there it is for
// the list of a coach's athletes.
func (c *Contest) byID(id string) wire.EditCompetitor {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.fresh() // what is known already is better than nothing
	if id = strings.TrimSpace(id); id == "" {
		return wire.EditCompetitor{}
	}
	for _, p := range c.data.People {
		if p.ID == id && here(p) && p.Visible != 0 {
			return c.edit(p)
		}
	}
	if p := c.person(number(id)); p != nil {
		return c.edit(*p)
	}
	return wire.EditCompetitor{}
}

const checked = ControlOK | ControlNOK

// weighed saves what a scale says. Of the bits only the control is taken: the scale may
// have fetched the athlete before someone changed the others here. (deviation D-30)
func (c *Contest) weighed(index, grams, control int32) (wire.EditCompetitor, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return wire.EditCompetitor{}, err
	}
	old := c.person(index)
	if old == nil {
		return wire.EditCompetitor{}, Problem{"The competitor is no longer there", ""}
	}
	if grams < 0 || grams > 999999 {
		return wire.EditCompetitor{}, Problem{"The weight is not right", ""}
	}
	p := *old
	p.Weight, p.Deleted = grams, p.Deleted&^checked|control&checked
	if p != *old {
		if err := c.save(Change{Update: []Person{p}}); err != nil {
			return wire.EditCompetitor{}, err
		}
	}
	c.copy()
	e := c.edit(p)
	if p.RegCategory != "" {
		e.EstimCategory = c.rules.correct(0, p.Weight, 0, p.RegCategory, false)
	} else {
		gender := int32(male)
		if p.Deleted&Female != 0 {
			gender = female
		}
		e.EstimCategory = c.rules.correct(c.year()-p.BirthYear, p.Weight, gender, "", true)
	}
	return e, nil
}

// set takes a whole competitor from a screen at the scale, a new one when there is no number.
//
// deviation D-117: JudoShiai puts all of it in the file as it came. Here the category and Hide name stay as
// they are, texts that were only cut to fit in the message too, and one who has been removed meanwhile does
// not come back.
func (c *Contest) set(e wire.EditCompetitor) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	p := Person{Visible: 1, Category: Unplaced}
	old := c.person(e.Index)
	if old != nil {
		p = *old
	} else if e.Index != 0 {
		return Problem{"The competitor is no longer there", ""}
	}
	if noName(e.Last) {
		return Problem{"Last name is missing", ""}
	}
	if e.Weight < 0 || e.Weight > 999999 {
		return Problem{"The weight is not right", ""}
	}
	was := c.edit(p)
	var sent wire.EditCompetitor
	if old != nil {
		var err error
		if sent, err = wire.Same(was); err != nil {
			return err
		}
	}
	for _, t := range []struct {
		to        *string
		now, then string
	}{{&p.Last, e.Last, sent.Last}, {&p.First, e.First, sent.First}, {&p.Club, e.Club, sent.Club}, {&p.RegCategory, e.RegCategory, sent.RegCategory}, {&p.Country, e.Country, sent.Country},
		{&p.ID, e.ID, sent.ID}, {&p.CoachID, e.CoachID, sent.CoachID}, {&p.Comment, e.Comment, sent.Comment}} {
		if t.now != t.then {
			*t.to = clean(t.now, 100)
		}
	}
	p.BirthYear, p.Belt, p.Weight = min(max(e.BirthYear, 0), 9999), min(max(e.Belt, 0), 63), e.Weight
	p.Seeding, p.ClubSeeding = min(max(e.Seeding, 0), 8), min(max(e.ClubSeeding, 0), 9999)
	const fromThere = Male | Female | checked | HansokuMake
	p.Deleted = p.Deleted&^fromThere | e.Deleted&fromThere
	if e.Deleted&Deleted != 0 {
		if old == nil {
			return nil
		}
		if err := c.remove(&p); err != nil {
			return err
		}
	}
	if old == nil {
		var err error
		if p.Index, err = c.free(); err != nil {
			return err
		}
		if err := c.save(Change{Add: []Person{p}}); err != nil {
			return err
		}
		c.copy()
		return nil
	}
	if p == *old {
		return nil
	}
	if err := c.save(Change{Update: []Person{p}}); err != nil {
		return err
	}
	c.copy()
	c.tellName(p.Index)
	return c.follow(p.Category)
}

// lookup finds athletes whose last name starts like this, in the order of the list.
func (c *Contest) lookup(name string) (hits []wire.Hit) {
	name = strings.ToLower(name)
	l := c.List()
	order := map[string]int{}
	for i, k := range l.Categories {
		order[k.Name] = i
	}
	slices.SortStableFunc(l.People, func(a, b ManyRow) int {
		return cmp.Or(order[a.Category]-order[b.Category], strings.Compare(strings.ToLower(a.Last), strings.ToLower(b.Last)))
	})
	for _, p := range l.People {
		if len(hits) == wire.Hits {
			break
		}
		if strings.HasPrefix(strings.ToLower(p.Last), name) {
			from := p.Club
			if p.Country != "" {
				from += "/" + p.Country
			}
			hits = append(hits, wire.Hit{Index: p.Index, Full: p.Last + ", " + p.First + ", " + from + ", " + p.Category})
		}
	}
	return hits
}

// nameOf an athlete or a category.
func (c *Contest) nameOf(index int32) *wire.Name {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.person(index); p != nil {
		return &wire.Name{Index: index, Last: p.Last, First: p.First, Club: c.writing.Load().club(p, inSheets)}
	}
	if n := index >> classShift; n > 0 { // a weight class of a category with teams
		class, name := "", c.book().name(index)
		if list := c.book().classes(name); int(n) <= len(list) {
			class = list[n-1]
		}
		if name == "" {
			return nil
		}
		return &wire.Name{Index: index, Last: name + " (" + class + ")"}
	}
	for _, k := range c.data.Categories {
		if k.Index == index {
			return &wire.Name{Index: index, Last: k.Name}
		}
	}
	return nil
}
