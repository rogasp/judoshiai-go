// SPDX-License-Identifier: GPL-3.0-or-later
// Follows src/guide.ts and src/listening.ts in CompDesk's program for the hall
// (https://github.com/rogasp/compdesk-hall), Copyright 2026 Roger Aspelin, GPL-3.0-or-later.

package online

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"judoshiaigo/internal/shiai"
)

const mostKept = 30 // competitions

// Show is what the audience may see.
type Show struct {
	Mats    bool `json:"mats"`
	Tree    bool `json:"tree"`
	Results bool `json:"results"`
	Stream  bool `json:"stream"` // the score as it runs. We do not know it, another program may.
}

// pairing ties a competition file to a competition at CompDesk. The token is the key to it.
type pairing struct {
	Cloud   string `json:"cloud"`
	Token   string `json:"token"`
	Event   string `json:"event"`
	File    string `json:"file"`
	Name    string `json:"name"`
	Date    string `json:"date"`
	Chosen  Chosen `json:"chosen"`
	Stopped bool   `json:"stopped,omitempty"` // another program sends it
}

// Keeper sends the competition that is open, and keeps the ties to CompDesk.
type Keeper struct {
	Host    *shiai.Host
	File    string                // where the ties are kept, readable only by the one who runs the program
	Cloud   string                // for new ones
	Saved   func() shiai.Settings // whether it is on, and the limits
	Version string

	wake chan struct{}

	mu      sync.Mutex
	ties    []pairing
	contest *shiai.Contest // the one that was looked at last
	other   bool           // the file is not the competition it was
	sender  *sender        // for the open competition
	now     Progress
	doing   sync.Mutex // one thing at a time
	guide   guide
}

// Progress is how the sending goes.
type Progress struct {
	State   string `json:"state"`   // off, no-competition, not-paired, other, stopped, starting, online, offline, ended, not-following
	Sent    int64  `json:"sent"`    // when CompDesk last had everything, in milliseconds
	All     int    `json:"all"`     // matches
	Done    int    `json:"done"`    // with a result
	Waiting int    `json:"waiting"` // results CompDesk has not got, -1 when it is not known
	Refused int    `json:"refused"` // categories it could not read
}

// NewKeeper reads the ties there are.
func NewKeeper(host *shiai.Host, file, cloud, version string, saved func() shiai.Settings) (*Keeper, error) {
	at, err := Address(cloud)
	if err != nil {
		return nil, err
	}
	k := &Keeper{Host: host, File: file, Cloud: at, Saved: saved, Version: version, wake: make(chan struct{}, 1)}
	b, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(b, &k.ties)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("%s cannot be read, publish the competition again", file) // never what is in it
		k.ties = nil
	}
	return k, nil
}

func (k *Keeper) save() error {
	b, err := json.MarshalIndent(k.ties, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(k.File), 0o700); err != nil {
		return err
	}
	_ = os.Remove(k.File + ".new") // it could be there with other rights
	if err := os.WriteFile(k.File+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(k.File+".new", k.File)
}

// tie is the one of the open competition, or nil.
func (k *Keeper) tie() *pairing {
	if k.contest == nil {
		return nil
	}
	for i := range k.ties {
		if k.ties[i].File == k.contest.File {
			return &k.ties[i]
		}
	}
	return nil
}

func (k *Keeper) put(p pairing) error {
	k.ties = slices.DeleteFunc(k.ties, func(o pairing) bool { return o.File == p.File })
	k.ties = append(k.ties, p)
	k.ties = k.ties[max(0, len(k.ties)-mostKept):]
	k.sender, k.other = nil, false
	k.now = Progress{State: "starting", Waiting: -1}
	return k.save()
}

// look sees which competition is open. The name may be corrected while it is, but a file that comes back with another name or
// date may be another competition: then nothing is sent before someone has said which it is.
func (k *Keeper) look() *pairing {
	c := k.Host.Contest()
	fresh := c != k.contest
	if fresh {
		k.contest, k.sender, k.other = c, nil, false
		k.now = Progress{Waiting: -1}
	}
	p := k.tie()
	if c == nil || p == nil {
		return p
	}
	if name, date := c.Same(); name != p.Name || date != p.Date {
		if fresh || k.other {
			k.other = true
			return p
		}
		p.Name, p.Date = name, date
		if err := k.save(); err != nil {
			log.Printf("not saved: %v", err)
		}
	} else {
		k.other = false
	}
	return p
}

func (k *Keeper) again() {
	select {
	case k.wake <- struct{}{}:
	default:
	}
}

// Run sends until the program stops. Nothing here can hold up the hall: it only looks at the competition.
func (k *Keeper) Run(ctx context.Context) {
	tick := time.NewTicker(round)
	defer tick.Stop()
	wait, for_ := time.Time{}, (*sender)(nil)
	for {
		forced := false
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-k.wake:
			forced = true
		}
		k.mu.Lock()
		changed := k.sender != for_
		k.mu.Unlock()
		if !forced && !changed && time.Now().Before(wait) {
			// Closed, opened and turned off has to be seen at once all the same.
			k.mu.Lock()
			same := k.Host.Contest() == k.contest && k.Saved().Extra.Online
			k.mu.Unlock()
			if same {
				continue
			}
		}
		var again time.Duration
		for_, again = k.round(ctx)
		wait = time.Now().Add(again)
	}
}

