// SPDX-License-Identifier: GPL-3.0-or-later
// Follows sheets.c and match-data.c in JudoShiai, see NOTICE.

package shiai

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

/* the sheets of knockouts and of double and quadruple pools: a page is worked out here, and only drawn by the screen */

// Paper is a page of a sheet. It is 630 wide and 891 high, and everything on it is in those.
type Paper struct {
	Page   int          `json:"page"` // from 0
	Pages  int          `json:"pages"`
	Lines  string       `json:"lines"`  // a path to draw
	Rings  []PaperRing  `json:"rings"`  // the numbers of the matches
	Texts  []PaperText  `json:"texts"`  // numbers, letters and scores
	Names  []PaperName  `json:"names"`  // athletes on the lines of the matches
	Tables []PaperTable `json:"tables"` // a title is translated by the screen
}

// PaperRing is where two lines meet.
type PaperRing struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	R    float64 `json:"r"`
	Size float64 `json:"size"`
	N    int     `json:"n"`
}

// PaperText is written from X, above Y.
type PaperText struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Size float64 `json:"size"`
	Text string  `json:"t"`
}

// PaperName is an athlete: the last name, or all of it with the club.
type PaperName struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Size  float64 `json:"size"`
	Width float64 `json:"w"` // that there is room for
	Who   int32   `json:"who"`
	N     int     `json:"n"`
	Full  bool    `json:"full"` // first name and club too
	Bold  bool    `json:"b"`    // has won
}

// PaperTable has a line of titles and rows of the same height.
type PaperTable struct {
	X      float64       `json:"x"`
	Y      float64       `json:"y"`
	Height float64       `json:"h"`
	Title  string        `json:"title"`
	Widths []float64     `json:"w"`
	Heads  []string      `json:"heads"`
	Rows   [][]PaperCell `json:"rows"`
}

// PaperCell is a text, or something about an athlete.
type PaperCell struct {
	Text string `json:"t,omitempty"`
	Who  int32  `json:"who,omitempty"`
	What string `json:"what,omitempty"` // name, grade, club or both: the name with the club
	Bold bool   `json:"b,omitempty"`
}

// Measures of the sheet.
const (
	paperWidth, paperHeight = 630.0, 891.0
	nameHeight              = paperHeight * 0.02
	nameWidth               = paperWidth * 0.1
	nameSpace               = nameHeight * 2.7
	nameLength              = nameWidth + paperWidth*0.05
	clubWidth               = paperWidth * 0.16
	textHeight              = nameHeight * 0.6
	textOffset              = paperWidth * 0.01
	paperLeft               = paperWidth * 0.05
	paperTop                = paperHeight * 0.1
	digitHeight             = 0.716 // of the size of the text
	lineAbove               = paperHeight * 0.005
)

type sheeter struct {
	book
	k      Category
	p      *Paper
	path   strings.Builder
	m      []fight
	size   float64 // of the text
	scores map[int]int
}

// Pages is how many sheets a drawn category has.
func (k Category) Pages() int {
	switch {
	case k.System == knockout+4:
		return 5
	case k.System == knockout+3 && k.Table == tableModified:
		return 4
	case k.System == knockout+3 || k.System == systemFourPools:
		return 3
	case k.System == systemTwoPools2 || (k.System == systemTwoPools || k.System == systemTwoPools3) && k.Count > 10:
		return 2
	}
	return 1
}

// Paper gives a page of a category, nil when it has none of this kind.
func (c *Contest) Paper(category int32, page int) *Paper {
	c.mu.Lock()
	defer c.mu.Unlock()
	b := c.book()
	k := b.cat(category)
	if k == nil || !k.ours() || k.pools() == 1 {
		return nil
	}
	return b.paper(*k, page)
}

func (b book) paper(k Category, page int) *Paper {
	s := &sheeter{book: b, k: k, size: textHeight, scores: map[int]int{}, m: make([]fight, 160),
		p: &Paper{Page: min(max(page, 0), k.Pages()-1), Pages: k.Pages(), Rings: []PaperRing{}, Texts: []PaperText{}, Names: []PaperName{}, Tables: []PaperTable{}}}
	for _, f := range b.fights {
		if f.category == k.Index && f.deleted&Deleted == 0 && f.number > 0 && int(f.number) < len(s.m) {
			s.m[f.number] = f
		}
	}
	if k.tree() != nil {
		s.knockout()
	} else {
		s.pools()
	}
	s.p.Lines = s.path.String()
	return s.p
}

