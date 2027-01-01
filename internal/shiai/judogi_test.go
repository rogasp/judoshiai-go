// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"judoshiaigo/internal/wire"
)

// failing cannot write.
type failing struct{ Store }

func (failing) Save(Change) error { return errors.New("the disk is full") }

// The bits were read in the file after the same presses in JudoJudogi 4.4.2.
func TestJudogi(t *testing.T) {
	c := copied(t, "day1.shi")
	mat := int32(0)
	for m := int32(1); m <= mostMats; m++ {
		if len(c.order[m]) > 4 {
			mat = m
			break
		}
	}
	q := slices.Clone(c.order[mat])
	blue, white := q[0].blue, q[0].white
	if blue < 10 || white < 10 {
		t.Fatal("the first match has nobody")
	}
	before := slices.Clone(c.data.fights)
	for _, s := range []struct{ who, flags, bits, says int32 }{
		{blue, wire.JudogiOK, 2048, wire.JudogiOK}, {white, wire.JudogiNOK, 18432, wire.JudogiNOK}, {white, wire.JudogiOK, 10240, wire.JudogiOK},
		{blue, 0, 8192, 0},
	} {
		ok(t, c.SetJudogi(s.who, s.flags))
		if got := c.order[mat][0].deleted; got != s.bits || c.judogi(s.who) != s.says || c.calls[mat].Flags&controlFlags != s.bits {
			t.Errorf("%+v: %d, %d, the clock %d", s, got, c.judogi(s.who), c.calls[mat].Flags&controlFlags)
		}
	}
	// Only that, and it is in the file.
	ok(t, c.load())
	for i, f := range c.data.fights {
		if want := before[i]; f != want {
			if want.deleted = f.deleted; f != want || f.blue != blue && f.white != blue && f.blue != white && f.white != white {
				t.Errorf("%+v was %+v", f, before[i])
			}
		}
	}
	for i, n := range c.order[mat] {
		if n.id() != q[i].id() {
			t.Error("another order", i)
		}
	}
	// Someone whose first match is further down cannot be marked yet.
	seen := map[int32]bool{}
	for m := int32(1); m <= mostMats; m++ {
		for _, n := range c.order[m][:min(3, len(c.order[m]))] {
			seen[n.blue], seen[n.white] = true, true
		}
	}
	late := false
	for m := int32(1); m <= mostMats && !late; m++ {
		for _, n := range c.order[m] {
			if n.blue >= 10 && !seen[n.blue] {
				late = true
				ok(t, c.SetJudogi(n.blue, wire.JudogiOK))
				if c.judogi(n.blue) != 0 {
					t.Error("marked too early")
				}
				break
			}
		}
	}
	if !late {
		t.Error("nobody to try")
	}
	// What cannot be saved is not shown.
	was := c.order[mat][0].deleted
	c.store = failing{c.store}
	if err := c.SetJudogi(blue, wire.JudogiNOK); err == nil || c.order[mat][0].deleted != was || c.judogi(blue) != 0 {
		t.Error(err, c.order[mat][0].deleted)
	}
}

func TestJudogiOfOneWithTwoMatches(t *testing.T) {
	for _, name := range []string{"day0.shi", "day1.shi", "day2.shi", "pools.shi"} {
		c := copied(t, name)
		for mat, q := range c.order {
			for i := range min(3, len(q)) {
				for j := i + 1; j < min(3, len(q)); j++ {
					for _, who := range []int32{q[i].blue, q[i].white} {
						if who < 10 || q[j].blue != who && q[j].white != who {
							continue
						}
						ok(t, c.SetJudogi(who, wire.JudogiOK))
						if c.order[mat][i].deleted&controlFlags == 0 || c.order[mat][j].deleted&controlFlags == 0 {
							t.Error("both matches are marked")
						}
						return
					}
				}
			}
		}
	}
	t.Fatal("nobody to try")
}

// A mark stays when the other athlete of the match becomes known.
func TestJudogiStays(t *testing.T) {
	c := copied(t, "day1.shi")
	var marked *fightID
	for range 300 {
		if marked != nil {
			if f := c.book().fightOf(*marked); f.blue >= 10 && f.white >= 10 {
				if f.deleted&controlFlags == 0 {
					t.Error("the mark is gone")
				}
				return
			}
		}
		var play *next
		for _, mat := range sorted(c.order) {
			for i, n := range c.order[mat][:min(3, len(c.order[mat]))] {
				if who := max(n.blue, n.white); marked == nil && who >= 10 && min(n.blue, n.white) == 0 {
					ok(t, c.SetJudogi(who, wire.JudogiOK))
					id := n.id()
					marked = &id
				}
				if i == 0 && n.blue >= 10 && n.white >= 10 {
					play = &n
				}
			}
		}
		if play == nil {
			break
		}
		ok(t, c.Result(Ended{Category: play.category, Number: play.number, Seconds: 60, BlueScore: 0x10000}))
	}
	t.Fatal("no such match")
}

func (b book) fightOf(id fightID) fight {
	return b.fights[slices.IndexFunc(b.fights, func(f fight) bool { return f.id() == id })]
}

// TestJudogiProgram is a JudoJudogi with a clock and a scale beside it.
func TestJudogiProgram(t *testing.T) {
	b, err := os.ReadFile("testdata/day1.shi")
	ok(t, err)
	h := newHost(t, t.TempDir())
	name, err := h.Upload("day.shi", bytes.NewReader(b))
	ok(t, err)
	ok(t, h.Open(name, 2))
	c := h.Contest()
	var mat int32
	for _, m := range sorted(c.order) {
		if len(c.order[m]) > 2 {
			mat = m
			break
		}
	}
	first := c.order[mat][0]
	j, weigh, board := connected(t, h, wire.AppJudogi), connected(t, h, wire.AppWeight), connected(t, h, wire.AppInfo)
	board.say(wire.Message{Type: wire.TypeSettingsReq})
	board.hear() // they have all said what they are
	weigh.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: "0"})
	e := j.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: fmt.Sprint(first.blue)})
	for e.Index != first.blue { // what the scale asked for comes here too, as in JudoShiai
		e = *j.hear().Edit
	}
	if e.MatchFlags != 0 {
		t.Errorf("%+v", e)
	}
	if got := weigh.hear(); got.Edit == nil || got.Edit.Index != first.blue {
		t.Errorf("the scale is told of it too: %+v", got)
	}
	e.Operation, e.MatchFlags = wire.OpSetJudogi, wire.JudogiNOK
	j.say(wire.Message{Type: wire.TypeEditCompetitor, Edit: &e})
	for _, s := range []*scale{j, board} {
		for {
			m := s.hear()
			if m.Type == wire.TypeMatches && m.Matches[1].Tatami == mat {
				if m.Matches[1].Flags&wire.Judogi1NOK == 0 {
					t.Errorf("%+v", m.Matches[1])
				}
				break
			}
		}
	}
	e = j.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: fmt.Sprint(first.blue)})
	if e.MatchFlags != wire.JudogiNOK {
		t.Errorf("%+v", e)
	}
}
