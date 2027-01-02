// SPDX-License-Identifier: GPL-3.0-or-later
// Follows drawing.c, matches.c and custom-category.c in JudoShiai, see NOTICE.

package shiai

import (
	binary "math/bits"
	"slices"
	"strconv"
	"strings"
)

// ownSystem is the one with a number, nil when the competition does not have it.
func (d *Data) ownSystem(table int32) *ownSystem {
	for _, s := range d.systems {
		if s.table == table {
			return s
		}
	}
	return nil
}

// fitting is the first system for so many.
func (d *Data) fitting(n int32) *ownSystem {
	for _, s := range d.systems {
		if s.fits(n) {
			return s
		}
	}
	return nil
}

func (s *ownSystem) fits(n int32) bool { return int(n) >= s.min && int(n) <= s.max }

// direct is the place in the draw of each side of a match, 0 for one who comes from another match.
func (s *ownSystem) direct(number int) (at [2]int) {
	for i, c := range s.fights[number-1] {
		if c.kind == fromPlace {
			at[i] = int(c.number)
		}
	}
	return at
}

// poolOf is the pool that a place is in, from 1, or 0.
func (s *ownSystem) poolOf(place int) int {
	return slices.IndexFunc(s.pools, func(p ownPool) bool {
		return slices.ContainsFunc(p.members, func(c ownSide) bool { return c.kind == fromPlace && int(c.number) == place })
	}) + 1
}

/* the draw */

// branch is a part of a system while somebody is drawn: one place, or several parts.
type branch struct {
	place                    int
	parts                    []*branch
	first, last              bool // in the first or the last match of a pool
	club, country, space     int
	seeded, clubSeeded, some bool
}

func (b *branch) add(p *branch) { b.parts = append(b.parts, p) }

// branches are the parts that matter: as the system has written them, or its pools, or else the halves of the tree.
func (s *ownSystem) branches() []*branch {
	if s.draw != "" {
		root := &branch{}
		root.read(s.draw, s.max)
		return []*branch{root}
	}
	root := &branch{}
	if s.poolOf(1) > 0 {
		for _, p := range s.pools {
			pool := &branch{}
			for _, c := range p.members {
				if c.kind == fromPlace {
					pool.add(&branch{place: int(c.number)})
				}
			}
			if len(pool.parts) == 0 {
				continue
			}
			root.add(pool)
			if len(p.fights) == 0 {
				continue
			}
			for i, n := range []int32{slices.Min(p.fights), slices.Max(p.fights)} {
				if at := s.direct(int(n)); at[0] != 0 && at[1] != 0 {
					for _, b := range pool.parts {
						if b.place == at[0] || b.place == at[1] {
							b.first, b.last = b.first || i == 0, b.last || i == 1
						}
					}
				}
			}
		}
		return []*branch{root}
	}
	for n := range s.fights {
		pair := &branch{}
		for _, at := range s.direct(n + 1) {
			if at != 0 {
				pair.add(&branch{place: at})
			}
		}
		if len(pair.parts) > 0 {
			root.add(pair)
		}
	}
	for range 7 {
		up := &branch{}
		for i := 0; i < len(root.parts); i += 2 {
			up.add(&branch{parts: root.parts[i:min(i+2, len(root.parts))]})
		}
		if len(root.parts) == 0 {
			break
		}
		if root = up; len(root.parts) <= 2 {
			break
		}
	}
	return []*branch{root}
}

// read takes in a line like "(c1F c2) (c3 c4S)" and tells how much of it there was.
func (b *branch) read(s string, most int) {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 'c':
			n := 0
			for i+1+n < len(s) && digit(int(s[i+1+n])) {
				n++
			}
			if n == 0 {
				continue
			}
			p := &branch{place: int(numberIn(s[i+1:]))}
			for i += n; i+1 < len(s) && strings.IndexByte("FfSs", s[i+1]) >= 0; i++ {
				if s[i+1]|32 == 'f' {
					p.first = true
				} else {
					p.last = true
				}
			}
			if p.place >= 1 && p.place <= most { // others are nowhere
				b.add(p)
			}
		case '(':
			p := &branch{}
			p.read(s[i+1:], most)
			b.add(p)
			for open := 1; i+1 < len(s) && open > 0; i++ {
				switch s[i+1] {
				case '(':
					open++
				case ')':
					open--
				}
			}
		case ')':
			return
		}
	}
}

