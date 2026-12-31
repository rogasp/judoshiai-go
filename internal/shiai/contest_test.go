// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func text(s string) *string { return &s }
func num(n int32) *int32    { return &n }

// created is an empty competition with the Swedish rules, in 2026.
func created(t *testing.T) (*Contest, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.shi")
	s, err := CreateFile(path, "Testcupen", drawSwedish)
	if err != nil {
		t.Fatal(err)
	}
	return opened(t, path, s), path
}

func opened(t *testing.T, path string, s Store) *Contest {
	t.Helper()
	c, err := open(filepath.Base(path), s, drawSwedish, func() {}, func(int, string) {})
	if err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { _ = c.close() })
	return c
}

func example(t *testing.T) (*Contest, string) {
	t.Helper()
	b, err := os.ReadFile("example.shi")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "e.shi")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return opened(t, path, s), path
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func said(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("said %v, want %q", err, want)
	}
}

func row(t *testing.T, c *Contest, index int32) ManyRow {
	t.Helper()
	for _, p := range c.List().People {
		if p.Index == index {
			return p
		}
	}
	t.Fatalf("no %d", index)
	return ManyRow{}
}

func cat(c *Contest, name string) *CatRow {
	for _, k := range c.List().Categories {
		if k.Name == name {
			return &k
		}
	}
	return nil
}

func TestAddAndEdit(t *testing.T) {
	c, path := created(t)
	_, err := c.Add(Edit{First: text("Adam")})
	said(t, err, "Last name is missing")
	i, err := c.Add(Edit{Last: text("Påhittsson"), First: text("östen"), Weight: text("66,45"), BirthYear: num(1999), Comment: &[3]string{"a", "", "b"}})
	ok(t, err)
	if i != 10 {
		t.Errorf("the first gets number %d", i)
	}
	p := row(t, c, i)
	if p.Last != "PÅHITTSSON" || p.First != "Östen" || p.Weight != 66450 || p.Category != "?" || p.Comment != [3]string{"a", "", "b"} {
		t.Errorf("%+v", p)
	}
	if cat(c, "?") == nil {
		t.Error("no category for those without")
	}
	// Two screens change different things about the same athlete.
	ok(t, c.Edit(i, Edit{Club: text("Dojo Påhittet")}))
	ok(t, c.Edit(i, Edit{Weight: text("67")}))
	one := 1
	yes := true
	ok(t, c.Edit(i, Edit{Gender: &one, Control: &one, HansokuMake: &yes}))
	if p := row(t, c, i); p.Club != "Dojo Påhittet" || p.Weight != 67000 || p.Gender != 1 || p.Control != 1 || !p.HansokuMake || p.Hide {
		t.Errorf("%+v", p)
	}
	said(t, c.Edit(i, Edit{Category: text("U99")}), "No such category")
	said(t, c.Edit(99, Edit{}), "The competitor is no longer there")

	before := c.List()
	s, err := OpenFile(path)
	ok(t, err)
	again := opened(t, path, s).List()
	if len(again.People) != 1 || again.People[0] != before.People[0] {
		t.Errorf("read again: %+v", again.People)
	}
}

func TestRemoveAndRestore(t *testing.T) {
	c, _ := created(t)
	a, _ := c.Add(Edit{Last: text("A"), Weight: text("50")})
	b, _ := c.Add(Edit{Last: text("B")})
	if n, not, err := c.RemoveUnweighted(); n != 1 || not != nil || err != nil {
		t.Fatal(n, not, err)
	}
	if l := c.List(); l.Removed != 1 || len(l.People) != 1 || l.People[0].Index != a {
		t.Errorf("%+v", l)
	}
	if n, _, err := c.Restore(); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	row(t, c, b)
	if n, _, _ := c.Remove([]int32{b, 77}); n != 1 {
		t.Error("remove", n)
	}
	if n, err := c.DeleteRemoved(); n != 1 || err != nil {
		t.Error(n, err)
	}
	if i, _ := c.Add(Edit{Last: text("C")}); i != b {
		t.Errorf("the free number %d is not used again: %d", b, i)
	}
}

