// SPDX-License-Identifier: GPL-3.0-or-later
// Follows competitors.c, categories.c and popup-menu.c in JudoShiai, see NOTICE.

package shiai

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"judoshiaigo/internal/wire"
)

// Contest is the competition that is open. The rules live here: the screens only say what is to be
// changed, so that several can work at the same time.
type Contest struct {
	*contest
	by Source // on whose behalf it is changed
}

// contest is what everyone who changes it shares.
type contest struct {
	File string // its name, for the title

	mu      sync.Mutex
	store   Store
	data    *Data
	rules   rules
	draw    int
	now     func() time.Time
	changed func()                               // somebody should look again
	log     func(class int, mat int32, s string) // for the log page
	extra   func() Extras                        // what is turned on. Ask before taking the lock.
	tell    func(wire.Message)                   // to the clocks and boards. Never waits.
	dice    func(n int) int                      // 0 to n-1, for the draw

	last   map[string]int64 // when an athlete last had a match, by name. Not in the file, as in JudoShiai.
	order  map[int32][]next // of the matches on a mat
	won    map[int32]won    // the last match on a mat
	calls  map[int32]call   // what the clocks were told
	named  map[int32]wire.Name
	told   []Told                // the last ones
	faults bool                  // deviations D-58 and D-63: on only where it is compared with JudoShiai
	drafts map[int64]*draft      // draws by hand that are not saved yet
	prints map[int32]bool        // categories whose sheets are printed, until something in them changes. Not in the file, as in JudoShiai.
	copy   func()                // a backup is wanted. Never waits.
	note   func(Source, []Entry) // for the log of everything, nil when that is off (deviation D-149)
	wide   func() bool           // whether note is wanted
	forget func([]int32) error   // athletes who are deleted for good
	writes atomic.Int64          // goes up each time the file is another
	still  atomic.Bool           // the preference Automatic Match Delay is off

	writing atomic.Pointer[writing] // never nil
}

// Problem is something the user has to do something about. About says who or what.
type Problem struct{ Text, About string }

func (p Problem) Error() string { return p.Text + "|" + p.About }

func open(name string, s Store, draw int, changed func(), log func(int, int32, string)) (*Contest, error) {
	c := &Contest{contest: &contest{File: name, store: s, draw: draw, now: time.Now, changed: changed, log: log, extra: func() Extras { return Extras{} },
		tell: func(wire.Message) {}, dice: rand.IntN, last: map[string]int64{}, won: map[int32]won{}, prints: map[int32]bool{}, calls: map[int32]call{}, named: map[int32]wire.Name{},
		copy: func() {}, note: func(Source, []Entry) {}, forget: func([]int32) error { return nil }, wide: func() bool { return false }}}
	c.writing.Store(&writing{})
	if err := c.load(); err != nil {
		return nil, err
	}
	// Someone in a category that is not there: JudoShiai makes it.
	if err := c.save(Change{}); err != nil {
		return nil, err
	}
	return c, nil
}

// start works out the order on the mats. After what the host sets.
func (c *Contest) start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reorder()
}

// Still sets the preference Automatic Match Delay. It counts from the next change, as in JudoShiai.
func (c *Contest) Still(off bool) { c.still.Store(off) }

func (c *Contest) load() error {
	d, err := c.store.Load()
	if err != nil {
		return err
	}
	c.data, c.rules = d, newRules(d.Classes)
	return nil
}

// fresh reads again if another program has written to the file. Call with the lock held. (deviation D-37)
func (c *Contest) fresh() error {
	other, err := c.store.Changed()
	if err != nil || !other {
		return err
	}
	c.log(logWarning, 0, "The file was changed by another program and has been read again")
	defer c.changed()
	old, was := c.data, c.book()
	if err := c.load(); err != nil {
		return err
	}
	c.writes.Add(1)
	if c.wide() {
		c.note(Source{App: appOther}, differences(old, c.data, was, c.book(), nil))
	}
	return c.reorder()
}

// reorder works out the order on every mat, as after opening.
func (c *Contest) reorder() error {
	k := c.desk()
	k.refresh()
	return c.finish(k, Change{})
}

// follow works out the order after something about an athlete or a category that is drawn.
func (c *Contest) follow(category string) error {
	r := c.category(category)
	if r == nil || r.System == 0 {
		return nil
	}
	k := c.desk()
	k.update(r.Index, 0)
	return c.finish(k, Change{})
}

// Look looks for changes by other programs.
func (c *Contest) Look() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fresh()
}

