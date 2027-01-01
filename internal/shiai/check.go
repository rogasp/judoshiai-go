// SPDX-License-Identifier: GPL-3.0-or-later
// Follows db-validate.c and db-table.c in JudoShiai, see NOTICE.

package shiai

import (
	"cmp"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Check is what Validate Database found. It changes nothing.
type Check struct {
	N     int         `json:"n"`
	Parts []CheckPart `json:"parts"`
}

// CheckPart is one of the things that are looked for. Those without a finding are left out.
type CheckPart struct {
	Title string    `json:"title"`
	Rows  []Finding `json:"rows"`
}

// Finding is one warning.
type Finding struct {
	Phrase
	Who []int32 `json:"who,omitempty"` // the athletes it is about
	Red bool    `json:"red,omitempty"`
}

// Phrase is a text to translate and what goes into it: texts, or phrases to translate too.
type Phrase struct {
	T string `json:"t"`
	A []any  `json:"a,omitempty"`
}

func (p Phrase) String() string {
	a := make([]any, len(p.A))
	for i, x := range p.A {
		a[i] = fmt.Sprint(x)
	}
	return fmt.Sprintf(p.T, a...)
}

// rawTable is one as it is in the file. Load makes the numbers good, and here the bad ones are what counts.
type rawTable struct {
	columns []string
	rows    [][]sql.NullString
}

type rawRow struct {
	t *rawTable
	v []sql.NullString
}

func (t *rawTable) all() (list []rawRow) {
	for _, r := range t.rows {
		list = append(list, rawRow{t, r})
	}
	return list
}

func (r rawRow) text(column string) string {
	if i := slices.Index(r.t.columns, column); i >= 0 {
		return r.v[i].String
	}
	return ""
}

func (r rawRow) number(column string) int64 {
	n, _ := strconv.ParseInt(r.text(column), 10, 64)
	return n
}

func (r rawRow) person() []int32 { return []int32{int32(r.number("index"))} } //nolint:gosec // only to open the window

// Check looks for mistakes in the competition.
func (c *Contest) Check() (Check, error) {
	c.mu.Lock()
	if err := c.fresh(); err != nil {
		c.mu.Unlock()
		return Check{}, err
	}
	people, categories, err := c.store.Raw()
	b := book{Data: c.data.copied(), rules: c.rules, draw: c.draw, faults: c.faults}
	c.mu.Unlock()
	if err != nil {
		return Check{}, Problem{"The file cannot be read", err.Error()}
	}
	return b.check(people, categories), nil // to compare all the names takes a while
}

// check is the same things in the same order as in JudoShiai. What it does wrong there is right here: deviation D-146.
func (b book) check(people, categories *rawTable) Check {
	c := Check{Parts: []CheckPart{}}
	part := func(title string, rows []Finding) {
		if len(rows) > 0 {
			c.N += len(rows)
			c.Parts = append(c.Parts, CheckPart{title, rows})
		}
	}
	all, kinds := people.all(), categories.all()
	there := func(r rawRow) bool { return r.number("deleted")&int64(Deleted) == 0 }
	in := slices.DeleteFunc(slices.Clone(all), func(r rawRow) bool { return !there(r) })
	if !b.faults { // a category that was removed is not missing anything
		kinds = slices.DeleteFunc(kinds, func(r rawRow) bool { return !there(r) })
	}

	part("Duplicate seedings:", twice(in, "category", "seeding", "Category %s: seeding %s defined %s times."))
	part("Duplicate club seedings:", twice(in, "club", "clubseeding", "Club %s: seeding %s defined %s times."))

	defined := map[string]bool{}
	for _, k := range b.Classes {
		defined[k.Name+k.WeightText] = true
	}
	var rows []Finding
	for _, k := range kinds {
		if name := k.text("category"); !defined[name] {
			rows = append(rows, Finding{Phrase: Phrase{"Category %s is not defined.", []any{name}}})
		}
	}
	part("Missing category definitions:", rows)

	rows = nil
	for _, k := range kinds {
		if wrong := mistyped(k.text("category")); wrong != "" && there(k) {
			row := Finding{Phrase: Phrase{"%s (%s): %s", []any{Phrase{T: wrong}, "category", allIn([]sql.NullString{{String: k.text("category"), Valid: true}})}}, Red: wrong == badLetters}
			if b.faults { // JudoShiai says that there is one, but not which
				row = Finding{}
			}
			rows = append(rows, row)
		}
	}
	part("Category typing errors:", rows)

	rows = nil
	for _, r := range in {
		for i, v := range r.v {
			if !v.Valid {
				break
			}
			if wrong := mistyped(v.String); wrong != "" {
				rows = append(rows, Finding{Phrase{"%s (%s): %s", []any{Phrase{T: wrong}, r.t.columns[i], allIn(r.v)}}, r.person(), wrong == badLetters})
				break
			}
		}
	}
	part("Typing errors:", rows)

	rows = nil
	type name struct{ last, first []rune }
	names := make([]name, len(in))
	for i, r := range in {
		names[i] = name{folded(r.text("last")), folded(r.text("first"))}
	}
	for i, r := range in {
		for j := i + 1; j < len(in); j++ {
			if !nearly(names[i].last, names[j].last) || !nearly(names[i].first, names[j].first) {
				continue
			}
			o := in[j]
			cat, cat2 := r.text("category"), o.text("category")
			rows = append(rows, Finding{
				Phrase: Phrase{"* %s: '%s' '%s'\n  %s: '%s' '%s'", []any{cat, r.text("last"), r.text("first"), cat2, o.text("last"), o.text("first")}},
				Who:    append(r.person(), o.person()...), Red: cat == cat2 && !strings.HasPrefix(cat, "?"),
			})
		}
	}
	part("Possible duplicate competitors:", rows)

	rows = nil
	var clubs []string
	for _, r := range in {
		if k := r.text("club"); !slices.Contains(clubs, k) {
			clubs = append(clubs, k)
		}
	}
	plain := make([][]rune, len(clubs))
	for i, k := range clubs {
		plain[i] = folded(k)
	}
	for i := range clubs {
		for j := i + 1; j < len(clubs); j++ {
			if nearly(plain[i], plain[j]) {
				rows = append(rows, Finding{Phrase: Phrase{"'%s' = '%s'?", []any{clubs[i], clubs[j]}}})
			}
		}
	}
	part("Possible duplicate club names:", rows)

	part("Competitor profile different for same Judo Association ID:", b.profiles(in))

	rows = nil
	weighed := in
	if b.faults {
		weighed = all // those who are removed too
	}
	weighed = slices.DeleteFunc(slices.Clone(weighed), func(r rawRow) bool { return !strange(r) })
	slices.SortStableFunc(weighed, func(x, y rawRow) int {
		return cmp.Or(cmp.Compare(x.text("last"), y.text("last")), cmp.Compare(x.text("first"), y.text("first")))
	})
	for _, r := range weighed {
		w := r.number("weight")
		rows = append(rows, Finding{Phrase: Phrase{"%s %s:  %s=%s  %s=%s  %s=%s kg", []any{r.text("last"), r.text("first"), Phrase{T: "Category"}, r.text("category"),
			Phrase{T: "Reg. Category"}, r.text("regcategory"), Phrase{T: "Weight"}, fmt.Sprintf("%d.%02d", w/1000, w%1000/10)}}, Who: r.person()})
	}
	part("Suspicious weights:", rows)

	negative := func(r rawRow, columns ...string) bool {
		return slices.ContainsFunc(columns, func(k string) bool { return r.number(k) < 0 })
	}
	rows = nil
	for _, r := range all {
		if negative(r, "belt", "birthyear", "weight", "seeding", "clubseeding") || r.number("index") >= 10000 || r.number("visible") != 1 {
			rows = append(rows, Finding{Phrase: Phrase{"%s, %s (%s).", []any{r.text("last"), r.text("first"), r.text("club")}}, Who: r.person()})
		}
	}
	part("Corrupted competitor data:", rows)

	rows = nil
	if !b.faults { // JudoShiai looks for them in the table of competitors, where there are none
		for _, k := range categories.all() {
			if negative(k, "tatami", "group", "system", "numcomp", "table", "wishsys", "pos1", "pos2", "pos3", "pos4", "pos5", "pos6", "pos7", "pos8") || k.number("index") < 10000 {
				rows = append(rows, Finding{Phrase: Phrase{"%s.", []any{k.text("category")}}})
			}
		}
	}
	part("Corrupted category data:", rows)

	n := c.N
	part("Suspicious draws that are not balanced:", b.uneven())
	if b.faults {
		c.N = n
	}
	return c
}

// twice is a seeding that more than one has, in the order of the database: by both.
func twice(in []rawRow, group, seeding, text string) (rows []Finding) {
	type key struct {
		name string
		n    int64
	}
	count := map[key][]int32{}
	var keys []key
	for _, r := range in {
		k := key{r.text(group), r.number(seeding)}
		if k.n > 0 {
			if count[k] == nil {
				keys = append(keys, k)
			}
			count[k] = append(count[k], r.person()...)
		}
	}
	slices.SortFunc(keys, func(a, b key) int { return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.n, b.n)) })
	for _, k := range keys {
		if who := count[k]; len(who) > 1 {
			rows = append(rows, Finding{Phrase: Phrase{text, []any{k.name, strconv.FormatInt(k.n, 10), strconv.Itoa(len(who))}}, Who: who})
		}
	}
	return rows
}

