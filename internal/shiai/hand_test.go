// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func unpacked(t *testing.T, name string, to any) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name+".json.gz"))
	ok(t, err)
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	ok(t, err)
	ok(t, json.NewDecoder(z).Decode(to))
}

type byHand struct {
	At   int64
	Cmd  string
	Rows json.RawMessage
	Q    map[int32][][2]int32
	Won  map[int32][3]int32
}

// What JudoShiai 4.4.2 did with the same file and the same clicks, in days where nearly everything is done
// by hand: matches dragged, frozen, delayed, results set and taken back, rounds moved to other mats.
func TestByHandAsRecorded(t *testing.T) {
	for _, name := range []string{"day0-1", "day0-5", "day1-2", "day1-6", "day2-3", "edge-4", "day0-7", "day2-8", "edge-9"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var steps []byHand
			unpacked(t, "hand-"+name, &steps)
			c := copied(t, strings.SplitN(name, "-", 2)[0]+".shi")
			start := time.Unix(1798700000, 0)
			c.now = func() time.Time { return start }
			c.faults = true
			ok(t, c.reorder())
			var rows [][]int32
			queues := map[int32][][2]int32{}
			for i, s := range steps {
				if i == 0 {
					ok(t, json.Unmarshal(s.Rows, &rows))
				} else {
					ch := map[int][]int32{}
					ok(t, json.Unmarshal(s.Rows, &ch))
					for at, r := range ch {
						rows[at] = r
					}
					c.now = func() time.Time { return start.Add(time.Duration(s.At) * time.Second) }
					if err := again(c, s.Cmd); err != nil {
						t.Fatalf("step %d, %s: %v", i, s.Cmd, err)
					}
				}
				for m, q := range s.Q {
					queues[m] = q
				}
				for m, w := range s.Won {
					// JudoShiai names the second one without points, and by hantei only: deviation D-59.
					f, at := c.desk().fight(w[0], w[1]), strings.Fields(s.Cmd)
					if w[0] == 0 || !f.fought() || steps[max(i-1, 0)].Won[m] == w || at[0] == "score" && at[5] == "1" {
						continue
					}
					if got := c.won[m]; got != (won{w[0], w[1], w[2]}) {
						t.Fatalf("step %d, %s: mat %d was won by %v, want %v", i, s.Cmd, m, got, w)
					}
				}
				d, err := c.store.Load()
				ok(t, err)
				for at, w := range rows {
					f := d.fights[at]
					got := []int32{f.category, f.number, f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.comment, f.mat, f.order, f.legend}
					if !slices.Equal(got, w) {
						t.Fatalf("step %d, %s, row %d:\n got %v\nwant %v", i, s.Cmd, at, got, w)
					}
				}
				for m, q := range c.Day().Mats {
					var got [][2]int32
					for _, n := range q.Next {
						got = append(got, [2]int32{n.Category, n.Number})
					}
					if fmt.Sprint(got) != fmt.Sprint(queues[int32(m)+1]) {
						t.Fatalf("step %d, %s, mat %d:\n got %v\nwant %v", i, s.Cmd, m+1, got, queues[int32(m)+1])
					}
				}
			}
		})
	}
}

