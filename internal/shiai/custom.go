// SPDX-License-Identifier: GPL-3.0-or-later
// Follows custom-category-parser.c and custom-category.c in JudoShiai, see NOTICE.

package shiai

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

// How much there can be of each thing in a system of one's own.
const (
	mostOwnSystems   = 64
	mostOwnMatches   = 512
	mostOwnPlaces    = 16
	mostOwnPools     = 64
	mostOwnPoolFight = 64
	mostOwnPairs     = 16
	mostOwnGroups    = 8
	mostOwnPages     = 30
)

// What one side of a match in such a system can be.
const (
	fromPlace int32 = 1 + iota // a place in the draw
	fromMatch                  // the winner or the loser of a match
	fromPool                   // a place in a pool
	fromPair                   // the winner or the loser of a best of three
)

// ownSide is who is on one side: number is that of the place, the match, the pool or the pair, from 1.
type ownSide struct {
	kind, number, pos int32
	before            [8]int8 // on through the matches of that one before: 1 or 2 for each
}

type ownPool struct {
	name    string
	fights  []int32
	members []ownSide
}

type ownPair struct {
	name   string
	fights [3]int32
}

// ownPlace is where a place in the results comes from. counts, if not 0, is the place it counts as.
type ownPlace struct{ kind, number, pos, counts int32 }

type ownGroup struct {
	kind    int32
	members []int32
}

// ownSystem is a competition system that somebody has written in a file.
type ownSystem struct {
	table     int32 // its number in the competition, from the short name
	long      string
	short     string
	draw      string
	min, max  int
	pools     []ownPool
	pairs     []ownPair
	fights    [][2]ownSide
	places    []ownPlace
	groups    []ownGroup
	templates [][]byte // the sheets, as SVG
}

// ownTable is the number of a system with this short name.
func ownTable(short string) int32 {
	h := uint32(5381)
	for _, c := range []byte(short) {
		h = h*33 + uint32(int32(int8(c))) //nolint:gosec // as g_str_hash counts
	}
	return int32(h << 5) //nolint:gosec // as JudoShiai stores it
}

/* reading the text */

type symbol int

const (
	symNone symbol = iota
	symPool
	symKnockout
	symPair
	symMatch
	symDot
	symColon
	symBefore
	symName
	symNumber
	symCompetitor
	symLineEnd
	symEnd
	symPlace
	symDash
	symLeft
	symRight
	symOrder
	symPage
	symSVG
	symInfo
	symWrong
	symID
	symGroup
	symDraw
)

var symbolNames = [...]string{"", "rr", "ko", "b3", "match", ".", ":", "p", "identifier", "number", "competitor", "end-of-line", "end-of-file", "pos", "-", "(", ")",
	"order", "page", "svg", "info", "error", "id", "group", "draw"}

var symbolOf = map[string]symbol{"id": symID, "rr": symPool, "ko": symKnockout, "b3": symPair, "p": symBefore, "order": symOrder, "page": symPage, "svg": symSVG,
	"info": symInfo, "draw": symDraw}

// SystemFault is what is wrong in a file. Each % in the text stands for one of the words.
type SystemFault struct {
	Line  int      `json:"line,omitempty"`
	Text  string   `json:"text"`
	Words []string `json:"words,omitempty"`
}

func (f *SystemFault) Error() string {
	t := f.Text
	for _, w := range f.Words {
		t = strings.Replace(t, "%", w, 1)
	}
	if f.Line > 0 {
		t = fmt.Sprintf("line %d: %s", f.Line, t)
	}
	return t
}

// writtenSide is one side of a match as it is written: a competitor, or a name that is looked up in the end.
type writtenSide struct {
	place  int32
	name   string
	pos    int32
	before [8]int8
}

type writtenFight struct {
	name                          string
	level, number, first, ordered int // first is the number that can stand before a line
	sides                         [2]writtenSide
}

type writtenPool struct {
	name    string
	fights  []string
	members []writtenSide
}

type writtenPair struct {
	name   string
	fights [3]string
}

type writtenPlace struct {
	name        string
	pos, counts int32
}