func (c *Contest) close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.store.Close()
}

func (c *Contest) person(index int32) *Person {
	for i := range c.data.People {
		if p := &c.data.People[i]; p.Index == index && p.Deleted&Deleted == 0 && p.Visible != 0 {
			return p
		}
	}
	return nil
}

func (c *Contest) category(name string) *Category {
	for i := range c.data.Categories {
		if c.data.Categories[i].Name == name {
			return &c.data.Categories[i]
		}
	}
	return nil
}

// save writes the change, together with the categories it brings, and only then shows it.
func (c *Contest) save(n Change) error { return c.saveFrom(n, c.data.fights) }

// saveFrom is save when the matches have been changed already, from what they were.
func (c *Contest) saveFrom(n Change, fights []fight) (err error) {
	if c.wide() {
		old := c.data.copied()
		old.fights = slices.Clone(fights)
		was := book{Data: old, rules: c.rules, draw: c.draw, faults: c.faults}
		defer func() {
			if err == nil {
				c.note(c.by, differences(old, c.data, was, c.book(), n.Undrawn))
			}
		}()
	}
	if len(n.Erase) > 0 { // runs before the line that says they are gone is written
		defer func() {
			if err == nil {
				err = c.forget(n.Erase)
			}
		}()
	}
	names := map[string]bool{Unplaced: true}
	next := int32(firstCategory)
	for _, k := range c.data.Categories {
		names[k.Name] = true
		next = max(next, k.Index)
	}
	for i := range n.AddCat {
		next++
		n.AddCat[i].Index, n.AddCat[i].Color = next, "rgb(255,255,255)"
		names[n.AddCat[i].Name] = true
	}
	for _, k := range n.UpdateCat {
		names[k.Name] = true
	}
	need := func(p Person) {
		if here(p) && p.Visible != 0 && p.Category != "" && !names[p.Category] {
			names[p.Category] = true
			next++
			n.AddCat = append(n.AddCat, Category{Index: next, Name: p.Category, Color: "rgb(255,255,255)"})
		}
	}
	after := map[int32]Person{}
	for _, p := range n.Update {
		after[p.Index] = p
	}
	for _, p := range c.data.People {
		if q, ok := after[p.Index]; ok {
			p = q
		}
		if !slices.Contains(n.Erase, p.Index) {
			need(p)
		}
	}
	for _, p := range n.Add {
		need(p)
	}
	if next > lastCategory {
		return Problem{"No room for more categories", ""}
	}
	if len(n.Add)+len(n.Update)+len(n.Erase)+len(n.AddCat)+len(n.UpdateCat)+len(n.DropCat)+len(n.Info)+len(n.Classes)+len(n.Moves)+len(n.Undrawn)+len(n.Gone)+len(n.Fights)+len(n.Systems) == 0 {
		return nil
	}
	if err := c.store.Save(n); err != nil {
		c.log(logError, 0, "Not saved: "+err.Error())
		return Problem{"Not saved", err.Error()}
	}
	c.writes.Add(1)
	d := c.data
	for _, p := range n.Update {
		if i := slices.IndexFunc(d.People, func(o Person) bool { return o.Index == p.Index }); i >= 0 {
			d.People[i] = p
		}
	}
	d.People = append(d.People, n.Add...)
	d.People = slices.DeleteFunc(d.People, func(p Person) bool { return slices.Contains(n.Erase, p.Index) })
	for _, i := range n.Erase {
		delete(d.moves, i)
	}
	for _, m := range n.Moves {
		d.moves[m.index] = append(d.moves[m.index], m)
	}
	for _, k := range n.UpdateCat {
		if i := slices.IndexFunc(d.Categories, func(o Category) bool { return o.Index == k.Index }); i >= 0 {
			d.Categories[i] = k
		}
	}
	d.Categories = append(d.Categories, n.AddCat...)
	d.Categories = slices.DeleteFunc(d.Categories, func(k Category) bool { return slices.Contains(n.DropCat, k.Index) })
	for _, f := range n.Fights {
		delete(c.prints, f.category&0xffff)
	}
	for _, i := range slices.Concat(n.DropCat, n.Undrawn) {
		delete(c.prints, i)
	}
	d.fights = slices.DeleteFunc(d.fights, func(f fight) bool { return slices.Contains(n.DropCat, f.category&0xffff) })
	for k, v := range n.Info {
		d.Info[k] = v
	}
	if len(n.Classes) > 0 || len(n.Systems) > 0 { // they are read as numbers and texts of the file, not of ours
		return c.load()
	}
	c.changed()
	return nil
}

