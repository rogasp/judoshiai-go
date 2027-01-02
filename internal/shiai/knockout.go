// SPDX-License-Identifier: GPL-3.0-or-later
// Follows matches.c and match-data.c in JudoShiai, see NOTICE.

package shiai

import (
	"strconv"
)

// The rounds, as JudoShiai counts them: a kind, a number, and which half of the tree.
const (
	roundTypes      = 0xf00
	roundRobin      = 0x100
	roundRepechage  = 0x200
	roundSemifinal  = 0x300
	roundBronze     = 0x400
	roundSilver     = 0x500
	roundFinal      = 0x600
	roundUpper      = 0x1000
	roundLower      = 0x2000
	roundTypeNumber = 0x0fff
)

func robin(round int32) bool { return round&roundTypes == roundRobin }

// level is what the rounds are ordered by: the halves are alike.
func level(round int32) int32 { return round & roundTypeNumber }

// What a match decides, as the boards are told.
const (
	flagSemifinalA = 0x20
	flagSemifinalB = 0x40
	flagBronzeA    = 0x80
	flagBronzeB    = 0x100
	flagGold       = 0x200
	flagSilver     = 0x400
	flagRepechage  = 0x8000
)

// The kinds of repechage that are not like the others.
const (
	tableDouble          = 0
	tableSwedishDouble   = 1
	tableSwedishDirect   = 2
	tableEstonian        = 3
	tableNone            = 4
	tableSwedishSingle   = 5
	tableSpanishDouble   = 6
	tableSpanishSimple   = 8
	tableModified        = 9
	tableDoubleOneBronze = 10
	tableDoubleLost      = 11
	tableBritish         = 12
	tableDanish          = 13
	tableOneBronze       = 14
	tableGerman          = 15
)

// tree is the knockout a category is drawn as, nil for pools.
func (k Category) tree() *tree {
	if size := k.System - knockout; size >= 0 && size < 5 && k.Table >= 0 && int(k.Table) < len(trees) {
		return trees[k.Table][size]
	}
	return nil
}

func (k Category) round(number int32) int32 {
	if number == 0 || k.System == 0 || k.Count == 0 || k.System == systemCustom { // JudoShiai does not say either
		return 0
	}
	if t := k.tree(); t != nil {
		if int(number) < len(t.rounds) {
			return t.rounds[number]
		}
		return 0
	}
	switch after := number - inPools(k.System, k.Count); {
	case after > 0 && k.System == systemTwoPools:
		return [...]int32{roundSemifinal | roundUpper, roundSemifinal | roundLower, roundFinal, 0}[min(after-1, 3)]
	case after == 1 && k.System == systemTwoPools3:
		return roundBronze
	case after == 2 && k.System == systemTwoPools3:
		return roundFinal
	}
	return roundRobin + number
}

// decides tells whether a match is about a medal, the final, or in the repechage.
func (k Category) decides(number int32) int32 {
	if t := k.tree(); t != nil {
		final, n := t.medals[2], int(number)
		switch {
		case k.Table == tableModified:
			switch n {
			case t.medals[1]:
				return flagSilver
			case final:
				return flagGold
			}
			return 0
		case n == t.medals[0]:
			return flagBronzeA
		case n == t.medals[1]:
			return flagBronzeB
		case n == final:
			return flagGold
		case n == t.from[final][0]:
			return flagSemifinalA
		case n == t.from[final][1]:
			return flagSemifinalB
		case k.repechage(number):
			return flagRepechage
		}
		return 0
	}
	after := number - inPools(k.System, k.Count)
	switch {
	case k.System == systemTwoPools && after >= 1 && after <= 3:
		return [...]int32{flagSemifinalA, flagSemifinalB, flagGold}[after-1]
	case k.System == systemTwoPools3 && after >= 1 && after <= 2:
		return [...]int32{flagBronzeA, flagGold}[after-1]
	}
	return 0
}

func (b book) decides(f fight) int32 {
	if k := b.cat(f.category); k != nil {
		return k.decides(b.inDraw(f))
	}
	return 0
}

