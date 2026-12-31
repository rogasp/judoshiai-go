// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// sent is a result, and what it changed. The first of a category is how it was drawn.
type sent struct {
	Sent    *[6]int32  // match, seconds, scores, votes
	Changed [][5]int32 // match, who and points
}

// JudoShiai 4.4.2 got these results one by one, in every system and size. After each one, all matches of the
// category are the same here: who went on, who came to the repechage, and what was undone by a correction.
func TestGoesOnTheSame(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/results.json")
	ok(t, err)
	var all []struct {
		Category int32
		Steps    []sent
	}
	ok(t, json.Unmarshal(b, &all))
	c := copied(t, "results.shi")
	wrong, late := 0, 0
	for _, r := range all {
		k := *c.book().cat(r.Category)
		want, waits := map[int32][5]int32{}, map[int32]bool{}
	steps:
		for at, s := range r.Steps {
			changed := map[int32]bool{}
			for _, m := range s.Changed {
				want[m[0]], changed[m[0]] = m, true
			}
			if s.Sent == nil {
				c.data.fights = slices.DeleteFunc(c.data.fights, func(f fight) bool { return f.category == r.Category })
				for _, m := range s.Changed {
					c.data.fights = append(c.data.fights, fight{category: r.Category, number: m[0], blue: m[1], white: m[2], bluePoints: m[3], whitePoints: m[4]})
				}
				d := c.desk()
				d.update(r.Category, 0)
				c.data.fights = d.fights
			} else {
				ok(t, c.Result(Ended{Category: r.Category, Number: s.Sent[0], Seconds: s.Sent[1], BlueScore: s.Sent[2], WhiteScore: s.Sent[3],
					BlueVote: s.Sent[4] != 0, WhiteVote: s.Sent[5] != 0}))
			}
			for _, f := range c.data.fights {
				got := [5]int32{f.number, f.blue, f.white, f.bluePoints, f.whitePoints}
				if f.category != r.Category {
					continue
				}
				if got == want[f.number] {
					delete(waits, f.number)
					continue
				}
				if s.Sent != nil && !changed[f.number] && !waits[f.number] {
					waits[f.number] = true // the file was read before JudoShiai had written this one: it has to come with the next
					late++
					continue
				}
				t.Errorf("%s (system %d, table %d, %d), step %d after %v:\n got %v\nwant %v", k.Name, k.System, k.Table, k.Count, at, s.Sent, got, want[f.number])
				wrong++
				break steps
			}
		}
	}
	if wrong > 0 || late > 30 {
		t.Errorf("%d of %d categories wrong, %d matches late", wrong, len(all), late)
	}
}
