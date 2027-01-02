// SPDX-License-Identifier: GPL-3.0-or-later
// Follows set-categories.c, names.c, drawing.c and match-data.c in JudoShiai, see NOTICE.

package shiai

import (
	"fmt"
	"strings"
)

const (
	male   = 1
	female = 2
)

type weightClass struct {
	weight int32
	text   string
}

type ageGroup struct {
	age, flags int32
	name       string
	weights    []weightClass
	times
}

// rules are the age groups and weights of a competition.
type rules []ageGroup

func newRules(classes []Class) (r rules) {
next:
	for _, c := range classes {
		if c.Weight == 0 {
			continue
		}
		for i := range r {
			if g := &r[i]; g.name == c.Name && g.flags&3 == c.Flags&3 {
				g.age, g.flags, g.times = c.Age, c.Flags, c.times // the last one counts
				g.weights = append(g.weights, weightClass{c.Weight, c.WeightText})
				continue next
			}
		}
		r = append(r, ageGroup{c.Age, c.Flags, c.Name, []weightClass{{c.Weight, c.WeightText}}, c.times})
	}
	return r
}

// group finds the age group a category belongs to: "U11-30" is in "U11". -1 when there is none.
func (r rules) group(category string) int {
	if category == "" {
		return -1
	}
	at := strings.LastIndexByte(category, '-')
	if at < 0 {
		at = strings.LastIndexByte(category, '+')
	}
	name, weight := category, ""
	if at >= 0 {
		name, weight = category[:at], category[at:]
	}
	m, f := -1, -1
	for i, g := range r {
		if g.name != name {
			continue
		}
		if g.flags&male != 0 {
			m = i
		} else if g.flags&female != 0 {
			f = i
		}
	}
	switch {
	case m >= 0 && f >= 0: // the same name for both: the weight tells
		if at < 0 {
			return -1
		}
		for _, w := range r[m].weights {
			if w.text == weight {
				return m
			}
		}
		return f
	case m >= 0:
		return m
	}
	return f
}

// weightIn is the weight class a category is for.
func (g ageGroup) weightIn(category string) int {
	for i, w := range g.weights {
		if w.text != "" && strings.Contains(category, w.text) {
			return i
		}
	}
	return -1
}

func (r rules) groupFor(age, gender int32) int {
	at := -1
	for i, g := range r {
		if age <= g.age && gender == g.flags&3 && (at < 0 || g.age < r[at].age) {
			at = i
		}
	}
	return at
}

func (g ageGroup) weightFor(grams int32) int {
	at := -1
	for i, w := range g.weights {
		if grams <= w.weight && (at < 0 || w.weight < g.weights[at].weight) {
			at = i
		}
	}
	return at
}

// correct is the category for someone of this age, gender and weight, who is entered in now.
// With best false a lighter athlete stays in the category entered. Empty when there is none.
func (r rules) correct(age, grams, gender int32, now string, best bool) string {
	at := -1
	if now != "" && (age == 0 || gender == 0) {
		if at = r.group(now); at >= 0 {
			if age == 0 {
				age = r[at].age
			}
			if gender == 0 {
				gender = r[at].flags & 3
			}
		}
	}
	if age == 0 || gender == 0 {
		return ""
	}
	if at < 0 {
		at = r.groupFor(age, gender)
	}
	if at < 0 {
		return ""
	}
	g, entered := r[at], int32(0)
	if now != "" {
		if w := g.weightIn(now); w >= 0 {
			entered = g.weights[w].weight
		}
	}
	if grams == 0 || entered > grams && !best {
		grams = entered
	}
	if grams == 0 {
		return g.name
	}
	w := g.weightFor(grams)
	if w < 0 {
		return ""
	}
	return g.name + g.weights[w].text
}

// official tells whether the category is one that the ages and weights make.
func (r rules) official(category string) bool {
	at := r.group(category)
	if at < 0 {
		return false
	}
	w := r[at].weightIn(category)
	return w >= 0 && category == r[at].name+r[at].weights[w].text
}