// count sees who is in the parts already, and how much room there is for athlete i.
func (b *branch) count(d *drawing, i int) {
	b.club, b.country, b.space, b.seeded, b.clubSeeded = 0, 0, 0, false, false
	if b.place != 0 {
		w := d.places[b.place]
		if w == 0 {
			b.space = 1
			return
		}
		// Two who have no club are counted as if they were from the same one, as in JudoShiai.
		if b.seeded, b.clubSeeded = d.who[w].Seeding != 0, d.who[w].ClubSeeding != 0; d.who[w].Club == d.who[i].Club {
			b.club = 1
		}
		if d.who[w].Country == d.who[i].Country {
			b.country = 1
		}
		return
	}
	for _, p := range b.parts {
		p.count(d, i)
		b.club, b.country, b.space = b.club+p.club, b.country+p.country, b.space+p.space
		b.seeded, b.clubSeeded, b.first, b.last = b.seeded || p.seeded, b.clubSeeded || p.clubSeeded, b.first || p.first, b.last || p.last
	}
}

// before is less than 0 when b is better than o for an athlete.
func (b *branch) before(o *branch, who *drawnOne) int {
	yes := func(a, b bool) int {
		if a == b {
			return 0
		} else if a {
			return 1
		}
		return -1
	}
	switch {
	case b.space == 0:
		return 1000
	case o == nil:
		return -1
	case o.space == 0:
		return -1000
	case who.Seeding != 0 && b.seeded != o.seeded:
		return yes(b.seeded, o.seeded)
	case b.country != o.country:
		return b.country - o.country
	case b.club != o.club:
		return b.club - o.club
	case who.ClubSeeding != 0 && b.clubSeeded != o.clubSeeded:
		return yes(b.clubSeeded, o.clubSeeded)
	}
	return o.space - b.space
}

// bestOf takes one of the best parts, and one of the best in that, until there is a place. 0: there is no room.
func (d *drawing) bestOf(parts []*branch, i int) int {
	who := &d.who[i]
	var best *branch
	for _, p := range parts {
		if p.before(best, who) < 0 {
			best = p
		}
	}
	if best == nil {
		return 0
	}
	last, first, country, club := 0, 0, 0, 0
	for _, p := range parts {
		if p.last && who.Seeding != 0 {
			last++
		}
		if p.place == 0 {
			continue
		}
		if p.place < len(d.who) { // JudoShiai takes the number of the place for that of an athlete here
			if o := d.who[p.place]; who.Country != "" && o.Country == who.Country {
				country++
			}
			if o := d.who[p.place]; who.Club != "" && o.Club == who.Club {
				club++
			}
		}
		if p.first {
			first++
		}
	}
	if club >= 2 {
		country = club
	}
	var among []*branch
	for _, p := range parts {
		if p.before(best, who) == 0 && p.space > 0 && (last == 0 || who.Seeding == 0 || p.last) && (first == 0 || country < 2 || who.Seeding != 0 || p.first) {
			among = append(among, p)
		}
	}
	if len(among) == 0 {
		for _, p := range parts {
			if p.space > 0 {
				among = append(among, p)
			}
		}
	}
	p := among[d.dice(20)%len(among)]
	if p.place == 0 {
		return d.bestOf(p.parts, i)
	}
	return p.place
}