// inDraw is the number that tells whether a match is a final and so on.
//
// deviation D-182: JudoShiai looks at the number of the weight class, so that the third class can be a final.
func (b book) inDraw(f fight) int32 {
	if b.faults {
		return f.number
	}
	return f.bout()
}

// repechage tells whether a match leads to one for bronze, by winning only.
func (k Category) repechage(number int32) bool {
	t := k.tree()
	if t == nil {
		return false
	}
	n, a, b := int(number), t.medals[0], t.medals[1]
	if n == a || n == b {
		return false
	}
	if k.Table == tableDoubleLost {
		if t.from[a][0] < t.from[a][1] {
			a, b = t.from[a][1], t.from[b][1]
		} else {
			a, b = t.from[a][0], t.from[b][0]
		}
	}
	var leads func(to int) bool
	leads = func(to int) bool {
		return to > 0 && n > 0 && (to == n || leads(t.from[to][0]) || leads(t.from[to][1]))
	}
	return leads(a) || leads(b)
}

/* who goes on to which match */

// settle does what a result brings with it.
func (k *desk) settle(c Category) {
	switch {
	case !c.ours():
	case c.written != nil:
		k.feedOwn(c)
	case c.pools() == 1:
		k.third(c)
	case c.pools() > 1:
		k.afterPools(c)
	default:
		k.feed(c)
	}
}

// third is the last match of two who meet three times. It is not needed when the same one has won both.
func (k *desk) third(c Category) {
	if c.Count != 2 || k.matches(c.System, 2) != 3 {
		return
	}
	first, third := k.fight(c.Index, 1), k.fight(c.Index, 3)
	if first == nil || third == nil {
		return
	}
	was := *third
	if k.twoIsEnough(k.standing(c, k.fights)) {
		third.blue, third.white = bye, bye
	} else {
		third.blue, third.white = first.blue, first.white
	}
	k.met(c, was, *third)
}

// put writes a match. One that was there keeps its place in the order, and the mat it was moved to.
func (k *desk) put(c Category, f fight) {
	is := k.fight(f.category, f.number)
	if is == nil {
		k.add(c, f)
		return
	}
	was := *is
	is.blue, is.white, is.blueScore, is.whiteScore, is.bluePoints, is.whitePoints, is.seconds, is.deleted =
		f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.deleted
	k.met(c, was, *is)
}

// goesOn is who has won, in the matches after the pools: the first one also when there is nobody to meet.
func (f fight) goesOn() int32 {
	if !f.fought() && f.blue != bye && f.white != bye {
		return 0
	}
	if f.blueWon() || f.white == bye {
		return f.blue
	}
	return f.white
}

// afterPools makes the matches of the best in each pool.
func (k *desk) afterPools(c Category) {
	p := k.standing(c, k.fights)
	if p.who[1] == nil {
		return
	}
	pairs, tie := k.pairs(c.System, p.n), false
	parts := p.parts(c.pools())
	places, done := make([][poolRows]int, len(parts)), make([]bool, len(parts))
	for i, of := range parts {
		var same bool
		places[i], same, done[i] = k.inPart(p, of, pairs)
		tie = tie || same && done[i]
	}
	// best is who came first or second in a pool, nobody when that one is out.
	best := func(pool, place int) int32 {
		w := p.who[places[pool][place]]
		switch {
		case !done[pool] || w == nil:
			return 0
		case w.Deleted&HansokuMake != 0:
			return bye
		}
		return w.Index
	}
	n := p.matches
	match := func(after int32, blue, white int32) {
		if !p.fights[n+after].fought() {
			k.put(c, fight{category: c.Index, number: n + after, blue: blue, white: white})
		}
	}
	switch c.System {
	case systemTwoPools2:
		k.lastFour(c, p, places, done[0] && done[1] && !tie)
	case systemTwoPools3:
		match(1, best(0, 2), best(1, 2))
		match(2, best(0, 1), best(1, 1))
	default:
		for i := range parts {
			other := len(parts) - i - 1
			if tie {
				match(int32(i)+1, 0, 0) //nolint:gosec // at most 4
			} else {
				match(int32(i)+1, best(i, 1), best(other, 2)) //nolint:gosec // at most 4
			}
		}
		after := func(i int32) int32 { return p.fights[n+i].goesOn() }
		if len(parts) == 4 {
			match(5, after(1), after(2))
			match(6, after(3), after(4))
			match(7, after(5), after(6))
		} else {
			match(3, after(1), after(2))
		}
	}
}

