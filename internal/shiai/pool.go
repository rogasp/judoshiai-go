// SPDX-License-Identifier: GPL-3.0-or-later
// Follows matches.c, match-data.c and properties.c in JudoShiai, see NOTICE.

package shiai

import (
	"slices"
	"strconv"
	"strings"
)

// The systems a category can be drawn with. Those that are not here yet have a number all the same.
const (
	systemPool       = 1
	systemBestOf3    = 11
	mostInPool       = 7
	roundRobin       = 1 << 8
	roundTypes       = 0xf00
	mostCompetitors  = 128
	mostNext         = 40
	pointsDraw       = 11
	pointsGolden     = 2
	hansokuMakeScore = 8
)

// Who meets whom, by place in the draw.
var pools = [mostInPool + 1][][2]int{
	2: {{1, 2}, {1, 2}, {1, 2}},
	3: {{1, 2}, {1, 3}, {2, 3}},
	4: {{1, 2}, {3, 4}, {1, 3}, {2, 4}, {1, 4}, {2, 3}},
	5: {{4, 5}, {1, 2}, {3, 4}, {1, 5}, {2, 3}, {1, 4}, {3, 5}, {2, 4}, {1, 3}, {2, 5}},
	6: {{1, 2}, {3, 5}, {2, 4}, {1, 6}, {4, 5}, {2, 3}, {4, 6}, {2, 5}, {3, 4}, {1, 5}, {3, 6}, {1, 4}, {5, 6}, {1, 3}, {2, 6}},
	7: {{1, 2}, {3, 5}, {2, 4}, {1, 6}, {3, 7}, {4, 5}, {2, 3}, {4, 6}, {1, 7}, {2, 5}, {6, 7}, {3, 4}, {1, 5}, {3, 6}, {2, 7},
		{1, 4}, {5, 6}, {4, 7}, {2, 6}, {1, 3}, {5, 7}},
}

// book is what the rules need to know to run the matches: the competition with its drawing system.
type book struct {
	*Data
	rules rules
	draw  int
}

func (b book) number(item string) int32 { return number(strings.TrimSpace(b.info(b.draw, item))) }
func (b book) is(item string) bool      { return b.number(item) != 0 }

// Rules that can be set for one age group, and their numbers in JudoShiai's CatOpts.
var forGroup = map[string]int{"three_matches_for_two": 7, "GoldenScoreWinGives1Point": 12, "Rules2017": 13, "Rules2018": 14,
	"Rules2025": 15, "DPool2CarriedForwardPoints": 22, "TwoPoolBronzes": 23, "UseConf2": 32}

// isFor tells whether a rule applies to a category.
func (b book) isFor(item string, category string) bool {
	if g := b.rules.group(category); g >= 0 {
		for i, o := range strings.Split(b.info(b.draw, "CatOpts"), ";") {
			v, _ := strconv.Atoi(o)
			if i < 4 && v>>2 == forGroup[item] && b.rules[g].flags&(1<<(2+i)) != 0 {
				if v&3 != 0 {
					return v&1 != 0
				}
			}
		}
	}
	return b.is(item)
}

func (b book) name(category int32) string {
	if k := b.cat(category); k != nil {
		return k.Name
	}
	return ""
}

func (b book) cat(category int32) *Category {
	for i := range b.Categories {
		if b.Categories[i].Index == category&0xffff {
			return &b.Categories[i]
		}
	}
	return nil
}

// athlete is anyone who has a row in the file, also one who was removed.
func (b book) athlete(index int32) *Person {
	if index < firstPerson {
		return nil
	}
	for i := range b.People {
		if b.People[i].Index == index {
			return &b.People[i]
		}
	}
	return nil
}

func (b book) out(index int32) bool {
	p := b.athlete(index)
	return p != nil && p.Deleted&HansokuMake != 0
}

func (b book) yukoCounts(category string) bool {
	return !b.isFor("Rules2017", category) && !b.isFor("Rules2018", category)
}

// worth is what a win counts for in a pool.
func (b book) worth(points int32, category string) int32 {
	second := ""
	if b.isFor("UseConf2", category) {
		second = "2"
	}
	switch points {
	case 10:
		return b.number("IpponValue" + second)
	case 7:
		return b.number("WazaariValue" + second)
	case 5:
		if b.yukoCounts(category) {
			return b.number("YukoValue" + second)
		}
	case pointsGolden:
		return 2
	case 1:
		return b.number("HanteiValue" + second)
	}
	return 0
}

var halves = map[int32]string{200: "100", 20: "10", 2: "1", 0: "0", 14: "7", 10: "5", 1: "½", 18: "9", 16: "8", 12: "6", 8: "4", 6: "3", 4: "2"}