func (k *Keeper) state(s string) { k.now.State = s }

func (k *Keeper) round(ctx context.Context) (*sender, time.Duration) {
	saved := k.Saved()
	k.mu.Lock()
	p := k.look()
	stop := ""
	switch {
	case !saved.Extra.Online:
		stop = "off"
	case k.contest == nil:
		stop = "no-competition"
	case p == nil:
		stop = "not-paired"
	case k.other:
		stop = "other"
	case p.Stopped:
		stop = "stopped"
	}
	if stop != "" {
		k.sender = nil
		k.state(stop)
		k.mu.Unlock()
		return nil, 0
	}
	if k.sender == nil {
		k.sender = newSender(p.Cloud, p.Token, k.Version, p.Chosen)
		k.state("starting")
		k.now.Waiting = -1
	}
	s, c, was := k.sender, k.contest, p.Chosen
	if s.chosen != was { // changed here
		s.chosen = was
	}
	k.mu.Unlock()

	x := c.Online(shiai.OnlineRules{Children: was.Children, ChildAge: was.ChildAge, Limits: saved.Limits})
	err := s.send(ctx, x)

	k.mu.Lock()
	defer k.mu.Unlock()
	p = k.tie()
	if k.sender != s || p == nil { // another one was opened or chosen meanwhile
		return k.sender, 0
	}
	if p.Chosen != was {
		s.chosen = p.Chosen // chosen here meanwhile, and that is newer
	} else if s.chosen != was {
		s.chosen.URL = link(s.chosen.URL)
		p.Chosen = s.chosen
		k.keep()
	}
	k.now.All, k.now.Done, k.now.Refused = x.All, x.Done, len(s.refused)
	switch {
	case err == nil:
		k.state("online")
		k.now.Sent, k.now.Waiting = time.Now().UnixMilli(), 0
		k.guide.done = x.Done
		return s, 0
	case errors.Is(err, errChosen):
		return s, 0
	case errors.Is(err, errOther):
		p.Stopped = true
		k.keep()
		k.sender = nil
		k.state("stopped")
		go k.Host.Tell(1, "Another program sends this competition to the web. This one has stopped sending.")
		return nil, 0
	}
	if k.now.Sent > 0 {
		k.now.Waiting = max(x.Done-k.guide.done, 0)
	}
	was2 := k.now.State
	switch statusOf(err) {
	case 401, 403:
		k.state("ended")
	case 409:
		k.state("not-following")
	default:
		k.state("offline")
		return s, soonAgain
	}
	if was2 != k.now.State {
		go k.Host.Tell(1, "The results are no longer sent to the web. Open Results, Show on the web...")
	}
	return s, laterAgain
}

func (k *Keeper) keep() {
	if err := k.save(); err != nil {
		log.Printf("not saved: %v", err)
	}
}
