// SPDX-License-Identifier: GPL-3.0-or-later

// Package demo is a stand-in for JudoShiai with made-up athletes, for trying the scale without a
// competition and for the tests. It answers the way judoshiai/comm.c does.
package demo

import (
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"judoshiaigo/internal/wire"
)

// Shiai is the made-up competition.
type Shiai struct {
	mu     sync.Mutex
	people []*wire.EditCompetitor
	conns  map[net.Conn]int32 // which program it is, 0 until it says
	queue  *queue
	judogi map[judogi]int32 // OK or NOK for one athlete in one match
	Silent bool             // tests: take everything in, answer nothing

	Timed   func(mat int) bool // a timer runs the matches of this mat, so Play leaves it alone
	Results []wire.Result      // from the timers
}

var classes = map[string][]int{"U11": {30, 34}, "U13F": {44}, "Senior": {73, 1000}, "SeniorF": {63}}

// New makes the competition.
func New() *Shiai {
	s := &Shiai{conns: map[net.Conn]int32{}, queue: newQueue(), judogi: map[judogi]int32{}}
	for _, p := range []wire.EditCompetitor{
		{Index: 10, ID: "T-1", Last: "Exempelberg", First: "Adam", BeltStr: "2.kyu", Club: "Fiktivstads Budo", Country: "SWE", RegCategory: "U11-30", Weight: 30000, Deleted: 128},
		{Index: 11, ID: "T-2", Last: "Testlund", First: "Hugo", BeltStr: "3.kyu", Club: "JC Musterstadt", Country: "GER", RegCategory: "U11-30", Weight: 29630, Deleted: 128},
		{Index: 12, ID: "T-3", Last: "Låtsasholm", First: "Milo", BeltStr: "4.kyu", Club: "Judoklubben Mallen", Country: "SWE", RegCategory: "U11-30", Weight: 29260, Deleted: 128},
		{Index: 51, ID: "T-42", Last: "Demosson", First: "Hanna", BeltStr: "1.kyu", Club: "Prøveby Judoklub", Country: "DEN", RegCategory: "U13F-44", Weight: 44000, Deleted: 256},
		{Index: 90, ID: "T-81", Last: "Fiktivmäki", First: "Adam", BeltStr: "4.kyu", Club: "Mallikylän Judoseura", Country: "FIN", RegCategory: "Senior-73", Weight: 73000, Deleted: 128},
		{Index: 14, ID: "T-5", Last: "Mallström", First: "Björn", BeltStr: "6.kyu", Club: "Dojo Påhittet", Country: "SWE", RegCategory: "U11-30", Weight: 28520, Deleted: 128},
		{Index: 50, ID: "T-41", Last: "Malldahl", First: "Milo", BeltStr: "3.kyu", Club: "Dojo Påhittet", Country: "SWE", RegCategory: "U11-34", Weight: 33100, Deleted: 128},
		{Index: 104, ID: "T-95", Last: "Mallström", First: "Nora", BeltStr: "6.kyu", Club: "Eksempel Judoklubb", Country: "NOR", RegCategory: "SeniorF-63", Weight: 63000, Deleted: 256},
	} {
		p.Visible, p.Category = 1, p.RegCategory
		s.people = append(s.people, &p)
	}
	return s
}

// Person gives a copy of one athlete.
func (s *Shiai) Person(index int32) wire.EditCompetitor {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.people {
		if p.Index == index {
			return *p
		}
	}
	return wire.EditCompetitor{}
}

// Serve answers until the listener is closed.
func (s *Shiai) Serve(l net.Listener) {
	again := time.NewTicker(4 * time.Second)
	defer again.Stop()
	go func() {
		for range again.C { // JudoShiai says it over and over
			s.mu.Lock()
			if !s.Silent {
				s.toTimers()
			}
			s.mu.Unlock()
		}
	}()
	for {
		c, err := l.Accept()
		if err != nil {
			s.Drop()
			return
		}
		s.mu.Lock()
		s.conns[c] = 0
		s.mu.Unlock()
		go s.talk(c)
	}
}

// Drop hangs up on everyone.
func (s *Shiai) Drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.Close()
	}
}

