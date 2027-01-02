// SPDX-License-Identifier: GPL-3.0-or-later
// Follows db-matches.c, matches.c and categories.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Why a match has to wait: bits as JudoShiai sends them.
const (
	flagBlueDelayed  = 0x01
	flagWhiteDelayed = 0x02
	flagBlueRest     = 0x08
	flagWhiteRest    = 0x10
	flagControl1OK   = 0x0800
	flagControl2OK   = 0x2000
	controlFlags     = 0x7800
)

// next is a match in the order of its mat.
type next struct {
	fight
	group, round, flags int32
}

// won is the match that ended last on a mat.
type won struct{ category, number, who int32 }

// desk is the competition while the matches are being changed. Nothing of it is seen until all of it is
// saved: finish gives what to save.
//
// The order of the matches on a mat is not worked out when somebody looks. As in JudoShiai it is an event:
// it says in the file which match is next and which is being prepared, and those stay first the next time.
type desk struct {
	book
	now    int64
	last   map[string]int64 // when an athlete last had a match, by name
	order  map[int32][]next // by mat
	won    map[int32]won
	before map[fightID]fight
	erased []int32
	kinds  map[int32]Category // changed
	mats   map[int32]bool     // worked out anew. True: the boards hear of it too.
	tales  []tale
	told   []string // for a window on the screen
	still  bool     // Automatic Match Delay is off
	dice   func(n int) int
}

type tale struct {
	class int
	mat   int32
	text  string
}

func (c *Contest) book() book {
	return book{Data: c.data, rules: c.rules, draw: c.draw, faults: c.faults, wide: c.writing.Load().Wide}
}

func (c *Contest) desk() *desk {
	d := *c.data
	d.fights, d.Categories = slices.Clone(d.fights), slices.Clone(d.Categories)
	k := &desk{book: book{Data: &d, rules: c.rules, draw: c.draw, faults: c.faults, wide: c.writing.Load().Wide}, now: c.now().Unix(), last: map[string]int64{}, order: map[int32][]next{}, won: map[int32]won{},
		before: map[fightID]fight{}, kinds: map[int32]Category{}, mats: map[int32]bool{}, still: c.still.Load(), dice: c.dice}
	maps.Copy(k.last, c.last)
	maps.Copy(k.order, c.order)
	maps.Copy(k.won, c.won)
	for _, f := range d.fights {
		k.before[f.id()] = f
	}
	return k
}

// finish saves what has changed together with the rest, and tells the clocks and boards.
func (c *Contest) finish(k *desk, n Change) error {
	n.Undrawn = append(n.Undrawn, k.erased...)
	gone := maps.Clone(k.before)
	for _, f := range k.fights {
		delete(gone, f.id())
		if was, ok := k.before[f.id()]; !ok || was != f || slices.Contains(k.erased, f.category&0xffff) {
			n.Fights = append(n.Fights, f)
		}
	}
	for id := range gone {
		if i := id.category & 0xffff; !slices.Contains(n.Undrawn, i) && !slices.Contains(n.DropCat, i) {
			n.Gone = append(n.Gone, id)
		}
	}
	for _, i := range sorted(k.kinds) {
		if !slices.ContainsFunc(n.UpdateCat, func(o Category) bool { return o.Index == i }) {
			n.UpdateCat = append(n.UpdateCat, k.kinds[i])
		}
	}
	was := c.data.fights
	c.data.fights = k.fights // save takes the matches of a removed category from here
	if err := c.saveFrom(n, was); err != nil {
		c.data.fights = was
		return err
	}
	c.last, c.order, c.won = k.last, k.order, k.won
	for _, s := range k.tales {
		c.log(s.class, s.mat, s.text)
	}
	for _, s := range k.told {
		n := c.now().UnixMicro()
		if last := len(c.told) - 1; last >= 0 { // two at once also have a number each
			n = max(n, c.told[last].Number+1)
		}
		c.told = append(c.told[max(0, len(c.told)-19):], Told{n, s})
	}
	for _, mat := range sorted(k.mats) {
		c.tellMat(mat, k.mats[mat])
	}
	c.changed()
	return nil
}

func sorted[T any](m map[int32]T) (list []int32) {
	for i := range m {
		list = append(list, i)
	}
	slices.Sort(list)
	return list
}