const (
	badLetters = "UTF-8 errors"
	badSpaces  = "Extra spaces"
)

func mistyped(s string) string {
	switch {
	case !utf8.ValidString(s):
		return badLetters
	case s != "" && (strings.Trim(s[:1], " \t") == "" || strings.Trim(s[len(s)-1:], " \t") == ""):
		return badSpaces
	}
	return ""
}

func allIn(all []sql.NullString) string {
	var s strings.Builder
	for _, v := range all {
		if !v.Valid {
			break
		}
		if !utf8.ValidString(v.String) {
			v.String = "!*!*!"
		}
		s.WriteString("'" + v.String + "' ")
	}
	return s.String()
}

func folded(s string) []rune { return []rune(strings.ToLower(s)) }

// nearly tells whether a few letters are all that differs.
func nearly(s, t []rune) bool {
	if len(s) == 0 || len(t) == 0 {
		return len(s) == len(t)
	}
	most := 2
	switch {
	case len(s) == len(t) && len(s) <= 3: // the names of countries
		return slices.Equal(s, t)
	case len(s)+len(t) <= 10:
		most = 1
	}
	if len(s)-len(t) > most || len(t)-len(s) > most {
		return false
	}
	line := make([]int, len(t)+1)
	for j := range line {
		line[j] = j
	}
	for i := range s {
		corner := line[0]
		line[0] = i + 1
		for j := range t {
			cost := corner
			if s[i] != t[j] {
				cost++
			}
			corner = line[j+1]
			line[j+1] = min(line[j+1]+1, line[j]+1, cost)
		}
	}
	return line[len(t)] <= most
}