// fit tells whether an athlete weighs right for the category, between the limit below and its own. The
// scale is milder, as in JudoShiai: it lets a lighter one stay. Someone who is not placed yet is held against the category entered.
func (r rules) fit(p Person) (int, string) {
	in := p.Category
	if in == "" || in == Unplaced {
		in = p.RegCategory
	}
	at := r.group(in)
	if p.Weight <= 0 || at < 0 {
		return 0, ""
	}
	w := r[at].weightIn(in)
	if w < 0 { // a category of its own making has no limit we know
		return 0, ""
	}
	right := r[at].weightFor(p.Weight)
	switch right {
	case w:
		return 1, ""
	case -1:
		return 2, ""
	}
	return 2, r[at].name + r[at].weights[right].text
}

// compare puts categories in the order they are shown.
func (r rules) compare(a, b string) int {
	x, y := r.group(a), r.group(b)
	if x < 0 && y >= 0 {
		return -1
	}
	if y < 0 && x >= 0 {
		return 1
	}
	if x >= 0 && y >= 0 {
		g, h := r[x], r[y]
		if g.age != h.age {
			return int(g.age - h.age)
		}
		if g.flags&male != 0 && h.flags&female != 0 {
			return 1
		}
		if g.flags&female != 0 && h.flags&male != 0 {
			return -1
		}
		v, w := g.weightIn(a), h.weightIn(b)
		if v < 0 && w >= 0 {
			return -1
		}
		if w < 0 && v >= 0 {
			return 1
		}
		if v >= 0 && w >= 0 && g.weights[v].weight != h.weights[w].weight {
			return int(g.weights[v].weight - h.weights[w].weight)
		}
	}
	return strings.Compare(a, b)
}

/* first names */

var crc = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for range 8 {
			if c&1 != 0 {
				c = c>>1 ^ 0xEDB88320
			} else {
				c >>= 1
			}
		}
		t[i] = c
	}
	return
}()

// genderOf guesses from the first name: male, female, both or 0.
func genderOf(first string) (g int32) {
	if i := strings.IndexFunc(first, func(r rune) bool { return r == '-' || r <= ' ' }); i >= 0 {
		first = first[:i]
	}
	h := uint32(0xffffffff)
	for _, b := range []byte(strings.ToUpper(first)) {
		if b >= 0x80 { // as when compiled where char has a sign: the text ends here
			break
		}
		h = h>>8 ^ crc[(h^uint32(b))&0xff]
	}
	h &= 0xfffff
	for _, n := range defaults.Men {
		if n == h {
			g |= male
		}
	}
	for _, n := range defaults.Women {
		if n == h {
			g |= female
		}
	}
	return g
}

func (p Person) gender() int32 {
	switch {
	case p.Deleted&Male != 0:
		return male
	case p.Deleted&Female != 0:
		return female
	}
	return genderOf(p.First)
}

/* systems */

// The drawing systems, numbered as in JudoShiai's own settings.
var Systems = []string{"International System", "Finnish System", "Swedish System", "Estonian System", "Spanish System", "Norwegian System",
	"British System", "Australian System", "Danish System", "Polish System", "Slovakian System", "Ukrainian System", "German System", "Canadian System"}

const (
	drawInternational = 0
	drawFinnish       = 1
	drawSwedish       = 2
	drawEstonian      = 3
	drawSpanish       = 4
	drawNorwegian     = 5
	drawBritish       = 6
	drawUkrainian     = 11
	drawCanadian      = 13
)

// Wanted is a system that can be chosen for a category.
type Wanted struct {
	Number int32  `json:"n"`
	Table  int32  `json:"table,omitempty"` // which one, among those of one's own
	Name   string `json:"name"`
}

