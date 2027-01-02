// SPDX-License-Identifier: GPL-3.0-or-later
// Follows import.c, another-shiai.c, db-competitors.c and menuacts.c in JudoShiai, see NOTICE.

package shiai

import (
	"bytes"
	"cmp"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// What can be read in.
const (
	KindShiai = "shiai"
	KindText  = "text"
	KindJSON  = "json"
)

var importEndings = map[string][]string{KindShiai: {ending}, KindText: {".csv", ".txt", ".tsv"}, KindJSON: {".json"}}

var errUnread = "The file cannot be opened"

// ImportFiles are those on this computer that can be read in, the latest first. The competition that is open is not one.
func (h *Host) ImportFiles(kind string) ([]Found, error) {
	all, err := h.found(importEndings[kind]...)
	if err != nil {
		return nil, err
	}
	now := ""
	if c := h.Contest(); c != nil {
		now = c.File
	}
	return slices.DeleteFunc(all, func(f Found) bool {
		return f.Name == now || strings.HasSuffix(strings.ToLower(f.Name), ".several.json")
	}), nil
}

// ImportFile gives one of ImportFiles.
func (h *Host) ImportFile(kind, name string) ([]byte, error) {
	all, err := h.ImportFiles(kind)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(all, func(f Found) bool { return f.Name == name }) {
		return nil, Problem{"No such file", name}
	}
	path := filepath.Join(h.dir, name)
	if kind == KindShiai { // through the database: someone may be writing to it
		f, err := connect(path)
		if err != nil {
			return nil, Problem{errUnread, name}
		}
		b, err := f.Copy()
		if f.Close() != nil || err != nil {
			return nil, Problem{errUnread, name}
		}
		return b, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, Problem{errUnread, name}
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, Biggest+1))
	if err != nil || len(b) > Biggest {
		return nil, Problem{errUnread, name}
	}
	return b, nil
}

// Other reads another competition. It is done in a copy that is gone afterwards, so that the file itself is never changed
// and one that was sent in is not kept. (deviation D-166)
func (h *Host) Other(name string, b []byte) (*Data, error) {
	if h.Room > 0 && int64(len(b)) > h.Left()/2 {
		return nil, Problem{"Not saved", "the trial is full"}
	}
	f, err := os.CreateTemp(h.dir, ".in-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if closed := f.Close(); err != nil || closed != nil {
		return nil, Problem{errUnread, name}
	}
	s, err := OpenFile(f.Name())
	if err != nil {
		return nil, Problem{errUnread, name}
	}
	d, err := s.Load()
	if closed := s.Close(); err != nil || closed != nil {
		return nil, Problem{errUnread, name}
	}
	d.People = slices.DeleteFunc(d.People, func(p Person) bool { return !here(p) || p.Visible == 0 })
	for i := range d.People {
		d.People[i].tidy()
	}
	for i := range d.Categories {
		d.Categories[i].Name = clean(d.Categories[i].Name, 100)
	}
	return d, nil
}

