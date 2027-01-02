// SPDX-License-Identifier: GPL-3.0-or-later
// Follows src/followCloud.ts, src/follow.ts and src/guide.ts in CompDesk's program for the hall
// (https://github.com/rogasp/compdesk-hall), Copyright 2026 Roger Aspelin, GPL-3.0-or-later.

package shiai

// deviation D-79, all of this file

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

/* what is shown on the web while the competition goes on */

// What the audience sees of a child's name.
const (
	ChildFirst = "first"
	ChildFull  = "full"
	ChildNone  = "none"
)

const (
	// ChildAge is the lowest limit there is. The file has only the year of birth, so whoever turns 13 this year may
	// still be 12 and is a child the whole year.
	ChildAge   = 13
	youngAge   = 18 // CompDesk keeps nothing about these after a year
	firstYear  = 1900
	longest    = 200 // of a text
	mostOnMat  = 99
	mostTime   = 36000
	mostPoints = 100
	mostPlaces = 8 // as in the lists of our own web pages
)

// OnlineRules are what the organiser has chosen. The strictest one counts.
type OnlineRules struct {
	Children string
	ChildAge int32
	Limits   AgeLimits
}

// Online is the competition as CompDesk gets it: without number, weight, grade and year of birth, and with the names
// already shortened.
type Online struct {
	Name, Date string // as in the file
	Classes    []OnlineClass
	Mats       []OnlineMat
	All, Done  int // matches

	// deviation D-80: only for the standard pages, and only sent when CompDesk asks for it
	Venue    string
	Settings []GivenSetting
}

// OnlineClass is one category. Digest is another as soon as something in it is.
type OnlineClass struct {
	Class   int32
	Digest  string
	Content json.RawMessage
}

// OnlineMat is what comes on a mat.
type OnlineMat struct {
	Mat  int32        `json:"mat"`
	Next []OnlineNext `json:"next"`
}

// OnlineNext is a match to come.
type OnlineNext struct {
	Class  int32 `json:"class"`
	Number int32 `json:"number"`
}

type onlineContent struct {
	Class    int32           `json:"class"`
	Name     string          `json:"name"`
	Mat      int32           `json:"mat"`
	Group    int32           `json:"group"`
	System   int32           `json:"system"`
	Table    int32           `json:"table"`
	Count    int32           `json:"count"`
	ChildAge int32           `json:"childAge"`
	Athletes []onlinePerson  `json:"athletes"`
	Matches  []onlineMatch   `json:"matches"`
	Places   json.RawMessage `json:"places,omitempty"` // nothing: CompDesk works them out. null: we do not know them.
}

type onlinePerson struct {
	ID      int32  `json:"id"`
	First   string `json:"first"`
	Last    string `json:"last"`
	Club    string `json:"club"`
	Country string `json:"country"`
	Child   bool   `json:"child"`
	Young   bool   `json:"young"`
}

type onlineMatch struct {
	Number      int32       `json:"number"`
	First       *int32      `json:"first"` // nil: not known yet
	Second      *int32      `json:"second"`
	Winner      *int        `json:"winner"`
	Points      int32       `json:"points"`
	FirstScore  onlineScore `json:"firstScore"`
	SecondScore onlineScore `json:"secondScore"`
	Seconds     int32       `json:"seconds,omitempty"`
}

type onlineScore struct {
	Ippon   int32 `json:"ippon"`
	Wazaari int32 `json:"wazaAri"`
	Yuko    int32 `json:"yuko"`
	Shido   int32 `json:"shido"`
}

type onlinePlace struct {
	Place   int   `json:"place"`
	Athlete int32 `json:"athlete"`
}

func scoreOnline(x int32) onlineScore {
	return onlineScore{x >> 16 & 15, x >> 12 & 15, x >> 8 & 15, x & 15}
}

// Same tells which competition this is, to know it again when the file is opened another time.
func (c *Contest) Same() (name, date string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data.Info["Competition"], c.data.Info["Date"]
}

