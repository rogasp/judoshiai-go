// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// shown is a check as JudoShiai writes it out in English.
func (c Check) shown() []string {
	var s strings.Builder
	for _, p := range c.Parts {
		s.WriteString(p.Title + "\n")
		for _, r := range p.Rows {
			s.WriteString(r.String() + "\n")
		}
	}
	list := []string{}
	for l := range strings.SplitSeq(s.String(), "\n") {
		if l = strings.Trim(l, " "); l != "" {
			list = append(list, l)
		}
	}
	return list
}

// JudoShiai 4.4.2 was asked to check competitions with planted mistakes, that it had drawn itself. CHECKS is a folder with
// n.shi and its answer, n.txt.
func TestCheckAsTheOriginal(t *testing.T) {
	dir := os.Getenv("CHECKS")
	if dir == "" {
		dir = filepath.Join("testdata", "check")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	if len(files) == 0 {
		t.Fatal("nothing to compare with")
	}
	count := regexp.MustCompile(`^\* (One|\d+) warnings?\. \*$`)
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			b, err := os.ReadFile(f)
			ok(t, err)
			b2, err := os.ReadFile(strings.TrimSuffix(f, "txt") + "shi")
			ok(t, err)
			path := filepath.Join(t.TempDir(), "a.shi")
			ok(t, os.WriteFile(path, b2, 0o600))
			s, err := OpenFile(path)
			ok(t, err)
			c := opened(t, path, s)
			c.faults = true
			got, err := c.Check()
			ok(t, err)
			var want []string
			for l := range strings.SplitSeq(string(b), "\n") {
				l = strings.Trim(l, " ")
				if m := count.FindStringSubmatch(l); m != nil {
					if n := map[bool]string{true: "One"}[got.N == 1]; m[1] != n && m[1] != strconv.Itoa(got.N) {
						t.Error("counted", got.N, l)
					}
				} else if l != "" {
					// The first heading has no end of line there.
					if rest, is := strings.CutPrefix(l, "Duplicate seedings:"); is && rest != "" {
						want = append(want, "Duplicate seedings:")
						l = strings.Trim(rest, " ")
					}
					want = append(want, l)
				}
			}
			have := got.shown()
			for i := range max(len(have), len(want)) {
				at := func(l []string) string {
					if i < len(l) {
						return l[i]
					}
					return "(nothing)"
				}
				if h, w := at(have), at(want); h != w {
					t.Fatalf("line %d of %d and %d:\nhave %q\nwant %q", i, len(have), len(want), h, w)
				}
			}
		})
	}
}

// What the original gets wrong (deviation D-146).
func TestCheckWithoutTheFaults(t *testing.T) {
	c, _ := example(t)
	ok(t, c.start())
	clean, err := c.Check()
	ok(t, err)
	f := c.store.(*file)
	run := func(q string) {
		_, err := f.conn.ExecContext(bg, q)
		ok(t, err)
	}
	run(`UPDATE competitors SET id='T-9' WHERE "index" IN (SELECT "index" FROM competitors ORDER BY "index" LIMIT 2)`)
	run(`UPDATE categories SET numcomp=-1 WHERE "index"=(SELECT max("index") FROM categories)`)
	run(`UPDATE competitors SET weight=5000, deleted=1 WHERE "index"=(SELECT max("index") FROM competitors)`)
	ok(t, c.load())
	has := func(c Check, title string) bool {
		for _, p := range c.Parts {
			if p.Title == title {
				return true
			}
		}
		return false
	}
	now, err := c.Check()
	ok(t, err)
	for _, title := range []string{"Corrupted category data:", "Competitor profile different for same Judo Association ID:"} {
		if has(clean, title) || !has(now, title) {
			t.Error(title)
		}
	}
	if has(clean, "Suspicious weights:") != has(now, "Suspicious weights:") {
		t.Error("someone who was removed has a strange weight")
	}
	sum := 0
	for _, p := range now.Parts {
		sum += len(p.Rows)
	}
	if sum != now.N {
		t.Error(now.N, "of", sum)
	}
}
