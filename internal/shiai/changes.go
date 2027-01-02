// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

// deviation D-149, all of this file

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

const mostOneByOne = 3 // matches whose places are told one by one

// copied is a competition as it is before something changes it.
func (d *Data) copied() *Data {
	o := *d
	o.People, o.Categories, o.Classes, o.fights, o.Info = slices.Clone(d.People), slices.Clone(d.Categories), slices.Clone(d.Classes), slices.Clone(d.fights), maps.Clone(d.Info)
	return &o
}

// differences between a competition before and after, so that nothing that is saved can be forgotten in the log.
// What the program works out itself from a change is left out. Redrawn are the categories that got new matches.
func differences(old, now *Data, was, is book, redrawn []int32) (list []Entry) {
	list = append(list, people(old, now, is)...)
	skip := map[int32]bool{} // categories whose matches are new or gone
	cats, drawn := categories(old, now, redrawn, skip)
	list = append(append(list, cats...), drawn...)
	list = append(list, matches(old, now, was, is, skip)...)
	for _, s := range now.systems {
		e := Entry{Kind: kindSettings, About: s.long, What: "new"}
		if o := old.ownSystem(s.table); o != nil {
			if e.What = "changed"; bytes.Equal(o.encoded(), s.encoded()) && slices.EqualFunc(o.templates, s.templates, bytes.Equal) {
				continue
			}
		}
		list = append(list, e)
	}
	list = append(list, settingsOf(old, now)...)
	return append(list, classesChanged(old.Classes, now.Classes)...)
}

// wish is the number of the system that is chosen, or the name of one of one's own.
func (d *Data) wish(k Category) string {
	if k.Wanted == wantCustom {
		if s := d.ownSystem(k.Table); s != nil {
			return s.long
		}
	}
	return some(k.Wanted)
}

func yes(on bool) string {
	if on {
		return "Yes"
	}
	return "No"
}

func some(n int32) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(int(n))
}

func one(bits, ok, nok int32) string {
	switch {
	case bits&ok != 0:
		return "OK"
	case bits&nok != 0:
		return "NOK"
	}
	return ""
}

func kilos(grams int32) string {
	if grams == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%02d", grams/1000, grams%1000/10)
}

func people(old, now *Data, is book) (list []Entry) {
	before, renamed := map[int32]Person{}, map[string]string{}
	for _, p := range old.People {
		before[p.Index] = p
	}
	for _, k := range old.Categories {
		if i := slices.IndexFunc(now.Categories, func(o Category) bool { return o.Index == k.Index }); i >= 0 && now.Categories[i].Name != k.Name {
			renamed[k.Name] = now.Categories[i].Name
		}
	}
	grades := gradesOf(now)
	grade := func(b int32) string {
		if b > 0 && int(b) < len(grades) {
			return grades[b]
		}
		return ""
	}
	for _, p := range now.People {
		q, had := before[p.Index]
		delete(before, p.Index)
		if p == q || p.Visible == 0 {
			continue
		}
		in := p.Category
		if in == Unplaced {
			in = p.RegCategory
		}
		e := Entry{Kind: kindPerson, Who: []int32{p.Index}, Name: p.name(), About: in}
		say := func(kind, what, was, now string) {
			if was != now {
				e := e
				e.Kind, e.What, e.Was, e.Now = kind, what, was, now
				list = append(list, e)
			}
		}
		if !had {
			e.What = "added"
			list = append(list, e)
			say(kindWeight, "Weight", "", kilos(p.Weight))
			continue
		}
		if here(p) != here(q) {
			e.What = map[bool]string{true: "brought back", false: "removed"}[here(p)]
			list = append(list, e)
			continue
		}
		say(kindPerson, "Last Name", q.Last, p.Last)
		say(kindPerson, "First Name", q.First, p.First)
		say(kindPerson, "Year of Birth", some(q.BirthYear), some(p.BirthYear))
		say(kindPerson, "Grade", grade(q.Belt), grade(p.Belt))
		say(kindPerson, "Club", q.Club, p.Club)
		say(kindPerson, "Country", q.Country, p.Country)
		say(kindPerson, "Reg. Category", q.RegCategory, p.RegCategory)
		if renamed[q.Category] != p.Category {
			say(kindPerson, "Category", q.Category, p.Category)
		}
		say(kindWeight, "Weight", kilos(q.Weight), kilos(p.Weight))
		say(kindWeight, "Control", one(q.Deleted, ControlOK, ControlNOK), one(p.Deleted, ControlOK, ControlNOK))
		say(kindPerson, "Id", q.ID, p.ID)
		say(kindPerson, "Coach Id", q.CoachID, p.CoachID)
		say(kindPerson, "Seeding", some(q.Seeding), some(p.Seeding))
		say(kindPerson, "Club Seeding", some(q.ClubSeeding), some(p.ClubSeeding))
		gender := func(d int32) string {
			return map[string]string{"OK": "Male", "NOK": "Female"}[one(d, Male, Female)]
		}
		say(kindPerson, "Gender", gender(q.Deleted), gender(p.Deleted))
		say(kindPerson, "Hansoku-make", yes(q.Deleted&HansokuMake != 0), yes(p.Deleted&HansokuMake != 0))
		say(kindPerson, "Hide name", yes(q.Deleted&HideName != 0), yes(p.Deleted&HideName != 0))
		say(kindPerson, "Comment", strings.ReplaceAll(q.Comment, "#~", " / "), strings.ReplaceAll(p.Comment, "#~", " / "))
	}
	if len(before) > 0 { // no names: they are to be forgotten
		list = append(list, Entry{Kind: kindPerson, What: "deleted for good", Now: strconv.Itoa(len(before))})
	}
	return list
}