func TestCategories(t *testing.T) {
	c, _ := created(t)
	_, err := c.Add(Edit{Last: text("A"), First: text("Adam"), BirthYear: num(1999), Weight: text("70")})
	ok(t, err)
	if n, not, err := c.CreateCategories(); n != 1 || not != nil || err != nil {
		t.Fatal(n, not, err)
	}
	name := row(t, c, 10).Category
	k := cat(c, name)
	if k == nil || !k.Known || k.Index <= firstCategory {
		t.Fatalf("%q %+v", name, k)
	}
	ok(t, c.AddCategory(CategoryEdit{Name: text("Egen"), Mat: num(2)}))
	said(t, c.AddCategory(CategoryEdit{Name: text("Egen")}), "already exists!|Egen")
	said(t, c.AddCategory(CategoryEdit{}), "The name is missing")
	said(t, c.EditCategory(k.Index, CategoryEdit{Name: text("Egen")}), "already exists!")
	ok(t, c.EditCategory(k.Index, CategoryEdit{Name: text("Nytt"), Wanted: num(1), Mat: num(99)}))
	if got := cat(c, "Nytt"); row(t, c, 10).Category != "Nytt" || got.Mat != 3 || got.Wanted != 1 || got.Known {
		t.Errorf("%+v", got)
	}
	n, err := c.RemoveEmpty()
	ok(t, err)
	if n != 1 || len(c.List().Categories) != 1 { // Egen
		t.Errorf("%d removed, left %+v", n, c.List().Categories)
	}
	said(t, c.SetGeneral(General{Mats: 0}), "The number of mats is not right")
	said(t, c.SetGeneral(General{Mats: 2, Date: "1 maj"}), "The date is not right")
	g := General{"Cup", "2026-05-01", "Hallen", "09:00", 5}
	ok(t, c.SetGeneral(g))
	if c.General() != g {
		t.Error(c.General())
	}
}

func TestDrawnIsLeftAlone(t *testing.T) {
	c, _ := created(t)
	for _, n := range []string{"A", "B", "C"} {
		_, err := c.Add(Edit{Last: &n, Weight: text("0")})
		ok(t, err)
	}
	ok(t, c.AddCategory(CategoryEdit{Name: text("X")}))
	ok(t, c.AddCategory(CategoryEdit{Name: text("Y")}))
	_, _, err := c.Move([]int32{10, 11}, "X")
	ok(t, err)
	x := cat(c, "X").Index
	c.mu.Lock() // as drawn: one match between the two
	c.data.fights = []fight{{category: x, blue: 10, white: 11}}
	c.category("X").System, c.category("X").Count = 1, 2
	c.mu.Unlock()
	if k := cat(c, "X"); k.Is != "drawn" {
		t.Error(k.Is)
	}
	said(t, c.Edit(10, Edit{Category: text("Y")}), "Remove drawing first")
	if n, not, _ := c.Move([]int32{10, 12}, "Y"); n != 1 || len(not) != 1 {
		t.Error(n, not)
	}
	if n, not, _ := c.Move([]int32{12}, "X"); n != 0 || len(not) != 1 {
		t.Error("into a drawn category", n, not)
	}
	if n, not, _ := c.Remove([]int32{11}); n != 0 || len(not) != 1 {
		t.Error("removed from a match", n, not)
	}
	if n, not, _ := c.RemoveUnweighted(); n != 1 || len(not) != 0 {
		t.Error("only those without matches", n, not)
	}
	said(t, c.EditCategory(x, CategoryEdit{Wanted: num(1)}), "Remove drawing first")
	c.mu.Lock()
	for i := range c.data.fights {
		c.data.fights[i].bluePoints = 10
	}
	c.mu.Unlock()
	if k := cat(c, "X"); k.Is != "done" {
		t.Error(k.Is)
	}
	c.mu.Lock()
	c.category("X").Count = 1
	c.mu.Unlock()
	if k := cat(c, "X"); k.Is != "short" {
		t.Error("someone came after the drawing:", k.Is)
	}
}