func (s *sheeter) line(x, y, dx, dy float64) {
	fmt.Fprintf(&s.path, "M%.1f %.1fl%.1f %.1f", x, y, dx, dy)
}

func (s *sheeter) text(x, y, size float64, text string) {
	s.p.Texts = append(s.p.Texts, PaperText{x, y, size, text})
}

func (s *sheeter) score(f fight) string {
	return s.scoreText(f.blueScore, s.k.Name) + " - " + s.scoreText(f.whiteScore, s.k.Name)
}

// How a match is drawn.
type manner struct {
	repechage bool // it starts at the left edge, with last names only
	last      bool // last names only
	back      bool // there is no room for the winner to the right
}

// match draws one, and gives the height of its ring.
func (s *sheeter) match(at int, blue, white float64, n int, how manner, numberBlue, numberWhite int) float64 {
	f, first := s.m[n], at == 0 && !how.repechage
	length, extra, small := s.length(), 0.0, false
	if first {
		extra = clubWidth
		small = s.k.tree() != nil && s.k.System >= knockout+2
	}
	x, y := s.column(at, how), (blue+white)/2
	r, high := digitHeight*s.size/2, 0.93*s.size
	room := length + extra - 4*r - textOffset
	if small {
		// Two rows in a box, without a number.
		top, wide := y-high-lineAbove, length+extra
		s.line(x, y, wide, 0)
		fmt.Fprintf(&s.path, "M%.1f %.1fh%.1fv%.1fh%.1fz", x, top, wide, 2*high+2*lineAbove, -wide)
		room = wide - 2*textOffset
		blue = y + paperHeight*0.002
		white = blue + high + paperHeight*0.007
	} else {
		wide := length + extra - 2*r
		ring := x + wide
		fmt.Fprintf(&s.path, "M%.1f %.1fH%.1fq%.1f 0 %.1f %.1fV%.1f", x, blue, ring-r, r, r, r, y-2*r)
		fmt.Fprintf(&s.path, "M%.1f %.1fH%.1fq%.1f 0 %.1f %.1fV%.1f", x, white, ring-r, r, r, -r, y+2*r)
		s.p.Rings = append(s.p.Rings, PaperRing{ring, y, 2 * r, s.size, n})
		// deviation D-94: after four pools JudoShiai writes numbers of other matches here
		if t := s.k.tree(); t != nil {
			for side, from := range t.from[n] {
				if from < 0 {
					s.text(x, [2]float64{blue, white}[side]+0.6*textHeight*digitHeight+1, 0.6*textHeight, strconv.Itoa(-from))
				}
			}
		}
	}
	only := at > 0 || how.last || how.repechage
	for side, who := range [2]int32{f.blue, f.white} {
		if who < realPerson {
			if who == bye && s.draw == drawCanadian {
				s.text(x+textOffset, [2]float64{blue, white}[side]-lineAbove, s.size, "BYE")
			}
			continue
		}
		name := PaperName{X: x + textOffset, Y: [2]float64{blue, white}[side] - lineAbove, Size: s.size, Width: room, Who: who, Bold: f.winner() == side+1}
		if !only {
			name.N, name.Full = [2]int{numberBlue, numberWhite}[side], true
		}
		s.p.Names = append(s.p.Names, name)
	}
	if f.blue >= realPerson && f.white >= realPerson && f.fought() {
		s.scores[n] = len(s.p.Texts)
		s.text(x+extra+length+8, y+0.75*s.size*digitHeight+2, 0.75*s.size, s.score(f))
	}
	return y
}

// length is how long the lines are.
func (s *sheeter) length() float64 {
	if t := s.k.Table; s.k.System == knockout+2 || s.k.System == knockout+3 {
		if t != tableDouble && t != tableSwedishDouble && t != tableDoubleOneBronze {
			return nameLength * 0.75 * 0.98
		}
	}
	return nameLength * 0.98
}

