// SPDX-License-Identifier: GPL-3.0-or-later
// Follows get_name_and_club_text and get_club_text in util.c, and completion.c, in JudoShiai, see NOTICE.

package shiai

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"

	"judoshiaigo/internal/paper"
)

/* how names, clubs and mats are written, everywhere */

// What is written as the club.
const (
	onlyClub    = 1
	onlyCountry = 2
	clubAndLand = 3
)

// The order in a name.
const (
	firstLastClub = iota
	lastFirstClub
	clubLastFirst
)

// Format is how names, clubs, sheets and mats are shown. It belongs to the competition and is the same on every
// screen (deviation D-158). Nothing set is what JudoShiai starts with.
type Format struct {
	Clubs   int      `json:"clubs"`   // onlyClub and so on. 0: onlyClub
	Full    bool     `json:"full"`    // no abbreviations in the sheets
	Names   int      `json:"names"`   // firstLastClub and so on
	Weights bool     `json:"weights"` // on the sheets of pools
	NoGrade bool     `json:"noGrade"` // on sheets and web pages
	Wide    bool     `json:"wide"`    // Pool Style 2: every single pool as a pool of seven
	Letters bool     `json:"letters"` // Tatami A, B, C
	Medals  [4]Medal `json:"medals"`  // what was chosen the last time in Move Medal Matches
}

// Medal is where a kind of medal match goes.
type Medal struct {
	Mat   int32 `json:"mat"` // 0: nowhere
	Delay bool  `json:"delay"`
}

// Check tells whether it can be.
func (f Format) Check() error {
	if f.Clubs < 0 || f.Clubs > clubAndLand || f.Names < 0 || f.Names > clubLastFirst {
		return errors.New("not understood")
	}
	for _, m := range f.Medals {
		if m.Mat < 0 || m.Mat > mostMats {
			return errors.New("not understood")
		}
	}
	return nil
}

// Differ is what is not as before, for the log.
func (f Format) Differ(now Format) (list []Entry) {
	on := map[bool]string{true: "on", false: "off"}
	add := func(what, was, is string) {
		if was != is {
			list = append(list, Entry{Kind: "Settings", What: what, Was: was, Now: is})
		}
	}
	clubs := []string{"", "Club Name Only", "Country Name Only", "Both Club and Country"}
	names := []string{"Name Surname, Country/Club", "Surname Name, Country/Club", "Country/Club,  Surname Name"}
	add("Club Text Selection", clubs[f.clubs()], clubs[now.clubs()])
	add("Abbreviations in Sheets", on[!f.Full], on[!now.Full])
	add("Name Format", names[f.Names], names[now.Names])
	add("Weights Visible", on[f.Weights], on[now.Weights])
	add("Grade Visible", on[!f.NoGrade], on[!now.NoGrade])
	add("Pool Style 2", on[f.Wide], on[now.Wide])
	add("Alpha tatami (eg. A, B, etc.)", on[f.Letters], on[now.Letters])
	return list
}

func (f Format) clubs() int {
	if f.Clubs == 0 {
		return onlyClub
	}
	return f.Clubs
}

// Mat is what a mat is called.
func (f Format) mat(n int32) string {
	if f.Letters && n > 0 && n <= 26 {
		return string(rune('A' + n - 1))
	}
	return strconv.Itoa(int(n))
}

// Club is a line in clubs.txt.
type Club struct {
	Name  string `json:"name"`
	Short string `json:"short"`
	Town  string `json:"town"`
}

// writing is the format with the list of clubs. It is never changed, only replaced.
type writing struct {
	Format
	list map[string]Club
}

// What a club is written for.
type clubFor int

const (
	inLists  clubFor = iota
	inSheets         // the abbreviation, when there is one
	inPages          // with the town
)

// club is what stands for the club of an athlete.
func (w *writing) club(a *Person, where clubFor) string {
	if a == nil {
		return ""
	}
	if a.First == nobody && a.Last == nobody { // not to be named
		return nobody
	}
	c, kind := w.list[a.Club], w.clubs()
	switch {
	case where == inSheets && !w.Full:
		if kind&onlyCountry != 0 && a.Country != "" {
			return a.Country
		}
		if c.Short != "" {
			return c.Short
		}
		return a.Club
	case where == inPages && kind == onlyClub:
		if c.Town != "" {
			return a.Club + ", " + c.Town
		}
		return a.Club
	case kind == onlyClub:
		return a.Club
	case kind == onlyCountry:
		return a.Country
	case a.Country == "":
		return a.Club
	case a.Club == "":
		return a.Country
	}
	return a.Country + "/" + a.Club
}

