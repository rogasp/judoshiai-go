// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"judoshiaigo/internal/wire"
)

// What JudoShiai 4.4.2 did with the same file and the same results: what it told the clocks, and what the
// rows of its matches were, after each match.
type recorded struct {
	At   float64 // seconds from the start
	Edit []int32 `json:"edit"` // the athlete, and 1 for out
	Sent *struct{ T, Cat, Match, Sec, Blue, White, BV, WV, BH, WH, Leg int32 }
	Next map[int32]struct {
		Cat, Match, Minutes, MT, GS, Rep, Rest int32
		Pins, Flags                            []int32
		C1, B1, W1, C2, B2, W2                 string
	}
	Boards map[int32][][9]int32
	DB     [][]int32
	Rows   map[int][]int32 // those that are not as they were
	Out    []int32         // hansoku-make
}

func copied(t *testing.T, name string) *Contest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	ok(t, err)
	path := filepath.Join(t.TempDir(), filepath.Base(name))
	ok(t, os.WriteFile(path, b, 0o600))
	s, err := OpenFile(path)
	ok(t, err)
	return opened(t, path, s)
}

func TestAsRecorded(t *testing.T) {
	for _, name := range []string{"two-groups", "one-group", "edge", "delay-off", "day0", "day1", "day2", "out0", "out1", "out2"} { // the last six have knockouts and pools on the same mats, and in out0 to out2 athletes are taken out, and in again, during the day
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			day := strings.HasPrefix(name, "day") || strings.HasPrefix(name, "out")
			b, err := os.ReadFile(filepath.Join("testdata", name+".json"))
			ok(t, err)
			var steps []recorded
			ok(t, json.Unmarshal(b, &steps))
			file := "pools.shi"
			if name == "edge" || day {
				file = name + ".shi"
			}
			if name == "delay-off" { // the preference Automatic Match Delay is off
				file = "delay-off.shi"
			}
			c := copied(t, file)
			c.faults = true
			c.Still(name == "delay-off")
			if name == "one-group" {
				ok(t, c.EditCategory(10012, CategoryEdit{Group: num(1)}))
			}
			told, boards := map[int32]wire.NextMatch{}, map[int32][]wire.Match{}
			c.tell = func(m wire.Message) {
				if m.Next != nil {
					told[m.Next.Tatami] = *m.Next
				}
				if m.Matches != nil {
					boards[m.Matches[0].Tatami] = m.Matches
				}
			}
			ok(t, c.reorder())
			start := c.now()
			for at, r := range steps {
				c.now = func() time.Time { return start.Add(time.Duration(at) * 1100 * time.Millisecond) }
				if r.At > 0 {
					c.now = func() time.Time { return start.Add(time.Duration(r.At * float64(time.Second))) }
				}
				if s := r.Sent; s != nil {
					ok(t, c.Result(Ended{Category: s.Cat, Number: s.Match, Seconds: s.Sec, BlueScore: s.Blue, WhiteScore: s.White,
						BlueVote: s.BV != 0, WhiteVote: s.WV != 0, BlueHansoku: s.BH != 0, WhiteHansoku: s.WH != 0, Legend: s.Leg}))
				}
				if r.Edit != nil {
					out := r.Edit[1] != 0
					ok(t, c.Edit(r.Edit[0], Edit{HansokuMake: &out}))
				}
				if day { // only what has changed was written down
					for i, w := range r.Rows {
						steps[0].DB[i] = w
					}
					r.DB = steps[0].DB
				}
				for mat, w := range r.Next {
					n, ours := told[mat], [4]string{}
					for i, s := range []string{n.Blue1, n.White1, n.Blue2, n.White2} {
						ours[i] = wire.Cut(s, 64)
					}
					// How much of the rest is left depends on when it was heard.
					n.RestTime, w.Rest = min(n.RestTime, 1), min(w.Rest, 1)
					bar := func(s string) string { return strings.ReplaceAll(s, "\t", "|") }
					got := fmt.Sprint(n.Category, n.Number, n.Minutes, n.MatchTime, n.GSTime, n.RepTime, n.RestTime, []int32{int32(n.Ippon), int32(n.Wazaari), int32(n.Yuko), int32(n.Koka)},
						n.Cat1, n.Cat2, bar(ours[0]), bar(ours[1]), bar(ours[2]), bar(ours[3]), []int32{n.Flags, n.Round})
					want := fmt.Sprint(w.Cat, w.Match, w.Minutes, w.MT, w.GS, w.Rep, w.Rest, w.Pins, w.C1, w.C2, w.B1, w.W1, w.B2, w.W2, w.Flags)
					if got != want {
						t.Fatalf("step %d, mat %d:\n got %s\nwant %s", at, mat, got, want)
					}
				}
				for mat, w := range r.Boards {
					for i, m := range boards[mat] {
						got := [9]int32{m.Tatami, m.Position, m.Category, m.Number, m.Blue, m.White, m.Flags, min(m.Rest, 1), m.Round}
						if w[i][7] = min(w[i][7], 1); got != w[i] {
							t.Fatalf("step %d, board %d row %d:\n got %v\nwant %v", at, mat, i, got, w[i])
						}
					}
				}
				if r.DB == nil {
					continue
				}
				d, err := c.store.Load()
				ok(t, err)
				if day && at > 0 {
					var out []int32
					for _, p := range d.People {
						if p.Deleted&HansokuMake != 0 {
							out = append(out, p.Index)
						}
					}
					slices.Sort(out)
					slices.Sort(r.Out)
					if !slices.Equal(out, r.Out) {
						t.Fatalf("step %d: out %v, want %v", at, out, r.Out)
					}
				}
				for i, w := range r.DB {
					f := d.fights[i]
					got := []int32{f.category, f.number, f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.comment}
					if !slices.Equal(got, w) {
						t.Fatalf("step %d, row %d:\n got %v\nwant %v", at, i, got, w)
					}
				}
			}
			if name == "edge" || name == "delay-off" || day {
				return
			}
			places := map[string]string{"U11F-32": "Exempelmäki Låtsasdahl Påhittsson Testgren Fiktivdahl"}
			if name == "one-group" {
				places["U18F-57"], places["SeniorF-63"] = "Provström Demovik Mönsterqvist Mallholm", "Provmäki Demoqvist Mallström"
			} else {
				places["U18F-57"], places["SeniorF-63"] = "Mönsterqvist Provström Demovik Mallholm", "Mallström Provmäki Demoqvist"
			}
			for name, want := range places {
				p, got := c.book().standing(*c.category(name), c.data.fights), ""
				for i := 1; i <= int(p.n); i++ {
					got += p.who[p.place[i]].Last + " "
				}
				if got != want+" " || !p.finished {
					t.Errorf("%s: %s", name, got)
				}
			}
		})
	}
}

