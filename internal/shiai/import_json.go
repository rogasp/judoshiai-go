// SPDX-License-Identifier: GPL-3.0-or-later
// Follows menuacts.c and db-competitors.c in JudoShiai, see NOTICE.

package shiai

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// unsorted is the category of those who come from a JSON file.
const unsorted = "_NEW"

// jsonPerson has the names and the order that JudoShiai writes.
type jsonPerson struct {
	Index       int32  `json:"ix"`
	Last        string `json:"last"`
	First       string `json:"first"`
	Club        string `json:"club"`
	RegCategory string `json:"regcat"`
	Category    string `json:"category"`
	Country     string `json:"country"`
	ID          string `json:"id"`
	Comment     string `json:"comment"`
	CoachID     string `json:"coachid"`
	BirthYear   int32  `json:"birthyear"`
	Belt        int32  `json:"belt"`
	Weight      int32  `json:"weight"`
	Flags       int32  `json:"flags"`
	Seeding     int32  `json:"seeding"`
	ClubSeeding int32  `json:"clubseeding"`
	Gender      int32  `json:"gender"` // always 0: the sex is in the flags
}

// JSON is everybody in the competition, by name.
func (c *Contest) JSON() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	all := []jsonPerson{}
	for _, p := range c.data.People {
		if here(p) && p.Visible != 0 {
			all = append(all, jsonPerson{p.Index, p.Last, p.First, p.Club, p.RegCategory, p.Category, p.Country, p.ID, p.Comment, p.CoachID,
				p.BirthYear, p.Belt, p.Weight, p.Deleted, p.Seeding, p.ClubSeeding, 0})
		}
	}
	slices.SortStableFunc(all, func(a, b jsonPerson) int { return cmp.Or(cmp.Compare(a.Last, b.Last), cmp.Compare(a.First, b.First)) })
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(all); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(b.Bytes()), nil
}

// JSONFile is one file to read.
type JSONFile struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// entries gives what is in the files, one athlete each. Names are found also when they are written with capitals.
func entries(files []JSONFile) (all []map[string]any, err error) {
	for _, f := range files {
		var v any
		if json.Unmarshal([]byte(strings.TrimPrefix(f.Text, "\ufeff")), &v) != nil {
			return nil, Problem{errUnread, f.Name}
		}
		list, ok := v.([]any)
		if !ok {
			list = []any{v}
		}
		for _, one := range list {
			m, ok := one.(map[string]any)
			if !ok {
				return nil, Problem{errUnread, f.Name}
			}
			e := map[string]any{}
			for k, v := range m {
				e[strings.ToLower(k)] = v
			}
			all = append(all, e)
		}
	}
	return all, nil
}

// Read is what came of reading JSON files.
type Read struct {
	N       int        `json:"n"`       // weights that were changed
	Changed []Changed  `json:"changed"` // which
	New     []Newcomer `json:"new"`     // those who are not in the competition
	Added   []string   `json:"added"`
	Skipped int        `json:"skipped"` // entries with neither a number nor an ID, or without a name
}

// Changed is a weight that was written over.
type Changed struct {
	Name string `json:"name"`
	Was  int32  `json:"was"`
	Now  int32  `json:"now"`
}

// Newcomer is one who may be added.
type Newcomer struct {
	At   int    `json:"at"` // which one in the files
	Name string `json:"name"`
	Club string `json:"club"`
	Reg  string `json:"reg"`
}

// ReadJSON takes the weights in the files, and adds those who are not here and that somebody has said yes to. With look it
// only tells who they are.
func (c *Contest) ReadJSON(files []JSONFile, yes []int, look bool) (*Read, error) {
	all, err := entries(files)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	out := &Read{Changed: []Changed{}, New: []Newcomer{}, Added: []string{}}
	next, there := c.numbers(), c.known(true)
	people := slices.DeleteFunc(slices.Clone(c.data.People), func(p Person) bool { return !here(p) || p.Visible == 0 })
	had, before := len(people), slices.Clone(people)
	asked := map[key]bool{}
	for at, e := range all {
		str := func(k string) string { s, _ := e[k].(string); return s }
		num := func(k string) int32 {
			f, _ := e[k].(float64)
			return int32(min(max(f, -1<<31), 1<<31-1))
		}
		ix, id := num("ix"), str("id")
		if ix == 0 && id == "" {
			out.Skipped++
			continue
		}
		// A number that is not 0 is enough, and then the ID does not count.
		i := slices.IndexFunc(people, func(p Person) bool { return ix != 0 && p.Index == ix || ix == 0 && p.ID == id })
		if i >= 0 {
			if w := min(num("weight"), 999999); w > 0 {
				people[i].Weight = w
			}
			continue
		}
		p := Person{Visible: 1, Category: unsorted, Last: str("last"), First: str("first"), Club: str("club"), RegCategory: str("regcat"), Country: str("country"),
			ID: id, Comment: str("comment"), CoachID: str("coachid"), BirthYear: num("birthyear"), Belt: num("belt"), Weight: num("weight"),
			Deleted: num("flags") &^ Deleted, Seeding: num("seeding"), ClubSeeding: num("clubseeding")}
		switch num("gender") {
		case 1:
			p.Deleted |= Male
		case 2:
			p.Deleted |= Female
		}
		p.tidy()
		if noName(p.Last) {
			out.Skipped++
			continue
		}
		k := keyOf(p, true)
		if there[k] {
			continue
		}
		if look {
			if !asked[k] {
				asked[k] = true
				out.New = append(out.New, Newcomer{at, strings.TrimSpace(p.Last + " " + p.First), p.Club, p.RegCategory})
			}
			continue
		}
		if !slices.Contains(yes, at) {
			continue
		}
		if p.Index, err = next(); err != nil {
			return nil, err
		}
		there[k] = true
		people, out.Added = append(people, p), append(out.Added, strings.TrimSpace(p.Last+" "+p.First))
	}
	if look {
		return out, nil
	}
	n := Change{Add: people[had:]}
	for i, p := range people[:had] {
		if p != before[i] {
			n.Update = append(n.Update, p)
			out.Changed = append(out.Changed, Changed{strings.TrimSpace(p.Last + " " + p.First), before[i].Weight, p.Weight})
		}
	}
	out.N = len(n.Update)
	if len(n.Add)+len(n.Update) == 0 {
		return out, nil
	}
	if err := c.save(n); err != nil {
		return nil, err
	}
	c.copy()
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Name
	}
	c.log(logInfo, 0, "JSON read|"+strings.Join(names, ", ")+" ("+strconv.Itoa(out.N)+" + "+strconv.Itoa(len(out.Added))+")")
	return out, nil
}