// wanted are those that can be chosen, in the order of the menu. Systems of one's own come first.
func (d *Data) wanted(draw int) []Wanted {
	list := standard(draw)
	if len(d.systems) == 0 {
		return list
	}
	own := []Wanted{{Number: wantCustom, Name: "* Customized *"}}
	for _, s := range d.systems {
		own = append(own, Wanted{wantCustom, s.table, s.long})
	}
	list[0].Name = "* Default *"
	return append(own, list...)
}

func standard(draw int) []Wanted {
	fin, single := "FIN Double Repechage", "SWE Single Repechage"
	if draw == drawUkrainian {
		fin = "UKR Double Repechage"
	}
	if draw == drawBritish {
		single = "GBR Simple Repechage"
	}
	return []Wanted{{Number: 0, Name: "Default"}, {Number: 18, Name: "Best of 3"}, {Number: 1, Name: "Pool"}, {Number: 2, Name: "Double Pool"}, {Number: 15, Name: "Double Pool 2"}, {Number: 21, Name: "Double Pool 3"}, {Number: 9, Name: "Quad Pool"},
		{Number: 3, Name: fin}, {Number: 8, Name: single}, {Number: 4, Name: "SWE Double Repechage"}, {Number: 5, Name: "SWE Direct Repechage"}, {Number: 6, Name: "EST Double Elimination"},
		{Number: 20, Name: "EST Double Elim One Bronze"}, {Number: 10, Name: "ESP Double Lost"}, {Number: 11, Name: "IJF Quarter Final Repechage"}, {Number: 12, Name: "ESP Simple Repechage"},
		{Number: 7, Name: "Single Elimination"}, {Number: 13, Name: "Modified Double Elimination"}, {Number: 14, Name: "FIN Double Repechage One Bronze"}, {Number: 16, Name: "Double Lost"},
		{Number: 17, Name: "GBR Knock Out"}, {Number: 19, Name: "DEN Double Elimination"}, {Number: 23, Name: "GER Double Repechage"}, {Number: 24, Name: "CDN Mod Dbl Elimination"}}
}

const (
	wantDefault = 0
	wantBestOf3 = 18
	wantCustom  = 22
	wantIJF     = 11
	tableIJF    = 7
)

// tableOf is the kind of repechage for a wanted system.
var tableOf = [25]int32{3: 0, 4: 1, 5: 2, 6: 3, 7: 4, 8: 5, 10: 6, 11: 7, 12: 8, 13: 9, 14: 10, 16: 11, 17: 12, 19: 13, 20: 14, 23: 15, 24: 16}

var tableNames = [17]string{"FIN Dbl Repchg", "SWE Dubb återkv", "SWE Dir återkv", "EST D klass", "No Repechg", "SWE Enkelt återkv", "ESP Dbl Lost",
	"IJF Qrt Final Rep", "ESP Simple Rep", "Modified Dbl Elim", "FIN Dbl Repchg One Bronze", "Double Lost", "GBR Knock Out", "DEN Dbl Elim",
	"EST D klass 1 brz", "GER Repchg", "CDN Mod Dbl Elim"}

const knockout = 3 // the smallest: 8 places

