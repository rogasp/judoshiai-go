// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"judoshiaigo/internal/wire"
)

func set(c *Contest, g General, system *int) error {
	_, err := c.SetProperties(system, map[string]string{"Competition": g.Name, "Date": g.Date, "Place": g.Place, "Time": g.Time, "NumTatamis": strconv.Itoa(int(g.Mats))})
	return err
}

func TestProperties(t *testing.T) {
	c := copied(t, "ended.shi")
	all := c.Properties()
	if len(all.Info) != len(editable()) || all.People == 0 || all.Standard == "" {
		t.Error(all)
	}
	// Whatever is shown can be saved again, and is then the same.
	for item, v := range all.Info {
		if v == "" && (strings.HasPrefix(item, "DefaultCat") || item == "CatOpts" || item == "Colors") {
			continue
		}
		if _, ok := c.setting(item, v); !ok {
			t.Errorf("%s=%q cannot be saved", item, v)
		}
	}
	for item, v := range map[string]string{"IpponValue": "15", "Rules2018": "2", "DateFormat": "%Y", "Anything": "1", "JudoShiai": "x",
		"DefaultCat1": "0 2 2 99 0", "DefaultCat7": "0 2 2 1 0", "CatOpts": "4;0;0;0", "Colors": "1;2", "GradeNames": strings.Repeat(";", 64)} {
		_, err := c.SetProperties(nil, map[string]string{item: v})
		said(t, err, "Not a value that can be used")
	}
	// Two screens change different things.
	_, err := c.SetProperties(nil, map[string]string{"IpponValue": "20"})
	ok(t, err)
	_, err = c.SetProperties(nil, map[string]string{"Place": "Hallen"})
	ok(t, err)
	if p := c.Properties(); p.Info["IpponValue"] != "20" || p.Place != "Hallen" || p.Name != all.Name {
		t.Error(p)
	}
	// One year of rules.
	_, err = c.SetProperties(nil, map[string]string{"Rules2018": "1"})
	ok(t, err)
	if i := c.Properties().Info; i["Rules2017"]+i["Rules2018"]+i["Rules2025"] != "010" {
		t.Error("two years of rules")
	}
	// What Apply shows is not saved.
	was := c.Properties()
	if p, err := c.Preset(drawFinnish); err != nil || p["DefaultCat4"] != "0 8 0 3 0" {
		t.Error(p, err)
	}
	if !reflect.DeepEqual(c.Properties(), was) {
		t.Error("saved before OK")
	}
	// A drawn best of three keeps its sides, the rest is saved.
	c.data.Categories = append(c.data.Categories, Category{Index: 10099, Name: "Z", System: systemBestOf3})
	c.data.fights = append(c.data.fights, fight{category: 10099, number: 1})
	now := was.Info["SwitchGis"]
	text, err := c.SetProperties(nil, map[string]string{"SwitchGis": map[string]string{"1": "0", "0": "1"}[now], "Time": "9"})
	ok(t, err)
	if p := c.Properties(); text != gisDrawn || p.Info["SwitchGis"] != now || p.Time != "9" {
		t.Error(text, p.Info["SwitchGis"], p.Time)
	}
}

