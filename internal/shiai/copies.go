// SPDX-License-Identifier: GPL-3.0-or-later
// Follows menuacts.c in JudoShiai, see NOTICE.

package shiai

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"
)

const (
	keptBackups = 15 // JudoShiai has room for sixteen names, and always empties the next one
	lastWait    = 3 * time.Second
)

// Times that a test makes shorter.
var (
	tryAgain = 5 * time.Second
	tooSlow  = 15 * time.Second
)

// copies is Tournament Backup: a copy in a folder, often a memory stick, after each result and weight. It is written by one
// goroutine of its own, so that a slow stick never makes a match wait. (deviation D-145)
type copies struct {
	path    string // where the choice is remembered, empty for never (deviation D-143)
	say     func(c *Contest, class int, text string)
	changed func()

	kick chan struct{}
	now  func() time.Time

	mu    sync.Mutex
	kept  keptCopy
	dirty *Contest // has changed since the last copy
	last  []byte   // of dirty, when it has been closed
	state CopyState
	busy  bool
	idle  *sync.Cond
}

type keptCopy struct {
	Dir  string              `json:"dir"`
	On   bool                `json:"on"`
	Made map[string][]string `json:"made"` // whole paths, by competition. Only these are ever removed. (deviation D-143)
}

// CopyState is what the window shows.
type CopyState struct {
	Dir   string `json:"dir"`
	On    bool   `json:"on"`
	Last  int64  `json:"last"` // seconds since 1970, 0 for none since the program started
	File  string `json:"file"`
	Error string `json:"error"` // empty when all is well
}

func newCopies(path string, say func(*Contest, int, string), changed func()) *copies {
	k := &copies{path: path, say: say, changed: changed, kick: make(chan struct{}, 1), now: time.Now}
	k.idle = sync.NewCond(&k.mu)
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &k.kept)
	}
	if k.kept.Made == nil {
		k.kept.Made = map[string][]string{}
	}
	return k
}

// keep remembers the choice. Call with the lock held.
func (k *copies) keep() error {
	if k.path == "" {
		return nil
	}
	b, err := json.Marshal(k.kept)
	if err == nil {
		err = whole(k.path, b)
	}
	return err
}

func (k *copies) view() CopyState {
	k.mu.Lock()
	defer k.mu.Unlock()
	s := k.state
	s.Dir, s.On = k.kept.Dir, k.kept.On
	if !s.On {
		s.Error = ""
	}
	return s
}

// want asks for a copy. It never waits.
func (k *copies) want(c *Contest) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.kept.On {
		return
	}
	k.dirty, k.last = c, nil
	k.poke()
}

func (k *copies) poke() {
	select {
	case k.kick <- struct{}{}:
	default:
	}
}

// closing takes the last copy of a competition that is about to be closed, and gives it a moment to reach the stick.
func (k *copies) closing(c *Contest) {
	k.mu.Lock()
	need := k.dirty != nil && k.dirty.contest == c.contest && k.last == nil
	k.mu.Unlock()
	if need {
		if b, err := c.snapshot(); err == nil {
			k.mu.Lock()
			if k.dirty != nil && k.dirty.contest == c.contest {
				k.last = b
				k.poke()
			}
			k.mu.Unlock()
		}
	}
	over := time.AfterFunc(lastWait, func() { k.mu.Lock(); k.idle.Broadcast(); k.mu.Unlock() })
	defer over.Stop()
	until := time.Now().Add(lastWait)
	k.mu.Lock()
	defer k.mu.Unlock()
	for (k.busy || k.dirty != nil && k.state.Error == "") && time.Now().Before(until) {
		k.idle.Wait()
	}
}

func (k *copies) run(done <-chan struct{}) {
	t := time.NewTicker(tryAgain)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C: // the stick may be back
		case <-k.kick:
		}
		k.once()
	}
}

func (k *copies) once() {
	k.mu.Lock()
	c, b, dir := k.dirty, k.last, k.kept.Dir
	if c == nil || !k.kept.On {
		k.mu.Unlock()
		return
	}
	k.dirty, k.last, k.busy = nil, nil, true
	k.mu.Unlock()

	// A stick that hangs gives no error, it only never answers.
	slow := time.AfterFunc(tooSlow, func() { k.done(c, dir, "", "The folder does not answer") })
	var name string
	var err error
	if b == nil {
		b, err = c.snapshot()
	}
	if err == nil {
		name, err = k.put(c.File, dir, b)
	}
	slow.Stop()
	k.mu.Lock()
	k.busy = false
	if err != nil && k.dirty == nil && k.kept.On && k.kept.Dir == dir { // the ticker tries again
		k.dirty, k.last = c, b
	}
	k.idle.Broadcast()
	k.mu.Unlock()
	k.done(c, dir, name, why(dir, err))
}

