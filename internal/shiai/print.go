// SPDX-License-Identifier: GPL-3.0-or-later
// Follows print.c, sheets.c and print-texts.c in JudoShiai, see NOTICE.

package shiai

import (
	_ "embed" // the words
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"judoshiaigo/internal/paper"
)

/* what comes on paper: the sheets, the weigh-in sheets and the medal sheets */

//go:embed words.json
var wordFile []byte

// Words on paper and on the web pages, by their numbers in JudoShiai.
type wordList struct {
	Words   []string `json:"words"`
	Matches string   `json:"matches"` // the program's own word
	Mobile  string   `json:"mobile"`
}

const (
	wordCompetitors = 1
	wordNumber      = 6
	wordName        = 7
	wordGrade       = 8
	wordClub        = 9
	wordMatches     = 10
	wordMatch       = 15
	wordResults     = 19
	wordTime        = 20
	wordWins        = 21
	wordPoints      = 22
	wordPlace       = 23
	wordLast        = 24 // the previous winner
	wordWeight      = 26
	wordSchedule    = 27
	wordCategory    = 31
	wordNextUp      = 32
	wordCategories  = 33
	wordStatistics  = 34
	wordMedals      = 35
	wordCountry     = 37
	wordTotal       = 36
	wordCoach       = 43
	wordID          = 58
	wordKilos       = 59
	wordComment     = 60
	wordTo          = 61
	wordLeast       = 62
	wordMost        = 63
	wordPages       = 64
	wordGold        = 65
	wordOther       = 68
)

var wordLists = func() map[string]wordList {
	m := map[string]wordList{}
	if err := json.Unmarshal(wordFile, &m); err != nil {
		panic(err)
	}
	return m
}()

// the words that Paper names in English
var sheetWords = map[string]int{"Competitors": 1, "Competitors A": 2, "Competitors B": 3, "Competitors C": 4, "Competitors D": 5, "No": wordNumber, "Name": wordName,
	"Grade": wordGrade, "Club": wordClub, "Matches": wordMatches, "Matches A": 11, "Matches B": 12, "Matches C": 13, "Matches D": 14, "Match": wordMatch, "Blue": 16, "White": 17,
	"Result": 18, "Results": wordResults, "Time": wordTime, "Wins": wordWins, "Pts": wordPoints, "Pos": wordPlace}

// Look is how the one who prints wants it.
type Look struct {
	Lang    string `json:"lang"`
	NoGrade bool   `json:"noGrade"` // the column Grade is hidden
}

// printer is the competition as it was when it was asked for. Nothing in it is shared with the one that goes on.
type printer struct {
	book
	Look
	as                *writing
	words             wordList
	belts             []string
	name, date, place string
	now               time.Time
	mats              int32
	order             map[int32][]next
	won               map[int32]won
	hidden            map[int32]bool // athletes who are not to be named
	gone              map[int32]bool // categories that are not to be shown
	given             bool           // it comes from CompDesk, see given.go
}

// Leaf is a page of a sheet as it is now, the same as on paper. other is a format to try, nil for the one that is used.
func (c *Contest) Leaf(category int32, page int, l Look, other *Format) (pg *paper.Page, name string, pages int) {
	p := c.printerAs(l, other)
	k := p.cat(category)
	if k == nil {
		return nil, "", 0
	}
	pages = max(k.Pages(), 1)
	return p.sheetPage(*k, min(max(page, 0), pages-1)), k.Name, pages
}

func (c *Contest) printer(l Look) *printer { return c.printerAs(l, nil) }

func (c *Contest) printerAs(l Look, other *Format) *printer {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := *c.data
	d.People, d.Categories, d.fights, d.Info = slices.Clone(d.People), slices.Clone(d.Categories), slices.Clone(d.fights), maps.Clone(d.Info)
	as := c.writing.Load()
	if other != nil {
		as = &writing{*other, as.list}
	}
	b := book{Data: &d, rules: c.rules, draw: c.draw, faults: c.faults, wide: as.Wide}
	l.NoGrade = l.NoGrade || as.NoGrade
	w, ok := wordLists[l.Lang]
	if !ok {
		w = wordLists["en"]
	}
	return &printer{book: b, Look: l, as: as, words: w, belts: c.grades(), name: b.info(b.draw, "Competition"), date: written(b.info(b.draw, "Date"), b.info(b.draw, "DateFormat")),
		place: b.info(b.draw, "Place"), now: c.now(), mats: c.mats(), order: maps.Clone(c.order), won: maps.Clone(c.won), hidden: map[int32]bool{}, gone: map[int32]bool{}}
}