func (s *sheeter) column(at int, how manner) float64 {
	x := paperLeft + float64(at)*s.length()
	if at > 0 && !how.repechage {
		x += clubWidth
	}
	return x
}

// winner is the line after the last match.
func (s *sheeter) winner(at int, y float64, n int, how manner) {
	f, x := s.m[n], s.column(at, how)
	if t := s.k.Table; s.k.System == knockout+2 && (t == tableDouble || t == tableSwedishDouble) && (n == 41 || n == 42) {
		how.back = true
	}
	if x+nameWidth > paperWidth*0.95 || how.back {
		// The name comes before the ring instead, and the score below it.
		// An unfought match has no score here either, where JudoShiai writes 000 - 000. (deviation D-78)
		if i, ok := s.scores[n]; ok {
			s.p.Texts[i].X = x - nameWidth - 2*digitHeight*s.size + 8
			s.p.Texts[i].Y = y + digitHeight*s.size + 1
		}
		x -= nameWidth + 2*digitHeight*s.size
	}
	s.line(x, y, nameWidth, 0)
	who := f.goesOn()
	if f.bothOut() || who < realPerson { // deviation D-54
		return
	}
	s.p.Names = append(s.p.Names, PaperName{X: x + textOffset, Y: y - lineAbove, Size: s.size, Width: nameWidth - textOffset, Who: who})
}

// Matches that are not put after those they come from, by table, size and number.
type unlike struct {
	kind int
	a, b float64
	at   int
	how  manner
}

const (
	moreSpace  = iota + 1 // the lines are further apart
	placed                // has its own place on the page
	stops                 // the winner is written after it
	starts                // begins a new column at the edge
	loose                 // the lower line comes from nowhere
	furtherOff            // some space above
)

var unlikes = map[[3]int32]unlike{}

func init() {
	rep := manner{repechage: true}
	set := func(u unlike, table, size int32, matches ...int32) {
		for _, n := range matches {
			unlikes[[3]int32{table, size, n}] = u
		}
	}
	for _, t := range []int32{tableDouble, tableSwedishDouble} {
		set(unlike{kind: moreSpace, a: 3}, t, 2, 41, 42)
		set(unlike{kind: placed, at: 1, a: 0.50, b: 0.54}, t, 4, 141)
		set(unlike{kind: placed, at: 1, a: 0.58, b: 0.62}, t, 4, 142)
	}
	set(unlike{kind: placed, at: 1, a: 0.1, b: 0.2}, tableNone, 3, 61)
	set(unlike{kind: placed, at: 1, a: 0.3, b: 0.4}, tableNone, 3, 62)
	d := int32(tableSpanishDouble)
	set(unlike{kind: stops}, d, 0, 7, 8)
	set(unlike{kind: stops, how: rep}, d, 0, 9, 10)
	set(unlike{kind: starts}, d, 0, 5, 6, 11, 12)
	set(unlike{kind: stops}, d, 1, 21, 22)
	set(unlike{kind: stops, how: rep}, d, 1, 25, 26)
	set(unlike{kind: starts}, d, 1, 9, 10, 11, 12, 27, 28)
	set(unlike{kind: placed, at: 1, a: 0.50, b: 0.54}, 7, 4, 127)
	set(unlike{kind: placed, at: 1, a: 0.58, b: 0.62}, 7, 4, 128)
	d = tableModified
	set(unlike{kind: moreSpace, a: 3}, d, 2, 61)
	set(unlike{kind: stops}, d, 3, 117, 118)
	set(unlike{kind: placed, at: 1, a: 0.28, b: 0.32}, d, 3, 121)
	set(unlike{kind: placed, at: 1, a: 0.36, b: 0.40}, d, 3, 122)
	set(unlike{kind: placed, at: 1, a: 0.20, b: 0.24}, d, 3, 124)
	d = tableDoubleLost
	set(unlike{kind: stops, how: rep}, d, 0, 9, 10)
	set(unlike{kind: loose, a: 1.5}, d, 0, 11, 12)
	set(unlike{kind: stops, how: rep}, d, 1, 25, 26)
	set(unlike{kind: loose, a: 1.5}, d, 1, 27, 28)
	set(unlike{kind: stops, how: rep}, d, 2, 57, 58)
	set(unlike{kind: loose, a: 2}, d, 2, 59, 60)
	set(unlike{kind: stops, how: rep}, d, 3, 113, 114, 115, 116)
	set(unlike{kind: stops}, d, 3, 117, 118)
	set(unlike{kind: starts, a: 2, b: 4}, d, 3, 119, 120)
	set(unlike{kind: loose, a: 2}, d, 3, 123, 124)
	for _, t := range []int32{tableEstonian, tableDanish, tableOneBronze, tableBritish} {
		set(unlike{kind: furtherOff, a: 0.02}, t, 2, 25)
	}
	set(unlike{kind: stops, how: rep}, tableOneBronze, 3, 121, 122)
	set(unlike{kind: placed, at: 2, a: 0.82, b: 0.86}, tableOneBronze, 3, 123)
	set(unlike{kind: stops, how: rep}, tableBritish, 2, 49, 50, 51, 52)
	set(unlike{kind: placed, at: 5, a: 0.70, b: 0.74}, tableBritish, 2, 55)
	set(unlike{kind: placed, at: 5, a: 0.78, b: 0.82}, tableBritish, 2, 56)
}