// BeforeImport makes a copy of the competition that is open, before much is read into it.
func (h *Host) BeforeImport() error {
	c := h.Contest()
	if c == nil {
		return Problem{"No competition is open", ""}
	}
	if h.Room > 0 { // a trial keeps nothing
		return nil
	}
	b, err := c.snapshot()
	if err != nil {
		return Problem{"Not saved", err.Error()}
	}
	f, err := os.CreateTemp(h.dir, ".in-*")
	if err != nil {
		return Problem{"Not saved", err.Error()}
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if closed := f.Close(); err == nil {
		err = closed
	}
	if err == nil { // not among those that are made when it is opened, or those would soon be gone
		err = h.backup(strings.TrimSuffix(c.File, filepath.Ext(c.File)) + " import" + ending)(f.Name())
	}
	if err != nil {
		return Problem{"Not saved", err.Error()}
	}
	return nil
}

// tidy makes what comes from outside fit, as Edit does. (deviation D-39)
func (p *Person) tidy() {
	for _, s := range []*string{&p.Last, &p.First, &p.Club, &p.Country, &p.RegCategory, &p.Category, &p.ID, &p.CoachID} {
		*s = clean(*s, 100)
	}
	p.Comment = clean(p.Comment, 604)
	p.Belt = min(max(p.Belt, 0), 63)
	p.Weight = min(max(p.Weight, 0), 999999)
	p.BirthYear = min(max(p.BirthYear, 0), 9999)
	p.Seeding, p.ClubSeeding = max(p.Seeding, 0), max(p.ClubSeeding, 0)
}

// numbers gives one free number after the other.
func (c *Contest) numbers() func() (int32, error) {
	used := map[int32]bool{}
	for _, o := range c.data.People {
		used[o.Index] = true
	}
	i := int32(firstPerson)
	return func() (int32, error) {
		for used[i] {
			i++
		}
		if i > lastPerson {
			return 0, Problem{"No room for more competitors", ""}
		}
		used[i] = true
		return i, nil
	}
}

// key is what makes two athletes the same. In one of the two ways the registered category counts too.
type key struct{ last, first, club, reg string }

func (c *Contest) known(reg bool) map[key]bool {
	all := map[key]bool{}
	for _, p := range c.data.People {
		if here(p) && p.Visible != 0 {
			all[keyOf(p, reg)] = true
		}
	}
	return all
}

func keyOf(p Person, reg bool) key {
	k := key{p.Last, p.First, p.Club, ""}
	if reg {
		k.reg = p.RegCategory
	}
	return k
}

// Row is one athlete in a file, and what becomes of it.
type Row struct {
	Last     string `json:"last"`
	First    string `json:"first"`
	Club     string `json:"club"`
	Year     int32  `json:"year"`
	Reg      string `json:"reg"`
	Weight   int32  `json:"weight"`
	Category string `json:"category"`
	Is       string `json:"is"` // new, there or like: the same name in another club
	Skip     bool   `json:"skip"`
}

func rowOf(p Person, is string, skip bool) Row {
	return Row{p.Last, p.First, p.Club, p.BirthYear, p.RegCategory, p.Weight, p.Category, is, skip}
}

// alike knows those whose name is there already, in any club. (deviation D-175)
func (c *Contest) alike() func(Person) bool {
	name := func(p Person) string { return strings.ToLower(strings.Join(strings.Fields(p.Last+" | "+p.First), " ")) }
	all := map[string]bool{}
	for _, p := range c.data.People {
		if here(p) && p.Visible != 0 {
			all[name(p)] = true
		}
	}
	return func(p Person) bool { return all[name(p)] }
}

// Added is what came of reading in athletes.
type Added struct {
	N        int   `json:"n"`      // added
	There    int   `json:"there"`  // were there already
	Errors   int   `json:"errors"` // of a text file, those who were there counted too, as in JudoShiai
	Nameless bool  `json:"nameless"`
	People   []Row `json:"people"`
}

// AddAll is how to add everybody from another competition.
type AddAll struct {
	Weights bool `json:"weights"` // with their weights
	Only    bool `json:"only"`    // only those who are weighed
	Clean   bool `json:"clean"`   // not those who are there already, and with a new registered category
	Look    bool `json:"look"`    // tell what would happen, and change nothing (deviation D-175)
}

// AddAll adds everybody from another competition. They have no category yet.
func (c *Contest) AddAll(name string, d *Data, how AddAll) (*Added, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	out, next, there, alike := &Added{People: []Row{}}, c.numbers(), c.known(false), c.alike()
	var add []Person
	for _, p := range d.People {
		if how.Only && p.Weight <= 0 {
			continue
		}
		p.Category = Unplaced
		is, k := "new", keyOf(p, false)
		if there[k] {
			is = "there"
		} else if alike(p) {
			is = "like"
		}
		if how.Clean {
			if there[k] {
				out.There++
				if how.Look {
					out.People = append(out.People, rowOf(p, is, true))
				}
				continue
			}
			there[k] = true
			age := int32(0)
			if p.BirthYear != 0 {
				age = c.year() - p.BirthYear
			}
			// The weight counts here also when it is not taken along.
			if to := c.rules.correct(age, p.Weight, p.gender(), p.RegCategory, true); to != "" {
				p.RegCategory = to
			}
		}
		if !how.Weights {
			p.Weight = 0
		}
		var err error
		if p.Index, err = next(); err != nil {
			return nil, err
		}
		add, out.People = append(add, p), append(out.People, rowOf(p, is, false))
	}
	out.N = len(add)
	if how.Look {
		return out, nil
	}
	return out, c.take(add, name)
}

// take saves those who were read in.
func (c *Contest) take(add []Person, from string) error {
	if len(add) == 0 {
		return nil
	}
	if err := c.save(Change{Add: add}); err != nil {
		return err
	}
	c.copy()
	c.log(logInfo, 0, "Competitors added|"+from+" ("+strconv.Itoa(len(add))+")")
	return nil
}

// Weights is what came of Update Weights.
type Weights struct {
	N      int          `json:"n"`
	Done   []Weighed    `json:"done"`
	Differ []Difference `json:"differ"`
}

// Weighed is one who got a weight.
type Weighed struct {
	Name   string `json:"name"`
	Weight int32  `json:"weight"`
}

// Difference is a weight that is not the same in the two competitions. It is left as it is. (deviation D-167)
type Difference struct {
	Name  string `json:"name"`
	Club  string `json:"club"`
	Here  int32  `json:"here"`
	There int32  `json:"there"`
	As    string `json:"as"` // the name in the other one, when it was found by ID and is not the same
}

// UpdateWeights gives those who have no weight the one they have in another competition.
func (c *Contest) UpdateWeights(name string, d *Data) (*Weights, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	out := &Weights{Done: []Weighed{}, Differ: []Difference{}}
	mine := slices.DeleteFunc(slices.Clone(c.data.People), func(p Person) bool { return !here(p) || p.Visible == 0 })
	changed := map[int32]bool{}
	for _, o := range d.People {
		if o.Weight <= 0 {
			continue
		}
		i := slices.IndexFunc(mine, func(p Person) bool { // the ID alone is enough
			return p.ID != "" && p.ID == o.ID || keyOf(p, true) == keyOf(o, true)
		})
		if i < 0 {
			continue
		}
		switch p := &mine[i]; {
		case p.Weight == 0:
			p.Weight, changed[p.Index] = o.Weight, true
			out.N++
			out.Done = append(out.Done, Weighed{p.name(), o.Weight})
		case p.Weight != o.Weight:
			x := Difference{Name: p.name(), Club: p.Club, Here: p.Weight, There: o.Weight}
			if o.name() != p.name() {
				x.As = o.name()
			}
			out.Differ = append(out.Differ, x)
		}
	}
	n := Change{}
	for _, p := range mine {
		if changed[p.Index] {
			n.Update = append(n.Update, p)
		}
	}
	if len(n.Update) == 0 {
		return out, nil
	}
	if err := c.save(n); err != nil {
		return nil, err
	}
	c.copy()
	c.log(logInfo, 0, "Weights updated|"+name+" ("+strconv.Itoa(out.N)+")")
	return out, nil
}

// Inside is what there is to choose from in another competition.
type Inside struct {
	Categories []InsideCategory `json:"cats"`
	People     []InsidePerson   `json:"people"`
}

// InsideCategory is one of its categories.
type InsideCategory struct {
	Name string `json:"name"`
	Mat  int32  `json:"mat"`
}

// InsidePerson is one of its athletes.
type InsidePerson struct {
	Row
	Index   int32  `json:"i"`
	Country string `json:"country"`
	Grade   string `json:"grade"`
	ID      string `json:"id"`
}

// Inside shows another competition.
func (c *Contest) Inside(d *Data) Inside {
	c.mu.Lock()
	defer c.mu.Unlock()
	out, grades, named := Inside{[]InsideCategory{}, []InsidePerson{}}, gradesOf(d), map[string]bool{}
	cat := func(name string, mat int32) {
		if !named[name] {
			named[name] = true
			out.Categories = append(out.Categories, InsideCategory{name, mat})
		}
	}
	for _, k := range d.Categories {
		cat(k.Name, k.Mat)
	}
	for _, p := range d.People {
		cat(p.Category, 0)
		r := InsidePerson{Row: rowOf(p, "", false), Index: p.Index, Country: p.Country, ID: p.ID}
		if p.Belt > 0 && int(p.Belt) < len(grades) {
			r.Grade = grades[p.Belt]
		}
		out.People = append(out.People, r)
	}
	slices.SortStableFunc(out.Categories, func(a, b InsideCategory) int { return c.rules.compare(a.Name, b.Name) })
	return out
}

// CopyPerson takes one athlete from another competition, with the weight but without the category.
func (c *Contest) CopyPerson(name string, d *Data, index int32) (int32, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, err
	}
	i := slices.IndexFunc(d.People, func(p Person) bool { return p.Index == index })
	if i < 0 {
		return 0, Problem{"The competitor is no longer there", ""}
	}
	p := d.People[i]
	if c.known(true)[keyOf(p, true)] {
		return 0, Problem{"Competitor already exists!", p.name()}
	}
	var err error
	if p.Index, err = c.free(); err != nil {
		return 0, err
	}
	p.Category = Unplaced
	if err := c.save(Change{Add: []Person{p}}); err != nil {
		return 0, err
	}
	c.copy()
	c.log(logInfo, 0, "Competitor copied|"+name+": "+p.name())
	return p.Index, nil
}

