// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func made(t *testing.T, c *Contest, x Site) map[string]string {
	t.Helper()
	files, err := c.Site(x, Look{Lang: "en"})
	ok(t, err)
	all := map[string]string{}
	for _, f := range files {
		if _, twice := all[f.Name]; twice {
			t.Errorf("%s is written twice", f.Name)
		}
		b := []byte{}
		if !strings.HasSuffix(f.Name, ".png") && !strings.HasSuffix(f.Name, ".pdf") {
			b, err = f.Make()
			ok(t, err)
		}
		all[f.Name] = string(b)
	}
	return all
}

var ownLinks = []ExtraLink{{"Klocka & tid", "https://example.org/a?b=1&c=2", true, false}, {"Film", "https://example.org/film", false, true}}

var (
	mobile    = regexp.MustCompile(`<table class="resultslink"><tr><td class="resultslink"><a href="index1.html"[^\n]*\n`)
	maps1     = regexp.MustCompile(`(<map name="judokas\d*">|<area [^\n]*|</map>)\n?`)
	toHidden  = regexp.MustCompile(`onclick="top.location.href='\d+.html'" style="cursor: pointer;([^"]*)">Xxx Xxx<`)
	waits     = regexp.MustCompile(`"waittime":0,"matchnum":0,"round":0|"waittime":-1,"matchnum":0,"round":\d+`)
	waited    = regexp.MustCompile(`(?m)^0\t-1$`)
	first     = regexp.MustCompile(`"round":\d+`)
	parts     = regexp.MustCompile(`\{"ix":(\d+),"category":"[^{]*(\{[^}]*\},?)*\]\},?`)
	object    = regexp.MustCompile(`\{"category":(\d+),[^}]*\},?`)
	matched   = regexp.MustCompile(`"category":(\d+),"number":(\d+),"comp1":(\d+),"comp2":(\d+),`)
	ofTeam    = regexp.MustCompile(`(  </table>)<br><a href="100(1[5-9]|2\d)\.html" class="dflt">Matches</a>`) // D-76: teams have no such page
	uncounted = regexp.MustCompile(`(?m)^<tr><td>\d+(</td><td></td>)`)                                         // D-189
	noMatches = regexp.MustCompile(`<br><a href="\d+\.html" class="dflt">Matches</a>`)
	static    = regexp.MustCompile(`^(coach\.(html|js)|style\.css|sie\.js|jquery.*|.*\.(png|pdf|gif))$`)
)

// secret is who and what is hidden, for taking it out of what JudoShiai wrote: it leaves much of it (D-71).
type secret struct {
	who, gone map[int32]bool
	names     *strings.Replacer
}

func secrets(c *Contest, l AgeLimits) *secret {
	p := c.printer(Look{})
	all := slices.Clone(p.People)
	p.hide(l)
	s, pairs := &secret{map[int32]bool{}, p.gone, nil}, []string{}
	for _, a := range all {
		if p.hidden[a.Index] || p.athlete(a.Index) == nil {
			s.who[a.Index] = true
			pairs = append(pairs, a.First+" "+a.Last, "Xxx Xxx", a.Last+" "+a.First, "Xxx Xxx")
		}
	}
	s.names = strings.NewReplacer(pairs...)
	return s
}

func toNumber(s string) int32 { n, _ := strconv.Atoi(s); return int32(n) } //nolint:gosec // small

// leaked is a file that should not be there.
func (x *secret) leaked(c *Contest, name string) bool {
	base, _, _ := strings.Cut(strings.TrimPrefix(name, "c-"), ".")
	if x.who[toNumber(base)] || x.gone[toNumber(base)] {
		return true
	}
	for _, k := range c.data.Categories {
		if x.gone[k.Index] && strings.HasPrefix(base, hexName(k.Name)) {
			return true
		}
	}
	return false
}