func TestAnotherProgramWrites(t *testing.T) {
	c, path := example(t)
	other, err := OpenFile(path)
	ok(t, err)
	defer other.Close()
	d, err := other.Load()
	ok(t, err)
	p := d.People[0]
	p.Club = "Changed elsewhere"
	ok(t, other.Save(Change{Update: []Person{p}}))
	ok(t, c.Edit(p.Index, Edit{Weight: text("55")})) // must not write the old club back
	if r := row(t, c, p.Index); r.Club != "Changed elsewhere" || r.Weight != 55000 {
		t.Errorf("%+v", r)
	}
}

func TestExample(t *testing.T) {
	c, _ := example(t)
	l := c.List()
	if len(l.People) != 104 || len(l.Categories) == 0 {
		t.Fatal(len(l.People), len(l.Categories))
	}
	for i := 1; i < len(l.Categories); i++ {
		if c.rules.compare(l.Categories[i-1].Name, l.Categories[i].Name) > 0 {
			t.Error("order", l.Categories[i-1].Name, l.Categories[i].Name)
		}
	}
}

func TestOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.shi")
	ok(t, os.WriteFile(path, nil, 0o600))
	f, err := connect(path)
	ok(t, err)
	ok(t, f.write(func(run func(string, ...any) error) error {
		for _, q := range []string{
			`CREATE TABLE competitors ("index" INTEGER, "last" TEXT, "first" TEXT, "birthyear" INTEGER, "belt" INTEGER, "club" TEXT, "regcategory" TEXT, "weight" INTEGER, "visible" INTEGER, "category" TEXT, "deleted" INTEGER, UNIQUE("index"))`,
			`CREATE TABLE categories ("index" INTEGER, "category" TEXT, "tatami" INTEGER, "deleted" INTEGER, "group" INTEGER, "system" INTEGER, UNIQUE("index"))`,
			`CREATE TABLE matches ("category" INTEGER, "number" INTEGER, "blue" INTEGER, "white" INTEGER, "blue_score" INTEGER, "white_score" INTEGER, "blue_points" INTEGER, "white_points" INTEGER, "time" INTEGER, "comment" INTEGER, "deleted" INTEGER, "forcedtatami" INTEGER, UNIQUE("category", "number"))`,
			`INSERT INTO competitors VALUES (10, 'A', 'B', 2000, 1, NULL, '', 50000, 1, 'X', 0)`,
			`INSERT INTO categories VALUES (10001, 'X', 1, 0, 0, 0)`,
		} {
			if err := run(q); err != nil {
				return err
			}
		}
		return nil
	}))
	f.Close()
	s, err := OpenFile(path)
	ok(t, err)
	c := opened(t, path, s)
	ok(t, c.Edit(10, Edit{Country: text("SWE")}))
	if p := row(t, c, 10); p.Country != "SWE" || p.Club != "" {
		t.Errorf("%+v", p)
	}
	bad := filepath.Join(t.TempDir(), "x.shi")
	ok(t, os.WriteFile(bad, []byte("not at all a database, only a text that is long enough to be read as one"), 0o600))
	if _, err := OpenFile(bad); err == nil {
		t.Error("opened something else")
	}
}

func TestGender(t *testing.T) {
	for name, want := range map[string]int32{"Adam": male, "Anna": female, "Anna-Karin": female, "anna maria": female, "Xqz": 0} {
		if g := genderOf(name); g != want {
			t.Errorf("%s: %d, want %d", name, g, want)
		}
	}
}

func TestGrams(t *testing.T) {
	for s, want := range map[string]int32{"66,45": 66450, "66.5": 66500, " 7 ": 7000, "": 0, "abc": 0, "-5": 0, "1000": 0, ".5": 500, "66,4567": 66456} {
		if g := Grams(s); g != want {
			t.Errorf("%q: %d", s, g)
		}
	}
}