func (s *sheeter) knockout() {
	t, size, page, table := s.k.tree(), s.k.System-knockout, s.p.Page, s.k.Table
	first, last := 1, 4<<size
	after := last + 1
	space := nameSpace
	double := table == tableDouble || table == tableSwedishDouble || table == tableDoubleOneBronze
	switch size {
	case 1:
		space *= 0.55
		if double {
			space = nameSpace * 0.59
		}
	case 2:
		space *= 0.28
		s.size *= 0.8
		if double {
			space, s.size = nameSpace*0.35, textHeight*0.9
		}
	case 3:
		space *= 0.35
		switch table {
		case tableEstonian, tableDanish, tableSwedishDirect, tableModified, tableBritish, tableOneBronze, tableGerman:
			if page == 2 {
				space = nameSpace * 0.25
			}
		}
		switch page {
		case 0:
			last /= 2
		case 1:
			first = last/2 + 1
		default:
			last = 0
		}
	case 4:
		space *= 0.35
		if page < 4 {
			first = 1 + page*last/4
			last = first + last/4 - 1
		} else {
			last = 0
		}
	}
	y := paperTop
	a, c, final := t.medals[0], t.medals[1], t.medals[2]
	at, height := make([]int, len(t.from)), make([]float64, len(t.from))
	places := 8 << size
	for n := first; n <= last; n++ {
		height[n] = s.match(0, y, y+space, n, manner{}, numberOf(2*n-1, places, s.draw), numberOf(2*n, places, s.draw))
		y += 2 * space
	}
	if last > 0 {
		s.letters(size, page, height[first], height[last]-height[first])
	}
	end, atEdge := y-paperHeight*0.01, false // atEdge: the last match of all is, and so is its winner
	none := false                            // both were out in the final: then no winner at all is written
	for _, f := range s.m[1:len(t.from)] {
		none = none || f.bothOut() && s.k.round(f.number)&roundTypes == roundFinal
	}
	for n := after; n < len(t.from); n++ {
		if len(t.pages) > 0 && int(t.pages[n]) != page {
			continue
		}
		u := unlikes[[3]int32{table, size, int32(n)}] //nolint:gosec // at most 147
		var blue, white float64
		how := manner{}
		if u.kind == furtherOff {
			y += paperHeight * u.a
		}
		switch u.kind {
		case placed:
			blue, white = paperHeight*u.a, paperHeight*u.b
			y, at[n], how.repechage = white+space, u.at, true
		case starts:
			blue = y
			white = blue + orElse(u.a, 1)*space
			y += orElse(u.b, 2) * space
			how.repechage = true
		default:
			if t.begins[0] == n || t.begins[1] == n {
				y += map[bool]float64{true: 3, false: 1.5}[size >= 3] * space
			}
			if from := t.from[n][0]; from <= 0 {
				blue = y
				y += 3 * space
			} else {
				blue, at[n] = height[from], at[from]+1
			}
			switch from := t.from[n][1]; {
			case from <= 0 && table == tableSpanishDouble:
				white = blue + space
			case from <= 0 && u.kind == moreSpace, from > 0 && u.kind == loose:
				white = blue + u.a*space
			case from <= 0:
				white = blue + 1.5*space
				if at[n] >= 3 && size == 3 || at[n] >= 4 && size == 4 {
					white += 2 * space
				}
			default:
				white = height[from]
			}
		}
		atEdge = how.repechage || table == tableSpanishDouble && n == final
		if page == s.p.Pages-1 && size >= 3 || end < blue && (size != 3 || table == tableDoubleLost) {
			how.repechage = true
		}
		height[n] = s.match(at[n], blue, white, n, how, 0, 0)
		if u.kind == stops && !none {
			s.winner(at[n]+1, height[n], n, u.how)
		}
	}
	write := func(n int, how manner) {
		if !none && n > 0 {
			s.winner(at[n]+1, height[n], n, how)
		}
	}
	rep := manner{repechage: true}
	if page < s.p.Pages-1 {
		switch {
		case size == 3 && page < 2:
			write(t.from[final][page], manner{})
		case size == 4:
			write(121+page, manner{})
		}
		return
	}
	large := manner{repechage: size >= 3}
	switch {
	case table == tableModified:
		write(final, large)
		write(c, rep)
	case table == tableDoubleLost:
		write(final, large)
	case table == tableNone && size < 3:
		write(final, large)
	default:
		write(a, rep)
		if table != tableDoubleOneBronze && table != tableOneBronze {
			write(c, rep)
		}
		if size == 3 {
			y += 6 * space
			height[final], at[final] = s.match(2, y, y+3*space, final, rep, 0, 0), 2
		}
		write(final, manner{repechage: large.repechage || atEdge})
	}
	s.results(t, height)
}