func (p *printer) w(n int) string { return p.words.Words[n] }

func (p *printer) sheetWord(s string) string {
	if n, ok := sheetWords[s]; ok {
		return p.w(n)
	}
	return s
}

func (p *printer) belt(who *Person) string {
	if p.NoGrade || p.given || who.Belt < 0 || int(who.Belt) >= len(p.belts) {
		return ""
	}
	return p.belts[who.Belt]
}

// inList are the categories as the list has them.
func (p *printer) inList() []Category {
	all := slices.Clone(p.Categories)
	slices.SortStableFunc(all, func(a, b Category) int {
		if p.given {
			return natural(a.Name, b.Name)
		}
		return p.rules.compare(a.Name, b.Name)
	})
	return all
}

func (p *printer) people(category string) (list []Person) {
	for _, a := range p.People {
		if here(a) && a.Visible != 0 && a.Category == category {
			list = append(list, a)
		}
	}
	return list
}

// Kinds of paper.
const (
	Sheets       = "sheets"
	WeighInSheet = "weigh"
	MedalSheet   = "medal"
)

const mostPages, weighRows = 200, 40

// Print draws those that are chosen, or all when none is.
func (c *Contest) Print(kind string, chosen []int32, l Look) ([]*paper.Page, error) {
	p := c.printer(l)
	var pages []*paper.Page
	missing := ""
	for _, k := range p.inList() {
		if len(chosen) > 0 && !slices.Contains(chosen, k.Index) {
			continue
		}
		if kind == Sheets && k.System != 0 && !k.ours() {
			missing = k.Name
			continue
		}
		pages = append(pages, p.pages(kind, k)...)
	}
	if len(pages) == 0 {
		if missing != "" {
			return nil, Problem{"Not built yet.", missing}
		}
		return nil, Problem{"Select a category", ""}
	}
	return pages[:min(len(pages), mostPages)], nil
}

// Printed marks categories with a P in the list.
func (c *Contest) Printed(list []int32) {
	c.mu.Lock()
	for _, i := range list {
		if c.book().cat(i) != nil {
			c.prints[i] = true
		}
	}
	c.mu.Unlock()
	c.changed()
}

func (p *printer) pages(kind string, k Category) (list []*paper.Page) {
	switch kind {
	case WeighInSheet:
		people := p.people(k.Name)
		slices.SortStableFunc(people, func(a, b Person) int {
			if n := strings.Compare(a.Last, b.Last); n != 0 {
				return n
			}
			return strings.Compare(a.First, b.First)
		})
		n := len(people)/weighRows + 1
		for i := range n {
			list = append(list, p.weighIn(k, people[i*weighRows:min((i+1)*weighRows, len(people))], i, n))
		}
	case MedalSheet:
		list = append(list, p.medalSheet(k))
	default:
		for i := range k.Pages() {
			list = append(list, p.sheetPage(k, i))
		}
	}
	return list
}

/* sheets */

const thin, thick = 0.9, 2.0

func (p *printer) heading(pg *paper.Page, k Category, category string, page, pages int) {
	name, parts := pg.H*0.02, []string{}
	for _, s := range []string{p.name, p.date, p.place, category} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	title, size, tail := strings.Join(parts, "\u00a0\u00a0\u00a0"), name*1.2, ""
	if pages > 1 {
		tail = fmt.Sprintf("\u00a0\u00a0(%d/%d)", page+1, pages)
	}
	wide := func() float64 { return paper.Width(title, size, true) + paper.Width(tail, size*2/3, false) }
	if room := pg.W - 20; wide() > room { // deviation D-44
		size *= room / wide()
	}
	x, y := (pg.W-wide())/2, pg.H*0.05+0.72*name*1.2
	pg.Text(x, y, size, true, title)
	pg.Text(x+paper.Width(title, size, true), y, size*2/3, false, tail)
	pg.Right(pg.W*0.95, pg.H*0.05+name*1.68, name*0.6, false, fmt.Sprintf("%s: %d", p.w(wordCompetitors), k.Count))
}

