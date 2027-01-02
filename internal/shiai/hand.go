// SPDX-License-Identifier: GPL-3.0-or-later
// Follows db-matches.c, matches.c, match-table.c, sheets.c and popup-menu.c in JudoShiai, see NOTICE.

package shiai

import (
	"slices"
	"strconv"
)

/* what is done by hand during the day: the order on the mats, and results */

// work does something with the matches and saves it.
func (c *Contest) work(do func(k *desk) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	k := c.desk()
	if err := do(k); err != nil {
		return err
	}
	return c.finish(k, Change{})
}

// match finds one that can be changed.
func (k *desk) match(category, number int32) (*fight, *Category, error) {
	f, c := k.fight(category, number), k.cat(category)
	switch {
	case f == nil || c == nil || f.deleted&Deleted != 0:
		return nil, nil, Problem{"No such match", strconv.Itoa(int(category)) + ":" + strconv.Itoa(int(number))}
	case !c.ours():
		return nil, nil, Problem{"The system of this category cannot be run yet", c.Name}
	}
	return f, c, nil
}

func (k *desk) all() {
	for mat := int32(1); mat <= k.tatamis(); mat++ {
		k.update(0, mat)
	}
}

// remark says in the file which match is next, is being prepared or has to wait. Only one on a mat is next.
func (k *desk) remark(f *fight, comment int32) {
	if comment == isNext || comment == isPreparing {
		mat := k.matOf(*f)
		for i := range k.fights {
			o := &k.fights[i]
			if c := k.cat(o.category); o.comment == comment && (o.mat == mat || o.mat == 0 && c != nil && c.Mat == mat) {
				o.comment = 0
			}
		}
	}
	f.comment = comment
}

// Comment is the choice Next match, Preparing, Delay the match or Remove comment. On the tab of a mat the
// category is worked out as well.
func (c *Contest) Comment(category, number, comment int32, whole bool) error {
	return c.work(func(k *desk) error {
		f, _, err := k.match(category, number)
		if err != nil {
			return err
		}
		if comment < 0 || comment > isWaiting {
			return Problem{"No such match", ""}
		}
		k.remark(f, comment)
		if mat := k.matOf(*f); whole {
			k.update(category, mat)
		} else {
			k.update(0, mat)
		}
		return nil
	})
}

// Drop puts a match before or after the one in a place on a mat, counted from 1. Mat 0: it has to wait.
func (c *Contest) Drop(category, number, mat int32, place int, after bool) error {
	return c.work(func(k *desk) error {
		f, _, err := k.match(category, number)
		if err != nil {
			return err
		}
		if mat < 0 || mat > k.tatamis() || place < 1 || f.fought() || k.foreign(mat) {
			return Problem{"The match cannot be moved there", ""}
		}
		k.freeze(f, mat, place, after)
		return nil
	})
}

// freeze puts a match in a place on a mat, and works out the mats.
func (k *desk) freeze(f *fight, mat int32, place int, after bool) {
	was := k.matOf(*f)
	q := k.order[mat]
	first := place // so many stay before it
	if !after {
		first--
	}
	order := int32(1)
	if mat != 0 {
		for _, n := range q[:min(first, len(q))] {
			order = max(order, n.order+1)
		}
		for i := range k.fights {
			if o := &k.fights[i]; o.order >= order && o.mat == mat {
				o.order++
			}
		}
	} else {
		order = 0
	}
	f.mat, f.order = mat, order

	comment := int32(0)
	switch {
	case mat == 0:
		comment = isWaiting
	case first == 0:
		comment = isNext
	case first == 1:
		comment = isPreparing
	}
	// Those that were the first ones on the mat change too.
	set := func(at int, comment int32) {
		if at >= len(q) {
			return
		}
		if o := k.fight(q[at].category, q[at].number); o != nil {
			if comment == isNext && (o.blue < realPerson || o.white < realPerson) {
				comment = 0
			}
			o.comment = comment
		}
	}
	at := slices.IndexFunc(q, func(n next) bool { return n.id() == f.id() })
	switch {
	case mat == 0:
	case was == mat && at == 0:
		set(1, isNext)
		if comment != isPreparing {
			set(2, isPreparing)
		}
	case was == mat && at == 1:
		if comment == isNext {
			set(0, isPreparing)
		} else {
			set(2, isPreparing)
		}
	default:
		if comment == isNext || comment == isPreparing {
			set(1, 0)
		}
		if comment == isNext {
			set(0, isPreparing)
		}
	}
	k.remark(f, comment)
	k.update(0, was)
	if mat != 0 && mat != was {
		k.update(0, mat)
	}
}