// clean makes a file of JudoShiai's as it would have been.
func (x *secret) clean(name, s string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		s = x.names.Replace(html.UnescapeString(s))
	case name == "matches.json":
		s = object.ReplaceAllStringFunc(s, func(m string) string {
			if x.gone[toNumber(object.FindStringSubmatch(m)[1])] {
				return ""
			}
			return m
		})
		s = matched.ReplaceAllStringFunc(s, func(m string) string {
			f := matched.FindStringSubmatch(m)
			for i := 3; i < 5; i++ {
				if x.who[toNumber(f[i])] {
					f[i] = "0"
				}
			}
			return fmt.Sprintf(`"category":%s,"number":%s,"comp1":%s,"comp2":%s,`, f[1], f[2], f[3], f[4])
		})
	case name == "categories.json":
		s = parts.ReplaceAllStringFunc(s, func(m string) string {
			if x.gone[toNumber(parts.FindStringSubmatch(m)[1])] {
				return ""
			}
			return m
		})
	case name == "c-ids.txt" || name == "c-winners.txt":
		b := []byte(s)
		for who := range x.who {
			if name == "c-winners.txt" {
				b[who] = ' '
			} else {
				copy(b[who*35:], "\t\t"+strings.Repeat(" ", 32)+"\n")
			}
		}
		s = string(b)
	case name == "c-matches.txt":
		lines := strings.Split(s, "\n")
		for who := range x.who {
			lines[who] = "0\t0"
		}
		s = strings.Join(lines, "\n")
	}
	return s
}

// alike takes away what is not the same on purpose, on both sides.
func alike(name, s string) string {
	switch {
	case strings.HasSuffix(name, ".html"): // D-70, D-73, D-76
		s = html.UnescapeString(strings.ReplaceAll(s, "\r\n", "\n"))
		s = maps1.ReplaceAllString(mobile.ReplaceAllString(s, ""), "")
		s = strings.ReplaceAll(s, "catimg\" usemap=\"#judokas\"/>\n", "catimg\" usemap=\"#judokas\"/>")
		s = strings.ReplaceAll(s, "JudoShiai-4.4.2", "JudoShiaiGO")
		s = strings.ReplaceAll(s, "Country/Prov", "Country") // the trial was in Canadian English
		if name == "competitors2.html" {
			s = uncounted.ReplaceAllString(s, "$1")
		}
		s = ofTeam.ReplaceAllString(s, "$1")
		s = toHidden.ReplaceAllString(s, `style="$1">Xxx Xxx<`)
	case name == "competitors.json" || name == "c-matches.txt": // D-74
		s = waited.ReplaceAllString(first.ReplaceAllString(waits.ReplaceAllString(s, "no match"), ""), "0\t0")
	case name == "matches.json" || name == "categories.json":
		s = strings.ReplaceAll(s, "},]", "}]")
	}
	return s
}

func TestSiteKey(t *testing.T) {
	key := os.Getenv("SHIAI_KEY") + "/print-key2/"
	if key == "/print-key2/" {
		t.Skip("needs what JudoShiai wrote")
	}
	c := printed(t, key+"km.shi")
	for dir, x := range map[string]Site{"stat": {Statistics: true, Links: ownLinks}, "auto": {Statistics: true, Auto: true, Links: ownLinks}, "age": {Links: ownLinks, Limits: AgeLimits{12, 16}},
		"both": {Statistics: true, Auto: true, Limits: AgeLimits{12, 16}}} {
		sameSite(t, c, key+dir, x)
	}
}

// TestFormatKey has the clubs and the names in other ways, with clubs.txt, and some that have no club or no country.
func TestFormatKey(t *testing.T) {
	key := os.Getenv("SHIAI_KEY") + "/print-key3/"
	if key == "/print-key3/" {
		t.Skip("needs what JudoShiai wrote")
	}
	b, err := os.ReadFile(key + "clubs.txt")
	ok(t, err)
	c, list := printed(t, key+"k2.shi"), map[string]Club{}
	for _, club := range readClubs(b) {
		list[club.Name] = club
	}
	for dir, f := range map[string]Format{"n1": {Clubs: 1}, "n2": {Clubs: 2, Names: 1}, "n3": {Clubs: 3, Names: 2}, "n4": {Clubs: 1, Names: 2, NoGrade: true, Weights: true, Wide: true},
		"a1": {Clubs: 1}, "a2": {Clubs: 2, Names: 2, Full: true}, "a3": {Clubs: 3, Names: 1}} {
		c.written(&writing{f, list})
		sameSite(t, c, key+dir, Site{Statistics: true, Auto: dir[0] == 'a'})
	}
}