// fight finds a match. The class of an extra one need not be known.
func (k *desk) fight(category, number int32) *fight {
	for i := range k.fights {
		if f := &k.fights[i]; f.part() == category&^classMask && f.number == number {
			return f
		}
	}
	return nil
}

func (k *desk) change(to Category) {
	*k.cat(to.Index) = to
	k.kinds[to.Index] = to
}

func (b book) matOf(f fight) int32 {
	if f.mat != 0 {
		return f.mat
	}
	if c := b.cat(f.category); c != nil {
		return c.Mat
	}
	return 0
}

// foreign tells whether a mat has matches of a kind that this program cannot run yet. Their order is left
// as JudoShiai made it.
func (b book) foreign(mat int32) bool {
	return slices.ContainsFunc(b.fights, func(f fight) bool {
		if f.deleted&Deleted != 0 || f.fought() || f.blue == bye || f.white == bye || b.matOf(f) != mat {
			return false
		}
		c := b.cat(f.category)
		return c != nil && c.System != 0 && !c.ours()
	})
}

// update works out what follows from a change in a category, or on a mat.
func (k *desk) update(category, mat int32) {
	if c := k.cat(category); c != nil && category != 0 {
		if c.Deleted&TeamEvent != 0 {
			at := k.matsOf(category)
			if category&subMask != 0 {
				k.between(*c, category)
			}
			k.settle(*c)
			if !k.faults { // deviation D-187: JudoShiai goes on showing what was there on the other mats
				for i := range k.matsOf(category) {
					at[i] = true
				}
				for _, i := range sorted(at) {
					if i != mat && (mat != 0 || i != c.Mat) {
						k.arrange(i)
						k.mats[i] = true
					}
				}
			}
		} else {
			k.settle(*c)
		}
		if mat == 0 {
			if c.Mat != 0 {
				k.arrange(c.Mat)
				k.mats[c.Mat] = k.mats[c.Mat] // the clock only, as in JudoShiai
			}
			return
		}
	}
	if mat != 0 {
		k.arrange(mat)
		k.mats[mat] = true
	}
}

func (k *desk) refresh() {
	for mat := int32(1); mat <= mostMats; mat++ {
		k.update(0, mat)
	}
}

// lightest is what a category weighs when the order is made: the number after the last "-".
func lightest(category string) int32 {
	at := strings.LastIndexByte(category, '-')
	if at < 0 {
		return 1000
	}
	return number(strings.TrimSpace(category[at+1:]))
}

