// SPDX-License-Identifier: GPL-3.0-or-later
// Follows src/followCloud.ts in CompDesk's program for the hall
// (https://github.com/rogasp/compdesk-hall), Copyright 2026 Roger Aspelin, GPL-3.0-or-later.

package online

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"judoshiaigo/internal/shiai"
)

const (
	round       = time.Second
	heartbeat   = 15 * time.Second // with nothing new it still says that it lives
	soonAgain   = 5 * time.Second
	laterAgain  = time.Minute
	mostClasses = 50
	mostBytes   = 1_000_000
)

// Chosen is what the organiser has chosen, as CompDesk tells it in every answer.
type Chosen struct {
	Children string `json:"children"`
	ChildAge int32  `json:"childAge"`
	Open     bool   `json:"open"`
	URL      string `json:"url"`
	MayOpen  bool   `json:"mayOpen"` // this computer closed it, and may open it again

	// deviation D-80: how the page looks, live or standard, and whether there is a choice. If there is, the place and the
	// settings are sent too. Empty and false from a CompDesk that does not know of it.
	Look     string `json:"look,omitempty"`
	Standard bool   `json:"standardPages,omitempty"`
}

type listed struct {
	Class  int32  `json:"class"`
	Digest string `json:"digest"`
}

type hall struct {
	Version string `json:"version"`
	Faults  []int  `json:"faults"` // never any from here, but never null
}

type news struct {
	Program string            `json:"program"`
	Hall    hall              `json:"hall"`
	Mats    []shiai.OnlineMat `json:"mats"`
	Classes []listed          `json:"classes"`

	Venue    *string               `json:"venue,omitempty"` // deviation D-80: only when they are asked for
	Settings *[]shiai.GivenSetting `json:"settings,omitempty"`
}

type changed struct {
	Digest  string          `json:"digest"`
	Content json.RawMessage `json:"content"`
}

type letter struct {
	Run  string `json:"run"`
	Call int    `json:"call"`
	news
	Changed []changed `json:"changed"`
}

type answer struct {
	Missing  []int32
	Settings *Chosen
}

var (
	errOther   = errors.New("another program sends the same competition")
	errChosen  = errors.New("something else has been chosen")
	errRefuses = errors.New("not taken")
)

// sender sends one competition. Nothing waits in a queue: only the newest state matters, so each call lists every category
// with a digest, and CompDesk says what it lacks. That is also how the two find each other again after a time without
// internet or a restart. What has to be kept is the competition itself, and that is in its file.
type sender struct {
	cloud, token, program, version string

	run     string
	calls   int
	has     map[int32]string // what CompDesk has, as far as we know. nil: ask it.
	refused map[int32]string // categories it could not read, by digest: not sent again until they change
	last    string
	at      time.Time
	chosen  Chosen
	never   bool // it did not take them, so the results go without them until the program is started again
	more    bool // CompDesk has said since the start, or since it last failed, that it takes the place and the settings
}

func newSender(cloud, token, version string, chosen Chosen) *sender {
	return &sender{cloud: cloud, token: token, program: "JudoShiaiGO", version: version, run: uuid(), refused: map[int32]string{}, chosen: chosen}
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails
	b[6], b[8] = b[6]&15|64, b[8]&63|128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// send makes CompDesk have x. It answers errChosen when the choices are others than those x was made with: then nothing more
// of x is sent.
func (s *sender) send(ctx context.Context, x shiai.Online) error {
	n := news{Program: s.program, Hall: hall{s.version, []int{}}, Mats: x.Mats, Classes: make([]listed, 0, len(x.Classes))}
	is := map[int32]string{}
	for _, c := range x.Classes {
		n.Classes, is[c.Class] = append(n.Classes, listed{c.Class, c.Digest}), c.Digest
	}
	for c, digest := range s.refused {
		if is[c] != digest {
			delete(s.refused, c)
		}
	}
	s.more = s.more && s.has != nil && !s.never
	if s.more {
		n.Venue, n.Settings = &x.Venue, &x.Settings
	}
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	text := string(b)
	if text == s.last && time.Since(s.at) < heartbeat {
		return nil
	}
	// The first call only lists: after a restart CompDesk most likely has nearly all of it.
	for first := s.has == nil; ; first = false {
		batch, size := []shiai.OnlineClass{}, 0
		for _, c := range x.Classes {
			if first || s.has[c.Class] == c.Digest || s.refused[c.Class] == c.Digest {
				continue
			}
			if len(batch) > 0 && (len(batch) == mostClasses || size+len(c.Content) > mostBytes) {
				break
			}
			batch, size = append(batch, c), size+len(c.Content)
		}
		if len(batch) == 0 && !first && text == s.last && time.Since(s.at) < heartbeat {
			return nil
		}
		missing, err := s.post(ctx, n, batch)
		if status := statusOf(err); n.Settings != nil && (status == 400 || status == 413) {
			s.never, s.refused = true, map[int32]string{}
		}
		if err != nil && !errors.Is(err, errChosen) {
			s.last, s.has = "", nil
			return err
		}
		before, sent := s.has, map[int32]bool{}
		for _, c := range batch {
			sent[c.Class] = true
		}
		s.has, s.last, s.at = map[int32]string{}, text, time.Now()
		other, stuck, whole := false, len(batch) > 0, true
		for _, c := range x.Classes {
			if !missing[c.Class] {
				s.has[c.Class] = c.Digest
				stuck = stuck && !sent[c.Class]
				continue
			}
			// It had this very category, and we have not sent another one.
			other = other || before[c.Class] == c.Digest
			if s.refused[c.Class] == c.Digest {
				stuck = stuck && !sent[c.Class]
			} else {
				whole = false
			}
		}
		switch {
		case other:
			return errOther
		case err != nil:
			s.last = ""
			return err
		case whole && s.more && !s.never && n.Settings == nil: // it has just said so, and the page is to be right before it is opened
			return s.send(ctx, x)
		case whole:
			return nil
		case stuck: // not again and again in the same second
			s.last = ""
			return errRefuses
		}
	}
}

// post answers which categories CompDesk lacks. One that it cannot read must not stop the others.
func (s *sender) post(ctx context.Context, n news, batch []shiai.OnlineClass) (map[int32]bool, error) {
	s.calls++
	l, a := letter{Run: s.run, Call: s.calls, news: n, Changed: make([]changed, 0, len(batch))}, answer{}
	for _, c := range batch {
		l.Changed = append(l.Changed, changed{c.Digest, c.Content})
	}
	_, err := call(ctx, s.cloud, "POST", "/device/followed", bearer(s.token), l, &a)
	if status := statusOf(err); (status == 400 || status == 413) && len(batch) > 0 {
		if len(batch) == 1 {
			s.refused[batch[0].Class] = batch[0].Digest
			return s.post(ctx, n, nil)
		}
		half := (len(batch) + 1) / 2
		if missing, err := s.post(ctx, n, batch[:half]); err != nil {
			return missing, err
		}
		return s.post(ctx, n, batch[half:])
	}
	if err != nil {
		return nil, err
	}
	missing := map[int32]bool{}
	for _, c := range a.Missing {
		missing[c] = true
	}
	if a.Settings != nil {
		was := s.chosen
		s.chosen, s.more = *a.Settings, a.Settings.Standard
		if was.Children != s.chosen.Children || was.ChildAge != s.chosen.ChildAge {
			return missing, errChosen
		}
	}
	return missing, nil
}
