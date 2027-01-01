// SPDX-License-Identifier: GPL-3.0-or-later

package pages

import (
	"container/list"
	"context"
	"crypto/sha256"
	"errors"
	"log"
	"path"
	"runtime"
	"slices"
	"sync"
	"time"

	"judoshiaigo/internal/shiai"
)

const (
	lookAgain = time.Second // how old what we know may be, so that a closed page is gone at once
	justNow   = 100 * time.Millisecond
	stillGood = 10 * time.Second // without CompDesk nothing older is shown: a name may have been hidden since
	mostKnown = 2000             // addresses, also those that do not exist
	perPage   = 300              // what a page takes besides its text
	perSheet  = 40_000           // about what a sheet takes before it is drawn
)

type address struct{ slug, key string }

// competition is what is known at one address.
type competition struct {
	held  chan struct{} // by one at a time, and nobody waits for it longer than their own request lasts
	asked time.Time     // when CompDesk was last asked
	good  time.Time     // when it last answered
	wait  time.Duration // before it is asked again
	gone  bool
	moved string
	given *shiai.Given
	has   string                     // the version
	files map[string]map[string]file // by language and name
	size  int64

	latest time.Time // when someone last wanted it. Guarded by the store.
}

// file is a page with its text, or a picture that is not drawn yet.
type file struct {
	sum  [sha256.Size]byte
	text []byte
	make func() ([]byte, error)
}

type store struct {
	cloud    *cloud
	most     int64 // bytes, half for pages and half for pictures
	now      func() time.Time
	pictures pictures

	mu    sync.Mutex
	known map[address]*competition
	used  int64
}

func newStore(c *cloud, most int64) *store {
	return &store{cloud: c, most: most / 2, now: time.Now, known: map[address]*competition{},
		pictures: pictures{most: most / 2, drawn: map[[sha256.Size]byte]*list.Element{}, room: make(chan struct{}, runtime.GOMAXPROCS(0))}}
}

var errNoContact = errors.New("CompDesk has not answered for a while")

// find gives the file, or where the visitor is to go instead.
func (s *store) find(ctx context.Context, at address, lang, name string) (f file, moved string, err error) {
	c, err := s.hold(ctx, at)
	if err != nil {
		return file{}, "", err
	}
	defer func() { <-c.held }()
	if s.now().Sub(c.asked) >= max(c.wait, lookAgain) {
		s.look(at, c)
	}
	if c.moved != "" && s.now().Sub(c.asked) > justNow { // while the organiser changes it nobody is to be sent back and forth
		s.look(at, c)
	}
	switch {
	case s.now().Sub(c.good) > stillGood:
		s.drop(c)
		return file{}, "", errNoContact
	case c.gone:
		return file{}, "", errGone
	case c.moved != "":
		return file{}, c.moved, nil
	}
	if c.files[lang] == nil {
		if err := s.write(c, lang); err != nil {
			return file{}, "", err
		}
	}
	f, ok := c.files[lang][name]
	if !ok {
		return file{}, "", errGone
	}
	return f, "", nil
}