// pointsText is how the points of a match are shown.
func (b book) pointsText(points int32, category string) string {
	second := ""
	if b.isFor("UseConf2", category) {
		second = "2"
	}
	item := map[int32]string{10: "IpponValue", 7: "WazaariValue", 5: "YukoValue", 1: "HanteiValue"}[points]
	switch {
	case points == pointsDraw:
		return "="
	case points == pointsGolden:
		return "1"
	case item == "":
		return "0"
	}
	if t, ok := halves[b.number(item+second)]; ok {
		return t
	}
	return "?"
}

// sumText is how added points are shown: they are kept doubled, for the halves.
func sumText(points int32) string {
	s := strconv.Itoa(int(points % 10000 / 2))
	if points&1 == 0 {
		return s
	}
	return s + "½"
}

// scoreText is the score on the sheet.
func (b book) scoreText(score int32, category string) string {
	digit := func(v int32) string { return strconv.Itoa(int(min(v, 9))) }
	s := digit(score>>16&1) + digit(score>>12&15)
	if b.yukoCounts(category) {
		s += digit(score >> 8 & 15)
	}
	if score&7 != 0 {
		s += "s" + digit(score&7)
	}
	if score&hansokuMakeScore != 0 {
		s += "H"
	}
	return s
}

// pairs is who meets whom in a pool of n.
func (b book) pairs(n int32) [][2]int {
	if n == 2 && b.is("SwitchGis") {
		return [][2]int{{1, 2}, {2, 1}, {1, 2}}
	}
	return pools[n]
}

// matches is how many a pool of n has.
func (b book) matches(system, n int32) int32 {
	switch {
	case n == 2 && b.is("three_matches_for_two"), system == systemBestOf3:
		return 3
	case system == systemPool && n >= 2 && n <= mostInPool:
		return map[bool]int32{true: 1, false: n * (n - 1) / 2}[n == 2]
	}
	return 0
}

// ours tells whether a drawn category is of a kind that this program can run so far.
func (k Category) ours() bool {
	return (k.System == systemPool || k.System == systemBestOf3) && k.Count >= 1 && k.Count <= mostInPool && k.Deleted&(Team|TeamEvent) == 0
}

const poolRows = 21

// pool is the standing in one. Everything is counted from 1, by place in the draw.
type pool struct {
	n, matches int32
	who        [poolRows]*Person
	yes        [poolRows]bool // is there
	all        [poolRows]bool // out for hansoku-make, but with every match fought
	wins       [poolRows]int32
	points     [poolRows]int32
	seconds    [poolRows]int32
	beat       [poolRows][poolRows]bool
	place      [poolRows]int // who is first, second and so on
	fights     [32]fight
	finished   bool
	tie        [poolRows]bool // by who; [0] when there is one
}

// standing counts a drawn category.
func (b book) standing(k Category, fights []fight) *pool {
	p := &pool{n: k.Count, matches: b.matches(k.System, k.Count), finished: true}
	for _, f := range fights {
		if f.category == k.Index && f.deleted&Deleted == 0 && f.number > 0 && int(f.number) < len(p.fights) {
			p.fights[f.number] = f
		}
	}
	for i := range p.place {
		p.place[i] = i
	}
	if p.n == 1 {
		if list := b.members(k.Name); len(list) > 0 {
			p.who[1] = &list[0]
		}
		return p
	}
	pairs := b.pairs(p.n)[:p.matches]
	for i, pair := range pairs {
		f := p.fights[i+1]
		for side, at := range pair {
			if p.who[at] == nil {
				p.who[at] = b.athlete([2]int32{f.blue, f.white}[side])
			}
			p.yes[at] = p.who[at] != nil
		}
	}
	// The matches of someone who is out for hansoku-make count only if all were fought.
	void := map[int]bool{}
	for at := 1; at <= int(p.n); at++ {
		if p.who[at] == nil || p.who[at].Deleted&HansokuMake == 0 {
			continue
		}
		p.all[at] = true
		for i, pair := range pairs {
			p.all[at] = p.all[at] && (pair[0] != at && pair[1] != at || p.fights[i+1].fought())
		}
		for i, pair := range pairs {
			if !p.all[at] && (pair[0] == at || pair[1] == at) {
				void[i+1] = true
			}
		}
	}
	keep := b.is("KeepLosersPoints")
	for i, pair := range pairs {
		f, blue, white := p.fights[i+1], pair[0], pair[1]
		if void[i+1] || !p.yes[blue] || !p.yes[white] {
			continue
		}
		if !f.fought() {
			p.finished = false
		}
		if f.bluePoints == f.whitePoints {
			continue
		}
		win, lose, points := blue, white, f.bluePoints
		if !f.blueWon() {
			win, lose, points = white, blue, f.whitePoints
		}
		p.wins[win]++
		p.seconds[win] += f.seconds
		p.beat[win][lose], p.beat[lose][win] = true, false
		if keep {
			p.points[blue] += b.worth(orScore(f.bluePoints, f.blueScore), k.Name)
			p.points[white] += b.worth(orScore(f.whitePoints, f.whiteScore), k.Name)
		} else {
			p.points[win] += b.worth(points, k.Name)
		}
	}
	if p.n == 2 && p.matches == 3 && b.twoIsEnough(p) {
		p.finished = true
	}
	if p.finished {
		b.rank(p)
	}
	return p
}