func TestFit(t *testing.T) {
	r := rules{{name: "U11", age: 10, flags: male, weights: []weightClass{{30000, "-30"}, {34000, "-34"}, {1000000, "+34"}}}, {name: "Men", age: 100, flags: male, weights: []weightClass{{90000, "-90"}}}}
	for _, k := range []struct {
		in, reg string
		weight  int32
		fit     int
		right   string
	}{
		{"U11-30", "", 0, 0, ""}, {"U11-30", "", 30000, 1, ""}, {"U11-30", "", 25000, 1, ""}, {"U11-34", "", 30000, 2, "U11-30"}, {"U11-34", "", 30010, 1, ""}, {"U11-34", "", 34000, 1, ""}, {"U11+34", "", 34000, 2, "U11-34"}, {"U11+34", "", 34010, 1, ""}, {"U11-30", "", 30010, 2, "U11-34"},
		{"U11-30", "", 50000, 2, "U11+34"}, {"U11-34", "U11-30", 31000, 1, ""}, {Unplaced, "U11-30", 31000, 2, "U11-34"},
		{"Men-90", "", 95000, 2, ""}, {"Our own", "", 31000, 0, ""}, {"U11", "", 31000, 0, ""},
	} {
		if fit, right := r.fit(Person{Category: k.in, RegCategory: k.reg, Weight: k.weight}); fit != k.fit || right != k.right {
			t.Errorf("%+v: %d %q", k, fit, right)
		}
	}
}

func TestWeighInMoves(t *testing.T) {
	c, _ := example(t)
	on, said := false, ""
	c.extra, c.log = func() Extras { return Extras{Move: on} }, func(_ int, s string) { said = s }
	who := func(id string) *Person {
		i := slices.IndexFunc(c.data.People, func(p Person) bool { return p.ID == id })
		return &c.data.People[i]
	}
	weigh := func(id string, grams int32, in, estimated string) {
		t.Helper()
		said = ""
		was := who(id).Category
		e, err := c.weighed(who(id).Index, grams, 0)
		ok(t, err)
		if p := who(id); p.Category != in || e.Category != in || e.EstimCategory != estimated || p.Weight != grams || (said != "") != (was != in) {
			t.Errorf("%s %d: in %s, answered %s, estimated %s, said %q", id, grams, p.Category, e.Category, e.EstimCategory, said)
		}
	}
	// off: as JudoShiai 4.4.2 did with the same four, 2026-12-31
	_, _, err := c.Move([]int32{who("T-2").Index, who("T-36").Index}, Unplaced)
	ok(t, err)
	weigh("T-1", 31400, "U11-30", "U11-34")
	weigh("T-2", 31400, "?", "U11-34")
	weigh("T-35", 28900, "U11-34", "U11-34")
	weigh("T-36", 28900, "?", "U11-34")
	_, _, err = c.CreateCategories()
	ok(t, err)
	for id, in := range map[string]string{"T-1": "U11-30", "T-2": "U11-34", "T-35": "U11-34", "T-36": "U11-34"} {
		if who(id).Category != in {
			t.Error(id, who(id).Category)
		}
	}
	on = true
	weigh("T-1", 31400, "U11-34", "U11-34")
	weigh("T-1", 0, "U11-34", "U11-30") // not weighed any more, and stays
	weigh("T-1", 29000, "U11-30", "U11-30")
	weigh("T-35", 28900, "U11-30", "U11-30")
	if who("T-35").RegCategory != "U11-34" {
		t.Error("the category entered was changed")
	}
	_, _, err = c.Move([]int32{who("T-36").Index}, Unplaced)
	ok(t, err)
	weigh("T-36", 32000, "U11-34", "U11-34")
	ok(t, c.AddCategory(CategoryEdit{Name: text("U11-30 A")}))
	_, _, err = c.Move([]int32{who("T-3").Index}, "U11-30 A")
	ok(t, err)
	weigh("T-3", 32000, "U11-30 A", "U11-34") // made by hand
	ok(t, c.Edit(who("T-5").Index, Edit{Weight: text("33,1")}))
	if who("T-5").Category != "U11-34" || !strings.HasPrefix(said, "Moved|") {
		t.Error("changed in the window:", who("T-5").Category, said)
	}
	ok(t, c.Edit(who("T-5").Index, Edit{Weight: text("33,2"), Category: text("U11-30")}))
	if who("T-5").Category != "U11-30" {
		t.Error("the one who chose a category was not heard")
	}
	c.data.fights = append(c.data.fights, fight{blue: who("T-6").Index, white: who("T-7").Index})
	said = ""
	if _, err := c.weighed(who("T-6").Index, 33000, 0); err != nil || who("T-6").Category != "U11-30" || !strings.HasPrefix(said, "Cannot move|") {
		t.Error("moved out of a match:", err, who("T-6").Category, said)
	}
}