type ownReader struct {
	text            []byte
	at, line        int
	sym             symbol
	value, taken    int32
	word, takenWord string
	wrong           *SystemFault
	known           bool // there has been a line that only a system has
	first           int
	side            writtenSide
	long, short     string
	draw            string
	min, max        int32
	fights          []writtenFight
	pools           []writtenPool
	pairs           []writtenPair
	places          [mostOwnPlaces]writtenPlace
	order           [][2]writtenSide
	groups          [mostOwnGroups][]int32
	groupCount      int
}

func (r *ownReader) char() int {
	get := func() int {
		if r.at >= len(r.text) {
			r.at++
			return -1
		}
		r.at++
		return int(r.text[r.at-1])
	}
	c := get()
	for c == '\r' {
		c = get()
	}
	if c == '\t' {
		return ' '
	}
	if c == '\\' { // the line goes on in the next one
		c = get()
		if c == '\r' {
			c = get()
		}
		if c == '\n' {
			r.line++
			c = get()
		}
	}
	return c
}

func letter(c int) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }
func digit(c int) bool  { return c >= '0' && c <= '9' }

// numberIn is the number that a word starts with, from a place in it. Nothing in a system can be as large as a million.
func numberIn(w string) int32 {
	n := int32(0)
	for _, c := range []byte(w) {
		if !digit(int(c)) {
			break
		}
		n = min(n*10+int32(c-'0'), 1e6)
	}
	return n
}

func (r *ownReader) next() {
	if r.wrong != nil {
		r.sym = symEnd
		return
	}
	c := r.char()
	for {
		for c == ' ' {
			c = r.char()
		}
		if c != '#' {
			break
		}
		for c != -1 && c != '\n' {
			c = r.char()
		}
		r.line++
		c = r.char()
	}
	switch {
	case c == '\n':
		r.sym = symLineEnd
		r.line++
	case c < 0:
		r.sym = symEnd
	case strings.IndexByte(".:-()", byte(c)) >= 0:
		r.sym = [...]symbol{symDot, symColon, symDash, symLeft, symRight}[strings.IndexByte(".:-()", byte(c))]
	case digit(c):
		n := []byte{}
		from := r.at
		for digit(c) {
			n = append(n, byte(c))
			from = r.at
			c = r.char()
		}
		r.at = from
		r.value, r.sym = numberIn(string(n)), symNumber
	case c == '"':
		w := []byte{}
		for c = r.char(); len(w) < 255 && c != '"'; c = r.char() {
			if c < ' ' {
				r.sym = symWrong
				return
			}
			if c == '\\' {
				c = r.char()
			}
			w = append(w, byte(c)) //nolint:gosec // a character, or the end that stops the next round
		}
		r.word, r.sym = string(w), symName
	case letter(c):
		w := []byte{}
		from := r.at
		for len(w) < 255 && (letter(c) || digit(c)) {
			w = append(w, byte(c)) //nolint:gosec // a letter
			from = r.at
			c = r.char()
		}
		r.at = from
		r.word = string(w)
		number := func(n int) bool { return len(r.word) > n && digit(int(r.word[n])) }
		switch s, ok := symbolOf[r.word]; {
		case ok:
			r.sym = s
		case strings.HasPrefix(r.word, "pos") && number(3):
			r.sym, r.value = symPlace, numberIn(r.word[3:])
		case strings.HasPrefix(r.word, "group") && number(5):
			r.sym, r.value = symGroup, numberIn(r.word[5:])
		case r.word[0] == 'c' && number(1):
			r.sym, r.value = symCompetitor, numberIn(r.word[1:])
		case r.word[0] == 'M' && number(1):
			r.sym, r.value = symMatch, numberIn(r.word[1:])
		default:
			r.sym = symName
		}
	}
	// Any other character is passed over, and what came before it is taken once more. So does JudoShiai.
}

func (r *ownReader) accept(s symbol) bool {
	if r.sym != s {
		return false
	}
	r.taken, r.takenWord = r.value, r.word
	r.next()
	return true
}

func (r *ownReader) fail(text string, words ...string) bool {
	if r.wrong == nil {
		r.wrong = &SystemFault{Text: text, Words: words}
	}
	return false
}

