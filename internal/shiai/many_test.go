// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// What JudoShiai 4.4.2 did from inside: a program in the same process opened a competition, drew it with random numbers that
// were written down, gave results by chance and asked for the results, the medal sheets and the sheets.

var resultRow = regexp.MustCompile(`^H <tr><td>(\d+)\.</td><td>(.*?)</td><td>`)
var resultHead = regexp.MustCompile(`^H <tr><td colspan="3"><b><a href="[^"]*">(.*?)</a>`)

// differs is where the two part, by kind.
type differs struct {
	list  []string
	count map[string]int
	known map[string]int // the differences that have a number
}

func (d *differs) add(kind, format string, a ...any) {
	if d.count == nil {
		d.count = map[string]int{}
	}
	if d.count[kind]++; d.count[kind] < 9 {
		d.list = append(d.list, kind+": "+fmt.Sprintf(format, a...))
	}
}

func ints(s string) (list []int32) {
	for _, f := range strings.Fields(s) {
		v, _ := strconv.Atoi(f)
		list = append(list, int32(v)) //nolint:gosec // small
	}
	return list
}

// many plays one again. Before is the file as it was, opened and played are what the original wrote down.
func many(t *testing.T, before []byte, draw int, opened, played []string, lost ...int32) *differs {
	d := &differs{known: map[string]int{}}
	path := filepath.Join(t.TempDir(), "m.shi")
	ok(t, os.WriteFile(path, before, 0o600))
	s, err := openFile(path, draw, func(string) error { return nil })
	ok(t, err)
	c, err := open("m.shi", s, draw, func() {}, func(int, int32, string) {})
	ok(t, err)
	defer func() { _ = c.close() }()
	ok(t, c.start())
	c.faults = true
	start := time.Unix(1798700000, 0)
	c.now = func() time.Time { return start }

	info := map[string]string{}
	for _, l := range opened {
		if f := strings.Split(l, "|"); f[0] == "I" && len(f) > 2 {
			info[f[1]] = strings.Join(f[2:], "|")
		} else if f[0] == "C" {
			compareCategory(d, "opened", c, f)
		}
	}
	for k, v := range info {
		if got, there := c.data.Info[k]; k != "Colors" && (got != v || !there) {
			d.add("info", "%s %q (%v), want %q", k, got, there, v)
		}
	}
	for k := range c.data.Info {
		if _, there := info[k]; !there {
			d.add("info", "%s is not in the original", k)
		}
	}

	var want [][]int32
	rows := func(at string) bool {
		good := true
		// Where a pair had one match only and gets the system for three, the original writes an empty row of no category.
		want := slices.DeleteFunc(slices.Clone(want), func(m []int32) bool { return m[0] == 0 && m[1] == 0 })
		data := c.data
		if len(data.fights) != len(want) {
			d.add("rows", "%s: %d, want %d", at, len(data.fights), len(want))
			return false
		}
		for i, f := range data.fights {
			got := []int32{f.category, f.number, f.blue, f.white, f.blueScore, f.whiteScore, f.bluePoints, f.whitePoints, f.seconds, f.comment, f.mat, f.order, f.legend, f.deleted}
			if !slices.Equal(got, want[i]) {
				kind := "match"
				if slices.Equal(got[:9], want[i][:9]) {
					kind = "comment"
				}
				good = false
				if kind == "comment" && (slices.Contains(lost, want[i][2]) || slices.Contains(lost, want[i][3])) {
					d.known["D-95"]++
					break
				}
				k := c.book().cat(f.category)
				d.add(kind, "%s (%s, system %d, table %d, %d): row %d\n  got %v\n want %v", at, k.Name, k.System, k.Table, k.Count, i, got, want[i])
				break
			}
		}
		return good
	}
	what, drawing, step := "draw", int32(0), 0
	sheets, now := map[string][]string{}, ""
	ends, inside := map[string][]string{}, ""
	for _, l := range played {
		switch {
		case strings.HasPrefix(l, "DRAW"):
			n := ints(l[5:])
			drawing, n = n[0], n[1:]
			c.dice = func(m int) int {
				if len(n) == 0 {
					d.add("dice", "%d: none left", drawing)
					return 0
				}
				v := int(n[0]) % m
				n = n[1:]
				return v
			}
			if _, not, err := c.DrawCategories([]int32{drawing}); err != nil || len(not) > 0 {
				d.add("draw", "%d %v %v", drawing, not, err)
			}
			if len(n) > 0 {
				d.add("dice", "%d: %d left (%s)", drawing, len(n), c.book().name(drawing))
			}
			what = fmt.Sprint("draw ", drawing)
		case strings.HasPrefix(l, "M "):
			at, rest, _ := strings.Cut(l[2:], "|")
			i, _ := strconv.Atoi(at)
			if i == len(want) {
				want = append(want, nil)
			}
			want[i] = ints(rest)
		case strings.HasPrefix(l, "N "):
			n, _ := strconv.Atoi(l[2:])
			want = want[:n]
			if !rows(what) {
				return d // from here on they are in different competitions
			}
		case strings.HasPrefix(l, "D|"):
			compareCategory(d, "drawn", c, strings.Split(l, "|"))
		case strings.HasPrefix(l, "S "):
			step++
			what = fmt.Sprintf("step %d, %s", step, l)
			f := strings.Fields(l[2:])
			at, _ := strconv.ParseInt(f[0], 10, 64)
			c.now = func() time.Time { return time.Unix(at, 0) }
			n := ints(strings.Join(f[2:], " "))
			if n[0] == 0 {
				continue // the empty row
			}
			switch f[1] {
			case "R":
				err = c.Result(Ended{Category: n[0], Number: n[1], Seconds: n[2], BlueScore: n[3], WhiteScore: n[4], BlueVote: n[5] != 0, WhiteVote: n[6] != 0, BlueHansoku: n[7] != 0, WhiteHansoku: n[8] != 0, Legend: n[9]})
			case "P":
				err = c.SetPoints(n[0], n[1], n[2] != 0, n[3])
			case "O":
				out := n[1] != 0
				err = c.Edit(n[0], Edit{HansokuMake: &out})
			}
			if err != nil {
				d.add("refused", "%s: %v", what, err)
				return d
			}
		case strings.HasPrefix(l, "H "):
			if h := resultHead.FindStringSubmatch(l); h != nil {
				inside = html.UnescapeString(h[1])
				ends[inside] = []string{}
			} else if r := resultRow.FindStringSubmatch(l); r != nil {
				ends[inside] = append(ends[inside], r[1]+" "+html.UnescapeString(r[2]))
			}
		case strings.HasPrefix(l, "MEDAL "), strings.HasPrefix(l, "SHEET "):
			now = l
			sheets[now] = nil
		case strings.HasPrefix(l, "T "):
			_, text, _ := strings.Cut(l, "|")
			sheets[now] = append(sheets[now], strings.TrimSpace(text))
		}
	}
	p := c.printer(Look{Lang: "en_US"})
	site := p.site(Site{}, pageKinds{})
	site.results()
	for _, k := range p.Categories {
		about := func() string {
			out := fmt.Sprintf("%s (system %d, table %d, %d)", k.Name, k.System, k.Table, k.Count)
			for _, f := range p.fights {
				if f.category == k.Index && f.deleted&1 == 0 && k.pools() > 0 {
					out += fmt.Sprintf("\n    %d: %d-%d points %d-%d score %x-%x legend %d time %d", f.number, f.blue, f.white, f.bluePoints, f.whitePoints, f.blueScore, f.whiteScore, f.legend&255, f.seconds)
				}
			}
			return out
		}
		got := []string{}
		for _, e := range site.ends[k.Index] {
			a := p.athlete(e.Who)
			got = append(got, fmt.Sprintf("%d %s %s", e.Place, a.First, a.Last))
		}
		if w := ends[k.Name]; !slices.Equal(got, w) && p.isFor("TwoPoolBronzes", k.Name) && p.isFor("WinNeededForMedal", k.Name) && p.ranked(k) != nil && len(w) > len(got) && slices.Equal(got, w[:len(got)]) {
			d.known["F-3"]++
		} else if !slices.Equal(got, w) {
			d.add("results "+kindOf(k), "%s\n  got %q\n want %q", about(), got, w)
		}
		if k.System == 0 {
			continue
		}
		medals := func(texts []string) (list []string) {
			label := ""
			for _, s := range texts {
				if s == "Gold" || s == "Silver" || s == "Bronze" {
					label = s
				}
				for _, a := range p.People {
					if s == a.First+" "+a.Last {
						list = append(list, label+" "+s)
					}
				}
			}
			return
		}
		decides := p.ranked(k) == nil && slices.ContainsFunc(p.fights, func(f fight) bool { return f.category == k.Index && f.bothOut() && k.System != 0 })
		if k.System == systemTwoPools3 || k.System == systemFourPools {
			d.known["D-65"]++ // the original leaves the sheet empty
		} else if g, w := medals(p.medalSheet(k).Texts()), medals(sheets[fmt.Sprintf("MEDAL %d 0", k.Index)]); decides && !slices.Equal(g, w) {
			d.known["D-92"]++
		} else if !slices.Equal(g, w) && k.System == systemBestOf3 && len(w) == 1 && p.ranked(k).fights[1].legend == 7 && p.ranked(k).fights[2].legend == 7 {
			d.known["D-91"]++
		} else if !slices.Equal(g, w) && k.System == systemBestOf3 && len(w) == 1 && p.ranked(k).fights[1].legend+p.ranked(k).fights[2].legend == 19 {
			d.known["D-91"]++ // one of each
		} else if !slices.Equal(g, w) && p.draw == drawCanadian && slices.ContainsFunc(p.fights, func(f fight) bool { return f.category == k.Index && f.legend >= 24 }) {
			d.known["an end that no window has"]++
		} else if !slices.Equal(g, w) {
			d.add("medals "+kindOf(k), "%s\n  got %q\n want %q", about(), g, w)
		}
		for page := range k.Pages() {
			w, there := sheets[fmt.Sprintf("SHEET %d %d", k.Index, page)]
			if !there {
				continue
			}
			g := slices.Clone(p.sheetPage(k, page).Texts())
			if k.pools() == 2 { // D-53: the original says A twice
				for i := range g {
					if g[i] == "Pool B" {
						d.known["D-53"]++
						g[i] = "Pool A"
					}
				}
			}
			g, w = tidy(g), tidy(w)
			g, w = d.numbered(p, k, without(g, w), without(w, g))
			if !slices.Equal(g, w) {
				d.add("sheet "+kindOf(k), "%s page %d\n  only ours %q\n  only theirs %q", about(), page, without(g, w), without(w, g))
			}
		}
	}
	return d
}