/* what is drawn */

type status struct{ exists, real, fought, left bool }

// statuses of every category that has matches.
func (c *Contest) statuses() map[int32]status {
	all := map[int32]status{}
	outs := map[int32]bool{}
	for _, p := range c.data.People {
		outs[p.Index] = p.Deleted&HansokuMake != 0
	}
	for _, f := range c.data.fights {
		if f.deleted&Deleted != 0 || f.sub() != 0 { // with teams it is their matches that count
			continue
		}
		s := all[f.category&0xffff]
		s.exists = true
		if f.blue >= realPerson && f.white >= realPerson {
			s.real = true
			if f.bluePoints != 0 || f.whitePoints != 0 {
				s.fought = true
			} else if !outs[f.blue] && !outs[f.white] {
				s.left = true
			}
		}
		all[f.category&0xffff] = s
	}
	return all
}

func (c *Contest) inMatch(index int32) bool {
	return slices.ContainsFunc(c.data.fights, func(f fight) bool {
		return f.deleted&Deleted == 0 && (f.blue == index || f.white == index)
	})
}

func (c *Contest) drawn(name string) bool {
	k := c.category(name)
	return k != nil && c.statuses()[k.Index].real
}

func (p Person) name() string { return strings.TrimSpace(p.First + " " + p.Last) }

// moved is what to remember when an athlete goes from one category to another (deviation D-09). Being
// placed for the first time is not a move.
func (c *Contest) moved(was, p Person, where string) []Moved {
	if was.Category == p.Category || !here(was) || (was.Category == Unplaced || was.Category == "") && len(c.data.moves[p.Index]) == 0 {
		return nil
	}
	return []Moved{{index: p.Index, At: c.now().Unix(), From: was.Category, To: p.Category, Where: where, Weight: p.Weight}}
}

func (c *Contest) place(p *Person, to string) error {
	if to == p.Category {
		return nil
	}
	if to != Unplaced && c.category(to) == nil {
		return Problem{"No such category", to}
	}
	if c.drawn(to) || c.inMatch(p.Index) {
		return Problem{"Remove drawing first", p.name()}
	}
	p.Category = to
	return nil
}

/* athletes */

// Edit is what a screen changes. What is not mentioned stays as it is. (deviation D-29)
type Edit struct {
	Last, First, Club, Country, RegCategory, Category, ID, CoachID, Weight *string

	BirthYear, Belt, Seeding, ClubSeeding *int32

	Gender, Control   *int // 0 ?, 1 male or OK, 2 female or NOK
	HansokuMake, Hide *bool
	Comment           *[3]string
}

// deviation D-39
func clean(s string, size int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > size {
		return string(r[:size])
	}
	return s
}

func bits(v *int32, use *int, one, two int32) {
	if use == nil {
		return
	}
	*v &^= one | two
	switch *use {
	case 1:
		*v |= one
	case 2:
		*v |= two
	}
}

func (e Edit) to(p *Person) {
	for _, t := range []struct {
		to   *string
		from *string
	}{{&p.Last, e.Last}, {&p.First, e.First}, {&p.Club, e.Club}, {&p.Country, e.Country}, {&p.RegCategory, e.RegCategory}, {&p.ID, e.ID}, {&p.CoachID, e.CoachID}} {
		if t.from != nil {
			*t.to = clean(*t.from, 100)
		}
	}
	for _, t := range []struct {
		to    *int32
		from  *int32
		limit int32
	}{{&p.BirthYear, e.BirthYear, 9999}, {&p.Belt, e.Belt, 63}, {&p.Seeding, e.Seeding, 8}, {&p.ClubSeeding, e.ClubSeeding, 9999}} {
		if t.from != nil {
			*t.to = min(max(*t.from, 0), t.limit)
		}
	}
	if e.Weight != nil {
		p.Weight = Grams(*e.Weight)
	}
	bits(&p.Deleted, e.Gender, Male, Female)
	bits(&p.Deleted, e.Control, ControlOK, ControlNOK)
	flag := func(on *bool, bit int32) {
		if on != nil {
			p.Deleted &^= bit
			if *on {
				p.Deleted |= bit
			}
		}
	}
	flag(e.HansokuMake, HansokuMake)
	flag(e.Hide, HideName)
	if e.Comment != nil {
		lines := *e.Comment
		for i := range lines {
			lines[i] = clean(strings.ReplaceAll(lines[i], "#~", ""), 200)
		}
		if p.Comment = strings.Join(lines[:], "#~"); lines == [3]string{} {
			p.Comment = ""
		}
	}
}

