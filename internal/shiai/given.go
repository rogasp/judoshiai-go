// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
)

/* the web pages of a competition that comes from CompDesk and not from a file */

// GivenSetting is a number that decides how a category is shown. Class 0 is for all of them.
type GivenSetting struct {
	Class int32  `json:"class"`
	Name  string `json:"name"`
	Value int32  `json:"value"`
}

// Given is what CompDesk says about a competition: what everyone may see, the kind of bracket, how a match was won, the
// settings and the place. Names are already shortened, and there is no grade, country, weight, year of birth or ID.
type Given struct {
	Event struct {
		Name     string `json:"name"`
		StartsOn string `json:"startsOn"` // 2027-01-31
	} `json:"event"`
	Venue    string         `json:"venue"`
	Settings []GivenSetting `json:"settings"`
	Show     struct {
		Mats    bool `json:"mats"`
		Tree    bool `json:"tree"`
		Results bool `json:"results"`
	} `json:"show"`
	Mats    []OnlineMat  `json:"mats"`
	Classes []givenClass `json:"classes"`
}

type givenClass struct {
	Class    int32  `json:"class"`
	Name     string `json:"name"`
	Mat      int32  `json:"mat"`
	System   int32  `json:"system"`
	Table    int32  `json:"table"`
	Count    int32  `json:"count"`
	Athletes []struct {
		ID    int32  `json:"id"`
		First string `json:"first"`
		Last  string `json:"last"`
		Club  string `json:"club"`
	} `json:"athletes"`
	Matches []onlineMatch `json:"matches"`
	Places  []onlinePlace `json:"places"`
}

// What decides how a sheet looks, for the whole competition and for one category. "Draw" is the drawing system. That weights decide
// between three is not here, for the weights are not known.
const settingDraw = "Draw"

var (
	settingsForAll = []string{"IpponValue", "WazaariValue", "YukoValue", "HanteiValue", "IpponValue2", "WazaariValue2", "YukoValue2", "HanteiValue2",
		"KeepLosersPoints", "Resolve3WayTiesByScoreType", "Resolve3WayTiesByTime", "SwitchGis", "WhiteFirst", "three_matches_for_two"}
	settingsForOne = []string{"Rules2017", "Rules2018", "UseConf2", "TwoPoolBronzes"}
)

const mostSetting = 10000

// settings are those of the categories that are shown. The rules of the age groups are worked out here, for they are not sent.
func (b book) settings(shown []Category) []GivenSetting {
	yes := map[bool]int32{true: 1}
	list := []GivenSetting{{0, settingDraw, int32(b.draw)}} //nolint:gosec // a handful
	for _, name := range settingsForAll {
		list = append(list, GivenSetting{0, name, min(max(b.number(name), 0), mostSetting)})
	}
	for _, name := range settingsForOne {
		list = append(list, GivenSetting{0, name, yes[b.is(name)]})
		for _, k := range shown {
			if is := b.isFor(name, k.Name); is != b.is(name) {
				list = append(list, GivenSetting{k.Index, name, yes[is]})
			}
		}
	}
	return list
}

// Pages are the web pages. The same as those from the program in the hall as far as what is given goes.
func (g *Given) Pages(lang string) ([]SiteFile, error) {
	p := g.printer(lang)
	s := p.site(Site{Statistics: true, Auto: true}, pageKinds{sheets: g.Show.Tree, athletes: g.Show.Tree, medals: g.Show.Results, statistics: g.Show.Tree && g.Show.Results, next: g.Show.Mats})
	s.count()
	s.groups, s.other = nil, counted{} // the age groups are not known
	s.total.People = 0                 // also those who have neither a match nor a place, and are not told
	for _, k := range g.Classes {
		s.total.People += k.Count
	}
	known := s.total.Matches
	for _, f := range s.fights {
		if s.cat(f.category) != nil && f.fought() && s.timeOf(f) == "" {
			known--
		}
	}
	s.total.Time = s.total.allTimes / max(known, 1)
	s.write(nil, nil)
	return s.files, s.err
}

// The most of what is drawn. In the hall the program itself has made the numbers. Here they come from anyone who runs a
// competition, and must not stop the pages of the others.
const (
	mostCount  = 1000
	mostSystem = 99
	mostTable  = 999
	mostNumber = 10000
	mostPlace  = 99
)

