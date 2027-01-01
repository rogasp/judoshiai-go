// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judojudogi/comm.c and main.c in JudoShiai, see NOTICE.

package info

import (
	"time"

	"judoshiaigo/internal/link"
	"judoshiaigo/internal/wire"
)

// Checked is an athlete as the judogi control shows them.
type Checked struct {
	Index  int32  `json:"index"`
	Last   string `json:"last"`
	First  string `json:"first"`
	Club   string `json:"club"`
	Judogi int    `json:"judogi"` // 0 not checked, 1 OK, 2 NOK
}

// Soon is a match to come, as the judogi control shows it.
type Soon struct {
	Label string   `json:"label"`
	First bool     `json:"first"`
	What  string   `json:"what"` // what it decides
	Rest  int      `json:"rest,omitempty"`
	Blue  *Checked `json:"blue"` // nil: not known
	White *Checked `json:"white"`
}

// NewJudogi makes the board of the judogi control: the same matches, as another program.
func NewJudogi(address func() string) *Board { return newBoard(wire.AppJudogi, address) }

// decides says what a match decides, in JudoShiai's words and order.
func decides(flags int32) string {
	for _, d := range []struct {
		bit  int32
		text string
	}{{wire.Gold, "Gold medal match"}, {wire.BronzeA, "Bronze match A"}, {wire.BronzeB, "Bronze match B"}, {wire.SemifinalA, "Semifinal A"},
		{wire.SemifinalB, "Semifinal B"}, {wire.Silver, "Silver medal match"}} {
		if flags&d.bit != 0 {
			return d.text
		}
	}
	return ""
}

func (b *Board) checked(index, flags, ok, nok int32) *Checked {
	if index < firstRow { // nothing stands there, and nobody can be chosen there
		return nil
	}
	n := b.names[index&nameMask] // empty until it has been told
	c := &Checked{Index: index, Last: n.Last, First: n.First, Club: n.Club}
	if flags&nok != 0 { // before OK, as JudoJudogi paints them
		c.Judogi = 2
	} else if flags&ok != 0 {
		c.Judogi = 1
	}
	return c
}

// Soon is the first matches to come on every mat, at most so many. The place in the list is the number of the mat
// less one.
func (b *Board) Soon(most int) (list [][]Soon) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	for t := range b.mats {
		rows := []Soon{}
		for p, s := range b.mats[t][1:min(most+1, lines)] {
			if !s.have || s.Number >= noMatch {
				break
			}
			name := "?"
			if n, ok := b.names[category(s.Match)]; ok {
				name = n.Last
			}
			r := Soon{Label: name + " #" + itoa(int(s.Number)), First: s.Number == 1, What: decides(s.Flags),
				Blue:  b.checked(s.Blue, s.Flags, wire.Judogi1OK, wire.Judogi1NOK),
				White: b.checked(s.White, s.Flags, wire.Judogi2OK, wire.Judogi2NOK)}
			if left := s.restEnd.Sub(now); left > 0 && p == 0 {
				r.Rest = int((left + time.Second - 1) / time.Second)
			}
			rows = append(rows, r)
		}
		list = append(list, rows)
	}
	return list
}

// Light is the lamp, and whether the mats are called A, B, C.
func (b *Board) Light() (link.Light, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.light, b.alpha
}

// Send to JudoShiai. What is sent while the connection is down waits.
// Sender is the number in it.
func (b *Board) Sender() int32 { return b.link.Sender }

func (b *Board) Send(m wire.Message) bool { return b.link.Send(m) }

// Tell says that there is something new to show.
func (b *Board) Tell() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tell()
}
