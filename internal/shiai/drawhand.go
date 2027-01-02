// SPDX-License-Identifier: GPL-3.0-or-later
// Follows drawing.c in JudoShiai, see NOTICE.

package shiai

import (
	"fmt"
	"slices"
)

// draft is a draw in a window, before it is saved.
type draft struct {
	*drawing
	category Category
	edit     bool
	empty    map[int]bool // places that someone who was cut has got
	was      string       // the category when it began
}

const mostDrafts = 16 // windows open at the same time

// Draft is what the window shows. Places and people are counted from 1.
type Draft struct {
	ID       int64      `json:"id"`
	Category int32      `json:"cat"`
	Name     string     `json:"name"`
	Tree     bool       `json:"tree"`
	Scissors bool       `json:"cut"` // someone can be taken out
	Numbers  []int      `json:"numbers"`
	Places   []int      `json:"places"`           // who is there, 0 nobody, -1 one who was cut
	Shades   []bool     `json:"shades,omitempty"` // with a system of one's own: which places are darker
	People   []DraftOne `json:"people"`
	Chosen   int        `json:"chosen"`
	Better   []int      `json:"better,omitempty"` // a better draw, that nobody has asked for
	Done     bool       `json:"done,omitempty"`
}

// DraftOne is an athlete in the window.
type DraftOne struct {
	Text   string `json:"text"`
	Placed bool   `json:"placed"`
	Cut    bool   `json:"cut"`
}

func label(p Person) string {
	s := p.First + " " + p.Last
	switch {
	case p.Club != "" && p.Country != "":
		return s + ", " + p.Club + "/" + p.Country
	case p.Club != "" || p.Country != "":
		return s + ", " + p.Club + p.Country
	}
	return s
}

// state is what the draw of a category builds on.
func (b book) state(category int32) string {
	c := b.cat(category)
	if c == nil {
		return ""
	}
	var who []int32
	for _, p := range b.members(c.Name) {
		who = append(who, p.Index)
	}
	var fights []fight
	for _, f := range b.fights {
		if f.category == category {
			fights = append(fights, fight{number: f.number, blue: f.blue, white: f.white, bluePoints: f.bluePoints, whitePoints: f.whitePoints})
		}
	}
	return fmt.Sprint(c.Name, c.System, c.Table, who, fights)
}

func (d *draft) view(id int64) Draft {
	v := Draft{ID: id, Category: d.category.Index, Name: d.category.Name, Tree: d.tree(), Chosen: d.chosen}
	v.Scissors = d.edit && (v.Tree || d.own != nil)
	for p := 1; p < len(d.places); p++ {
		n, who := p, d.places[p]
		if v.Tree {
			n = numberOf(p, len(d.places)-1, d.draw)
		}
		if who == 0 && d.empty[p] {
			who = -1
		}
		if d.own != nil {
			v.Shades = append(v.Shades, d.own.shade(p))
		}
		v.Numbers, v.Places = append(v.Numbers, n), append(v.Places, who)
	}
	for _, w := range d.who[1:] {
		v.People = append(v.People, DraftOne{label(w.Person), w.placed, w.cut})
	}
	return v
}

// DrawByHand opens the window: Draw Manually, or Edit Drawing for a category that is drawn.
func (c *Contest) DrawByHand(category int32, edit bool) (Draft, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return Draft{}, err
	}
	if _, fought := c.book().left(category); fought > 0 || c.category(c.book().name(category)) != nil && c.book().begun(*c.category(c.book().name(category))) {
		return Draft{}, Problem{"Matches matched. Clear the results first.", c.book().name(category)}
	}
	if len(c.book().members(c.book().name(category))) < 2 {
		return Draft{}, Problem{"Nothing to draw", c.book().name(category)}
	}
	return c.draft(category, edit)
}

func (c *Contest) draft(category int32, edit bool) (Draft, error) {
	b := c.book()
	k := b.cat(category)
	if k == nil || k.Name == "" || k.Name[0] == '?' || k.Name[0] == '_' || k.Deleted&Team != 0 {
		return Draft{}, Problem{"No such category", ""}
	}
	list, kind := b.members(k.Name), *k
	n := int32(len(list)) //nolint:gosec // at most the numbers there are
	if edit != (k.System != 0) {
		return Draft{}, Problem{"The category has changed. Start again.", k.Name}
	}
	if !edit {
		kind = b.as(kind, n)
	}
	kind.Count = n
	if n == 0 || !kind.ours() || kind.written != nil && int(n) > kind.written.max || kind.tree() == nil && kind.written == nil && len(b.pairs(kind.System, n)) == 0 {
		return Draft{}, Problem{"The system of this category cannot be run yet", k.Name}
	}
	d := &draft{newDrawing(list, b.options(kind), c.dice), kind, edit, map[int]bool{}, b.state(category)}
	if edit {
		d.read(b)
		d.chosen = 0
	}
	id := c.now().UnixMicro()
	for c.drafts[id] != nil {
		id++
	}
	if c.drafts == nil {
		c.drafts = map[int64]*draft{}
	}
	c.drafts[id] = d
	for len(c.drafts) > mostDrafts {
		oldest := id
		for i := range c.drafts {
			oldest = min(oldest, i)
		}
		delete(c.drafts, oldest)
	}
	return d.view(id), nil
}

