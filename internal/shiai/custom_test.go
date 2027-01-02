// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The systems that come with JudoShiai, as JudoShiai 4.4.2 keeps them in a competition.
func TestSystemsAreKeptAsRecorded(t *testing.T) {
	b, err := os.ReadFile("testdata/custom/kept.json")
	ok(t, err)
	kept := map[int32][]byte{}
	ok(t, json.Unmarshal(b, &kept))
	files, err := filepath.Glob("testdata/custom/*.txt")
	ok(t, err)
	seen := 0
	for _, f := range files {
		b, err := os.ReadFile(f) //nolint:gosec // in testdata
		ok(t, err)
		s, err := readSystem(b)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		want := kept[s.table]
		if want == nil {
			t.Errorf("%s: %s is not kept as %d", f, s.short, s.table)
			continue
		}
		seen++
		theirs := decodeSystem(want, s.table)
		if theirs == nil {
			t.Errorf("%s cannot be read", s.short)
			continue
		}
		// What JudoShiai writes of groups depends on the file before, and nothing reads it.
		mine := decodeSystem(s.encoded(), s.table)
		theirs.groups, mine.groups = nil, nil
		if g, w := fmt.Sprintf("%+v", mine), fmt.Sprintf("%+v", theirs); g != w {
			t.Errorf("%s:\n got %s\nwant %s", s.short, g, w)
		}
	}
	if seen != len(kept) {
		t.Errorf("%d of %d", seen, len(kept))
	}
}

func TestWrongSystems(t *testing.T) {
	info := "info \"Own\" own 2 3\n"
	for text, want := range map[string]string{
		info + "a: c1 c2\nx: a c3\n":                            "line 3: Unexpected symbol “competitor” (expected “.”)",
		info + "a: c1 c2\nx: a.1 a\n":                           "line 4: Unexpected symbol “end-of-line” (expected “.”)",
		info + "a: c1\n":                                        "line 3: Competitor expected",
		info + "a: c1 c2\npos1 b.1\n":                           "There is nothing called “b”",
		info + "a: c1 c2\nx: b.1 c3\npos1 x.1\n":                "There is nothing called “b”",
		info + "a: b.1 c1\nb: a.1 c2\npos1 b.1\n":               "A match waits for itself",
		info + "a: c1 c4\npos1 a.1\n":                           "“c4” is more than the largest number of competitors",
		info + "ko a: c1 c2 c3\n":                               "Competitor expected",
		info + "pos17 a.1\n":                                    "Wrong position number, values 1-16 are valid",
		"a: c1 c2\npos1 a.1\n":                                  "Wrong info",
		"info \"Own\" own 5 3\na: c1 c2\n":                      "Wrong info",
		info + "rr a: c1 c2 c3 c4 c5 c6 c7 c8 c9 c10 c11 c12\n": "Too many round robin matches, max = 64",
		"- apples\n- pears\n":                                   "The file is not a competition system. It is skipped.",
		"":                                                      "The file is not a competition system. It is skipped.",
		"(stop)\n":                                              "The file is not a competition system. It is skipped.",
		info + "- x\n":                                          "line 2: Unexpected symbol “-” (expected “identifier”)",
		info + "a: c1 \"c2\n":                                   "line 2: Competitor expected",
	} {
		if s, err := readSystem([]byte(text)); err == nil || err.Error() != want {
			t.Errorf("%q:\n got %v %v\nwant %s", text, s, err, want)
		}
	}
}

func FuzzSystem(f *testing.F) {
	files, _ := filepath.Glob("testdata/custom/*.txt")
	for _, n := range files {
		b, _ := os.ReadFile(n) //nolint:gosec // in testdata
		f.Add(b)
		if s, err := readSystem(b); err == nil {
			f.Add(s.encoded())
		}
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if s := decodeSystem(b, 32); s != nil && s.encoded() != nil && decodeSystem(s.encoded(), 32) == nil {
			t.Error("not read again")
		}
		if s, err := readSystem(b); err == nil && len(s.fights) > 0 && s.encoded() != nil && decodeSystem(s.encoded(), s.table) == nil {
			t.Errorf("not kept: %+v", s)
		}
	})
}
