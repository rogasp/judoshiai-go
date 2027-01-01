// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

// deviation D-09, all of this file

import "slices"

// Question is what our own scale asks when a weight is not right for the category. It is deviation D-09:
// JudoShiai saves the weight and leaves the athlete there. It never goes over JudoShiai's protocol, so a
// real JudoWeight does not notice.
type Question struct {
	Index    int32    `json:"-"`
	Name     string   `json:"name"`
	Weight   int32    `json:"weight"`
	Category string   `json:"category"`
	Limits   Limits   `json:"limits"`
	Right    string   `json:"right"` // where the weight belongs, if there is such a category
	Within   Limits   `json:"within"`
	Drawn    bool     `json:"drawn"` // the athlete has a match and cannot be moved
	Others   []Choice `json:"others"`
}

// Limits are over and up to, in grams. 0 is no limit.
type Limits struct {
	Over int32 `json:"over"`
	To   int32 `json:"to"`
}

// Choice is a category to move to. A drawn one cannot be chosen.
type Choice struct {
	Name  string `json:"name"`
	Drawn bool   `json:"drawn"`
}

const noLimit = 500000 // the heaviest class has a limit nobody weighs

func (r rules) limits(category string) (l Limits) {
	at := r.group(category)
	if at < 0 {
		return
	}
	w := r[at].weightIn(category)
	if w < 0 {
		return
	}
	if w > 0 {
		l.Over = r[at].weights[w-1].weight
	}
	if to := r[at].weights[w].weight; to < noLimit {
		l.To = to
	}
	return
}

// Placed tells a scale where the athlete it has just weighed is, whether to show that in red, and what
// to ask. Not ok when the extra function is off: then the scale is just like JudoWeight.
func (c *Contest) Placed(index int32) (in string, red bool, ask *Question, ok bool) {
	if !c.extra().Weigh {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.person(index)
	if p == nil {
		return
	}
	fit, right := c.rules.fit(*p)
	in, red, ok = p.Category, fit == 2 || p.RegCategory != "" && p.Category != p.RegCategory, true
	if fit != 2 {
		return
	}
	ask = &Question{Index: index, Name: p.name(), Weight: p.Weight, Category: in, Limits: c.rules.limits(in), Right: right, Drawn: c.inMatch(p.Index), Others: []Choice{}}
	if right != "" {
		ask.Within = c.rules.limits(right)
	}
	for _, k := range c.data.Categories {
		if k.Name != in && k.Name != Unplaced && k.Deleted&(Team|TeamEvent) == 0 {
			ask.Others = append(ask.Others, Choice{k.Name, c.drawn(k.Name)})
		}
	}
	if right != "" && !slices.ContainsFunc(ask.Others, func(o Choice) bool { return o.Name == right }) {
		ask.Others = append(ask.Others, Choice{right, false}) // nobody has needed it yet
	}
	slices.SortStableFunc(ask.Others, func(a, b Choice) int { return c.rules.compare(a.Name, b.Name) })
	return
}

// Answer does what whoever weighed chose. An empty to is to stay, and is remembered too.
func (c *Contest) Answer(q Question, to string) error {
	if !c.extra().Weigh {
		return Problem{"The extra function is off", ""}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	old := c.person(q.Index)
	if old == nil {
		return Problem{"The competitor is no longer there", ""}
	}
	p := *old
	if p.Weight != q.Weight || p.Category != q.Category {
		return Problem{"Someone else has changed this competitor", p.name()}
	}
	n := Change{Moves: []Moved{{index: p.Index, At: c.now().Unix(), From: p.Category, To: to, Where: atScale, Weight: p.Weight}}}
	said := "Stayed|" + p.name() + ": " + p.Category
	if to != "" {
		if !slices.ContainsFunc(q.Others, func(o Choice) bool { return o.Name == to }) || c.category(to) == nil && to != q.Right {
			return Problem{"No such category", to}
		}
		if c.drawn(to) || c.inMatch(p.Index) {
			return Problem{"Remove drawing first", p.name()}
		}
		said = "Moved|" + p.name() + ": " + p.Category + " → " + to
		p.Category = to // the right one is made if nobody has needed it before
		n.Update = []Person{p}
	}
	if err := c.save(n); err != nil {
		return err
	}
	c.log(logInfo, 0, said)
	return nil
}