// Grams reads a weight in kilos, with a comma or a point.
func Grams(s string) int32 {
	whole, part, _ := strings.Cut(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), ".")
	kilos, err := strconv.ParseUint("0"+whole, 10, 16)
	if err != nil || kilos > 999 {
		return 0
	}
	part = (part + "000")[:3]
	rest, err := strconv.ParseUint(part, 10, 16)
	if err != nil {
		return 0
	}
	return int32(kilos*1000 + rest) //nolint:gosec // at most 999999
}

func noName(s string) bool { s = strings.TrimSpace(s); return s == "" || s == "?" }

func (c *Contest) year() int32 { return int32(c.now().Year()) } //nolint:gosec // a year

// free is the first number nobody has.
func (c *Contest) free() (int32, error) {
	used := map[int32]bool{}
	for _, o := range c.data.People {
		used[o.Index] = true
	}
	i := int32(firstPerson)
	for used[i] {
		i++
	}
	if i > lastPerson {
		return 0, Problem{"No room for more competitors", ""}
	}
	return i, nil
}

// Add takes in a new athlete and gives the number.
func (c *Contest) Add(e Edit) (int32, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, err
	}
	p := Person{Visible: 1, Category: Unplaced}
	e.to(&p)
	if noName(p.Last) {
		return 0, Problem{"Last name is missing", ""}
	}
	if p.First == "" {
		p.First = " "
	}
	p.Last = strings.ToUpper(p.Last)
	first, size := utf8.DecodeRuneInString(p.First)
	p.First = string(unicode.ToUpper(first)) + p.First[size:]
	var err error
	if p.Index, err = c.free(); err != nil {
		return 0, err
	}
	if p.RegCategory == "" && p.Weight > 10000 {
		p.RegCategory = c.rules.correct(c.year()-p.BirthYear, p.Weight, p.gender(), "", true)
	}
	if e.Category != nil {
		if err := c.place(&p, *e.Category); err != nil {
			return 0, err
		}
	}
	if err := c.save(Change{Add: []Person{p}}); err != nil {
		return 0, err
	}
	c.copy()
	return p.Index, nil
}

// Edit changes an athlete.
func (c *Contest) Edit(index int32, e Edit) error {
	remember := c.extra().Weigh
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	old := c.person(index)
	if old == nil {
		return Problem{"The competitor is no longer there", ""}
	}
	p := *old
	e.to(&p)
	if noName(p.Last) {
		return Problem{"Last name is missing", ""}
	}
	if e.Category != nil {
		if err := c.place(&p, *e.Category); err != nil {
			return err
		}
	}
	if p == *old {
		return nil
	}
	n := Change{Update: []Person{p}}
	if remember {
		n.Moves = c.moved(*old, p, atMain)
	}
	if err := c.save(n); err != nil {
		return err
	}
	c.copy()
	c.tellName(index)
	return c.follow(p.Category)
}

// each saves what do changes, and tells how many it was and who could not be changed.
func (c *Contest) each(which func(Person) bool, do func(*Person) error) (n int, not []string, err error) {
	remember := c.extra().Weigh
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, nil, err
	}
	var all []Person
	var gone []Moved
	for _, p := range c.data.People {
		if p.Visible == 0 || !which(p) {
			continue
		}
		was := p
		if do(&p) != nil {
			not = append(not, p.name())
		} else if p != was {
			all = append(all, p)
			if remember {
				gone = append(gone, c.moved(was, p, atMain)...)
			}
		}
	}
	return len(all), not, c.save(Change{Update: all, Moves: gone})
}

func (c *Contest) remove(p *Person) error {
	if c.inMatch(p.Index) {
		return Problem{"Matches exist. Undo the drawing first.", p.name()}
	}
	p.Deleted |= Deleted
	return nil
}

func here(p Person) bool { return p.Deleted&Deleted == 0 }

func chosen(list []int32) func(Person) bool {
	return func(p Person) bool { return here(p) && slices.Contains(list, p.Index) }
}

// Move puts athletes in another category.
func (c *Contest) Move(list []int32, to string) (int, []string, error) {
	return c.each(chosen(list), func(p *Person) error { return c.place(p, to) })
}