// systemFor is how a category with n athletes is drawn, with which table, and the choice that gave it.
func (d *Data) systemFor(r rules, draw int, c Category, n int32) (system, table, want int32) {
	if c.System != 0 {
		return c.System, c.Table, c.Wanted
	}
	want, table = c.Wanted, c.Table
	if want == wantCustom {
		if s := d.ownSystem(table); s != nil && s.fits(n) {
			return systemCustom, table, want
		} else if s = d.fitting(n); s != nil {
			return systemCustom, s.table, want
		}
		want, table = wantDefault, 0
	}
	age, young := int32(0), false
	if g := r.group(c.Name); g >= 0 {
		age = r[g].age
		young = age <= 10
	}
	if want == wantDefault {
		want = 0
		if sys, t, ok := d.defaultSystem(draw, age, n); ok {
			want, table = sys, t
		}
	}
	if want == wantCustom { // the default is one of one's own
		return systemCustom, table, want
	}
	in := func(from, to int32) bool { return n >= from && n <= to }
	places := func() int32 { // the smallest knockout with room for all
		size := int32(knockout)
		for ; size < knockout+4 && 8<<(size-knockout) < n; size++ {
		}
		return size
	}
	switch {
	case n == 2 && (want == 18 || want == wantDefault):
		return systemBestOf3, table, want
	case n <= 5 && (want == 1 || want == wantDefault), n <= 7 && want == 1:
		return systemPool, table, want
	case in(6, 12) && want == 2:
		return systemTwoPools, table, want
	case in(6, 12) && want == 15:
		return systemTwoPools2, table, want
	case in(6, 12) && want == 21:
		return systemTwoPools3, table, want
	case in(8, 20) && want == 9:
		return systemFourPools, table, want
	case in(6, 10) && want == wantDefault && (draw == drawSpanish || draw == drawNorwegian):
		return systemTwoPools, table, want
	case in(6, 7) && want == wantDefault:
		if draw == drawInternational {
			return knockout, tableIJF, want
		} else if draw == drawEstonian {
			return knockout, table, want
		}
		return systemTwoPools, table, want
	case n > 16 && want == 10:
		return min(max(places(), knockout+2), knockout+3), tableIJF, want
	case n > 64 && want != 3 && want != wantIJF:
		want = wantIJF
		if draw == drawFinnish {
			want = 3
		}
	case want == wantDefault:
		switch draw {
		case drawInternational:
			want = wantIJF
		case drawSwedish:
			want = 5
		case drawEstonian:
			if young {
				want = 6
			}
		case drawSpanish:
			want = wantIJF
			if young && n <= 16 {
				want = 10
			}
		case drawNorwegian:
			want = 4
		case drawBritish:
			want = 17
		}
	}
	table = 0
	if want >= 0 && int(want) < len(tableOf) {
		table = tableOf[want]
	}
	return places(), table, want
}

func (d *Data) defaultSystem(draw int, age, n int32) (want, table int32, ok bool) {
	for i := 1; i <= 6; i++ {
		var oldest, from, to, sys, t int32
		// An empty one is for everybody, and the country decides, as in JudoShiai.
		_, _ = fmt.Sscan(d.info(draw, fmt.Sprintf("DefaultCat%d", i)), &oldest, &from, &to, &sys, &t)
		if (age == 0 || oldest == 0 || age <= oldest) && n >= from && (n <= to || to == 0) {
			return sys, t, true
		}
	}
	return 0, 0, false
}

// info is a value from the file, or what JudoShiai would put there for this drawing system.
func (d *Data) info(draw int, item string) string {
	if v, ok := d.Info[item]; ok {
		return v
	}
	if draw >= 0 && draw < len(defaults.Systems) {
		for _, i := range defaults.Systems[draw].Info {
			if i[0] == item {
				return i[1]
			}
		}
	}
	return ""
}

// describe is the text for how a category with n athletes is drawn.
func (d *Data) describe(r rules, draw int, c Category, n int32) string {
	system, table, _ := d.systemFor(r, draw, c, n)
	switch system {
	case 1:
		if n == 1 {
			return ""
		}
		if n == 2 {
			if d.info(draw, "three_matches_for_two") == "1" {
				return "Best of 3"
			}
			return "One match"
		}
		return "Pool"
	case 2:
		return "Double Pool"
	case 9:
		return "Quad Pool"
	case 10:
		return "Double Pool 2"
	case 11:
		return "Best of 3"
	case 12:
		return "Double Pool 3"
	case 13:
		if s := d.ownSystem(table); s != nil {
			return s.long
		}
		return "Custom"
	}
	if table < 0 || int(table) >= len(tableNames) {
		return ""
	}
	if table == 0 && draw == drawUkrainian {
		return "UKR Dbl Repchg"
	}
	if table == 5 && draw == drawBritish {
		return "GBR Simple Repchg"
	}
	return tableNames[table]
}