// inOwn finds a place in a system of one's own.
func (d *drawing) inOwn(i int) int {
	parts := d.own.branches()
	for _, p := range parts {
		p.count(d, i)
	}
	if at := d.bestOf(parts, i); at != 0 {
		return at
	}
	d.dice(len(d.places) - 1) // and does not use it, as JudoShiai
	return d.bestPlace(i, d.avoidOwn(i), func(at int) bool { return !d.first || at < len(d.who) })
}

// avoidOwn tells how bad every place is: the sooner one meets somebody from the same club or country, the worse.
func (d *drawing) avoidOwn(i int) []int {
	bad, far := make([]int, len(d.places)), d.own.distances()
	for at := 1; at < len(d.places); at++ {
		for other, w := range d.places {
			if d.places[at] != 0 || w == 0 || other == at {
				continue
			}
			same := d.mates(w, i)
			if same == 0 {
				continue
			}
			v := binary.OnesCount(uint(same)) //nolint:gosec // two bits
			if d.who[w].Seeding != 0 {
				v++
			}
			if n := far[at][other]; n > 0 {
				bad[at] += v * 16 / n
			} else {
				bad[at] += v * 32
			}
		}
	}
	return bad
}

// distances are how many matches there are until two places meet, if both of them win. 0: in the first one, or never.
func (s *ownSystem) distances() [][]int {
	way := make([][]int32, s.max+1)
	for at := 1; at <= s.max; at++ {
		now := ownSide{kind: fromPlace, number: int32(at)} //nolint:gosec // at most 128
		for {
			n := slices.IndexFunc(s.fights, func(f [2]ownSide) bool {
				return slices.ContainsFunc(f[:], func(c ownSide) bool {
					return c.kind == now.kind && c.number == now.number && c.before[0] == 0 && (now.pos == 0 || c.pos == now.pos)
				})
			}) + 1
			if n == 0 || len(way[at]) == 16 {
				break
			}
			now = ownSide{kind: fromMatch, number: int32(n), pos: 1}                                                         //nolint:gosec // at most 512
			if p := slices.IndexFunc(s.pools, func(p ownPool) bool { return slices.Contains(p.fights, int32(n)) }); p >= 0 { //nolint:gosec // at most 512
				n, now = int(s.pools[p].fights[0]), ownSide{kind: fromPool, number: int32(p + 1), pos: 1}
			}
			way[at] = append(way[at], int32(n)) //nolint:gosec // at most 512
		}
	}
	far := make([][]int, s.max+1)
	for a := range far {
		far[a] = make([]int, s.max+1)
		for b := range far[a] {
			if i := slices.IndexFunc(way[a], func(n int32) bool { return slices.Contains(way[b], n) }); a != b && i >= 0 {
				far[a][b] = i + slices.Index(way[b], way[a][i])
			}
		}
	}
	return far
}

/* the matches */

// ownPoolNow is how it stands in one of the pools. Everything is in the order of its members.
type ownPoolNow struct {
	who                   []int32 // 0 when not known
	wins, points, seconds []int32
	all                   []bool // out for hansoku-make, but with every match fought
	beat                  [][]bool
	place                 []int // who is first, second and so on
	tie                   []bool
	finished              bool
}

// at is who came at a place, from 1.
func (p *ownPoolNow) at(place int32) int32 {
	if !p.finished || place < 1 || int(place) > len(p.place) {
		return 0
	}
	return p.who[p.place[place-1]]
}

type ownPairNow struct {
	finished      bool
	winner, loser int32
	spare         int32 // the match that is not needed
}

func (p ownPairNow) at(place int32) int32 {
	if place == 1 {
		return p.winner
	}
	return p.loser
}

// ownNow is how a category in a system of one's own stands.
type ownNow struct {
	book
	k     Category
	m     []fight // by number
	pools []ownPoolNow
	pairs []ownPairNow
}