func (r *ownReader) expect(s ...symbol) bool {
	for _, s := range s {
		if !r.accept(s) {
			if r.fail("Unexpected symbol “%” (expected “%”)", symbolNames[r.sym], symbolNames[s]); r.wrong.Line == 0 {
				r.wrong.Line = r.line
			}
			return false
		}
	}
	return r.wrong == nil
}

// player reads one side into r.side.
func (r *ownReader) player(must bool) bool {
	r.side = writtenSide{}
	if r.accept(symCompetitor) {
		r.side.place = r.taken
		return true
	}
	if r.accept(symName) {
		r.side.name = r.takenWord
		if !r.expect(symDot, symNumber) {
			return false
		}
		r.side.pos = r.taken
		for n := 0; r.accept(symDot); n++ {
			if !r.expect(symBefore, symDot, symNumber) {
				return false
			}
			if n == len(r.side.before) {
				return r.fail("Too many % in %", ".p", r.side.name)
			}
			r.side.before[n] = int8(min(r.taken, 127)) //nolint:gosec // 1 or 2
		}
		return true
	}
	if must {
		r.fail("Competitor expected")
		r.wrong.Line = r.line
	}
	return false
}

// fight is the match with a name, made if there is none.
func (r *ownReader) fight(name string) *writtenFight {
	for i := range r.fights {
		if r.fights[i].name == name {
			return &r.fights[i]
		}
	}
	if len(r.fights) == mostOwnMatches {
		r.fail("Too many matches, max = %", fmt.Sprint(mostOwnMatches))
		return &writtenFight{}
	}
	r.fights = append(r.fights, writtenFight{name: name})
	return &r.fights[len(r.fights)-1]
}

func (r *ownReader) put(name string, sides ...writtenSide) *writtenFight {
	f := r.fight(name)
	f.first, f.number = r.first, r.line
	copy(f.sides[:], sides)
	return f
}

// block reads one line.
func (r *ownReader) block() bool {
	r.first = 0
	if r.accept(symNumber) {
		r.first = int(r.taken)
	}
	switch {
	case r.accept(symInfo):
		if !r.expect(symName) {
			return false
		}
		r.long = upTo(r.takenWord, 63)
		if !r.expect(symName) {
			return false
		}
		r.short = upTo(r.takenWord, 15)
		if !r.expect(symNumber) {
			return false
		}
		r.min = r.taken
		if !r.expect(symNumber) {
			return false
		}
		r.max, r.known = r.taken, true
		return r.expect(symLineEnd)
	case r.accept(symDraw):
		if !r.expect(symName) {
			return false
		}
		r.draw = upTo(r.draw+r.takenWord, 255)
		return true
	case r.accept(symSVG): // which page a match is on is only for the example template, and there it is always the first
		if r.accept(symPage) && !r.expect(symNumber) {
			return false
		}
		return r.expect(symLineEnd)
	case r.accept(symName):
		name := r.takenWord
		f := r.put(name)
		if r.wrong != nil || !r.expect(symColon) {
			return false
		}
		for i := range f.sides {
			if !r.player(true) {
				return false
			}
			f.sides[i] = r.side
		}
		r.known = true
		return r.expect(symLineEnd)
	case r.accept(symPair):
		return r.pairLine()
	case r.accept(symPool):
		return r.poolLine()
	case r.accept(symKnockout):
		return r.knockoutLine()
	case r.accept(symOrder):
		for r.player(false) {
			if len(r.order) == mostOwnMatches {
				return r.fail("Too many matches in order, max = %", fmt.Sprint(mostOwnMatches))
			}
			one := r.side
			if !r.expect(symDash) {
				return false
			}
			if r.player(false) {
				r.order = append(r.order, [2]writtenSide{one, r.side})
			}
		}
		return r.expect(symLineEnd)
	case r.accept(symPlace):
		at := int(r.taken) - 1
		if at < 0 || at >= mostOwnPlaces {
			return r.fail("Wrong position number, values 1-% are valid", fmt.Sprint(mostOwnPlaces))
		}
		if !r.expect(symName) {
			return false
		}
		p := &r.places[at]
		p.name = r.takenWord
		if !r.expect(symDot, symNumber) {
			return false
		}
		p.pos = r.taken
		if r.accept(symNumber) {
			p.counts = r.taken
		}
		return r.expect(symLineEnd)
	case r.accept(symGroup):
		at := int(r.taken) - 1
		if at < 0 || at >= mostOwnGroups {
			return r.fail("Wrong group index, 1-% are valid", fmt.Sprint(mostOwnGroups))
		}
		r.accept(symPool)
		r.groups[at] = nil
		for r.player(false) {
			if r.side.place != 0 && len(r.groups[at]) < mostCompetitors {
				r.groups[at] = append(r.groups[at], r.side.place)
			}
		}
		r.groupCount = max(r.groupCount, at+1)
		return r.expect(symLineEnd)
	}
	r.accept(symLineEnd)
	return true
}