// name without a club.
func (w *writing) name(a *Person) string {
	if w.Names == firstLastClub {
		return a.First + " " + a.Last
	}
	return a.Last + " " + a.First
}

// both is the name with the club.
func (w *writing) both(a *Person, where clubFor) string {
	name, club := w.name(a), w.club(a, where)
	switch {
	case club == "":
		return name
	case w.Names == clubLastFirst:
		return club + ", " + name
	}
	return name + ", " + club
}

// fit is both, with lead before and tail after. What there is no room for is cut from the club first, wherever it stands.
func (w *writing) fit(lead string, a *Person, where clubFor, tail string, room, size float64, bold bool) string {
	name, club := w.name(a), w.club(a, where)
	switch {
	case club == "":
		return paper.Fit(lead+name, "", tail, room, size, bold)
	case w.Names != clubLastFirst:
		return paper.Fit(lead+name, ", "+club, tail, room, size, bold)
	}
	fits := func(s string) bool { return paper.Width(s, size, bold) <= room }
	if s := lead + club + ", " + name + tail; fits(s) {
		return s
	}
	for r := []rune(club); len(r) > 2; r = r[:len(r)-1] {
		if s := lead + strings.TrimRight(string(r), " ") + "…, " + name + tail; fits(s) {
			return s
		}
	}
	return paper.Fit(lead+name, "", tail, room, size, bold)
}

/* clubs.txt: a club on each line, Club=Abbreviation>Town */

const mostClubs = 1 << 20 // bytes

func readClubs(b []byte) (list []Club) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	for line := range strings.Lines(strings.ToValidUTF8(string(b), "\uFFFD")) {
		if line = strings.TrimRight(line, "\r\n"); len(line) < 2 {
			continue
		}
		name, rest, _ := strings.Cut(line, "=")
		short, town, _ := strings.Cut(rest, ">")
		if name != "" {
			list = append(list, Club{name, short, town})
		}
	}
	return list
}

func writeClubs(list []Club) []byte {
	var b strings.Builder
	for _, c := range list {
		b.WriteString(c.Name)
		if c.Short != "" || c.Town != "" {
			b.WriteString("=" + c.Short)
		}
		if c.Town != "" {
			b.WriteString(">" + c.Town)
		}
		b.WriteString("\n")
	}
	return []byte(b.String())
}

// asClub makes texts that can stand in clubs.txt.
func asClub(c Club) Club {
	for _, s := range []*string{&c.Name, &c.Short, &c.Town} {
		*s = strings.TrimSpace(strings.NewReplacer("=", " ", ">", " ").Replace(clean(*s, 100)))
	}
	return c
}

// Clubs are those in clubs.txt, in the program's own folder. (deviation D-155)
func (h *Host) Clubs() []Club {
	if w := h.writing.Load(); w != nil {
		list := make([]Club, 0, len(w.list))
		for _, c := range w.list {
			list = append(list, c)
		}
		slices.SortFunc(list, func(a, b Club) int { return compareFold(a.Name, b.Name) })
		return list
	}
	return nil
}

// KnownClub is a club with how many it has in the competition.
type KnownClub struct {
	Club
	Count int  `json:"count"`
	Filed bool `json:"filed"` // it is in clubs.txt
}

// Known are all the clubs: those in clubs.txt and those of the competition. (deviation D-156)
func (h *Host) Known() []KnownClub {
	by, list := map[string]*KnownClub{}, []KnownClub{}
	for _, c := range h.Clubs() {
		by[c.Name] = &KnownClub{Club: c, Filed: true}
	}
	if c := h.open.Load(); c != nil {
		c.mu.Lock()
		for _, p := range c.data.People {
			if p.Club == "" || p.Deleted&Deleted != 0 || p.Visible == 0 {
				continue
			}
			if by[p.Club] == nil {
				by[p.Club] = &KnownClub{Club: Club{Name: p.Club}}
			}
			by[p.Club].Count++
		}
		c.mu.Unlock()
	}
	for _, c := range by {
		list = append(list, *c)
	}
	slices.SortFunc(list, func(a, b KnownClub) int { return compareFold(a.Name, b.Name) })
	return list
}