func (p *printer) sheetPage(k Category, page int) *paper.Page {
	if k.written != nil && k.System != 0 {
		if pg := p.ownSheet(k, page); pg != nil {
			return pg
		}
	}
	if k.System == 0 || !k.ours() || k.written != nil { // not drawn: only the heading, as in JudoShiai
		pg := &paper.Page{W: paperWidth, H: paperHeight}
		if k.Deleted&Team == 0 && k.System == 0 {
			k.Count = 0
		}
		p.heading(pg, k, k.Name, 0, 1)
		return pg
	}
	if k.pools() != 1 {
		return p.sheet(k, p.book.paper(k, page))
	}
	s, _ := p.book.sheet(k)
	if s.Wide {
		return p.seven(k, s)
	}
	return p.sheet(k, p.onePool(s))
}

// onePool is a single pool as tables on a page.
func (p *printer) onePool(s *Sheet) *Paper {
	n := len(s.Rows)
	share := func(list ...float64) []float64 {
		for i := range list {
			list[i] *= paperWidth
		}
		return list
	}
	people := PaperTable{X: paperLeft, Y: paperTop, Height: nameHeight, Title: "Competitors", Widths: share(0.03, 0.25, 0.08, 0.20), Heads: []string{"No", "Name", "Grade", "Club"}}
	for _, c := range s.Columns {
		people.Widths, people.Heads = append(people.Widths, paperWidth*0.03), append(people.Heads, strconv.Itoa(c))
	}
	people.Widths, people.Heads = append(people.Widths, share(0.04, 0.04, 0.04)...), append(people.Heads, "Wins", "Pts", "Pos")
	for i, r := range s.Rows {
		row := make([]PaperCell, 4, len(people.Widths))
		if r.Who != 0 {
			row[0].Text = strconv.Itoa(i + 1)
			row[1], row[2], row[3] = PaperCell{Who: r.Who, What: "name"}, PaperCell{Who: r.Who, What: "grade"}, PaperCell{Who: r.Who, What: "club"}
		}
		for _, t := range append(slices.Clone(r.Cells), r.Wins, r.Points, r.Place) {
			row = append(row, PaperCell{Text: t})
		}
		people.Rows = append(people.Rows, row)
	}
	matches := PaperTable{X: paperLeft, Y: people.Y + float64(n+3)*nameHeight, Height: nameHeight, Title: "Matches", Widths: share(0.06, 0.27, 0.03, 0.027, 0.3, 0.1, 0.07),
		Heads: []string{"Match", "Blue", "", "", "White", "Result", "Time"}}
	if p.is("WhiteFirst") {
		matches.Heads[1], matches.Heads[4] = "White", "Blue"
	}
	for i, l := range s.Lines {
		row := []PaperCell{{}, {}, {Text: strconv.Itoa(l.At[0])}, {Text: strconv.Itoa(l.At[1])}, {}, {Text: l.Result}, {Text: l.Time}}
		if l.Who[0] != 0 {
			row[0].Text = strconv.Itoa(i + 1)
			row[1], row[4] = PaperCell{Who: l.Who[0], What: "name", Bold: l.Won == 1}, PaperCell{Who: l.Who[1], What: "name", Bold: l.Won == 2}
		}
		matches.Rows = append(matches.Rows, row)
	}
	return &Paper{Pages: 1, Tables: []PaperTable{people, matches, p.ending(s, matches.Y+float64(len(s.Lines)+3)*nameHeight)}}
}