func (r *ownReader) pairLine() bool {
	if len(r.pairs) == mostOwnPairs {
		return r.fail("Too many best of three pools, max = %", fmt.Sprint(mostOwnPairs))
	}
	if !r.expect(symName) {
		return false
	}
	name := r.takenWord
	p := writtenPair{name: name}
	for i := range p.fights {
		p.fights[i] = fmt.Sprintf("%s_%d", name, i+1)
		r.put(p.fights[i])
	}
	if !r.expect(symColon) {
		return false
	}
	for i := range 2 {
		if !r.player(true) {
			return false
		}
		for _, n := range p.fights {
			r.fight(n).sides[i] = r.side
		}
	}
	r.pairs, r.known = append(r.pairs, p), true
	return r.expect(symLineEnd)
}

func (r *ownReader) poolLine() bool {
	if len(r.pools) == mostOwnPools {
		return r.fail("Too many round robin pools, max = %", fmt.Sprint(mostOwnPools))
	}
	if !r.expect(symName) {
		return false
	}
	p := writtenPool{name: r.takenWord}
	if !r.expect(symColon) {
		return false
	}
	for r.player(len(p.members) == 0) {
		p.members = append(p.members, r.side)
	}
	if r.wrong != nil {
		return false
	}
	for i := range p.members {
		for j := i + 1; j < len(p.members); j++ {
			if len(p.fights) == mostOwnPoolFight {
				return r.fail("Too many round robin matches, max = %", fmt.Sprint(mostOwnPoolFight))
			}
			name := fmt.Sprintf("%s_%d_%d", p.name, i, j)
			r.put(name, p.members[i], p.members[j])
			p.fights = append(p.fights, name)
		}
	}
	r.pools, r.known = append(r.pools, p), true
	return r.expect(symLineEnd)
}

func (r *ownReader) knockoutLine() bool {
	if !r.expect(symName) {
		return false
	}
	name := r.takenWord
	if !r.expect(symColon) {
		return false
	}
	n := 0
	for r.player(n == 0) {
		n++
		one := r.side
		f := r.put(fmt.Sprintf("%s_1_%d", name, n), one)
		if r.wrong != nil {
			return false
		}
		if !r.player(n == 1) {
			return r.wrong == nil
		}
		f.sides[1] = r.side
	}
	if r.wrong != nil {
		return false
	}
	for level, n := 2, n/2; n >= 1; level, n = level+1, n/2 {
		for i := range n {
			this := fmt.Sprintf("%s_%d_%d", name, level, i+1)
			if n == 1 {
				this = name
			}
			f := r.put(this)
			for s := range f.sides {
				f.sides[s].name, f.sides[s].pos = fmt.Sprintf("%s_%d_%d", name, level-1, 2*i+s+1), 1
				f = r.fight(this)
			}
			for s := range f.sides {
				r.fight(f.sides[s].name)
				f = r.fight(this)
			}
			if r.wrong != nil {
				return false
			}
		}
	}
	r.known = true
	return r.expect(symLineEnd)
}

// depth gives each match its distance to the match that decides a place.
func (r *ownReader) depth(name string, level int) {
	i := slices.IndexFunc(r.fights, func(f writtenFight) bool { return f.name == name })
	if name == "" || i < 0 || r.fights[i].level != 0 { // those behind it have got theirs already
		return
	}
	r.fights[i].level = level
	for _, s := range r.fights[i].sides {
		if s.place == 0 {
			r.depth(s.name, level+1)
		}
	}
}

