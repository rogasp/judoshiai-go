// SPDX-License-Identifier: GPL-3.0-or-later

// Package demo is a stand-in for JudoShiai with made-up athletes, for trying the scale without a
// competition and for the tests. It answers the way judoshiai/comm.c does.
package demo

import (
	"net"
	"regexp"
	"strconv"
	"sync"

	"judoshiaigo/internal/wire"
)

// Shiai is the made-up competition.
type Shiai struct {
	mu     sync.Mutex
	people []*wire.EditCompetitor
	conns  map[net.Conn]int32 // which program it is, 0 until it says
	Silent bool               // tests: take everything in, answer nothing
}

var classes = map[string][]int{"U11": {30, 34}, "U13F": {44}, "Senior": {73, 1000}}

// New makes the competition.
func New() *Shiai {
	s := &Shiai{conns: map[net.Conn]int32{}}
	for _, p := range []wire.EditCompetitor{
		{Index: 10, ID: "T-1", Last: "Exempelberg", First: "Adam", BeltStr: "2.kyu", Club: "Fiktivstads Budo", Country: "SWE", RegCategory: "U11-30", Weight: 30000, Deleted: 128},
		{Index: 11, ID: "T-2", Last: "Testlund", First: "Hugo", BeltStr: "3.kyu", Club: "JC Musterstadt", Country: "GER", RegCategory: "U11-30", Weight: 29630, Deleted: 128},
		{Index: 12, ID: "T-3", Last: "Låtsasholm", First: "Milo", BeltStr: "4.kyu", Club: "Judoklubben Mallen", Country: "SWE", RegCategory: "U11-30", Weight: 29260, Deleted: 128},
		{Index: 51, ID: "T-42", Last: "Demosson", First: "Hanna", BeltStr: "1.kyu", Club: "Prøveby Judoklub", Country: "DEN", RegCategory: "U13F-44", Weight: 44000, Deleted: 256},
		{Index: 90, ID: "T-81", Last: "Fiktivmäki", First: "Adam", BeltStr: "4.kyu", Club: "Mallikylän Judoseura", Country: "FIN", RegCategory: "Senior-73", Weight: 73000, Deleted: 128},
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
				s.conns[c] = m.App
			}
			if m.Edit != nil && !s.Silent {
				s.edit(*m.Edit)
			}
		})
	}
}

var ageGroup = regexp.MustCompile(`^(U\d+F?|Senior)`)

func (s *Shiai) edit(e wire.EditCompetitor) {
	var out wire.EditCompetitor
	switch e.Operation {
	case wire.OpGetByID:
		if p := s.byID(e.ID); p != nil {
			out = *p
		}
		out.Operation = wire.OpGet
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
	default:
		return
	}
	b := wire.Encode(wire.Message{Type: wire.TypeEditCompetitor, Sender: 1, Edit: &out})
	for c, app := range s.conns { // to every scale, not only to the one that asked
		if app == wire.AppWeight {
			_, _ = c.Write(b)
		}
	}
}

func (s *Shiai) byID(id string) *wire.EditCompetitor {
	number, _ := strconv.Atoi(id)
	for _, p := range s.people {
		if p.ID == id || int(p.Index) == number {
			return p
		}
	}
	return nil
}