func categories(old, now *Data, redrawn []int32, skip map[int32]bool) (list, drawn []Entry) {
	before := map[int32]Category{}
	for _, k := range old.Categories {
		before[k.Index] = k
	}
	for _, k := range now.Categories {
		q, had := before[k.Index]
		delete(before, k.Index)
		e := Entry{Kind: kindCategory, About: k.Name, Mat: k.Mat}
		say := func(what, was, now string) {
			if was != now {
				e := e
				e.What, e.Was, e.Now = what, was, now
				list = append(list, e)
			}
		}
		if !had {
			skip[k.Index] = true
			e.What = "new"
			list = append(list, e)
			continue
		}
		say("Category", q.Name, k.Name)
		say("Tatami", some(q.Mat), some(k.Mat))
		say("Group", some(q.Group), some(k.Group))
		if q.System == k.System { // or the drawing has chosen it
			say("System", old.wish(q), now.wish(k))
		}
		say("Color", q.Color, k.Color)
		what := ""
		switch {
		case q.System == 0 && k.System != 0:
			what = "drawn"
		case q.System != 0 && k.System == 0:
			what = "the drawing was removed"
		case k.System != 0 && (slices.Contains(redrawn, k.Index) || q.System != k.System):
			what = "drawn again"
		}
		if what != "" {
			skip[k.Index] = true
			e.Kind, e.What = kindDrawing, what
			drawn = append(drawn, e)
		}
	}
	for _, i := range slices.Sorted(maps.Keys(before)) {
		skip[i] = true
		list = append(list, Entry{Kind: kindCategory, About: before[i].Name, What: "removed"})
	}
	return
}

func matches(old, now *Data, was, is book, skip map[int32]bool) (list []Entry) {
	before := make(map[fightID]fight, len(old.fights))
	for _, f := range old.fights {
		before[f.id()] = f
	}
	var moved []Entry
	order, told := map[int32]int{}, map[string]bool{}
	who, whoWas := is.teams(), was.teams()
	teams := map[fightID]fight{}
	for _, f := range now.fights {
		if is.cat(f.category) != nil && is.cat(f.category).Deleted&TeamEvent != 0 && f.sub() == 0 {
			teams[f.id()] = f
		}
	}
	for _, f := range now.fights {
		q, had := before[f.id()]
		if !had || f == q || skip[f.category&0xffff] || !is.onMat(f) {
			continue
		}
		e := Entry{About: is.name(f.category) + " (" + is.label(f) + ")", Mat: is.matOf(f), Kind: kindResult}
		names := []string{}
		raw, f := f, is.persons(who, f)
		for _, i := range []int32{f.blue, f.white} {
			if p := is.athlete(i); p != nil && i > realPerson {
				e.Who, names = append(e.Who, i), append(names, p.name())
			}
		}
		e.Name = strings.Join(names, " - ")
		if team := (fightID{f.event(), f.sub()}); f.sub() != 0 { // somebody else in a weight class, while the teams are the same
			for i, pair := range [][4]int32{{raw.blue, q.blue, teams[team].blue, before[team].blue}, {raw.white, q.white, teams[team].white, before[team].white}} {
				if pair[0] == pair[1] || pair[0] < realPerson || pair[1] < realPerson || pair[2] != pair[3] {
					continue
				}
				a, b := was.persons(whoWas, q), f
				old, next := was.athlete([]int32{a.blue, a.white}[i]), is.athlete([]int32{b.blue, b.white}[i])
				if old != nil && next != nil {
					list = append(list, Entry{Kind: e.Kind, Mat: e.Mat, About: e.About, Name: e.Name, Who: []int32{old.Index, next.Index}, What: "another competitor", Was: old.name(), Now: next.name()})
				}
			}
		}
		if f.blue > realPerson && f.white > realPerson {
			if a, b := was.told(q), is.told(f); a != b {
				e.What, e.Was, e.Now = "points", a, b
				list = append(list, e)
			}
		}
		for i, who := range []int32{f.blue, f.white} {
			ok, nok := int32(flagControl1OK), int32(flagControl1NOK)
			if i == 1 {
				ok, nok = flagControl2OK, flagControl2NOK
			}
			a, b, p := one(q.deleted, ok, nok), one(f.deleted, ok, nok), is.athlete(who)
			if who != []int32{q.blue, q.white}[i] || a == b || p == nil || told[strconv.Itoa(int(who))+b] { // the same control counts for the next matches too
				continue
			}
			told[strconv.Itoa(int(who))+b] = true
			list = append(list, Entry{Kind: kindJudogi, Who: []int32{who}, Name: p.name(), About: p.Category, What: "Judogi control", Was: a, Now: b})
		}
		e.Kind = kindOrder
		if (f.comment == isWaiting) != (q.comment == isWaiting) {
			e.What = map[bool]string{true: "delayed", false: "no longer delayed"}[f.comment == isWaiting]
			list = append(list, e)
		}
		switch a, b := was.matOf(q), is.matOf(f); {
		case a != b && (q.mat != 0 || f.mat != 0): // not when the whole category moves
			e.What, e.Was, e.Now = "Tatami", some(a), some(b)
			moved = append(moved, e)
		case (q.order != f.order || q.mat != f.mat) && !f.fought():
			order[b]++
		}
	}
	if len(moved) > mostOneByOne {
		moved = []Entry{{Kind: kindOrder, What: "matches moved to another tatami", Now: strconv.Itoa(len(moved))}}
	}
	list = append(list, moved...)
	for _, mat := range slices.Sorted(maps.Keys(order)) {
		list = append(list, Entry{Kind: kindOrder, Mat: mat, What: "the order of matches", Now: strconv.Itoa(order[mat])})
	}
	return list
}

