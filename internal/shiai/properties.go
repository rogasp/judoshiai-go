// SPDX-License-Identifier: GPL-3.0-or-later
// Follows properties.c and set-categories.c in judoshiai/, see NOTICE.

package shiai

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

/* the properties of the competition */

// Properties is what the window with the properties shows.
type Properties struct {
	General
	Info     map[string]string `json:"info"` // every setting that can be changed, as it is now
	Systems  []Wanted          `json:"systems"`
	People   int               `json:"people"`
	Weighed  int               `json:"weighed"`
	Standard string            `json:"standard"` // the colours that Initialize gives
}

var (
	dateFormats = strings.Fields("%Y-%M-%D %d.%m.%Y %D.%M.%Y %D.%M.%y %d.%m.%y %D/%M/%Y %M/%D/%Y %Y/%M/%D %Y/%D/%M")
	winValues   = strings.Fields("200 20 2 0 14 10 1 18 16 12 8 6 4") // twice what is shown, for the halves
	yesOrNo     = strings.Fields(`WinNeededForMedal SeededToFixedPlaces SeededDontGetAutomaticByes UseFirstPlacesOnly GoldenScoreWinGives1Point
		Rules2017 Rules2018 Rules2025 UseConf2 DPool2CarriedForwardPoints TwoPoolBronzes Resolve3WayTiesByScoreType
		Resolve3WayTiesByTime Resolve3WayTiesByWeights TieBreakerDetected MixPoolMatchesIntoRounds SwitchGis KeepLosersPoints
		ExtraMatchInTeamsPointsTie IgnorePointsInTeamEvent SkipUnnecessaryMatches ExtraMatchGoldenScore ExtraMatchIfOneCompMissing`)
	winItems = strings.Fields("IpponValue WazaariValue YukoValue HanteiValue IpponValue2 WazaariValue2 YukoValue2 HanteiValue2")
	ruleYear = strings.Fields("Rules2017 Rules2018 Rules2025")
)

const (
	mostGrades  = 64
	mostColours = 42
	mostInfo    = 1023 // bytes, of the names of the grades together
	gisDrawn    = "'Switch gis in Best of 3 draws:' can only be changed if 'Best of 3' draw(s) don't exist."
)

var defaultCat = regexp.MustCompile(`^DefaultCat[1-6]$`)

// setting is how a value that came from a screen is written to the file. Nothing else can be set.
func (c *Contest) setting(item, value string) (string, bool) {
	switch {
	case item == "Competition" || item == "Place":
		return clean(value, 200), true
	case item == "Time":
		return clean(value, 40), true
	case item == "Date":
		_, err := time.Parse(time.DateOnly, value)
		return value, value == "" || err == nil
	case item == "NumTatamis":
		n, err := strconv.Atoi(value)
		return strconv.Itoa(n), err == nil && n >= 1 && n <= mostMats
	case slices.Contains(yesOrNo, item):
		return value, value == "0" || value == "1"
	case slices.Contains(winItems, item):
		return value, slices.Contains(winValues, value)
	case item == "DateFormat":
		return value, slices.Contains(dateFormats, value)
	case item == "CatOpts":
		all := strings.Split(value, ";")
		for _, o := range all {
			v, err := strconv.Atoi(o)
			if err != nil || v != 0 && (v&3 != 1 && v&3 != 2 || !slices.Contains(slices.Collect(maps.Values(forGroup)), v>>2)) {
				return "", false
			}
		}
		return value, len(all) == 4
	case defaultCat.MatchString(item):
		var n [5]int32
		f := strings.Fields(value)
		if len(f) != len(n) {
			return "", false
		}
		for i := range f {
			v, err := strconv.ParseInt(f[i], 10, 32)
			if err != nil || i < 4 && (v < 0 || v > 100000) {
				return "", false
			}
			n[i] = int32(v)
		}
		known := slices.ContainsFunc(c.data.wanted(c.draw), func(w Wanted) bool {
			return w.Number == n[3] && (n[3] != wantCustom || w.Table == n[4])
		})
		return strings.Join(f, " "), known
	case item == "GradeNames":
		all := strings.Split(clean(value, mostInfo), ";")
		for len(all) < mostGrades {
			all = append(all, "")
		}
		for i := range all {
			all[i] = strings.TrimSpace(all[i])
		}
		value = strings.Join(all, ";")
		return value, len(all) == mostGrades && len(value) <= mostInfo
	case item == "Colors":
		all := strings.Split(strings.TrimSuffix(value, ";"), ";")
		for i := range all {
			v, err := strconv.ParseUint(all[i], 10, 24)
			if err != nil {
				return "", false
			}
			if v == 0 { // JudoShiai reads 0 as white, so black is almost black (deviation D-141)
				all[i] = "1"
			}
		}
		return strings.Join(all, ";") + ";", len(all) == mostColours
	}
	return "", false
}

