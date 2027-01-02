// SPDX-License-Identifier: GPL-3.0-or-later
// Follows db-matches.c and matches.c in JudoShiai, see NOTICE.

package shiai

import (
	"slices"
	"strconv"
	"strings"
)

/*
A match between two teams is a row like any other, of the category where the teams are. Its points are the
matches won times 10000, and the points of those doubled. After it comes one row for each weight class: the
number of the match between the teams is in the bits of the category, and the number of the row is the weight
class. When the teams are equal there can be one more, with a number of its own and the weight class that was
drawn for it in the bits too.
*/

const (
	subShift   = 16
	classShift = 24
	subMask    = 0x00ff0000
	classMask  = 0x0f000000
	extraMatch = 999
	teamWin    = 10000

	flagTeamEvent = 0x10000 // what a clock is told
	extraRound    = 0x010000
	goldenRound   = 0x020000
)

// event is the category that the match is in.
func (f fight) event() int32 { return f.category & 0xffff }

// sub is the match between two teams that this one is a part of, 0 when it is a match of its own.
func (f fight) sub() int32 { return f.category & subMask >> subShift }

// class is the weight class, counted from 1, that was drawn for an extra match.
func (f fight) class() int32 { return f.category & classMask >> classShift }

// bout is the number in the draw: for a weight class the one of its teams.
func (f fight) bout() int32 {
	if s := f.sub(); s != 0 {
		return s
	}
	return f.number
}

// part is the category as the clocks have it, without the class of an extra match.
func (f fight) part() int32 { return f.category &^ classMask }

// own tells whether a match is fought on a mat: not the one between two teams, which is only the sum.
func (k Category) own(f fight) bool { return k.Deleted&TeamEvent == 0 || f.sub() != 0 }

// onMat tells whether a match is fought on a mat.
func (b book) onMat(f fight) bool {
	k := b.cat(f.category)
	return k == nil || k.own(f)
}

// classes are the names of the weight classes of a category with teams.
func (b book) classes(event string) (list []string) {
	if g := b.rules.group(event); g >= 0 {
		for _, w := range b.rules[g].weights {
			if w.text == "" {
				break
			}
			list = append(list, w.text)
		}
	}
	return list
}

// className is the weight class of a match within a match between teams.
func (b book) className(f fight) string {
	n := f.number
	if n == extraMatch {
		n = f.class()
	}
	if list := b.classes(b.name(f.category)); n > 0 && int(n) <= len(list) {
		return list[n-1]
	}
	return ""
}

// label is the number of a match as it is shown: "3", or "3/-66" in the match 3 between two teams.
func (b book) label(f fight) string {
	s := strconv.Itoa(int(f.bout()))
	switch {
	case f.sub() == 0:
		return s
	case f.number == extraMatch:
		return s + "/*" + b.className(f)
	}
	if class := b.className(f); class != "" {
		return s + "/" + class
	}
	return s + "/" + strconv.Itoa(int(f.number))
}

// title is the category and the number of a match, as on its card.
func (b book) title(f fight) string {
	name, class := b.name(f.category), b.className(f)
	switch {
	case b.onMat(f) && f.sub() == 0:
		return name + " #" + strconv.Itoa(int(f.number))
	case class == "":
		return name
	case f.number == extraMatch:
		name = "*" + name
	}
	return name + " #" + strconv.Itoa(int(f.sub())) + class
}

// team finds who fights for a team: the first one in the list of that club and weight class.
type team map[[2]string]int32

// teams are all who can fight for one.
func (b book) teams() team {
	at := map[string]int{}
	list := slices.Clone(b.Categories)
	slices.SortStableFunc(list, func(x, y Category) int { return b.rules.compare(x.Name, y.Name) })
	for i, k := range list {
		at[k.Name] = i + 1
	}
	in := map[string]bool{}
	t := team{}
	people := slices.Clone(b.People)
	slices.SortStableFunc(people, func(x, y Person) int { return at[x.Category] - at[y.Category] })
	for _, p := range people {
		if in[p.Category] || at[p.Category] == 0 {
			continue
		}
		in[p.Category] = true
		for _, p := range b.members(p.Category) {
			if who := [2]string{p.Club, p.RegCategory}; t[who] == 0 {
				t[who] = p.Index
			}
		}
	}
	return t
}

// real is who fights in a weight class for the team that a row has. Somebody who was put there instead stays.
//
// deviation D-176: JudoShiai looks for a club named as the last name also of whoever was put there, and so takes
// the one who was there before when members have the name of their team.
func (b book) real(t team, event, class string, index int32) int32 {
	p := b.athlete(index)
	if p == nil || class == "" || !b.faults && p.Category != event {
		return index
	}
	if who := t[[2]string{p.Last, class}]; who != 0 {
		return who
	}
	return index
}

