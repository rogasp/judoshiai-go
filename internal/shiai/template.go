// SPDX-License-Identifier: GPL-3.0-or-later
// Follows svg.c in JudoShiai, see NOTICE.

package shiai

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"judoshiaigo/internal/paper"
)

// A sheet of a system of one's own is a drawing with words that begin with %. Each says what is to stand there.

type word struct {
	code   string
	value  int32
	quoted bool // code is text as it is to be written
}

type filling struct {
	p     *printer
	k     Category
	o     *ownNow
	now   string
	out   strings.Builder
	words []word
}

func plain(svg []byte) string {
	s := string(svg)
	if !utf8.ValidString(s) { // from an older program
		r := make([]rune, len(svg))
		for i, c := range svg {
			r[i] = rune(c)
		}
		s = string(r)
	}
	return strings.TrimPrefix(s, "\ufeff")
}

// fill puts the competition into a drawing. The script in one is not run, it is left out.
func (p *printer) fill(k Category, svg string) string {
	f := &filling{p: p, k: k, o: p.ownNow(k, p.fights), now: p.now.Format("2006-01-02 15:04:05")}
	for {
		i := strings.IndexByte(svg, '%')
		if i < 0 || i+1 == len(svg) {
			f.out.WriteString(svg)
			return f.out.String()
		}
		f.out.WriteString(svg[:i])
		svg = svg[i:]
		if c := svg[1]; !tagLetter(c) && c != '(' && c != '[' {
			f.out.WriteByte('%')
			svg = svg[1:]
			continue
		}
		svg = f.tag(svg[1:])
	}
}

func tagLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c == 'C' || c == 'M' || c == '#' || c == '='
}

func tagDigit(c byte) bool { return c >= '0' && c <= '9' }

// script gives what comes after one, which is in brackets.
func script(s string, open, end byte) string {
	deep := 0
	for i := range len(s) {
		switch s[i] {
		case open:
			deep++
		case end:
			if deep--; deep == 0 {
				return s[i+1:]
			}
		}
	}
	return ""
}

func (f *filling) tag(s string) (rest string) {
	f.words = f.words[:0]
	skipped := false
	if s[0] == '(' {
		s, skipped = script(s, '(', ')'), true
	}
	if s != "" && s[0] == '[' {
		s, skipped = script(s, '[', ']'), true
	}
	if w, after, ok := f.named(s); ok { // deviation D-210
		f.words, s = w, after
	}
	for s != "" && (tagLetter(s[0]) || tagDigit(s[0]) || strings.IndexByte("-'|!", s[0]) >= 0) {
		if s[0] == '!' {
			s = s[1:]
			break
		}
		var w word
		n := 0
		for n < len(s) && tagLetter(s[n]) {
			n++
		}
		w.code, s = s[:n], strings.TrimPrefix(s[n:], "-")
		for s != "" && tagDigit(s[0]) {
			w.value = min(w.value*10+int32(s[0]-'0'), 100000)
			s = s[1:]
		}
		s = strings.TrimPrefix(s, "-")
		f.words = append(f.words, w)
		if s != "" && (s[0] == '\'' || s[0] == '|') {
			n := strings.IndexAny(s[1:], "'|")
			if n < 0 {
				n = len(s) - 1
			}
			f.words = append(f.words, word{code: s[1 : n+1], quoted: true})
			s = s[min(n+2, len(s)):]
		}
		if s != "" && s[0] == '!' {
			s = s[1:]
			break
		}
	}
	if len(f.words) > 0 && !skipped {
		f.write()
	}
	return s
}

// named finds the name of a pool or a pair in "c-name-place", also when it has more than small letters.
func (f *filling) named(s string) (w []word, rest string, ok bool) {
	after, ok := strings.CutPrefix(s, "c-")
	if !ok {
		if after, ok = strings.CutPrefix(s, "c0-"); !ok {
			return nil, "", false
		}
	}
	var names []string
	for _, p := range f.k.written.pools {
		names = append(names, p.name)
	}
	for _, p := range f.k.written.pairs {
		names = append(names, p.name)
	}
	best := ""
	for _, n := range names {
		if r, ok := strings.CutPrefix(after, n); ok && len(n) > len(best) && len(r) > 1 && r[0] == '-' && tagDigit(r[1]) {
			best = n
		}
	}
	if best == "" || f.p.faults {
		return nil, "", false
	}
	after = after[len(best)+1:]
	n := 0
	for n < len(after) && n < 4 && tagDigit(after[n]) {
		n++
	}
	place, _ := strconv.Atoi(after[:n])
	return []word{{code: "c"}, {code: best, value: int32(place)}}, strings.TrimPrefix(after[n:], "-"), true //nolint:gosec // at most 9999
}