// told is a result in one line: points, score and time.
func (b book) told(f fight) string {
	if !f.fought() && f.blueScore == 0 && f.whiteScore == 0 && f.seconds == 0 {
		return ""
	}
	k := b.name(f.category & 0xffff)
	s := fmt.Sprintf("%d-%d, %s - %s", f.bluePoints, f.whitePoints, b.boardText(f.blueScore, k), b.boardText(f.whiteScore, k))
	if f.seconds > 0 {
		s += ", " + clock(f.seconds)
	}
	return s
}

func settingsOf(old, now *Data) (list []Entry) {
	keys := map[string]bool{}
	for k := range old.Info {
		keys[k] = true
	}
	for k := range now.Info {
		keys[k] = true
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if a, b := old.Info[k], now.Info[k]; a != b {
			list = append(list, Entry{Kind: kindSettings, What: k, Was: a, Now: b})
		}
	}
	return list
}

func classesChanged(old, now []Class) (list []Entry) {
	type group struct {
		name  string
		flags int32
	}
	type kept struct {
		Class
		weights []string
	}
	read := func(all []Class) map[group]*kept {
		m := map[group]*kept{}
		for _, c := range all {
			g := group{c.Name, c.Flags & 3}
			if m[g] == nil {
				m[g] = &kept{Class: c}
			}
			m[g].weights = append(m[g].weights, strings.TrimPrefix(c.WeightText, "-"))
		}
		return m
	}
	a, b := read(old), read(now)
	all := maps.Clone(a)
	maps.Copy(all, b)
	for _, g := range slices.SortedFunc(maps.Keys(all), func(x, y group) int { return strings.Compare(x.name, y.name)*4 + int(x.flags-y.flags) }) {
		say := func(what, was, now string) {
			if was != now {
				list = append(list, Entry{Kind: kindSettings, About: g.name, What: what, Was: was, Now: now})
			}
		}
		p, q := a[g], b[g]
		switch {
		case p == nil:
			say("new", "", strings.Join(q.weights, " "))
			continue
		case q == nil:
			say("removed", strings.Join(p.weights, " "), "")
			continue
		}
		say("Highest age", some(p.Age), some(q.Age))
		say("Match time", clock(p.match), clock(q.match))
		say("Golden Score", clock(p.golden), clock(q.golden))
		say("Rep. time", clock(p.repechage), clock(q.repechage))
		say("Rest time", clock(p.rest), clock(q.rest))
		pins := func(t times) string { return fmt.Sprintf("%d/%d/%d", t.yuko, t.wazaari, t.ippon) }
		say("Pin times (IWYK)", pins(p.times), pins(q.times))
		say("Weight", strings.Join(p.weights, " "), strings.Join(q.weights, " "))
	}
	return list
}

// Differ tells which extra functions are turned on or off.
func (x Extras) Differ(now Extras) (list []Entry) {
	a, b := reflect.ValueOf(x), reflect.ValueOf(now)
	word := map[bool]string{true: "on", false: "off"}
	for i := range a.NumField() {
		if was, is := a.Field(i).Bool(), b.Field(i).Bool(); was != is {
			list = append(list, Entry{Kind: kindSettings, About: "Extra functions", What: a.Type().Field(i).Tag.Get("json"), Was: word[was], Now: word[is]})
		}
	}
	return list
}