func (p *printer) ending(s *Sheet, y float64) PaperTable {
	t := PaperTable{X: paperLeft, Y: y, Height: nameHeight, Title: "Results", Widths: []float64{paperWidth * 0.05, paperWidth * 0.40}, Heads: []string{"Pos", "Name"}}
	for _, o := range s.Order {
		row := []PaperCell{{Text: strconv.Itoa(o.Place)}, {}}
		if o.Who != 0 {
			row[1] = PaperCell{Who: o.Who, What: "both"}
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

// sheet draws a page that is worked out.
func (p *printer) sheet(k Category, s *Paper) *paper.Page {
	pg := &paper.Page{W: paperWidth, H: paperHeight}
	p.heading(pg, k, k.Name, s.Page, s.Pages)
	pg.Path(s.Lines, thin)
	for _, r := range s.Rings {
		pg.Ring(r.X, r.Y, r.R, thin)
		size := r.Size
		if r.N > 99 { // deviation D-44
			size *= 0.8
		}
		pg.Middle(r.X, r.Y+size*0.36, size, false, strconv.Itoa(r.N))
	}
	for _, t := range s.Texts {
		pg.Text(t.X, t.Y, t.Size, false, t.Text)
	}
	for _, n := range s.Names {
		a := p.athlete(n.Who)
		if a == nil {
			continue
		}
		name, lead, tail := a.Last, "", ""
		if p.given && name == "" { // a child: only the first name is shown
			name = a.First
		}
		if n.Full {
			name = p.as.both(a, inSheets)
			if n.N != 0 {
				lead = strconv.Itoa(n.N) + ". "
			}
			if g := p.belt(a); g != "" && a.Belt != 0 {
				tail = " (" + g + ")"
			}
		}
		size := max(n.Size*0.8, min(n.Size, n.Size*0.99*n.Width/paper.Width(lead+name+tail, n.Size, n.Bold))) // deviation D-44
		text := paper.Fit(name, "", "", n.Width, size, n.Bold)
		if n.Full {
			text = p.as.fit(lead, a, inSheets, tail, n.Width, size, n.Bold)
		}
		p.athleteText(pg, a, n.X, n.Y, size, n.Bold, text, true)
	}
	lists := 0 // of matches
	for _, t := range s.Tables {
		if t.matches() {
			lists++
		}
	}
	for _, t := range s.Tables {
		p.table(pg, t, lists == 1)
	}
	return pg
}

func (p *printer) athleteText(pg *paper.Page, a *Person, x, y, size float64, bold bool, text string, area bool) {
	pg.Text(x, y, size, bold, text)
	wide := paper.Width(text, size, bold)
	if a.Deleted&HansokuMake != 0 {
		pg.Line(x, y-size*0.3, x+wide, y-size*0.3, thin)
	}
	if area {
		pg.Areas = append(pg.Areas, paper.Area{X1: x, Y1: y - size*0.9, X2: x + wide, Y2: y + size*0.2, Who: a.Index})
	}
}

func (t PaperTable) matches() bool { return t.Heads[1] != "Name" }

// table draws a table. linked: the names in a list of matches can be touched too, as in JudoShiai when there is only one pool.
func (p *printer) table(pg *paper.Page, t PaperTable, linked bool) {
	t = p.graded(t)
	all, size := 0.0, min(pg.H*0.012, t.Height*0.8)
	for _, w := range t.Widths {
		all += w
	}
	high := t.Height * float64(len(t.Rows)+1)
	base := func(row int) float64 { return t.Y + t.Height*(float64(row)+0.5) + size*0.36 }
	pg.Middle(t.X+all/2, t.Y-6.3, pg.H*0.0144, true, p.sheetWord(t.Title))
	for i := range t.Rows {
		pg.Line(t.X, t.Y+t.Height*float64(i+1), t.X+all, t.Y+t.Height*float64(i+1), thin)
	}
	x := t.X
	for k, w := range t.Widths {
		if t.Heads[k] == "Wins" { // between those in the pool and what they have won
			pg.Line(x, t.Y, x, t.Y+high, thick)
		} else if k > 0 {
			pg.Line(x, t.Y+t.Height, x, t.Y+high, thin)
		}
		if label := p.sheetWord(t.Heads[k]); label != "" {
			pg.Middle(x+w/2, base(0), min(size, size*(w-3)/paper.Width(label, size, true)), true, label)
		}
		for i, r := range t.Rows {
			var c PaperCell
			if k < len(r) {
				c = r[k]
			}
			a := p.athlete(c.Who)
			if a == nil {
				pg.Middle(x+w/2, base(i+1), min(size, size*(w-3)/max(1, paper.Width(c.Text, size, false))), false, c.Text) // deviation D-190
				continue
			}
			switch c.What {
			case "grade":
				pg.Middle(x+w/2, base(i+1), size, false, paper.Fit(p.belt(a), "", "", w-2, size, false))
			case "club":
				pg.Text(x+textOffset, base(i+1), size, false, paper.Fit(p.as.club(a, inLists), "", "", w-9, size, false))
			default:
				text := paper.Fit(p.as.name(a), "", p.weight(a, !t.matches()), w-9, size, c.Bold)
				if c.What == "both" {
					text = p.as.fit("", a, inLists, "", w-9, size, c.Bold)
				}
				shown := *a
				if t.matches() {
					shown.Deleted = 0 // in the list of matches nobody is struck out
				}
				p.athleteText(pg, &shown, x+textOffset, base(i+1), size, c.Bold, text, false)
				if y := t.Y + t.Height*float64(i+1); linked || !t.matches() {
					pg.Areas = append(pg.Areas, paper.Area{X1: x, Y1: y, X2: x + w, Y2: y + t.Height, Who: a.Index})
				}
			}
		}
		x += w
	}
	pg.Box(t.X, t.Y, all, high, thick)
}

// graded takes the column with the grades away when they are not to be shown: the names have the room.
func (p *printer) graded(t PaperTable) PaperTable {
	at := slices.Index(t.Heads, "Grade")
	if !p.NoGrade || at < 1 {
		return t
	}
	t.Widths, t.Heads, t.Rows = slices.Clone(t.Widths), slices.Delete(slices.Clone(t.Heads), at, at+1), slices.Clone(t.Rows)
	t.Widths[at-1] += t.Widths[at]
	t.Widths = slices.Delete(t.Widths, at, at+1)
	for i, r := range t.Rows {
		if len(r) > at {
			t.Rows[i] = slices.Delete(slices.Clone(r), at, at+1)
		}
	}
	return t
}

// weight comes after the names of those in a pool, when it is wanted.
func (p *printer) weight(a *Person, wanted bool) string {
	if !wanted || !p.as.Weights {
		return ""
	}
	return fmt.Sprintf("  (%d,%02d)", a.Weight/1000, a.Weight%1000/10)
}

// clubHead is what stands above the clubs where there are countries too.
func (p *printer) clubHead(country bool) string {
	if country {
		return p.w(wordCountry)
	}
	return p.w(wordClub)
}

// seven in a pool have a sheet that lies down, with a column for each match.
func (p *printer) seven(k Category, s *Sheet) *paper.Page {
	pg := &paper.Page{W: paperHeight, H: paperWidth, Turn: true}
	p.heading(pg, k, k.Name, 0, 1)
	high, size, tail := pg.H*0.02, pg.H*0.02*0.6, []float64{0.02, 0.02, 0.02}
	widths := []float64{pg.W * 0.02, pg.W * 0.12}
	for range s.Columns {
		widths = append(widths, pg.W*0.70/21)
	}
	for _, t := range tail {
		widths = append(widths, pg.W*t)
	}
	heads := []string{p.w(wordNumber), p.w(wordName)}
	for _, c := range s.Columns {
		heads = append(heads, strconv.Itoa(c))
	}
	heads = append(heads, p.w(wordWins), p.w(wordPoints), p.w(wordPlace))
	left, top, all := pg.W*0.05, pg.H*0.1, 0.0
	for _, w := range widths {
		all += w
	}
	base := func(line int) float64 { return top + high*(float64(line)+0.5) + size*0.36 }
	lines := 2*len(s.Rows) + 1
	x := left
	for c, w := range widths {
		if m := c - 2; m >= 0 && m < len(s.Lines) {
			for i := range s.Rows {
				if !slices.Contains(s.Lines[m].At[:], i+1) {
					pg.Fill(x, top+high*float64(2*i+1), w, 2*high, paper.Color{102, 102, 102})
				}
			}
		}
		pg.Middle(x+w/2, base(0), min(size, size*(w-3)/paper.Width(heads[c], size, true)), true, heads[c])
		for i, r := range s.Rows {
			a := p.athlete(r.Who)
			middle := func(text string) { pg.Middle(x+w/2, base(2*i+1), size, false, text) }
			switch m := c - 2; {
			case c == 0 && a != nil:
				middle(strconv.Itoa(i + 1))
			case c == 1 && a != nil:
				name, weight := p.as.name(a), p.weight(a, true)
				fit := max(size*0.8, min(size, size*(w-8)/paper.Width(name+weight, size, false)))
				p.athleteText(pg, a, x+4, base(2*i+1), fit, false, paper.Fit(name, "", weight, w-8, fit, false), false)
				pg.Text(x+4, base(2*i+2), fit, false, paper.Fit(p.as.club(a, inLists), "", "", w-8, fit, false))
				y := top + high*float64(2*i+1)
				pg.Areas = append(pg.Areas, paper.Area{X1: x, Y1: y, X2: x + w, Y2: y + high, Who: a.Index})
			case m >= 0 && m < len(r.Cells):
				pg.Middle(x+w/2, base(2*i+1), min(size, size*(w-3)/max(1, paper.Width(r.Cells[m], size, false))), false, r.Cells[m])
			case m == len(r.Cells):
				middle(r.Wins)
			case m == len(r.Cells)+1:
				middle(r.Points)
			case m == len(r.Cells)+2:
				middle(r.Place)
			}
		}
		if c > 0 {
			from, wide := top+high, thin
			if c == len(widths)-3 {
				from, wide = top, thick
			}
			pg.Line(x, from, x, top+high*float64(lines), wide)
		}
		x += w
	}
	for i := range s.Rows {
		pg.Line(left, top+high*float64(2*i+1), left+all, top+high*float64(2*i+1), thin)
	}
	pg.Box(left, top, all, high*float64(lines), thick)
	t := p.ending(s, pg.H*0.6)
	t.X, t.Widths = left, []float64{pg.W * 0.05, pg.W * 0.40}
	t.Height = high
	p.table(pg, t, false)
	return pg
}

/* weigh-in and medals */

// WeightRange is what a category is for: "(27kg to 30kg)".
func (p *printer) weightRange(category string) string {
	for _, g := range p.rules {
		for i, c := range g.weights {
			if g.name+c.text != category {
				continue
			}
			most, least := c.weight/1000, int32(0)
			if i > 0 {
				least = g.weights[i-1].weight / 1000
			}
			switch {
			case i == 0:
				return fmt.Sprintf("(%s %dkg)", p.w(wordMost), most)
			case most == 1000:
				return fmt.Sprintf("(%s %dkg)", p.w(wordLeast), least)
			}
			return fmt.Sprintf("(%dkg %s %dkg)", least, p.w(wordTo), most)
		}
	}
	return ""
}

func (p *printer) weighIn(k Category, people []Person, page, pages int) *paper.Page {
	pg := &paper.Page{W: paperWidth, H: paperHeight}
	pg.Middle(pg.W/2, pg.H*0.05+0.72*nameHeight*1.2, nameHeight*1.2, true, k.Name)
	pg.Middle(pg.W/2, pg.H*0.07+0.9*nameHeight*0.6+2, nameHeight*0.6, true, p.weightRange(k.Name))
	t := PaperTable{X: paperLeft, Y: paperTop, Height: nameHeight, Widths: []float64{0.08, 0.28, 0.20, 0.08, 0.25}, Heads: []string{p.w(wordID), p.w(wordName), p.clubHead(p.as.clubs() == onlyCountry), p.w(wordKilos), p.w(wordComment)}}
	for i := range t.Widths {
		t.Widths[i] *= paperWidth
	}
	all, base := 0.0, func(row int) float64 { return t.Y + t.Height*(float64(row)+0.5) + textHeight*0.36 }
	for c, w := range t.Widths {
		x := t.X + all
		pg.Middle(x+w/2, base(0), min(textHeight, textHeight*(w-3)/paper.Width(t.Heads[c], textHeight, true)), true, t.Heads[c])
		for i, a := range people {
			weight := ""
			if a.Weight != 0 {
				weight = fmt.Sprintf("%d.%02d", a.Weight/1000, a.Weight%1000/10)
			}
			comment, _, _ := strings.Cut(a.Comment, "#~")
			text := []string{strconv.Itoa(int(a.Index)), p.as.name(&a), p.as.club(&a, inLists), weight, comment}[c]
			if c == 0 || c == 3 {
				pg.Middle(x+w/2, base(i+1), textHeight, false, text)
			} else { // deviation D-66
				pg.Text(x+textOffset, base(i+1), textHeight, false, paper.Fit(text, "", "", w-9, textHeight, false))
			}
		}
		if all += w; c > 0 {
			pg.Line(x, t.Y, x, t.Y+t.Height*(weighRows+1), thin)
		}
	}
	for i := 1; i <= weighRows; i++ {
		pg.Line(t.X, t.Y+t.Height*float64(i), t.X+all, t.Y+t.Height*float64(i), thin)
	}
	pg.Box(t.X, t.Y, all, t.Height*(weighRows+1), thick)
	y := pg.H - textHeight
	pg.Text(paperLeft, y, textHeight, false, paper.Fit(fmt.Sprintf("%s - %s   %s   %s", p.place, p.date, p.name, p.now.Format(time.DateTime)), "", "", pg.W*0.95-paperLeft-90, textHeight, false))
	pg.Right(pg.W*0.95, y, textHeight, false, filled(p.w(wordPages), page+1, pages))
	return pg
}

// filled puts numbers where a text has %d.
func filled(text string, n ...int) string {
	for _, v := range n {
		text = strings.Replace(text, "%d", strconv.Itoa(v), 1)
	}
	return text
}

func (p *printer) medalSheet(k Category) *paper.Page {
	pg := &paper.Page{W: paperWidth, H: paperHeight}
	p.heading(pg, k, "", 0, 1)
	rows := 4
	switch {
	case k.System == systemBestOf3:
		rows = 2
	case k.System == systemPool && (k.Count < 4 || k.Count == 5):
		rows = int(k.Count)
	case k.System == systemTwoPools2 && p.draw == drawCanadian:
		rows = 3
	case k.System == 0:
		rows = 0
	}
	won, label := p.medalists(k, rows)
	rows = len(won)
	x, y, high := paperLeft, paperTop, nameHeight
	widths := []float64{paperWidth * 0.17, paperWidth * 0.45, paperWidth * 0.30}
	all := widths[0] + widths[1] + widths[2]
	pg.Text(x+textOffset, y+high/2+textHeight*0.36, textHeight*1.3, true, k.Name) // deviation D-65
	for i := range rows {
		top := y + high*float64(8*i+1)
		base := y + high*(8*float64(i)+4.5)
		pg.Line(x, top, x+all, top, thin)
		if a := won[i]; a != nil {
			if label[i] > 0 {
				pg.Text(x+textOffset, base+5, textHeight*1.5, false, p.w(wordGold+label[i]-1))
			}
			size, name, club := nameHeight*1.2, p.as.name(a), p.as.club(a, inLists)
			size = max(size*0.7, min(size, size*(widths[1]-12)/paper.Width(name, size, false)))
			pg.Text(x+widths[0]+textOffset, base+6, size, false, paper.Fit(name, "", "", widths[1]-12, size, false))
			size = textHeight * 1.5
			size = max(size*0.7, min(size, size*(widths[2]-12)/paper.Width(club+" ", size, false)))
			pg.Text(x+widths[0]+widths[1]+textOffset, base+5, size, false, paper.Fit(club, "", "", widths[2]-12, size, false))
		}
	}
	bottom := y + high*float64(8*rows+1)
	if rows > 0 {
		pg.Line(x+widths[0], y+high, x+widths[0], bottom, thin)
		pg.Line(x+widths[0]+widths[1], y+high, x+widths[0]+widths[1], bottom, thin)
	}
	pg.Box(x, y, all, bottom-y, thick)
	return pg
}
