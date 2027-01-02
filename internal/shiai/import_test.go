// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// What JudoShiai 4.4.2 made of the same files: testdata/import/key.json, one entry for each thing that was tried.
type importKey struct{ People, Cats, Fights [][]any }

func imports(t *testing.T) (*Contest, *Data, map[string]importKey) {
	t.Helper()
	b, err := os.ReadFile("testdata/import/host.shi")
	ok(t, err)
	path := filepath.Join(t.TempDir(), "host.shi")
	ok(t, os.WriteFile(path, b, 0o600))
	s, err := OpenFile(path)
	ok(t, err)
	c := opened(t, path, s)
	c.now = func() time.Time { return time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC) }
	o, err := os.ReadFile("testdata/import/other.shi")
	ok(t, err)
	h := &Host{dir: t.TempDir()}
	d, err := h.Other("other.shi", o)
	ok(t, err)
	if left, _ := os.ReadDir(h.dir); len(left) != 0 {
		t.Error("something is left", left)
	}
	key := map[string]importKey{}
	k, err := os.ReadFile("testdata/import/key.json")
	ok(t, err)
	ok(t, json.Unmarshal(k, &key))
	return c, d, key
}

func sameAs(t *testing.T, c *Contest, k importKey) {
	t.Helper()
	d, err := c.store.Load() // what is in the file, not what is remembered
	ok(t, err)
	people, cats, fights := [][]any{}, [][]any{}, [][]any{}
	for i := int32(0); i < 100; i++ {
		for _, p := range d.People {
			if p.Index == i {
				people = append(people, []any{p.Index, p.Last, p.First, p.BirthYear, p.Belt, p.Club, p.RegCategory, p.Weight, p.Category, p.Deleted, p.Country, p.ID, p.Seeding, p.Comment})
			}
		}
	}
	for _, r := range d.Categories {
		if r.Index < 10001 || r.Index > 10012 {
			cats = append(cats, []any{r.Index, r.Name, r.Mat, r.Group, r.System, r.Count})
		}
	}
	for _, f := range d.fights {
		fights = append(fights, []any{f.category, f.number, f.blue, f.white, f.bluePoints, f.whitePoints, f.seconds})
	}
	same := func(what string, got, want [][]any) {
		b, _ := json.Marshal(got)
		var g [][]any
		ok(t, json.Unmarshal(b, &g))
		for i := range max(len(g), len(want)) {
			var a, b []any
			if i < len(g) {
				a = g[i]
			}
			if i < len(want) {
				b = want[i]
			}
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s: got %v, want %v", what, a, b)
			}
		}
	}
	same("people", people, k.People)
	same("categories", cats, k.Cats)
	same("matches", fights, k.Fights)
}

func TestAddAll(t *testing.T) {
	c, d, key := imports(t)
	look, err := c.AddAll("other.shi", d, AddAll{Weights: true, Only: true, Clean: true, Look: true})
	ok(t, err)
	if len(c.data.People) != 12 || look.N != 7 || look.There != 3 || len(look.People) != 10 || look.People[0].Is != "there" || !look.People[0].Skip || look.People[4].Is != "like" {
		t.Errorf("%d, %+v", len(c.data.People), look)
	}
	got, err := c.AddAll("other.shi", d, AddAll{Weights: true, Only: true, Clean: true})
	ok(t, err)
	if got.N != 7 || got.There != 3 {
		t.Errorf("%+v", got)
	}
	sameAs(t, c, key["all"])

	c, d, _ = imports(t)
	got, err = c.AddAll("other.shi", d, AddAll{Clean: true})
	ok(t, err)
	if got.N != 8 || got.There != 3 {
		t.Errorf("%+v", got)
	}
	sameAs(t, c, key["clean"])

	c, d, _ = imports(t)
	got, err = c.AddAll("other.shi", d, AddAll{})
	ok(t, err)
	if got.N != 11 || got.There != 0 {
		t.Errorf("%+v", got)
	}
}

func TestUpdateWeights(t *testing.T) {
	c, d, _ := imports(t)
	got, err := c.UpdateWeights("other.shi", d)
	ok(t, err)
	want := []Weighed{{"Hugo Testlund", 31100}, {"Milo Låtsasholm", 31200}, {"Søren Påhittvik", 31300}}
	if got.N != 3 || !reflect.DeepEqual(got.Done, want) || len(got.Differ) == 0 || got.Differ[0].Name != "Adam Exempelberg" || got.Differ[0].As != "" || got.Differ[0].There != 30900 {
		t.Errorf("%+v", got)
	}
	if p := c.person(10); p.Weight != 30000 {
		t.Error("ours was changed", p)
	}
	if p := c.person(13); p.Weight != 31300 || p.Last != "Påhittvik" {
		t.Error(p)
	}
}