func editable() []string {
	all := slices.Concat(yesOrNo, winItems, []string{"DateFormat", "CatOpts", "GradeNames", "Colors"})
	for i := range 6 {
		all = append(all, fmt.Sprintf("DefaultCat%d", i+1))
	}
	return all
}

// Properties as they are now.
func (c *Contest) Properties() Properties {
	p := Properties{General: c.General(), Info: map[string]string{}}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, item := range editable() {
		p.Info[item] = c.data.info(c.draw, item)
		if slices.Contains(yesOrNo, item) {
			p.Info[item] = map[bool]string{true: "1", false: "0"}[c.book().is(item)]
		}
	}
	if p.Info["DateFormat"] == "" {
		p.Info["DateFormat"] = dateFormats[0]
	}
	p.Systems = c.data.wanted(c.draw)
	for _, k := range c.data.People {
		if here(k) && k.Visible != 0 {
			p.People++
			if k.Weight != 0 {
				p.Weighed++
			}
		}
	}
	for _, i := range defaults.Systems[c.draw].Info {
		if i[0] == "Colors" {
			p.Standard = i[1]
		}
	}
	return p
}

// Preset is what Apply fills the window with: the rules of a drawing system. Nothing is saved until OK, so Cancel
// takes it back (deviation D-137).
func (c *Contest) Preset(draw int) (map[string]string, error) {
	if draw < 0 || draw >= len(Systems) {
		return nil, Problem{"No such system", ""}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	info := c.reset(draw)
	maps.DeleteFunc(info, func(item, _ string) bool { return !slices.Contains(editable(), item) })
	return info, nil
}

func (c *Contest) bestOf3Drawn() bool {
	return slices.ContainsFunc(c.data.fights, func(f fight) bool {
		k := c.book().cat(f.category)
		return k != nil && k.System == systemBestOf3
	})
}

// settings checks what a screen wants to change. Only what was changed there comes (deviation D-140). The text is
// something to say about it, though the rest is saved.
func (c *Contest) settings(from map[string]string) (info map[string]string, said string, err error) {
	info = map[string]string{}
	for item, value := range from {
		v, ok := c.setting(item, value)
		switch {
		case !ok && item == "Date":
			return nil, "", Problem{"The date is not right", ""}
		case !ok && item == "NumTatamis":
			return nil, "", Problem{"The number of mats is not right", ""}
		case !ok:
			return nil, "", Problem{"Not a value that can be used", item}
		}
		if item == "SwitchGis" && number(v) != c.book().number(item) && c.bestOf3Drawn() {
			said = gisDrawn
			continue
		}
		info[item] = v
	}
	// One year of rules counts. Two screens may have chosen one each.
	for _, chosen := range ruleYear {
		if info[chosen] == "1" {
			for _, other := range ruleYear {
				if other != chosen {
					info[other] = "0"
				}
			}
			break
		}
	}
	return info, said, nil
}

// SetProperties saves what was changed. system is given when the rules shall be those of another drawing system:
// Initialize, Reset to, Apply. The text is something to say about it, though the rest is saved.
func (c *Contest) SetProperties(system *int, changed map[string]string) (said string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return "", err
	}
	info := map[string]string{}
	if system != nil {
		if *system < 0 || *system >= len(Systems) {
			return "", Problem{"No such system", ""}
		}
		info = c.reset(*system)
	}
	given, said, err := c.settings(changed)
	if err != nil {
		return "", err
	}
	maps.Copy(info, given)
	if c.data.Info["DateFormat"] == "" && info["DateFormat"] == "" { // the first in the list, as after OK in JudoShiai
		info["DateFormat"] = dateFormats[0]
	}
	if err := c.save(Change{Info: info}); err != nil {
		return "", err
	}
	if system != nil {
		c.draw = *system
	}
	return said, c.reorder() // the rules may have changed the matches
}

/* the ages and weights */

