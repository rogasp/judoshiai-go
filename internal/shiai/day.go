// SPDX-License-Identifier: GPL-3.0-or-later
// Follows sheets.c, category-graph.c, match-table.c, match-data.c and matches.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"
)

/* for the screens: what the tabs Sheets, Categories, Matches and one for each mat show */

// Day is the competition as it runs. Names are in List.
type Day struct {
	Now        int64    `json:"now"`
	Name       string   `json:"name"`
	Date       string   `json:"date"`
	Place      string   `json:"place"`
	WhiteFirst bool     `json:"whiteFirst"`
	Categories []DayCat `json:"cats"` // by mat, group and number
	Mats       []DayMat `json:"mats"`
	Delayed    []NextUp `json:"delayed"`
	Told       []Told   `json:"told"` // the last things to say in a window of their own
}

// Told is said once on each screen. Number grows.
type Told struct {
	Number int64  `json:"n"`
	Text   string `json:"t"`
}

// DayCat is a category with its matches.
type DayCat struct {
	Index   int32       `json:"i"`
	Name    string      `json:"name"`
	System  string      `json:"system"`
	Color   string      `json:"color"`
	Mat     int32       `json:"mat"`
	Group   int32       `json:"group"`
	Count   int32       `json:"n"`               // athletes in the draw
	Seconds int32       `json:"seconds"`         // to count for a match
	Times   int32       `json:"times,omitempty"` // the weight classes, when the matches are between teams
	Yuko    bool        `json:"yuko"`            // counts by its rules
	Part    Part        `json:"part"`            // on its own mat
	All     Part        `json:"all"`
	Moved   []MovedPart `json:"moved,omitempty"` // matches moved to other mats
	Going   bool        `json:"going"`           // a match of it is the first on a mat, so it stays where it is
	Tie     string      `json:"tie,omitempty"`   // three are equal: what to say about it
	Matches []DayMatch  `json:"matches"`
	Sheet   *Sheet      `json:"-"`               // of a single pool
	Pages   int         `json:"pages,omitempty"` // of the sheet, see Leaf. 0: it has none
}

// Part is how far something has come. Left is estimated before the draw.
type Part struct {
	All  int32 `json:"all"`
	Done int32 `json:"done"`
	Left int32 `json:"left"`
}

// MovedPart is on another mat.
type MovedPart struct {
	Mat int32 `json:"mat"`
	Part
}

// DayMatch is a match. The first of each pair is the one on the left, blue in the file.
type DayMatch struct {
	In      int32     `json:"cat"` // of a weight class in a match between teams it is not that of the category
	Number  int32     `json:"n"`
	Label   string    `json:"label"`
	Who     [2]int32  `json:"who"`
	Teams   *[2]int32 `json:"teams,omitempty"` // the two that meet, when it is a weight class between teams
	Won     int       `json:"won"`             // 1 or 2, 0 nobody
	Score   [2]string `json:"score"`           // as on the board
	Points  [2]string `json:"points"`
	Seconds int32     `json:"seconds"`
	Done    bool      `json:"done"` // or will never be
	Comment int32     `json:"comment"`
	Mat     int32     `json:"mat"` // when it was moved to another
	Raw     [2]int32  `json:"raw"` // the score as in the file
	Legend  int32     `json:"legend"`
	Round   int32     `json:"round"`
}

// Sheet is a pool on paper. Rows are by place in the draw.
type Sheet struct {
	Wide    bool        `json:"wide"` // seven have a sheet of their own kind
	Columns []int       `json:"columns"`
	Rows    []SheetRow  `json:"rows"`
	Lines   []SheetLine `json:"lines"`
	Order   []SheetEnd  `json:"order"`
}

// SheetRow is an athlete.
type SheetRow struct {
	Who    int32    `json:"who"`
	Cells  []string `json:"cells"`
	Wins   string   `json:"wins"`
	Points string   `json:"points"`
	Place  string   `json:"place"`
}

// SheetLine is a match on the sheet.
type SheetLine struct {
	At     [2]int   `json:"at"`
	Who    [2]int32 `json:"who"`
	Won    int      `json:"won"`
	Result string   `json:"result"`
	Time   string   `json:"time"`
}

// SheetEnd is a line in the results. Nobody until the pool is finished.
type SheetEnd struct {
	Place int   `json:"place"`
	Who   int32 `json:"who"`
}

// DayMat is what comes on a mat.
type DayMat struct {
	Won   *WonLast `json:"won,omitempty"`
	Until int64    `json:"until"` // when the first match may start, for the rest
	Blue  bool     `json:"blue"`  // it is the first of the two who rests
	Next  []NextUp `json:"next"`
	Not   bool     `json:"not"` // it has matches of a kind that this program cannot run yet
}