// sorted are the matches in the order they get their numbers.
func (r *ownReader) sorted() []writtenFight {
	l := slices.Clone(r.fights)
	for i := range l {
		l[i].ordered = slices.Index(r.order, l[i].sides) + 1
	}
	swap := func(later func(a, b writtenFight) bool) {
		for i := range l {
			for j := i + 1; j < len(l); j++ {
				if later(l[i], l[j]) {
					l[i], l[j] = l[j], l[i]
				}
			}
		}
	}
	swap(func(a, b writtenFight) bool {
		return a.first > b.first && b.first != 0 || a.level < b.level && a.level != 0 || a.level == b.level && a.number > b.number
	})
	swap(func(a, b writtenFight) bool { return b.ordered != 0 && a.ordered > b.ordered })
	return l
}

func upTo(s string, n int) string { return s[:min(len(s), n)] }

// readSystem reads a file that describes a system.
func readSystem(text []byte) (*ownSystem, error) {
	r := &ownReader{text: text, line: 1}
	r.next()
	for r.sym != symEnd {
		at, sym := r.at, r.sym
		if !r.block() && r.wrong == nil {
			r.fail("Wrong info")
		}
		if r.wrong != nil {
			break
		}
		if r.at == at && r.sym == sym { // JudoShiai reads the same line for ever here (deviation D-197)
			r.expect(symName)
			break
		}
	}
	// A text about something else has none of the lines of a system. (deviation D-197)
	if !r.known && !bytes.Contains(text, []byte("info")) {
		return nil, &SystemFault{Text: "The file is not a competition system. It is skipped."}
	}
	if r.wrong != nil {
		return nil, r.wrong
	}
	for _, p := range r.places[1:] {
		r.depth(p.name, 1)
	}
	fights := r.sorted()
	s := &ownSystem{long: r.long, short: r.short, draw: r.draw, min: int(r.min), max: int(r.max)}
	number := func(name string) int32 {
		return int32(slices.IndexFunc(fights, func(f writtenFight) bool { return f.name == name })) + 1
	}
	pool := func(name string) int32 {
		return int32(slices.IndexFunc(r.pools, func(p writtenPool) bool { return p.name == name })) + 1
	}
	pair := func(name string) int32 {
		return int32(slices.IndexFunc(r.pairs, func(p writtenPair) bool { return p.name == name })) + 1
	}
	from := func(w writtenSide) (ownSide, bool) {
		switch {
		case w.place != 0:
			return ownSide{kind: fromPlace, number: w.place}, true
		case pool(w.name) > 0:
			return ownSide{kind: fromPool, number: pool(w.name), pos: w.pos}, true
		case pair(w.name) > 0:
			return ownSide{kind: fromPair, number: pair(w.name), pos: w.pos}, true
		}
		return ownSide{fromMatch, number(w.name), w.pos, w.before}, number(w.name) > 0
	}
	// JudoShiai says nothing about a side without a name or with one that does not exist, and goes astray later. (deviation D-198)
	missing := func(w writtenSide) error {
		if w.name == "" {
			return &SystemFault{Text: "Competitor expected"}
		}
		return &SystemFault{Text: "There is nothing called “%”", Words: []string{w.name}}
	}
	for _, p := range r.pools {
		o := ownPool{name: upTo(p.name, 15)}
		for _, f := range p.fights {
			o.fights = append(o.fights, number(f))
		}
		for _, m := range p.members {
			c, ok := from(m)
			if !ok {
				return nil, missing(m)
			}
			o.members = append(o.members, c)
		}
		s.pools = append(s.pools, o)
	}
	for _, p := range r.pairs {
		s.pairs = append(s.pairs, ownPair{upTo(p.name, 15), [3]int32{number(p.fights[0]), number(p.fights[1]), number(p.fights[2])}})
	}
	for _, f := range fights {
		var sides [2]ownSide
		for i, w := range f.sides {
			c, ok := from(w)
			if !ok {
				return nil, missing(w)
			}
			sides[i] = c
		}
		s.fights = append(s.fights, sides)
	}
	for _, p := range r.places {
		if p.name == "" {
			break
		}
		c, ok := from(writtenSide{name: p.name, pos: p.pos})
		if !ok {
			return nil, missing(writtenSide{name: p.name})
		}
		s.places = append(s.places, ownPlace{c.kind, c.number, p.pos, p.counts})
	}
	for _, g := range r.groups[:r.groupCount] {
		s.groups = append(s.groups, ownGroup{members: g})
	}
	if r.groupCount == 0 {
		s.defaultGroups()
	}
	if s.min < 1 || s.min > s.max || s.long == "" || s.short == "" {
		return nil, &SystemFault{Text: "Wrong info"}
	}
	if s.max > mostCompetitors { // nobody can have such a place (deviation D-198)
		return nil, &SystemFault{Text: "Too many competitors, max = %", Words: []string{fmt.Sprint(mostCompetitors)}}
	}
	places := []ownSide{}
	for _, f := range s.fights {
		places = append(places, f[:]...)
	}
	for _, p := range s.pools {
		places = append(places, p.members...)
	}
	for _, c := range places {
		if c.kind == fromPlace && int(c.number) > s.max {
			return nil, &SystemFault{Text: "“%” is more than the largest number of competitors", Words: []string{fmt.Sprintf("c%d", c.number)}}
		}
	}
	if s.loops() {
		return nil, &SystemFault{Text: "A match waits for itself"}
	}
	s.table = ownTable(s.short)
	return s, nil
}

