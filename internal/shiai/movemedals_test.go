// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"os"
	"path/filepath"
	"testing"
)

// What the original did with the same choices, in files it has saved.
func TestMedalsKey(t *testing.T) {
	key := os.Getenv("SHIAI_KEY")
	if key == "" {
		t.Skip("no answers")
	}
	dir := filepath.Join(key, "print-key3", "medals")
	for _, x := range []struct {
		from, to string
		list     [4]Medal
	}{
		{"k2", "m0", [4]Medal{{2, true}, {1, false}, {3, false}, {1, true}}},
		{"k2", "m1", [4]Medal{{0, true}, {3, false}, {0, true}, {2, false}}},
		{"t", "m2", [4]Medal{{3, false}, {3, false}, {3, false}, {3, false}}},
	} {
		c := printed(t, filepath.Join(dir, x.from+".shi"))
		ok(t, c.MoveMedals(x.list))
		want, moved := printed(t, filepath.Join(dir, x.to+".shi")), 0
		for _, w := range want.data.fights {
			for _, f := range c.data.fights {
				if f.category != w.category || f.number != w.number {
					continue
				}
				if f.mat != w.mat || f.order != w.order || f.comment != w.comment && !f.fought() {
					t.Errorf("%s: %d:%d is %d %d %d, not %d %d %d", x.to, f.category, f.number, f.mat, f.order, f.comment, w.mat, w.order, w.comment)
				}
				if w.mat != 0 {
					moved++
				}
			}
		}
		if moved < 10 {
			t.Error("nothing to compare", moved)
		}
	}
}

func TestMoveMedals(t *testing.T) {
	c, _ := example(t)
	_, _, err := c.DrawCategories(nil)
	ok(t, err)
	if c.MoveMedals([4]Medal{{c.mats() + 1, false}}) == nil {
		t.Error("there is no such mat")
	}
	ok(t, c.MoveMedals([4]Medal{{1, true}, {1, false}, {1, false}, {2, false}}))
	finals := 0
	for _, f := range c.data.fights {
		k := c.book().cat(f.category)
		if k.decides(f.number) != flagGold || k.System == systemTwoPools3 {
			continue
		}
		finals++
		if f.mat != 1 || f.comment != isWaiting {
			t.Errorf("%+v", f)
		}
	}
	if finals == 0 {
		t.Error("no final")
	}
}

// A system of one's own and a team have no sheet here yet, and nothing breaks.
func TestLeafOfOthers(t *testing.T) {
	c, _ := example(t)
	_, _, err := c.DrawCategories(nil)
	ok(t, err)
	k := &c.data.Categories[0]
	for _, x := range []struct{ system, deleted int32 }{{systemCustom, 0}, {99, 0}, {k.System, TeamEvent}, {k.System, Team}, {systemPool, 0}} {
		k.System, k.Deleted = x.system, x.deleted
		for _, page := range []int{-1, 0, 50} {
			if pg, _, _ := c.Leaf(k.Index, page, Look{}, &Format{Wide: true}); (pg == nil) != (x.deleted == Team) || pg != nil && pg.SVG() == "" {
				t.Error(x, page)
			}
		}
	}
}
