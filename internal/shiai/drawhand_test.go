// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"fmt"
	"slices"
	"testing"
)

type drawnByHand struct {
	Cat     int32
	Kind    string
	Num     []int
	Names   []string
	Cut     int
	Suggest string
	End     string
	Steps   []struct {
		Op       string
		Arg      int
		Dice, At []int
		Gone     []int
	}
	EndDice []int
	Rows    [][3]int32
	Sys     [4]int32
}

// The windows Draw Manually and Edit Drawing of JudoShiai 4.4.2, with the same clicks and the same random
// numbers: who is where after each click, whether a better draw is suggested, and what was saved.
func TestDrawByHandAsRecorded(t *testing.T) {
	for name, file := range map[string]string{"day0-1": "testdata/day0.shi", "day1-2": "testdata/day1.shi", "new-3": "example.shi", "new-4": "example.shi", "edge-5": "testdata/edge.shi"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var all []drawnByHand
			unpacked(t, "draw-"+name, &all)
			c := copied(t, "../"+file)
			c.draw = 2
			ok(t, c.reorder())
			var dice []int
			c.dice = func(n int) int {
				if len(dice) == 0 {
					panic("no dice left")
				}
				v := dice[0] % n
				dice = dice[1:]
				return v
			}
			suggested := 0
			for i, w := range all {
				if len(w.Names) < 2 { // JudoShiai's menu does not get here
					continue
				}
				dice = w.Steps[0].Dice
				d, err := c.draft(w.Cat, w.Kind == "edit")
				ok(t, err)
				var texts []string
				for _, p := range d.People {
					texts = append(texts, p.Text)
				}
				if !slices.Equal(d.Numbers, w.Num) || !slices.Equal(texts, w.Names) || d.Scissors != (w.Cut > 0) {
					t.Fatalf("draw %d: %+v\nwant %+v", i, d, w)
				}
				for j, s := range w.Steps {
					if j > 0 {
						dice = s.Dice
						d, err = c.DraftStep(d.ID, map[string]string{"next": draftNext, "rest": draftRest, "who": draftWho, "at": draftPlace, "cut": draftCut}[s.Op], s.Arg)
						ok(t, err)
					}
					if !slices.Equal(d.Places, s.At) || len(dice) > 0 {
						t.Fatalf("draw %d (%d), step %d, %s %d:\n got %v\nwant %v, %d dice left", i, w.Cat, j, s.Op, s.Arg, d.Places, s.At, len(dice))
					}
				}
				var last error
				id := d.ID
				if w.End == "cancel" {
					d, last = c.DraftStep(id, draftClose, 0)
				} else {
					d, last = c.DraftStep(id, draftSave, 0)
					if (d.Better != nil) != (w.Suggest != "") {
						t.Fatalf("draw %d: suggests %v, want %q", i, d.Better, w.Suggest)
					}
					if d.Better != nil {
						suggested++
						d, last = c.DraftStep(id, map[string]string{"apply": draftBetter, "cancel": draftAsIs}[w.Suggest], 0)
					}
				}
				if (last != nil) != (w.End == "unfinished") {
					t.Fatalf("draw %d ends with %v, want %s", i, last, w.End)
				}
				if last != nil {
					_, err = c.DraftStep(id, draftClose, 0)
					ok(t, err)
				}
				data, err := c.store.Load()
				ok(t, err)
				rows := map[int32][3]int32{}
				for _, f := range data.fights {
					if f.category == w.Cat && (f.blue > 0 || f.white > 0) {
						rows[f.number] = [3]int32{f.number, f.blue, f.white}
					}
				}
				for _, r := range w.Rows {
					if rows[r[0]] != r {
						t.Fatalf("draw %d (%d): match %v, want %v", i, w.Cat, rows[r[0]], r)
					}
				}
				k := c.book().cat(w.Cat)
				if got := [4]int32{k.System, k.Count, k.Table, k.Wanted}; len(rows) != len(w.Rows) || got != w.Sys {
					t.Fatalf("draw %d: %d matches and %v, want %d and %v", i, len(rows), got, len(w.Rows), w.Sys)
				}
			}
			t.Log(fmt.Sprint(len(all), " draws, ", suggested, " with a suggestion"))
		})
	}
}

func TestDraftIsRefused(t *testing.T) {
	c := copied(t, "../example.shi")
	k := c.data.Categories[0]
	d, err := c.DrawByHand(k.Index, false)
	ok(t, err)
	if _, err := c.DraftStep(d.ID, draftSave, 0); err == nil {
		t.Error("a draw that is not finished was saved")
	}
	_, err = c.DraftStep(d.ID, draftRest, 0)
	ok(t, err)
	_, _, err = c.DrawCategories([]int32{k.Index}) // on another screen
	ok(t, err)
	if _, err := c.DraftStep(d.ID, draftSave, 0); err == nil {
		t.Error("an old draw was saved over a new one")
	}
	if _, err := c.DrawByHand(k.Index, false); err == nil {
		t.Error("a drawn category was drawn again")
	}
	d, err = c.DrawByHand(k.Index, true)
	ok(t, err)
	for _, at := range []int{-1, 0, 999} { // nothing happens, and nothing breaks
		for _, what := range []string{draftWho, draftPlace, draftCut, "what"} {
			_, err = c.DraftStep(d.ID, what, at)
			ok(t, err)
		}
	}
	for range 3 * mostDrafts {
		_, err = c.DrawByHand(k.Index, true)
		ok(t, err)
	}
	if len(c.drafts) > mostDrafts {
		t.Errorf("%d windows are kept", len(c.drafts))
	}
}