func orElse(v, other float64) float64 {
	if v == 0 {
		return other
	}
	return v
}

// letters mark the quarters.
func (s *sheeter) letters(size int32, page int, from, high float64) {
	write := func(y float64, letter byte) { s.text(paperWidth*0.02, y+s.size/2, 2*s.size, string(letter)) }
	switch size {
	case 3:
		for i := range 2 {
			write(from+high*(3.5+8*float64(i))/15, "AC"[page]+byte(i)) //nolint:gosec // 0 or 1
		}
	case 4:
		write(from+high/2, "ABCD"[page])
	default:
		share := [...][2]float64{{0, 1.0 / 3}, {1.0 / 14, 2.0 / 7}, {0.1, 4.0 / 15}}[size]
		for i := range 4 {
			write(from+high*(share[0]+share[1]*float64(i)), "ABCD"[i])
		}
	}
}

// results is the list in a knockout.
func (s *sheeter) results(t *tree, height []float64) {
	labels := []string{"1", "2", "3", "3", "5", "5", "7", "7"}
	switch s.k.Table {
	case tableModified:
		labels = labels[:3]
	case tableDoubleOneBronze, tableOneBronze:
		labels = []string{"1", "2", "3", "4", "5", "5"}
	case tableNone:
		labels = []string{"1", "2", "3", "3", "", "", "", ""}
	}
	y := paperHeight*0.9 - 7*nameHeight
	if t.results > 0 {
		y = height[t.results] + paperHeight*0.03
	}
	// deviation D-55: wider than on paper
	s.ends(412, y, nameHeight, []float64{32, 182}, labels)
}

func (s *sheeter) ends(x, y, high float64, widths []float64, labels []string) {
	list := s.order(s.k)
	if s.said != nil {
		list = onRows(list, labels)
	}
	if slices.ContainsFunc(s.fights, func(f fight) bool {
		return f.category == s.k.Index && f.bothOut() && s.k.tree() != nil && s.k.round(f.number)&roundTypes == roundFinal
	}) {
		labels[0] = "2" // nobody is first
	}
	r := PaperTable{X: x, Y: y, Height: high, Title: "Results", Widths: widths, Heads: []string{"Pos", "Name"}}
	for i, l := range labels {
		row := []PaperCell{{Text: l}, {}}
		if i < len(list) && list[i].Who >= realPerson {
			row[0].Text = strconv.Itoa(list[i].Place)
			row[1] = PaperCell{Who: list[i].Who, What: "both"}
		}
		r.Rows = append(r.Rows, row)
	}
	s.p.Tables = append(s.p.Tables, r)
}

