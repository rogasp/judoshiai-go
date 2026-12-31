// SPDX-License-Identifier: GPL-3.0-or-later
// Follows drawing.c and popup-menu.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"slices"
	"strings"
)

const (
	sameClub    = 1
	sameCountry = 2
	seeds       = 8
	seededMates = 100000 // drawn before those with ordinary club mates
)

// drawn is an athlete while the draw is made. Athletes and places are counted from 1.
type drawing struct {
	who    []drawnOne // [0] is nobody
	places []int      // who is there, 0 for nobody
	last   int        // drawn last, seeded ones not counted
	dice   func(int) int
	noByes bool // seeded athletes count as others once they are placed
}

type drawnOne struct {
	Person
	placed bool
	mates  int
}

func (d *drawing) mates(a, b int) (same int) {
	x, y := d.who[a], d.who[b]
	if x.Club != "" && x.Club == y.Club {
		same |= sameClub
	}
	if x.Country != "" && x.Country == y.Country {
		same |= sameCountry
	}
	return same
}

// drawPool puts the athletes of a pool in their places: seeded ones so that they meet in the last match, and
// those from the same club or country so that they meet early.
func drawPool(list []Person, noByes bool, dice func(int) int) []int32 {
	n := len(list)
	d := &drawing{who: make([]drawnOne, n+1), places: make([]int, n+1), dice: dice, noByes: noByes}
	for i, p := range list {
		d.who[i+1].Person = p
	}
	for i := 1; i <= n; i++ {
		if seed := int(d.who[i].Seeding); seed != 0 {
			for j := 1; j <= n; j++ {
				if i == j || d.mates(i, j) != 0 {
					d.who[j].mates = seededMates - seed
				}
			}
		}
	}
	for i := 1; i <= n; i++ {
		if d.who[i].mates != 0 {
			continue
		}
		for j := 1; j <= n; j++ {
			if same := d.mates(i, j); i != j {
				d.who[i].mates += same&sameClub + same&sameCountry*4
			}
		}
	}
	for range n {
		i := d.next()
		at := d.placeFor(i)
		d.places[at], d.who[i].placed = i, true
	}
	out := make([]int32, n+1)
	for at, i := range d.places[1:] {
		out[at+1] = d.who[i].Index
	}
	return out
}

// next is who is drawn next: the seeded in order, then club mates of the last one, then those with the most mates.
func (d *drawing) next() int {
	n := len(d.who) - 1
	x := d.dice(n) + 1
	round := func(do func(i int) bool) int {
		for range n {
			i := x
			if x++; x > n {
				x = 1
			}
			if !d.who[i].placed && do(i) {
				return i
			}
		}
		return 0
	}
	for seed := int32(1); seed <= seeds; seed++ {
		if i := round(func(i int) bool { return d.who[i].Seeding == seed }); i != 0 {
			return i
		}
	}
	if d.noByes {
		for i := range d.who {
			d.who[i].Seeding, d.who[i].ClubSeeding = 0, 0
		}
	}
	if d.last != 0 {
		var club, country int
		var clubSeed, countrySeed int32
		better := func(now, seed int32) bool { return now == 0 || seed != 0 && now > seed }
		round(func(i int) bool {
			same, seed := d.mates(i, d.last), d.who[i].ClubSeeding
			if same&sameClub != 0 && better(clubSeed, seed) {
				club, clubSeed = i, seed
			}
			if same&sameCountry != 0 && better(countrySeed, seed) {
				country, countrySeed = i, seed
			}
			return false
		})
		if i := cmp.Or(club, country); i != 0 {
			d.last = i
			return i
		}
	}
	most, found, best := -1, 0, int32(0)
	round(func(i int) bool {
		w := d.who[i]
		if w.mates > most {
			most, found, best = w.mates, i, w.ClubSeeding
		}
		if w.mates == most && w.ClubSeeding != 0 && (best == 0 || best > w.ClubSeeding) {
			found, best = i, w.ClubSeeding
		}
		return false
	})
	d.last = found
	return found
}

// free finds a free place among those in the mask, from a random one on.
func (d *drawing) free(mask int) int {
	n := len(d.places) - 1
	if mask == 0 {
		return 0
	}
	x := d.dice(n)
	for i := range n {
		if at := (x+i)%n + 1; mask&(1<<(at-1)) != 0 && d.places[at] == 0 {
			return at
		}
	}
	return 0
}

func (d *drawing) placeFor(i int) int {
	n, at := len(d.places)-1, 0
	if d.who[i].Seeding != 0 {
		taken, good := 0, [mostInPool + 1]int{0, 0, 0x3, 0x6, 0x6, 0x12, 0x22, 0x50}[n]
		for p, w := range d.places {
			if s := d.who[w].Seeding; w != 0 && s >= 1 && s <= 4 {
				taken |= 1 << (p - 1)
			}
		}
		at = d.free(good &^ taken)
	} else {
		at = d.free(d.good(i))
	}
	if at == 0 {
		at = d.free(0xfff)
	}
	return at
}

