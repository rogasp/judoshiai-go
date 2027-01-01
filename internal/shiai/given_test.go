// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// asGiven is what CompDesk makes of what is sent, with everything shown.
func asGiven(t *testing.T, x Online) *Given {
	t.Helper()
	g := &Given{Venue: x.Venue, Settings: x.Settings, Mats: x.Mats}
	g.Event.Name, g.Event.StartsOn = x.Name, DayOf(x.Date)
	g.Show.Mats, g.Show.Tree, g.Show.Results = true, true, true
	list := []json.RawMessage{}
	for _, c := range x.Classes {
		list = append(list, c.Content)
	}
	b, err := json.Marshal(list)
	ok(t, err)
	ok(t, json.Unmarshal(b, &g.Classes))
	for i := range g.Classes { // only those who are seen
		k, seen := &g.Classes[i], map[int32]bool{}
		for _, m := range k.Matches {
			for _, who := range []*int32{m.First, m.Second} {
				if who != nil {
					seen[*who] = true
				}
			}
		}
		for _, o := range k.Places {
			seen[o.Athlete] = true
		}
		kept := k.Athletes[:0]
		for _, a := range k.Athletes {
			if seen[a.ID] {
				kept = append(kept, a)
			}
		}
		k.Athletes = kept
	}
	return g
}

func pagesOf(t *testing.T, g *Given) map[string]SiteFile {
	t.Helper()
	files, err := g.Pages("en")
	ok(t, err)
	all := map[string]SiteFile{}
	for _, f := range files {
		all[f.Name] = f
	}
	return all
}

func textOf(t *testing.T, f SiteFile) string {
	t.Helper()
	b, err := f.Make()
	ok(t, err)
	return string(b)
}

var aTime = regexp.MustCompile(`^\d+:\d\d$`)

func minus(a, b []string) (list []string) {
	n := map[string]int{}
	for _, s := range b {
		n[s]++
	}
	for _, s := range a {
		if n[s]--; n[s] < 0 {
			list = append(list, s)
		}
	}
	return
}

// Nothing is on a sheet that is not on that from the hall, and what is missing is known.
func TestGivenSheets(t *testing.T) {
	same, all := 0, 0
	for _, file := range []string{"day0.shi", "day1.shi", "day2.shi", "out0.shi", "out1.shi", "out2.shi", "edge.shi", "ended.shi", "results.shi", "pools.shi"} {
		c := copied(t, file)
		hall, given := c.printer(Look{Lang: "en", NoGrade: true}), asGiven(t, c.Online(OnlineRules{Children: ChildFull})).printer("en")
		for _, k := range hall.inList() {
			g := given.cat(k.Index)
			if g == nil || k.System == 0 {
				continue
			}
			a, b := hall.pages(Sheets, k), given.pages(Sheets, *g)
			if len(a) != len(b) {
				t.Errorf("%s %s has %d pages, not %d", file, k.Name, len(b), len(a))
				continue
			}
			for i := range a {
				if all++; a[i].Sum() == b[i].Sum() {
					same++
					continue
				}
				if more := minus(b[i].Texts(), a[i].Texts()); len(more) > 0 {
					t.Errorf("%s %s page %d has too much: %q", file, k.Name, i, more)
				}
				// The time of a match that both lost, the numbers in a last pool that has not begun, and who has no win.
				less := strings.Join(slices.DeleteFunc(minus(a[i].Texts(), b[i].Texts()), aTime.MatchString), "|")
				if less != "" && less != "1|2|3|4" && less != "4|Test U18F-572, Klubb 35" {
					t.Errorf("%s %s page %d lacks %s", file, k.Name, i, less)
				}
			}
		}
	}
	if t.Logf("%d of %d sheets are the same", same, all); same < all*7/10 {
		t.Error("too few")
	}
}

