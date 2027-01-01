// SPDX-License-Identifier: GPL-3.0-or-later

package pages

import (
	"bytes"
	"compress/gzip"
	"container/list"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"path"
	"runtime"
	"runtime/debug"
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
	perSheet  = 55_000           // about what a sheet takes before it is drawn
	share     = 4                // one competition takes no more than this part of the room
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
	bad   error           // they could not be made, and are not tried again before something has changed
	has   string          // the version
	sets  map[string]*set // by language
	old   map[string]*set // of the version before: a page that has not changed is not packed again. Never given out.
	langs []string        // those there are pages in, the first one first
	each  int64           // the size of the last set
	size  int64           // what the store has counted

	latest time.Time // when someone last wanted it. Guarded by the store.
}

// set is all the pages in a language.
type set struct {
	files map[string]file
	size  int64
}

// file is a page, packed with gzip, or a picture that is not drawn yet.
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
	writes   chan struct{} // competitions made at the same time: each takes memory while it is made

	mu    sync.Mutex
	known map[address]*competition
	used  int64
}

func newStore(c *cloud, most int64) *store {
	return &store{cloud: c, most: most / 2, now: time.Now, known: map[address]*competition{}, writes: make(chan struct{}, 2),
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
	case c.given == nil: // forgotten to make room, and CompDesk does not answer
		return file{}, "", errNoContact
	case c.bad != nil:
		return file{}, "", c.bad
	}
	lang = s.language(c, lang)
	if c.sets[lang] == nil {
		if c.bad = s.write(c, lang); c.bad != nil {
			log.Print(c.bad)
			return file{}, "", c.bad
		}
	}
	f, ok := c.sets[lang].files[name]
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
			c = &competition{held: make(chan struct{}, 1), sets: map[string]*set{}}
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
	sets, langs := c.sets, c.langs
	s.drop(c)
	if c.gone = err != nil; c.gone {
		return
	}
	if c.moved = a.Moved; c.moved == "" {
		c.given, c.has, c.old, c.langs = &a.Given, a.Version, sets, langs
		s.count(c)
	}
}

// drop forgets the pages of a competition that is held.
func (s *store) drop(c *competition) {
	c.given, c.bad, c.has, c.moved, c.sets, c.old, c.langs = nil, nil, "", "", map[string]*set{}, nil, nil
	s.count(c)
}

// count keeps what all take together.
func (s *store) count(c *competition) {
	n := int64(0)
	for _, sets := range []map[string]*set{c.sets, c.old} {
		for _, x := range sets {
			n += x.size
		}
	}
	s.mu.Lock()
	s.used += n - c.size
	s.mu.Unlock()
	c.size = n
}

// language is the one to write in. A large competition is not there in every language at once: when it has taken its part of the
// room, those who ask for one more get English or the first one.
func (s *store) language(c *competition, lang string) string {
	switch {
	case slices.Contains(c.langs, lang):
	case len(c.langs) == 0 || int64(len(c.langs)+1)*c.each <= s.most/share:
		c.langs = append(c.langs, lang)
	case slices.Contains(c.langs, "en"):
		return "en"
	default:
		return c.langs[0]
	}
	return lang
}

// write makes all the pages in a language.
func (s *store) write(c *competition, lang string) (err error) {
	defer calm(&err)
	s.writes <- struct{}{}
	defer func() { <-s.writes }()
	start, x, old := time.Now(), &set{files: map[string]file{}}, c.old[lang]
	made, err := c.given.Pages(lang)
	if err != nil {
		return err
	}
	for _, f := range made {
		g := file{sum: f.Sum}
		if path.Ext(f.Name) == ".png" {
			g.make = f.Make
			x.size += perSheet
		} else if old != nil && old.files[f.Name].sum == f.Sum {
			g.text = old.files[f.Name].text
		} else if g.text, err = packed(f.Make); err != nil {
			return err
		}
		x.size += int64(len(g.text)) + perPage
		x.files[f.Name] = g
	}
	c.sets[lang], c.each = x, x.size
	delete(c.old, lang)
	s.count(c)
	c.wait = min(max(5*time.Since(start), lookAgain), stillGood/2) // a large one is not made anew every second
	s.tidy(c)
	return nil
}

func packed(make func() ([]byte, error)) ([]byte, error) {
	b, err := make()
	if err != nil {
		return nil, err
	}
	var w bytes.Buffer
	z, err := gzip.NewWriterLevel(&w, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err = z.Write(b); err == nil {
		err = z.Close()
	}
	return bytes.Clone(w.Bytes()), err
}

// calm makes an error of a fault in the code, so that it stays with the competition that has it.
func calm(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("could not be made: %v\n%s", r, debug.Stack())
	}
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
	b, err := func() (b []byte, err error) {
		defer calm(&err)
		return f.make()
	}()
	if err != nil {
		log.Print(err)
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