var scoreInSheet = regexp.MustCompile(`^\d{2,3}[sH0-9]* - \d{2,3}[sH0-9]*$`)

// numbered takes away what has a number in docs/deviations.md.
func (d *differs) numbered(p *printer, k Category, ours, theirs []string) ([]string, []string) {
	for i := 0; i < len(ours); i++ { // a name that is cut
		if cut, ok := strings.CutSuffix(ours[i], "\u2026"); ok {
			if j := slices.IndexFunc(theirs, func(s string) bool { return strings.HasPrefix(s, cut) }); j >= 0 {
				ours, theirs = slices.Delete(ours, i, i+1), slices.Delete(theirs, j, j+1)
				d.known["D-44"]++
				i--
			}
		}
	}
	both, under := map[string]bool{}, map[string]bool{} // those who were both out
	for _, f := range p.fights {
		if f.category == k.Index && f.bothOut() {
			for _, i := range []int32{f.blue, f.white} {
				if a := p.athlete(i); a != nil {
					both[a.Last] = true
					if k.Table == tableModified || k.Table == tableNone {
						under[a.First+" "+a.Last+", "+a.Club] = true
					}
				}
			}
		}
	}
	twice := map[string]bool{}
	if k.Table == tableNone && k.System >= knockout+3 {
		for _, a := range p.members(k.Name) {
			twice[a.First+" "+a.Last+", "+a.Club] = true
		}
	}
	theirs = slices.DeleteFunc(theirs, func(s string) bool {
		if twice[s] {
			d.known["D-93"]++
			return true
		}
		if n, err := strconv.Atoi(s); err == nil && k.System == systemFourPools && (n == 19 || n == 20) {
			d.known["D-94"]++
			return true
		}
		if under[s] {
			d.known["D-96"]++
			return true
		}
		if both[s] {
			d.known["D-54"]++
			return true
		}
		if scoreInSheet.MatchString(s) && k.tree() != nil {
			d.known["D-78"]++
			return true
		}
		return false
	})
	return ours, theirs
}