// lastFour are the matches of the pool of the four best. Those who have met already can take the result along.
func (k *desk) lastFour(c Category, p *pool, places [][poolRows]int, known bool) {
	for i := int32(1); i <= 6; i++ {
		if p.fights[p.matches+i].fought() {
			return
		}
	}
	who := [5]*Person{nil, p.who[places[0][2]], p.who[places[0][1]], p.who[places[1][1]], p.who[places[1][2]]}
	for i, pair := range pools[4] {
		f := fight{category: c.Index, number: p.matches + int32(i) + 1} //nolint:gosec // at most 6
		if blue, white := who[pair[0]], who[pair[1]]; known && blue != nil && white != nil {
			f.blue, f.white = blue.Index, white.Index
			if k.isFor("DPool2CarriedForwardPoints", c.Name) {
				for _, m := range p.fights[1 : p.matches+1] {
					if m.blue == f.white && m.white == f.blue {
						m.blueScore, m.whiteScore, m.bluePoints, m.whitePoints = m.whiteScore, m.blueScore, m.whitePoints, m.bluePoints
					} else if m.blue != f.blue || m.white != f.white {
						continue
					}
					f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds = m.blueScore, m.whiteScore, m.bluePoints, m.whitePoints, m.seconds
				}
			}
		}
		k.put(c, f)
	}
}

// knock is a knockout while it is worked out. Matches are counted from 1; one with a minus means its loser.
type knock struct {
	*desk
	c Category
	t *tree
	m []fight
}

func (k *knock) isOut(who int32) bool { return who >= realPerson && k.out(who) }

func abs(n int) int { return max(n, -n) }

func (k *knock) decided(n int) bool {
	f := k.m[abs(n)]
	return f.fought() || f.blue == bye || f.white == bye || k.isOut(f.blue) || k.isOut(f.white)
}

func (k *knock) winner(n int) int32 {
	f := k.m[abs(n)]
	x, y := k.isOut(f.blue), k.isOut(f.white)
	switch {
	case f.bluePoints > f.whitePoints:
		return f.blue
	case f.whitePoints > f.bluePoints:
		return f.white
	case x && y:
		return bye
	case x:
		return f.white
	case y:
		return f.blue
	case f.blue == bye:
		return f.white
	case f.white == bye:
		return f.blue
	case f.bothOut():
		return bye
	}
	return 0
}

func (k *knock) loser(n int) int32 {
	f := k.m[abs(n)]
	x, y := k.isOut(f.blue), k.isOut(f.white)
	switch {
	case f.bluePoints > f.whitePoints:
		return f.white
	case f.whitePoints > f.bluePoints:
		return f.blue
	case f.blue == bye || f.white == bye, x && y:
		return bye
	case x:
		return f.blue
	case y:
		return f.white
	case f.bothOut():
		return bye
	}
	return 0
}

// bothOut is a match that nobody won.
func (f fight) bothOut() bool { return f.bluePoints == pointsDraw && f.whitePoints == pointsDraw }

// before are the matches that the winner and the loser of a match came from.
func (k *knock) before(n int) (winner, loser int) {
	f, from := k.m[abs(n)], k.t.from[abs(n)]
	first := f.blueWon() || f.white == bye
	if n > 0 && !first && !(f.whitePoints > f.bluePoints) && f.blue != bye {
		first = k.isOut(f.white)
	}
	if first {
		return from[0], from[1]
	}
	return from[1], from[0]
}

// last is the match that the winner of n was in before that. For a loser it is the one he came from.
func (k *knock) last(n int) int {
	if n < 0 {
		if k.m[-n].blueWon() {
			return k.t.from[-n][1]
		}
		return k.t.from[-n][0]
	}
	w, _ := k.before(n)
	return w
}

const (
	inBlue  = 0
	inWhite = 1
)

