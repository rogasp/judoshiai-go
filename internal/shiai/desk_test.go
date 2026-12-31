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
	Sent *struct{ T, Cat, Match, Sec, Blue, White int32 }
	Next map[int32]struct {
		Cat, Match, Minutes, MT, GS, Rep, Rest int32
		Pins, Flags                            []int32
		C1, B1, W1, C2, B2, W2                 string
	}
	DB [][]int32
}

func copied(t *testing.T, name string) *Contest {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	ok(t, err)
	path := filepath.Join(t.TempDir(), name)
	ok(t, os.WriteFile(path, b, 0o600))
	s, err := OpenFile(path)
	ok(t, err)
	return opened(t, path, s)
}

func TestAsRecorded(t *testing.T) {
	for _, name := range []string{"two-groups", "one-group"} {
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join("testdata", name+".json"))
			ok(t, err)
			var steps []recorded
			ok(t, json.Unmarshal(b, &steps))
			c := copied(t, "pools.shi")
			if name == "one-group" {
				ok(t, c.EditCategory(10012, CategoryEdit{Group: num(1)}))
			}
			told := map[int32]wire.NextMatch{}
			c.tell = func(m wire.Message) {
				if m.Next != nil {
					told[m.Next.Tatami] = *m.Next
				}
			}
			ok(t, c.reorder())
			start := c.now()
			for at, r := range steps {
				c.now = func() time.Time { return start.Add(time.Duration(at) * 1100 * time.Millisecond) }
				if s := r.Sent; s != nil {
					ok(t, c.Result(Ended{Category: s.Cat, Number: s.Match, Seconds: s.Sec, BlueScore: s.Blue, WhiteScore: s.White}))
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
				if r.DB == nil {
					continue
				}
				d, err := c.store.Load()
				ok(t, err)
				for i, w := range r.DB {
					f := d.fights[i]
					got := []int32{f.category, f.number, f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.comment}
					if !slices.Equal(got, w) {
						t.Fatalf("step %d, row %d:\n got %v\nwant %v", at, i, got, w)
					}
				}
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