// How the pools of the recording with every kind of ending came out on JudoShiai's own sheets: wins, points and places.
func TestPlacesAsJudoShiai(t *testing.T) {
	c := copied(t, "ended.shi")
	b := c.book()
	for name, want := range map[string]string{
		"U11-30":    "U11-301 0 0",
		"U11-34":    "U11-342 2 200, U11-341 0 0",
		"U13-42":    "U13-422 2 101, U13-421 1 10",
		"U13-46":    "U13-466 4 201, U13-461 3 111, U13-463 3 100, U13-465 2 200, U13-462 2 1, U13-464 1 0",
		"U15-55":    "U15-552 1 100, U15-551 1 100, U15-553 1 100",
		"U18-66":    "U18-663 5 2, U18-664 4 100, U18-661 3 101, U18-667 3 0, U18-666 2 100, U18-665 2 1, U18-662 1 0",
		"U15F-52":   "U15F-521 1 100, U15F-522 1 100, U15F-523 1 100",
		"U18F-57":   "U18F-573 2 101, U18F-574 1 1, U18F-571 0 0, U18F-572 0 0",
		"Kort-50":   "Kort-504 2 110, Dubbel 2 0, Kort-502 1 0, Kort-503 1 0",
		"U13F-44":   "U13F-441 1 100, U13F-443 1 100, Dubbel 1 10",
		"U11F-32":   "U11F-325 3 300, U11F-324 2 101, U11F-321 2 101, U13-462 1 10, U11F-322 1 0",
		"Senior-73": "Senior-732 1 100, Senior-733 1 100, Senior-731 1 100",
	} {
		k := *c.category(name)
		p := b.standing(k, c.data.fights)
		var got []string
		for i := 1; i <= int(p.n); i++ {
			w := p.place[i]
			got = append(got, fmt.Sprint(p.who[w].Last, " ", p.wins[w], " ", sumText(p.points[w])))
		}
		if s := strings.Join(got, ", "); s != want {
			t.Errorf("%s:\n got %s\nwant %s", name, s, want)
		}
		if tie := name == "Senior-73"; p.tie[0] != tie || cat(c, name).Is != map[bool]string{true: "tie", false: "done"}[tie] {
			t.Errorf("%s: %s", name, cat(c, name).Is)
		}
	}
}