// why is what the organiser can do something about.
func why(dir string, err error) string {
	if err == nil {
		return ""
	}
	if i, e := os.Stat(dir); e != nil || !i.IsDir() {
		return "The folder is not there. Is the memory stick in?"
	}
	return "The folder cannot be written to, or it is full"
}

// done tells how it went, in the log only when it is something new. (deviation D-144)
func (k *copies) done(c *Contest, dir, name, wrong string) {
	k.mu.Lock()
	if !k.kept.On || k.kept.Dir != dir { // another folder was chosen meanwhile
		k.mu.Unlock()
		return
	}
	was := k.state.Error
	k.state.Error = wrong
	if wrong == "" {
		k.state.Last, k.state.File = time.Now().Unix(), filepath.Base(name)
	}
	k.mu.Unlock()
	switch {
	case wrong != "" && was == "":
		k.say(c, 2, "Cannot save the backup. "+wrong)
	case wrong == "" && was != "":
		k.say(c, 1, "The backups work again")
	default:
		k.changed()
	}
}

// put writes one copy and takes away the oldest of ours.
func (k *copies) put(file, dir string, b []byte) (string, error) {
	// Never make the folder: without the stick it would be a folder on the computer's own disk.
	if i, err := os.Stat(dir); err != nil || !i.IsDir() {
		return "", errors.Join(err, errors.New("no folder"))
	}
	k.mu.Lock()
	made := slices.Clone(k.kept.Made[file])
	k.mu.Unlock()
	at := k.now()
	path := ""
	for { // JudoShiai may use the same folder: a file that is not ours is left alone
		path = filepath.Join(dir, "shiai_"+at.Format("20060102_150405")+ending)
		if _, err := os.Lstat(path); err != nil || slices.Contains(made, path) {
			break
		}
		at = at.Add(time.Second)
	}
	if err := whole(path, b); err != nil {
		return "", err
	}
	made = append(slices.DeleteFunc(made, func(p string) bool { return p == path }), path)
	for i := 0; len(made)-i > keptBackups; i++ {
		if stampOf.MatchString(filepath.Base(made[i])) { // whatever the file with the names says
			_ = os.Remove(made[i])
		}
	}
	made = made[max(0, len(made)-keptBackups):]
	k.mu.Lock()
	defer k.mu.Unlock()
	k.kept.Made[file] = made
	_ = k.keep() // the copy is there all the same
	return path, nil
}

var stampOf = regexp.MustCompile(`^shiai_\d{8}_\d{6}\.shi$`)

// whole writes a file that is there only when all of it is. (deviation D-145)
func whole(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".shiai-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // gone already when all went well
	_, err = f.Write(b)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// snapshot is the file as it is now.
func (c *Contest) snapshot() ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.store.Copy()
}

// Copies tells how it goes with the backups.
func (h *Host) Copies() CopyState {
	if h.copies == nil {
		return CopyState{}
	}
	return h.copies.view()
}

// SetCopies chooses the folder, and makes one copy at once.
func (h *Host) SetCopies(by Source, dir string, on bool) error {
	k, c := h.copies, h.Contest()
	if k == nil || h.Room > 0 {
		return Problem{"Not in the trial", ""}
	}
	if c == nil {
		return Problem{"No competition is open", ""}
	}
	if on {
		if !filepath.IsAbs(dir) {
			return Problem{"The whole path of the folder is needed", ""}
		}
		dir = filepath.Clean(dir)
		if i, err := os.Stat(dir); err != nil || !i.IsDir() {
			return Problem{"There is no such folder", dir}
		}
		probe, err := os.CreateTemp(dir, ".shiai-*.tmp")
		if err != nil {
			return Problem{"The folder cannot be written to, or it is full", dir}
		}
		probe.Close()
		_ = os.Remove(probe.Name())
	}
	k.mu.Lock()
	was := k.kept
	k.kept.On = on
	if on {
		k.kept.Dir = dir
	}
	k.dirty, k.last, k.state = nil, nil, CopyState{}
	err := k.keep()
	if err != nil {
		k.kept = was
	}
	k.mu.Unlock()
	if err != nil {
		return Problem{"Not saved", err.Error()}
	}
	say := map[bool]string{true: "on", false: "off"}
	if was.On != on || was.Dir != k.view().Dir {
		h.Note(by, Entry{Kind: kindSettings, What: "Tournament Backup", Was: say[was.On], Now: say[on]})
	}
	if on {
		k.want(c)
	}
	h.changed()
	return nil
}
