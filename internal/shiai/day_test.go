// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"judoshiaigo/internal/wire"
)

func dayCat(t *testing.T, c *Contest, name string) DayCat {
	t.Helper()
	for _, k := range c.Day().Categories {
		if k.Name == name {
			return k
		}
	}
	t.Fatalf("no category %s", name)
	return DayCat{}
}

// The sheet of U18F-57 as JudoShiai 4.4.2 drew it from the same file.
func TestSheetAsJudoShiai(t *testing.T) {
	c := copied(t, "ended.shi")
	k := dayCat(t, c, "U18F-57")
	var rows []string
	for _, r := range k.Sheet.Rows {
		rows = append(rows, fmt.Sprint(strings.Join(r.Cells, "|"), " ", r.Wins, " ", r.Points, " ", r.Place))
	}
	if want := []string{"||| 0 0 3", "1||| 1 1 2", "||| 0 0 4", "1|100|| 2 101 1"}; !slices.Equal(rows, want) {
		t.Errorf("rows %q", rows)
	}
	var lines []string
	for _, l := range k.Sheet.Lines {
		lines = append(lines, fmt.Sprint(l.At, l.Won, " ", l.Result, " ", l.Time))
	}
	if want := []string{"[1 2] 2 001-002 1:53", "[3 4] 0  ", "[1 3] 0  ", "[2 4] 2 000s3-100 1:17", "[1 4] 2 000-001 1:16", "[2 3] 0  "}; !slices.Equal(lines, want) {
		t.Errorf("lines %q", lines)
	}
	seven := dayCat(t, c, "U18-66").Sheet
	if !seven.Wide || len(seven.Columns) != 21 {
		t.Errorf("seven have no sheet of their own: %+v", seven)
	}
	for i, l := range seven.Lines { // the points stand in the column of the match
		if l.Won > 0 && seven.Rows[l.At[l.Won-1]-1].Cells[i] == "" {
			t.Errorf("match %d is not in the table", i+1)
		}
	}
	if k := dayCat(t, c, "Senior-73"); k.Tie != "Tie-breaker draw is Golden Score!" || dayCat(t, c, "U18-66").Tie != "" {
		t.Errorf("three are equal: %q", k.Tie)
	}
	if d := c.Day(); d.Date != "" {
		t.Errorf("a date without a way to write it is %q", d.Date)
	}
	if got := written("2026-05-01", "%d.%m.%Y %D/%M/%y"); got != "1.5.2026 01/05/26" {
		t.Errorf("the date is %q", got)
	}
}

func TestFromMatsToResult(t *testing.T) {
	c, _ := example(t)
	names := 0
	boards := map[int32]bool{}
	c.tell = func(m wire.Message) {
		if m.Name != nil {
			names++
		}
		if m.Matches != nil {
			boards[m.Matches[0].Tatami] = true
		}
	}
	for _, k := range c.Day().Categories {
		if k.Sheet != nil || len(k.Matches) > 0 {
			t.Fatalf("%s is drawn", k.Name)
		}
		if k.Part.Left == 0 {
			t.Errorf("%s has no estimate", k.Name)
		}
		ok(t, c.EditCategory(k.Index, CategoryEdit{Mat: num(0)}))
	}
	said(t, c.PlaceOnMats(0), "The number of mats")
	ok(t, c.PlaceOnMats(2))
	for _, k := range c.Day().Categories {
		if k.Mat != 1 && k.Mat != 2 || k.Group < 1 {
			t.Errorf("%s is on mat %d, group %d", k.Name, k.Mat, k.Group)
		}
	}
	one := dayCat(t, c, "U11F-32")
	n, not, err := c.DrawCategories([]int32{one.Index})
	ok(t, err)
	if n != 1 || len(not) != 0 || !c.Drawn() {
		t.Fatalf("drew %d, not %v", n, not)
	}
	before := fmt.Sprint(dayCat(t, c, "U11F-32").Matches)
	n, not, err = c.DrawCategories(nil)
	ok(t, err)
	if n != 12 || len(not) != 0 {
		t.Errorf("drew %d, not %v", n, not)
	}
	if fmt.Sprint(dayCat(t, c, "U11F-32").Matches) != before {
		t.Error("a drawn category was drawn again")
	}
	if len(boards) == 0 {
		t.Error("the boards heard nothing")
	}
	k := dayCat(t, c, "U11F-32")
	if !k.Going {
		t.Error("the first on the mat can be moved")
	}
	said(t, c.Shift(k.Index, 2, 1), "The category is on now")
	for _, k := range c.Day().Categories {
		if k.Sheet != nil && !k.Going {
			ok(t, c.Shift(k.Index, 0, 7))
			if g := dayCat(t, c, k.Name); g.Mat != 0 || g.Group != 7 {
				t.Errorf("%s is on %d in group %d", g.Name, g.Mat, g.Group)
			}
		}
	}
	// a new name is told at once
	names = 0
	ok(t, c.Edit(k.Sheet.Rows[0].Who, Edit{Last: text("Nytt")}))
	if names == 0 {
		t.Error("the new name was not told")
	}
	next := c.Day().Mats[k.Mat-1].Next[0]
	ok(t, c.Result(Ended{Category: next.Category, Number: next.Number, Seconds: 61, BlueScore: 0x10000}))
	d := c.Day()
	if w := d.Mats[k.Mat-1].Won; w == nil || w.Who != next.Who[0] {
		t.Errorf("the winner is %+v", w)
	}
	if d.Mats[k.Mat-1].Next[0].Number == next.Number {
		t.Error("the match is still there")
	}
	k = dayCat(t, c, "U11F-32")
	if l := k.Sheet.Lines[next.Number-1]; l.Won != 1 || l.Time != "1:01" || k.All.Done != 1 {
		t.Errorf("the sheet says %+v", l)
	}
	said(t, c.Undraw(k.Index), "Matches matched")
	other := dayCat(t, c, "SeniorF-63")
	ok(t, c.Undraw(other.Index))
	if g := dayCat(t, c, "SeniorF-63"); g.Sheet != nil || len(g.Matches) != 0 {
		t.Error("the draw is still there")
	}
}