// Copied is a category that was copied.
type Copied struct {
	Name    string `json:"name"`
	Mat     int32  `json:"mat"`
	People  int    `json:"people"`
	Matches int    `json:"matches"`
	Fought  int    `json:"fought"`
}

// Has tells whether there is a category with that name.
func (c *Contest) Has(category string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.category(category) != nil
}

// CopyCategory takes a whole category from another competition: its athletes, draw, matches and results.
func (c *Contest) CopyCategory(name string, d *Data, which string) (*Copied, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	if c.category(which) != nil {
		return nil, Problem{"Category already exists!", which}
	}
	from := Category{Name: which}
	if i := slices.IndexFunc(d.Categories, func(k Category) bool { return k.Name == which }); i >= 0 {
		from = d.Categories[i]
	} else if !slices.ContainsFunc(d.People, func(p Person) bool { return p.Category == which }) {
		return nil, Problem{"No such category", which}
	}
	if from.Deleted&TeamEvent != 0 && !c.faults {
		return nil, Problem{"A category with teams cannot be copied", which} // deviation D-192
	}
	people := slices.DeleteFunc(slices.Clone(d.People), func(p Person) bool { return p.Category != which })
	slices.SortStableFunc(people, func(a, b Person) int { return cmp.Or(cmp.Compare(a.Last, b.Last), cmp.Compare(a.First, b.First)) })
	next, now := c.numbers(), map[int32]int32{}
	for i := range people {
		n, err := next()
		if err != nil {
			return nil, err
		}
		now[people[i].Index], people[i].Index = n, n
	}
	to := from
	to.Index = firstCategory // what save will give it
	for _, k := range c.data.Categories {
		to.Index = max(to.Index, k.Index)
	}
	to.Index++
	out := &Copied{Name: which, Mat: to.Mat, People: len(people)}
	k := c.desk()
	for _, f := range d.fights {
		if from.Index == 0 || f.category != from.Index || f.deleted&Deleted != 0 {
			continue
		}
		f.category = to.Index
		for _, who := range []*int32{&f.blue, &f.white} {
			if *who >= firstPerson {
				n, ok := now[*who]
				if !ok {
					return nil, Problem{"The draw has someone who is not in the category", which}
				}
				*who = n
			}
		}
		// deviation D-172: where a match was moved to is of another hall, and what is called there is not called here
		f.mat, f.order = 0, 0
		if f.comment == isNext || f.comment == isPreparing {
			f.comment = 0
		}
		out.Matches++
		if f.fought() {
			out.Fought++
		}
		k.fights = append(k.fights, f)
	}
	if err := c.finish(k, Change{Add: people, AddCat: []Category{to}}); err != nil {
		return nil, err
	}
	c.copy()
	c.log(logInfo, 0, "Category copied|"+name+": "+which)
	if err := c.follow(which); err != nil {
		return nil, err
	}
	return out, c.reorder()
}