// How the order on a mat is frozen, or not any more.
const (
	Freeze           = "freeze"
	UnfreezeExported = "exported" // matches of the categories of the mat, wherever they are
	UnfreezeImported = "imported" // matches that were moved to the mat, or frozen there
	UnfreezeThis     = "this"     // one match
	UnfreezeThese    = "these"    // the matches of a category on the mat
)

// Freeze keeps the order of the first matches on a mat, or lets it go.
func (c *Contest) Freeze(what string, mat, category, number int32) error {
	return c.work(func(k *desk) error {
		loose := func(which func(f *fight) bool) {
			for i := range k.fights {
				if f := &k.fights[i]; which(f) {
					f.mat, f.order, f.comment = 0, 0, 0
				}
			}
			k.all()
		}
		if mat < 1 || mat > k.tatamis() {
			return Problem{"The number of mats is not right", ""}
		}
		switch what {
		case Freeze:
			for i, n := range k.order[mat] {
				if f := k.fight(n.category, n.number); f != nil {
					f.mat, f.order = mat, int32(i)+1 //nolint:gosec // at most 40
				}
			}
			k.update(0, mat)
		case UnfreezeExported:
			loose(func(f *fight) bool { o := k.cat(f.category); return o != nil && o.Mat == mat })
		case UnfreezeImported:
			loose(func(f *fight) bool { return f.mat == mat })
		case UnfreezeThis:
			f, _, err := k.match(category, number)
			if err != nil {
				return err
			}
			f.mat, f.order, f.comment = 0, 0, 0
			k.update(category, 0)
			k.update(0, mat)
		case UnfreezeThese:
			loose(func(f *fight) bool { return f.category == category && f.mat == mat })
		default:
			return Problem{"No such match", what}
		}
		return nil
	})
}

// RoundTo is a round that gets a mat. 0: that of the category.
type RoundTo struct{ Round, Mat int32 }

// roundOf is the round as it is chosen: all matches of a pool are one.
func roundOf(round int32) int32 {
	if round&roundTypes != 0 {
		return round & (roundTypes | roundUpper | roundLower)
	}
	return round
}

// MoveRounds moves the matches of whole rounds, but not those that are frozen.
func (c *Contest) MoveRounds(category int32, list []RoundTo) error {
	return c.work(func(k *desk) error {
		kind := k.cat(category)
		if kind == nil || !kind.ours() {
			return Problem{"No such category", ""}
		}
		for _, r := range list {
			if r.Mat < 0 || r.Mat > k.tatamis() {
				return Problem{"The number of mats is not right", ""}
			}
			k.send(category, r.Mat, func(n int32) bool { return roundOf(kind.round(n)) == r.Round })
		}
		k.all()
		return nil
	})
}

func (k *desk) send(category, mat int32, which func(number int32) bool) {
	for i := range k.fights { // the weight classes go with their teams
		if f := &k.fights[i]; (f.category == category || f.event() == category && f.class() == 0) && f.order == 0 && which(f.bout()) {
			f.mat, f.comment = mat, 0
		}
	}
}

// numbered freezes the next three matches of a category when they were moved with their round, so that they
// come when the match before them has been fought.
func (k *desk) numbered(category int32) {
	last, most, mats := int32(0), int32(0), map[int32]bool{}
	for _, f := range k.fights {
		if f.part() == category && f.fought() {
			last = max(last, f.number)
		}
		most = max(most, f.order)
	}
	if f := k.fight(category, last+1); f == nil || f.mat == 0 || f.order != 0 {
		return
	}
	for _, f := range k.fights {
		if f.part() == category && f.number > last && f.mat != 0 && f.order == 0 {
			mats[f.mat] = true
		}
	}
	for i := int32(1); i <= 3; i++ {
		if f := k.fight(category, last+i); f != nil {
			f.order = most + i
		}
	}
	for _, mat := range sorted(mats) {
		if mat <= k.tatamis() {
			k.update(0, mat)
		}
	}
}

// decided is what follows from a result, or from taking it back.
func (k *desk) decided(f *fight) {
	category := f.part() // the matches may move while they are worked out
	k.update(category, k.matOf(*f))
	k.numbered(category)
}

