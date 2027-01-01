// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judoinfo/comm.c and main.c in JudoShiai, see NOTICE.

// Package info is the info board: the matches to come on each mat, as JudoInfo shows them. All the
// screens share one connection to JudoShiai.
package info

import (
	"context"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"judoshiaigo/internal/link"
	"judoshiaigo/internal/wire"
)

const (
	mats  = 20
	lines = 11 // the match that ended last, and ten to come

	nameMask = ^int32(0x00ff0000) // JudoShiai keeps the match in a team event there
	teamPart = 0x00ff0000
	noMatch  = 1000
	firstRow = 10 // lower numbers are not athletes

	askEvery   = 100 * time.Millisecond // JudoInfo's own rhythm
	askAgain   = 2 * time.Second
	allAtMost  = 2 * time.Second
	normalTime = 4 * time.Minute // for a match, until we have seen how it goes
	longest    = 15 * time.Minute
)

// Extras are what JudoInfo does not have. All are off until the organiser allows them; each screen
// then chooses for itself.
type Extras struct {
	Layout bool `json:"layout"`
	Flags  bool `json:"flags"`
	Time   bool `json:"time"`
	Club   bool `json:"club"`
}

// Person is one athlete on the board. Unknown until JudoShiai has told the name.
type Person struct {
	Last  string `json:"last"`
	First string `json:"first"`
	Club  string `json:"club"`
	Flag  string `json:"flag,omitempty"`
}

// Row is one match. White is nil in the first row, which has the winner in Blue.
type Row struct {
	Category string  `json:"category"`
	Label    string  `json:"label"` // "U11-30 #4"
	Key      string  `json:"key"`   // the same match has the same key
	First    bool    `json:"first"` // match number one
	Round    int32   `json:"round"`
	Blue     *Person `json:"blue"`
	White    *Person `json:"white"`
	Rest     int     `json:"rest,omitempty"`  // seconds of rest left
	Start    int64   `json:"start,omitempty"` // about when, seconds since 1970

	file string // the category as JudoInfo writes it to its file
}

// Mat is one column.
type Mat struct {
	Number int   `json:"number"`
	Live   bool  `json:"live"` // has had a match with two known athletes: JudoInfo shows it by itself
	Rows   []Row `json:"rows"`
}

// View is everything a screen shows.
type View struct {
	Light link.Light `json:"light"`
	Rev   int64      `json:"rev"`
	Alpha bool       `json:"alpha"` // the mats are called A, B, C
	Mats  []Mat      `json:"mats"`
}

type slot struct {
	wire.Match
	restEnd time.Time
	have    bool
}

// Own is the competition of our own main program. What the matches do not have comes straight from it.
type Own interface {
	Countries() map[int32]string
	Bracket(category, number int32, lang string) ([]byte, error)
}

// Board is what we know of the matches.
type Board struct {
	Allowed  func() Extras
	Revision func() int64
	Web      func() string // JudoShiai's own web pages, "http://address:8088"
	// Edit gets what is told about an athlete. Only the judogi control hears it.
	Edit func(wire.EditCompetitor)
	Own  func() Own // our own main program, nil when another one is followed

	link *link.Link
	now  func() time.Time

	mu        sync.Mutex
	light     link.Light
	mats      [mats][lines]slot
	live      [mats]bool
	pace      [mats]pace
	alpha     bool
	names     map[int32]wire.Name
	old       map[int32]bool // names from before the connection broke: shown, and asked for again
	asked     map[int32]time.Time
	answers   int
	countries map[int32]string
	all       time.Time
	watch     map[chan struct{}]struct{}

	sheets map[string]*sheet
}

// New makes a board that connects to address.
func New(address func() string) *Board { return newBoard(wire.AppInfo, address) }