func TestAges(t *testing.T) {
	c := copied(t, "ended.shi")
	all := c.Ages(0)
	old := slices.Clone(c.data.Classes)
	// Everything written again is the same.
	var same []AgeChange
	for _, a := range all.Ages {
		same = append(same, AgeChange{&AgeKey{a.Name, a.Women}, &a})
	}
	ok(t, c.SetAges(same, nil, false))
	if !reflect.DeepEqual(c.data.Classes, old) {
		t.Error("not the same after it was written")
	}
	// Two that change names with each other.
	a, b := all.Ages[0], all.Ages[1]
	a.Name, b.Name = b.Name, a.Name
	if a.Women == b.Women {
		ok(t, c.SetAges([]AgeChange{{same[0].Was, &a}, {same[1].Was, &b}}, nil, false))
		if g := c.rules[c.rules.group(a.Name+"-1")]; g.age != a.Age && g.age != b.Age {
			t.Error("lost when they changed names", g)
		}
		ok(t, c.SetAges(nil, nil, false))
		for i, x := range []Age{all.Ages[0], all.Ages[1]} {
			ok(t, c.SetAges([]AgeChange{{&AgeKey{x.Name, x.Women}, &[]Age{all.Ages[0], all.Ages[1]}[i]}}, nil, false))
		}
	}
	// Women and men with the same age text (deviation D-136).
	i := slices.IndexFunc(all.Ages, func(a Age) bool { return a.Women })
	men := all.Ages[slices.IndexFunc(all.Ages, func(a Age) bool { return !a.Women })]
	women := all.Ages[i]
	women.Name, women.Match = men.Name, 99
	ok(t, c.SetAges([]AgeChange{{&AgeKey{all.Ages[i].Name, true}, &women}}, nil, true))
	men.Golden = 77
	ok(t, c.SetAges([]AgeChange{{&AgeKey{men.Name, false}, &men}}, nil, true))
	n := 0
	for _, a := range c.Ages(0).Ages {
		if a.Name == men.Name && (a.Women && a.Match == 99 && len(a.Weights) == len(women.Weights) || !a.Women && a.Golden == 77) {
			n++
		}
	}
	if n != 2 {
		t.Error("the other gender lost its weights")
	}
	men.Women = true
	said(t, c.SetAges([]AgeChange{{&AgeKey{men.Name, false}, &men}}, nil, true), "already exists!")
	men.Women, men.Name = false, strings.Repeat("å", 11)
	said(t, c.SetAges([]AgeChange{{nil, &men}}, nil, true), "The name is too long")
	men.Name = "X"
	men.Rest = 1000
	said(t, c.SetAges([]AgeChange{{nil, &men}}, nil, true), "The time is not right")
	men.Rest = 1
	var many []AgeChange
	for i := range 17 {
		a := men
		a.Name = strconv.Itoa(i)
		many = append(many, AgeChange{nil, &a})
	}
	said(t, c.SetAges(many, nil, false), "No room for more age groups")
	// Without any of them JudoShiai takes the standard ones.
	var none []AgeChange
	for _, a := range c.Ages(0).Ages {
		none = append(none, AgeChange{&AgeKey{a.Name, a.Women}, nil})
	}
	opts := "54;0;0;0" // 13<<2 | no
	ok(t, c.SetAges(none, &opts, false))
	if a := c.Ages(0); len(a.Ages) < 10 || a.Options != opts {
		t.Error(a)
	}
	// Saved for good.
	ok(t, c.load())
	if a := c.Ages(0); len(a.Ages) < 10 || a.Options != opts {
		t.Error(a)
	}
}

func TestPaint(t *testing.T) {
	c := copied(t, "ended.shi")
	ok(t, c.Paint(nil, ""))
	l := c.List()
	for i, k := range l.Categories {
		if k.Index != 0 && k.Color != l.Colors[i%16] {
			t.Error(k.Name, k.Color, l.Colors[i%16])
		}
	}
	first := l.Categories[0].Index
	ok(t, c.Paint([]int32{first}, "#102030"))
	if k := c.book().cat(first); k.Color != "rgb(16,32,48)" || k.shade() != "#102030" {
		t.Error(k.Color)
	}
	said(t, c.Paint([]int32{first}, "red;}"), "Not a value that can be used")
	if (Category{Color: `url("x")`}).shade() != "#ffffff" {
		t.Error("anything from the file reaches the page")
	}
}

// The clock is told at once, though the match is the same as before (deviation D-138).
func TestNewTimesReachTheClock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.shi")
	ok(t, os.WriteFile(path, Example, 0o600))
	s, err := OpenFile(path)
	ok(t, err)
	c := opened(t, path, s)
	_, _, err = c.DrawCategories(nil)
	ok(t, err)
	at := c.rules.group(c.calls[1].Cat1)
	if at < 0 {
		t.Fatal("no match on the first mat")
	}
	var told []int32
	c.tell = func(m wire.Message) {
		if m.Next != nil && m.Next.Tatami == 1 {
			told = append(told, m.Next.MatchTime)
		}
	}
	a := c.Ages(0).Ages[at]
	a.Match = 42
	ok(t, c.SetAges([]AgeChange{{&AgeKey{a.Name, a.Women}, &a}}, nil, true))
	if len(told) == 0 || told[len(told)-1] != 42 {
		t.Error("the clock was told", told)
	}
}