/* double and quadruple pools */

func (s *sheeter) pools() {
	p := s.standing(s.k, s.fights)
	if s.k.System == systemTwoPools2 && s.p.Page == 1 {
		s.lastPoolSheet()
		return
	}
	parts := p.parts(s.k.pools())
	high := nameHeight
	if len(parts) == 2 {
		high *= map[int32]float64{8: 0.9, 9: 0.8, 10: 0.7, 11: 0.8, 12: 0.8}[max(p.n, 8)]
		if p.n < 8 {
			high = nameHeight
		}
	}
	y, from, to := paperTop, 2*s.p.Page, 2*s.p.Page+2
	if s.p.Page == s.p.Pages-1 && s.p.Pages > 1 {
		from = to
	}
	for i := from; i < min(to, len(parts)); i++ {
		letter := string("ABCD"[i])
		y = s.poolTables(p, parts[i], y, high, " "+letter, s.pairs(s.k.System, p.n)[:p.matches], len(parts) == 4)
	}
	if s.p.Page < s.p.Pages-1 {
		return
	}
	n, last := int(p.matches), manner{last: true}
	if len(parts) == 4 {
		s.labels(y, "A1", "D2", "B1", "C2", "C1", "B2", "D1", "A2")
		var at [4]float64
		for i := range at {
			at[i] = s.match(0, y+nameSpace*float64(2*i), y+nameSpace*float64(2*i+1), n+i+1, last, 0, 0)
		}
		a, b := s.match(1, at[0], at[1], n+5, last, 0, 0), s.match(1, at[2], at[3], n+6, last, 0, 0)
		s.winner(3, s.match(2, a, b, n+7, last, 0, 0), n+7, last)
		s.ends(paperLeft, y+8*nameSpace, high, []float64{paperWidth * 0.05, paperWidth * 0.4}, []string{"1", "2", "3", "3"})
		return
	}
	third, ends := s.k.System == systemTwoPools3, []string{"1", "2", "3", "3"}
	if third {
		ends = ends[:3]
		s.labels(y, "A2", "B2", "A1", "B1")
	} else {
		s.labels(y, "A1", "B2", "B1", "A2")
	}
	a := s.match(0, y, y+nameSpace, n+1, last, 0, 0)
	b := s.match(0, y+2*nameSpace, y+3*nameSpace, n+2, last, 0, 0)
	if third {
		s.winner(1, a, n+1, last)
		s.winner(1, b, n+2, last)
	} else {
		s.winner(2, s.match(1, a, b, n+3, last, 0, 0), n+3, last)
	}
	s.ends(paperLeft, y+3*nameSpace+map[bool]float64{true: 5, false: 2}[s.p.Pages > 1]*high, high, []float64{paperWidth * 0.05, paperWidth * 0.4}, ends)
}

// labels say from which pool the ones on the lines come.
func (s *sheeter) labels(y float64, texts ...string) {
	for i, t := range texts {
		s.text(paperLeft, y+nameSpace*float64(i)+1.2*digitHeight*s.size, s.size, t)
	}
}