// MergeClubs gives everyone in a club the name of another one: a club spelled in two ways is two clubs in the draw.
func (c *Contest) MergeClubs(from, to string) (int, []string, error) {
	if to = strings.TrimSpace(clean(to, 100)); to == "" || from == "" || from == to {
		return 0, nil, Problem{"Not a value that can be used", to}
	}
	var who []int32
	n, not, err := c.each(func(p Person) bool { return here(p) && p.Club == from }, func(p *Person) error {
		p.Club = to
		who = append(who, p.Index)
		return nil
	})
	if err == nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.copy()
		c.log(logInfo, 0, "Clubs merged: "+from+" -> "+to)
		for _, i := range who {
			c.tellName(i)
		}
	}
	return n, not, err
}

// Remove takes athletes away. They can be restored.
func (c *Contest) Remove(list []int32) (int, []string, error) {
	return c.logged("Competitors removed")(c.each(chosen(list), c.remove))
}

// logged writes the line that JudoShiai has after something done to many.
func (c *Contest) logged(text string) func(int, []string, error) (int, []string, error) {
	return func(n int, not []string, err error) (int, []string, error) {
		if err == nil {
			c.log(logInfo, 0, text)
		}
		return n, not, err
	}
}

// RemoveUnweighted takes away everyone without a weight who has no match.
func (c *Contest) RemoveUnweighted() (int, []string, error) {
	return c.logged("Unweighted competitors removed")(c.each(func(p Person) bool { return here(p) && p.Weight < 10 && !c.inMatch(p.Index) }, c.remove))
}

// Restore brings back everyone removed, without a category.
func (c *Contest) Restore() (int, []string, error) {
	return c.each(func(p Person) bool { return !here(p) }, func(p *Person) error {
		p.Deleted &^= Deleted
		p.Category = Unplaced
		return nil
	})
}

// DeleteRemoved forgets everyone removed.
func (c *Contest) DeleteRemoved() (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, err
	}
	var list []int32
	for _, p := range c.data.People {
		if !here(p) {
			list = append(list, p.Index)
		}
	}
	return len(list), c.save(Change{Erase: list})
}

/* categories */

// CreateCategories gives everyone without a category the one for the weight, age and gender.
func (c *Contest) CreateCategories() (int, []string, error) {
	var drawn map[string]bool
	return c.each(func(p Person) bool { return here(p) && p.Category == Unplaced }, func(p *Person) error {
		if drawn == nil {
			drawn = map[string]bool{}
			for i, s := range c.statuses() {
				for _, k := range c.data.Categories {
					if k.Index == i && s.real {
						drawn[k.Name] = true
					}
				}
			}
		}
		to := ""
		if p.RegCategory == "" {
			to = c.rules.correct(c.year()-p.BirthYear, p.Weight, p.gender(), "", true)
		} else if to = c.rules.correct(0, p.Weight, 0, p.RegCategory, false); to == "" {
			to = p.RegCategory
		}
		if to == "" {
			return nil // stays where it is
		}
		if drawn[to] {
			return Problem{"Cannot move", p.name()}
		}
		p.Category = to
		return nil
	})
}

// CategoryEdit is what a screen changes in a category.
type CategoryEdit struct {
	Name                      *string
	Mat, Group, Wanted, Table *int32
	Teams                     string // for a new one: "event" for teams that meet, "team" for those in one
}

func (c *Contest) editCategory(k *Category, e CategoryEdit) error {
	if e.Name != nil {
		name := strings.TrimSpace(clean(*e.Name, 31))
		if noName(name) {
			return Problem{"The name is missing", ""}
		}
		if o := c.category(name); o != nil && o.Index != k.Index {
			return Problem{"already exists!", name}
		}
		k.Name = name
	}
	if e.Mat != nil {
		k.Mat = min(max(*e.Mat, 0), c.mats())
	}
	if e.Group != nil {
		k.Group = min(max(*e.Group, 0), 9999)
	}
	want := Wanted{Number: k.Wanted}
	if k.Wanted == wantCustom {
		want.Table = k.Table
	}
	was := want
	if e.Wanted != nil {
		want = Wanted{Number: *e.Wanted}
		if e.Table != nil {
			want.Table = *e.Table
		}
	}
	if want != was {
		if !slices.ContainsFunc(c.data.wanted(c.draw), func(w Wanted) bool { return w.Number == want.Number && w.Table == want.Table }) {
			return Problem{"No such system", ""}
		}
		if k.System != 0 {
			return Problem{"Remove drawing first", k.Name}
		}
		k.Wanted, k.Table = want.Number, want.Table
	}
	return nil
}

