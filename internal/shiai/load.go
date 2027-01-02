// SPDX-License-Identifier: GPL-3.0-or-later
// Follows read_custom_files in custom-category.c in JudoShiai, see NOTICE.

package shiai

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"judoshiaigo/internal/paper"
)

// A word in a tag, such as the one for who is out, would not be read as it stands.
var noTags = regexp.MustCompile(`%h[^\s<>"'/]*`)

// SystemFile is a file that is sent in: a system (.txt) or a page of its sheet (.svg).
// The folder is on the screen's own computer, and only these files are sent. (deviation D-214)
type SystemFile struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
	Size int    `json:"size"` // of a file that is too large to be sent
}

// Said is a line in the window Messages. Each % in the text is one of the words, in order.
type Said struct {
	Kind  string   `json:"kind"` // "file", "wrong" or nothing
	Text  string   `json:"text"`
	Words []string `json:"words,omitempty"`
	Line  int      `json:"line,omitempty"`
	List  []string `json:"list,omitempty"` // that is translated word by word
}

// Loaded is what became of the files.
type Loaded struct {
	Said     []Said       `json:"said"`
	N        int          `json:"n"`
	Examples []SystemFile `json:"examples"` // made here, to save and change
}

// LoadSystems reads systems and their sheets into the competition. One with the same short name is replaced.
func (c *Contest) LoadSystems(files []SystemFile, backup func() error) (*Loaded, error) {
	files = slices.Clone(files)
	byName := map[string]SystemFile{}
	for i := range files {
		files[i].Name = filepath.Base(strings.ReplaceAll(clean(files[i].Name, 200), "\\", "/"))
		byName[files[i].Name] = files[i]
	}
	slices.SortStableFunc(files, func(a, b SystemFile) int { return strings.Compare(a.Name, b.Name) })
	out := &Loaded{Said: []Said{}, Examples: []SystemFile{}}
	say := func(kind, text string, words ...string) {
		out.Said = append(out.Said, Said{Kind: kind, Text: text, Words: words})
	}
	var list []*ownSystem
	for _, f := range files {
		base, is := strings.CutSuffix(f.Name, ".txt")
		if !is {
			continue
		}
		say("file", "Reading file %", f.Name)
		if f.Size > mostSystemText || len(f.Data) > mostSystemText { // deviation D-197
			say("wrong", "The file is not a competition system. It is skipped.")
			continue
		}
		s, err := readSystem(f.Data)
		if err != nil {
			fault := &SystemFault{}
			if !errors.As(err, &fault) {
				fault.Text = err.Error()
			}
			out.Said = append(out.Said, Said{Kind: "wrong", Text: fault.Text, Words: fault.Words, Line: fault.Line})
			continue
		}
		if slices.ContainsFunc(list, func(o *ownSystem) bool { return o.table == s.table && o.short != s.short }) { // deviation D-217
			say("wrong", "Two systems cannot have these short names")
			continue
		}
		list = slices.DeleteFunc(list, func(o *ownSystem) bool { return o.table == s.table })
		list = append(list, s)
		out.sheets(s, base, byName)
	}
	out.N = len(list)
	if out.N == 0 {
		return out, nil
	}
	if err := backup(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.fresh(); err != nil {
		return nil, err
	}
	n := len(c.data.systems)
	for _, s := range list {
		if old := c.data.ownSystem(s.table); old == nil {
			n++
		} else if old.short != s.short { // the number is made from the name, and two names can give the same
			return nil, Problem{"Two systems cannot have these short names", old.short + ", " + s.short}
		}
	}
	if n > mostOwnSystems {
		return nil, Problem{"Too many systems", fmt.Sprint(mostOwnSystems)}
	}
	if err := c.save(Change{Systems: list}); err != nil {
		return nil, err
	}
	var names []string
	for _, s := range list {
		names = append(names, s.short)
	}
	c.log(logInfo, 0, "Custom systems loaded: "+strings.Join(names, ", "))
	return out, c.reorder() // a system in use may be another now
}

const mostSystemText = 1 << 20

// sheets finds the pages of the sheet, or makes one.
func (l *Loaded) sheets(s *ownSystem, base string, files map[string]SystemFile) {
	say := func(kind, text string, words ...string) {
		l.Said = append(l.Said, Said{Kind: kind, Text: text, Words: words})
	}
	s.templates = nil
	for page := 1; page <= mostOwnPages; page++ {
		name := fmt.Sprintf("%s-%d.svg", base, page)
		f, there := files[name]
		if !there && page == 1 {
			say("wrong", "The file % is missing", name)
			name = base + ".svg"
			if f, there = files[name]; !there {
				say("", "Making an example template, %", name)
				f, there = SystemFile{Name: name, Data: []byte(s.example())}, true // of the size of a page (deviation D-215)
				l.Examples = append(l.Examples, f)
			}
		}
		if !there {
			break
		}
		if f.Size > mostSheet || len(f.Data) > mostSheet { // deviation D-205
			say("wrong", "The file % is too large", name)
			break
		}
		s.templates = append(s.templates, f.Data)
		l.check(name, f.Data)
	}
	if n := len(s.templates); n == 1 {
		say("", "1 page found")
	} else {
		say("", "% pages found", fmt.Sprint(n))
	}
}

// check tells what there is in a template that will not be on the sheet. (deviation D-216)
func (l *Loaded) check(name string, data []byte) {
	missed, err := (&paper.Page{W: 595, H: 842}).Draw(noTags.ReplaceAllString(plain(data), ""))
	missed = slices.DeleteFunc(missed, func(s string) bool { return s == paper.NoScripts }) // they are never seen on paper
	if err != nil {
		l.Said = append(l.Said, Said{Kind: "wrong", Text: "The file % is not a drawing that can be read", Words: []string{name}})
	} else if len(missed) > 0 {
		l.Said = append(l.Said, Said{Kind: "wrong", Text: "% has something that is not drawn:", Words: []string{name}, List: missed})
	}
}

// shade of place n in the window where a draw is made by hand.
func (s *ownSystem) shade(n int) bool {
	for i, p := range s.pools {
		if slices.ContainsFunc(p.members, func(c ownSide) bool { return c.kind == fromPlace && int(c.number) == n }) {
			return i%2 == 1
		}
	}
	return n > s.max/4 && n <= s.max/2 || n > s.max*3/4
}