// arrange works out the order of the matches on a mat, and marks the first two.
func (k *desk) arrange(mat int32) {
	delete(k.order, mat)
	if k.foreign(mat) {
		return
	}
	var list []next
	index := map[int32]*Category{}
	for i := range k.Categories {
		index[k.Categories[i].Index] = &k.Categories[i]
	}
	there := map[int32]bool{0: true}
	for _, p := range k.People {
		there[p.Index] = p.Deleted&(Deleted|HansokuMake) == 0
	}
	var who team
	for i := range k.fights {
		f := &k.fights[i]
		c := index[f.event()]
		if c == nil || f.mat != mat && (f.mat != 0 || c.Mat != mat) {
			continue
		}
		if f.fought() {
			f.comment = 0
			continue
		}
		if f.deleted&Deleted == 0 && f.blue != bye && f.white != bye && there[f.blue] && there[f.white] && c.own(*f) {
			n := next{fight: *f, group: c.Group, round: c.round(f.bout())}
			// deviation D-188: when a result was taken back the extra match waits for it. In JudoShiai it comes, and
			// its result is thrown away.
			if f.number == extraMatch && !k.faults && k.tally(f.part(), false).left != 0 {
				continue
			}
			if f.sub() != 0 {
				if who == nil {
					who = k.teams()
				}
				n.fight = k.persons(who, *f)
			}
			list = append(list, n)
		}
	}
	pooled := func(n next) int { // those of the knockouts come first
		if index[n.category&0xffff].System >= knockout && index[n.category&0xffff].System <= knockout+5 {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(list, func(a, b next) int { return cmp.Or(pooled(a)-pooled(b), int(a.number-b.number)) })
	var q []next
	for _, m := range list {
		q = k.place(q, m)
	}
	k.order[mat] = q // the others look at it below
	if len(q) > 1 && q[1].comment != isNext && q[1].comment != isPreparing {
		if !k.still {
			k.spread(mat, q)
		}
	}
	for i := range k.fights {
		f := &k.fights[i]
		if c := index[f.category&0xffff]; c != nil && (f.comment == isNext || f.comment == isPreparing) && (f.mat == mat || f.mat == 0 && c.Mat == mat) {
			f.comment = 0
		}
	}
	for i := range min(len(q), 2) {
		if f := k.fight(q[i].category, q[i].number); f != nil {
			f.comment = [2]int32{isNext, isPreparing}[i]
		}
	}
}

// place puts a match where it belongs among those that are there already: what has been called stays,
// then the frozen ones, then by group, round, weight and category.
func (k *desk) place(q []next, m next) []next {
	insert := func(at int) []next {
		q = slices.Insert(q, at, m)
		return q[:min(len(q), mostNext)]
	}
	called := func(n next) bool { return n.comment == isNext || n.comment == isPreparing }
	switch m.comment {
	case isNext:
		return insert(0)
	case isPreparing:
		if len(q) > 0 && q[0].comment == isNext {
			return insert(1)
		}
		return insert(0)
	case isWaiting:
		return q
	}
	before := func(i int) bool {
		n := q[i]
		if m.order != 0 {
			return n.order == 0 || n.order > m.order
		}
		if n.order != 0 {
			return false
		}
		if n.group != m.group {
			return n.group > m.group
		}
		if m.sub() != 0 && n.event() == m.event() {
			return cmp.Or(n.sub()-m.sub(), n.number-m.number) > 0
		}
		if n.category == m.category && n.number > m.number {
			return true
		}
		if i >= 1 && robin(m.round) {
			if k.is("MixPoolMatchesIntoRounds") {
				return !robin(q[i-1].round) && !robin(n.round)
			}
			if robin(n.round) {
				return false
			}
			// A match of a pool comes where a round of a knockout ends.
			last := int32(0)
			for j := i - 1; j >= 0 && last == 0; j-- {
				if !robin(q[j].round) {
					last = level(q[j].round)
				}
			}
			return (last != level(n.round) || q[i-1].category != n.category) && (!robin(q[i-1].round) || q[i-1].round&0xff == m.round&0xff)
		}
		if a, b := level(m.round), level(n.round); a != b {
			return b > a && (n.category != m.category || n.number > m.number)
		}
		a, b := lightest(k.name(m.category)), lightest(k.name(n.category))
		return a < b || a == b && n.category > m.category
	}
next:
	for i := 0; i < len(q); i++ {
		if called(q[i]) || !before(i) {
			continue
		}
		if m.order == 0 { // never before an earlier one of the same category
			for j := i + 1; j < len(q); j++ {
				if q[j].category == m.category && q[j].number < m.number {
					i = j
					continue next
				}
			}
		}
		return insert(i)
	}
	if len(q) < mostNext {
		q = append(q, m)
	}
	return q
}

func (b book) who(index int32) string {
	if p := b.athlete(index); p != nil {
		return p.Last + "\t" + p.First
	}
	return ""
}

// rests is when an athlete may have a match again, in this category. deviation D-95: it is so for everybody.
func (k *desk) rests(index int32, category string) (until int64) {
	at, ok := k.last[k.who(index)]
	g := k.rules.group(category)
	if index == 0 || !ok || g < 0 {
		return 0
	}
	return at + int64(k.rules[g].rest)
}

// busy tells whether someone cannot have this match yet: still resting, or about to be in another one.
func (k *desk) busy(index int32, category int32, mat int32, at int) (busy, rests bool) {
	if index == 0 {
		return false, false
	}
	if k.now < k.rests(index, k.name(category)) {
		return true, true
	}
	who := k.who(index)
	for other, q := range k.order {
		for i := range min(len(q), 2) {
			if other == mat && i == at {
				continue
			}
			if q[i].blue != 0 && k.who(q[i].blue) == who || q[i].white != 0 && k.who(q[i].white) == who {
				return true, false
			}
		}
	}
	return false, false
}

// spread changes the second match for the first one further down where both can fight.
func (k *desk) spread(mat int32, q []next) {
	check := func(i int) (flags int32) {
		if busy, rests := k.busy(q[i].blue, q[i].category, mat, i); busy {
			flags |= flagBlueDelayed
			if rests {
				flags |= flagBlueRest
			}
		}
		if busy, rests := k.busy(q[i].white, q[i].category, mat, i); busy {
			flags |= flagWhiteDelayed
			if rests {
				flags |= flagWhiteRest
			}
		}
		return flags
	}
	q[1].flags = check(1)
	if q[1].flags == 0 || q[1].order != 0 {
		return
	}
	for i := 2; i < len(q); i++ {
		if q[i].flags = check(i); q[i].flags == 0 && q[i].blue >= realPerson && q[i].white >= realPerson &&
			(q[1].category != q[i].category || k.decides(q[i].fight) == 0) {
			q[1], q[i] = q[i], q[1]
			return
		}
	}
}

/* what is done */

// estimated is how many matches n athletes make before they are drawn.
var estimated = [mostCompetitors + 1]int32{
	0, 0, 1, 3, 6, 10, 9, 12, 11, 12, 14, 16, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28,
	29, 30, 31, 32, 34, 36, 38, 40, 41, 42, 43, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55,
	56, 57, 58, 59, 60, 62, 63, 65, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 83,
	84, 85, 86, 87, 88, 89, 80, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105,
	106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127,
	128, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147,
}

// left counts the matches of a drawn category, and those that have been fought or never will be.
func (b book) left(category int32) (all, fought int32) {
	for _, f := range b.fights { // of teams only the matches between them, as in JudoShiai
		if f.category != category || f.deleted&Deleted != 0 {
			continue
		}
		if f.blue != bye && f.white != bye {
			all++
		}
		if f.blue >= realPerson && f.white >= realPerson && (f.fought() || b.out(f.blue) || b.out(f.white)) {
			fought++
		}
	}
	return all, min(all, fought)
}

// PlaceOnMats gives every category without a mat the one with the fewest matches. Three to a group.
func (c *Contest) PlaceOnMats(mats int32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	if mats < 1 || mats > mostMats {
		return Problem{"The number of mats is not right", ""}
	}
	k := c.desk()
	var matches, count, group [mostMats + 1]int32
	for i := range group {
		group[i] = 1
	}
	for _, r := range c.ordered(k.Categories) {
		if r.Deleted&Team != 0 && !k.faults { // deviation D-196
			continue
		}
		n, fought := k.left(r.Index)
		if n -= fought; n+fought == 0 {
			n = estimated[min(len(k.members(r.Name)), mostCompetitors)]
		}
		if r.Mat == 0 {
			r.Mat = 1
			for t := int32(2); t <= mats; t++ {
				if matches[t] < matches[r.Mat] {
					r.Mat = t
				}
			}
			r.Group = group[r.Mat]
			k.change(r)
		}
		if r.Mat > mostMats {
			continue
		}
		matches[r.Mat] += n
		if count[r.Mat]++; count[r.Mat] >= 3 {
			count[r.Mat] = 0
			group[r.Mat]++
		}
	}
	k.refresh()
	k.say(logInfo, 0, "All the categories located to the tatamis")
	return c.finish(k, Change{})
}

func (k *desk) say(class int, mat int32, text string) {
	k.tales = append(k.tales, tale{class, mat, text})
}

// ordered are the categories as they stand in the list.
func (c *Contest) ordered(all []Category) []Category {
	all = slices.Clone(all)
	slices.SortStableFunc(all, func(a, b Category) int { return c.rules.compare(a.Name, b.Name) })
	return all
}

// moved forgets which matches were next when a category gets another mat, and works out both mats.
func (k *desk) moved(was, is Category) {
	for i := range k.fights {
		if f := &k.fights[i]; f.category&0xffff == is.Index && was.Mat != is.Mat && (f.comment == isNext || f.comment == isPreparing) {
			f.comment = 0
		}
	}
	k.change(is)
	k.update(is.Index, 0)
	if was.Mat != is.Mat {
		k.update(0, is.Mat)
		k.update(0, was.Mat)
	}
}

// going tells whether a match of the category is the first on a mat. Such a category cannot be dragged.
func (c *Contest) going(category int32) bool {
	for _, q := range c.order {
		if len(q) > 0 && q[0].category&0xffff == category && (q[0].blue >= realPerson || q[0].white >= realPerson) {
			return true
		}
	}
	return false
}

// Shift moves a category to a mat and a group, as when it is dragged.
func (c *Contest) Shift(category, mat, group int32) error {
	c.mu.Lock()
	going, name := c.going(category), c.book().name(category)
	c.mu.Unlock()
	if going {
		return Problem{"The category is on now and cannot be moved", name}
	}
	return c.EditCategory(category, CategoryEdit{Mat: &mat, Group: &group})
}

/* results */

// Ended is the result of a match, as a clock sends it.
type Ended struct {
	Category, Number, Seconds int32
	BlueScore, WhiteScore     int32
	BlueVote, WhiteVote       bool
	BlueHansoku, WhiteHansoku bool
	Legend                    int32 // 0x100: golden score
}

// judge makes points of a result. False: nobody has won.
func (b book) judge(category string, r *Ended) (blue, white int32, ok bool) {
	if r.BlueVote && r.WhiteVote {
		return pointsDraw, pointsDraw, true
	}
	most := b.mostShido(category)
	const ippon, whole, scores = 0x10000, 0xffff, 0xffff0
	if r.BlueHansoku || r.BlueScore&15 >= most {
		r.BlueScore &= whole
		r.WhiteScore |= ippon
		if r.BlueHansoku {
			r.BlueScore |= hansokuMakeScore
		}
	} else if r.WhiteHansoku || r.WhiteScore&15 >= most {
		r.WhiteScore &= whole
		r.BlueScore |= ippon
		if r.WhiteHansoku {
			r.WhiteScore |= hansokuMakeScore
		}
	}
	x, y := r.BlueScore&scores, r.WhiteScore&scores
	switch {
	case x != y:
		win, lose, points := max(x, y), min(x, y), int32(pointsGolden)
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
		if b.isFor("GoldenScoreWinGives1Point", category) && r.Legend&0x100 != 0 {
			points = pointsGolden
		}
		if r.BlueScore > r.WhiteScore {
			return points, 0, true
		}
		return 0, points, true
	case r.BlueVote:
		return 1, 0, true
	case r.WhiteVote:
		return 0, 1, true
	case !b.shidoDecides(category): // the match goes on
	case r.BlueScore&15 > r.WhiteScore&15:
		return 0, 1, true
	case r.BlueScore&15 < r.WhiteScore&15:
		return 1, 0, true
	}
	return 0, 0, false
}

// Result takes in how a match ended.
func (c *Contest) Result(r Ended) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	k := c.desk()
	f, kind := k.fight(r.Category, r.Number), k.cat(r.Category)
	if f == nil || kind == nil || f.deleted&Deleted != 0 {
		return Problem{"No such match", strconv.Itoa(int(r.Category)) + ":" + strconv.Itoa(int(r.Number))}
	}
	if !kind.ours() {
		return Problem{"The system of this category cannot be run yet", kind.Name}
	}
	blue, white, ok := k.judge(kind.Name, &r)
	if !ok {
		return nil
	}
	f.bluePoints, f.whitePoints = blue, white
	if r.BlueScore != 0 || r.WhiteScore != 0 || r.Seconds != 0 {
		f.blueScore, f.whiteScore, f.seconds, f.legend = r.BlueScore, r.WhiteScore, r.Seconds, r.Legend
		f.date = int32(k.now) //nolint:gosec // until 2038, as JudoShiai's own files
	}
	for _, who := range []int32{f.blue, f.white} {
		if who > realPerson {
			k.last[k.who(who)] = k.now
		}
	}
	mat := k.matOf(*f)
	x, y := k.athlete(f.blue), k.athlete(f.white)
	if x != nil && y != nil && !k.silent(*f) {
		winner := f.white
		if blue > white {
			winner = f.blue
		}
		k.won[mat] = won{f.part(), f.number, winner}
		k.say(logInfo, mat, "Match: "+kind.Name+" ("+k.label(*f)+"), "+x.Last+"-"+y.Last+", points: "+
			strconv.Itoa(int(blue))+"-"+strconv.Itoa(int(white)))
	}
	was := c.tie(*kind)
	k.update(f.part(), mat)
	if !was && k.tied(*kind) {
		k.say(logWarning, mat, "Three-way tie detected!|"+kind.Name)
	}
	if err := c.finish(k, Change{}); err != nil {
		return err
	}
	c.copy()
	return nil
}

func (c *Contest) tie(k Category) bool {
	return c.book().tied(k)
}

// NoRest lets someone have the next match without the rest that is left.
func (c *Contest) NoRest(category, number int32, blue, white bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	k := c.desk()
	f := k.fight(category, number)
	if f == nil {
		return nil
	}
	if blue {
		delete(k.last, k.who(f.blue))
	}
	if white {
		delete(k.last, k.who(f.white))
	}
	k.update(category, 0)
	return c.finish(k, Change{})
}