// The pages have no line that those from the hall do not have.
func TestGivenPages(t *testing.T) {
	c := copied(t, "ended.shi")
	hall, given := map[string]string{}, pagesOf(t, asGiven(t, c.Online(OnlineRules{Children: ChildFull})))
	files, err := c.Site(Site{Statistics: true, Auto: true}, Look{Lang: "en", NoGrade: true})
	ok(t, err)
	for _, f := range files {
		if hall[f.Name] = ""; strings.HasSuffix(f.Name, ".html") {
			hall[f.Name] = textOf(t, f)
		}
	}
	bothLost := regexp.MustCompile(`(= - =.*<td>)\d+:\d\d(</td></tr>)`)
	for name, f := range given {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		want, is := hall[name]
		if !is {
			t.Errorf("%s is only here", name)
			continue
		}
		lines := func(s string) []string { return strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") }
		more := minus(lines(textOf(t, f)), lines(bothLost.ReplaceAllString(want, "$1$2")))
		switch name {
		case "statistics.html": // all together, without the age groups
			total := func(s string) (list []string) {
				for _, m := range regexp.MustCompile(`<td class="stat1">([^:]*:)<td>([^<]*)`).FindAllStringSubmatch(s, -1) {
					if m[1] != "Time:" && m[1] != "Golden score:" {
						list = append(list, m[1]+strings.TrimSpace(m[2]))
					}
				}
				return list
			}
			if a, b := total(textOf(t, f)), total(want); len(a) < 6 || !slices.Equal(a, b) {
				t.Errorf("%q, not %q", a, b)
			}
			continue
		case "nextmatches.html", "nextm.html": // the same without the row with who won last
			if strings.Contains(textOf(t, f), "yellow") {
				t.Errorf("%s has who won last", name)
			}
			more = slices.DeleteFunc(more, func(s string) bool { return strings.HasPrefix(s, `<td><table class="nextm" id="nmtbl">`) })
		}
		if len(more) > 0 {
			t.Errorf("%s: %q", name, more)
		}
	}
	for name := range hall {
		if _, is := given[name]; !is && strings.HasSuffix(name, ".html") {
			t.Logf("no %s", name)
		}
	}
	for name := range given {
		if strings.HasSuffix(name, ".json") || strings.HasPrefix(name, "c-") || strings.HasSuffix(name, ".pdf") || strings.HasSuffix(name, ".js") || name == "coach.html" {
			t.Errorf("%s is not to be there", name)
		}
	}
}

func allText(t *testing.T, g *Given) string {
	t.Helper()
	var b strings.Builder
	for name, f := range pagesOf(t, g) {
		b.WriteString(name + "\n")
		if !strings.HasSuffix(name, ".png") {
			b.WriteString(textOf(t, f))
		}
	}
	p := g.printer("en")
	for _, k := range p.Categories {
		for _, pg := range p.pages(Sheets, k) {
			b.WriteString(strings.Join(pg.Texts(), "\n"))
		}
	}
	return b.String()
}

func TestGivenNames(t *testing.T) {
	g := asGiven(t, copied(t, "ended.shi").Online(OnlineRules{Children: ChildFull}))
	k := &g.Classes[slices.IndexFunc(g.Classes, func(k givenClass) bool { return len(k.Athletes) > 2 })]
	hidden, child, bad := &k.Athletes[0], &k.Athletes[1], &k.Athletes[2]
	secret := hidden.First + " " + hidden.Last
	hidden.First, hidden.Last, hidden.Club = "", "", ""
	child.First, child.Last = "Barnet", ""
	bad.First, bad.Last, bad.Club, g.Venue = `<script>alert("1")</script>`, `x' onclick='alert(2)`, `<img src=x>`, `<b>Hall</b>`
	k.Name, g.Event.Name = `U9');alert(1)//"><img src=x onerror=alert(1)>`, `</title><script>alert(3)</script>`
	s := allText(t, g)
	for _, no := range []string{secret, "Xxx"} {
		if strings.Contains(s, no) {
			t.Errorf("%q is there", no)
		}
	}
	html := htmlOf(t, g)
	// What stands in an attribute and in a script there. A name that could end either would be written as something else.
	for _, m := range regexp.MustCompile(`on[a-z]+="([^"]*)"`).FindAllStringSubmatch(html, -1) {
		inside := strings.NewReplacer("&#39;", "'", "&#34;", `"`, "&quot;", `"`, "&lt;", "<", "&gt;", ">", "&amp;", "&").Replace(m[1])
		if rest := regexp.MustCompile(`'(\\.|[^'\\])*'`).ReplaceAllString(inside, ""); strings.Contains(rest, "alert") {
			t.Errorf("a script can be written with a name: %s", m[0])
		}
	}
	for _, no := range []string{`<script>alert(`, "<img src=x", "<b>Hall"} {
		if strings.Contains(html, no) {
			t.Errorf("%q is there", no)
		}
	}
	if !strings.Contains(s, "Barnet") {
		t.Error("the child has no first name")
	}
	pages := pagesOf(t, g)
	if _, is := pages[fmt.Sprintf("%d.html", hidden.ID)]; is {
		t.Error("the hidden one has a page")
	}
	if strings.Contains(s, fmt.Sprintf("%d.html", hidden.ID)) {
		t.Error("there is a link to the hidden one")
	}
}

// On a bracket only the last names are written in the later rounds.
func TestGivenChildInBracket(t *testing.T) {
	g := asGiven(t, copied(t, "results.shi").Online(OnlineRules{Children: ChildFull}))
	for i := range g.Classes {
		for j := range g.Classes[i].Athletes {
			a := &g.Classes[i].Athletes[j]
			a.First, a.Last, a.Club = fmt.Sprintf("Barn%d", a.ID), "", ""
		}
	}
	p := g.printer("en")
	for _, k := range p.Categories {
		if k.tree() == nil || !k.ours() || len(p.said[k.Index]) == 0 {
			continue
		}
		all := ""
		for _, pg := range p.pages(Sheets, k) {
			all += strings.Join(pg.Texts(), "|") + "|"
		}
		if name := p.athlete(p.said[k.Index][0].Who).First; strings.Count(all, name) < 3 {
			t.Errorf("%s: %s is there %d times", k.Name, name, strings.Count(all, name))
		}
	}
}

func TestGivenShow(t *testing.T) {
	full := func() *Given { return asGiven(t, copied(t, "ended.shi").Online(OnlineRules{Children: ChildFull})) }
	has := func(g *Given, name string) bool { _, is := pagesOf(t, g)[name]; return is }
	g := full()
	sheet := hexName(g.Classes[0].Name) + ".html"
	if !has(g, "medals.html") || !has(g, "statistics.html") || !has(g, "nextmatches.html") || !has(g, sheet) {
		t.Error("something is missing")
	}
	g.Show.Results = false
	for i := range g.Classes {
		g.Classes[i].Places = nil
	}
	if s := allText(t, g); has(g, "medals.html") || has(g, "statistics.html") || strings.Contains(s, "medals.html") || strings.Contains(s, "<td>1.</td>") {
		t.Error("the results are there")
	}
	p := g.printer("en")
	for _, k := range p.Categories {
		if s, _ := p.book.sheet(k); k.pools() == 1 && k.ours() {
			for _, r := range s.Rows {
				if r.Place != "" {
					t.Error("a place is on a sheet")
				}
			}
		}
	}
	g = full()
	g.Show.Tree = false
	if s := htmlOf(t, g); has(g, sheet) || strings.Contains(s, sheet) || strings.Contains(s, "openCatWindow('") || regexp.MustCompile(`["']\d+\.html`).MatchString(s) {
		t.Errorf("the brackets are there: %q", regexp.MustCompile(`.{60}["']\d+\.html.*`).FindString(s))
	}
	g = full()
	g.Show.Mats = false
	if has(g, "nextmatches.html") || has(g, "nextm.html") || strings.Contains(htmlOf(t, g), "nextmatches.html") {
		t.Error("the next matches are there")
	}
}

func htmlOf(t *testing.T, g *Given) string {
	t.Helper()
	var b strings.Builder
	for name, f := range pagesOf(t, g) {
		if strings.HasSuffix(name, ".html") {
			b.WriteString(textOf(t, f))
		}
	}
	return b.String()
}

func TestNatural(t *testing.T) {
	list := []string{"U13-34", "U11-100", "U9+30", "U11+100", "U9-30", "U11-60", "a", "U11"}
	slices.SortFunc(list, natural)
	if got := strings.Join(list, " "); got != "U9-30 U9+30 U11 U11-60 U11-100 U11+100 U13-34 a" {
		t.Error(got)
	}
}

// CompDesk takes one word and a number for each, and at most 5000.
func TestGivenSettings(t *testing.T) {
	for _, file := range []string{"pools.shi", "results.shi"} {
		x := copied(t, file).Online(OnlineRules{Children: ChildFirst})
		if n := len(x.Settings); n < 10 || n > len(settingsForAll)+len(settingsForOne)*(1+len(x.Classes))+1 {
			t.Error(n, "settings")
		}
		for _, s := range x.Settings {
			if !regexp.MustCompile(`^[A-Za-z0-9_]{1,40}$`).MatchString(s.Name) || s.Value < 0 || s.Value > 10000 || s.Class < 0 {
				t.Errorf("%+v", s)
			}
		}
	}
}

// What one club sends must not stop the pages of everyone else.
func TestGivenStrangeNumbers(t *testing.T) {
	const much = 1_000_000_000
	for name, change := range map[string]func(*givenClass){
		"count":      func(k *givenClass) { k.Count = much },
		"no count":   func(k *givenClass) { k.Count = 0 },
		"system 999": func(k *givenClass) { k.System = 999 },
		"table":      func(k *givenClass) { k.Table = much },
		"mat":        func(k *givenClass) { k.Mat = much },
		"class":      func(k *givenClass) { k.Class = 0 },
		"match numbers": func(k *givenClass) {
			for i := range k.Matches {
				k.Matches[i].Number = much - int32(i)
			}
		},
		"same number": func(k *givenClass) {
			for i := range k.Matches {
				k.Matches[i].Number = 1
			}
		},
		"no number": func(k *givenClass) {
			for i := range k.Matches {
				k.Matches[i].Number = 0
			}
		},
		"who": func(k *givenClass) {
			x := int32(77777)
			for i := range k.Matches {
				k.Matches[i].First = &x
			}
		},
		"nobody": func(k *givenClass) {
			for i := range k.Matches {
				k.Matches[i].First, k.Matches[i].Second = nil, nil
			}
		},
		"place": func(k *givenClass) {
			for i := range k.Places {
				k.Places[i].Place, k.Places[i].Athlete = much, 77777
			}
		},
		"no people":  func(k *givenClass) { k.Athletes = nil },
		"no matches": func(k *givenClass) { k.Matches = nil },
		"same people": func(k *givenClass) {
			for i := range k.Athletes {
				k.Athletes[i].ID = 10
			}
		},
		"time": func(k *givenClass) {
			x := int32(-5)
			for i := range k.Matches {
				k.Matches[i].Seconds = x
			}
		},
	} {
		for _, file := range []string{"ended.shi", "pools.shi", "results.shi"} {
			t.Run(name+" "+file, func(t *testing.T) {
				g := asGiven(t, copied(t, file).Online(OnlineRules{Children: ChildFull}))
				for i := range g.Classes {
					change(&g.Classes[i])
				}
				g.Settings = append(g.Settings, GivenSetting{5, "Draw", much}, GivenSetting{0, "Draw", much}, GivenSetting{0, "x", -1}, GivenSetting{0, "IpponValue", much})
				g.Mats = append(g.Mats, OnlineMat{Mat: much, Next: []OnlineNext{{Class: 5, Number: much}}}, OnlineMat{Mat: -3}, OnlineMat{Mat: 2, Next: []OnlineNext{{Class: 10001, Number: much}}})
				start := time.Now()
				files, err := g.Pages("en")
				ok(t, err)
				n := 0 // drawing takes the time
				for _, f := range files {
					if strings.HasSuffix(f.Name, ".png") {
						if n++; n > 12 {
							continue
						}
					}
					if b, err := f.Make(); err != nil || len(b) > 5<<20 {
						t.Errorf("%s: %v, %d bytes", f.Name, err, len(b))
					}
				}
				if d := time.Since(start); d > 20*time.Second {
					t.Error(d)
				}
			})
		}
	}
}