// Where JudoShiai 4.4.2 put the thirteen categories of the example, mat:group by number, when none had a mat.
func TestPlacedAsJudoShiai(t *testing.T) {
	for mats, want := range map[int32]string{
		1: "1:1 1:1 1:2 1:3 1:1 1:2 1:3 1:4 1:2 1:3 1:4 1:4 1:5",
		2: "2:1 1:1 2:1 2:2 1:1 2:1 1:2 2:2 1:1 1:2 1:3 1:2 2:2",
		3: "2:1 1:1 2:1 3:1 3:1 1:1 1:1 1:2 3:1 2:1 2:2 2:2 3:2",
		5: "2:1 1:1 5:1 2:1 3:1 4:1 1:1 3:1 4:1 3:1 1:1 5:1 5:1",
	} {
		c, _ := example(t)
		for i := range int32(13) {
			ok(t, c.EditCategory(10001+i, CategoryEdit{Mat: num(0), Group: num(0)}))
		}
		ok(t, c.PlaceOnMats(mats))
		var got []string
		for i := range int32(13) {
			for _, k := range c.Day().Categories {
				if k.Index == 10001+i {
					got = append(got, fmt.Sprintf("%d:%d", k.Mat, k.Group))
				}
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%d mats:\n got %s\nwant %s", mats, strings.Join(got, " "), want)
		}
	}
}

func TestStillKeepsTheOrder(t *testing.T) {
	order := map[bool]string{}
	for _, off := range []bool{false, true} {
		c := copied(t, "pools.shi")
		c.Still(off)
		next := c.Day().Mats[1].Next[0]
		ok(t, c.Result(Ended{Category: next.Category, Number: next.Number, Seconds: 60, BlueScore: 0x10000}))
		for _, n := range c.Day().Mats[1].Next {
			order[off] += fmt.Sprint(n.Category, "/", n.Number, " ")
		}
	}
	if order[true] == order[false] || order[true] != "10010/2 10010/3 10010/4 10010/5 10010/6 10012/1 10012/2 10012/3 " {
		t.Errorf("on %s\noff %s", order[false], order[true])
	}
}

// The place stands after the last name when the category is finished, and someone who came after the draw is marked.
func TestPlacesInTheList(t *testing.T) {
	c := copied(t, "ended.shi")
	person := func(index int32) ManyRow {
		for _, p := range c.List().People {
			if p.Index == index {
				return p
			}
		}
		t.Fatalf("nobody has number %d", index)
		return ManyRow{}
	}
	n := 0
	for _, k := range c.Day().Categories {
		if k.Sheet == nil {
			continue
		}
		for _, o := range k.Sheet.Order {
			if o.Who > 0 {
				n++
				if p := person(o.Who); int(p.Place) != int(o.Place) || p.Late {
					t.Errorf("%s has place %d in the list and %d on the sheet", p.Last, p.Place, o.Place)
				}
			}
		}
	}
	if n < 30 {
		t.Errorf("only %d have a place", n)
	}
	who := person(34)
	c = copied(t, "pools.shi")
	for _, p := range c.List().People {
		if p.Place != 0 || p.Late {
			t.Errorf("%s has place %d before the matches", p.Last, p.Place)
		}
	}
	if who.Place == 0 {
		t.Error("the finished category has no places")
	}
}