func (s *store) hold(ctx context.Context, at address) (*competition, error) {
	for {
		s.mu.Lock()
		c := s.known[at]
		if c == nil {
			s.forget()
			c = &competition{held: make(chan struct{}, 1), files: map[string]map[string]file{}}
			s.known[at] = c
		}
		c.latest = s.now()
		s.mu.Unlock()
		select {
		case c.held <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		s.mu.Lock()
		still := s.known[at] == c
		s.mu.Unlock()
		if still {
			return c, nil
		}
		<-c.held
	}
}

// look asks CompDesk. It goes on when the one who wanted it has gone: the next one needs the answer too.
func (s *store) look(at address, c *competition) {
	ctx, stop := context.WithTimeout(context.Background(), askFor)
	defer stop()
	a, err := s.cloud.ask(ctx, at.slug, at.key, c.has)
	c.asked, c.wait = s.now(), lookAgain
	if err != nil && !errors.Is(err, errGone) {
		log.Print(err)
		return
	}
	c.good = c.asked
	if err == nil && a.Same {
		return
	}
	s.drop(c)
	if c.gone = err != nil; c.gone {
		return
	}
	if c.moved = a.Moved; c.moved == "" {
		c.given, c.has = &a.Given, a.Version
	}
}

// drop forgets the pages of a competition that is held.
func (s *store) drop(c *competition) {
	s.mu.Lock()
	s.used -= c.size
	s.mu.Unlock()
	c.given, c.has, c.moved, c.size, c.files = nil, "", "", 0, map[string]map[string]file{}
}

// write makes all the pages in a language.
func (s *store) write(c *competition, lang string) error {
	start, all, size := time.Now(), map[string]file{}, int64(0)
	made, err := c.given.Pages(lang)
	if err != nil {
		return err
	}
	for _, f := range made {
		g := file{sum: f.Sum}
		if path.Ext(f.Name) == ".png" {
			g.make = f.Make
			size += perSheet
		} else if g.text, err = f.Make(); err != nil {
			return err
		}
		size += int64(len(g.text)) + perPage
		all[f.Name] = g
	}
	c.files[lang] = all
	c.size += size
	c.wait = min(max(5*time.Since(start), lookAgain), stillGood/2) // a large one is not made anew every second
	s.mu.Lock()
	s.used += size
	s.mu.Unlock()
	s.tidy(c)
	return nil
}

// tidy forgets what was wanted longest ago, until there is room.
func (s *store) tidy(held *competition) {
	s.mu.Lock()
	all := []*competition{}
	if s.used > s.most {
		for _, c := range s.known {
			if c != held {
				all = append(all, c)
			}
		}
		slices.SortFunc(all, func(a, b *competition) int { return a.latest.Compare(b.latest) })
	}
	s.mu.Unlock()
	for _, c := range all {
		s.mu.Lock()
		enough := s.used <= s.most
		s.mu.Unlock()
		if enough {
			return
		}
		select {
		case c.held <- struct{}{}:
			s.drop(c)
			c.asked = time.Time{} // it has to be asked for again
			<-c.held
		default: // someone is using it
		}
	}
}

// forget makes room for one more address. The store is locked.
func (s *store) forget() {
	if len(s.known) < mostKnown {
		return
	}
	all := make([]address, 0, len(s.known))
	for at := range s.known {
		all = append(all, at)
	}
	slices.SortFunc(all, func(a, b address) int { return s.known[a].latest.Compare(s.known[b].latest) })
	for _, at := range all[:mostKnown/4] {
		c := s.known[at]
		select {
		case c.held <- struct{}{}:
			s.used -= c.size
			delete(s.known, at)
			<-c.held
		default:
		}
	}
}

// pictures are the drawn sheets. They go by what is on them, so one that has not changed is not drawn again.
type pictures struct {
	most int64
	room chan struct{} // to draw

	mu    sync.Mutex
	drawn map[[sha256.Size]byte]*list.Element
	order list.List // of picture, the latest first
	used  int64
}

type picture struct {
	sum   [sha256.Size]byte
	bytes []byte
}

func (p *pictures) get(sum [sha256.Size]byte) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e := p.drawn[sum]; e != nil {
		p.order.MoveToFront(e)
		return e.Value.(picture).bytes
	}
	return nil
}

func (p *pictures) draw(ctx context.Context, f file) ([]byte, error) {
	if b := p.get(f.sum); b != nil {
		return b, nil
	}
	select {
	case p.room <- struct{}{}:
		defer func() { <-p.room }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if b := p.get(f.sum); b != nil { // drawn while we waited
		return b, nil
	}
	b, err := f.make()
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.drawn[f.sum] == nil {
		p.drawn[f.sum] = p.order.PushFront(picture{f.sum, b})
		p.used += int64(len(b))
	}
	for p.used > p.most && p.order.Len() > 1 {
		old := p.order.Remove(p.order.Back()).(picture)
		delete(p.drawn, old.sum)
		p.used -= int64(len(old.bytes))
	}
	return b, nil
}