var inXML = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&apos;", `"`, "&quot;")

func (f *filling) text(s string) { f.out.WriteString(inXML.Replace(s)) }

func (f *filling) at(i int) word {
	if i < len(f.words) {
		return f.words[i]
	}
	return word{}
}

func (f *filling) write() {
	a, b := f.words[0], f.at(1)
	if a.quoted || a.code == "" {
		return
	}
	switch a.code[0] {
	case 'm':
		f.match(a.value)
	case 'c':
		f.competitor(a.value)
	case 'r': // JudoShiai stops when there is no such place, or no such word or match in the tags below (deviation D-213)
		if list := f.o.ends(); a.value > 0 && int(a.value) <= len(list) {
			f.person(list[a.value-1].Who, 1, false)
		}
	case 'i':
		switch b.code {
		case "competition":
			f.text(f.p.name)
		case "date":
			f.text(f.p.date)
		case "place":
			f.text(f.p.place)
		case "catname":
			f.text(f.k.Name)
		case "tatami":
			if f.k.Mat != 0 {
				f.text(strconv.Itoa(int(f.k.Mat)))
			}
		case "printdate":
			f.text(f.now)
		}
	case 't':
		if n := int(a.value) + 1; n < len(f.p.words.Words) { // the first one in the file is its name
			f.text(f.p.w(n))
		}
	case 'h':
		if m, ok := f.fight(b.value); ok && strings.HasPrefix(b.code, "m") {
			who := m.white
			if f.at(2).value == 1 {
				who = m.blue
			}
			if x := f.p.athlete(who); x != nil && x.Deleted&HansokuMake != 0 {
				f.out.WriteString(" text-decoration='line-through'") // in JudoShiai the whole sheet is empty then (deviation D-212)
			}
		}
	case 'n':
		f.text(strconv.Itoa(int(f.k.Count)))
	}
}

func (f *filling) fight(n int32) (fight, bool) {
	if n < 1 || int(n) >= len(f.o.m) {
		return fight{}, false
	}
	return f.o.m[n], true
}

func (f *filling) match(n int32) {
	m, ok := f.fight(n)
	if !ok {
		return
	}
	b := f.at(1)
	first := b.value == 1
	if b.code == "" && !b.quoted {
		if b.value == 0 {
			return
		}
		who, other := m.white, m.blue
		won := m.whitePoints > m.bluePoints
		if first {
			who, other, won = m.blue, m.white, m.bluePoints > m.whitePoints
		}
		switch {
		case who >= realPerson:
			f.person(who, 2, won)
		case f.p.draw != drawCanadian:
		case other >= realPerson && who == bye:
			f.text("BYE")
		default: // which match they come from
			if i := slices.IndexFunc(f.words[2:], func(w word) bool { return !w.quoted && strings.HasPrefix(w.code, "m") }); i >= 0 {
				f.out.WriteString(`<tspan font-weight="bold" fill="orange">`)
				f.text(strconv.Itoa(int(f.words[i+2].value)))
				f.out.WriteString("</tspan>")
			}
		}
		return
	}
	if b.quoted {
		return
	}
	points, score, lost := m.whitePoints, m.whiteScore, m.whitePoints <= m.bluePoints
	who := m.white
	if first {
		points, score, lost, who = m.bluePoints, m.blueScore, m.bluePoints <= m.whitePoints, m.blue
	}
	next, only := 2, false
	if c := f.at(2); len(f.words) > 2 && c.code == "" && !c.quoted {
		only = c.value&1 != 0 && m.bluePoints == 0 && m.whitePoints == 0 || b.code[0] == 'p' && c.value&2 != 0 && lost && !f.p.is("KeepLosersPoints")
		next++
	}
	is := func(v int32, s string) { // instead of a number there may be a text
		if c := f.at(next); strings.HasPrefix(c.code, "=") && !c.quoted {
			if c.value == v {
				f.out.WriteString(f.at(next + 1).code)
				return
			} else if f.at(next+2).value != 0 {
				return
			}
		}
		f.text(s)
	}
	switch {
	case b.code[0] == 'p':
		if f.p.is("KeepLosersPoints") {
			if s := orScore(0, score); s != 0 || f.p.faults { // a win in golden score may be worth 1, and is still an ippon here
				points = s
			} // or else what the match is worth (deviation D-208)
		}
		if only {
			return
		}
		if c := f.at(next); strings.HasPrefix(c.code, "c") && !c.quoted {
			x := f.p.athlete(who)
			if points != 0 && (f.p.draw != drawCanadian || x == nil || x.Deleted&HansokuMake == 0) {
				f.text(f.p.wayToWin(m))
			}
			return
		}
		is(points, f.p.cellText(points, f.k))
	case b.code[0] == 's':
		if !only {
			is(score, f.p.scoreText(score, f.k.Name))
		}
	case b.code[0] == 't':
		if m.seconds != 0 {
			f.text(clock(m.seconds))
		}
	case b.code[0] == '#', b.code == "mn":
		f.text(strconv.Itoa(int(n)))
	case b.code == "winner":
		if who := f.o.won(m, true); who >= realPerson {
			f.person(who, 2, false)
		} else if m.bluePoints == pointsDraw && m.whitePoints == pointsDraw && m.blueScore&15 == 3 {
			f.text("2xHANSOKUMAKE")
		}
	}
}

func (f *filling) competitor(n int32) {
	var pool *ownPoolNow
	var pair *ownPair
	var now ownPairNow
	from, place, who := 1, 0, int32(0) // from: where what is asked begins
	if n == 0 {
		b := f.at(1)
		from, place = 2, int(b.value)-1
		if i := slices.IndexFunc(f.k.written.pools, func(p ownPool) bool { return p.name == b.code }); i >= 0 {
			pool = &f.o.pools[i]
		} else if i := slices.IndexFunc(f.k.written.pairs, func(p ownPair) bool { return p.name == b.code }); i >= 0 {
			pair, now = &f.k.written.pairs[i], f.o.pairs[i]
		}
		switch {
		case place < 0:
		case pool != nil && place < len(pool.who):
			who = pool.who[place]
		case pair != nil && place < 2:
			m := f.o.m[pair.fights[0]]
			who = [2]int32{m.blue, m.white}[place]
		}
	} else {
		for i, sides := range f.k.written.fights {
			if side := slices.IndexFunc(sides[:], func(s ownSide) bool { return s.kind == fromPlace && s.number == n }); side >= 0 {
				who = [2]int32{f.o.m[i+1].blue, f.o.m[i+1].white}[side]
				break
			}
		}
		for i := range f.o.pools {
			if at := slices.Index(f.o.pools[i].who, who); at >= 0 && who >= realPerson {
				pool, place = &f.o.pools[i], at
				break
			}
		}
	}
	if who < realPerson {
		return
	}
	b := f.at(from)
	if b.quoted || len(b.code) != 1 || b.code == "s" {
		if n == 0 && f.p.faults { // the name of the pool is no part of the name
			from = 1
		}
		f.person(who, from, false)
		return
	}
	wins, points, came, finished := int32(0), int32(0), 0, false
	switch {
	case pool != nil:
		wins, points, finished = pool.wins[place], pool.points[place], pool.finished
		if finished {
			came = slices.Index(pool.place, place) + 1
		}
	case pair != nil:
		if finished = now.finished; finished {
			if came = 2; now.winner == who {
				came = 1
			}
		}
		if !f.p.faults { // deviation D-207
			wins, points = f.pairSum(*pair, who)
		}
	}
	switch b.code {
	case "w":
		if wins != 0 || finished {
			f.text(strconv.Itoa(int(wins)))
		}
	case "p":
		if points != 0 || finished {
			f.text(sumText(points))
		}
	case "r":
		if came != 0 {
			f.text(strconv.Itoa(came))
		}
	}
}

// pairSum is what somebody has won in a best of three.
func (f *filling) pairSum(p ownPair, who int32) (wins, points int32) {
	for _, n := range p.fights {
		m := f.o.m[n]
		own, other := m.bluePoints, m.whitePoints
		if m.white == who {
			own, other = other, own
		}
		if own <= other {
			continue
		}
		wins++
		if f.k.Deleted&TeamEvent != 0 {
			points += own
		} else {
			points += f.p.worth(own, f.k.Name)
		}
	}
	return wins, points
}

// person writes one, as the words from a place on say.
func (f *filling) person(who int32, from int, bold bool) {
	a := f.p.athlete(who)
	if a == nil {
		return
	}
	fmt.Fprintf(&f.out, `<tspan class="cmp%d">`, a.Index)
	part := func(how string) { f.out.WriteString("</tspan>" + fmt.Sprintf(`<tspan class="cmp%d"%s>`, a.Index, how)) }
	for i := min(from, len(f.words)); i < len(f.words); i++ {
		w := f.words[i]
		if w.quoted {
			f.out.WriteString(w.code)
			continue
		}
		switch w.code {
		case "first":
			f.text(a.First)
		case "last":
			f.text(a.Last)
		case "grd":
			f.text(f.p.belt(a))
		case "club":
			if f.p.as.Full && a.Last != nobody {
				f.text(a.Club)
			} else {
				f.text(f.p.as.club(a, inSheets))
			}
		case "country":
			f.text(a.Country)
		case "weight":
			f.text(fmt.Sprintf("%d.%02d", a.Weight/1000, a.Weight%1000/10))
		case "s":
			f.out.WriteString(" ")
		case "disnam":
			name := f.p.as.both(a, inLists)
			if g := f.p.belt(a); g != "" {
				name += " (" + g + ")"
			}
			f.text(name)
		case "hm":
			switch {
			case a.Deleted&HansokuMake != 0 && w.value == 1:
				part(` text-decoration="line-through"`) // JudoShiai writes a word that no program draws (deviation D-211)
			case a.Deleted&HansokuMake != 0 && w.value == 2:
				i = len(f.words) // not written at all
			case a.Deleted&HansokuMake != 0:
				part("")
			case a.Deleted&poolTie != 0:
				part(` fill="red" style="fill:red"`)
			case bold:
				part(` font-weight="bold" style="font-weight:bold"`)
			}
		}
	}
	f.out.WriteString("</tspan>")
}

/* how a match was won, in letters */

var waysToWin = [...]string{"", "(T)", "(H)", "(C)", "(L)", "SOG", "HAN", "KIK", "T", "H", "YUS", "SHI", "FUS", "TT", "TH",
	"IPO", "WAZ", "WIP", "YUK", "GS", "GSI", "GSW", "GSY", "GSD", "DHM"}

const pointsWazaari, pointsYuko = 7, 5

func (b book) wayToWin(m fight) string {
	golden, points := m.legend&0x100 != 0, int32(0)
	if m.bluePoints != m.whitePoints {
		points = max(m.bluePoints, m.whitePoints)
	}
	pick := func(usual, late string) string {
		if golden {
			return late
		}
		return usual
	}
	two := func(s int32) bool {
		if b.faults {
			return s>>8&15 >= 2
		}
		return s>>12&15 >= 2
	}
	switch {
	case m.legend != 0 && !golden:
		if m.legend > 0 && int(m.legend) < len(waysToWin) {
			return waysToWin[m.legend]
		}
		return ""
	case points != 0 && golden && b.is("GoldenScoreWinGives1Point"):
		return "GS"
	case m.blueScore&15 >= 3 || m.whiteScore&15 >= 3:
		return "HAN"
	case points == 10 && (two(m.blueScore) || two(m.whiteScore)):
		return pick("WIP", "GSW")
	case points == 10:
		return pick("IPO", "GSI")
	case points == pointsWazaari && !b.faults, points == pointsYuko && b.faults: // deviation D-209
		return pick("WAZ", "GSW")
	case points == pointsYuko:
		return pick("YUK", "GSY")
	case points == 1:
		return pick("YUS", "GSD")
	case points == 0 && (m.blueScore&15 != 0 || m.whiteScore&15 != 0):
		return "SHI"
	}
	return ""
}

// ownSheet is a page of a system of one's own. When there is no drawing for it, the one is used that we make ourselves.
func (p *printer) ownSheet(k Category, page int) *paper.Page {
	svg := ""
	if page < len(k.written.templates) {
		svg = plain(k.written.templates[page])
	}
	if svg == "" && page == 0 {
		svg = k.written.example()
	}
	if svg == "" {
		return nil
	}
	w, h, err := paper.Size(svg)
	if err != nil {
		return nil
	}
	pg := &paper.Page{W: paperWidth, H: paperHeight}
	if w > h {
		pg = &paper.Page{W: paperHeight, H: paperWidth, Turn: true}
	}
	if _, err = pg.Draw(p.fill(k, svg)); err != nil {
		return nil
	}
	return pg
}
