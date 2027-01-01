// SPDX-License-Identifier: GPL-3.0-or-later
// Follows write-results.c in JudoShiai, see NOTICE.

// Package results keeps the web pages with the results in a folder.
package results

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"sync"

	"judoshiaigo/internal/shiai"
)

// The files that are the same for every competition, from JudoShiai.
//
//go:embed static
var static embed.FS

const (
	listFile = "judoshiaigo.json" // what we have written, so that nothing else is ever taken away
	unready  = ".new-"            // before the name of a file that is not whole yet
)

var ownName = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]*$`)

var fixed = sync.OnceValue(func() (list []shiai.SiteFile) {
	all, err := static.ReadDir("static")
	if err != nil {
		panic(err)
	}
	for _, f := range all {
		b, err := static.ReadFile("static/" + f.Name())
		if err != nil {
			panic(err)
		}
		list = append(list, shiai.SiteFile{Name: f.Name(), Sum: sha256.Sum256(b), Make: func() ([]byte, error) { return b, nil }})
	}
	return list
})

// folder is where the pages of one competition are. has is what is known to be there.
type folder struct {
	dir string
	has map[string][sha256.Size]byte
}

type written struct {
	About string   `json:"about"`
	Files []string `json:"files"`
}

func (f *folder) list(root *os.Root) (names []string, found bool, err error) {
	b, err := root.ReadFile(listFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var w written
	if err := json.Unmarshal(b, &w); err != nil {
		return nil, false, err
	}
	return slices.DeleteFunc(w.Files, func(n string) bool { return !ownName.MatchString(n) || n == listFile }), true, nil
}

func save(root *os.Root, names []string) error {
	slices.Sort(names)
	b, err := json.MarshalIndent(written{"JudoShiaiGO wrote these files. Those it no longer writes are removed.", slices.Compact(names)}, "", " ")
	if err != nil {
		return err
	}
	return put(root, listFile, b)
}

// put replaces a file whole: who reads it at the same time gets the old one or the new one.
func put(root *os.Root, name string, b []byte) error {
	if err := root.WriteFile(unready+name, b, 0o644); err != nil {
		return err
	}
	if err := root.Rename(unready+name, name); err != nil {
		_ = root.Remove(unready + name)
		return err
	}
	return nil
}

// write writes the files, only those that have changed unless all is set. What it wrote before and is no longer among the
// files is removed first (deviation D-71). room is how many bytes there may be, 0 for no limit.
func (f *folder) write(files []shiai.SiteFile, all bool, room int64) (int, error) {
	files = append(slices.Clone(files), fixed()...)
	if err := os.MkdirAll(f.dir, 0o755); err != nil {
		return 0, err
	}
	root, err := os.OpenRoot(f.dir)
	if err != nil {
		return 0, err
	}
	defer root.Close()
	before, ours, err := f.list(root)
	if err != nil {
		return 0, err
	}
	names := map[string]bool{}
	for _, one := range files {
		if !ownName.MatchString(one.Name) || names[one.Name] {
			return 0, errors.New("not a name for a file: " + one.Name)
		}
		names[one.Name] = true
	}
	if !ours { // someone else's page is not written over
		for n := range names {
			if _, err := root.Lstat(n); err == nil {
				return 0, shiai.Problem{Text: "There are other files in the folder. Choose another one.", About: n}
			}
		}
	}
	now := make([]string, 0, len(names))
	for n := range names {
		now = append(now, n)
	}
	if !ours || !slices.Equal(sorted(before), sorted(now)) {
		if err := save(root, append(slices.Clone(now), before...)); err != nil {
			return 0, err
		}
	}
	for _, n := range before {
		if !names[n] {
			if err := root.Remove(n); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return 0, err
			}
			delete(f.has, n)
		}
	}
	n := 0
	for _, one := range files {
		if sum, is := f.has[one.Name]; is && sum == one.Sum && !all {
			continue
		}
		b, err := one.Make()
		if err != nil {
			return n, err
		}
		if room > 0 {
			if room -= int64(len(b)); room <= 0 {
				return n, shiai.Problem{Text: "Not saved", About: "the trial is full"}
			}
		}
		if err := put(root, one.Name, b); err != nil {
			delete(f.has, one.Name)
			return n, err
		}
		f.has[one.Name] = one.Sum
		n++
	}
	if len(before) == 0 || !slices.Equal(sorted(before), sorted(now)) {
		return n, save(root, now)
	}
	return n, nil
}

func sorted(s []string) []string { return slices.Sorted(slices.Values(s)) }

// read gives one of the files.
func (f *folder) read(name string) ([]byte, error) {
	if _, is := f.has[name]; !is {
		return nil, fs.ErrNotExist
	}
	root, err := os.OpenRoot(f.dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

// Common are the files that every page needs, without those of the page for the coaches.
func Common() (list []shiai.SiteFile) {
	for _, f := range fixed() {
		if f.Name != "coach.html" && f.Name != "jquery.tablesorter.js" {
			list = append(list, f)
		}
	}
	return list
}