func (s *Shiai) talk(c net.Conn) {
	defer func() {
		s.mu.Lock()
		delete(s.conns, c)
		s.mu.Unlock()
		c.Close()
	}()
	var d wire.Decoder
	buf := make([]byte, 4096)
	for {
		n, err := c.Read(buf)
		if err != nil {
			return
		}
		d.Feed(buf[:n], func(m wire.Message, err error) {
			if err != nil {
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			if m.Type == wire.TypeDummy {
				if s.conns[c] != m.App && m.App == wire.AppTimer && !s.Silent {
					defer s.toTimers()
				}
				s.conns[c] = m.App
			}
			if m.Result != nil && !s.Silent {
				s.result(*m.Result)
			}
			s.board(m)
			if m.Edit != nil && !s.Silent {
				s.edit(*m.Edit)
			}
			if m.Lookup != nil && !s.Silent {
				s.lookup(m.Lookup.Name)
			}
		})
	}
}

var ageGroup = regexp.MustCompile(`^(U\d+F?|SeniorF?)`)

func (s *Shiai) edit(e wire.EditCompetitor) {
	var out wire.EditCompetitor
	switch e.Operation {
	case wire.OpGetByID:
		if p := s.byID(e.ID); p != nil {
			out = *p
		}
		out.Operation, out.MatchFlags = wire.OpGet, s.judogiOf(out.Index)
	case wire.OpSet:
		e.Operation = 0
		for i, p := range s.people {
			if p.Index == e.Index {
				s.people[i] = &e
				return
			}
		}
		if e.Index == 0 && len(s.people) < 500 {
			e.Index = s.people[len(s.people)-1].Index + 1
			s.people = append(s.people, &e)
		}
		return
	case wire.OpSetWeight:
		for _, p := range s.people {
			if p.Index == e.Index {
				p.Weight, p.Deleted = e.Weight, e.Deleted
				out = *p
			}
		}
		if out.Index == 0 {
			return
		}
		out.Operation = wire.OpConfirm
		age := ageGroup.FindString(out.RegCategory)
		for _, kg := range classes[age] {
			if int(out.Weight) <= kg*1000 {
				if out.EstimCategory = age + "-" + strconv.Itoa(kg); kg == 1000 {
					out.EstimCategory = age + "+90"
				}
				break
			}
		}
	case wire.OpSetJudogi:
		s.setJudogi(e.Index, e.MatchFlags)
		return
	default:
		return
	}
	m := wire.Message{Type: wire.TypeEditCompetitor, Sender: 1, Edit: &out}
	s.to(wire.AppJudogi, m)
	s.toScales(wire.Encode(m))
}

func (s *Shiai) toScales(b []byte) {
	for c, app := range s.conns { // to every scale, not only to the one that asked
		if app == wire.AppWeight {
			_, _ = c.Write(b)
		}
	}
}

func (s *Shiai) lookup(name string) {
	var hits []wire.Hit
	for _, p := range s.people {
		if strings.HasPrefix(strings.ToLower(p.Last), strings.ToLower(name)) && len(hits) < wire.Hits {
			hits = append(hits, wire.Hit{Index: p.Index, Full: p.Last + ", " + p.First + ", " + p.Club + "/" + p.Country + ", " + p.Category})
		}
	}
	s.toScales(wire.EncodeAnswer(1, wire.Lookup{Name: name, Hits: hits}))
}

func (s *Shiai) byID(id string) *wire.EditCompetitor {
	number, _ := strconv.Atoi(id)
	for _, p := range s.people {
		if p.ID == id || int(p.Index) == number {
			return p
		}
	}
	// The athletes of the matches have the IDs from T-100 on.
	if s, ok := strings.CutPrefix(id, "T-"); ok && number == 0 {
		if number, _ = strconv.Atoi(s); number >= 100 {
			number += firstPerson - 100
		}
	}
	if n, ok := s.queue.names[int32(number)]; ok && number < firstName { //nolint:gosec // a few
		return &wire.EditCompetitor{Index: n.Index, ID: matchID(n.Index), Last: n.Last, First: n.First, Club: n.Club,
			Country: s.queue.countries[n.Index], Visible: 1, BeltStr: "3.kyu"}
	}
	return nil
}
