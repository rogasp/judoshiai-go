// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// JudoShiai 4.4.2 drew these with random numbers that were written down. With the same numbers every athlete
// comes to the same place here.
func TestDrawsTheSame(t *testing.T) {
	files, err := filepath.Glob("testdata/draws/*.shi")
	ok(t, err)
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".shi")
		t.Run(name, func(t *testing.T) {
			_, system, _ := strings.Cut(name, "-")
			draw, err := strconv.Atoi(system)
			ok(t, err)
			b, err := os.ReadFile(strings.TrimSuffix(file, ".shi") + ".rand")
			ok(t, err)
			var dice []int
			for _, s := range strings.Fields(string(b)) {
				v, err := strconv.Atoi(s)
				ok(t, err)
				dice = append(dice, v)
			}
			c := copied(t, "draws/"+filepath.Base(file))
			c.draw = draw
			k := c.desk()
			first := func(category int32) (list [][3]int32) {
				for _, f := range k.fights {
					if f.category == category {
						list = append(list, [3]int32{f.number, f.blue, f.white})
					}
				}
				slices.SortFunc(list, func(a, b [3]int32) int { return int(a[0] - b[0]) })
				return list
			}
			wrong, at := 0, 0
			for _, r := range slices.Clone(k.Categories) {
				want, was := first(r.Index), r
				r.System, r.Table, r.Count = 0, 0, 0
				if name[0] == 'd' && name[1] == 'e' {
					r.Wanted = 0
				}
				if l := k.members(r.Name); len(l) == 1 && l[0].Seeding != 0 {
					at++ // JudoShiai looks for a place with a mask that was never set
				}
				if !k.drawn(r, func(n int) int { at++; return dice[(at-1)%len(dice)] % n }) {
					t.Errorf("%s was not drawn", r.Name)
					continue
				}
				if is := *k.cat(r.Index); is != was {
					t.Errorf("%s:\n got %+v\nwant %+v", r.Name, is, was)
				}
				if got := first(r.Index); fmt.Sprint(got) != fmt.Sprint(want) {
					if wrong++; wrong < 4 {
						t.Errorf("%s (%d):\n got %v\nwant %v", r.Name, at, got, want)
					}
				}
			}
			if wrong > 0 || at != len(dice) {
				t.Errorf("%d wrong, %d of %d numbers used", wrong, at, len(dice))
			}
		})
	}
}
