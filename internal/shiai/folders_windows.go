// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"syscall"
	"unsafe"
)

var (
	kernel    = syscall.NewLazyDLL("kernel32.dll")
	driveType = kernel.NewProc("GetDriveTypeW")
	diskFree  = kernel.NewProc("GetDiskFreeSpaceExW")
	letters   = kernel.NewProc("GetLogicalDrives")
)

func drives() (sticks []Folder) {
	const removable, fixed, network = 2, 3, 4
	has, _, _ := letters.Call()
	rest := []Folder{}
	for i := range 26 {
		if has&(1<<i) == 0 {
			continue
		}
		path := string(rune('A'+i)) + `:\`
		p, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			continue
		}
		switch kind, _, _ := driveType.Call(uintptr(unsafe.Pointer(p))); kind {
		case removable:
			sticks = append(sticks, Folder{Path: path, Name: path, Stick: true})
		case fixed, network:
			rest = append(rest, Folder{Path: path, Name: path})
		}
	}
	return append(sticks, rest...)
}

func free(path string) int64 {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return -1
	}
	var n uint64
	if ok, _, _ := diskFree.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&n)), 0, 0); ok == 0 {
		return -1
	}
	return int64(n) //nolint:gosec // no disk is that large
}