func sameSite(t *testing.T, c *Contest, dir string, x Site) {
	t.Helper()
	ours, hide := made(t, c, x), secrets(c, x.Limits)
	list, err := os.ReadDir(dir)
	ok(t, err)
	same, n := 0, 0
	for _, e := range list {
		name := e.Name()
		if strings.HasSuffix(name, ".map") { // see TestMapKey
			continue
		}
		if static.MatchString(name) {
			if _, is := ours[name]; !is && !hide.leaked(c, name) && regexp.MustCompile(`^[0-9a-f-]+\.(png|pdf)$`).MatchString(name) {
				t.Errorf("%s: no %s", dir, name)
			}
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		ok(t, err)
		got, is := ours[name]
		if hide.leaked(c, name) {
			if is {
				t.Errorf("%s: %s is there", dir, name)
			}
			continue
		}
		if n++; !is {
			t.Errorf("%s: no %s", dir, name)
			continue
		}
		a, g := alike(name, hide.clean(name, string(b))), alike(name, got)
		if !x.Statistics {
			a = noMatches.ReplaceAllString(a, "") // D-76
		}
		if a == g {
			same++
			continue
		}
		i := 0
		for i < len(a) && i < len(g) && a[i] == g[i] {
			i++
		}
		t.Errorf("%s/%s at %d:\n theirs %q\n ours   %q", dir, name, i, a[max(0, i-60):min(len(a), i+90)], g[max(0, i-60):min(len(g), i+90)])
	}
	for name := range ours {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s: %s is ours only", dir, name)
		}
	}
	t.Logf("%s: %d of %d files are the same", dir, same, n)
}

// TestMapKey compares where the names are. Letters are not as wide as in JudoShiai's font, so only the places are looked at.
func TestMapKey(t *testing.T) {
	key := os.Getenv("SHIAI_KEY") + "/print-key2/"
	if key == "/print-key2/" {
		t.Skip("needs what JudoShiai wrote")
	}
	ours := made(t, printed(t, key+"km.shi"), Site{Statistics: true})
	type area struct{ x1, y1, x2, y2, who int }
	read := func(s string) (list []area) {
		for line := range strings.Lines(s) {
			var a area
			if _, err := fmt.Sscanf(line, "%d,%d,%d,%d,%d", &a.x1, &a.y1, &a.x2, &a.y2, &a.who); err == nil {
				list = append(list, a)
			}
		}
		return list
	}
	near := func(a, b area) bool {
		return a.who == b.who && max(a.x1-b.x1, b.x1-a.x1, a.y1-b.y1, b.y1-a.y1) < 4
	}
	for name, s := range ours {
		if !strings.HasSuffix(name, ".map") {
			continue
		}
		b, err := os.ReadFile(key + "stat/" + name)
		ok(t, err)
		theirs, own := read(string(b)), read(s)
		for _, a := range theirs {
			if a.who != 15 && !slices.ContainsFunc(own, func(b area) bool { return near(a, b) }) {
				t.Errorf("%s: not ours %v", name, a)
			}
		}
		for _, a := range own {
			if !slices.ContainsFunc(theirs, func(b area) bool { return near(a, b) }) {
				t.Errorf("%s: only ours %v", name, a)
			}
		}
	}
}

// begun is a competition where a third of the matches have been fought, and every third athlete is young.
func begun(t *testing.T) *Contest {
	c := copied(t, "edge.shi")
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.data.fights {
		if f := &c.data.fights[i]; i%3 == 0 && f.blue >= realPerson && f.white >= realPerson {
			f.bluePoints, f.blueScore, f.seconds = 10, 0x10000, 60
		}
	}
	for i := range c.data.People {
		if c.data.People[i].BirthYear = 1990; i%3 == 0 {
			c.data.People[i].BirthYear = int32(time.Now().Year()) - 10 //nolint:gosec // a year
		}
	}
	c.won = map[int32]won{1: {c.data.Categories[0].Index, 1, c.data.People[0].Index}, 2: {c.data.Categories[2].Index, 1, c.data.People[3].Index}}
	return c
}