/* a text file */

// The fields of a text file, in the order of the window.
const (
	textLast = iota
	textFirst
	textBirth
	textBelt
	textClub
	textCountry
	textCategory
	textWeight
	textID
	textCoach
	textSeeding
	textClubSeeding
	textSex
	textComment1
	textComment2
	textComment3
	textFields
)

const mostColumns = 20

// TextFile is how to read a text file. It is remembered until the next time.
type TextFile struct {
	Columns   [textFields]int `json:"columns"` // from 1, 0 for none
	Girl      string          `json:"girl"`
	Separator string          `json:"separator"` // the first character counts, \t for a tab
	Quote     string          `json:"quote"`
	Header    bool            `json:"header"`
	UTF8      bool            `json:"utf8"`
}

// StartText is what the window has the first time.
func StartText() TextFile { return TextFile{Separator: ",", Quote: `"`, UTF8: true} }

// Check makes sure that it can be kept.
func (t *TextFile) Check() error {
	for _, n := range t.Columns {
		if n < 0 || n > mostColumns {
			return Problem{"Not a value that can be used", strconv.Itoa(n)}
		}
	}
	t.Girl, t.Separator, t.Quote = cut(t.Girl, 19), cut(t.Separator, 7), cut(t.Quote, 7)
	return nil
}