func (b book) ownNow(k Category, fights []fight) *ownNow {
	s := k.written
	o := &ownNow{book: b, k: k, m: make([]fight, len(s.fights)+1)}
	for i := range o.m {
		o.m[i].category, o.m[i].number = k.Index, int32(i) //nolint:gosec // at most 512
	}
	for _, f := range fights {
		if f.category == k.Index && f.number > 0 && int(f.number) < len(o.m) {
			o.m[f.number] = f
		}
	}
	for _, p := range s.pairs {
		o.pairs = append(o.pairs, o.pair(p))
	}
	stop := false
	for _, p := range s.pools {
		if stop { // deviation D-199: the pools after one that is not finished
			o.pools = append(o.pools, o.members(p))
			continue
		}
		now := o.members(p)
		o.count(p, &now)
		stop = b.faults && !now.finished && !slices.Contains(now.tie, true)
		o.pools = append(o.pools, now)
	}
	return o
}

func (o *ownNow) pair(p ownPair) (now ownPairNow) {
	var won [2]int
	now.spare = p.fights[2]
	for _, n := range p.fights {
		switch f := o.m[n]; {
		case f.bluePoints > f.whitePoints:
			won[0]++
		case f.whitePoints > f.bluePoints:
			won[1]++
		default:
			now.spare = n
		}
	}
	first := o.m[p.fights[0]]
	if won[0] >= 2 {
		now.finished, now.winner, now.loser = true, first.blue, first.white
	} else if won[1] >= 2 {
		now.finished, now.winner, now.loser = true, first.white, first.blue
	}
	return now
}

func (o *ownNow) members(p ownPool) ownPoolNow {
	n := len(p.members)
	now := ownPoolNow{who: make([]int32, n), wins: make([]int32, n), points: make([]int32, n), seconds: make([]int32, n), all: make([]bool, n), tie: make([]bool, n), beat: make([][]bool, n)}
	for i, c := range p.members {
		now.beat[i] = make([]bool, n)
		among := p.fights
		if c.kind == fromPlace { // in any match
			among = make([]int32, len(o.m)-1)
			for i := range among {
				among[i] = int32(i + 1) //nolint:gosec // at most 512
			}
		}
		for _, n := range among {
			if side := slices.Index(o.k.written.fights[n-1][:], c); side >= 0 {
				if who := [2]int32{o.m[n].blue, o.m[n].white}[side]; who >= realPerson {
					now.who[i] = who
				}
				break
			}
		}
	}
	return now
}

func (o *ownNow) count(p ownPool, now *ownPoolNow) {
	void := map[int32]bool{} // the matches of someone who is out count only if all were fought
	for i, who := range now.who {
		if who == 0 || !o.out(who) {
			continue
		}
		in := func(f fight) bool { return f.blue == who || f.white == who }
		now.all[i] = !slices.ContainsFunc(p.fights, func(n int32) bool { return in(o.m[n]) && !o.m[n].fought() })
		for _, n := range p.fights {
			void[n] = void[n] || !now.all[i] && in(o.m[n])
		}
	}
	keep, team := o.is("KeepLosersPoints"), o.k.Deleted&TeamEvent != 0
	now.finished = true
	for _, n := range p.fights {
		f := o.m[n]
		blue, white := slices.Index(now.who, f.blue), slices.Index(now.who, f.white)
		if void[n] || blue < 0 || white < 0 {
			continue
		}
		if !f.fought() {
			now.finished = false
		}
		if f.bluePoints == f.whitePoints {
			continue
		}
		win, lose, points := blue, white, f.bluePoints
		if !f.blueWon() {
			win, lose, points = white, blue, f.whitePoints
		}
		now.wins[win]++
		now.beat[win][lose], now.beat[lose][win] = true, false
		switch {
		case team:
			now.points[win] += points
			continue
		case keep:
			now.points[blue] += o.worth(orScore(f.bluePoints, f.blueScore), o.k.Name)
			now.points[white] += o.worth(orScore(f.whitePoints, f.whiteScore), o.k.Name)
		default:
			now.points[win] += o.worth(points, o.k.Name)
		}
		now.seconds[win] += f.seconds
	}
	if now.finished {
		o.rank(now)
	}
}