func TestCopyOne(t *testing.T) {
	c, d, key := imports(t)
	in := c.Inside(d)
	who := int32(0)
	for _, p := range in.People {
		if p.First == "Nr1" {
			who = p.Index
		}
	}
	i, err := c.CopyPerson("other.shi", d, who)
	ok(t, err)
	if i != 22 {
		t.Error(i)
	}
	sameAs(t, c, key["one"])
	_, err = c.CopyPerson("other.shi", d, who)
	said(t, err, "Competitor already exists!")
}

func TestCopyCategory(t *testing.T) {
	c, d, key := imports(t)
	for i := range d.fights {
		d.fights[i].mat, d.fights[i].order = 3, 7 // deviation D-172
	}
	got, err := c.CopyCategory("other.shi", d, "Extra-60")
	ok(t, err)
	if *got != (Copied{"Extra-60", 2, 3, 3, 2}) {
		t.Errorf("%+v", got)
	}
	sameAs(t, c, key["cat"])
	for _, f := range c.data.fights {
		if f.mat != 0 || f.order != 0 {
			t.Error(f)
		}
	}
	if k := cat(c, "Extra-60"); k == nil || k.Is != "some" || len(c.order[2]) != 1 {
		t.Errorf("%+v %v", k, c.order[2])
	}
	_, err = c.CopyCategory("other.shi", d, "Extra-60")
	said(t, err, "Category already exists!")
}

func TestTextFile(t *testing.T) {
	b, err := os.ReadFile("testdata/import/list.txt")
	ok(t, err)
	how := TextFile{Columns: [textFields]int{textLast: 2, textFirst: 1, textBirth: 6, textBelt: 7, textClub: 3, textCountry: 4, textWeight: 8, textSex: 5}, Girl: "kvinna", Separator: ",", Quote: `"`, Header: true, UTF8: true}
	c, _, key := imports(t)
	l := how.Look(b)
	if !strings.HasPrefix(l.First, "Förnamn,Efternamn") || len(l.Values) != 8 || l.Values[7] != "74 kg" {
		t.Errorf("%+v", l)
	}
	got, err := c.AddText("list.txt", b, how, false)
	ok(t, err)
	if got.N != 4 || got.Errors != 0 || got.Nameless {
		t.Errorf("%+v", got)
	}
	sameAs(t, c, key["txt"])
	got, err = c.AddText("list.txt", b, how, false)
	ok(t, err)
	if got.N != 0 || got.Errors != 4 || got.There != 4 {
		t.Errorf("%+v", got)
	}

	// The heading as an athlete, and everybody as a girl, when that is what is asked for.
	c, _, _ = imports(t)
	all := how
	all.Header, all.Girl = false, "zz"
	got, err = c.AddText("list.txt", bytes.ReplaceAll(bytes.ReplaceAll(bytes.ReplaceAll(b, []byte("GBR,m,"), []byte("GBR,zz,")), []byte("SWE,m,"), []byte("SWE,zz,")), []byte("kvinna"), []byte("zz")), all, false)
	ok(t, err)
	if got.N != 5 {
		t.Errorf("%+v", got)
	}
	want := key["girl"]
	want.People[12][9] = 128.0 // the heading has no zz
	sameAs(t, c, want)

	// deviation D-169
	c, _, _ = imports(t)
	all.Girl = ""
	got, err = c.AddText("list.txt", b, all, false)
	ok(t, err)
	if got.N != 5 || c.person(24).Deleted != Male {
		t.Errorf("%+v %+v", got, c.person(24))
	}

	all.Separator = ";"
	got, err = c.AddText("list.txt", b, all, false)
	ok(t, err)
	if got.N != 0 || got.Errors != 5 || !got.Nameless {
		t.Errorf("%+v", got)
	}
}