// Age is an age group with its weights, as in the windows.
type Age struct {
	Name    string      `json:"name"`
	Women   bool        `json:"women"`
	Age     int32       `json:"age"`
	Match   int32       `json:"match"`
	Golden  int32       `json:"golden"`
	Rest    int32       `json:"rest"`
	Rep     int32       `json:"rep"`
	Pins    [4]int32    `json:"pins"` // ippon, waza-ari, yuko, koka
	Layout  string      `json:"layout"`
	Options int32       `json:"options"` // a bit for each of the four exceptions
	Weights []AgeWeight `json:"weights"`
}

// AgeWeight is the highest weight of a category, in grams, and how it is written.
type AgeWeight struct {
	Weight int32  `json:"g"`
	Text   string `json:"t"`
}

// AgeKey is what an age group is known by.
type AgeKey struct {
	Name  string `json:"name"`
	Women bool   `json:"women"`
}

// AgeChange is an age group that somebody changed, added or took away.
type AgeChange struct {
	Was *AgeKey `json:"was"`
	Now *Age    `json:"now"`
}

// Ages are all of them.
type Ages struct {
	Ages    []Age  `json:"ages"`
	Options string `json:"options"`
	At      int    `json:"at"`              // the one of the category asked for, or -1
	Group   string `json:"group"`           // the name of its age group
	Teams   *Age   `json:"teams,omitempty"` // what a category with teams has when it is new
}

const (
	mostAges    = 16 // of men, and of women
	mostWeights = 16
	// What there is room for in JudoShiai, in bytes (deviation D-139).
	ageText, weightText, layoutText = 21, 15, 7
)

func (g ageGroup) shown() Age {
	a := Age{Name: g.name, Women: g.flags&female != 0, Age: g.age, Match: g.match, Golden: g.golden, Rest: g.rest, Rep: g.repechage,
		Pins: [4]int32{g.ippon, g.wazaari, g.yuko, g.koka}, Layout: g.layout, Options: g.flags >> 2 & 15}
	for _, w := range g.weights {
		a.Weights = append(a.Weights, AgeWeight{w.weight, w.text})
	}
	return a
}

// Ages are the age groups, and the one that a category belongs to.
func (c *Contest) Ages(category int32) Ages {
	c.mu.Lock()
	defer c.mu.Unlock()
	a := Ages{Ages: []Age{}, Options: c.data.info(c.draw, "CatOpts"), At: -1}
	for _, g := range c.rules {
		a.Ages = append(a.Ages, g.shown())
	}
	if k := c.book().cat(category); k != nil {
		a.At, a.Group = c.rules.group(k.Name), k.Name
		if at := strings.LastIndexByte(k.Name, '-'); at >= 0 {
			a.Group = k.Name[:at]
		} else if at := strings.LastIndexByte(k.Name, '+'); at >= 0 {
			a.Group = k.Name[:at]
		}
		if k.Deleted&TeamEvent != 0 && a.At < 0 {
			fresh := freshTeams(a.Group)
			a.Teams = &fresh
		}
	}
	return a
}

// rows are how an age group is written. One without an age, or without weights, has none: that is how it is taken away.
func (a Age) rows() ([][]any, error) {
	a.Name, a.Layout = clean(a.Name, 30), strings.TrimSpace(clean(a.Layout, layoutText))
	if len(a.Name) > ageText || len(a.Layout) > layoutText {
		return nil, Problem{"The name is too long", a.Name}
	}
	for _, n := range []int32{a.Match, a.Golden, a.Rest, a.Rep} {
		if n < 0 || n > 999 {
			return nil, Problem{"The time is not right", a.Name}
		}
	}
	for _, n := range a.Pins {
		if n < 0 || n > 99 {
			return nil, Problem{"The time is not right", a.Name}
		}
	}
	if a.Age < 0 || a.Age > 9999 || len(a.Weights) > mostWeights {
		return nil, Problem{"Not a value that can be used", a.Name}
	}
	flags := int32(male)
	if a.Women {
		flags = female
	}
	flags |= a.Options & 15 << 2
	var all [][]any
	for _, w := range a.Weights {
		w.Text = strings.TrimSpace(clean(w.Text, 12))
		if w.Weight < 0 || w.Weight > 100000000 || len(w.Text) > weightText {
			return nil, Problem{"Not a value that can be used", a.Name}
		}
		if a.Age != 0 && w.Weight != 0 {
			all = append(all, []any{a.Age, a.Name, flags, w.Weight, w.Text, a.Match, a.Pins[3], a.Pins[2], a.Pins[1], a.Pins[0], a.Rest, a.Golden, a.Rep, a.Layout})
		}
	}
	return all, nil
}