func kindOf(k Category) string { return fmt.Sprintf("system %d table %d", min(k.System, 99), k.Table) }

func compareCategory(d *differs, when string, c *Contest, f []string) {
	ix, _ := strconv.Atoi(f[1])
	for _, k := range c.data.Categories {
		if int(k.Index) == ix {
			got := fmt.Sprintf("%s|%d|%d|%d|%d|%d|%d", k.Name, k.System, k.Count, k.Table, k.Wanted, k.Deleted, k.Mat)
			if w := strings.Join(f[2:], "|"); got != w {
				d.add(when, "%d: %s, want %s", ix, got, w)
			}
		}
	}
}

// tidy is the texts of a sheet without those that are known to be written in another way.
func tidy(list []string) (out []string) {
	for _, s := range list {
		s = strings.Join(strings.Fields(strings.ReplaceAll(s, "\u00a0", " ")), " ")
		if s != "" {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return
}

func without(a, b []string) (out []string) {
	left := map[string]int{}
	for _, s := range b {
		left[s]++
	}
	for _, s := range a {
		if left[s]--; left[s] < 0 {
			out = append(out, s)
		}
	}
	return
}

// TestManyInFolder runs all there are in the folder MANY: n.shi, n.meta, and o/n.open and o/n.play from the original.
func TestManyInFolder(t *testing.T) {
	dir := os.Getenv("MANY")
	if dir == "" {
		t.Skip("no folder")
	}
	files, _ := filepath.Glob(dir + "/o/*.play")
	type found struct {
		name string
		d    *differs
	}
	all := make(chan found, len(files))
	t.Run("all", func(t *testing.T) {
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".play")
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				read := func(name string) []byte { b, err := os.ReadFile(name); ok(t, err); return b }
				play := strings.Split(string(read(f)), "\n")
				if !slices.Contains(play, "END") {
					return
				}
				var m struct{ Draw int }
				ok(t, json.Unmarshal(read(dir+"/f/"+name+".meta"), &m))
				var lost []int32 // those whose last match the original cannot find
				if b, err := os.ReadFile(dir + "/f/" + name + ".lost"); err == nil {
					lost = ints(string(b))
				}
				all <- found{name, many(t, read(dir+"/f/"+name+".shi"), m.Draw, strings.Split(string(read(dir+"/o/"+name+".open")), "\n"), play, lost...)}
			})
		}
	})
	close(all)
	known, sum, in := map[string]int{}, map[string]int{}, map[string][]string{}
	n := 0
	var text strings.Builder
	for f := range all {
		n++
		for k, v := range f.d.count {
			sum[k] += v
			in[k] = append(in[k], f.name)
		}
		for k, v := range f.d.known {
			known[k] += v
		}
		for _, l := range f.d.list {
			fmt.Fprintf(&text, "%s %s\n", f.name, l)
		}
	}
	keys := []string{}
	for k := range sum {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		t.Errorf("%-28s %5d in %3d files, as %s", k, sum[k], len(in[k]), in[k][0])
	}
	t.Log(n, "files, known:", known)
	ok(t, os.WriteFile(dir+"/found.txt", []byte(text.String()), 0o600))
}

// TestManyAsRecorded runs a few of them, chosen so that every setting is there in nearly every state.
func TestManyAsRecorded(t *testing.T) {
	files, _ := filepath.Glob("testdata/many-*.json.gz")
	if len(files) == 0 {
		t.Fatal("no files")
	}
	for _, name := range files {
		t.Run(filepath.Base(name), func(t *testing.T) {
			t.Parallel()
			var m struct {
				Draw           int
				File           []byte
				Opened, Played []string
			}
			ok(t, json.Unmarshal(unzipped(t, name), &m))
			for _, l := range many(t, m.File, m.Draw, m.Opened, m.Played).list {
				t.Error(l)
			}
		})
	}
}

func unzipped(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	ok(t, err)
	z, err := gzip.NewReader(bytes.NewReader(b))
	ok(t, err)
	b, err = io.ReadAll(z)
	ok(t, err)
	return b
}