// WonLast is who won the last match on the mat.
type WonLast struct {
	Index    int32  `json:"i"` // of the category
	Category string `json:"cat"`
	Number   int32  `json:"n"`
	Who      int32  `json:"who"`
}

// NextUp is a match to come.
type NextUp struct {
	Category int32     `json:"cat"`
	Number   int32     `json:"n"`
	Title    string    `json:"title"`
	Who      [2]int32  `json:"who"`
	Why      [2]string `json:"why"` // rest, or busy with another match
	Round    int32     `json:"round"`
	Ordered  bool      `json:"ordered"` // its place in the order was chosen
	Mat      int32     `json:"mat"`     // moved here
}

// Day gives it as it is now.
func (c *Contest) Day() Day {
	c.mu.Lock()
	defer c.mu.Unlock()
	b := c.book()
	d := Day{Now: c.now().Unix(), Name: b.info(b.draw, "Competition"), Date: written(b.info(b.draw, "Date"), b.info(b.draw, "DateFormat")), Place: b.info(b.draw, "Place"),
		WhiteFirst: b.is("WhiteFirst"), Categories: []DayCat{}, Mats: []DayMat{}, Delayed: []NextUp{}, Told: append([]Told{}, c.told...)}
	by, who := map[int32][]fight{}, b.teams()
	for _, f := range b.fights {
		if f.deleted&Deleted == 0 {
			by[f.category&0xffff] = append(by[f.category&0xffff], f)
			if f.comment == isWaiting && !f.fought() && b.onMat(f) {
				d.Delayed = append(d.Delayed, c.nextUp(b, next{fight: b.persons(who, f), round: b.roundOf(f)}))
			}
		}
	}
	count := map[string]int32{}
	for _, p := range b.People {
		if here(p) && p.Visible != 0 {
			count[p.Category]++
		}
	}
	for _, k := range b.Categories {
		if k.Deleted&Team != 0 { // deviation D-196: those in a team do not meet each other, so there is nothing to place on a mat
			continue
		}
		d.Categories = append(d.Categories, c.dayCat(b, k, by[k.Index], count[k.Name]))
	}
	slices.SortStableFunc(d.Categories, func(x, y DayCat) int {
		return cmp.Or(int(x.Mat-y.Mat), int(x.Group-y.Group), int(x.Index-y.Index))
	})
	for mat := int32(1); mat <= c.mats(); mat++ {
		m := DayMat{Next: []NextUp{}, Not: b.foreign(mat)}
		if w, ok := c.won[mat]; ok {
			m.Won = &WonLast{w.category, b.name(w.category), w.number, w.who}
		}
		for i, n := range c.order[mat] {
			if i == 0 {
				if g := b.rules.group(b.name(n.category)); g >= 0 {
					m.Until, m.Blue = c.resting(n.fight, b.rules[g].rest)
				}
			}
			m.Next = append(m.Next, c.nextUp(b, n))
		}
		d.Mats = append(d.Mats, m)
	}
	return d
}

// Drawn is whether there are matches.
func (c *Contest) Drawn() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.data.fights) > 0
}

// written is a date as the competition wants it. Without a way to write it there is none, as in JudoShiai.
func written(date, format string) string {
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return ""
	}
	return strings.NewReplacer("%Y", d.Format("2006"), "%y", d.Format("06"), "%M", d.Format("01"), "%m", d.Format("1"),
		"%D", d.Format("02"), "%d", d.Format("2")).Replace(format)
}

func (b book) roundOf(f fight) int32 {
	if k := b.cat(f.category); k != nil {
		return k.round(f.bout())
	}
	return 0
}

func (c *Contest) nextUp(b book, n next) NextUp {
	why := func(late, rest int32) string {
		switch {
		case n.flags&late == 0:
			return ""
		case n.flags&rest != 0:
			return "rest"
		}
		return "busy"
	}
	return NextUp{Category: n.category, Number: n.number, Title: b.title(n.fight), Who: [2]int32{n.blue, n.white}, Round: n.round, Ordered: n.order != 0, Mat: n.mat,
		Why: [2]string{why(flagBlueDelayed, flagBlueRest), why(flagWhiteDelayed, flagWhiteRest)}}
}

