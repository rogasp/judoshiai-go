// SPDX-License-Identifier: GPL-3.0-or-later

package demo

import (
	"context"
	"embed"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"judoshiaigo/internal/wire"
)

//go:embed matches.json
var matchesJSON []byte

//go:embed brackets
var brackets embed.FS

const (
	demoMats  = 3
	rest      = 170
	firstName = 10000 // categories; the athletes of the matches start at 2000
)

type person struct{ Last, First, Club, Country string }

type match struct {
	Mat           int
	Category      string
	Number, Round int32
	Rest          bool
	Blue, White   *person
}

type queue struct {
	names     map[int32]wire.Name
	countries map[int32]string
	all, now  [demoMats][]wire.Match // position 0 first
	free      map[wire.Match]time.Time
}

func newQueue() *queue {
	q := &queue{names: map[int32]wire.Name{}, countries: map[int32]string{}}
	var list []match
	if err := json.Unmarshal(matchesJSON, &list); err != nil {
		panic(err)
	}
	seen, cats := map[person]int32{}, map[string]int32{}
	who := func(p *person) int32 {
		if p == nil {
			return 0
		}
		if seen[*p] == 0 {
			n := int32(2000 + len(seen))
			seen[*p] = n
			q.names[n], q.countries[n] = wire.Name{Index: n, Last: p.Last, First: p.First, Club: p.Club}, p.Country
		}
		return seen[*p]
	}
	for _, m := range list {
		if cats[m.Category] == 0 {
			n := int32(firstName + 1 + len(cats))
			cats[m.Category] = n
			q.names[n] = wire.Name{Index: n, Last: m.Category}
		}
		x := wire.Match{Tatami: int32(m.Mat), Category: cats[m.Category], Number: m.Number, Round: m.Round, Blue: who(m.Blue), White: who(m.White)}
		if m.Rest {
			x.Rest = rest
		}
		q.all[m.Mat-1] = append(q.all[m.Mat-1], x)
	}
	q.again()
	return q
}

func (q *queue) again() {
	q.free = map[wire.Match]time.Time{}
	for t := range q.all {
		q.now[t] = append([]wire.Match(nil), q.all[t]...)
		for _, m := range q.now[t] {
			if m.Rest > 0 {
				q.free[m] = time.Now().Add(rest * time.Second)
			}
		}
	}
}

func (q *queue) message(t int) wire.Message {
	m := wire.Message{Type: wire.TypeMatches, Sender: 1}
	for p := range 11 {
		x := wire.Match{Tatami: int32(t + 1), Number: 1000}
		if p < len(q.now[t]) {
			x = q.now[t][p]
			x.Rest = 0
			if left := time.Until(q.free[q.now[t][p]]); left > 0 {
				x.Rest = int32(left / time.Second)
			}
		}
		x.Position = int32(p)
		m.Matches = append(m.Matches, x)
	}
	return m
}

// Finish ends the match that is on now, with the winner given or drawn by lot.
func (s *Shiai) Finish(mat int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, t := s.queue, mat-1
	if len(q.now[t]) < 5 { // start over rather than run out
		q.again()
	} else {
		m := q.now[t][1]
		if m.White != 0 && (m.Blue == 0 || rand.IntN(2) == 1) {
			m.Blue = m.White
		}
		m.White, m.Round, m.Rest = 0, 0, 0
		q.now[t] = append([]wire.Match{m}, q.now[t][2:]...)
	}
	for i := range q.now {
		s.toBoards(q.message(i))
	}
}

// Play ends a match now and then until ctx ends.
func (s *Shiai) Play(ctx context.Context, every time.Duration) {
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
			s.Finish(i%demoMats + 1)
		}
	}
}

func (s *Shiai) toBoards(m wire.Message) {
	b := wire.Encode(m)
	for c, app := range s.conns {
		if app == wire.AppInfo {
			_, _ = c.Write(b)
		}
	}
}

func (s *Shiai) board(m wire.Message) {
	switch m.Type {
	case wire.TypeAllReq:
		for t := range demoMats {
			s.toBoards(s.queue.message(t))
		}
	case wire.TypeSettingsReq:
		s.toBoards(wire.Message{Type: wire.TypeSettings, Sender: 1})
	case wire.TypeNameReq:
		if n, ok := s.queue.names[m.Name.Index]; ok {
			s.toBoards(wire.Message{Type: wire.TypeNameInfo, Sender: 1, Name: &n})
		}
	}
}

// Web is the little of JudoShiai's web pages that the info board uses.
func (s *Shiai) Web() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /web", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		category := ""
		if t, _ := strconv.Atoi(r.URL.Query().Get("t")); t > 0 && t <= demoMats {
			category = s.queue.names[s.queue.now[t-1][1].Category].Last
		}
		s.mu.Unlock()
		http.ServeFileFS(w, r, brackets, "brackets/"+category+".png") // as it was before the first match
	})
	m.HandleFunc("POST /json", func(w http.ResponseWriter, _ *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		rows := [][]any{{"index", "country"}}
		for n, c := range s.queue.countries {
			rows = append(rows, []any{n, c})
		}
		_ = json.NewEncoder(w).Encode(rows)
	})
	return m
}
