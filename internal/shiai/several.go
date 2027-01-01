// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// What the other main programs need, when several of them work in the same competition. (deviation D-152)

// Written tells which version of the file is the open one: another number, another file. 0 when nothing is open.
func (h *Host) Written() int64 {
	if c := h.Contest(); c != nil {
		return c.writes.Load()
	}
	return 0
}

// Snapshot is the file as it is now, with its number and the drawing system. Unlike Tournament Backup it is for every change,
// also draws, moved matches and properties.
func (c *Contest) Snapshot() (b []byte, written int64, draw int, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, err = c.store.Copy()
	return b, c.writes.Load(), c.draw, err
}

// Beside is the path of a file that belongs to a competition.
func (h *Host) Beside(file, ending string) string { return h.beside(file, ending) }

// Warn writes on the log page.
func (h *Host) Warn(text string) { h.say(logWarning, text) }

// Keep writes a copy of a competition to path, if it is one that can be opened.
func Keep(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".copy-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	_, err = f.Write(b)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	s, err := OpenFile(name)
	if err != nil {
		return err
	}
	_, err = s.Load()
	if e := s.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return whole(path, b)
}

// Whole writes a file that is there only when all of it is.
func Whole(path string, b []byte) error { return whole(path, b) }

// Bring puts a copy among the competitions and gives the name it got. It never replaces one. (deviation D-153)
func (h *Host) Bring(file string, b []byte) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	base := strings.TrimSuffix(file, filepath.Ext(file))
	if r := []rune(base); len(r) > 50 { // room for the number
		base = string(r[:50])
	}
	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s (%d)", base, i)
		}
		name, err := h.free(name)
		if p, ok := err.(Problem); ok && p.Text == "already exists!" && i < 100 {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := Keep(filepath.Join(h.dir, name), b); err != nil {
			return "", Problem{"Not saved", err.Error()}
		}
		return name, nil
	}
}
