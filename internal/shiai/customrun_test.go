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
	"time"

	"judoshiaigo/internal/wire"
)

// JudoShiai 4.4.2 drew these with systems somebody had written, and its random numbers were written down. With the
// same numbers every athlete comes to the same place here, and no number is left.
func TestOwnDrawsTheSame(t *testing.T) {
	for _, name := range []string{"d1", "d2", "d3", "d4", "d5", "d6"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, err := os.ReadFile("testdata/custom/" + name + ".rand")
			ok(t, err)
			var dice []int
			for _, s := range strings.Fields(string(b)) {
				v, err := strconv.Atoi(s)
				ok(t, err)
				dice = append(dice, v)
			}
			c := copied(t, "custom/"+name+".shi")
			c.faults = true
			c.draw = 0
			k, was := c.desk(), c.desk()
			rows := func(k *desk, category int32) (list [][3]int32) {
				for _, f := range k.fights {
					if f.category == category {
						list = append(list, [3]int32{f.number, f.blue, f.white})
					}
				}
				slices.SortFunc(list, func(a, b [3]int32) int { return int(a[0] - b[0]) })
				return list
			}
			at, own := 0, 0
			all := slices.Clone(k.Categories)
			slices.SortStableFunc(all, func(a, b Category) int { return int(a.Mat - b.Mat) })
			for _, r := range all {
				want, is := rows(was, r.Index), r
				is.System, is.Table, is.Count, is.written = 0, 0, 0, nil
				if !k.drawn(is, func(n int) int { at++; return dice[(at-1)%len(dice)] % n }) {
					t.Fatalf("%s was not drawn", r.Name)
				}
				if got := *k.cat(r.Index); got != r {
					t.Errorf("%s:\n got %+v\nwant %+v", r.Name, got, r)
				}
				if r.written != nil {
					own++
				}
				if got := rows(k, r.Index); fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("%s (%d, %s):\n got %v\nwant %v", r.Name, at, k.describe(k.rules, k.draw, r, r.Count), got, want)
				}
			}
			if at != len(dice) || own < 3 {
				t.Errorf("%d of %d numbers used, %d own systems", at, len(dice), own)
			}
		})
	}
}