// good are the places for someone who is not seeded.
func (d *drawing) good(i int) int {
	near := 0 // where someone from the same club or country is
	for p, w := range d.places {
		if w != 0 && d.mates(w, i) != 0 {
			near |= 1 << (p - 1)
		}
	}
	// The two who meet in one of the first matches: both places free, or a mate in the other one.
	pair := func(a, b int) bool {
		x, y := d.places[a] == 0, d.places[b] == 0
		return d.who[i].mates != 0 && (x && y || (x || y) && near&(1<<(a-1)|1<<(b-1)) != 0)
	}
	apart := func(mates, others, all int) int {
		if near&mates != 0 {
			return others
		}
		return all
	}
	switch len(d.places) - 1 {
	case 3:
		if d.who[i].mates != 0 && d.places[1] == 0 && d.places[2] == 0 {
			return 0x3
		}
		return apart(0x3, 0x3, 0x7)
	case 4:
		if pair(1, 2) {
			return 0x3
		}
		return apart(0x6, 0x9, 0xf)
	case 5:
		if pair(4, 5) {
			return 0x18
		} else if pair(1, 2) {
			return 0x3
		}
		return apart(0x12, 0x0d, 0x1f)
	case 6, 7:
		if pair(1, 2) {
			return 0x3
		} else if pair(3, 5) {
			return 0x14
		}
		if len(d.places)-1 == 6 {
			return apart(0x22, 0x1d, 0x3f)
		}
		return apart(0x50, 0x2f, 0x7f)
	}
	return 0xfff
}

// drawn makes the matches of a category. False: it cannot be drawn, or not by this program yet.
func (k *desk) drawn(c Category, dice func(int) int) bool {
	list := k.members(c.Name)
	n := int32(len(list)) //nolint:gosec // at most the numbers there are
	c.System, c.Table = k.systemFor(k.rules, k.draw, c, n)
	c.Count = n
	if !c.ours() {
		return false
	}
	places := drawPool(list, k.is("SeededDontGetAutomaticByes"), dice)
	k.erase(c.Index)
	for i, pair := range k.pairs(n)[:k.matches(c.System, n)] {
		k.fights = append(k.fights, fight{category: c.Index, number: int32(i) + 1, blue: places[pair[0]], white: places[pair[1]]}) //nolint:gosec // at most 21
	}
	if c.Wanted = wantedFor(c.System); c.Wanted == 0 {
		return false
	}
	k.change(c)
	k.update(c.Index, 0)
	return true
}

// wantedFor is the choice that gives a system: it is written back, as JudoShiai does.
func wantedFor(system int32) int32 {
	return map[int32]int32{systemPool: 1, systemBestOf3: 18}[system]
}

func (k *desk) erase(category int32) {
	k.fights = slices.DeleteFunc(k.fights, func(f fight) bool { return f.category&0xffff == category })
	k.erased = append(k.erased, category)
}

// Draw draws the categories chosen, or all when none is. Those that are drawn already are left alone. It
// tells how many were drawn, and which have a system that is not here yet.
func (c *Contest) DrawCategories(chosen []int32) (n int, not []string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, nil, err
	}
	k, all := c.desk(), c.ordered(c.data.Categories)
	if len(chosen) == 0 {
		slices.SortStableFunc(all, func(a, b Category) int { return cmp.Or(int(a.Mat-b.Mat), int(a.Group-b.Group), int(a.Index-b.Index)) })
	}
	for _, r := range all {
		if len(chosen) > 0 && !slices.Contains(chosen, r.Index) || len(chosen) == 0 && r.Mat > c.mats() ||
			r.System != 0 || strings.HasPrefix(r.Name, "?") || strings.HasPrefix(r.Name, "_") || len(k.members(r.Name)) == 0 {
			continue
		}
		if r.Deleted&Team == 0 && k.drawn(r, c.dice) {
			n++
		} else {
			not = append(not, r.Name)
		}
	}
	if len(chosen) == 0 {
		k.refresh()
		k.say(3, 0, "All the categories has been drawn")
	} else if n == 1 {
		k.say(3, 0, "Category drawn")
	}
	return n, not, c.finish(k, Change{})
}

// Undraw takes the matches of a category away.
func (c *Contest) Undraw(category int32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	k := c.desk()
	r := k.cat(category)
	if r == nil {
		return Problem{"No such category", ""}
	}
	if _, fought := k.left(category); fought > 0 {
		return Problem{"Matches matched. Clear the results first.", r.Name}
	}
	was := *r
	was.System, was.Count, was.Table = 0, 0, 0
	k.change(was)
	k.erase(category)
	k.refresh()
	return c.finish(k, Change{})
}