func again(c *Contest, cmd string) error {
	at := strings.Fields(strings.ReplaceAll(cmd, "|", " "))
	n := make([]int32, 12)
	for i, s := range at[1:] {
		if v, err := strconv.Atoi(s); err == nil && i < len(n) {
			n[i] = int32(v)
		}
	}
	switch at[0] {
	case "clock":
		return nil
	case "move":
		return c.Drop(n[0], n[1], n[2], int(n[3]), n[4] != 0)
	case "freeze":
		return c.Freeze(map[int32]string{0: Freeze, 1: UnfreezeExported, 2: UnfreezeImported, 3: UnfreezeThis, 5: UnfreezeThese}[n[3]], n[0], n[1], n[2])
	case "comment", "matcomment":
		return c.Comment(n[0], n[1], n[2], at[0] == "matcomment")
	case "points":
		return c.SetPoints(n[0], n[1], n[2] != 0, n[3])
	case "undo":
		if w, ok := c.won[n[0]]; ok {
			return c.Again(n[0], w.category, w.number)
		}
		return nil
	case "score":
		if n[6] != 0 {
			return c.ClearScore(n[0], n[1])
		}
		s := n[2]
		return c.SetScore(n[0], n[1], n[3] != 0, Score{s >> 16 & 15, s >> 12 & 15, s >> 8 & 15, s & 7, s>>20 != 0, n[4] != 0, false, n[5]})
	case "hiki":
		return c.SetScore(n[0], n[1], n[2] != 0, Score{Draw: true})
	case "change":
		return c.Instead(n[0], n[1], n[2] != 0, n[3])
	case "time":
		return c.SetTime(n[0], n[1], n[2])
	case "round":
		return c.work(func(k *desk) error {
			for _, s := range strings.Split(cmd, "|")[1:] {
				k.send(n[0], n[1], func(m int32) bool { return strconv.Itoa(int(m)) == s })
			}
			k.all()
			return nil
		})
	}
	return fmt.Errorf("what is %s", cmd)
}

// Faults of JudoShiai that were seen there with the same clicks, and that are not here.
func TestShidoIsLowered(t *testing.T) {
	for _, faults := range []bool{false, true} {
		c := copied(t, "day0.shi")
		c.faults = faults
		n := c.order[1][0]
		row := func() fight { return *c.desk().fight(n.category, n.number) }
		ok(t, c.SetScore(n.category, n.number, false, Score{Shido: 3}))
		if f := row(); f.bluePoints != 10 || f.blueScore != 0x10000 {
			t.Fatalf("three shido: %+v", f)
		}
		ok(t, c.SetScore(n.category, n.number, false, Score{Shido: 2}))
		if f := row(); (f.bluePoints == 10) != faults {
			t.Errorf("two shido: %+v", f)
		}
		ok(t, c.SetScore(n.category, n.number, false, Score{Shido: 3}))
		ok(t, c.ClearScore(n.category, n.number))
		if f := row(); f.fought() != faults || (f.blueScore != 0) != faults {
			t.Errorf("cleared: %+v", f)
		}
	}
}

// Fewer shido win only with the rules from before 2018. The file has those of 2025.
func TestShidoDecides(t *testing.T) {
	for _, rules := range []string{"2025", "2018", "2017", ""} {
		old := rules == "2017" || rules == ""
		c := copied(t, "day0.shi")
		c.data.Info["Rules2025"] = "0"
		if rules != "" {
			c.data.Info["Rules"+rules] = "1"
		}
		n := c.order[1][0]
		row := func() fight { return *c.desk().fight(n.category, n.number) }
		ok(t, c.SetScore(n.category, n.number, false, Score{Shido: 2}))
		if f := row(); f.fought() != old || f.whiteScore != 2 {
			t.Errorf("by hand, rules %q: %+v", rules, f)
		}
		ok(t, c.ClearScore(n.category, n.number))
		ok(t, c.Result(Ended{Category: n.category, Number: n.number, Seconds: 180, WhiteScore: 1}))
		if f := row(); f.fought() != old {
			t.Errorf("from the clock, rules %q: %+v", rules, f)
		}
		ok(t, c.ClearScore(n.category, n.number))
		ok(t, c.Result(Ended{Category: n.category, Number: n.number, Seconds: 180, BlueScore: 1, BlueVote: true}))
		if f := row(); f.bluePoints != 1 {
			t.Errorf("hantei, rules %q: %+v", rules, f)
		}
	}
}