// sane leaves out what no competition has: categories and matches with impossible numbers, and people who are not there.
func (g *Given) sane() {
	classes := map[int32]bool{}
	g.Classes = slices.DeleteFunc(g.Classes, func(k givenClass) bool {
		bad := k.Class < 1 || classes[k.Class] || k.Count < 0 || k.Count > mostCount || k.System < 0 || k.System > mostSystem || k.Table < 0 || k.Table > mostTable
		classes[k.Class] = true
		return bad
	})
	for i := range g.Classes {
		k := &g.Classes[i]
		if k.Mat < 0 || k.Mat > mostOnMat {
			k.Mat = 0
		}
		people, numbers := map[int32]bool{}, map[int32]bool{}
		for _, a := range k.Athletes {
			people[a.ID] = a.ID >= realPerson
		}
		known := func(who *int32) *int32 {
			if who != nil && *who >= realPerson && !people[*who] || who != nil && *who < 0 {
				return nil
			}
			return who
		}
		k.Matches = slices.DeleteFunc(k.Matches, func(m onlineMatch) bool {
			bad := m.Number < 1 || m.Number > mostNumber || numbers[m.Number]
			numbers[m.Number] = true
			return bad
		})
		for j := range k.Matches {
			m := &k.Matches[j]
			m.First, m.Second, m.Seconds = known(m.First), known(m.Second), min(max(m.Seconds, 0), mostTime)
		}
		k.Places = slices.DeleteFunc(k.Places, func(o onlinePlace) bool { return o.Place < 1 || o.Place > mostPlace || !people[o.Athlete] })
	}
}

func (g *Given) printer(lang string) *printer {
	g.sane()
	d, own, draw := Data{Info: map[string]string{}}, map[string]map[string]bool{}, 0
	names := map[int32]string{}
	for _, k := range g.Classes {
		names[k.Class] = k.Name
	}
	for _, x := range g.Settings {
		switch name, ok := names[x.Class]; {
		case x.Value < 0 || x.Value > mostSetting:
		case x.Class == 0 && x.Name == settingDraw:
			if int(x.Value) < len(Systems) {
				draw = int(x.Value)
			}
		case x.Class == 0:
			d.Info[x.Name] = strconv.Itoa(int(x.Value))
		case ok:
			if own[name] == nil {
				own[name] = map[string]bool{}
			}
			own[name][x.Name] = x.Value != 0
		}
	}
	w, ok := wordLists[lang]
	if !ok {
		lang, w = "en", wordLists["en"]
	}
	p := &printer{as: &writing{}, book: book{Data: &d, draw: draw, said: map[int32][]SheetEnd{}, quiet: !g.Show.Results, own: own}, Look: Look{Lang: lang, NoGrade: true}, words: w, name: g.Event.Name, place: g.Venue,
		order: map[int32][]next{}, won: map[int32]won{}, hidden: map[int32]bool{}, gone: map[int32]bool{}, given: true}
	p.date = written(g.Event.StartsOn, d.info(draw, "DateFormat"))
	people := map[int32]int{}
	for _, k := range g.Classes {
		d.Categories = append(d.Categories, Category{Index: k.Class, Name: k.Name, Mat: k.Mat, System: k.System, Table: k.Table, Count: k.Count})
		for _, a := range k.Athletes {
			if a.ID < realPerson {
				continue
			}
			x := Person{Index: a.ID, First: a.First, Last: a.Last, Club: a.Club, Category: k.Name, Visible: 1}
			if i, twice := people[a.ID]; twice { // in more than one category: the one where least is said counts
				if h := &d.People[i]; len(x.First)+len(x.Last) < len(h.First)+len(h.Last) {
					h.First, h.Last, h.Club = x.First, x.Last, x.Club
				}
				continue
			}
			people[a.ID] = len(d.People)
			d.People = append(d.People, x)
		}
		for _, m := range k.Matches {
			f := fight{category: k.Class, number: m.Number, blueScore: m.FirstScore.whole(), whiteScore: m.SecondScore.whole(), seconds: m.Seconds}
			if m.First != nil {
				f.blue = *m.First
			}
			if m.Second != nil {
				f.white = *m.Second
			}
			switch {
			case m.Winner == nil && m.Points == pointsDraw:
				f.bluePoints, f.whitePoints = pointsDraw, pointsDraw
			case m.Winner != nil && *m.Winner == 1:
				f.bluePoints = max(m.Points, 1)
			case m.Winner != nil:
				f.whitePoints = max(m.Points, 1)
			}
			d.fights = append(d.fights, f)
		}
		for _, o := range k.Places {
			p.said[k.Class] = append(p.said[k.Class], SheetEnd{o.Place, o.Athlete})
		}
	}
	for _, a := range d.People {
		if a.First == "" && a.Last == "" {
			p.hidden[a.Index] = true
		}
	}
	for _, k := range d.Categories {
		p.whoIsOut(k)
	}
	for _, m := range g.Mats {
		if m.Mat < 1 || m.Mat > mostOnMat {
			continue
		}
		p.mats = max(p.mats, m.Mat)
		for _, n := range m.Next {
			for _, f := range d.fights {
				if f.category == n.Class && f.number == n.Number {
					p.order[m.Mat] = append(p.order[m.Mat], next{fight: f})
				}
			}
		}
	}
	return p
}

func (x onlineScore) whole() int32 {
	return (x.Ippon&15)<<16 | (x.Wazaari&15)<<12 | (x.Yuko&15)<<8 | x.Shido&15
}

