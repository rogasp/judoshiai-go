// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !linux && !darwin && !windows

package shiai

func drives() []Folder { return nil }

func free(string) int64 { return -1 }
