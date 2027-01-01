// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

// deviation D-148, all of this file

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Folder is a place on this computer to choose.
type Folder struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Stick bool   `json:"stick"`
	Free  int64  `json:"free"` // bytes, -1 when not known
}

const mostFolders = 500

// Places are where to start looking: memory sticks first.
func Places() (list []Folder) {
	add := func(path, name string, stick bool) {
		if i, err := os.Stat(path); err == nil && i.IsDir() && !slices.ContainsFunc(list, func(f Folder) bool { return f.Path == path }) {
			list = append(list, Folder{path, name, stick, free(path)})
		}
	}
	for _, d := range drives() {
		add(d.Path, d.Name, d.Stick)
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, n := range []string{"Documents", "Desktop"} {
			add(filepath.Join(home, n), n, false)
		}
		add(home, filepath.Base(home), false)
	}
	return list
}

// Folders are those in a folder, and the one above it, empty at the top.
func Folders(path string) (up string, list []Folder, err error) {
	if !filepath.IsAbs(path) {
		return "", nil, Problem{"The whole path of the folder is needed", ""}
	}
	path = filepath.Clean(path)
	all, err := os.ReadDir(path)
	if err != nil {
		return "", nil, Problem{"There is no such folder", path}
	}
	if up = filepath.Dir(path); up == path {
		up = ""
	}
	for _, f := range all {
		if f.IsDir() && !strings.HasPrefix(f.Name(), ".") && !strings.HasPrefix(f.Name(), "$") && len(list) < mostFolders {
			list = append(list, Folder{Path: filepath.Join(path, f.Name()), Name: f.Name(), Free: -1})
		}
	}
	return up, list, nil
}

// mounted are the folders in some folders, one for each stick.
func mounted(in ...string) (list []Folder) {
	for _, d := range in {
		all, _ := os.ReadDir(d)
		for _, f := range all {
			if f.IsDir() {
				list = append(list, Folder{Path: filepath.Join(d, f.Name()), Name: f.Name(), Stick: runtime.GOOS != "darwin" || f.Name() != "Macintosh HD"})
			}
		}
	}
	return list
}