// pointed writes the points only.
func (k *desk) pointed(f *fight, blue, white int32) {
	f.bluePoints, f.whitePoints = blue, white
	for _, who := range []int32{f.blue, f.white} {
		if who > realPerson {
			k.last[k.who(who)] = k.now
		}
	}
	if blue == 0 && white == 0 {
		for _, who := range []*int32{&f.blue, &f.white} {
			if *who == bye {
				*who = 0
			}
		}
	}
}

// tell tells the log, and who won last on the mat.
//
// deviation D-59: with no points at all nobody has won. JudoShiai names the second one.
func (k *desk) tell(kind *Category, f *fight) {
	mat, x, y := k.matOf(*f), k.athlete(f.blue), k.athlete(f.white)
	if x == nil || y == nil || k.silent(*f) {
		return
	}
	if f.fought() { // the second one also when it was a draw
		who := f.white
		if f.blueWon() {
			who = f.blue
		}
		k.won[mat] = won{f.part(), f.number, who}
	}
	k.say(logInfo, mat, "Match: "+kind.Name+" ("+k.label(*f)+"), "+x.Last+"-"+y.Last+", points: "+
		strconv.Itoa(int(f.bluePoints))+"-"+strconv.Itoa(int(f.whitePoints)))
}

// result wraps what changes a match: a category that becomes tied is told in the log.
func (c *Contest) result(category, number int32, do func(k *desk, f *fight, kind *Category) error) error {
	err := c.work(func(k *desk) error {
		f, kind, err := k.match(category, number)
		if err != nil {
			return err
		}
		was, mat := c.tie(*kind), k.matOf(*f)
		if err := do(k, f, kind); err != nil {
			return err
		}
		if kind = k.cat(category); !was && k.tied(*kind) {
			k.say(logWarning, mat, "Three-way tie detected!|"+kind.Name)
		}
		return nil
	})
	if err == nil {
		c.copy()
	}
	return err
}

// SetPoints is a point button at the next match of a mat.
func (c *Contest) SetPoints(category, number int32, blue bool, points int32) error {
	return c.result(category, number, func(k *desk, f *fight, kind *Category) error {
		if !slices.Contains([]int32{10, 7, 5, 3, 1}, points) {
			return Problem{"No such match", ""}
		}
		if blue {
			k.pointed(f, points, 0)
		} else {
			k.pointed(f, 0, points)
		}
		k.tell(kind, f)
		k.decided(f)
		return nil
	})
}

// Again is the X: the last match on a mat gets no points, and is the next one again.
func (c *Contest) Again(mat, category, number int32) error {
	return c.result(category, number, func(k *desk, f *fight, kind *Category) error {
		if w, ok := k.won[mat]; !ok || w.category != f.part() || w.number != number {
			return Problem{"Another match has been fought since", kind.Name}
		}
		k.pointed(f, 0, 0)
		k.tell(kind, f)
		k.decided(f)
		// The first one is to be prepared again, and the second one is nothing.
		// deviation D-62: also when the first one has not got both its athletes yet. JudoShiai then changes
		// the match that it last told a clock about, which can be any.
		q := k.order[mat]
		for _, i := range []int{1, 0} {
			if i < len(q) {
				if o := k.fight(q[i].category, q[i].number); o != nil {
					k.remark(o, [2]int32{isPreparing, 0}[i])
				}
			}
		}
		f = k.fight(category, number)
		k.remark(f, isNext)
		k.update(category, k.matOf(*f))
		delete(k.won, mat)
		return nil
	})
}

// Score is what the window Set score has for one of the two.
type Score struct {
	Ippon, Wazaari, Yuko, Shido int32
	Golden, Vote                bool
	Draw                        bool // for a weight class of two teams: nobody wins
	Legend                      int32
}

const legends = 17 // how the match was won, as the clock has them

