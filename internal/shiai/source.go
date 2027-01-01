// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"net"
	"sync"

	"judoshiaigo/internal/wire"
)

// deviation D-149, all of this file

// Source is where a change comes from: which program, and on which screen. Nobody signs in with a name in the hall,
// so it is never a person.
type Source struct {
	App  string // one of the names below. Empty: the program itself, and that is not told.
	From string // the address. Empty: this computer.
}

// The programs, as the log calls them.
const (
	AppMain    = "Main program"
	AppScale   = "Scale"
	appClock   = "Clock"
	appJudogi  = "Judogi control"
	appOther   = "Another program"
	mostScreen = 5000
)

// By gives the same competition to change on behalf of someone. Compare only what Host.Contest gives, never this.
func (c *Contest) By(s Source) *Contest { return &Contest{contest: c.contest, by: s} }

// Screens remembers on which screen something is done that reaches us over JudoShiai's protocol, where there is no room to
// say so. Our own scales, clocks and judogi control all connect from this computer.
type Screens struct {
	mu   sync.Mutex
	from map[[2]int32]string
}

// Seen tells where the sender of messages is. About is the mat of a clock or the athlete at the judogi control: they
// share a connection. It is 0 for a scale, that has its own.
func (s *Screens) Seen(sender, about int32, from string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.from == nil || len(s.from) > mostScreen {
		s.from = map[[2]int32]string{}
	}
	s.from[[2]int32{sender, about}] = from
}

// Of tells where a sender is, and whether it is one of ours.
func (s *Screens) Of(sender, about int32) (from string, ours bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	from, ours = s.from[[2]int32{sender, about}]
	return
}

// source is who sent a message: one of our screens, or a program that came with JudoShiai.
func (s *server) source(p *program, m wire.Message) Source {
	about, app, theirs := int32(0), AppScale, "JudoWeight"
	switch {
	case m.Result != nil:
		about, app, theirs = m.Result.Tatami, appClock, "JudoTimer"
	case m.Cancel != nil:
		about, app, theirs = 0, appClock, "JudoTimer"
	case m.Edit != nil && m.Edit.Operation == wire.OpSetJudogi:
		about, app, theirs = m.Edit.Index, appJudogi, "JudoJudogi"
	}
	if from, ours := s.host.Screens.Of(m.Sender, about); ours {
		return Source{app, from}
	}
	from, _, _ := net.SplitHostPort(p.conn.RemoteAddr().String())
	if ip := net.ParseIP(from); ip != nil && ip.IsLoopback() {
		from = ""
	}
	return Source{theirs, from}
}
