// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

func systemFile(t *testing.T, name string) SystemFile {
	t.Helper()
	b, err := os.ReadFile("testdata/custom/" + name)
	ok(t, err)
	return SystemFile{Name: name, Data: b}
}

func told(l *Loaded) string {
	var all []string
	for _, m := range l.Said {
		s := m.Text
		for _, w := range m.Words {
			s = strings.Replace(s, "%", w, 1)
		}
		if m.Line > 0 {
			s = fmt.Sprintf("%d: %s", m.Line, s)
		}
		all = append(all, strings.TrimSpace(s+" "+strings.Join(m.List, ", ")))
	}
	return strings.Join(all, "\n")
}

func TestLoadSystems(t *testing.T) {
	c := copied(t, "day0.shi")
	backups := 0
	load := func(files ...SystemFile) *Loaded {
		t.Helper()
		l, err := c.LoadSystems(files, func() error { backups++; return nil })
		ok(t, err)
		return l
	}
	sheet := SystemFile{Name: "b3-1.svg", Data: []byte(`<svg width="630" height="891"><text%h-m1-1>%n1-1-first</text><script>x</script><image width="5"/></svg>`)}
	bad := systemFile(t, "rr-3.txt")
	bad.Name, bad.Data = "bad.txt", append([]byte("\n\n"), strings.Replace(string(bad.Data), ":", ";", 1)...)
	screens := 0
	c.changed = func() { screens++ }
	l := load(SystemFile{Name: "shopping.txt", Data: []byte("milk and bread")}, sheet, systemFile(t, "b3.txt"), systemFile(t, "ranskalainen-8.txt"), bad,
		SystemFile{Name: "ranskalainen-8-1.svg", Size: 9 << 20})
	lines := strings.Split(told(l), "\n")
	for i, want := range []string{"Reading file b3.txt", "b3-1.svg has something that is not drawn: pictures", "1 page found", "Reading file bad.txt", "", "Reading file ranskalainen-8.txt", "The file ranskalainen-8-1.svg is too large", "0 pages found",
		"Reading file shopping.txt", "The file is not a competition system. It is skipped."} {
		if want != "" && (i >= len(lines) || lines[i] != want) {
			t.Fatalf("line %d is not %q in\n%s", i, want, told(l))
		}
	}
	if l.Said[4].Line < 3 || l.N != 2 || backups != 1 || len(l.Examples) != 0 {
		t.Errorf("%+v %d %d", l.Said[4], l.N, backups)
	}
	if screens == 0 {
		t.Error("the other screens are not told")
	}
	// Nothing to read changes nothing.
	if l := load(bad); l.N != 0 || backups != 1 {
		t.Errorf("%+v", l)
	}
	// A system without a sheet gets an example, and a folder more adds to what is there.
	l = load(systemFile(t, "rr-3.txt"))
	if got := told(l); !strings.Contains(got, "The file rr-3-1.svg is missing\nMaking an example template, rr-3.svg\n1 page found") || len(l.Examples) != 1 || l.Examples[0].Name != "rr-3.svg" {
		t.Errorf("%s", got)
	}
	// It is used when it is sent in, as the original does.
	l = load(systemFile(t, "rr-3.txt"), l.Examples[0])
	if got := told(l); !strings.Contains(got, "missing\n1 page found") || strings.Contains(got, "not drawn") {
		t.Errorf("%s", got)
	}
	names := []string{}
	for _, w := range c.List().Systems[:5] {
		names = append(names, w.Name)
	}
	if got := strings.Join(names, "|"); !strings.HasPrefix(got, "* Customized *|") || !strings.HasSuffix(got, "|* Default *") {
		t.Error(got)
	}
	// What is in the file is what was read.
	d, err := c.store.Load()
	ok(t, err)
	pages := 0
	for _, s := range d.systems {
		pages += len(s.templates)
	}
	if len(d.systems) != 3 || pages != 2 {
		t.Errorf("%d systems with %d pages", len(d.systems), pages)
	}
}

// Ad and BC have the same number, which is made from the letters. (deviation D-217)
func TestTwoNamesWithOneNumber(t *testing.T) {
	c := copied(t, "day0.shi")
	named := func(name string) SystemFile {
		f := systemFile(t, "rr-3.txt")
		f.Name, f.Data = name+".txt", regexp.MustCompile(`"?rr3"?`).ReplaceAll(f.Data, []byte(name))
		return f
	}
	none := func() error { return nil }
	l, err := c.LoadSystems([]SystemFile{named("Ad"), named("BC")}, none)
	ok(t, err)
	if l.N != 1 || !strings.Contains(told(l), "Two systems cannot have") {
		t.Errorf("%d %s", l.N, told(l))
	}
	if _, err := c.LoadSystems([]SystemFile{named("BC")}, none); err == nil {
		t.Error("one took the place of the other")
	}
}

// A system that is replaced while categories are drawn with it must never stop the program.
func TestReplaceSystemInUse(t *testing.T) {
	c := copied(t, "custom/words.shi")
	for _, k := range c.data.systems {
		for _, name := range []string{"b3.txt", "1-2.txt", "ranskalainen-16.txt", "2-7.txt"} {
			s, err := readSystem(systemFile(t, name).Data)
			ok(t, err)
			s.table, s.short = k.table, k.short
			s.templates = [][]byte{[]byte(s.example())}
			c.mu.Lock()
			ok(t, c.save(Change{Systems: []*ownSystem{s}}))
			c.mu.Unlock()
			c.List()
			c.Day()
			for _, k := range c.data.Categories {
				if k.System == systemCustom {
					if pg, _, _ := c.Leaf(k.Index, 0, Look{Lang: "en"}, nil); pg == nil {
						t.Error(k.Name)
					}
				}
			}
		}
	}
}

func TestChooseOwnSystem(t *testing.T) {
	c := copied(t, "custom/words.shi")
	own := c.data.systems[0]
	ok(t, c.AddCategory(CategoryEdit{Name: text("X-1"), Wanted: num(wantCustom), Table: num(own.table)}))
	if k := c.category("X-1"); k.Wanted != wantCustom || k.Table != own.table {
		t.Errorf("%+v", k)
	}
	if err := c.EditCategory(c.category("X-1").Index, CategoryEdit{Wanted: num(wantCustom), Table: num(32)}); err == nil {
		t.Error("no such system")
	}
	ok(t, c.EditCategory(c.category("X-1").Index, CategoryEdit{Wanted: num(1)}))
	if k := c.category("X-1"); k.Wanted != 1 || k.Table != 0 {
		t.Errorf("%+v", k)
	}
	row := func(table int32) string { return fmt.Sprintf("0 3 9 22 %d", table) }
	if v, good := c.setting("DefaultCat1", row(own.table)); !good || v != row(own.table) {
		t.Error("the default system", v)
	}
	if _, good := c.setting("DefaultCat1", row(32)); good {
		t.Error("no such system")
	}
}