// defaultGroups are written as JudoShiai does. Nothing reads them, there or here.
func (s *ownSystem) defaultGroups() {
	for _, p := range s.pairs {
		if n := int(p.fights[0]); len(s.groups) < mostOwnGroups && n < len(s.fights) && s.fights[n][0].kind == fromPlace {
			s.groups = append(s.groups, ownGroup{members: []int32{s.fights[n][0].number, s.fights[n][1].number}})
		}
	}
	for _, p := range s.pools {
		if len(s.groups) < mostOwnGroups && p.members[0].kind == fromPlace {
			s.groups = append(s.groups, ownGroup{})
		}
	}
}

// loops tells if somebody can only come to a match by way of the same match.
func (s *ownSystem) loops() bool {
	state := make([]int, len(s.fights)+1)
	var visit func(n int32) bool
	visit = func(n int32) bool {
		if n < 1 || int(n) > len(s.fights) || state[n] == 2 {
			return false
		}
		if state[n] == 1 {
			return true
		}
		state[n] = 1
		for _, c := range s.fights[n-1] {
			if slices.ContainsFunc(s.behind(c), visit) {
				return true
			}
		}
		state[n] = 2
		return false
	}
	for n := range s.fights {
		if visit(int32(n + 1)) { //nolint:gosec // at most 512
			return true
		}
	}
	return false
}

// behind are the matches that must be over before it is known who comes to this side.
func (s *ownSystem) behind(c ownSide) []int32 {
	switch {
	case c.kind == fromMatch:
		return []int32{c.number}
	case c.kind == fromPool && int(c.number) <= len(s.pools) && c.number > 0:
		return s.pools[c.number-1].fights
	case c.kind == fromPair && int(c.number) <= len(s.pairs) && c.number > 0:
		return s.pairs[c.number-1].fights[:]
	}
	return nil
}

/* as it is kept in the competition */

const (
	tagVersion = iota
	tagLong
	tagShort
	tagMin
	tagMax
	tagPools
	tagPool
	tagPoolFights
	tagPoolFight
	tagFights
	tagFight
	tagOne
	tagTwo
	tagKind
	tagNumber
	tagPos
	tagBefore
	tagPlaces
	tagPlace
	tagPlaceKind
	tagPlaceNumber
	tagPlacePos
	tagPlaceCounts
	tagPairs
	tagPair
	tagGroups
	tagGroup
	tagPoolMembers
	tagMember
	tagDraw
)

const mostOwnBytes = 1 << 14