// TestHidden looks for those that are hidden in every file, and in what is drawn on every sheet.
func TestHidden(t *testing.T) {
	c := begun(t)
	x := Site{Statistics: true, Auto: true, New: true, Links: ownLinks, Limits: AgeLimits{14, 19}}
	p := c.printer(Look{})
	p.hide(x.Limits)
	if len(p.hidden) < 5 || len(p.gone) < 3 || len(p.Categories) < 3 {
		t.Fatal("not much is hidden:", len(p.hidden), len(p.gone), len(p.Categories))
	}
	hiddenWords := []string{}
	for i := range c.data.People {
		if a := &c.data.People[i]; p.hidden[a.Index] || p.athlete(a.Index) == nil {
			secret := func(s string) string {
				hiddenWords = append(hiddenWords, fmt.Sprintf("%s%dq", s, a.Index))
				return hiddenWords[len(hiddenWords)-1]
			}
			a.First, a.Last, a.ID, a.CoachID, a.Comment = secret("First"), secret("Last"), secret("Id"), secret("Coach"), secret("Comment")
		}
	}
	for _, k := range c.data.Categories {
		if p.gone[k.Index] {
			hiddenWords = append(hiddenWords, k.Name, hexName(k.Name), fmt.Sprint(k.Index))
		}
	}
	look := func(where, s string) {
		for _, secret := range hiddenWords {
			if strings.Contains(s, secret) {
				t.Errorf("%s has %s", where, secret)
			}
		}
	}
	ours := made(t, c, x)
	for name, s := range ours {
		look(name, name+" "+s)
	}
	for who := range p.hidden {
		if _, is := ours[fmt.Sprintf("%d.html", who)]; is {
			t.Errorf("%d has a page", who)
		}
		look := regexp.MustCompile(fmt.Sprintf(`(href="|')%d\.html|"(ix|comp1|comp2)":%d,`, who, who))
		for name, s := range ours {
			if look.MatchString(s) {
				t.Errorf("%s points at %d", name, who)
			}
		}
	}
	// No link leads to a page that is not there.
	link := regexp.MustCompile(`(?:href="|location\.href=')([0-9a-z]+\.(?:html|pdf))`)
	for name, s := range ours {
		for _, m := range link.FindAllStringSubmatch(s, -1) {
			if _, is := ours[m[1]]; !is && m[1] != "coach.html" {
				t.Errorf("%s leads to %s", name, m[1])
			}
		}
	}
	p = c.printer(Look{})
	p.hide(x.Limits)
	for _, k := range p.Categories {
		for _, pg := range p.pages(Sheets, k) {
			look("the sheet "+k.Name, strings.Join(pg.Texts(), "|"))
		}
	}
	if categories, names := c.Hides(x.Limits); categories != len(p.gone) || names != len(p.hidden) {
		t.Error(categories, names)
	}
	for i, line := range strings.Split(ours["c-matches.txt"], "\n") {
		if who := int32(i); who >= realPerson && line != "0\t0" && line != "" && (p.hidden[who] || p.athlete(who) == nil) { //nolint:gosec // a line
			t.Errorf("the coaches see that %d is to fight: %q", who, line)
		}
	}
	all, xxx := strings.Join(hiddenWords, " "), 0
	for _, s := range ours {
		xxx += strings.Count(s, "Xxx")
	}
	if len(all) == 0 || xxx == 0 {
		t.Error("nothing was hidden")
	}
	// Without limits they are there.
	x.Limits = AgeLimits{}
	if s := made(t, c, x); !strings.Contains(s["index.html"], hiddenWords[len(hiddenWords)-3]) {
		t.Error("everything is hidden without limits too")
	}
}

func TestLinks(t *testing.T) {
	ok(t, CheckLinks([]ExtraLink{{Href: "https://a.se/"}, {Href: "http://a.se"}, {Href: "own.html"}, {}}))
	for _, s := range []string{"javascript:alert(1)", " JavaScript:alert(1)", "data:text/html,x", "java\nscript:x", "file:///etc/passwd"} {
		if CheckLinks([]ExtraLink{{Href: s}}) == nil {
			t.Error(s)
		}
	}
	c := begun(t)
	c.data.Info["Competition"] = `<script>alert(1)</script> "x"`
	c.data.People[0].First, c.data.People[0].Club = `'"><img src=x onerror=alert(1)>`, "<i>"
	for name, s := range made(t, c, Site{Statistics: true, Auto: true, New: true, Links: []ExtraLink{{`"><b>`, `https://a.se/"><script>`, false, false}}}) {
		if strings.HasSuffix(name, ".html") && (strings.Contains(s, "<img src=x") || strings.Contains(s, "<script>alert") || strings.Contains(s, "<b>\"") || strings.Contains(s, "\"><script>\"")) {
			t.Error(name, "has it as it is")
		}
	}
}