func cut(s string, size int) string {
	if r := []rune(s); len(r) > size {
		return string(r[:size])
	}
	return s
}

// lines gives the lines of the file, as the letters of this program.
func (t TextFile) lines(b []byte) (all []string) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // deviation D-170
	for len(b) > 0 {
		line := b
		if i := bytes.IndexByte(b, '\n'); i >= 0 {
			line = b[:i+1]
		}
		b = b[len(line):]
		if len(line) < 2 {
			continue
		}
		s := string(line)
		if !t.UTF8 { // ISO-8859-1
			r := make([]rune, len(line))
			for i, c := range line {
				r[i] = rune(c)
			}
			s = string(r)
		}
		for range 2 {
			if n := len(s); n > 0 && (s[n-1] == '\r' || s[n-1] == '\n') {
				s = s[:n-1]
			}
		}
		all = append(all, s)
	}
	return all
}

// split gives the fields of a line. What is after a closing quote is not read, as in JudoShiai.
func (t TextFile) split(line string) (all []string) {
	sep, _ := utf8.DecodeRuneInString(t.Separator)
	if t.Separator == `\t` {
		sep = '\t'
	}
	quote := rune(-1)
	if t.Quote != "" {
		quote, _ = utf8.DecodeRuneInString(t.Quote)
	}
	var now strings.Builder
	in, closed := false, false
	for _, r := range line {
		switch {
		case r == quote:
			if in {
				closed = true
			} else {
				now.Reset()
				closed = false
			}
			in = !in
		case r == sep && !in:
			all = append(all, now.String())
			if len(all) == mostColumns+1 {
				return all
			}
			now.Reset()
			closed = false
		case !closed:
			now.WriteRune(r)
		}
	}
	return append(all, now.String())
}

// TextLook is the beginning of a text file.
type TextLook struct {
	First  string   `json:"first"`  // the first line
	Values []string `json:"values"` // the fields of the first line that is read
}

// IsUTF8 tells how the letters of a text file are written.
func IsUTF8(b []byte) bool { return utf8.Valid(b) }

// Look shows the beginning of a text file.
func (t TextFile) Look(b []byte) TextLook {
	out, all := TextLook{Values: []string{}}, t.lines(b[:min(len(b), 1<<16)])
	if len(all) == 0 {
		return out
	}
	out.First = clean(strings.ReplaceAll(all[0], "\t", " "), 2000)
	if t.Header {
		all = all[1:]
	}
	if t.Separator == "" || len(all) == 0 {
		return out
	}
	for _, s := range t.split(all[0]) {
		out.Values = append(out.Values, clean(s, 100))
	}
	return out
}

