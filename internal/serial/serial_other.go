//go:build !linux && !windows

// SPDX-License-Identifier: GPL-3.0-or-later
// Follows common/serial.c in JudoShiai, see NOTICE.

package serial

func open(string, int) (Port, error) { return nil, ErrOther }