// SetAges saves the age groups that were changed, and the four exceptions when they are given. The others stay, also those
// that somebody else changed meanwhile (deviation D-140). Men and women can have the same age text: only the ones that were
// changed are written (deviation D-136). alone is the window of one category: there it is an error to take the place of another.
func (c *Contest) SetAges(changes []AgeChange, options *string, alone bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	n := Change{}
	if options != nil {
		v, ok := c.setting("CatOpts", *options)
		if !ok {
			return Problem{"Not a value that can be used", ""}
		}
		n.Info = map[string]string{"CatOpts": v}
	}
	// Where each of them stands now, before any of them gets the name of another.
	var all []*Age
	for _, g := range c.rules {
		a := g.shown()
		all = append(all, &a)
	}
	where := func(k AgeKey) int {
		return slices.IndexFunc(all, func(a *Age) bool { return a != nil && a.Name == k.Name && a.Women == k.Women })
	}
	at := make([]int, len(changes))
	for i, ch := range changes {
		if at[i] = -1; ch.Was != nil {
			at[i] = where(*ch.Was)
		}
	}
	for i, ch := range changes {
		if alone && ch.Now != nil {
			if o := where(AgeKey{ch.Now.Name, ch.Now.Women}); o >= 0 && o != at[i] {
				return Problem{"already exists!", ch.Now.Name}
			}
		}
		if at[i] >= 0 {
			all[at[i]] = ch.Now
		} else if ch.Now != nil {
			all = append(all, ch.Now)
		}
	}
	count := map[bool]int{}
	for _, a := range all {
		if a == nil {
			continue
		}
		rows, err := a.rows()
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			if count[a.Women]++; count[a.Women] > mostAges {
				return Problem{"No room for more age groups", ""}
			}
		}
		n.Classes = append(n.Classes, rows...)
	}
	if len(n.Classes) < 2 { // too few for JudoShiai, which takes the standard ones
		n.Classes = classesOf(c.draw, func(item string) string { return c.data.info(c.draw, item) })
	}
	if err := c.save(n); err != nil {
		return err
	}
	return c.reorder() // the clocks get the new times. From the window of one category too (deviation D-138)
}

/* the colours */

var colour = regexp.MustCompile(`^rgb\((\d{1,3}),(\d{1,3}),(\d{1,3})\)$`)

// shade is the colour of a category, as a page wants it. Anything else in the file is white.
func (k Category) shade() string {
	m := colour.FindStringSubmatch(strings.ReplaceAll(k.Color, " ", ""))
	if m == nil {
		return "#ffffff"
	}
	s := "#"
	for _, v := range m[1:] {
		s += fmt.Sprintf("%02x", min(number(v), 255))
	}
	return s
}

// palette is every colour of the competition.
func (d *Data) palette(draw int) []string {
	given, all := strings.Split(d.info(draw, "Colors"), ";"), make([]string, mostColours)
	for i := range all {
		v := uint64(0)
		if i < len(given) {
			v, _ = strconv.ParseUint(given[i], 10, 24)
		}
		if v == 0 {
			v = 0xffffff
		}
		all[i] = fmt.Sprintf("#%06x", v)
	}
	return all
}

const categoryColours = 16

func rgb(hex string) (string, bool) {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil || len(hex) != 7 || hex[0] != '#' {
		return "", false
	}
	return fmt.Sprintf("rgb(%d,%d,%d)", v>>16&255, v>>8&255, v&255), true
}

// Paint gives categories a colour. Without a colour all of them get one of their own, in the order of the list.
func (c *Contest) Paint(list []int32, hex string) error {
	order := c.List().Categories
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return err
	}
	n, p := Change{}, c.data.palette(c.draw)
	give := func(i int32, hex string) bool {
		to, ok := rgb(hex)
		if k := c.book().cat(i); ok && k != nil && k.Color != to {
			now := *k
			now.Color = to
			n.UpdateCat = append(n.UpdateCat, now)
		}
		return ok
	}
	if hex == "" {
		for i, k := range order {
			give(k.Index, p[i%categoryColours])
		}
	} else {
		for _, i := range list {
			if !give(i, hex) {
				return Problem{"Not a value that can be used", hex}
			}
		}
	}
	return c.save(n)
}