// What JudoShiai 4.4.2 did in competitions with such systems, when a clock sent results at random, and corrected some.
func TestOwnDaysAsRecorded(t *testing.T) {
	files, err := filepath.Glob("testdata/custom/day-*.json.gz")
	ok(t, err)
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json.gz")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var day teamDay
			unpacked(t, "custom/"+name, &day)
			path := filepath.Join(t.TempDir(), "own.shi")
			ok(t, os.WriteFile(path, day.File, 0o600))
			file, err := OpenFile(path)
			ok(t, err)
			c, err := open("own.shi", file, drawSwedish, func() {}, func(int, int32, string) {})
			ok(t, err)
			t.Cleanup(func() { _ = c.close() })
			c.faults = true
			told, boards := map[int32]wire.NextMatch{}, map[int32][]wire.Match{}
			c.tell = func(m wire.Message) {
				if m.Next != nil {
					told[m.Next.Tatami] = *m.Next
				}
				if m.Matches != nil {
					boards[m.Matches[0].Tatami] = m.Matches
				}
			}
			start := time.Unix(1798700000, 0)
			c.now = func() time.Time { return start }
			ok(t, c.start())
			ok(t, c.reorder())
			db := map[int][]int32{}
			for at, r := range day.Steps {
				c.now = func() time.Time { return start.Add(time.Duration(r.At * float64(time.Second))) }
				for i, w := range r.Rows {
					db[i] = w
				}
				if s := r.Sent; s != nil {
					ok(t, c.Result(Ended{Category: s.Cat, Number: s.Match, Seconds: s.Sec, BlueScore: s.Blue, WhiteScore: s.White,
						BlueVote: s.BV != 0, WhiteVote: s.WV != 0, BlueHansoku: s.BH != 0, WhiteHansoku: s.WH != 0, Legend: s.Leg}))
				}
				d, err := c.store.Load()
				ok(t, err)
				if len(d.fights) != len(db) {
					t.Fatalf("step %d: %d rows, want %d", at, len(d.fights), len(db))
				}
				for i := range len(db) {
					f, w := d.fights[i], db[i]
					got := []int32{f.category, f.number, f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.comment, f.mat, f.order, f.legend}
					if !slices.Equal(got, w) {
						k := c.book().cat(f.category)
						t.Fatalf("step %d, %+v, row %d (%s):\n got %v\nwant %v", at, r.Sent, i, c.data.describe(c.rules, c.draw, *k, k.Count), got, w)
					}
				}
				for mat, w := range r.Next {
					n, ours := told[mat], [4]string{}
					for i, s := range []string{n.Blue1, n.White1, n.Blue2, n.White2} {
						ours[i] = strings.ReplaceAll(wire.Cut(s, 64), "\t", "|")
					}
					if rest := int32(flagBlueRest | flagWhiteRest); n.Minutes&rest != 0 && w.Minutes&rest != 0 {
						q := c.order[mat][0]
						if x, y := c.last[c.book().who(q.blue)], c.last[c.book().who(q.white)]; max(x-y, y-x) < 2 {
							n.Minutes, w.Minutes = n.Minutes&^rest, w.Minutes&^rest
						}
					}
					got := fmt.Sprint(n.Category, n.Number, n.Minutes, n.MatchTime, n.GSTime, n.RepTime, min(n.RestTime, 1), n.Cat1, n.Cat2, ours, []int32{n.Flags, n.Round})
					want := fmt.Sprint(w.Cat, w.Match, w.Minutes, w.MT, w.GS, w.Rep, min(w.Rest, 1), w.C1, w.C2, [4]string{w.B1, w.W1, w.B2, w.W2}, w.Flags)
					if got != want {
						t.Fatalf("step %d, mat %d:\n got %s\nwant %s", at, mat, got, want)
					}
				}
				if at == 0 { // a file that was just drawn: JudoShiai had gone through some of the mats once, and others twice
					continue
				}
				for mat, w := range r.Boards {
					for i, m := range boards[mat] {
						if x, y := c.last[c.book().who(m.Blue)], c.last[c.book().who(m.White)]; m.Rest > 0 && max(x-y, y-x) < 2 && w[i][6]&0x1b != 0 {
							m.Flags, w[i][6] = m.Flags&^0x1b, w[i][6]&^0x1b // who of them had rested less depends on where the seconds began
						}
						got := [9]int32{m.Tatami, m.Position, m.Category, m.Number, m.Blue, m.White, m.Flags, min(m.Rest, 1), m.Round}
						if w[i][7] = min(w[i][7], 1); got != w[i] {
							t.Fatalf("step %d, board %d row %d:\n got %v\nwant %v", at, mat, i, got, w[i])
						}
					}
				}
			}
		})
	}
}

// Who comes where: on the sheets of JudoShiai the loser of the best of three stands both as third and as fourth, and on
// its web pages nobody does.
func TestOwnPlaces(t *testing.T) {
	var day teamDay
	unpacked(t, "custom/day-e1", &day)
	c := day.open(t)
	for _, r := range day.Steps {
		if s := r.Sent; s != nil {
			ok(t, c.Result(Ended{Category: s.Cat, Number: s.Match, Seconds: s.Sec, BlueScore: s.Blue, WhiteScore: s.White}))
		}
	}
	k := *c.category("U13F-44")
	ends := func() (who []int32) {
		for _, e := range c.book().ownNow(k, c.data.fights).ends() {
			who = append(who, e.Who)
		}
		return
	}
	if who := ends(); !slices.Equal(who, []int32{55, 51, 54, 53, 52, 56}) {
		t.Error(who)
	}
	if list := c.book().results(k); len(list) != 6 || list[3] != (SheetEnd{4, 53}) || list[4] != (SheetEnd{5, 52}) || list[5] != (SheetEnd{5, 56}) {
		t.Error(list)
	}
	files, err := c.Site(Site{Statistics: true}, Look{})
	ok(t, err)
	for _, f := range files {
		if f.Name == "medals.json" {
			if b, err := f.Make(); err != nil || !strings.Contains(string(b), `"p1":1`) {
				t.Error(string(b), err)
			}
		}
	}
	c.faults = true
	if who := ends(); !slices.Equal(who, []int32{55, 51, 53, 53, 52, 56}) { // as the picture of the sheet has it
		t.Error(who)
	}
	if list := c.book().results(k); list != nil {
		t.Error(list)
	}
}