// AddCategory makes a new one.
func (c *Contest) AddCategory(e CategoryEdit) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	if e.Name == nil {
		e.Name = new(string)
	}
	k := Category{Deleted: map[string]int32{"event": TeamEvent, "team": Team}[e.Teams]}
	if err := c.editCategory(&k, e); err != nil {
		return err
	}
	return c.save(Change{AddCat: []Category{k}})
}

// EditCategory changes one. A new name goes with everyone in it.
func (c *Contest) EditCategory(index int32, e CategoryEdit) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	i := slices.IndexFunc(c.data.Categories, func(k Category) bool { return k.Index == index })
	if i < 0 {
		return Problem{"No such category", ""}
	}
	old := c.data.Categories[i]
	k := old
	if err := c.editCategory(&k, e); err != nil {
		return err
	}
	if k == old {
		return nil
	}
	n := Change{UpdateCat: []Category{k}}
	if k.Name != old.Name {
		rows, err := c.renamed(k, old.Name)
		if err != nil {
			return err
		}
		n.Classes = rows
		for _, p := range c.data.People {
			if p.Category == old.Name {
				p.Category = k.Name
				n.Update = append(n.Update, p)
			}
		}
	}
	var err error
	if k.Mat == old.Mat && k.Group == old.Group {
		err = c.save(n)
	} else {
		d := c.desk()
		d.moved(old, k)
		err = c.finish(d, n)
	}
	if err == nil && k.Name != old.Name {
		c.tell(wire.Message{Type: wire.TypeNameInfo, Name: &wire.Name{Index: index, Last: k.Name}})
	}
	return err
}

// RemoveEmpty takes away the categories without athletes.
func (c *Contest) RemoveEmpty() (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, err
	}
	used := map[string]bool{}
	for _, p := range c.data.People {
		if here(p) && p.Visible != 0 {
			used[p.Category] = true
		}
	}
	var list []int32
	b := c.book()
	for _, k := range c.data.Categories {
		if !used[k.Name] && !b.onlyThere(k) {
			list = append(list, k.Index)
		}
	}
	n, _, err := c.logged("Empty categories removed")(len(list), nil, c.save(Change{DropCat: list}))
	return n, err
}

/* the competition itself */

const mostMats = 20

func (c *Contest) mats() int32 { return c.data.tatamis() }

func (d *Data) tatamis() int32 {
	n, err := strconv.Atoi(d.Info["NumTatamis"])
	if err != nil || n < 1 || n > mostMats {
		return 3
	}
	return int32(n) //nolint:gosec // at most 20
}

// General is the first page of the properties.
type General struct {
	Name  string `json:"name"`
	Date  string `json:"date"` // YYYY-MM-DD
	Place string `json:"place"`
	Time  string `json:"time"`
	Mats  int32  `json:"mats"`
}

// What JudoShiai sets when the rules are reset. The points for ippon and the rest are left as they are.
var ruled = strings.Fields(`WhiteFirst three_matches_for_two GoldenScoreWinGives1Point WinNeededForMedal SeededToFixedPlaces
	TwoPoolBronzes SeededDontGetAutomaticByes SwitchGis DPool2CarriedForwardPoints Resolve3WayTiesByScoreType
	TieBreakerDetected Resolve3WayTiesByTime Resolve3WayTiesByWeights Rules2017 Rules2018 Rules2025
	ExtraMatchInTeamsPointsTie KeepLosersPoints DefaultCat1 DefaultCat2 DefaultCat3 DefaultCat4 DefaultCat5 DefaultCat6
	GradeNames Colors`)

func (c *Contest) reset(draw int) map[string]string {
	new := map[string]string{}
	for _, i := range defaults.Systems[draw].Info {
		if slices.Contains(ruled, i[0]) {
			new[i[0]] = i[1]
		}
	}
	new["KeepLosersPoints"] = "0" // in the international system too, as it is after OK in JudoShiai
	if draw == drawFinnish {
		new["UseIjfPoints"] = "1"
	}
	if c.bestOf3Drawn() { // a drawn best of three keeps its sides
		delete(new, "SwitchGis")
	}
	return new
}

// Classes are the ages and weights, for the screen.
func (c *Contest) Classes() []Class {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.data.Classes)
}