func (b book) profiles(in []rawRow) (rows []Finding) {
	same := slices.DeleteFunc(slices.Clone(in), func(r rawRow) bool { return r.text("id") == "" })
	slices.SortStableFunc(same, func(x, y rawRow) int { return cmp.Compare(x.text("id"), y.text("id")) })
	last := len(same)
	if b.faults {
		last-- // the last one is never looked at
	}
	line := func(r rawRow) string {
		s := []string{}
		for _, k := range []string{"last", "first", "birthyear", "belt", "club", "country"} {
			s = append(s, r.text(k))
		}
		return strings.Join(s, "\t")
	}
	for i := 1; i < last; i++ {
		x, y := same[i-1], same[i]
		if x.text("id") == y.text("id") && line(x) != line(y) {
			rows = append(rows, Finding{Phrase: Phrase{"%s %s\n%s\n%s", []any{Phrase{T: "Id:"}, y.text("id"), line(x), line(y)}}, Who: append(x.person(), y.person()...)})
		}
	}
	return rows
}

// limitIn is the weight in the name of a category, in grams.
func limitIn(name string) (grams int64) {
	digit := func(i int) int64 {
		if i < len(name) && name[i] >= '0' && name[i] <= '9' {
			return int64(name[i] - '0')
		}
		return -1
	}
	for i := range len(name) {
		switch d := digit(i); {
		case d >= 0:
			grams = 10*grams + 1000*d
		case name[i] == '.' || name[i] == ',':
			if d := digit(i + 1); d >= 0 {
				grams += 100 * d
				grams += 10 * max(0, digit(i+2))
			}
			return grams
		default:
			grams = 0
		}
	}
	return grams
}