// read puts everybody where the first matches have them.
func (d *draft) read(b book) {
	for i, pair := range b.firsts(d.category, len(d.places)-1) {
		at := slices.IndexFunc(b.fights, func(f fight) bool { return f.category == d.category.Index && int(f.number) == i+1 })
		if at < 0 {
			continue
		}
		for side, who := range []int32{b.fights[at].blue, b.fights[at].white} {
			w := slices.IndexFunc(d.who, func(o drawnOne) bool { return o.Index == who })
			if p := pair[side]; w > 0 && p > 0 && d.places[p] == 0 {
				d.places[p], d.who[w].placed = w, true
			}
		}
	}
}

// What is done in the window.
const (
	draftNext   = "next"
	draftRest   = "rest"
	draftWho    = "who"   // somebody is chosen
	draftPlace  = "place" // the chosen one comes here, or whoever is here goes
	draftCut    = "cut"   // the chosen one is taken out
	draftSave   = "save"
	draftBetter = "better" // the suggestion is taken, and saved
	draftAsIs   = "asis"   // and not
	draftClose  = "close"
)

// DraftStep does something in the window. At is a place or an athlete.
func (c *Contest) DraftStep(id int64, what string, at int) (Draft, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.drafts[id]
	if d == nil {
		return Draft{Done: true}, Problem{"The category has changed. Start again.", ""}
	}
	switch what {
	case draftNext:
		d.step()
	case draftRest:
		for d.step() {
		}
	case draftWho:
		if at >= 1 && at < len(d.who) {
			d.chosen = at
		}
	case draftPlace:
		d.click(at)
	case draftCut:
		if w := &d.who[d.chosen]; d.edit && (d.tree() || d.own != nil) && d.chosen != 0 && !w.placed && !w.cut {
			w.cut = true
			d.category.Count--
		}
	case draftClose:
		delete(c.drafts, id)
		return Draft{Done: true}, nil
	case draftSave, draftBetter, draftAsIs:
		return c.saveDraft(id, d, what)
	}
	return d.view(id), nil
}

func (d *draft) step() bool {
	before := slices.Clone(d.places)
	cut := d.who[d.chosen].cut
	at := 0
	if d.chosen != 0 && cut { // still gets a place, that stays empty
		at = d.placeFor(d.chosen)
		d.empty[at] = true
		d.put(at)
		d.count++
		return true
	}
	found := d.one()
	for p := range d.places {
		if d.places[p] != before[p] {
			delete(d.empty, p)
		}
	}
	return found
}

func (d *draft) click(at int) {
	if at < 1 || at >= len(d.places) {
		return
	}
	if w := d.places[at]; w != 0 { // away
		d.places[at], d.who[w].placed = 0, false
		if d.count > 0 {
			d.count--
		}
		delete(d.empty, at)
		return
	}
	if d.chosen == 0 {
		return
	}
	d.empty[at] = d.who[d.chosen].cut
	d.put(at)
}

func (c *Contest) saveDraft(id int64, d *draft, what string) (Draft, error) {
	for _, w := range d.who[1:] {
		if !w.placed && !w.cut {
			return d.view(id), Problem{"Drawing not finished!", ""}
		}
	}
	if err := c.fresh(); err != nil {
		return d.view(id), err
	}
	// deviation D-60: another screen may have changed it meanwhile.
	if c.book().state(d.category.Index) != d.was {
		delete(c.drafts, id)
		return Draft{Done: true}, Problem{"The category has changed. Start again.", d.category.Name}
	}
	if d.tree() && what != draftAsIs {
		better := *d.drawing
		better.places = slices.Clone(d.places)
		better.improve()
		if !slices.Equal(better.places, d.places) {
			if what == draftSave {
				v := d.view(id)
				v.Better = better.places[1:]
				return v, nil
			}
			d.places = better.places
		}
	}
	k := c.desk()
	kind := *k.cat(d.category.Index) // the mat may be another by now
	kind.System, kind.Table, kind.Wanted, kind.Count, kind.written = d.category.System, d.category.Table, d.category.Wanted, d.category.Count, d.category.written
	k.made(kind, d.out())
	if err := c.finish(k, Change{}); err != nil {
		return d.view(id), err
	}
	delete(c.drafts, id)
	return Draft{Category: kind.Index, Done: true}, nil
}