// encoded is nil when the system is too large to be kept.
func (s *ownSystem) encoded() []byte {
	b := []byte{tagVersion, 0}
	short := func(n int) { b = append(b, byte(n>>8), byte(n)) } //nolint:gosec // two bytes are what there is room for
	text := func(tag byte, t string, size int) {
		b = append(b, tag, byte(size)) //nolint:gosec // 16 or 64
		b = append(b, t...)
		b = append(b, make([]byte, size-len(t))...)
	}
	side := func(c ownSide) {
		b = append(b, tagKind, byte(c.kind), tagNumber) //nolint:gosec // 1 to 4
		short(int(c.number))
		b = append(b, tagPos, byte(c.pos), tagBefore) //nolint:gosec // a place in a pool
		for _, p := range c.before {
			b = append(b, byte(p)) //nolint:gosec // as it is
		}
	}
	text(tagLong, s.long, 64)
	text(tagShort, s.short, 16)
	b = append(b, tagMin)
	short(s.min)
	b = append(b, tagMax)
	short(s.max)
	for d := s.draw; d != ""; d = d[min(len(d), 64):] {
		text(tagDraw, upTo(d, 64), 64)
	}
	if len(s.pools) > 0 {
		b = append(b, tagPools, byte(len(s.pools))) //nolint:gosec // at most 64
		for _, p := range s.pools {
			text(tagPool, p.name, 16)
			b = append(b, tagPoolFights)
			short(len(p.fights))
			for _, n := range p.fights {
				b = append(b, tagPoolFight)
				short(int(n))
			}
			b = append(b, tagPoolMembers)
			short(len(p.members))
			for _, c := range p.members {
				b = append(b, tagMember)
				side(c)
			}
		}
	}
	if len(s.pairs) > 0 {
		b = append(b, tagPairs, byte(len(s.pairs))) //nolint:gosec // at most 16
		for _, p := range s.pairs {
			text(tagPair, p.name, 16)
			for _, n := range p.fights {
				short(int(n))
			}
		}
	}
	if len(s.fights) > 0 {
		b = append(b, tagFights)
		short(len(s.fights))
		for _, f := range s.fights {
			b = append(b, tagFight, tagOne)
			side(f[0])
			b = append(b, tagTwo)
			side(f[1])
		}
	}
	if len(s.places) > 0 {
		b = append(b, tagPlaces)
		short(len(s.places))
		for _, p := range s.places {
			b = append(b, tagPlace, tagPlaceKind, byte(p.kind), tagPlaceNumber) //nolint:gosec // 2 to 4
			short(int(p.number))
			b = append(b, tagPlacePos, byte(p.pos), tagPlaceCounts, byte(p.counts)) //nolint:gosec // places
		}
	}
	if len(s.groups) > 0 {
		b = append(b, tagGroups, byte(len(s.groups))) //nolint:gosec // at most 8
		for _, g := range s.groups {
			b = append(b, tagGroup, byte(g.kind)) //nolint:gosec // 0 or 1
			short(len(g.members))
			for _, n := range g.members {
				short(int(n))
			}
		}
	}
	if len(b) > mostOwnBytes {
		return nil
	}
	return b
}

type ownBytes struct {
	b    []byte
	fail bool
}

func (r *ownBytes) get() int32 {
	if len(r.b) == 0 {
		r.fail = true
		return -1
	}
	v := r.b[0]
	r.b = r.b[1:]
	return int32(v)
}
func (r *ownBytes) short() int32 { a := r.get(); return max(a, 0)<<8 | max(r.get(), 0) }
func (r *ownBytes) want(tag int32) {
	if r.get() != tag {
		r.fail = true
	}
}
func (r *ownBytes) count(n, most int32) int {
	if n > most || n < 0 {
		r.fail = true
		return 0
	}
	return int(n)
}
func (r *ownBytes) text(most int32) string {
	n := r.count(r.get(), most)
	if n > len(r.b) {
		r.fail = true
		return ""
	}
	t := r.b[:n]
	r.b = r.b[n:]
	t, _, _ = bytes.Cut(t, []byte{0})
	return string(t)
}
func (r *ownBytes) side() (c ownSide) {
	for {
		if len(r.b) == 0 {
			return c
		}
		switch r.b[0] {
		case tagKind:
			r.get()
			c.kind = r.get()
		case tagNumber:
			r.get()
			c.number = r.short()
		case tagPos:
			r.get()
			c.pos = r.get()
		case tagBefore:
			r.get()
			for i := range c.before {
				c.before[i] = int8(r.get()) //nolint:gosec // as it is
			}
		default:
			if c.kind != fromMatch { // JudoShiai leaves what happened to be there
				c.before = [8]int8{}
			}
			return c
		}
	}
}