// send puts someone in a match. If another one was there and it has been fought, that is undone.
func (k *knock) send(to, side int, who int32) {
	f := &k.m[to]
	at := [2]*int32{&f.blue, &f.white}[side]
	if f.fought() && *at != who {
		k.warn("Match #"+strconv.Itoa(to)+" ("+strconv.Itoa(int(f.bluePoints))+"-"+strconv.Itoa(int(f.whitePoints))+")", "canceled")
		f.bluePoints, f.whitePoints = 0, 0
	}
	*at = who
}

// warn tells that a match was changed by the result of another one.
func (k *desk) warn(match, what string) { k.told = append(k.told, match+" "+what+"!") }

// chain sends those who lost to the winner of a match, and to whoever that one beat, to their matches: the last
// first. Each is a match and a side.
func (k *knock) chain(p int, to ...[2]int) {
	for i, t := range to {
		if i > 0 {
			p = k.last(p)
		}
		k.send(t[0], t[1], k.loser(p))
	}
}

// catchUp fills the repechage of those tables where it is not known until late who will be in it.
func (k *knock) catchUp() {
	size := int(k.c.System - knockout)
	if size == 0 {
		return
	}
	// n is the first match of the round with eight left, or four for the single ones, and the matches after the
	// tree starts at after.
	places := 8 << size
	eight, four, after := places-7, places-3, places-1
	switch k.c.Table {
	case tableSwedishSingle:
		for i := range 2 {
			if !k.decided(four + i) {
				continue
			}
			p, to := k.last(four+i), [][2]int{}
			for n := after + 2*(size-1) + i; n > after+1; n -= 2 {
				to = append(to, [2]int{n, inWhite})
			}
			k.chain(p, append(to, [2]int{after + i, inWhite}, [2]int{after + i, inBlue})...)
		}
	case tableSpanishSimple:
		for i := range 2 {
			if k.decided(four + i) {
				k.chain(k.last(four+i), [2]int{after + i, inWhite}, [2]int{after + i, inBlue})
			}
		}
	case tableDanish:
		for i := range 4 {
			if k.decided(eight + i) {
				k.danish(size, eight+i, i)
			}
		}
	case tableDouble, tableSwedishDouble, tableDoubleOneBronze:
		for i := range 4 {
			if !k.decided(eight + i) {
				continue
			}
			first, to := after-2+i, [][2]int{}
			for n := first + 4*(size-1); n > first; n -= 4 {
				to = append(to, [2]int{n, inWhite})
			}
			k.chain(eight+i, append(to, [2]int{first, inWhite}, [2]int{first, inBlue})...)
		}
	}
}

// danish sends everyone who lost to one of the last eight to the other half of the repechage.
func (k *knock) danish(size, n, i int) {
	w, l := k.before(n)
	switch size {
	case 1:
		k.send(15+i, inBlue, k.loser(w))
		k.send([4]int{17, 18, 15, 16}[i], inWhite, k.loser(l))
	case 2:
		a, b := 31+i*2, 35+i*2
		if i > 1 {
			b = 31 + (i-2)*2
		}
		ww, wl := k.before(w)
		lw, ll := k.before(l)
		k.send(a+8, inWhite, k.loser(w))
		k.send(b+9, inWhite, k.loser(l))
		k.send(a, inBlue, k.loser(ww))
		k.send(b, inWhite, k.loser(wl))
		k.send(b+1, inWhite, k.loser(lw))
		k.send(a+1, inBlue, k.loser(ll))
	case 3:
		a, b, c, d := 63+i*4, 71+i*4, 103+i*2, 107+i*2
		if i > 1 {
			b, d = 63+(i-2)*4, 103+(i-2)*2
		}
		ww, wl := k.before(w)
		lw, ll := k.before(l)
		www, wwl := k.before(ww)
		wlw, wll := k.before(wl)
		lww, lwl := k.before(lw)
		llw, lll := k.before(ll)
		k.send(c, inWhite, k.loser(w))
		k.send(d+1, inWhite, k.loser(l))
		k.send(a+16, inWhite, k.loser(ww))
		k.send(b+17, inWhite, k.loser(wl))
		k.send(b+19, inWhite, k.loser(lw))
		k.send(a+18, inWhite, k.loser(ll))
		k.send(a, inBlue, k.loser(www))
		k.send(b, inWhite, k.loser(wwl))
		k.send(b+1, inWhite, k.loser(wlw))
		k.send(a+1, inBlue, k.loser(wll))
		k.send(b+2, inWhite, k.loser(lww))
		k.send(a+2, inBlue, k.loser(lwl))
		k.send(a+3, inBlue, k.loser(llw))
		k.send(b+3, inWhite, k.loser(lll))
	}
}

