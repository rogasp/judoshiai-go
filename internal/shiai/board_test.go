// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"judoshiaigo/internal/wire"
)

// JudoShiai drew the sheets in these files. The info board shows the page that the match stands on.
func TestBracketShowsTheMatch(t *testing.T) {
	files, err := filepath.Glob("testdata/draws/*.shi")
	ok(t, err)
	seen, checked := map[int32]bool{}, 0
	for _, file := range files {
		c := copied(t, "draws/"+filepath.Base(file))
		b := c.printer(Look{}).book
		for _, f := range b.fights {
			k := b.cat(f.category)
			// 1 is an empty place: then there is no match
			if k == nil || k.System == 0 || !k.ours() || k.Pages() == 1 || f.deleted&Deleted != 0 || f.blue == 1 || f.white == 1 {
				continue
			}
			p, there := b.paper(*k, b.pageOf(*k, f.number)), false
			for _, r := range p.Rings {
				there = there || r.N == int(f.number)
			}
			for _, n := range p.Names { // the first round of the largest has no numbers
				there = there || f.number <= 64 && n.Full && n.Who == f.blue
			}
			for _, x := range p.Tables {
				for _, r := range x.Rows {
					there = there || strings.HasPrefix(x.Title, "Matches") && r[0].Text == strconv.Itoa(int(f.number))
				}
			}
			if !there {
				t.Errorf("%s: system %d, table %d, %d athletes: match %d is not on page %d", file, k.System, k.Table, k.Count, f.number, p.Page)
			}
			seen[k.System], checked = true, checked+1
		}
	}
	if len(seen) < 4 || checked < 1000 {
		t.Error("too few", seen, checked)
	}
}

func TestBracketAndCountries(t *testing.T) {
	c := copied(t, "draws/draws-2.shi")
	k := c.data.Categories[0]
	png, err := c.Bracket(k.Index, 1, "sv")
	ok(t, err)
	if len(png) < 1000 || string(png[1:4]) != "PNG" {
		t.Error("no picture", len(png))
	}
	if png, err = c.Bracket(1, 1, "en"); err != nil || png != nil {
		t.Error("a picture of nothing", err)
	}
	if got := c.Countries(); len(got) != len(c.data.People) {
		t.Error(len(got))
	}
	if Speaks("xx") || !Speaks("sv") {
		t.Error("languages")
	}
}

// As in JudoShiai the boards are told, they do not ask again for a name they have.
func TestNewNameOfCategoryIsTold(t *testing.T) {
	c := copied(t, "draws/draws-2.shi")
	var got []wire.Name
	c.tell = func(m wire.Message) {
		if m.Type == wire.TypeNameInfo {
			got = append(got, *m.Name)
		}
	}
	k, name := c.data.Categories[0], "New name"
	ok(t, c.EditCategory(k.Index, CategoryEdit{Name: &name}))
	if len(got) != 1 || got[0] != (wire.Name{Index: k.Index, Last: name}) {
		t.Errorf("%+v", got)
	}
}