// ResetClasses gives the ages and weights of a drawing system. The categories there are and the
// athletes in them stay, as in JudoShiai. year is the rules chosen in the window under this one, not saved yet: how long a
// hold has to be follows them. The drawing system itself changes with the window under this one.
func (c *Contest) ResetClasses(draw int, year map[string]string) error {
	if draw < 0 || draw >= len(Systems) {
		return Problem{"No such system", ""}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	if err := c.save(Change{Classes: classesOf(draw, func(item string) string {
		if v, ok := year[item]; ok {
			return v
		}
		return c.data.info(c.draw, item)
	})}); err != nil {
		return err
	}
	return c.reorder()
}

// classesOf are the ages and weights of a drawing system. How long a hold has to be follows the rules, but
// not for the youngest. JudoShiai has no yuko for a hold in a new competition, though it says that the rules
// of 2025 are used, until someone resets the ages and weights. Here it is right at once (deviation D-42).
func classesOf(draw int, rule func(string) string) [][]any {
	yuko, wazaari := 10, 15
	if rule("Rules2017") == "1" || rule("Rules2018") == "1" {
		yuko, wazaari = 0, 10
	} else if rule("Rules2025") == "1" {
		yuko, wazaari = 5, 10
	}
	all := [][]any{}
	for _, k := range defaults.Systems[draw].Classes {
		k = slices.Clone(k)
		if age, _ := k[0].(float64); age > 10 {
			k[7], k[8] = yuko, wazaari
		}
		all = append(all, k)
	}
	return all
}

// Draw is the drawing system in use.
func (c *Contest) Draw() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.draw
}

// General as it is now.
func (c *Contest) General() General {
	c.mu.Lock()
	defer c.mu.Unlock()
	i := c.data.Info
	return General{Name: i["Competition"], Date: i["Date"], Place: i["Place"], Time: i["Time"], Mats: c.mats()}
}

/* for the screens */

// List is all a screen shows.
type List struct {
	File       string    `json:"file"`
	Name       string    `json:"name"`
	Mats       int32     `json:"mats"`
	Grades     []string  `json:"grades"`
	Systems    []Wanted  `json:"systems"`
	Removed    int       `json:"removed"`
	Colors     []string  `json:"colors"` // 16 for categories, 8 for rounds and one for each of the other kinds
	Categories []CatRow  `json:"cats"`
	People     []ManyRow `json:"people"`
}

// CatRow is a category in the list.
type CatRow struct {
	Index  int32  `json:"i"`
	Name   string `json:"name"`
	System string `json:"system"`
	Wanted int32  `json:"wanted"`
	Table  int32  `json:"table,omitempty"` // with a system of one's own
	Mat    int32  `json:"mat"`
	Group  int32  `json:"group"`
	Is     string `json:"is"`              // tie, short, done, some, drawn, or nothing
	Known  bool   `json:"known"`           // the weights and ages of the competition have it
	Team   bool   `json:"team"`            // a team
	Event  bool   `json:"event"`           // with teams that meet
	Short  bool   `json:"short,omitempty"` // drawn before all of its competitors came
	Paper  bool   `json:"paper,omitempty"` // its sheet is printed
	Color  string `json:"color"`
}

// ManyRow is an athlete in the list.
type ManyRow struct {
	Index       int32     `json:"i"`
	Last        string    `json:"last"`
	First       string    `json:"first"`
	Year        int32     `json:"year"`
	Belt        int32     `json:"belt"`
	Club        string    `json:"club"`
	Country     string    `json:"country"`
	From        string    `json:"from"` // what is written as the club
	Reg         string    `json:"reg"`
	Weight      int32     `json:"weight"`
	ID          string    `json:"id"`
	Seeding     int32     `json:"seeding"`
	ClubSeeding int32     `json:"clubSeeding"`
	Category    string    `json:"cat"`
	Gender      int       `json:"gender"`
	Control     int       `json:"control"`
	HansokuMake bool      `json:"out"`
	Place       int32     `json:"place,omitempty"` // when the category is finished
	Late        bool      `json:"late,omitempty"`  // the category has matches, but none for this one
	Tie         bool      `json:"tie,omitempty"`   // marked as one of three who are equal
	Hide        bool      `json:"hide"`
	Comment     [3]string `json:"comment"`
	CoachID     string    `json:"coach"`
	Fit         int       `json:"fit"`   // 1 the weight is right for the category, 2 it is not, 0 nobody can say
	Right       string    `json:"right"` // with 2: the category it is right for, if there is one
	Moves       []Moved   `json:"moves,omitempty"`
}

func which(v, one, two int32) int {
	switch {
	case v&one != 0:
		return 1
	case v&two != 0:
		return 2
	}
	return 0
}

