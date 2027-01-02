// SPDX-License-Identifier: GPL-3.0-or-later
// Follows write-results.c, util.c and sheets.c in JudoShiai, see NOTICE.

package shiai

// How a match ended, for the sheet with the medals. JudoShiai has one list of these for the program and another for the
// windows, where 12 is KG, 9 is FG and 7 is TT.
const (
	endedNoShow  = 12
	endedDirect  = 24 // 24 to 26 cannot be chosen in any window
	endedBothOut = 25
	endedNeither = 26
	medalRows    = 5
	medalGold    = 1
	medalSilver  = 2
	medalBronze  = 3
)

// results are who comes where in the lists of results. On the sheet a match where both were out also gives places.
func (b book) results(k Category) []SheetEnd {
	if b.said != nil {
		return b.said[k.Index]
	}
	p := b.ranked(k)
	if p == nil {
		list, _ := b.medals(k, b.fights)
		if k.written != nil && b.faults {
			return nil // deviation D-206: who won is only on the sheet
		}
		return known(list)
	}
	list := b.inOrder(p, k.Name)
	need, two := b.isFor("WinNeededForMedal", k.Name), b.isFor("TwoPoolBronzes", k.Name)
	for i := range list {
		// With two bronzes in a pool the first four are in the list also without a win, as in JudoShiai.
		if at := p.place[i+1]; p.who[at] == nil || p.who[at].Deleted&HansokuMake != 0 || p.wins[at] == 0 && need && !(two && i < 4) {
			list[i].Who = 0
		}
	}
	return list
}

// ranked is the pool that decides a category, nil when matches do.
func (b book) ranked(k Category) *pool {
	switch {
	case k.pools() == 1:
		return b.standing(k, b.fights)
	case k.System == systemTwoPools2:
		return b.lastPool(k, b.fights)
	}
	return nil
}

// medalists are those on the rows of the sheet with the medals, and which medal each of them has.
func (p *printer) medalists(k Category, rows int) (who []*Person, medal []int) {
	all, tied := make([]*Person, medalRows), make([]bool, medalRows)
	if p.said != nil { // given.go: as the hall has it
		medal = make([]int, medalRows)
		at := 0
		for _, e := range p.said[k.Index] {
			if a := p.athlete(e.Who); a != nil && e.Place <= medalBronze {
				if at = max(at, e.Place-1); at < rows {
					all[at], medal[at] = a, e.Place
					at++
				}
			}
		}
		return all[:rows], medal[:rows]
	}
	if k.ours() {
		if q := p.ranked(k); q == nil { // deviation D-65: every system
			list, m := p.medals(k, p.fights)
			if f := m[p.finalOf(k)]; f.bothOut() {
				// deviation D-92: JudoShiai gives gold to one of two who were both out, though its own list of results does not
				list[0], list[1] = SheetEnd{medalSilver, f.blue}, SheetEnd{medalSilver, f.white}
			}
			medal = make([]int, medalRows)
			for i, e := range list {
				if k.written == nil && k.tree() == nil && i >= 2 && !m[p.finalOf(k)-4+i].fought() && k.System != systemTwoPools3 || i == 2 && k.System == systemTwoPools3 && !m[p.finalOf(k)-1].fought() {
					continue // the semifinal is still to come
				}
				if i < rows && e.Place <= medalBronze && e.Who >= realPerson {
					if a := p.athlete(e.Who); a != nil && (p.draw != drawCanadian || a.Deleted&HansokuMake == 0) {
						all[i], medal[i] = a, e.Place
					}
				}
			}
			return all[:rows], medal[:rows]
		} else if q.finished {
			all = p.poolMedals(k, q)
			for i := range min(int(q.n), medalRows) {
				tied[i] = q.tie[q.place[i+1]]
			}
		}
	}
	if rows == medalRows-1 && all[rows] != nil {
		rows++ // three who share the silver, and the one after them
	}
	return all[:rows], p.medalNames(all, tied)[:rows]
}

// finalOf is the number of the last match.
func (b book) finalOf(k Category) int {
	n := int(inPools(k.System, k.Count))
	switch {
	case k.written != nil: // there need not be one
		return 0
	case k.tree() != nil:
		return k.tree().medals[2]
	case k.System == systemFourPools:
		return n + 7
	case k.System == systemTwoPools:
		return n + 3
	}
	return n + 2
}

