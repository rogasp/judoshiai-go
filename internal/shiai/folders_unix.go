// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux || darwin

package shiai

import (
	"os/user"
	"syscall"
)

func drives() []Folder {
	name := ""
	if u, err := user.Current(); err == nil {
		name = u.Username
	}
	return mounted("/run/media/"+name, "/media/"+name, "/Volumes")
}

func free(path string) int64 {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil {
		return -1
	}
	return int64(s.Bavail) * int64(s.Bsize) //nolint:gosec,unconvert // the types differ between systems
}