// persons puts those who fight in the place of their teams.
func (b book) persons(t team, f fight) fight {
	event := b.name(f.category)
	if f.number != extraMatch {
		class := b.className(f)
		f.blue, f.white = b.real(t, event, class, f.blue), b.real(t, event, class, f.white)
	}
	return f
}

// add puts a new match last. One between two teams gets its weight classes with it.
func (k *desk) add(c Category, f fight) {
	k.fights = append(k.fights, f)
	if c.Deleted&TeamEvent == 0 {
		return
	}
	for i := range k.classes(c.Name) {
		k.fights = append(k.fights, fight{category: c.Index | f.number<<subShift, number: int32(i) + 1, blue: f.blue, white: f.white}) //nolint:gosec // at most 15
	}
}

// met tells the weight classes who the teams are, when it has changed.
//
// deviation D-177: when another team goes on after a result was corrected, JudoShiai lets the first one stay in the
// weight classes. Here they get the right one, and what was fought against the wrong one is taken away.
func (k *desk) met(c Category, was, is fight) {
	if c.Deleted&TeamEvent == 0 || was.blue == is.blue && was.white == is.white {
		return
	}
	part, lost := c.Index|is.number<<subShift, false
	for i := range k.fights {
		f := &k.fights[i]
		if f.part() != part {
			continue
		}
		if k.faults {
			if f.blue == 0 {
				f.blue = is.blue
			}
			if f.white == 0 {
				f.white = is.white
			}
			continue
		}
		if was.blue != is.blue {
			f.blue = is.blue
		}
		if was.white != is.white {
			f.white = is.white
		}
		lost = lost || f.fought()
		f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.legend = 0, 0, 0, 0, 0, 0
	}
	if k.faults {
		return
	}
	k.noExtra(part)
	if m := k.fight(c.Index, is.number); m != nil {
		lost = lost && !was.fought()
		m.bluePoints, m.whitePoints, m.seconds = 0, 0, 0
	}
	if lost {
		k.warn("Match "+c.Name+":"+strconv.Itoa(int(is.number)), "canceled")
	}
}

// silent is a match that JudoShiai does not find again when it has been fought, so that neither the log nor the boards
// are told who won it. deviation D-183: here they are.
func (b book) silent(f fight) bool { return b.faults && f.class() != 0 }

// noExtra takes the extra match of a match between teams away.
func (k *desk) noExtra(part int32) {
	k.fights = slices.DeleteFunc(k.fights, func(f fight) bool { return f.part() == part && f.number == extraMatch })
}

// tally is what the weight classes of a match between teams come to.
type tally struct {
	wins, points, seconds, timed [2]int32
	all, left                    int32
	drawn                        []int32 // the classes that an extra match can be drawn from
	last, extra                  *fight
}

func (k *desk) tally(part int32, extra bool) (t tally) {
	event := k.name(part)
	for i := range k.fights {
		f := &k.fights[i]
		if f.part() != part || f.number == extraMatch && !extra {
			continue
		}
		draw := f.bluePoints == pointsDraw || f.whitePoints == pointsDraw
		if !draw {
			t.all++
		}
		if f.fought() && !draw && f.number != extraMatch && (f.seconds != 0 || k.is("ExtraMatchIfOneCompMissing")) {
			t.drawn = append(t.drawn, f.number)
		}
		if !f.fought() {
			t.left++
		}
		if side := f.winner() - 1; side >= 0 && (f.bluePoints == 0 || f.whitePoints == 0) {
			t.wins[side]++
			if f.number != extraMatch {
				t.points[side] += k.worth(f.bluePoints+f.whitePoints, event)
				if f.seconds != 0 {
					t.seconds[side] += f.seconds
					t.timed[side]++
				}
			}
		}
		if f.blue > realPerson && f.white > realPerson {
			t.last = f
		}
		if f.number == extraMatch {
			t.extra = f
		}
	}
	if k.is("IgnorePointsInTeamEvent") {
		t.points = [2]int32{}
	}
	return t
}

func (t tally) equal() bool { return t.wins[0] == t.wins[1] && t.points[0] == t.points[1] }

// enough is when one team has won more than half of the classes.
func (t tally) enough() bool { return max(t.wins[0], t.wins[1]) > t.all/2 }