// feed lets winners and losers go on. It goes through the matches once, from the first to the last, as JudoShiai
// does: what follows of what follows comes with the next change.
func (d *desk) feed(c Category) {
	t := c.tree()
	k := &knock{desk: d, c: c, t: t, m: make([]fight, len(t.from))}
	at := make([]int, len(t.from))
	for i, f := range d.fights {
		if f.category == c.Index && f.number > 0 && int(f.number) < len(k.m) {
			k.m[f.number], at[f.number] = f, i+1
		}
	}
	k.catchUp()
	for i := 1; i < len(k.m); i++ {
		f := &k.m[i]
		f.category, f.number = c.Index, int32(i) //nolint:gosec // at most 147
		name := "Match " + c.Name + ":" + strconv.Itoa(i)
		points := func() string {
			return " (" + d.pointsText(f.bluePoints, c.Name) + "-" + d.pointsText(f.whitePoints, c.Name) + ")"
		}
		for side, from := range t.from[i] {
			who := [2]*int32{&f.blue, &f.white}[side]
			switch {
			case from == 0:
			case k.decided(from):
				next := k.winner(from)
				if from < 0 {
					next = k.loser(from)
				}
				if *who != 0 && *who != next && f.fought() {
					d.warn(name+points(), "canceled")
					f.bluePoints, f.whitePoints = 0, 0
				}
				*who = next
				if from < 0 && k.isOut(next) && !f.fought() || next == 0 && k.m[abs(from)].bothOut() {
					*who = bye
				}
			case *who != 0:
				if f.fought() {
					d.warn(name+points(), "canceled")
				} else {
					d.warn(name, "changed")
				}
				*who = 0
			}
		}
	}
	var changed [][2]fight
	for i := 1; i < len(k.m); i++ {
		if at[i] > 0 {
			changed = append(changed, [2]fight{d.fights[at[i]-1], k.m[i]})
			d.fights[at[i]-1] = k.m[i]
		} else {
			d.add(c, k.m[i])
		}
	}
	for _, f := range changed {
		d.met(c, f[0], f[1])
	}
}

/* places */

// tied tells whether three are equal in a pool where all is fought.
func (b book) tied(k Category) bool {
	if k.written != nil {
		return b.ownNow(k, b.fights).tied()
	}
	if !k.ours() || k.pools() == 0 {
		return false
	}
	p := b.standing(k, b.fights)
	if k.pools() == 1 {
		return p.tie[0]
	}
	for _, of := range p.parts(k.pools()) {
		if _, tie, done := b.inPart(p, of, b.pairs(k.System, p.n)); tie && done {
			return true
		}
	}
	return false
}

// order is who comes where in a drawn category.
func (b book) order(k Category) []SheetEnd {
	if b.said != nil {
		return b.said[k.Index]
	}
	if k.pools() == 1 {
		s, _ := b.sheet(k)
		return s.Order
	}
	if k.System == systemTwoPools2 {
		return b.inOrder(b.lastPool(k, b.fights), k.Name)
	}
	list, m := b.medals(k, b.fights)
	if k.written != nil {
		return list
	}
	if t := k.Table; k.tree() != nil && t != tableSpanishDouble && t != tableDoubleOneBronze && t != tableOneBronze {
		b.nobodyWon(k, m, list)
	}
	return known(list)
}