// Rewrite takes in the format and clubs.txt again. Everything that is shown follows at once.
func (h *Host) Rewrite() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.text.Lock()
	w := &writing{list: map[string]Club{}}
	if h.Format != nil {
		w.Format = h.Format()
	}
	h.textAt = ""
	if h.ClubFile != "" {
		h.textAt = h.stampOf()
		if b, err := os.ReadFile(h.ClubFile); err == nil && len(b) <= mostClubs {
			for _, c := range readClubs(b) {
				w.list[c.Name] = c // the last one counts, as in JudoShiai
			}
		}
	}
	h.writing.Store(w)
	h.rewrites.Add(1)
	h.text.Unlock()
	if c := h.open.Load(); c != nil {
		c.written(w)
	}
	if h.server != nil {
		h.server.settings(nil)
	}
	h.changed()
}

// Rewritten counts how many times the clubs or the format have been another.
func (h *Host) Rewritten() int64 { return h.rewrites.Load() }

func (h *Host) stampOf() string {
	i, err := os.Stat(h.ClubFile)
	if err != nil {
		return "none"
	}
	return i.ModTime().String() + " " + strconv.FormatInt(i.Size(), 10)
}

// lookAtClubs takes clubs.txt in again when somebody has changed it.
func (h *Host) lookAtClubs() {
	h.text.Lock()
	other := h.ClubFile != "" && h.textAt != "" && h.textAt != h.stampOf()
	h.text.Unlock()
	if other {
		h.Rewrite()
	}
}

// KeepClubs writes what is changed in clubs.txt: lines with the name of a club replace those that are there. Nothing
// but a name is a club without an abbreviation, which is still offered while typing.
func (h *Host) KeepClubs(changed []Club) error { return h.keepClubs(changed, "") }

// MergeClubs is for a club that is spelled in two ways. The one that is left keeps an abbreviation that only the other had.
func (h *Host) MergeClubs(by Source, from, to string) (int, []string, error) {
	c := h.Contest()
	if c == nil {
		return 0, nil, Problem{"No competition is open", ""}
	}
	n, not, err := c.By(by).MergeClubs(from, to)
	if err != nil {
		return n, not, err
	}
	old, kept := Club{}, Club{Name: to}
	for _, o := range h.Clubs() {
		switch o.Name {
		case from:
			old = o
		case to:
			kept = o
		}
	}
	if old.Name == "" {
		return n, not, nil
	}
	if kept.Short == "" {
		kept.Short = old.Short
	}
	if kept.Town == "" {
		kept.Town = old.Town
	}
	return n, not, h.keepClubs([]Club{kept}, from)
}

func (h *Host) keepClubs(changed []Club, gone string) error {
	if h.ClubFile == "" || len(changed) == 0 {
		return nil
	}
	h.text.Lock()
	b, err := os.ReadFile(h.ClubFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		h.text.Unlock()
		return Problem{"Not saved", err.Error()}
	}
	list := slices.DeleteFunc(readClubs(b), func(o Club) bool { return gone != "" && o.Name == gone })
	for _, c := range changed {
		if c = asClub(c); c.Name == "" {
			continue
		}
		list = slices.DeleteFunc(list, func(o Club) bool { return o.Name == c.Name })
		list = append(list, c)
	}
	slices.SortStableFunc(list, func(a, b Club) int { return compareFold(a.Name, b.Name) })
	out := writeClubs(list)
	if len(out) > mostClubs {
		err = errors.New("too many clubs")
	} else {
		err = replaceFile(h.ClubFile, out)
	}
	h.text.Unlock()
	if err != nil {
		return Problem{"Not saved", err.Error()}
	}
	h.Rewrite()
	return nil
}

func replaceFile(path string, b []byte) error {
	if err := os.WriteFile(path+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

func compareFold(a, b string) int {
	if n := strings.Compare(strings.ToLower(a), strings.ToLower(b)); n != 0 {
		return n
	}
	return strings.Compare(a, b)
}

// written is a new way to write. The boards are told the names again when they are not what they were.
func (c *Contest) written(w *writing) {
	c.writing.Store(w)
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, who := range sorted(c.named) {
		c.tellName(who)
	}
}
