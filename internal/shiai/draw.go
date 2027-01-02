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

// options are the choices of a category that the draw depends on.
type options struct {
	system int32
	draw   int  // the national drawing system
	noByes bool // seeded athletes count as others once they are placed
	fixed  bool // the places of seeded athletes are given
	first  bool // the last numbers are left empty
	own    *ownSystem
}

// drawing is a draw while it is made. Athletes and places are counted from 1.
type drawing struct {
	options
	who     []drawnOne // [0] is nobody
	places  []int      // who is there, 0 for nobody
	last    int        // drawn last, seeded ones not counted
	count   int        // how many have been drawn
	firstAt int        // where the first one is, if seeded
	chosen  int        // whose turn it is
	dice    func(int) int
}

type drawnOne struct {
	Person
	placed bool
	cut    bool // taken out by hand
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

// drawPlaces puts the athletes in their places: in a pool so that the seeded ones meet in the last match and
// those from the same club or country early, in a knockout so that all of them meet late.
func drawPlaces(list []Person, o options, dice func(int) int) []int32 {
	d := newDrawing(list, o, dice)
	for d.one() {
	}
	if d.tree() {
		d.improve()
	}
	return d.out()
}

// newDrawing has nobody in place yet, and the first one chosen.
func newDrawing(list []Person, o options, dice func(int) int) *drawing {
	n := len(list)
	size := n
	if o.system >= knockout && o.system < knockout+5 {
		size = 8 << (o.system - knockout)
	}
	if o.own != nil {
		size = o.own.max
	}
	d := &drawing{options: o, who: make([]drawnOne, n+1), places: make([]int, size+1), dice: dice}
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
	d.chosen = d.next()
	return d
}

// one draws the chosen one, and chooses the next. False: there is no one, or no place.
func (d *drawing) one() bool {
	i := d.chosen
	if i == 0 {
		return false
	}
	at, seeded := d.placeFor(i), d.who[i].Seeding != 0
	if at != 0 {
		d.put(at)
	}
	if d.count++; d.count == 1 && seeded {
		d.firstAt = at
	}
	return at != 0
}

// put gives the chosen one a place, and chooses the next.
func (d *drawing) put(at int) {
	i := d.chosen
	for p, w := range d.places {
		if w == i {
			d.places[p] = 0
		}
	}
	if !d.who[i].cut {
		d.places[at] = i
	}
	d.who[i].placed = !d.who[i].cut
	d.chosen = d.next()
}

// out is who is in each place, or nobody.
func (d *drawing) out() []int32 {
	out := make([]int32, len(d.places))
	for at, i := range d.places[1:] {
		out[at+1] = bye
		if i != 0 {
			out[at+1] = d.who[i].Index
		}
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
			if !d.who[i].placed && !d.who[i].cut && do(i) {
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

func (d *drawing) tree() bool {
	return len(d.places) > 8 && d.system >= knockout && d.system < knockout+5
}

func (d *drawing) placeFor(i int) int {
	if d.tree() {
		return d.inTree(i)
	}
	if d.own != nil {
		return d.inOwn(i)
	}
	n, at, all := len(d.places)-1, 0, 0xfff
	if d.system == systemFourPools {
		all = 0xfffff
	}
	if d.who[i].Seeding != 0 {
		taken, most := 0, int32(4)
		if d.system == systemFourPools {
			most = seeds
		}
		for p, w := range d.places {
			if s := d.who[w].Seeding; w != 0 && s >= 1 && s <= most {
				taken |= 1 << (p - 1)
			}
		}
		at = d.free(d.seeded(n) &^ taken)
	} else {
		switch d.system {
		case systemPool, systemBestOf3:
			at = d.free(d.good(i))
		case systemFourPools:
			at = d.free(d.oneOfFour(i))
		default:
			at = d.free(d.oneOfTwo(i))
		}
	}
	if at == 0 {
		at = d.free(all)
	}
	return at
}

// seeded are the places for seeded athletes in pools of all kinds.
func (d *drawing) seeded(n int) int {
	switch d.system {
	case systemPool, systemBestOf3:
		return [mostInPool + 1]int{0, 0, 0x3, 0x6, 0x6, 0x12, 0x22, 0x50}[n]
	case systemFourPools:
		return [21]int{8: 0xff, 0x1fe, 0x3f6, 0x7b6, 0xdb6, 0x1b66, 0x3666, 0x6666, 0x6666, 0xccd2, 0x19a52, 0x34a52, 0x94a52}[n]
	}
	// The second and third one come to the other pool than the first.
	where := [13][3]int{6: {0x30, 0x06, 0x36}, 7: {0x60, 0x06, 0x66}, 8: {0x60, 0x06, 0x66}, 9: {0xc0, 0x12, 0xd2},
		10: {0x240, 0x12, 0x252}, 11: {0x480, 0x22, 0x4a2}, 12: {0x880, 0x22, 0x8a2}}[n]
	switch {
	case d.count != 1 && d.count != 2:
		return where[2]
	case d.firstAt <= (n+1)/2:
		return where[0]
	}
	return where[1]
}

// near counts those of the same club, and those of the same club or country, from one place to another.
func (d *drawing) near(i, from, to int) (club, any int) {
	for _, w := range d.places[from : to+1] {
		if w == 0 {
			continue
		}
		if same := d.mates(w, i); same != 0 {
			any++
			club += same & sameClub
		}
	}
	return club, any
}

// oneOfTwo is the pool with fewer from the same club, or else from the same country.
func (d *drawing) oneOfTwo(i int) int {
	n := len(d.places) - 1
	half := (n + 1) / 2
	a := 1<<half - 1
	b := (1<<n - 1) &^ a
	clubA, anyA := d.near(i, 1, half)
	clubB, anyB := d.near(i, half+1, n)
	switch by := cmp.Or(clubA-clubB, anyA-anyB); {
	case by < 0:
		return a
	case by > 0:
		return b
	}
	return a | b
}

// oneOfFour is the first pool with the fewest from the same club or country.
func (d *drawing) oneOfFour(i int) (mask int) {
	fewest := len(d.places)
	for _, of := range (&pool{n: int32(len(d.places) - 1)}).parts(4) { //nolint:gosec // at most 20
		if _, n := d.near(i, of.from, of.from+of.n-1); n < fewest {
			fewest, mask = n, (1<<of.n-1)<<(of.from-1)
		}
	}
	return mask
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

// as is a category the way it would be drawn now, with n athletes.
func (b book) as(c Category, n int32) Category {
	c.System, c.Table, c.Wanted = b.systemFor(b.rules, b.draw, c, n)
	c.Count = n
	if c.written = nil; c.System == systemCustom {
		c.written = b.ownSystem(c.Table)
	}
	return c
}

// drawn makes the matches of a category. False: it cannot be drawn, or not by this program yet.
func (k *desk) drawn(c Category, dice func(int) int) bool {
	list := k.members(c.Name)
	n := int32(len(list)) //nolint:gosec // at most the numbers there are
	c = k.as(c, n)
	if !c.ours() || c.written != nil && int(n) > c.written.max { // a default may be for anybody: then it is left, as in JudoShiai
		return false
	}
	k.made(c, drawPlaces(list, k.options(c), dice))
	return true
}

func (b book) options(c Category) options {
	return options{system: c.System, own: c.written, draw: b.draw, noByes: b.is("SeededDontGetAutomaticByes"),
		fixed: b.isFor("SeededToFixedPlaces", c.Name), first: b.isFor("UseFirstPlacesOnly", c.Name)}
}

// made writes the first matches of a category, with those who are in the places.
func (k *desk) made(c Category, places []int32) {
	k.erase(c.Index)
	for i, pair := range k.firsts(c, len(places)-1) {
		k.add(c, fight{category: c.Index, number: int32(i) + 1, blue: places[pair[0]], white: places[pair[1]]}) //nolint:gosec // at most 64
	}
	k.change(c)
	k.update(c.Index, 0)
	k.update(c.Index, 0) // JudoShiai does it twice, which shows when a pair in a knockout is empty
}

// firsts are the places that meet in the matches that the draw makes.
func (b book) firsts(c Category, places int) (pairs [][2]int) {
	if c.tree() != nil { // the first round
		for at := 1; at < places; at += 2 {
			pairs = append(pairs, [2]int{at, at + 1})
		}
		return pairs
	}
	if c.written != nil { // all of them, but only with those who come straight from the draw
		for n := range c.written.fights {
			pairs = append(pairs, c.written.direct(n+1))
		}
		return pairs
	}
	n := int32(places) //nolint:gosec // at most 128
	return b.pairs(c.System, n)[:b.matches(c.System, n)]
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
			r.System != 0 || r.Deleted&Team != 0 || strings.HasPrefix(r.Name, "?") || strings.HasPrefix(r.Name, "_") || len(k.members(r.Name)) == 0 {
			continue
		}
		if k.drawn(r, c.dice) {
			n++
		} else {
			not = append(not, r.Name)
		}
	}
	if len(chosen) == 0 {
		k.refresh()
		k.say(logInfo, 0, "All the categories has been drawn")
	} else if n == 1 {
		k.say(logInfo, 0, "Category drawn")
	}
	return n, not, c.finish(k, Change{})
}

// onlyThere tells whether a category has matches that this program could not make again: in a system that is not in the
// competition. deviation D-90: they are not taken away here.
func (b book) onlyThere(k Category) bool {
	return (k.System == systemCustom && k.written == nil || k.Deleted&Team != 0) && slices.ContainsFunc(b.fights, func(f fight) bool {
		return f.category&0xffff == k.Index && f.deleted&Deleted == 0
	})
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
	if _, fought := k.left(category); fought > 0 || k.begun(*r) {
		return Problem{"Matches matched. Clear the results first.", r.Name}
	}
	if k.onlyThere(*r) {
		return Problem{"This drawing can only be made in JudoShiai, so it is not removed here", r.Name}
	}
	was := *r
	was.System, was.Count, was.Table, was.written = 0, 0, 0, nil
	k.change(was)
	k.erase(category)
	k.refresh()
	return c.finish(k, Change{})
}
