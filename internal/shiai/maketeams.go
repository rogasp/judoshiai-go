// SPDX-License-Identifier: GPL-3.0-or-later
// Follows set-categories.c and db-categories.c in judoshiai/, see NOTICE.

package shiai

import (
	"slices"
	"strings"
)

// longestName is what the window for a team has room for.
const longestName = 20

// Member is who fights for a team in a weight class.
type Member struct{ Last, First string }

// freshTeams is what the window for the ages and weights has for a new category with teams.
func freshTeams(name string) Age {
	return Age{Name: name, Age: 1, Match: 240, Rest: 240, Pins: [4]int32{20, 10, 0, 0},
		Weights: []AgeWeight{{66000, "-66"}, {73000, "-73"}, {81000, "-81"}, {90000, "-90"}, {1000000, "+90"}}}
}

// AddTeam puts a team in a category with teams: as a competitor there, and as a category of its own with those who fight
// for it, one in each weight class. They are saved together, so that nobody sees half a team.
func (c *Contest) AddTeam(event int32, name string, members []Member) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	k, classes, err := c.teamEvent(event)
	if err != nil {
		return err
	}
	if name = strings.TrimSpace(clean(name, longestName)); noName(name) {
		return Problem{"The name is missing", ""}
	}
	if c.category(name) != nil {
		return Problem{"already exists!", name}
	}
	if c.drawn(k.Name) {
		return Problem{"Remove drawing first", k.Name}
	}
	if len(members) > len(classes) {
		return Problem{"Not a value that can be used", name}
	}
	next := c.numbers()
	index, err := next()
	if err != nil {
		return err
	}
	n := Change{Add: []Person{{Index: index, Last: name, Category: k.Name, Visible: 1}}}
	if err := n.team(next, name, classes, members); err != nil {
		return err
	}
	return c.teamsMade(n)
}

// AddMembers makes a category with members for every team that has none: Create default members.
func (c *Contest) AddMembers(event int32) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return 0, err
	}
	k, classes, err := c.teamEvent(event)
	if err != nil {
		return 0, err
	}
	n, next, had := Change{}, c.numbers(), map[string]bool{}
	for _, p := range c.data.People {
		name := p.Last
		if p.Category != k.Name || !here(p) || p.Visible == 0 || noName(name) || had[name] || c.category(name) != nil {
			continue
		}
		had[name] = true
		members := make([]Member, len(classes))
		for i, class := range classes {
			members[i] = Member{name, class}
		}
		if err := n.team(next, name, classes, members); err != nil {
			return 0, err
		}
	}
	return len(n.AddCat), c.teamsMade(n)
}

func (c *Contest) teamEvent(index int32) (Category, []string, error) {
	i := slices.IndexFunc(c.data.Categories, func(k Category) bool { return k.Index == index })
	if i < 0 || c.data.Categories[i].Deleted&TeamEvent == 0 {
		return Category{}, nil, Problem{"No such category", ""}
	}
	k := c.data.Categories[i]
	classes := c.book().classes(k.Name)
	if len(classes) == 0 {
		return k, nil, Problem{"There are no weight classes", k.Name}
	}
	return k, classes, nil
}

// team adds the category of a team and those in it.
//
// deviation D-193: nobody is made for a weight class where both names were taken away. JudoShiai makes one without a name.
func (n *Change) team(next func() (int32, error), name string, classes []string, members []Member) error {
	n.AddCat = append(n.AddCat, Category{Name: name, Deleted: Team, Count: int32(len(classes))}) //nolint:gosec // at most 16
	for i, m := range members {
		p := Person{Last: strings.TrimSpace(clean(m.Last, longestName)), First: strings.TrimSpace(clean(m.First, longestName)), Club: name, RegCategory: classes[i], Category: name, Visible: 1}
		if p.Last == "" && p.First == "" {
			continue
		}
		var err error
		if p.Index, err = next(); err != nil {
			return err
		}
		n.Add = append(n.Add, p)
	}
	return nil
}

func (c *Contest) teamsMade(n Change) error {
	if len(n.AddCat) == 0 {
		return nil
	}
	if err := c.save(n); err != nil {
		return err
	}
	c.copy()
	return nil
}

// renamed are all the ages and weights, when those of a category with teams go with its new name. Empty when they do not.
//
// deviation D-194: in JudoShiai they stay with the old name, and the category has no weight classes any more.
func (c *Contest) renamed(k Category, was string) ([][]any, error) {
	group := func(name string) string {
		if at := strings.LastIndexByte(name, '-'); at >= 0 {
			return name[:at]
		}
		if at := strings.LastIndexByte(name, '+'); at >= 0 {
			return name[:at]
		}
		return name
	}
	old, now, at := group(was), group(k.Name), c.rules.group(was)
	if c.faults || k.Deleted&TeamEvent == 0 || old == now || at < 0 || c.rules.group(k.Name) >= 0 ||
		slices.ContainsFunc(c.data.Categories, func(o Category) bool { return o.Index != k.Index && c.rules.group(o.Name) == at }) {
		return nil, nil
	}
	var all [][]any
	for i, g := range c.rules {
		a := g.shown()
		if i == at {
			a.Name = now
		}
		rows, err := a.rows()
		if err != nil {
			return nil, err
		}
		all = append(all, rows...)
	}
	return all, nil
}