// between works out a match between two teams from its weight classes, and makes the extra one.
func (k *desk) between(c Category, part int32) {
	part &^= classMask
	meet := k.fight(c.Index, part&subMask>>subShift)
	if meet == nil {
		return
	}
	// deviation D-178: when a corrected result has made the extra match unnecessary it goes. In JudoShiai it stays, and
	// the teams have no result until it has been fought.
	skip := k.is("SkipUnnecessaryMatches")
	if t := k.tally(part, false); !k.faults && (t.left == 0 && !t.equal() || skip && t.enough()) {
		k.noExtra(part)
		meet = k.fight(c.Index, part&subMask>>subShift)
	} else if f := k.fight(part, extraMatch); !k.faults && t.left != 0 && f != nil {
		f.bluePoints, f.whitePoints, f.seconds = 0, 0, 0 // deviation D-188: it is not to be counted before the rest
	}
	t := k.tally(part, true)
	if t.left == 0 && t.extra == nil && t.equal() {
		if !k.faults { // deviation D-179: the result that was there before a correction is gone. JudoShiai keeps it.
			meet.bluePoints, meet.whitePoints, meet.seconds = 0, 0, 0
		}
		k.oneMore(c, part, t)
		return
	}
	enough := skip && t.enough()
	if enough {
		for i := range k.fights {
			if f := &k.fights[i]; f.part() == part && !f.fought() {
				f.bluePoints, f.whitePoints, f.seconds = pointsDraw, pointsDraw, 0
			}
		}
	}
	if !enough && (t.left != 0 || t.equal()) {
		meet.bluePoints, meet.whitePoints, meet.seconds = 0, 0, 0
		if t.extra != nil {
			t.extra.bluePoints, t.extra.whitePoints, t.extra.seconds = 0, 0, 0
		}
		return
	}
	meet.bluePoints, meet.whitePoints, meet.seconds = t.wins[0]*teamWin+t.points[0], t.wins[1]*teamWin+t.points[1], 0
	side := 1
	if meet.blueWon() {
		side = 0
	}
	if t.timed[side] != 0 {
		meet.seconds = t.seconds[side] / t.timed[side]
	}
}

// oneMore draws a weight class of those that were fought, and lets the two meet again.
//
// deviation D-185: not before both teams are known. JudoShiai then writes a match that is in no category.
func (k *desk) oneMore(c Category, part int32, t tally) {
	if t.last == nil || k.number("ExtraMatchInTeamsPointsTie") == 0 {
		return
	}
	f := fight{category: part, number: extraMatch, blue: t.last.blue, white: t.last.white}
	mat := k.matOf(*t.last)
	if len(t.drawn) > 0 {
		class, names, all := t.drawn[k.dice(len(t.drawn))], k.classes(c.Name), []string{}
		for _, n := range t.drawn {
			if int(n) <= len(names) {
				all = append(all, names[n-1])
			}
		}
		if int(class) > len(names) {
			return
		}
		// deviation D-180: the two who met in that class meet again, also somebody who was put there instead. JudoShiai looks for
		// them from the last class.
		if row := k.fight(part, class); !k.faults && row != nil {
			f.blue, f.white = row.blue, row.white
		}
		who := k.teams()
		f.blue, f.white = k.real(who, c.Name, names[class-1], f.blue), k.real(who, c.Name, names[class-1], f.white)
		f.category |= class << classShift
		k.told = append(k.told, "Draw was done from categories "+strings.Join(all, " ")+"|Drawn category: "+names[class-1])
	}
	k.fights = append(k.fights, f)
	if mat != 0 {
		k.freeze(k.fight(part, extraMatch), mat, 1, false)
	}
}

// matsOf is where the matches of a team event are.
func (k *desk) matsOf(category int32) map[int32]bool {
	at := map[int32]bool{}
	for _, f := range k.fights {
		if mat := k.matOf(f); f.event() == category&0xffff && f.sub() != 0 && mat != 0 {
			at[mat] = true
		}
	}
	return at
}

// begun tells whether a weight class has been fought.
//
// deviation D-186: a drawing of teams stays from the first match. In JudoShiai it can be taken away, with the results,
// until one team has won.
func (b book) begun(c Category) bool {
	return !b.faults && c.Deleted&TeamEvent != 0 && slices.ContainsFunc(b.fights, func(f fight) bool {
		return f.event() == c.Index && f.sub() != 0 && f.fought()
	})
}

// teamText is what a team got in a match: the classes it won, and its points.
func teamText(points int32) string { return strconv.Itoa(int(points/teamWin)) + "/" + sumText(points) }

// cellText is a result on the sheet of a pool.
func (b book) cellText(points int32, k Category) string {
	if k.Deleted&TeamEvent != 0 {
		return teamText(points)
	}
	return b.pointsText(points, k.Name)
}
