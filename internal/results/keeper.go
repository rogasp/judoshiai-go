// SPDX-License-Identifier: GPL-3.0-or-later
// Follows write-results.c in JudoShiai, see NOTICE.

package results

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"judoshiaigo/internal/shiai"
)

const pause = time.Second // so that many changes at once are written once

// Keeper writes the web pages, and writes them again while the competition goes on.
type Keeper struct {
	Host  *shiai.Host
	Dir   string                // where each competition gets a folder
	Saved func() shiai.Settings // the limits and the extra functions
	Room  func() int64          // how many bytes there may be, nil for no limit

	mu     sync.Mutex
	latest *made
}

// made is what was asked for last.
type made struct {
	folder
	contest *shiai.Contest
	site    shiai.Site
	look    shiai.Look
	failed  bool
}

// State is what the page shows.
type State struct {
	Dir   string `json:"dir"`   // where the files come unless another folder is chosen
	Made  string `json:"made"`  // where they are, empty when none have been written since the competition was opened
	Auto  bool   `json:"auto"`  // they are written again when something changes
	Files int    `json:"files"` // how many were written now
	Old   bool   `json:"old"`   // the folder has pages from before the competition was opened, that new limits do not reach
}

// Default is where the files of a competition come: a folder of its own beside the competitions (deviation D-72).
func (k *Keeper) Default(c *shiai.Contest) string {
	name := shiai.FileName(c.File)
	if name == "" {
		name = "results"
	}
	return filepath.Join(k.Dir, name)
}

// State of the competition that is open.
func (k *Keeper) State() (s State) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.state()
}

func (k *Keeper) state() (s State) {
	c := k.Host.Contest()
	if c == nil {
		return s
	}
	s.Dir = k.Default(c)
	if m := k.latest; m != nil && m.contest == c {
		s.Made, s.Auto = m.dir, m.site.Auto
	} else if _, err := os.Stat(filepath.Join(s.Dir, listFile)); err == nil {
		s.Old = true
	}
	return s
}

// Make writes all the files. dir is for who sits at the computer itself, empty for Default.
func (k *Keeper) Make(x shiai.Site, l shiai.Look, dir string) (State, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	c := k.Host.Contest()
	if c == nil {
		return State{}, shiai.Problem{Text: "No competition is open"}
	}
	if err := shiai.CheckLinks(x.Links); err != nil {
		return State{}, err
	}
	if dir = strings.TrimSpace(dir); dir == "" {
		dir = k.Default(c)
	} else if dir = filepath.Clean(dir); !filepath.IsAbs(dir) || filepath.Dir(dir) == dir {
		return State{}, shiai.Problem{Text: "The folder has to be written in full", About: dir}
	}
	m := &made{folder: folder{dir, map[string][sha256.Size]byte{}}, contest: c, site: x, look: l}
	n, err := k.write(m, true)
	if err != nil {
		if k.latest != nil && k.latest.dir == dir { // it is not known what is there
			k.latest = nil
		}
		return State{}, err
	}
	k.latest = m
	s := k.state()
	s.Files = n
	return s, nil
}

func (k *Keeper) write(m *made, all bool) (int, error) {
	s := k.Saved()
	m.site.Limits, m.site.New = s.Limits, s.Extra.Site
	files, err := m.contest.Site(m.site, m.look)
	if err != nil {
		return 0, err
	}
	room := int64(0)
	if k.Room != nil {
		room = max(k.Room(), 1)
	}
	n, err := m.write(files, all, room)
	if p := (shiai.Problem{}); err != nil && !errors.As(err, &p) {
		err = shiai.Problem{Text: "Not saved", About: err.Error()}
	}
	return n, err
}

// Again writes what has changed, when there are files. For new limits, which have to count at once.
func (k *Keeper) Again() (State, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	m := k.latest
	if m == nil || k.Host.Contest() != m.contest {
		return k.state(), nil
	}
	n, err := k.write(m, false)
	s := k.state()
	s.Files = n
	return s, err
}

// Run writes the files again a moment after each change, while that is asked for. (deviation D-75)
func (k *Keeper) Run(ctx context.Context) {
	changed, stop := k.Host.Watch()
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-changed:
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pause):
		}
		select {
		case <-changed:
		default:
		}
		k.follow()
	}
}

func (k *Keeper) follow() {
	k.mu.Lock()
	m, tell := k.latest, ""
	switch {
	case m == nil:
	case k.Host.Contest() != m.contest: // another competition never comes in the same folder
		k.latest = nil
	case m.site.Auto:
		_, err := k.write(m, false)
		if err != nil && !m.failed { // once, not after every match
			tell = err.Error()
		}
		m.failed = err != nil
	}
	k.mu.Unlock()
	if tell != "" {
		k.Host.Tell(1, "The web pages could not be written|"+tell)
	}
}

// File is one of the files, for looking at them from here.
func (k *Keeper) File(name string) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	m := k.latest
	if m == nil || k.Host.Contest() != m.contest {
		return nil, shiai.Problem{Text: "No web pages have been written"}
	}
	return m.read(name)
}