func newBoard(app int32, address func() string) *Board {
	b := &Board{light: link.Yellow, now: time.Now, watch: map[chan struct{}]struct{}{}, countries: map[int32]string{},
		names: map[int32]wire.Name{0: {}}, old: map[int32]bool{}, asked: map[int32]time.Time{}, sheets: map[string]*sheet{},
		Allowed: func() Extras { return Extras{} }, Revision: func() int64 { return 0 }, Web: func() string { return "" }, Own: func() Own { return nil },
		Edit: func(wire.EditCompetitor) {}}
	b.link = link.New(rand.Int32N(1<<30)+1, app, address, b.got, b.lamp,
		wire.Message{Type: wire.TypeSettingsReq}, wire.Message{Type: wire.TypeAllReq})
	return b
}

// Run keeps the connection until ctx ends.
func (b *Board) Run(ctx context.Context) {
	go b.link.Run(ctx)
	go b.readCountries(ctx)
	t := time.NewTicker(askEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.askName()
		}
	}
}

func (b *Board) lamp(l link.Light) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if l == link.Green { // it may be another competition now (deviation D-131)
		for n := range b.names {
			b.old[n] = n != 0
		}
		clear(b.asked)
	}
	b.light = l
	b.tell()
}

func (b *Board) got(m wire.Message) {
	if m.Edit != nil {
		b.Edit(*m.Edit)
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	switch m.Type {
	case wire.TypeMatches, wire.TypeMatchInfo:
		for _, x := range m.Matches {
			b.match(x)
		}
	case wire.TypeNameInfo:
		n := *m.Name
		n.Index &= nameMask
		b.names[n.Index] = n
		delete(b.old, n.Index)
		delete(b.asked, n.Index)
		b.answers++
	case wire.TypeSettings:
		b.alpha = m.Alpha
	default:
		return
	}
	b.tell()
}

func (b *Board) match(m wire.Match) {
	t, p := int(m.Tatami)-1, int(m.Position)
	if t < 0 || t >= mats || p < 0 || p >= lines {
		return
	}
	now, s := b.now(), &b.mats[t][p]
	if p == 0 {
		b.pace[t].ended(now, s.have, s.Category != m.Category || s.Number != m.Number)
	}
	*s = slot{Match: m, restEnd: now.Add(time.Duration(m.Rest) * time.Second), have: true}
	if m.Blue != 0 && m.White != 0 {
		b.live[t] = true
	}
}

// category gives the number to ask for the category's name. A match in a team event has a name of its own.
func category(m wire.Match) int32 {
	c := m.Category
	if c&teamPart != 0 && m.Number < 999 {
		c = c&0x00ffffff | m.Number<<24
	}
	return c & nameMask
}

// missing lists the names the board needs. Athlete number 1000 is one like the others (deviation D-135). The caller holds the lock.
func (b *Board) missing() []int32 {
	var out []int32
	for t := range b.mats {
		for p, s := range b.mats[t] {
			if !s.have || s.Number >= noMatch {
				continue
			}
			for i, n := range []int32{category(s.Match), s.Blue, s.White} {
				n &= nameMask
				if _, ok := b.names[n]; ok && !b.old[n] || (i > 0 && n < firstRow) || n == 0 || (i == 2 && p == 0) {
					continue
				}
				if time.Since(b.asked[n]) > askAgain {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// askName asks for one name at a time, and less often when other info boards are asking too: JudoShiai
// sends each answer to all of them.
func (b *Board) askName() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.light != link.Green {
		return
	}
	others := b.answers
	b.answers = 0
	for _, x := range []struct{ more, oneOf int }{{10, 8}, {5, 4}, {2, 2}} { // as JudoInfo
		if others > x.more {
			if rand.IntN(x.oneOf) != 0 {
				return
			}
			break
		}
	}
	if want := b.missing(); len(want) > 0 {
		n := want[rand.IntN(len(want))]
		b.asked[n] = time.Now()
		b.link.Send(wire.Message{Type: wire.TypeNameReq, Name: &wire.Name{Index: n}})
	}
}

// Again asks JudoShiai for all the matches once more, as the right button does in JudoInfo.
func (b *Board) Again() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.light != link.Green || time.Since(b.all) < allAtMost {
		return false
	}
	b.all = time.Now()
	return b.link.Send(wire.Message{Type: wire.TypeAllReq})
}

func (b *Board) person(index int32) *Person {
	n, ok := b.names[index&nameMask]
	if !ok {
		return nil
	}
	return &Person{Last: n.Last, First: n.First, Club: n.Club, Flag: Flag(b.countries[index])}
}

// View as it is now.
func (b *Board) View() View {
	allowed, rev := b.Allowed(), b.Revision()
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	v := View{Light: b.light, Rev: rev, Alpha: b.alpha, Mats: []Mat{}}
	for t := range b.mats {
		m := Mat{Number: t + 1, Live: b.live[t], Rows: []Row{}}
		for p, s := range b.mats[t][:lines-1] {
			if !s.have || s.Number >= noMatch {
				break
			}
			m.Rows = append(m.Rows, b.row(t, p, s, now, allowed))
		}
		if len(m.Rows) > 0 || m.Live { // nothing is made up for a mat that has never had a match (deviation D-134)
			v.Mats = append(v.Mats, m)
		}
	}
	return v
}

func (b *Board) row(t, p int, s slot, now time.Time, allowed Extras) Row {
	name := "?"
	if n, ok := b.names[category(s.Match)]; ok {
		name = n.Last
	}
	r := Row{Category: name, Label: name + " #" + itoa(int(s.Number)), First: s.Number == 1, Round: s.Round, Blue: b.person(s.Blue),
		Key: itoa(int(s.Category)) + "-" + itoa(int(s.Number))}
	if n, ok := b.names[s.Category&nameMask]; ok {
		r.file = n.Last
	}
	if s.Category&teamPart != 0 {
		if r.Label = name + " #" + itoa(int(s.Category>>16&0xff)); s.Number == 999 {
			r.Label = "*" + r.Label
		}
	}
	if !allowed.Flags && r.Blue != nil {
		r.Blue.Flag = ""
	}
	if p == 0 {
		return r
	}
	if r.White = b.person(s.White); !allowed.Flags && r.White != nil {
		r.White.Flag = ""
	}
	if left := s.restEnd.Sub(now); left > 0 {
		r.Rest = int((left + time.Second - 1) / time.Second)
	}
	if allowed.Time {
		r.Start = b.pace[t].start(p, now)
	}
	return r
}

// Text is the file "Write to file" makes in JudoInfo: one line for each match to come.
func (b *Board) Text(mat, rows int) string {
	var out strings.Builder
	for _, m := range b.View().Mats {
		if m.Number != mat {
			continue
		}
		for i := 1; i < rows; i++ {
			cells := make([]string, 7)
			if i < len(m.Rows) {
				r := m.Rows[i]
				cells[0] = r.file
				for j, p := range []*Person{r.Blue, r.White} {
					if p != nil {
						copy(cells[1+3*j:], []string{p.Last, p.First, p.Club})
					}
				}
			}
			out.WriteString(strings.Join(cells, ";") + "\r\n")
		}
	}
	return out.String()
}

// pace tells how fast the matches go on one mat.
type pace struct {
	last time.Time // when a match ended
	took []time.Duration
}

func (p *pace) ended(now time.Time, before, other bool) {
	if !before || !other {
		return
	}
	if took := now.Sub(p.last); !p.last.IsZero() && took < longest {
		if p.took = append(p.took, took); len(p.took) > 10 {
			p.took = p.took[1:]
		}
	}
	p.last = now
}

// start gives about when the match in this row begins. Zero for the one that is on, and while we have
// not seen a match end. (deviation D-16)
func (p *pace) start(row int, now time.Time) int64 {
	if row < 2 || p.last.IsZero() || now.Sub(p.last) > 2*longest {
		return 0
	}
	each := normalTime
	if len(p.took) >= 3 { // the one in the middle: a long break does not count
		s := slices.Clone(p.took)
		slices.Sort(s)
		each = s[len(s)/2]
	}
	at := p.last.Add(each)
	if at.Before(now) {
		at = now
	}
	return at.Add(time.Duration(row-2) * each).Unix()
}

func (b *Board) tell() {
	for c := range b.watch {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// Watch gives a channel that gets a signal at every change.
func (b *Board) Watch() (<-chan struct{}, func()) {
	c := make(chan struct{}, 1)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.watch[c] = struct{}{}
	return c, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.watch, c)
	}
}