func (c *Contest) grades() []string { return gradesOf(c.data) }

func gradesOf(d *Data) []string {
	g := strings.Split(d.Info["GradeNames"], ";")
	for len(g) > 0 && g[len(g)-1] == "" {
		g = g[:len(g)-1]
	}
	if len(g) == 0 {
		for _, i := range defaults.Systems[0].Info {
			if i[0] == "GradeNames" {
				return strings.Split(strings.TrimRight(i[1], ";"), ";")
			}
		}
	}
	return g
}

// places gives the place of everyone in a finished pool. JudoShiai knows it first when the sheet has been shown, and
// keeps it when a result is corrected; here it is worked out from the results each time: deviation D-50.
func (c *Contest) places() map[int32]int32 {
	b, place := c.book(), map[int32]int32{}
	for _, k := range b.Categories {
		if k.ours() {
			for _, o := range b.order(k) {
				if o.Who >= realPerson {
					place[o.Who] = int32(o.Place)
				}
			}
		}
	}
	return place
}

// List gives the competition as it is now, categories in order.
func (c *Contest) List() List {
	remember, w := c.extra().Weigh, c.writing.Load()
	c.mu.Lock()
	defer c.mu.Unlock()
	l := List{File: c.File, Name: c.data.Info["Competition"], Mats: c.mats(), Grades: c.grades(), Systems: c.data.wanted(c.draw), Colors: c.data.palette(c.draw), Categories: []CatRow{}, People: []ManyRow{}}
	count := map[string]int32{}
	is := c.statuses()
	place, drawn, real := c.places(), map[int32]bool{}, map[string]bool{}
	for _, f := range c.data.fights {
		if f.deleted&Deleted == 0 {
			drawn[f.blue], drawn[f.white] = true, true
		}
	}
	for _, k := range c.data.Categories {
		real[k.Name] = is[k.Index].real
	}
	for _, p := range c.data.People {
		if p.Visible == 0 {
			continue
		}
		if !here(p) {
			l.Removed++
			continue
		}
		count[p.Category]++
		r := ManyRow{Index: p.Index, Last: p.Last, First: p.First, Year: p.BirthYear, Belt: p.Belt, Club: p.Club, Country: p.Country, From: w.club(&p, inLists), Reg: p.RegCategory,
			Weight: p.Weight, ID: p.ID, Seeding: p.Seeding, ClubSeeding: p.ClubSeeding, Category: p.Category, Gender: which(p.Deleted, Male, Female),
			Control: which(p.Deleted, ControlOK, ControlNOK), HansokuMake: p.Deleted&HansokuMake != 0, Hide: p.Deleted&HideName != 0, CoachID: p.CoachID,
			Place: place[p.Index], Late: real[p.Category] && !drawn[p.Index], Tie: p.Deleted&poolTie != 0}
		copy(r.Comment[:], strings.SplitN(p.Comment, "#~", 3))
		if remember {
			r.Fit, r.Right = c.rules.fit(p)
			r.Moves = slices.Clone(c.data.moves[p.Index])
		}
		l.People = append(l.People, r)
	}
	all := slices.Clone(c.data.Categories)
	if count[Unplaced] > 0 && c.category(Unplaced) == nil {
		all = append(all, Category{Name: Unplaced})
	}
	if count[""] > 0 {
		all = append(all, Category{})
	}
	slices.SortStableFunc(all, func(a, b Category) int { return c.rules.compare(a.Name, b.Name) })
	for _, k := range all {
		s, n := is[k.Index], count[k.Name]
		r := CatRow{Index: k.Index, Name: k.Name, System: c.data.describe(c.rules, c.draw, k, n), Wanted: k.Wanted, Mat: k.Mat, Group: k.Group,
			Known: c.rules.group(k.Name) >= 0, Team: k.Deleted&Team != 0, Event: k.Deleted&TeamEvent != 0,
			Table: map[bool]int32{true: k.Table}[k.Wanted == wantCustom], Short: k.System != 0 && k.Count < n, Paper: c.prints[k.Index], Color: k.shade()}
		switch {
		case k.Deleted&poolTie != 0 || c.tie(k):
			r.Is = "tie"
		case r.Short:
			r.Is = "short"
		case k.Deleted&Team != 0: // has a colour of its own
		case k.System != 0 && !s.left:
			r.Is = "done"
		case s.fought:
			r.Is = "some"
		case k.System != 0 || s.real:
			r.Is = "drawn"
		}
		l.Categories = append(l.Categories, r)
	}
	return l
}