func TestWonByVote(t *testing.T) {
	c := copied(t, "day0.shi")
	n := c.order[1][0]
	ok(t, c.SetScore(n.category, n.number, true, Score{Vote: true}))
	if w := c.won[1]; w.who != n.blue {
		t.Errorf("%+v was said to have won, not %d", w, n.blue)
	}
	ok(t, c.Again(1, n.category, n.number))
	if q := c.order[1]; q[0].id() != n.id() || c.won[1] != (won{}) {
		t.Errorf("not next again: %+v", q[0])
	}
	if err := c.Again(1, n.category, n.number); err == nil {
		t.Error("taken back twice")
	}
	ok(t, c.SetTime(n.category, n.number, 125))
	if f := c.desk().fight(n.category, n.number); f.seconds != 125 || f.fought() {
		t.Errorf("the time: %+v", f)
	}
	for _, err := range []error{c.SetTime(n.category, n.number, -1), c.SetTime(n.category, n.number, 6000), c.SetScore(n.category, n.number, true, Score{Ippon: 2}),
		c.SetScore(n.category, n.number, true, Score{Shido: -1}), c.SetPoints(n.category, n.number, true, 11), c.SetPoints(n.category, 99, true, 10), c.Comment(n.category, n.number, 4, false),
		c.Drop(n.category, n.number, 9, 1, false), c.Drop(n.category, n.number, 1, 0, false), c.Freeze(Freeze, 0, 0, 0), c.Freeze("what", 1, 0, 0), c.MoveRounds(n.category, []RoundTo{{1, 9}})} {
		if err == nil {
			t.Error("something wrong was taken")
		}
	}
}

// The rounds are chosen as in the window Move Matches: a pool is one, the halves of a round two.
func TestMoveRounds(t *testing.T) {
	c := copied(t, "day0.shi")
	k := *c.category("t0n16")
	other := k.Mat%3 + 1
	ok(t, c.MoveRounds(k.Index, []RoundTo{{1 | roundUpper, other}, {roundFinal, other}}))
	n := 0
	for _, f := range c.data.fights {
		if f.category != k.Index {
			continue
		}
		r := k.round(f.number)
		if moved := f.mat == other; moved != (r == 1|roundUpper || r == roundFinal) {
			t.Errorf("match %d of round %x is on %d", f.number, r, f.mat)
		} else if moved {
			n++
		}
	}
	if n != 5 {
		t.Errorf("%d matches moved", n)
	}
	for _, k := range c.data.Categories {
		if k.pools() == 1 {
			ok(t, c.MoveRounds(k.Index, []RoundTo{{roundRobin, k.Mat%3 + 1}}))
			if left := c.Day(); slices.ContainsFunc(left.Categories, func(d DayCat) bool { return d.Index == k.Index && d.Part.Left > 0 }) {
				t.Error("not all of the pool was moved")
			}
		}
	}
}

// deviation D-62: the next match has not got both its athletes when the last one is taken back.
func TestAgainBeforeOneWithoutAthletes(t *testing.T) {
	c := copied(t, "day0.shi")
	n := c.order[1][0]
	ok(t, c.SetPoints(n.category, n.number, true, 10))
	at := slices.IndexFunc(c.order[1], func(o next) bool { return o.blue < realPerson && o.white < realPerson })
	if at < 0 {
		t.Fatal("all have athletes")
	}
	empty := c.order[1][at]
	ok(t, c.Drop(empty.category, empty.number, 1, 1, false))
	if first := c.order[1][0]; first.id() != empty.id() {
		t.Fatalf("%+v is first", first)
	}
	second := c.order[1][1]
	ok(t, c.Again(1, n.category, n.number))
	comment := func(n next) int32 { return c.desk().fight(n.category, n.number).comment }
	if comment(n) != isNext || comment(empty) != isPreparing || comment(second) != 0 {
		t.Errorf("%d, %d and %d", comment(n), comment(empty), comment(second))
	}
}

// A match that is dropped where it is stays there.
func TestDropOnItself(t *testing.T) {
	c := copied(t, "day1.shi")
	n := c.order[1][2]
	ok(t, c.Drop(n.category, n.number, 1, 3, false))
	if f := c.desk().fight(n.category, n.number); f.mat != 1 || f.order != 1 || f.comment != 0 || c.order[1][2].id() != n.id() {
		t.Errorf("%+v", f)
	}
}