// SetScore sets the score of one side, and works out who has won.
func (c *Contest) SetScore(category, number int32, blue bool, s Score) error {
	return c.result(category, number, func(k *desk, f *fight, kind *Category) error {
		for _, v := range []int32{s.Ippon, s.Wazaari, s.Yuko, s.Shido, s.Legend} {
			if v < 0 || v > legends || v != s.Legend && v > 9 {
				return Problem{"The score is not right", ""}
			}
		}
		if s.Ippon > 1 || s.Shido > 4 || s.Legend >= legends {
			return Problem{"The score is not right", ""}
		}
		mine, other, was := &f.whiteScore, &f.blueScore, [2]int32{f.blueScore, f.whiteScore}
		if blue {
			mine, other = other, mine
		}
		if !c.faults && *mine&7 >= k.mostShido(kind.Name) && s.Shido < k.mostShido(kind.Name) {
			*other &^= 0xf0000 // deviation D-58: it was for the shido
		}
		*mine = s.Ippon<<16 | s.Wazaari<<12 | s.Yuko<<8 | s.Shido
		k.scored(f, kind.Name, s.Golden)
		if s.Draw && f.sub() != 0 {
			f.blueScore, f.whiteScore = was[0], was[1]
			*mine = s.Ippon<<16 | s.Wazaari<<12 | s.Yuko<<8 | s.Shido
			f.bluePoints, f.whitePoints = pointsDraw, pointsDraw
		}
		if s.Vote {
			if blue {
				k.pointed(f, 1, 0)
			} else {
				k.pointed(f, 0, 1)
			}
		}
		f.legend = s.Legend
		if s.Golden {
			f.legend |= 0x100
		}
		k.tell(kind, f)
		k.decided(f)
		return nil
	})
}

// mostShido is how many that end a match.
func (b book) mostShido(category string) int32 {
	if b.isFor("Rules2017", category) || b.isFor("Rules2018", category) || b.isFor("Rules2025", category) {
		return 3
	}
	return 4
}

// shidoDecides is whether the one with fewer shido wins when the scores are equal. Not with the rules of 2018
// and 2025. JudoTimer knows that, but JudoShiai does it with every set of rules (deviation D-63).
func (b book) shidoDecides(category string) bool {
	return b.faults || !b.isFor("Rules2018", category) && !b.isFor("Rules2025", category)
}

// scored makes points of the scores.
func (k *desk) scored(f *fight, category string, golden bool) {
	const ippon, whole, scores = 0x10000, 0xffff, 0xffff0
	most := k.mostShido(category)
	if f.blueScore&7 >= most {
		f.blueScore &= whole
		f.whiteScore |= ippon
	} else if f.whiteScore&7 >= most {
		f.whiteScore &= whole
		f.blueScore |= ippon
	}
	x, y := f.blueScore&scores, f.whiteScore&scores
	blue, points := f.blueScore > f.whiteScore, int32(0)
	if x != y {
		win, lose := max(x, y), min(x, y)
		switch {
		case win&0xf0000 != 0 && lose&0xf0000 == 0:
			points = 10
		case win&0xf000 > lose&0xf000:
			points = 7
		case win&0xf00 > lose&0xf00:
			points = 5
		case win&0xf0 > lose&0xf0:
			points = 3
		}
		if golden && k.isFor("GoldenScoreWinGives1Point", category) {
			points = pointsGolden
		}
	} else if f.blueScore&7 != f.whiteScore&7 && k.shidoDecides(category) {
		points, blue = 1, f.blueScore&15 < f.whiteScore&15
	}
	f.bluePoints, f.whitePoints = 0, points
	if blue {
		f.bluePoints, f.whitePoints = points, 0
	}
}

// ClearScore takes the result away. The time stays, as in JudoShiai.
func (c *Contest) ClearScore(category, number int32) error {
	return c.result(category, number, func(k *desk, f *fight, kind *Category) error {
		blue := int32(0)
		if c.faults && f.whiteScore&7 >= k.mostShido(kind.Name) { // deviation D-58: here too the ippon stayed
			blue = 1
		}
		f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.legend = blue<<16, 0, blue*10, 0, 0
		k.decided(f)
		return nil
	})
}

// SetTime sets how long a match took.
func (c *Contest) SetTime(category, number, seconds int32) error {
	return c.result(category, number, func(k *desk, f *fight, _ *Category) error {
		if seconds < 0 || seconds >= 100*60 {
			return Problem{"The time is not right", ""}
		}
		f.seconds = seconds
		k.decided(f)
		return nil
	})
}

// Instead puts somebody else in one weight class of a match between two teams.
//
// deviation D-184: the order is worked out on the mat where the match is. JudoShiai does it on the mat of the category,
// so that a match that was moved shows the one who was there before.
func (c *Contest) Instead(category, number int32, blue bool, who int32) error {
	return c.work(func(k *desk) error {
		f, kind, err := k.match(category, number)
		if err != nil {
			return err
		}
		if p := k.athlete(who); f.sub() == 0 || p == nil || !here(*p) {
			return Problem{"No such competitor", ""}
		}
		if blue {
			f.blue = who
		} else {
			f.white = who
		}
		mat := k.matOf(*f)
		if c.faults {
			mat = kind.Mat
		}
		k.update(0, mat)
		return nil
	})
}
