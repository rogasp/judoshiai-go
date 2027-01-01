// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

type onlineRead struct {
	Name     string
	Athletes []struct {
		ID                         int32
		First, Last, Club, Country string
		Child, Young               bool
	}
	Matches []struct {
		Number        int32
		First, Second *int32
		Winner        *int
	}
	Places *[]struct {
		Place   int
		Athlete int32
	}
}

func readOnline(t *testing.T, x Online) map[int32]onlineRead {
	t.Helper()
	all := map[int32]onlineRead{}
	for _, c := range x.Classes {
		var r onlineRead
		ok(t, json.Unmarshal(c.Content, &r))
		all[c.Class] = r
	}
	return all
}

func onlineDay(t *testing.T) *Contest {
	t.Helper()
	c := copied(t, "day2.shi")
	c.now = func() time.Time { return time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC) }
	c.data.Info["Date"] = "2026-12-31"
	return c
}

// What is never to leave the computer is looked for in all of it.
func TestOnlineHasNoMore(t *testing.T) {
	c := onlineDay(t)
	for i := range c.data.People {
		p := &c.data.People[i]
		p.ID, p.Comment, p.CoachID, p.Weight, p.Belt, p.BirthYear, p.Seeding = "SECRETID", "SECRETCOMMENT", "SECRETCOACH", 77123, 7, 1987, 65432
	}
	b, err := json.Marshal(c.Online(OnlineRules{Children: ChildFull}))
	ok(t, err)
	for _, bad := range []string{"SECRET", "77123", "1987", "65432", "belt", "grade", "weight", "birth", "null,\"mats\""} {
		if strings.Contains(strings.ToLower(string(b)), strings.ToLower(bad)) {
			t.Errorf("%q is in what is sent", bad)
		}
	}
}

func TestOnlineNames(t *testing.T) {
	for _, one := range []struct {
		name        string
		born, limit int32
		children    string
		age         int32
		hidden      bool
		first, last string
		child       bool
	}{
		{"grown", 2000, 0, ChildFirst, 13, false, "Åsa", "Öberg", false},
		{"turns 13 this year", 2013, 0, ChildFirst, 13, false, "Åsa", "", true},
		{"turns 14 this year", 2012, 0, ChildFirst, 13, false, "Åsa", "Öberg", false},
		{"no year", 0, 0, ChildFirst, 13, false, "Åsa", "", true},
		{"no year, no name", 0, 0, ChildNone, 13, false, "", "", true},
		{"child, whole name", 2015, 0, ChildFull, 13, false, "Åsa", "Öberg", true},
		{"higher age at CompDesk", 2010, 0, ChildFirst, 17, false, "Åsa", "", true},
		{"a lower age than ours is not used", 2014, 0, ChildFirst, 5, false, "Åsa", "", true},
		{"hidden", 1990, 0, ChildFull, 13, true, "", "", false},
		{"under the limit here", 2009, 18, ChildFull, 13, false, "", "", false},
		{"at the limit here", 2008, 18, ChildFull, 13, false, "Åsa", "Öberg", false},
		{"no year with a limit here", 0, 12, ChildFull, 13, false, "", "", true},
	} {
		t.Run(one.name, func(t *testing.T) {
			a := Person{Index: 12, First: "Åsa ", Last: " Öberg", Club: "Testbyns Judo", Country: "SWE", BirthYear: one.born}
			if one.hidden {
				a.Deleted = HideName
			}
			got := onlineName(a, OnlineRules{one.children, max(one.age, ChildAge), AgeLimits{Name: one.limit}}, 2026, 2026)
			if got.First != one.first || got.Last != one.last || got.Child != one.child || (got.Club == "") != (one.first == "" && one.children != ChildNone) {
				t.Errorf("%+v", got)
			}
		})
	}
	// On New Year's Day the competition of the day before is still from last year, and the other way round.
	if got := onlineName(Person{First: "Åsa", Last: "Öberg", BirthYear: 2013}, OnlineRules{ChildFirst, 13, AgeLimits{}}, 2026, 2027); !got.Child {
		t.Error("the year of the competition counts")
	}
}