func (c *Contest) dayCat(b book, k Category, fights []fight, n int32) DayCat {
	r := DayCat{Index: k.Index, Name: k.Name, System: b.describe(b.rules, b.draw, k, n), Color: k.shade(), Mat: k.Mat, Group: k.Group, Count: k.Count,
		Seconds: 180, Yuko: b.yukoCounts(k.Name), Going: c.going(k.Index), Matches: []DayMatch{}}
	if g := b.rules.group(k.Name); g >= 0 {
		r.Seconds = max(r.Seconds, b.rules[g].times.match)
	}
	if b.isFor("Rules2017", k.Name) {
		r.Seconds = r.Seconds * 7 / 6
	}
	if k.Deleted&TeamEvent != 0 {
		r.Times = int32(max(1, len(b.classes(k.Name)))) //nolint:gosec // at most 15
	}
	moved, real := map[int32]Part{}, false
	for _, f := range fights {
		if k.own(f) {
			m := b.dayMatch(k, f)
			if i := slices.IndexFunc(fights, func(t fight) bool { return f.sub() != 0 && t.sub() == 0 && t.number == f.sub() }); i >= 0 {
				m.Teams = &[2]int32{fights[i].blue, fights[i].white}
			}
			r.Matches = append(r.Matches, m)
		}
		if f.sub() != 0 {
			continue
		}
		real = real || f.blue >= realPerson && f.white >= realPerson
		p := moved[f.mat]
		if f.blue != bye && f.white != bye {
			p.All++
		}
		if f.blue >= realPerson && f.white >= realPerson && (f.fought() || b.out(f.blue) || b.out(f.white)) {
			p.Done++
		}
		moved[f.mat] = p
	}
	slices.SortStableFunc(r.Matches, func(x, y DayMatch) int { return cmp.Or(int(x.In-y.In), int(x.Number-y.Number)) })
	for _, mat := range sorted(moved) {
		p := moved[mat]
		p.Left = max(p.All-p.Done, 0)
		r.All.All, r.All.Done = r.All.All+p.All, r.All.Done+p.Done
		if mat == 0 {
			r.Part = p
		} else if p.Left > 0 {
			r.Moved = append(r.Moved, MovedPart{mat, p})
		}
	}
	r.All.Left = max(r.All.All-r.All.Done, 0)
	if !real && k.System == 0 {
		r.Part.Left = b.estimate(k, n)
	}
	if k.ours() && k.pools() == 1 {
		r.Sheet, _ = b.sheet(k)
		r.Pages = 1
	} else if k.ours() {
		r.Pages = k.Pages()
	} else if k.System == 0 { // only the heading
		r.Pages = 1
	}
	if b.tied(k) {
		r.Tie = "Three-way tie detected!"
		if b.is("TieBreakerDetected") {
			r.Tie = "Tie-breaker draw is Golden Score!"
		}
	}
	return r
}

func (b book) dayMatch(k Category, f fight) DayMatch {
	return DayMatch{In: f.category, Number: f.number, Label: b.label(f), Who: [2]int32{f.blue, f.white}, Won: f.winner(), Seconds: f.seconds, Comment: f.comment, Mat: f.mat,
		Raw: [2]int32{f.blueScore, f.whiteScore}, Legend: f.legend, Round: roundOf(k.round(f.bout())),
		Score:  [2]string{b.boardText(f.blueScore, k.Name), b.boardText(f.whiteScore, k.Name)},
		Points: [2]string{b.pointsText(f.bluePoints, ""), b.pointsText(f.whitePoints, "")},
		Done:   f.fought() || f.blue == bye || f.white == bye || b.out(f.blue) || b.out(f.white)}
}

func (f fight) winner() int {
	switch {
	case f.bluePoints == f.whitePoints:
		return 0
	case f.blueWon():
		return 1
	}
	return 2
}

// boardText is the score in the list of a mat.
func (b book) boardText(score int32, category string) string {
	digit := func(v int32) string { return strconv.Itoa(int(v)) }
	s := digit(score>>16&15) + digit(score>>12&15)
	if b.yukoCounts(category) {
		s += digit(score >> 8 & 15)
	}
	s += "/" + digit(score&7)
	if score&hansokuMakeScore != 0 {
		s += "H"
	}
	return s
}

// estimate is how many matches a category will have when it is drawn.
func (b book) estimate(k Category, n int32) int32 {
	if n == 0 {
		return 0
	}
	system, table, _ := b.systemFor(b.rules, b.draw, k, n)
	switch system {
	case systemPool, systemBestOf3:
		return b.matches(system, n)
	case systemTwoPools:
		return inPools(system, n) + 3
	case systemFourPools:
		return inPools(system, n) + 7
	case systemTwoPools2:
		return inPools(system, n) + 6
	case systemTwoPools3:
		return inPools(system, n) + 2
	case systemCustom:
		if s := b.ownSystem(table); s != nil {
			return int32(len(s.fights)) //nolint:gosec // at most 512
		}
		return 20
	}
	count := func(system int32) int32 {
		if t := (Category{System: system, Table: table}).tree(); t != nil {
			return int32(len(t.from) - 1) //nolint:gosec // at most 147
		}
		return 0
	}
	high, upper, lower := int32(8)<<(system-knockout), count(system), count(system-1)
	if upper == 0 {
		return 0
	}
	return upper - (high-n)*(upper-lower)*2/high
}

