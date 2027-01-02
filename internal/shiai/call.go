// SPDX-License-Identifier: GPL-3.0-or-later
// Follows matches.c and comm.c in JudoShiai, see NOTICE.

package shiai

import (
	"judoshiaigo/internal/wire"
)

const (
	noMatch     = 1000    // the number when there is no match
	timesCount  = 1 << 20 // the times of a next match are to be used
	infoMatches = 10
)

// call is what the clock of a mat was told last. The rest is kept as the time when it ends.
type call struct {
	wire.NextMatch
	until int64
}

func (c call) message(now int64) wire.Message {
	c.RestTime = int32(max(c.until-now, 0)) //nolint:gosec // a few minutes
	return wire.Message{Type: wire.TypeNextMatch, Next: &c.NextMatch}
}

// tellMat tells the clock of a mat what its next match is, and the boards what comes after it. With the lock held.
func (c *Contest) tellMat(mat int32, boards bool) {
	b := c.book()
	if mat < 1 || mat > mostMats || b.foreign(mat) {
		return
	}
	n := c.next(mat)
	c.calls[mat] = n
	c.tell(n.message(c.now().Unix()))
	if boards {
		c.tellBoards(mat)
	}
}

func (b book) four(index int32) (string, bool) {
	p := b.athlete(index)
	if p == nil {
		return "", false
	}
	return p.Last + "\t" + p.First + "\t" + p.Country + "\t" + p.Club, true
}

func (b book) controlled(index int32) bool {
	p := b.athlete(index)
	return p != nil && p.Deleted&ControlOK != 0
}

func (c *Contest) next(mat int32) call {
	b, q := c.book(), c.order[mat]
	n := call{NextMatch: wire.NextMatch{Tatami: mat, Number: noMatch}}
	if len(q) == 0 {
		return n
	}
	m := q[0]
	n.Category, n.Number, n.Flags, n.Round, n.Cat1 = m.part(), m.number, m.deleted, m.round, b.name(m.category)
	if k := b.cat(m.category); k != nil {
		if k.repechage(b.inDraw(m.fight)) {
			n.Flags |= flagRepechage
		}
		if k.Deleted&TeamEvent != 0 {
			n.Flags |= flagTeamEvent
		}
	}
	var x, y bool
	n.Blue1, x = b.four(m.blue)
	n.White1, y = b.four(m.white)
	if !x || !y {
		n.Blue1, n.White1 = "\t\t\t", "\t\t\t"
	} else {
		if b.controlled(m.blue) {
			n.Flags |= flagControl1OK
		}
		if b.controlled(m.white) {
			n.Flags |= flagControl2OK
		}
		if at := b.rules.group(n.Cat1); at >= 0 {
			t := b.rules[at].times
			n.Minutes, n.MatchTime, n.GSTime, n.RepTime, n.Layout = timesCount, t.match, t.golden, t.repechage, t.layout
			n.Ippon, n.Wazaari, n.Yuko, n.Koka = byte(t.ippon), byte(t.wazaari), byte(t.yuko), byte(t.koka) //nolint:gosec // as in JudoShiai
			if until, blue := c.resting(m.fight, t.rest); until > 0 && m.sub() == 0 {
				n.until = until
				if blue {
					n.Minutes |= flagBlueRest
				} else {
					n.Minutes |= flagWhiteRest
				}
			}
		}
		if m.sub() != 0 {
			n.Cat1 = b.className(m.fight)
			if m.number == extraMatch {
				n.Round |= extraRound
				if b.is("ExtraMatchGoldenScore") {
					n.Round |= goldenRound
				}
			}
		}
	}
	if len(q) > 1 {
		m := q[1]
		n.Cat2 = b.name(m.category)
		if m.sub() != 0 {
			n.Cat2 = b.className(m.fight)
			if b.faults && m.number == extraMatch { // deviation D-181: here the class is told
				n.Cat2 = ""
			}
		}
		if n.Blue2, x = b.four(m.blue); !x {
			n.Blue2 = "?"
		}
		if n.White2, x = b.four(m.white); !x {
			n.White2 = "?"
		}
	}
	return n
}

// resting is when both athletes of a match have rested, and whether it is the first who has to. 0: they have.
func (c *Contest) resting(f fight, rest int32) (until int64, blue bool) {
	b := c.book()
	x, y := c.last[b.who(f.blue)], c.last[b.who(f.white)]
	if until = max(x, y) + int64(rest); max(x, y) == 0 || c.now().Unix() >= until {
		return 0, false
	}
	return until, x > y
}

func (c *Contest) tellBoards(mat int32) {
	b, q, w := c.book(), c.order[mat], c.won[mat]
	list := []wire.Match{{Tatami: mat, Category: w.category, Number: w.number, Blue: w.who, Flags: b.decides(fight{category: w.category, number: w.number})}}
	for at := int32(1); at <= infoMatches; at++ {
		m := wire.Match{Tatami: mat, Position: at, Number: noMatch}
		if int(at) <= len(q) {
			f := q[at-1]
			for _, who := range []int32{f.blue, f.white} {
				c.tellName(who)
			}
			m.Category, m.Number, m.Blue, m.White, m.Round = f.category, f.number, f.blue, f.white, f.round
			m.Flags = f.deleted&controlFlags | b.decides(f.fight)
			if g := b.rules.group(b.name(f.category)); g >= 0 {
				if until, blue := c.resting(f.fight, b.rules[g].rest); until > 0 {
					m.Rest = int32(until - c.now().Unix()) //nolint:gosec // a few minutes
					if blue {
						m.Flags |= flagBlueRest | flagBlueDelayed
					} else {
						m.Flags |= flagWhiteRest | flagWhiteDelayed
					}
				}
			}
			if b.controlled(f.blue) {
				m.Flags |= flagControl1OK
			}
			if b.controlled(f.white) {
				m.Flags |= flagControl2OK
			}
		}
		list = append(list, m)
	}
	c.tell(wire.Message{Type: wire.TypeMatches, Matches: list})
}

func (c *Contest) tellName(who int32) {
	p := c.book().athlete(who)
	if p == nil {
		return
	}
	n := wire.Name{Index: who, Last: p.Last, First: p.First, Club: c.writing.Load().club(p, inSheets)}
	if c.named[who] == n {
		return
	}
	c.named[who] = n
	c.tell(wire.Message{Type: wire.TypeNameInfo, Name: &n})
}

// Again tells the clocks once more what is next: they do not ask, and one may have come since.
func (c *Contest) again() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, mat := range sorted(c.calls) {
		c.tell(c.calls[mat].message(c.now().Unix()))
	}
}

// all tells the boards everything.
func (c *Contest) all() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for mat := int32(1); mat <= mostMats; mat++ {
		if !c.book().foreign(mat) {
			c.tellBoards(mat)
		}
	}
}