var (
	yearFirst = regexp.MustCompile(`^\s*(\d{4})-(\d{1,2})-(\d{1,2})`)
	yearLast  = regexp.MustCompile(`^\s*(\d{1,2})[./](\d{1,2})[./](\d{4})`)
)

// DayOf reads a date in the usual ways to write one. Empty when it is not one of them.
func DayOf(date string) string {
	y, m, d := "", "", ""
	if p := yearFirst.FindStringSubmatch(date); p != nil {
		y, m, d = p[1], p[2], p[3]
	} else if p := yearLast.FindStringSubmatch(date); p != nil {
		d, m, y = p[1], p[2], p[3]
	}
	t, err := time.Parse("2006-1-2", y+"-"+strings.TrimPrefix(m, "0")+"-"+strings.TrimPrefix(d, "0"))
	if err != nil {
		return ""
	}
	return t.Format(time.DateOnly)
}

// Online is a copy of what may be shown, made in one moment.
func (c *Contest) Online(r OnlineRules) Online {
	p := c.printer(Look{})
	now := int32(p.now.Year()) //nolint:gosec // a year
	year := now
	if day := DayOf(p.Info["Date"]); day != "" {
		y, _ := strconv.Atoi(day[:4])
		year = int32(y) //nolint:gosec // four digits
	}
	r.ChildAge = max(r.ChildAge, ChildAge)
	x := Online{Name: p.Info["Competition"], Date: p.Info["Date"], Classes: []OnlineClass{}, Mats: []OnlineMat{}}

	entered, fights := map[string][]int32{}, map[int32][]fight{}
	for _, a := range p.People {
		if here(a) && a.Visible != 0 {
			entered[a.Category] = append(entered[a.Category], a.Index)
		}
	}
	for _, f := range p.fights { // those of a team event have more bits, and are not shown
		if f.deleted&Deleted == 0 {
			fights[f.category] = append(fights[f.category], f)
		}
	}
	shown := map[int32]bool{}
	all := slices.Clone(p.Categories)
	slices.SortFunc(all, func(a, b Category) int { return cmp.Compare(a.Index, b.Index) })
	for _, k := range all {
		// A category under the limit is not even mentioned, as in hide.
		age := p.rules.ageOf(k.Name)
		if !isCategory(k.Name) || k.Deleted&(Team|TeamEvent) != 0 || r.Limits.Category > 0 && age != 0 && age+1 < r.Limits.Category {
			continue
		}
		shown[k.Index] = true
		o := onlineContent{Class: k.Index, Name: short(k.Name), Mat: min(max(k.Mat, 0), mostOnMat), Group: k.Group, System: k.System, Table: k.Table,
			Count: k.Count, ChildAge: r.ChildAge, Athletes: []onlinePerson{}, Matches: []onlineMatch{}, Places: p.placesOnline(k)}
		if k.System == systemCustom { // the number of the system is of no use where the system is not
			o.Table = 0
		}
		own := fights[k.Index]
		slices.SortFunc(own, func(a, b fight) int { return cmp.Compare(a.number, b.number) })
		who := slices.Clone(entered[k.Name])
		known := func(index int32) *int32 {
			// An empty place is not the same as one that is not decided yet: a match with one is never fought.
			if a := p.athlete(index); index != bye && (a == nil || !here(*a)) {
				return nil
			}
			return &index
		}
		for _, f := range own {
			m := onlineMatch{Number: f.number, First: known(f.blue), Second: known(f.white), Points: min(max(f.bluePoints, f.whitePoints, 0), mostPoints),
				FirstScore: scoreOnline(f.blueScore), SecondScore: scoreOnline(f.whiteScore)}
			if w := f.winner(); w != 0 {
				m.Winner = &w
				if f.seconds > 0 && f.seconds <= mostTime {
					m.Seconds = f.seconds
				}
			}
			if f.blue != bye && f.white != bye {
				x.All++
				if m.Winner != nil {
					x.Done++
				}
			}
			for _, one := range []*int32{m.First, m.Second} {
				if one != nil && *one != bye {
					who = append(who, *one)
				}
			}
			o.Matches = append(o.Matches, m)
		}
		slices.Sort(who)
		for _, index := range slices.Compact(who) {
			if a := p.athlete(index); a != nil {
				o.Athletes = append(o.Athletes, onlineName(*a, r, year, now))
			}
		}
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		_ = e.Encode(o) // numbers and texts
		sum := sha256.Sum256(b.Bytes())
		x.Classes = append(x.Classes, OnlineClass{k.Index, hex.EncodeToString(sum[:16]), bytes.TrimSpace(b.Bytes())})
	}
	for mat := int32(1); mat <= min(p.mats, mostOnMat); mat++ {
		m := OnlineMat{mat, []OnlineNext{}}
		for _, n := range p.order[mat] {
			if len(m.Next) < nextShown && shown[n.category] {
				m.Next = append(m.Next, OnlineNext{n.category, n.number})
			}
		}
		x.Mats = append(x.Mats, m)
	}
	x.Venue, x.Settings = short(p.place), p.settings(slices.DeleteFunc(all, func(k Category) bool { return !shown[k.Index] }))
	return x
}