func TestOnlineHidesCategories(t *testing.T) {
	c := onlineDay(t)
	all := c.Online(OnlineRules{Children: ChildFirst})
	if len(all.Classes) == 0 || all.All == 0 {
		t.Fatal("nothing")
	}
	x := c.Online(OnlineRules{Children: ChildFirst, Limits: AgeLimits{Category: 200}})
	for _, k := range x.Classes {
		if age := c.rules.ageOf(readOnline(t, x)[k.Class].Name); age != 0 {
			t.Errorf("%d is there with age %d", k.Class, age)
		}
	}
	for _, m := range x.Mats {
		for _, n := range m.Next {
			if !slices.ContainsFunc(x.Classes, func(k OnlineClass) bool { return k.Class == n.Class }) {
				t.Error("a hidden category is among the next matches")
			}
		}
	}
	// None left is not the same as not known.
	for i := range c.data.Categories {
		c.data.Categories[i].Name = "?"
	}
	b, err := json.Marshal(c.Online(OnlineRules{}).Classes)
	ok(t, err)
	if string(b) != "[]" {
		t.Errorf("%s", b)
	}
}

// The digest is another when something is, and only then.
func TestOnlineDigest(t *testing.T) {
	c := onlineDay(t)
	a, b := c.Online(OnlineRules{Children: ChildFirst}), c.Online(OnlineRules{Children: ChildFirst})
	for i := range a.Classes {
		if a.Classes[i].Digest != b.Classes[i].Digest || len(a.Classes[i].Digest) != 32 {
			t.Fatal("the same is not the same")
		}
	}
	for i := range c.data.People {
		c.data.People[i].Weight += 100 // not sent
	}
	for i, k := range c.Online(OnlineRules{Children: ChildFirst}).Classes {
		if k.Digest != a.Classes[i].Digest {
			t.Fatal("a weight changed what is sent")
		}
	}
}

// The places are those of our own lists, for every category.
func TestOnlinePlaces(t *testing.T) {
	for _, file := range []string{"day0.shi", "day1.shi", "day2.shi", "out1.shi", "edge.shi", "pools.shi"} {
		c := copied(t, file)
		// Fight everything that is left, so that there are places.
		for range 2000 {
			var f *fight
			for i := range c.data.fights {
				if x := &c.data.fights[i]; x.deleted&Deleted == 0 && !x.fought() && x.blue >= realPerson && x.white >= realPerson && !c.book().out(x.blue) && !c.book().out(x.white) {
					f = x
					break
				}
			}
			if f == nil {
				break
			}
			if err := c.SetPoints(f.category, f.number, f.number%3 != 0, 10); err != nil {
				t.Fatal(err)
			}
		}
		online, seen := readOnline(t, c.Online(OnlineRules{Children: ChildFull})), 0
		p := c.printer(Look{})
		s := &site{printer: p, place: map[int32]int{}, ends: map[int32][]SheetEnd{}}
		s.results()
		for _, k := range s.shown {
			x, want := online[k.Index], s.ends[k.Index]
			if len(want) == 0 {
				if x.Places != nil && len(*x.Places) > 0 {
					t.Errorf("%s %s has places", file, k.Name)
				}
				continue
			}
			if x.Places == nil || len(*x.Places) != len(want) {
				t.Errorf("%s %s: %v, not %v", file, k.Name, x.Places, want)
				continue
			}
			for i, o := range *x.Places {
				if o.Place != want[i].Place || o.Athlete != want[i].Who {
					t.Errorf("%s %s: %v, not %v", file, k.Name, *x.Places, want)
				}
			}
			seen++
		}
		t.Log(file, seen)
	}
}

func TestShort(t *testing.T) {
	if got := short("a\x00b\xff" + strings.Repeat("x", 195) + "😀😀"); len([]rune(got)) != 199 || strings.ContainsRune(got, 0) || !strings.HasSuffix(got, "x😀") {
		t.Errorf("%q", got)
	}
	for in, want := range map[string]string{"2026-12-31": "2026-12-31", "31.1.2026": "2026-01-31", " 05/06/2026": "2026-06-05", "2026-02-30": "", "": "", "soon": ""} {
		if got := DayOf(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