// whoIsOut finds those who may not go on after hansoku-make. It is not told, but it can be seen: the category has gone on
// although they have matches left in their pool. Those matches do not count, for anyone. When it cannot be seen which of two it
// is, neither is.
func (b book) whoIsOut(k Category) {
	n := b.matches(k.System, k.Count)
	if k.pools() == 0 || n == 0 {
		return
	}
	on, lost, left := len(b.said[k.Index]) > 0, map[int32]bool{}, []fight{}
	for _, f := range b.fights {
		if f.category != k.Index {
			continue
		}
		if f.number > n {
			on = on || f.blue >= realPerson || f.white >= realPerson
		} else if f.blue >= realPerson && f.white >= realPerson && !f.fought() {
			left = append(left, f)
		}
		lost[f.blue], lost[f.white] = lost[f.blue] || f.blueScore&hansokuMakeScore != 0, lost[f.white] || f.whiteScore&hansokuMakeScore != 0
	}
	placed := map[int32]bool{}
	for _, o := range b.said[k.Index] {
		placed[o.Who] = true
	}
	if b.twoWereEnough(k, left) {
		return
	}
	for on && len(left) > 0 {
		weight := map[int32]int{}
		for _, f := range left {
			for _, who := range []int32{f.blue, f.white} {
				weight[who] += 4
			}
		}
		most, who, several := 0, int32(0), false
		for a, w := range weight {
			if lost[a] {
				w += 2
			}
			if !placed[a] {
				w++
			}
			if w > most {
				most, who, several = w, a, false
			} else if w == most {
				several = true
			}
		}
		if several {
			return
		}
		b.athlete(who).Deleted |= HansokuMake
		left = slices.DeleteFunc(left, func(f fight) bool { return f.blue == who || f.white == who })
	}
}

// twoWereEnough: two who meet three times stop when the same one has won twice.
func (b book) twoWereEnough(k Category, left []fight) bool {
	return k.Count == 2 && len(left) == 1 && left[0].number == 3
}

// sayOrder writes on a sheet with one pool who came where.
func (b book) sayOrder(k Category, s *Sheet) {
	place := map[int32]int{}
	for i := range s.Order {
		s.Order[i].Who = 0
	}
	for i, o := range b.said[k.Index] {
		place[o.Who] = o.Place
		if i < len(s.Order) {
			s.Order[i] = o
		}
	}
	for i := range s.Rows {
		if n := place[s.Rows[i].Who]; n > 0 {
			s.Rows[i].Place = strconv.Itoa(n)
		}
	}
}

// onRows puts each on a row with their place, for some places may not be told.
func onRows(list []SheetEnd, labels []string) []SheetEnd {
	rows := make([]SheetEnd, len(labels))
	for _, o := range list {
		for i, l := range labels {
			if rows[i].Who == 0 && l == strconv.Itoa(o.Place) {
				rows[i] = o
				break
			}
		}
	}
	return rows
}

// saidIn is who came where in the last pool, by their places in the draw.
func (b book) saidIn(k Category, p *pool, of part) map[int]int {
	place := map[int]int{}
	for _, o := range b.said[k.Index] {
		for i := of.from; i < of.from+of.n; i++ {
			if p.who[i] != nil && p.who[i].Index == o.Who {
				place[i] = o.Place
			}
		}
	}
	return place
}

// natural puts U9 before U11, and -60 before -100 before +100. In the hall the ages and weights decide, and they are not told.
func natural(a, b string) int {
	for x, y := a, b; x != "" && y != ""; {
		var c, d string
		var m, n int
		c, m, x = token(x)
		d, n, y = token(y)
		if r := cmp.Or(cmp.Compare(m, n), strings.Compare(c, d)); r != 0 {
			return r
		}
	}
	return cmp.Or(len(a)-len(b), strings.Compare(a, b))
}

// token is a number, or a letter with math.MaxInt.
func token(s string) (letter string, n int, rest string) {
	i := 0
	for i < len(s) && i < 9 && s[i] >= '0' && s[i] <= '9' {
		n, i = 10*n+int(s[i]-'0'), i+1
	}
	if i > 0 {
		return "", n, s[i:]
	}
	if s[0] == '+' { // above the highest
		return "~", math.MaxInt, s[1:]
	}
	return s[:1], math.MaxInt, s[1:]
}

// LangFor is the language to write in for a browser that asks for these, English when we have none of them.
func LangFor(accept string) string {
	best, most := "en", 0.0
	for i, one := range strings.Split(accept, ",") {
		if i == 20 {
			break
		}
		tag, q, _ := strings.Cut(strings.TrimSpace(one), ";")
		weight := 1.0
		if v, is := strings.CutPrefix(strings.TrimSpace(q), "q="); is {
			weight, _ = strconv.ParseFloat(v, 64)
		}
		name, region, _ := strings.Cut(strings.ToLower(tag), "-")
		if name == "no" || name == "nn" {
			name = "nb"
		}
		if whole := name + "_" + strings.ToUpper(region); wordLists[whole].Words != nil {
			name = whole
		}
		if wordLists[name].Words != nil && weight > most {
			best, most = name, weight
		}
	}
	return best
}