// inOrder is who comes where in a pool, nobody until it is finished.
func (b book) inOrder(p *pool, category string) []SheetEnd {
	list := []SheetEnd{}
	for i := 1; i <= int(p.n); i++ {
		e := SheetEnd{Place: i}
		if i == 4 && b.isFor("TwoPoolBronzes", category) {
			e.Place = 3
		}
		if w := p.who[p.place[i]]; p.finished && w != nil {
			e.Who = w.Index
		}
		list = append(list, e)
	}
	return list
}

func (b book) sheet(k Category) (*Sheet, bool) {
	p := b.standing(k, b.fights)
	index := func(at int) int32 {
		if p.who[at] == nil {
			return 0
		}
		return p.who[at].Index
	}
	wide := k.System == systemPool && (p.n > 6 || b.wide)
	three := !wide && p.n == 2 && (p.matches == 3 || b.isFor("three_matches_for_two", k.Name))
	s := &Sheet{Wide: wide, Columns: []int{}, Rows: []SheetRow{}, Lines: []SheetLine{}, Order: []SheetEnd{}}
	columns := int(p.n)
	if three {
		columns = 6
	} else if s.Wide {
		columns = int(p.matches)
	}
	for i := range columns {
		if three {
			s.Columns = append(s.Columns, i%2+1)
		} else {
			s.Columns = append(s.Columns, i+1)
		}
	}
	for at := 1; at <= int(p.n); at++ {
		r := SheetRow{Who: index(at), Cells: make([]string, columns)}
		if p.wins[at] != 0 || p.finished {
			r.Wins = strconv.Itoa(int(p.wins[at]))
		}
		if p.points[at] != 0 || p.finished {
			r.Points = sumText(p.points[at])
		}
		if b.draw == drawCanadian && !s.Wide {
			for i := range r.Cells {
				if s.Columns[i] == at {
					r.Cells[i] = "X"
					if p.matches == 1 {
						break
					}
				}
			}
		}
		s.Rows = append(s.Rows, r)
	}
	s.Order = b.inOrder(p, k.Name)
	if b.said != nil {
		b.sayOrder(k, s)
	} else if p.finished {
		for i, e := range s.Order {
			s.Rows[p.place[i+1]-1].Place = strconv.Itoa(e.Place)
		}
	}
	if p.n < 2 {
		return s, false
	}
	keep := b.is("KeepLosersPoints")
	for i, pair := range b.pairs(k.System, p.n)[:p.matches] {
		f, blue, white := p.fights[i+1], pair[0], pair[1]
		l := SheetLine{At: pair}
		if p.who[blue] == nil || p.who[white] == nil {
			s.Lines = append(s.Lines, l)
			continue
		}
		l.Who = [2]int32{index(blue), index(white)}
		if f.fought() {
			l.Won = f.winner()
			if k.Deleted&TeamEvent == 0 && (f.blueScore != 0 || f.whiteScore != 0) {
				l.Result = b.scoreText(f.blueScore, k.Name) + "-" + b.scoreText(f.whiteScore, k.Name)
			} else {
				l.Result = b.cellText(f.bluePoints, k) + "-" + b.cellText(f.whitePoints, k)
			}
			l.Time = b.timeOf(f)
		}
		s.Lines = append(s.Lines, l)
		column := func(against int) int {
			switch {
			case s.Wide:
				return i
			case three:
				return against - 1 + 2*i
			}
			return against - 1
		}
		if l.Won == 1 || l.Won == 2 && keep && !s.Wide {
			s.Rows[blue-1].Cells[column(white)] = b.cellText(f.bluePoints, k)
		}
		if l.Won == 2 || l.Won == 1 && keep && !s.Wide {
			s.Rows[white-1].Cells[column(blue)] = b.cellText(f.whitePoints, k)
		}
	}
	return s, p.tie[0]
}

// timeOf is how long a match took. CompDesk is not told it when nobody won.
func (b book) timeOf(f fight) string {
	if b.said != nil && f.seconds == 0 && f.winner() == 0 {
		return ""
	}
	return clock(f.seconds)
}

func clock(seconds int32) string {
	s := strconv.Itoa(int(seconds % 60))
	if len(s) < 2 {
		s = "0" + s
	}
	return strconv.Itoa(int(seconds/60)) + ":" + s
}