// onlineName is an athlete with no more than may be shown. An age that is not known is taken for a child's: a name can be
// shown later, not taken back.
func onlineName(a Person, r OnlineRules, year, now int32) onlinePerson {
	under := func(age int32) bool { return a.BirthYear < firstYear || year-a.BirthYear <= age }
	o := onlinePerson{ID: a.Index, Child: under(r.ChildAge), Young: under(youngAge)}
	// The limit of the web pages on the own computer, but here it also takes those without a year of birth.
	if a.Deleted&HideName != 0 || r.Limits.Name > 0 && (a.BirthYear < firstYear || min(year, now)-a.BirthYear < r.Limits.Name) {
		return o
	}
	o.Club, o.Country = short(a.Club), short(a.Country)
	if !o.Child || r.Children == ChildFull {
		o.First, o.Last = short(strings.TrimSpace(a.First)), short(strings.TrimSpace(a.Last))
	} else if r.Children == ChildFirst {
		o.First = short(strings.TrimSpace(a.First))
	}
	return o
}

// placesOnline are the places as our own lists have them. CompDesk knows the brackets, but not what decides a pool.
func (p *printer) placesOnline(k Category) json.RawMessage {
	pool := k.System == systemPool || k.System == systemBestOf3 || k.System == systemTwoPools2
	if k.Deleted&(Team|TeamEvent) != 0 || !k.ours() {
		if pool {
			return json.RawMessage("null")
		}
		return nil
	}
	list := []onlinePlace{}
	ends := p.book.results(k)
	if p.ranked(k) == nil { // as on the sheet, which also has those who were both out
		ends = p.book.order(k)
	}
	for i, o := range ends {
		if p.athlete(o.Who) != nil && i < mostPlaces {
			list = append(list, onlinePlace{o.Place, o.Who})
		}
	}
	// Before the final is fought our lists have nobody. CompDesk shows a bronze as soon as it is won.
	if len(list) == 0 && !pool {
		return nil
	}
	b, _ := json.Marshal(list)
	return b
}

// short is what the database behind CompDesk can keep. It counts as JavaScript does.
func short(s string) string {
	u := utf16.Encode([]rune(strings.ReplaceAll(strings.ToValidUTF8(s, "\uFFFD"), "\x00", "")))
	if len(u) <= longest {
		return string(utf16.Decode(u))
	}
	u = u[:longest]
	if utf16.IsSurrogate(rune(u[longest-1])) && u[longest-1] < 0xdc00 { // half a letter
		u = u[:longest-1]
	}
	return string(utf16.Decode(u))
}