// medals are who comes where after the last matches, those who are known, and the matches by number.
func (b book) medals(k Category, fights []fight) (list []SheetEnd, m map[int]fight) {
	t := k.tree()
	if k.written != nil {
		return b.ownNow(k, fights).ends(), map[int]fight{}
	}
	m = map[int]fight{}
	for _, f := range fights {
		if f.category == k.Index {
			m[int(f.number)] = f
		}
	}
	won := func(n int) int32 {
		if f := m[n]; f.blueWon() || f.white == bye {
			return f.blue
		} else if f.whitePoints > f.bluePoints || f.blue == bye {
			return f.white
		}
		return 0
	}
	lost := func(n int) int32 {
		if f := m[n]; f.blueWon() || f.white == bye {
			return f.white
		} else if f.whitePoints > f.bluePoints || f.blue == bye {
			return f.blue
		}
		return 0
	}
	add := func(place int, who int32) { list = append(list, SheetEnd{place, who}) }
	if t == nil {
		// The one who did not win a semifinal is third, also when it was not fought.
		other := func(n int) int32 {
			if m[n].blueWon() {
				return m[n].white
			}
			return m[n].blue
		}
		n := int(inPools(k.System, k.Count))
		switch k.System {
		case systemTwoPools:
			add(1, won(n+3))
			add(2, lost(n+3))
			add(3, other(n+1))
			add(3, other(n+2))
		case systemFourPools:
			add(1, won(n+7))
			add(2, lost(n+7))
			add(3, other(n+5))
			add(3, other(n+6))
		case systemTwoPools3:
			third := m[n+1].white
			if m[n+1].blueWon() {
				third = m[n+1].blue
			}
			add(1, won(n+2))
			add(2, lost(n+2))
			add(3, third)
		}
		return list, m
	}
	// The loser of a match that was won by points, for the places after the medals.
	beaten := func(n int) int32 {
		if m[n].bluePoints == m[n].whitePoints || lost(n) == bye {
			return 0
		}
		return lost(n)
	}
	from := func(n, side int) int { return abs(t.from[abs(n)][side]) }
	a, c, final := t.medals[0], t.medals[1], t.medals[2]
	switch k.Table {
	case tableModified:
		add(1, won(final))
		add(2, won(c))
		add(3, lost(c))
		return list, m
	case tableDoubleLost:
		add(1, won(final))
		add(2, lost(final))
		add(3, lost(a))
		add(3, lost(c))
		later := func(n int) int { return max(t.from[n][0], t.from[n][1]) }
		add(5, lost(later(a)))
		add(5, lost(later(c)))
		add(7, lost(abs(t.from[later(a)][0])))
		add(7, lost(abs(t.from[later(c)][0])))
	case tableNone: // deviation D-93: on a sheet for 33 to 64 JudoShiai has the two from the final as third too
		add(1, won(final))
		add(2, lost(final))
		add(3, lost(from(final, 0)))
		add(3, lost(from(final, 1)))
	case tableDoubleOneBronze, tableOneBronze:
		add(1, won(final))
		add(2, lost(final))
		add(3, won(a))
		add(4, beaten(a))
		add(5, beaten(from(a, 0)))
		add(5, beaten(from(a, 1)))
	case tableSpanishDouble:
		add(1, won(final))
		add(2, lost(final))
		add(3, beaten(a))
		add(3, beaten(c))
	default:
		add(1, won(final))
		add(2, lost(final))
		add(3, won(a))
		add(3, won(c))
		add(5, beaten(a))
		add(5, beaten(c))
		add(7, lost(from(a, 0)))
		add(7, lost(from(c, 0)))
	}
	return list, m
}

// nobodyWon sets the places after a match where both were out: both are second, or both fifth.
func (b book) nobodyWon(k Category, m map[int]fight, list []SheetEnd) {
	for n := 1; m[n].number != 0; n++ {
		if f := m[n]; f.bothOut() {
			switch k.round(f.number) & roundTypes {
			case roundFinal:
				list[0], list[1] = SheetEnd{2, f.blue}, SheetEnd{2, f.white}
			case roundSemifinal:
				if len(list) > 5 { // deviation D-96: not under a list that has no fifth place
					list[4].Who, list[5].Who = f.blue, f.white
				}
			}
		}
	}
}

// known empties the places until there is a winner, and those where nobody was.
func known(list []SheetEnd) []SheetEnd {
	first := len(list) > 0 && list[0].Who != 0
	for i := range list {
		if !first || list[i].Who < realPerson {
			list[i].Who = 0
		}
	}
	return list
}
