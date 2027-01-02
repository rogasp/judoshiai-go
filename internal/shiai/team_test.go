// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"judoshiaigo/internal/wire"
)

var teamDays = []string{"pool4", "knock6", "best2", "knock5", "pool3", "two7", "ijf9"}

type teamDay struct {
	File  []byte
	Steps []recorded
	Names map[int32][3]string
	Asked [][]any
}

func (d teamDay) open(t *testing.T) *Contest {
	t.Helper()
	path := filepath.Join(t.TempDir(), "teams.shi")
	ok(t, os.WriteFile(path, d.File, 0o600))
	s, err := OpenFile(path)
	ok(t, err)
	return opened(t, path, s)
}

// What JudoShiai 4.4.2 did in competitions with teams, when a clock sent results at random, and corrected some. The
// days have pools and knockouts, with and without ordinary categories on the same mat, and every setting for teams.
func TestTeamsAsRecorded(t *testing.T) {
	for _, name := range teamDays {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var day teamDay
			unpacked(t, "teams-"+name, &day)
			c := day.open(t)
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
			for _, q := range day.Asked { // what JudoShiai answered when it was asked for names
				index, n := int32(q[0].(float64)), wire.Name{}
				if a := c.nameOf(index); a != nil {
					n = *a
				}
				if got := [...]string{n.Last, n.First, n.Club}; got != [...]string{q[1].(string), q[2].(string), q[3].(string)} {
					t.Error("asked for", index, got, q)
				}
			}
			start := c.now()
			ok(t, c.reorder())
			db := map[int][]int32{}
			for at, r := range day.Steps {
				c.now = func() time.Time { return start.Add(time.Duration(r.At * float64(time.Second))) }
				rows := len(db)
				for i, w := range r.Rows {
					db[i] = w
				}
				c.dice = func(n int) int { // the class that was drawn then
					for i, x := range r.Rows {
						if i < rows || x[1] != extraMatch {
							continue
						}
						var from []int32
						for i := range len(db) {
							if w := db[i]; w[0] == x[0]&^classMask && (w[6] != 0) != (w[7] != 0) && (w[8] != 0 || c.book().is("ExtraMatchIfOneCompMissing")) {
								from = append(from, w[1])
							}
						}
						if len(from) != n {
							t.Fatalf("step %d: drawn from %d, want %v", at, n, from)
						}
						return slices.Index(from, x[0]>>classShift)
					}
					t.Fatalf("step %d: nothing was drawn", at)
					return 0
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
						t.Fatalf("step %d, %+v, row %d:\n got %v\nwant %v", at, r.Sent, i, got, w)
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
					got := fmt.Sprint(n.Category, n.Number, n.Minutes, n.MatchTime, n.GSTime, n.RepTime, min(n.RestTime, 1), []int32{int32(n.Ippon), int32(n.Wazaari), int32(n.Yuko), int32(n.Koka)},
						n.Cat1, n.Cat2, ours, []int32{n.Flags, n.Round})
					want := fmt.Sprint(w.Cat, w.Match, w.Minutes, w.MT, w.GS, w.Rep, min(w.Rest, 1), w.Pins, w.C1, w.C2, [4]string{w.B1, w.W1, w.B2, w.W2}, w.Flags)
					if got != want {
						t.Fatalf("step %d, mat %d:\n got %s\nwant %s", at, mat, got, want)
					}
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

// The same for what is done by hand: matches dragged, frozen and delayed, results set, corrected and taken back,
// somebody put in the place of another, rounds moved to other mats.
func TestTeamsByHandAsRecorded(t *testing.T) {
	for _, name := range teamDays {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var day teamDay
			unpacked(t, "teams-"+name, &day)
			var steps []struct {
				byHand
				Dice []int
			}
			unpacked(t, "teamhand-"+name, &steps)
			c := day.open(t)
			c.faults = true
			start := time.Unix(1798700000, 0)
			c.now = func() time.Time { return start }
			ok(t, c.reorder())
			var rows [][]int32
			queues := map[int32][][2]int32{}
			for i, s := range steps {
				if i == 0 {
					ok(t, json.Unmarshal(s.Rows, &rows))
				} else {
					ch := map[int][]int32{}
					ok(t, json.Unmarshal(s.Rows, &ch))
					for at := range len(rows) + len(ch) {
						if r, changed := ch[at]; changed && at < len(rows) {
							rows[at] = r
						} else if changed {
							rows = append(rows, r)
						}
					}
					c.now = func() time.Time { return start.Add(time.Duration(s.At) * time.Second) }
					c.dice = func(n int) int {
						if len(s.Dice) == 0 {
							t.Fatalf("step %d, %s: nothing was drawn", i, s.Cmd)
						}
						v := s.Dice[0] % n
						s.Dice = s.Dice[1:]
						return v
					}
					if err := again(c, s.Cmd); err != nil {
						t.Fatalf("step %d, %s: %v", i, s.Cmd, err)
					}
				}
				if slices.ContainsFunc(rows, func(r []int32) bool { return r[0] == 0 }) {
					return // deviation D-185: a match of no category
				}
				for m, q := range s.Q {
					queues[m] = q
				}
				d, err := c.store.Load()
				ok(t, err)
				if len(d.fights) != len(rows) {
					t.Fatalf("step %d, %s: %d rows, want %d", i, s.Cmd, len(d.fights), len(rows))
				}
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

// Days at random without the faults of JudoShiai: after every step the weight classes are of the teams that meet, the
// result between teams is what they come to, and there is an extra match only when it is needed.
func TestTeamsAtRandom(t *testing.T) {
	for _, name := range teamDays {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var day teamDay
			unpacked(t, "teams-"+name, &day)
			days := uint64(3)
			if os.Getenv("LONG") != "" {
				days = 25
			}
			for seed := range days {
				c := day.open(t)
				r := rand.New(rand.NewPCG(seed, 7))
				c.dice = r.IntN
				at := c.now()
				c.now = func() time.Time { return at }
				ok(t, c.reorder())
				event := int32(10014)
				for step := range 150 {
					at = at.Add(time.Duration(r.IntN(200)) * time.Second)
					var subs, comes []fight
					for _, f := range c.data.fights {
						if f.sub() != 0 {
							subs = append(subs, f)
						}
					}
					for _, q := range c.order {
						if len(q) > 0 && q[0].blue > realPerson && q[0].white > realPerson {
							comes = append(comes, q[0].fight)
						}
					}
					slices.SortFunc(comes, func(a, b fight) int { return int(a.category - b.category) })
					f := subs[r.IntN(len(subs))]
					what := r.IntN(20)
					if what < 15 && len(comes) > 0 {
						f = comes[r.IntN(len(comes))]
					} else if what < 17 {
						var old []fight
						for _, f := range subs {
							if f.fought() {
								old = append(old, f)
							}
						}
						if len(old) == 0 {
							continue
						}
						f = old[r.IntN(len(old))]
					}
					var err error
					switch {
					case what < 17:
						e := Ended{Category: f.part(), Number: f.number, Seconds: int32(r.IntN(240))}
						if k := r.IntN(8); k == 0 {
							e.BlueVote, e.WhiteVote = true, true
						} else if k < 5 {
							e.BlueScore = 0x10000
						} else {
							e.WhiteScore = 0x1000
						}
						err = c.Result(e)
					case what == 17:
						err = c.ClearScore(f.part(), f.number)
					case what == 18:
						who := c.data.People[r.IntN(len(c.data.People))]
						if who.Category == "Lagcupen" || f.blue < firstPerson || f.white < firstPerson {
							continue
						}
						err = c.Instead(f.part(), f.number, r.IntN(2) == 0, who.Index)
					default:
						err = c.MoveRounds(event, []RoundTo{{roundOf(c.book().cat(event).round(f.sub())), int32(r.IntN(3))}})
					}
					if err != nil {
						t.Fatalf("step %d, %d: %v", step, what, err)
					}
					checkTeams(t, c, event, fmt.Sprintf("seed %d step %d, %d on %s", seed, step, what, c.book().label(f)))
				}
			}
		})
	}
}

func checkTeams(t *testing.T, c *Contest, event int32, at string) {
	t.Helper()
	d, err := c.store.Load()
	ok(t, err)
	if !slices.Equal(d.fights, c.data.fights) {
		for i := range min(len(d.fights), len(c.data.fights)) {
			if d.fights[i] != c.data.fights[i] {
				t.Fatalf("%s: the file has %v, not %v", at, d.fights[i], c.data.fights[i])
			}
		}
		t.Fatalf("%s: the file has %d matches, not %d", at, len(d.fights), len(c.data.fights))
	}
	k := c.desk()
	classes, kind := len(k.classes(k.name(event))), *k.cat(event)
	isTeam := func(who int32) bool { p := k.athlete(who); return p != nil && p.Category == kind.Name }
	for _, m := range k.fights {
		if m.category != event {
			if k.cat(m.category) == nil {
				t.Fatalf("%s: a match of no category: %v", at, m)
			}
			continue
		}
		part, n, extra := event|m.number<<subShift, 0, 0
		for _, f := range k.fights {
			if f.part() != part {
				continue
			}
			if n++; f.number == extraMatch {
				extra++
				continue
			}
			for side, who := range []int32{f.blue, f.white} {
				if team := []int32{m.blue, m.white}[side]; who != team && (isTeam(who) || team < firstPerson) {
					t.Fatalf("%s: match %d is %d - %d, but class %d %d - %d", at, m.number, m.blue, m.white, f.number, f.blue, f.white)
				}
			}
		}
		if n-extra != classes || extra > 1 {
			t.Fatalf("%s: match %d has %d classes and %d more", at, m.number, n-extra, extra)
		}
		s, all := k.tally(part, false), k.tally(part, true)
		done := s.left == 0 && (!s.equal() || all.left == 0 && extra == 1 && !all.equal())
		skipped := k.is("SkipUnnecessaryMatches") && max(all.wins[0], all.wins[1]) > all.all/2
		if m.blue > realPerson && m.white > realPerson && m.fought() != (done || skipped) {
			t.Fatalf("%s: match %d is %d - %d, with %+v", at, m.number, m.bluePoints, m.whitePoints, all)
		}
		if extra == 1 && s.left != 0 && slices.ContainsFunc(slices.Collect(maps.Values(k.order)), func(q []next) bool {
			return slices.ContainsFunc(q, func(f next) bool { return f.part() == part && f.number == extraMatch })
		}) {
			t.Fatalf("%s: the extra match of %d comes before the classes are done", at, m.number)
		}
		if extra == 1 && s.left == 0 && !s.equal() {
			t.Fatalf("%s: match %d has an extra match that is not needed", at, m.number)
		}
	}
}

// TestTeamFilesKey compares the web pages and the lists of matches.
func TestTeamFilesKey(t *testing.T) {
	key := os.Getenv("SHIAI_KEY") + "/team-lab/web/"
	if key == "/team-lab/web/" {
		t.Skip("needs what JudoShiai wrote")
	}
	for _, name := range teamDays {
		for _, part := range []string{"half", "end"} {
			t.Run(name+"-"+part, func(t *testing.T) {
				dir := key + name + "-" + part + "/"
				c := printed(t, dir+"start.shi")
				c.faults = true
				sameSite(t, c, dir+"stat", Site{Statistics: true})
				sameSite(t, c, dir+"auto", Site{Statistics: true, Auto: true})
				for file, want := range map[string]MatchFile{"all": {true, true, true, false, true, true, true}, "um": {Started: true, Unmatched: true}} {
					b, err := os.ReadFile(dir + file + ".csv")
					ok(t, err)
					theirs, ours := strings.Split(string(b), "\r\n"), strings.Split(c.MatchCSV(want, func(s string) string { return s }), "\r\n")
					for i := range max(len(theirs), len(ours)) {
						a, b := "", ""
						if i < len(theirs) {
							a = theirs[i]
						}
						if i < len(ours) {
							b = ours[i]
						}
						if a != b {
							t.Errorf("%s %d:\n%s\n%s", file, i, a, b)
							break
						}
					}
				}
			})
		}
	}
}

// TestTeamPaper writes our sheets beside those of JudoShiai, to be looked at.
func TestTeamPaper(t *testing.T) {
	key, to := os.Getenv("SHIAI_KEY")+"/team-lab/web/", os.Getenv("PAPER_OUT")
	if to == "" {
		t.Skip("only for looking")
	}
	for _, name := range teamDays {
		for _, part := range []string{"half", "end"} {
			c := printed(t, key+name+"-"+part+"/start.shi")
			c.faults = true
			for page := 0; ; page++ {
				pg, _, pages := c.Leaf(10014, page, Look{Lang: "en"}, nil)
				var b bytes.Buffer
				ok(t, pg.PNG(&b, 2))
				ok(t, os.WriteFile(fmt.Sprintf("%s/%s-%s-%d.png", to, name, part, page), b.Bytes(), 0o600))
				if page+1 >= pages {
					break
				}
			}
		}
	}
}

// TestTeamsMade makes teams the way JudoShiai's windows do, and compares with what it wrote in a file.
func TestTeamsMade(t *testing.T) {
	c, _ := example(t)
	event, text, one := "Lagcupen", func(s string) *string { return &s }, int32(1)
	ok(t, c.AddCategory(CategoryEdit{Name: &event, Mat: &one, Teams: "event"}))
	k := *c.category(event)
	if k.Deleted != TeamEvent {
		t.Fatal(k)
	}
	if c.AddTeam(k.Index, "Norrby", nil) == nil {
		t.Error("a team without weight classes")
	}
	a := c.Ages(k.Index)
	ok(t, c.SetAges([]AgeChange{{Now: a.Teams}}, nil, true))
	members := []Member{{"Provberg", "Nils"}, {"Norrby", "-73"}, {"", ""}, {"Norrby", "-90"}, {"Norrby", "+90"}}
	ok(t, c.AddTeam(k.Index, "Norrby", members))
	if err := c.AddTeam(k.Index, "Norrby", members); err == nil || !strings.Contains(err.Error(), "already exists!") {
		t.Error(err)
	}
	team := *c.category("Norrby")
	if team.Deleted != Team || team.Count != 5 || team.Index != k.Index+1 {
		t.Error(team)
	}
	got := ""
	for _, p := range c.data.People {
		if p.Category == event || p.Category == "Norrby" {
			got += fmt.Sprintf("%s|%s|%s|%s|%s|%d;", p.Last, p.First, p.Club, p.RegCategory, p.Category, p.Visible)
		}
	}
	if want := "Norrby||||Lagcupen|1;Provberg|Nils|Norrby|-66|Norrby|1;Norrby|-73|Norrby|-73|Norrby|1;Norrby|-90|Norrby|-90|Norrby|1;Norrby|+90|Norrby|+90|Norrby|1;"; got != want {
		t.Error(got)
	}
	// Two that were entered as competitors get their members at once.
	for _, name := range []string{"Askby", "Zorby"} {
		_, err := c.Add(Edit{Last: text(name), Category: &event})
		ok(t, err)
	}
	n, err := c.AddMembers(k.Index)
	ok(t, err)
	if b := c.book(); n != 2 || len(b.members("ASKBY")) != 5 || b.teams()[[2]string{"ZORBY", "-81"}] == 0 {
		t.Error(n, len(b.members("ASKBY")))
	}
	// The weight classes go with a new name.
	now := "Cupen"
	ok(t, c.EditCategory(k.Index, CategoryEdit{Name: &now}))
	if b := c.book(); len(b.classes("Cupen")) != 5 || len(b.classes("Lagcupen")) != 0 || len(b.members("Cupen")) != 3 {
		t.Error(b.classes("Cupen"), b.classes("Lagcupen"))
	}
	_, _, err = c.DrawCategories([]int32{k.Index})
	ok(t, err)
	if c.AddTeam(k.Index, "Mellby", members) == nil {
		t.Error("a team came into a draw")
	}
	day := c.Day()
	at := slices.IndexFunc(day.Categories, func(d DayCat) bool { return d.Index == k.Index })
	d := day.Categories[at]
	if d.Times != 5 || d.Part.All != 3 || len(d.Matches) != 15 || d.Matches[0].Label != "1/-66" || d.Matches[6].Label != "2/-73" {
		t.Errorf("%+v", d)
	}
	// Somebody else, and a new name for a team: the match still knows the teams, and the weight classes find their own.
	m := d.Matches[0]
	if m.Teams == nil || m.Teams[0] < realPerson || *m.Teams == m.Who && c.person(m.Who[0]).Category != now {
		t.Fatalf("%+v", m)
	}
	before, was := c.data.copied(), c.book()
	was.Data = before
	ok(t, c.Instead(m.In, m.Number, true, c.data.People[0].Index))
	if l := differences(before, c.data, was, c.book(), nil); len(l) != 1 || l[0].What != "another competitor" || l[0].Now != c.data.People[0].name() || l[0].Was == "" || l[0].Was == l[0].Now {
		t.Errorf("%+v", l)
	}
	if pg, _, _ := c.Leaf(c.category("Norrby").Index, 0, Look{}, nil); !strings.Contains(pg.SVG(), ": 5<") {
		t.Error(pg.SVG())
	}
	lag := "Laget"
	ok(t, c.EditCategory(c.category("Norrby").Index, CategoryEdit{Name: &lag}))
	day = c.Day()
	after := day.Categories[at].Matches
	if after[0].Who[0] != c.data.People[0].Index || *after[0].Teams != *m.Teams {
		t.Errorf("%+v", after[0])
	}
	b := c.book()
	if len(b.members("Norrby")) != 0 || len(b.members(lag)) != 4 {
		t.Error(b.members(lag))
	}
	for i := range after[1:] {
		if after[i+1].Who != d.Matches[i+1].Who {
			t.Error(after[i+1], d.Matches[i+1])
		}
	}
	if n := c.nameOf(k.Index | 2<<classShift); n == nil || n.Last != "Cupen (-73)" {
		t.Error(n)
	}
}

// TestTeamMedals: the weight classes of the final go with it. deviation D-191
func TestTeamMedals(t *testing.T) {
	var file teamDay
	unpacked(t, "teams-knock6", &file)
	c := file.open(t)
	c.still.Store(true)
	ok(t, c.MoveMedals([4]Medal{{2, true}, {}, {}, {}}))
	n := 0
	for _, f := range c.data.fights {
		if k := c.book().cat(f.category); k.Deleted&TeamEvent != 0 && f.sub() != 0 && k.decides(f.sub())&flagGold != 0 {
			if n++; f.mat != 2 || f.comment != isWaiting {
				t.Errorf("%+v", f)
			}
		}
	}
	if n == 0 {
		t.Error("no final")
	}
	for _, d := range c.Day().Delayed {
		if !strings.Contains(d.Title, "-") && !strings.Contains(d.Title, "+") {
			t.Error(d.Title)
		}
	}
}

// TestTeamsMadeAsRecorded makes the teams that somebody made in the windows of JudoShiai 4.4.2, and the two files are the same.
func TestTeamsMadeAsRecorded(t *testing.T) {
	var d struct{ Before, After []byte }
	unpacked(t, "teams-made", &d)
	c, want := teamDay{File: d.Before}.open(t), teamDay{File: d.After}.open(t)
	event, mat := "Lagcupen", want.category("Lagcupen").Mat
	ok(t, c.AddCategory(CategoryEdit{Name: &event, Mat: &mat, Teams: "event"}))
	k := c.category(event).Index
	ok(t, c.SetAges([]AgeChange{{Now: c.Ages(k).Teams}}, nil, true))
	for _, name := range []string{"Norrby", "Soderby", "Osterby", "Vasterby"} {
		members := []Member{{name, "Nils"}, {name, "Olle"}, {name, "-81"}, {name, "-90"}, {name, "+90"}}
		if name == "Norrby" {
			members[0].Last, members[1].Last = "Provberg", "Testsson"
		}
		ok(t, c.AddTeam(k, name, members))
	}
	rows := func(c *Contest) []string {
		var out []string
		for _, p := range c.data.People {
			out = append(out, fmt.Sprintf("%+v", p))
		}
		for _, k := range c.data.Categories {
			out = append(out, fmt.Sprintf("%+v", k))
		}
		for _, name := range c.book().classes(event) {
			out = append(out, name)
		}
		return append(out, fmt.Sprintf("%+v", c.Ages(k).Ages))
	}
	got, should := rows(c), rows(want)
	for i := range max(len(got), len(should)) {
		if i >= len(got) || i >= len(should) || got[i] != should[i] {
			t.Fatalf("row %d of %d and %d\n%v\n%v", i, len(got), len(should), got[min(i, len(got)-1)], should[min(i, len(should)-1)])
		}
	}
}
