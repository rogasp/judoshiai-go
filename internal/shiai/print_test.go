// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bytes"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"judoshiaigo/internal/paper"
)

var where = map[*Contest]string{} // their files

// printed is a copy of a competition.
func printed(t *testing.T, file string) *Contest {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Skip(err)
	}
	return printedBytes(t, b)
}

func printedBytes(t *testing.T, b []byte) *Contest {
	t.Helper()
	path := t.TempDir() + "/a.shi"
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := open("a.shi", s, 2, func() {}, func(int, int32, string) {})
	if err != nil {
		t.Fatal(err)
	}
	where[c] = path
	t.Cleanup(func() { _ = c.close() })
	if err := c.start(); err != nil {
		t.Fatal(err)
	}
	return c
}

func save(t *testing.T, name string, pages []*paper.Page) {
	t.Helper()
	var b bytes.Buffer
	if err := paper.PDF(&b, name, paper.A4, pages...); err != nil {
		t.Fatal(err)
	}
	if to := os.Getenv("PAPER_OUT"); to != "" {
		if err := os.WriteFile(to+"/"+name+".pdf", b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrintAll(t *testing.T) {
	c := printedBytes(t, Example)
	for _, kind := range []string{Sheets, WeighInSheet, MedalSheet} {
		pages, err := c.Print(kind, nil, Look{Lang: "sv"})
		if err != nil {
			t.Fatal(kind, err)
		}
		if len(pages) < len(c.data.Categories) {
			t.Error(kind, len(pages))
		}
		save(t, "ex-"+kind, pages)
	}
}

// keyed is the competition of the answer key. JudoShiai had the rules of 2018 the first time that file was open (see D-42).
func keyed(t *testing.T) *Contest {
	c := printed(t, os.Getenv("SHIAI_KEY")+"/print-key/stat/km.shi")
	for k, v := range map[string]string{"Rules2018": "1", "Rules2025": "0", "IpponValue": "20", "WazaariValue": "2", "YukoValue": "0", "HanteiValue": "0", "KeepLosersPoints": "0"} {
		c.data.Info[k] = v
	}
	return c
}

func TestPrintKey(t *testing.T) {
	c := keyed(t)
	for _, kind := range []string{Sheets, WeighInSheet, MedalSheet} {
		pages, err := c.Print(kind, nil, Look{Lang: "en"})
		if err != nil {
			t.Fatal(err)
		}
		save(t, "key-"+kind, pages)
	}
}

func TestStartTime(t *testing.T) {
	for in, want := range map[string]int{"9:00": 32400, "0930": 34200, "9.15": 33300, "": 0, "24:00": 0, "9:75": 32820, "10:05:30": 36300} {
		if got := startTime(in); got != want {
			t.Error(in, got, want)
		}
	}
}

func TestScheduleKey(t *testing.T) {
	c := keyed(t)
	pg := c.Schedule(Plan{Start: "9:00"}, Look{Lang: "en"})
	save(t, "key-schedule", []*paper.Page{pg})
	want := []string{"PRELIMINARY SCHEDULE", "Hundramannaslaget    Testbyhallen", " 9:00", "U11-34", "U13-46", " 9:30", "U13F-44", "U18F-57", "10:00", "U15F-52", "Senior-73",
		"10:30", "U18-66", "11:00", "SeniorF-63", "11:30", "Senior+90", "TATAMI 1", "TATAMI 2", "TATAMI 3"}
	if got := pg.Texts(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Error(got)
	}
	save(t, "key-schedule2", []*paper.Page{c.Schedule(Plan{Portrait: true}, Look{Lang: "sv"}), c.Schedule(Plan{Compressed: true, Step: 15}, Look{Lang: "sv"})})
}

// wide is a competition with most of the drawing systems, played by chance but always the same: some finished, one in the
// middle, one drawn and one not. Some names are hard to write, one is hidden, one athlete is out.
func wide(t *testing.T) *Contest {
	t.Helper()
	c := printedBytes(t, Example)
	luck := rand.New(rand.NewPCG(5, 11)) //nolint:gosec // it is only a game
	c.dice = luck.IntN
	clock := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return clock }
	index := map[string]int32{}
	for _, k := range c.data.Categories {
		index[k.Name] = k.Index
	}
	for name, want := range map[string]int32{"U13-42": 2, "U15-55": 3, "U11-34": 1, "U13F-44": 2, "U15F-52": 15, "U18-66": 10, "U13-46": 9, "Senior-73": 16} {
		ok(t, c.EditCategory(index[name], CategoryEdit{Wanted: &want}))
	}
	people := c.data.People
	yes := true
	ok(t, c.Edit(people[2].Index, Edit{Last: text(`Öl & <b>Sön</b>`), Club: text(`Klubb "Å" & Co`)}))
	ok(t, c.Edit(people[20].Index, Edit{Last: text("Щука"), First: text("Ірина"), Club: text("Ærø Kampkunst")}))
	ok(t, c.Edit(people[5].Index, Edit{Hide: &yes, Last: text("Hemlig"), First: text("Mycket")}))
	draw := []int32{}
	for name, i := range index {
		if name != "U18F-57" {
			draw = append(draw, i)
		}
	}
	slices.Sort(draw)
	_, _, err := c.DrawCategories(draw)
	ok(t, err)
	senior := 0
	for range 400 {
		done := true
		for mat := int32(1); mat <= 3; mat++ {
			list := c.order[mat]
			i := slices.IndexFunc(list, func(n next) bool {
				return n.category != index["Senior+90"] && (n.category != index["Senior-73"] || senior < 9)
			})
			if i < 0 {
				continue
			}
			done = false
			n := list[i]
			if n.category == index["Senior-73"] {
				senior++
			}
			r := Ended{Category: n.category, Number: n.number, Seconds: 5 + luck.Int32N(235)}
			won, lost := []int32{0x10000, 0x01000, 0x00100, 0x02000, 0x11001}[luck.IntN(5)], []int32{0, 0, 0x00100, 1, 2}[luck.IntN(5)]
			if won <= lost {
				won, lost = 0x10000, 0
			}
			if luck.IntN(5) == 0 {
				r.Legend, r.Seconds = 0x100, r.Seconds+240
			}
			if r.BlueScore, r.WhiteScore = won, lost; luck.IntN(2) == 0 {
				r.BlueScore, r.WhiteScore = lost, won
			}
			ok(t, c.Result(r))
			clock = clock.Add(time.Minute)
		}
		if done {
			break
		}
	}
	return c
}

func TestWide(t *testing.T) {
	c := wide(t)
	for _, k := range c.List().Categories {
		t.Log(k.Name, k.System, k.Is)
	}
	if to := os.Getenv("PAPER_OUT"); to != "" {
		b, err := os.ReadFile(where[c])
		ok(t, err)
		ok(t, os.WriteFile(to+"/wide.shi", b, 0o600))
	}
	pages, err := c.Print(Sheets, nil, Look{Lang: "sv"})
	ok(t, err)
	save(t, "wide", pages)
}

func TestFiles(t *testing.T) {
	key := os.Getenv("SHIAI_KEY") + "/print-key2"
	c := printed(t, key+"/km.shi")
	for name, want := range map[string]MatchFile{"all": {false, true, true, false, true, true, true}, "um": {Started: true, Unmatched: true}} {
		b, err := os.ReadFile(key + "/" + name + ".csv")
		ok(t, err)
		theirs, ours := strings.Split(string(b), "\r\n"), strings.Split(c.MatchCSV(want, func(s string) string { return s }), "\r\n")
		t.Log(name, len(theirs), len(ours))
		for i := range max(len(theirs), len(ours)) {
			a, b := "", ""
			if i < len(theirs) {
				a = strings.ReplaceAll(theirs[i], `"Å"`, `""Å""`)
			}
			if i < len(ours) {
				b = ours[i]
			}
			if a != b {
				t.Error(i, "\n", a, "\n", b)
			}
		}
	}
}

func TestPaperMark(t *testing.T) {
	c := wide(t)
	k := cat(c, "Senior-73")
	c.Printed([]int32{k.Index, 9999})
	if !cat(c, "Senior-73").Paper || cat(c, "U11-30").Paper {
		t.Error("the mark is wrong")
	}
	for _, f := range c.data.fights {
		if f.category == k.Index && !f.fought() && f.blue > realPerson && f.white > realPerson {
			ok(t, c.SetPoints(k.Index, f.number, true, 10))
			break
		}
	}
	if cat(c, "Senior-73").Paper {
		t.Error("still marked after a new result")
	}
}

func TestCards(t *testing.T) {
	c := printedBytes(t, Example)
	chosen := []int32{19, 18, 21, 22, 20}
	pages, err := c.Cards(chosen, CardPlan{}, Look{Lang: "en"})
	ok(t, err)
	save(t, "cards", pages)
	if len(pages) != 1 {
		t.Fatal(len(pages))
	}
	// in the order they were chosen in
	want := []string{"U11F-32", "Exempel JK", "Exempelmäki, Petra", "Weight:", "0019"}
	if got := pages[0].Texts()[:5]; !slices.Equal(got, want) {
		t.Error(got)
	}
	for plan, n := range map[CardPlan]int{{OneByOne: true}: 5, {Size: "A5"}: 2, {Size: "A6", Landscape: true}: 5, {Landscape: true}: 1} {
		if pages, err = c.Cards(chosen, plan, Look{}); err != nil || len(pages) != n {
			t.Error(plan, len(pages), err)
		}
	}
}

func TestAllCards(t *testing.T) {
	pages, err := printedBytes(t, Example).Cards(nil, CardPlan{Size: "A6"}, Look{Lang: "en"})
	ok(t, err)
	var clubs []string
	for _, p := range pages {
		for i, s := range p.Texts() {
			if i%5 == 1 {
				clubs = append(clubs, s[:5]) // a long one is cut
			}
		}
	}
	if len(clubs) < 100 || !slices.IsSorted(clubs) {
		t.Error(clubs)
	}
}

func TestMatchFile(t *testing.T) {
	got := wide(t).MatchCSV(MatchFile{Finished: true}, func(s string) string { return s })
	if !strings.Contains(got, `"Milo Öl & <b>Sön</b>, Klubb ""Å"" & Co"`) {
		t.Error("the quote is not written twice")
	}
	if strings.Contains(got, "Senior-73") || strings.Contains(got, "Senior+90") {
		t.Error("only the finished were asked for")
	}
}