// strange tells whether a weight does not go with the category.
func strange(r rawRow) bool {
	w := r.number("weight")
	outside := func(name string) bool {
		most := limitIn(name)
		return !strings.Contains(name, "+") && w > most || w < most-10000
	}
	category, asked := r.text("category"), r.text("regcategory")
	switch {
	case w <= 0:
		return false
	case w < 10000 || w > 200000:
		return true
	case limitIn(category) > 0:
		return outside(category)
	}
	return limitIn(asked) > 0 && outside(asked)
}

// uneven are the draws where those of a club or a country are together.
func (b book) uneven() (rows []Finding) {
	for _, k := range b.Categories {
		if k.Count < 3 {
			continue
		}
		half := func(one, other []*Person, where, where2 Phrase) {
			rows = append(rows, b.halves(k.Name, one, other, where, where2)...)
		}
		switch {
		case k.pools() > 1 && inPools(k.System, k.Count) > 0:
			who := b.standing(k, b.fights).who
			pool, at, left := [4][]*Person{}, 1, int(k.Count)
			for i := range k.pools() {
				n := (left + k.pools() - i - 1) / (k.pools() - i) // the first ones have one more
				pool[i], at, left = who[at:at+n], at+n, left-n
			}
			in := func(s string) Phrase { return Phrase{"%s " + s, []any{Phrase{T: "in Pool"}}} }
			if k.pools() == 2 {
				half(pool[0], pool[1], in("A"), in("B"))
				break
			}
			half(pool[0], pool[3], in("A"), in("D"))
			half(pool[1], pool[2], in("B"), in("C"))
			half(slices.Concat(pool[0], pool[3]), slices.Concat(pool[1], pool[2]), in("A-D"), in("B-C"))
		case k.System >= knockout && k.pools() == 0 && k.tree() != nil:
			size := 8 << (k.System - knockout)
			who := make([]*Person, size)
			for _, f := range b.fights {
				if f.category != k.Index || f.deleted&Deleted != 0 || f.number < 1 || int(f.number) > size/2 {
					continue
				}
				for side, i := range []int32{f.blue, f.white} {
					if i >= realPerson {
						who[2*(f.number-1)+int32(side)] = b.athlete(i) //nolint:gosec // 0 or 1
					}
				}
			}
			for n := 2; 2*n <= size; n *= 2 {
				for at := 0; at < size; at += 2 * n {
					where := Phrase{"in group %s of %s versus %s competitor groupings", []any{strconv.Itoa(at/2/n + 1), strconv.Itoa(n), strconv.Itoa(n)}}
					half(who[at:at+n], who[at+n:at+2*n], where, where)
				}
			}
		}
	}
	return rows
}

func (b book) halves(category string, one, other []*Person, where, where2 Phrase) (rows []Finding) {
	for _, by := range []struct {
		name string
		of   func(*Person) string
	}{{"club", func(p *Person) string { return p.Club }}, {"country", func(p *Person) string { return p.Country }}} {
		count := func(list []*Person) (names []string, n map[string][]int32) {
			n = map[string][]int32{}
			for _, p := range list {
				if p == nil || by.of(p) == "" && !b.faults { // no country is not a country they all come from
					continue
				}
				s := by.of(p)
				if n[s] == nil {
					names = append(names, s)
				}
				n[s] = append(n[s], p.Index)
			}
			return
		}
		x, nx := count(one)
		y, ny := count(other)
		say := func(names []string, n, m map[string][]int32, where Phrase) {
			for _, s := range names {
				if len(n[s])-len(m[s]) >= 2 {
					rows = append(rows, Finding{Phrase: Phrase{"Too many competitors from %s (%s) %s in category %s", []any{Phrase{T: by.name}, s, where, category}}, Who: n[s]})
				}
			}
		}
		say(x, nx, ny, where)
		say(y, ny, nx, where2)
	}
	return rows
}
