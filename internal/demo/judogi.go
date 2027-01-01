// SPDX-License-Identifier: GPL-3.0-or-later

package demo

import (
	"strconv"

	"judoshiaigo/internal/wire"
)

// judogi is one athlete in one match: the next match has to be checked again.
type judogi struct{ category, number, who int32 }

// decides is what JudoShiai says of a round in the flags of its match.
func decides(round int32) int32 {
	second := round&0x2000 != 0
	switch round >> 8 & 15 {
	case 3:
		if second {
			return wire.SemifinalB
		}
		return wire.SemifinalA
	case 4:
		if second {
			return wire.BronzeB
		}
		return wire.BronzeA
	case 5:
		return wire.Silver
	case 6:
		return wire.Gold
	}
	return 0
}

func (s *Shiai) control(m wire.Match) (flags int32) {
	for i, who := range []int32{m.Blue, m.White} {
		flags |= (s.judogi[judogi{m.Category, m.Number, who}] & wire.JudogiOK) << (6 + 2*i) // Judogi1OK and Judogi2OK
		flags |= (s.judogi[judogi{m.Category, m.Number, who}] & wire.JudogiNOK) << (6 + 2*i)
	}
	return flags
}

// setJudogi marks the three first matches on each mat.
func (s *Shiai) setJudogi(who, flags int32) {
	for t := range s.queue.now {
		for p, m := range s.queue.now[t] {
			if p == 1 {
				m = s.queue.known(m)
			}
			if p > 0 && p <= 3 && who != 0 && (m.Blue == who || m.White == who) {
				s.judogi[judogi{m.Category, m.Number, who}] = flags & (wire.JudogiOK | wire.JudogiNOK)
				s.toBoards(s.message(t))
				s.toTimers()
			}
		}
	}
}

func (s *Shiai) judogiOf(who int32) int32 {
	for p := 1; p <= 10; p++ {
		for t := range s.queue.now {
			if p < len(s.queue.now[t]) {
				if m := s.queue.now[t][p]; who != 0 && (m.Blue == who || m.White == who) {
					return s.judogi[judogi{m.Category, m.Number, who}]
				}
			}
		}
	}
	return 0
}

// ID of an athlete in the matches.
func (s *Shiai) ID(index int32) string { return matchID(index) }

func matchID(index int32) string { return "T-" + strconv.Itoa(int(index)-firstPerson+100) }