// rank puts a pool in order: wins, points, their own match. Three who beat each other are set apart by time and weight.
func (o *ownNow) rank(p *ownPoolNow) {
	n := len(p.who)
	p.place = make([]int, n)
	for i := range p.place {
		p.place[i] = i
	}
	for range n {
		for j := range n - 1 {
			x, y := p.place[j], p.place[j+1]
			if p.who[x] == 0 || o.out(p.who[x]) && !p.all[x] || p.wins[x] < p.wins[y] ||
				p.wins[x] == p.wins[y] && (p.points[x] < p.points[y] || p.points[x] == p.points[y] && p.beat[y][x]) {
				p.place[j], p.place[j+1] = y, x
			}
		}
	}
	for i := 0; i < n-2; i++ {
		three := p.place[i : i+3]
		x, y, z := three[0], three[1], three[2]
		if p.wins[x] != p.wins[y] || p.wins[y] != p.wins[z] || p.points[x] != p.points[y] || p.points[y] != p.points[z] ||
			p.beat[x][y] != p.beat[y][z] || p.beat[y][z] != p.beat[z][x] {
			continue
		}
		weight := func(at int) int32 {
			if a := o.athlete(p.who[at]); a != nil {
				return a.Weight
			}
			return 0
		}
		if o.is("Resolve3WayTiesByTime") && p.apart(three, func(at int) int32 { return p.seconds[at] }, o.faults) ||
			o.is("Resolve3WayTiesByWeights") && p.apart(three, weight, o.faults) {
			continue
		}
		p.tie[three[0]], p.tie[three[1]], p.tie[three[2]] = true, true, true
		p.finished = false
		return
	}
}

// apart puts three in order, the lowest first, and tells whether they are not all alike.
func (p *ownPoolNow) apart(three []int, by func(at int) int32, faults bool) bool {
	a, b, c := by(three[0]), by(three[1]), by(three[2])
	if a == b && b == c {
		return false
	}
	if faults && b < a && b < c && a != c { // deviation D-200: the second one is the lowest
		if c < a {
			three[0], three[1] = three[1], three[0]
			return true
		}
		return false
	}
	slices.SortStableFunc(three, func(x, y int) int {
		switch {
		case by(x) != by(y):
			return int(by(x)) - int(by(y))
		case p.beat[y][x]:
			return 1
		}
		return -1
	})
	return true
}

// ends are who comes where, as the system tells. 0: not known yet.
func (o *ownNow) ends() (list []SheetEnd) {
	for i, p := range o.k.written.places {
		e, pos := SheetEnd{Place: i + 1}, p.pos
		if p.counts != 0 {
			e.Place = int(p.counts)
		}
		if o.faults { // deviation D-201: what the system says about the place in a pool or a pair
			pos = int32(i) + 1 //nolint:gosec // at most 16
		}
		switch p.kind {
		case fromMatch:
			e.Who = o.won(o.m[p.number], p.pos == 1)
		case fromPool:
			e.Who = o.pools[p.number-1].at(pos)
		case fromPair:
			if q := o.pairs[p.number-1]; q.finished {
				e.Who = q.at(pos)
			}
		}
		if e.Who < realPerson {
			e.Who = 0
		}
		list = append(list, e)
	}
	return list
}

// won is the winner of a match, or the loser.
func (o *ownNow) won(f fight, winner bool) int32 {
	blue := true // is the winner
	switch {
	case f.bluePoints > f.whitePoints:
	case f.whitePoints > f.bluePoints, f.blue == bye:
		blue = false
	case f.white == bye:
	case o.out(f.blue):
		blue = false
	case o.out(f.white):
	default:
		return 0
	}
	if blue == winner {
		return f.blue
	}
	return f.white
}