func (t TextFile) person(row []string, grades []string) (p Person, ok bool) {
	get := func(field int) (string, bool) {
		n := t.Columns[field]
		if n <= 0 || n > len(row) {
			return "", false
		}
		return row[n-1], true
	}
	value := func(field int) string { s, _ := get(field); return s }
	last, a := get(textLast)
	first, b := get(textFirst)
	if !a || !b {
		return p, false
	}
	p = Person{Visible: 1, Category: Unplaced, Last: strings.ToUpper(last), First: first, Club: value(textClub), Country: value(textCountry),
		ID: value(textID), CoachID: value(textCoach), RegCategory: value(textCategory), BirthYear: number(strings.TrimSpace(value(textBirth))),
		Belt: gradeOf(value(textBelt), grades), Weight: lettersAndGrams(value(textWeight)),
		Seeding: number(strings.TrimSpace(value(textSeeding))), ClubSeeding: number(strings.TrimSpace(value(textClubSeeding)))}
	if s, ok := get(textSex); ok {
		// deviation D-169: with an empty text for girls everybody is a girl in JudoShiai
		if t.Girl != "" && strings.Contains(s, t.Girl) {
			p.Deleted |= Female
		} else {
			p.Deleted |= Male
		}
	}
	comments := [3]string{value(textComment1), value(textComment2), value(textComment3)}
	for i := range comments {
		comments[i] = clean(strings.ReplaceAll(comments[i], "#~", ""), 200)
	}
	if comments != [3]string{} {
		p.Comment = strings.Join(comments[:], "#~")
	}
	p.tidy()
	return p, true
}

// gradeOf finds a grade as it is written, or else by its first letter and its number: "2 KYU" is "2.kyu".
func gradeOf(s string, grades []string) int32 {
	for i, g := range grades {
		if g != "" && strings.EqualFold(g, s) {
			return int32(i) //nolint:gosec // a few
		}
	}
	about := func(s string) (letter byte, n int) {
		for i := range len(s) {
			switch b := s[i]; {
			case b >= '0' && b <= '9':
				n = min(10*n+int(b-'0'), math.MaxInt32)
			case letter == 0 && b >= 'a' && b <= 'z':
				letter = b
			case letter == 0 && b >= 'A' && b <= 'Z':
				letter = b + 'a' - 'A'
			}
		}
		return
	}
	letter, n := about(s)
	for i, g := range grades {
		if g == "" {
			continue
		}
		if l, m := about(g); l == letter && m == n {
			return int32(i) //nolint:gosec // a few
		}
	}
	return 0
}

// lettersAndGrams reads a weight that may have letters in it, such as "74 kg".
func lettersAndGrams(s string) int32 {
	return Grams(strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '.' || r == ',' {
			return r
		}
		return -1
	}, s))
}

// AddText adds the athletes of a text file.
func (c *Contest) AddText(name string, b []byte, t TextFile, look bool) (*Added, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	out, next, there, alike, grades := &Added{People: []Row{}}, c.numbers(), c.known(true), c.alike(), c.grades()
	if t.Separator == "" {
		out.Nameless = true
		return out, nil
	}
	all := t.lines(b)
	if t.Header && len(all) > 0 {
		all = all[1:]
	}
	var add []Person
	out.Nameless = len(all) > 0
	for _, line := range all {
		p, ok := t.person(t.split(line), grades)
		if !ok {
			out.Errors++
			continue
		}
		out.Nameless = false
		if p.RegCategory == "" {
			p.RegCategory = c.rules.correct(c.year()-p.BirthYear, p.Weight, p.gender(), "", true)
		}
		k := keyOf(p, true)
		if there[k] {
			out.Errors++
			out.There++
			if look {
				out.People = append(out.People, rowOf(p, "there", true))
			} else {
				c.log(logInfo, 0, "Competitor exists|"+p.Last+" "+p.First+", "+p.Country+" "+p.Club)
			}
			continue
		}
		there[k] = true
		var err error
		if p.Index, err = next(); err != nil {
			return nil, err
		}
		is := "new"
		if alike(p) {
			is = "like"
		}
		add, out.People = append(add, p), append(out.People, rowOf(p, is, false))
	}
	out.N = len(add)
	if look {
		return out, nil
	}
	return out, c.take(add, name)
}