// poolMedals are the medals in a category that a pool decides. Here the rules of the whole competition count,
// not those of an age group.
func (p *printer) poolMedals(k Category, q *pool) []*Person {
	all, n := make([]*Person, medalRows), int(q.n)
	need, equal := p.is("WinNeededForMedal"), p.is("Resolve3WayTiesByTime") || p.is("Resolve3WayTiesByWeights")
	at := func(i int) *Person { return q.who[q.place[i]] }
	wins := func(i int) int32 { return q.wins[q.place[i]] }
	out := func(i int) bool { return at(i) == nil || at(i).Deleted&HansokuMake != 0 }
	ended := func(i int, as ...int32) bool {
		for _, l := range as {
			if q.fights[i].legend == l {
				return true
			}
		}
		return false
	}
	switch {
	case k.System == systemTwoPools2:
		for i := 1; i <= 3; i++ {
			if !need || wins(i) != 0 {
				all[i-1] = at(i)
			}
		}
		return all
	case k.System == systemBestOf3:
		if ended(1, endedNeither) && ended(2, endedNeither) {
			return all
		}
		first, second := true, true
		oneWon := (q.wins[1] == 0) != (q.wins[2] == 0)
		some := ended(1, endedBothOut) || ended(2, endedBothOut) || ended(3, endedBothOut)
		switch {
		case ended(1, endedBothOut) && (ended(2, endedNeither) || ended(2, endedBothOut) && ended(3, endedBothOut, endedNeither)):
			if need {
				return all
			}
			first, second = !out(1), !out(2)
		case q.wins[1] != 0 && q.wins[1] == q.wins[2] && q.points[1] == q.points[2] && (some || ended(3, endedNeither)):
			first, second = !out(1), !out(2)
		case oneWon && some:
			second = !need
		// The one who did not come to any of the matches has no medal. deviation D-91: 7, which is TT, is not such an end.
		case wins(1) != 0 && wins(2) == 0 && ended(1, endedNoShow) && ended(2, endedNoShow), ended(2, endedDirect):
			second = false
		default:
			first, second = !out(1), !out(2) && (!need || wins(2) != 0)
		}
		if first {
			all[0] = at(1)
		}
		if first && second { // the rows are filled from the top, to the first one without a medal
			all[1] = at(2)
		}
		return all
	}
	if ended(1, endedBothOut) && ended(2, endedBothOut) && ended(3, endedBothOut) {
		return all
	}
	none := func(i int) bool { return out(i) || need && wins(i) == 0 && (n != 3 || i != 3) }
	var has [medalRows]int
	medal := medalGold
	if !out(1) {
		has[0] = medal
	}
	for i := 2; i <= min(n, medalRows); i++ {
		if none(i) {
			medal++
			continue
		}
		if equal || !q.tie[q.place[i-1]] || !q.tie[q.place[i]] {
			medal++
		}
		has[i-1] = medal
	}
	if n >= 4 {
		if p.is("TwoPoolBronzes") && has[2] == medalBronze && (!need || wins(4) != 0) {
			has[3] = medalBronze
		}
	}
	for i := 0; i < min(n, medalRows) && has[i] > 0 && has[i] <= medalBronze; i++ {
		if !none(i + 1) {
			all[i] = at(i + 1)
		}
	}
	return all
}

// medalNames are the medals: by row, but for three who are equal.
func (p *printer) medalNames(all []*Person, ties []bool) (medal []int) {
	equal, three := p.is("Resolve3WayTiesByTime") || p.is("Resolve3WayTiesByWeights"), 0
	for i, a := range all {
		has := min(i+1, medalBronze)
		if a == nil || p.draw == drawCanadian && a.Deleted&HansokuMake != 0 {
			all[i] = nil
			medal = append(medal, 0)
			continue
		}
		tied := ties[i] || a.Deleted&poolTie != 0
		switch {
		case equal:
		case i < 3 && three == 0 && tied:
			three = i + 1
		case i == 1 && three == medalGold:
			has = medalGold
		case i == 3 && three == medalGold && !tied:
			has, three = medalSilver, 0
		case i >= 2 && tied && three != 0:
			has = three
		case i >= 3 && tied && three == 0:
			has = 0
		}
		medal = append(medal, has)
	}
	return medal
}