func TestTextLines(t *testing.T) {
	how := TextFile{Separator: `\t`, UTF8: false}
	if l := how.lines([]byte("\xc5sa\tB\r\n\r\nx\n\nz")); !reflect.DeepEqual(l, []string{"Åsa\tB", "", "x"}) {
		t.Errorf("%q", l)
	}
	if l := how.split("a\tb\t"); !reflect.DeepEqual(l, []string{"a", "b", ""}) {
		t.Errorf("%q", l)
	}
	how = TextFile{Separator: ",", Quote: `"`, UTF8: true}
	if l := how.split(`x"a,b"c,"d"`); !reflect.DeepEqual(l, []string{"a,b", "d"}) {
		t.Errorf("%q", l)
	}
	if l := how.split(strings.Repeat("a,", 40)); len(l) != 21 {
		t.Error(len(l))
	}
	if l := how.lines([]byte("\xef\xbb\xbfab\n")); l[0] != "ab" {
		t.Errorf("%q", l)
	}
	if w := lettersAndGrams("61,5 kg"); w != 61500 {
		t.Error(w)
	}
}

func TestJSON(t *testing.T) {
	c, _, key := imports(t)
	got, err := c.JSON()
	ok(t, err)
	want, err := os.ReadFile("testdata/import/written.json")
	ok(t, err)
	if !bytes.Equal(got, bytes.TrimSpace(want)) {
		t.Errorf("%s", got)
	}

	file := func(name string) []JSONFile {
		b, err := os.ReadFile("testdata/import/" + name)
		ok(t, err)
		return []JSONFile{{name, string(b)}}
	}
	look, err := c.ReadJSON(file("in1.json"), nil, true)
	ok(t, err)
	if len(look.New) != 1 || look.New[0].Name != "Jsonsson Jo" || look.New[0].At != 2 || c.person(11).Weight != 0 {
		t.Errorf("%+v", look)
	}
	r, err := c.ReadJSON(file("in1.json"), nil, false)
	ok(t, err)
	if r.N != 2 {
		t.Errorf("%+v", r)
	}
	sameAs(t, c, key["json"])

	c, _, _ = imports(t)
	r, err = c.ReadJSON(file("in3.json"), []int{1, 2, 3}, false)
	ok(t, err)
	if r.N != 1 || len(r.Added) != 3 || r.Changed[0] != (Changed{"Exempelberg Adam", 30000, 30900}) {
		t.Errorf("%+v", r)
	}
	if cat(c, unsorted) == nil {
		t.Error("no category")
	}
	j3 := key["j3"]
	j3.Cats = append(j3.Cats, []any{10014.0, "_NEW", 0.0, 0.0, 0.0, 0.0})
	sameAs(t, c, j3)
	_, err = c.ReadJSON([]JSONFile{{"x.json", "[1]"}}, nil, false)
	said(t, err, errUnread)
}

func TestImportFiles(t *testing.T) {
	h := &Host{dir: t.TempDir()}
	o, err := os.ReadFile("testdata/import/other.shi")
	ok(t, err)
	for _, n := range []string{"a.shi", "b.SHI", "c.csv", "c.json", "Cup.several.json", "Cup.changes.jsonl", ".in-1"} {
		ok(t, os.WriteFile(filepath.Join(h.dir, n), o, 0o600))
	}
	for kind, n := range map[string]int{KindShiai: 2, KindText: 1, KindJSON: 1, "": 0} {
		if all, err := h.ImportFiles(kind); err != nil || len(all) != n {
			t.Error(kind, all, err)
		}
	}
	b, err := h.ImportFile(KindShiai, "a.shi")
	ok(t, err)
	if d, err := h.Other("a.shi", b); err != nil || len(d.People) != 11 {
		t.Error(err)
	}
	_, err = h.ImportFile(KindJSON, "Cup.several.json")
	said(t, err, "No such file")
	_, err = h.ImportFile(KindShiai, "../a.shi")
	said(t, err, "No such file")
	_, err = h.Other("c.csv", []byte("not a competition"))
	said(t, err, errUnread)
}

// Two copies within a second: the first one must still be there.
func TestBackupTwice(t *testing.T) {
	dir := t.TempDir()
	h := &Host{dir: dir}
	if err := os.Mkdir(filepath.Join(dir, "backup"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"first", "second"} {
		from := filepath.Join(dir, text)
		if err := os.WriteFile(from, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := h.backup("x import.shi")(from); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := filepath.Glob(filepath.Join(dir, "backup", "*.shi"))
	if len(all) == 0 {
		t.Fatal("no copy")
	}
	if b, _ := os.ReadFile(all[0]); string(b) != "first" {
		t.Errorf("the oldest copy is %q", b)
	}
}