// twoIsEnough tells whether the same athlete won the first two of three.
func (b book) twoIsEnough(p *pool) bool {
	x, y := p.fights[1], p.fights[2]
	if x.bluePoints == x.whitePoints || y.bluePoints == y.whitePoints {
		return false
	}
	return (x.blueWon() == y.blueWon()) != b.is("SwitchGis")
}

func orScore(points, score int32) int32 {
	switch {
	case points != 0:
		return points
	case score&0xf0000 != 0:
		return 10
	case score&0xf000 != 0:
		return 7
	case score&0xf00 != 0:
		return 5
	case score&0xf0 != 0:
		return 3
	}
	return 0
}

// rank puts the athletes in order: wins, points, their own match. Three who beat each other in a ring are
// set apart by what the competition has chosen: points, time and weight.
func (b book) rank(p *pool) {
	c := &p.place
	for i := 1; i <= int(p.n); i++ {
		if p.who[i] == nil {
			return
		}
	}
	for i := 1; i < poolRows-1; i++ {
		for j := i + 1; j < poolRows; j++ {
			x, y := c[i], c[j]
			if !p.yes[y] {
				continue
			}
			wins, points := p.wins[y]-p.wins[x], p.points[y]%1000-p.points[x]%1000
			if !p.yes[x] || p.who[x].Deleted&HansokuMake != 0 && !p.all[x] ||
				wins > 0 || wins == 0 && points > 0 || wins == 0 && points == 0 && p.beat[y][x] {
				c[i], c[j] = y, x
			}
		}
	}
	counts := func(i int) bool { return p.who[c[i]].Deleted&HansokuMake == 0 || p.all[c[i]] }
	for i := 1; i < int(p.n)-1; i++ {
		x, y, z := c[i], c[i+1], c[i+2]
		if p.wins[x] != p.wins[y] || p.wins[y] != p.wins[z] || p.beat[x][y] != p.beat[y][z] || p.beat[y][z] != p.beat[z][x] ||
			!counts(i) || !counts(i+1) || !counts(i+2) {
			continue
		}
		if b.is("Resolve3WayTiesByScoreType") && p.apart(i, func(who int) int32 { return -p.points[who] }) ||
			b.is("Resolve3WayTiesByTime") && p.apart(i, func(who int) int32 { return p.seconds[who] }) ||
			b.is("Resolve3WayTiesByWeights") && p.apart(i, func(who int) int32 { return p.who[who].Weight }) {
			continue
		}
		p.tie[0], p.tie[c[i]], p.tie[c[i+1]], p.tie[c[i+2]] = true, true, true, true
		return
	}
}

// apart puts three in order, the lowest first, and tells whether they are not all alike.
func (p *pool) apart(i int, by func(who int) int32) bool {
	c := &p.place
	swap := func(a, b int, if_ bool) {
		if if_ {
			c[a], c[b] = c[b], c[a]
		}
	}
	v := func(i int) int32 { return by(c[i]) }
	swap(i, i+1, v(i) > v(i+1))
	swap(i, i+2, v(i) > v(i+2))
	swap(i+1, i+2, v(i+1) > v(i+2))
	swap(i, i+1, v(i) == v(i+1) && p.beat[c[i+1]][c[i]])
	swap(i+1, i+2, v(i+1) == v(i+2) && p.beat[c[i+2]][c[i+1]])
	return v(i) != v(i+1) || v(i+1) != v(i+2)
}

// members are the athletes of a category in the order of the list.
func (b book) members(name string) (list []Person) {
	for _, p := range b.People {
		if here(p) && p.Visible != 0 && p.Category == name {
			list = append(list, p)
		}
	}
	slices.SortStableFunc(list, func(x, y Person) int {
		if n := strings.Compare(strings.ToLower(x.Last), strings.ToLower(y.Last)); n != 0 {
			return n
		}
		return strings.Compare(strings.ToLower(x.First), strings.ToLower(y.First))
	})
	return list
}