// decodeSystem reads a system as it is kept. nil: it cannot be read.
func decodeSystem(b []byte, table int32) *ownSystem {
	r, s := &ownBytes{b: b}, &ownSystem{table: table}
	for len(r.b) > 0 && !r.fail {
		switch tag := r.get(); tag {
		case tagVersion:
			r.want(0)
		case tagLong:
			s.long = r.text(64)
		case tagShort:
			s.short = r.text(16)
		case tagMin:
			s.min = int(r.short())
		case tagMax:
			s.max = int(r.short())
		case tagDraw:
			s.draw = upTo(s.draw+r.text(64), 255)
		case tagPools:
			for range r.count(r.get(), mostOwnPools) {
				var p ownPool
				r.want(tagPool)
				p.name = r.text(16)
				r.want(tagPoolFights)
				for range r.count(r.short(), mostOwnPoolFight) {
					r.want(tagPoolFight)
					p.fights = append(p.fights, r.short())
				}
				r.want(tagPoolMembers)
				for range r.count(r.short(), mostCompetitors) {
					r.want(tagMember)
					p.members = append(p.members, r.side())
				}
				s.pools = append(s.pools, p)
			}
		case tagPairs:
			for range r.count(r.get(), mostOwnPairs) {
				r.want(tagPair)
				s.pairs = append(s.pairs, ownPair{r.text(16), [3]int32{r.short(), r.short(), r.short()}})
			}
		case tagFights:
			for range r.count(r.short(), mostOwnMatches) {
				r.want(tagFight)
				r.want(tagOne)
				one := r.side()
				r.want(tagTwo)
				s.fights = append(s.fights, [2]ownSide{one, r.side()})
			}
		case tagPlaces:
			for range r.count(r.short(), mostOwnPlaces) {
				var p ownPlace
				r.want(tagPlace)
				for more := true; more && len(r.b) > 0; {
					switch r.b[0] {
					case tagPlaceKind:
						r.get()
						p.kind = r.get()
					case tagPlaceNumber:
						r.get()
						p.number = r.short()
					case tagPlacePos:
						r.get()
						p.pos = r.get()
					case tagPlaceCounts:
						r.get()
						p.counts = r.get()
					default:
						more = false
					}
				}
				s.places = append(s.places, p)
			}
		case tagGroups:
			for range r.count(r.get(), mostOwnGroups) {
				r.want(tagGroup)
				g := ownGroup{kind: r.get()}
				for range r.count(r.short(), mostCompetitors) {
					g.members = append(g.members, r.short())
				}
				s.groups = append(s.groups, g)
			}
		default:
			r.fail = true
		}
	}
	if r.fail || !s.sound() {
		return nil
	}
	return s
}

// sound tells if everything in a system that was kept is there, so that nothing else has to ask.
func (s *ownSystem) sound() bool {
	fight := func(n int32) bool { return n >= 1 && int(n) <= len(s.fights) }
	side := func(c ownSide) bool {
		switch c.kind {
		case fromPlace:
			return c.number >= 1 && int(c.number) <= s.max
		case fromMatch:
			return fight(c.number)
		case fromPool:
			return c.number >= 1 && int(c.number) <= len(s.pools)
		case fromPair:
			return c.number >= 1 && int(c.number) <= len(s.pairs)
		}
		return false
	}
	ok := s.min >= 1 && s.min <= s.max && s.max <= mostCompetitors && len(s.fights) > 0
	for _, f := range s.fights {
		ok = ok && side(f[0]) && side(f[1])
	}
	for _, p := range s.pools {
		ok = ok && len(p.members) > 0
		for _, n := range p.fights {
			ok = ok && fight(n)
		}
		for _, c := range p.members {
			ok = ok && side(c)
		}
	}
	for _, p := range s.pairs {
		ok = ok && fight(p.fights[0]) && fight(p.fights[1]) && fight(p.fights[2])
	}
	for _, p := range s.places {
		ok = ok && p.kind != fromPlace && side(ownSide{kind: p.kind, number: p.number})
	}
	return ok && !s.loops()
}