// poolTables is one of the pools: those in it and their matches. It gives where the next thing comes.
func (s *sheeter) poolTables(p *pool, of part, y, high float64, name string, pairs [][2]int, plain bool) float64 {
	w := func(shares ...float64) (list []float64) {
		for _, v := range shares {
			list = append(list, math.Round(paperWidth*v*10)/10)
		}
		return list
	}
	place, tie, done := s.inPart(p, of, pairs)
	place2 := map[int]int{}
	for i := 1; i <= of.n; i++ {
		place2[place[i]] = i
	}
	done = p.finished || plain && done && name != ""
	if s.said != nil { // given.go: rather nothing than another place than in the hall
		if name == "" {
			place2 = s.saidIn(s.k, p, of)
			done = true
		} else if tie || s.quiet {
			done = false
		}
	}
	people := PaperTable{X: paperLeft, Y: y, Height: high, Title: "Competitors" + name, Widths: w(0.03, 0.25, 0.08, 0.20), Heads: []string{"No", "Name", "Grade", "Club"}}
	for i := range of.n {
		people.Widths = append(people.Widths, paperWidth*0.03)
		people.Heads = append(people.Heads, strconv.Itoa(of.from+i))
	}
	people.Widths = append(people.Widths, w(0.04, 0.04, 0.04)...)
	people.Heads = append(people.Heads, "Wins", "Pts", "Pos")
	won, keep := map[[2]int]string{}, name == "" && s.is("KeepLosersPoints")
	// deviation D-53: the matches of the second pool have a B
	matches := PaperTable{X: paperLeft, Y: y + float64(of.n+3)*high, Height: high, Title: "Matches" + name, Widths: w(0.06, 0.27, 0.03, 0.027, 0.3, 0.1, 0.07),
		Heads: []string{"Match", "Blue", "", "", "White", "Result", "Time"}}
	if s.is("WhiteFirst") {
		matches.Heads[1], matches.Heads[4] = "White", "Blue"
	}
	for i, pair := range pairs {
		if pair[0] < of.from || pair[0] >= of.from+of.n {
			continue
		}
		row := make([]PaperCell, 7)
		row[2].Text, row[3].Text = strconv.Itoa(pair[0]), strconv.Itoa(pair[1])
		if x, z := p.who[pair[0]], p.who[pair[1]]; x != nil && z != nil {
			f := p.fights[i+1]
			row[0].Text = strconv.Itoa(i + 1)
			row[1] = PaperCell{Who: x.Index, What: "name", Bold: f.winner() == 1 && !plain}
			row[4] = PaperCell{Who: z.Index, What: "name", Bold: f.winner() == 2 && !plain}
			if f.fought() {
				if f.blueScore != 0 || f.whiteScore != 0 {
					row[5].Text = s.scoreText(f.blueScore, s.k.Name) + "-" + s.scoreText(f.whiteScore, s.k.Name)
				} else {
					row[5].Text = s.pointsText(f.bluePoints, s.k.Name) + "-" + s.pointsText(f.whitePoints, s.k.Name)
				}
				row[6].Text = s.timeOf(f)
				if is := f.winner(); is == 1 || is == 2 && keep {
					won[pair] = s.pointsText(f.bluePoints, s.k.Name)
				}
				if is := f.winner(); is == 2 || is == 1 && keep {
					won[[2]int{pair[1], pair[0]}] = s.pointsText(f.whitePoints, s.k.Name)
				}
			}
		}
		matches.Rows = append(matches.Rows, row)
	}
	for i := of.from; i < of.from+of.n; i++ {
		row := make([]PaperCell, 4+of.n+3)
		if who := p.who[i]; who != nil {
			row[0].Text = strconv.Itoa(i)
			for j, what := range []string{"name", "grade", "club"} {
				row[j+1] = PaperCell{Who: who.Index, What: what}
			}
		}
		for j := range of.n {
			if row[4+j].Text = won[[2]int{i, of.from + j}]; of.from+j == i && !plain && (name != "" || s.draw == drawCanadian) {
				row[4+j].Text = "X"
			}
		}
		if p.wins[i] != 0 || p.finished {
			row[4+of.n].Text = strconv.Itoa(int(p.wins[i]))
		}
		if p.points[i] != 0 || p.finished {
			row[5+of.n].Text = sumText(p.points[i])
		}
		if done && place2[i] > 0 {
			at := place2[i]
			if at == 4 && name == "" && s.said == nil && s.isFor("TwoPoolBronzes", s.k.Name) {
				at = 3
			}
			row[6+of.n].Text = strconv.Itoa(at)
		}
		people.Rows = append(people.Rows, row)
	}
	s.p.Tables = append(s.p.Tables, people, matches)
	return matches.Y + float64(len(matches.Rows)+3)*high
}

// lastPoolSheet is the page of the four best.
func (s *sheeter) lastPoolSheet() {
	p := s.lastPool(s.k, s.fights)
	last := map[bool]string{true: "3", false: "4"}[s.isFor("TwoPoolBronzes", s.k.Name)]
	y := s.poolTables(p, part{1, 4}, paperTop, nameHeight, "", pools[4], false)
	s.ends(paperLeft, y, nameHeight, []float64{paperWidth * 0.05, paperWidth * 0.4}, []string{"1", "2", "3", last})
}