// tied tells if three are equal in one of the pools.
func (o *ownNow) tied() bool {
	return slices.ContainsFunc(o.pools, func(p ownPoolNow) bool { return slices.Contains(p.tie, true) })
}

// feedOwn lets everybody go on to the next match.
func (d *desk) feedOwn(c Category) {
	s, now := c.written, d.ownNow(c, d.fights)
	k := &knock{desk: d, c: c, m: now.m}
	at := make([]int, len(k.m))
	for i, f := range d.fights {
		if f.category == c.Index && f.number > 0 && int(f.number) < len(k.m) {
			at[f.number] = i + 1
		}
	}
	before := slices.Clone(k.m)
	for _, p := range now.pairs {
		if p.finished && at[p.spare] > 0 {
			k.m[p.spare].comment = isWaiting
		}
	}
	for i := 1; i < len(k.m); i++ {
		f := &k.m[i]
		f.category, f.number = c.Index, int32(i) //nolint:gosec // at most 512
		name := "Match " + c.Name + ":" + strconv.Itoa(i)
		points := func() string {
			return " (" + d.pointsText(f.bluePoints, c.Name) + "-" + d.pointsText(f.whitePoints, c.Name) + ")"
		}
		for side, from := range s.fights[i-1] {
			who := [2]*int32{&f.blue, &f.white}[side]
			if d.faults && side == inWhite && from.kind != fromMatch && from.kind != fromPool {
				// deviation D-202: whether the other one comes from a best of three decides for this one
				if s.fights[i-1][inBlue].kind != fromPair {
					continue
				}
				if *who = 0; int(from.number) <= len(now.pairs) && now.pairs[from.number-1].finished {
					*who = now.pairs[from.number-1].at(from.pos)
				}
				continue
			}
			next, known := int32(0), false
			switch from.kind {
			case fromPlace:
				continue
			case fromMatch:
				if known = k.decided(int(from.number)); known {
					n, lost := k.back(from)
					if next = k.winner(n); lost {
						next = k.loser(n)
					}
					if k.isOut(next) && lost && !f.fought() {
						next = bye
					}
				}
			case fromPool:
				p := now.pools[from.number-1]
				known, next = p.finished, p.at(from.pos)
			case fromPair:
				if known = now.pairs[from.number-1].finished; known {
					next = now.pairs[from.number-1].at(from.pos)
				}
			}
			if d.faults && from.kind != fromMatch { // deviation D-203: a match that was fought by another one
				*who = next
				continue
			}
			switch {
			case *who == 0 || *who == next:
			case known && f.fought() && (side == inBlue || f.whitePoints != 0 || !d.faults): // deviation D-204
				d.warn(name+points(), "canceled")
				f.bluePoints, f.whitePoints = 0, 0
			case known:
			case f.fought():
				d.warn(name+points(), "canceled")
				if !d.faults {
					f.bluePoints, f.whitePoints = 0, 0
				}
			default:
				d.warn(name, "changed")
			}
			*who = next
		}
	}
	for i := 1; i < len(k.m); i++ {
		if at[i] > 0 {
			d.fights[at[i]-1] = k.m[i]
		} else {
			d.add(c, k.m[i])
		}
	}
	for i := 1; i < len(k.m); i++ {
		if at[i] > 0 {
			d.met(c, before[i], k.m[i])
		}
	}
}

// back follows somebody through the matches before: to the match that counts, and whether it is its loser.
func (k *knock) back(from ownSide) (n int, loser bool) {
	n, pos := int(from.number), from.pos
	for _, next := range from.before {
		if next == 0 || !k.decided(n) {
			break
		}
		side := inBlue
		if (k.winner(n) == k.m[n].blue) != (pos == 1) {
			side = inWhite
		}
		c := k.c.written.fights[n-1][side]
		if c.kind != fromMatch { // there is none before (deviation D-198)
			return 0, false
		}
		n, pos = int(c.number), int32(next)
	}
	return n, pos == 2
}
