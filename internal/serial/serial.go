// SPDX-License-Identifier: GPL-3.0-or-later
// Follows common/serial.c in JudoShiai, see NOTICE.

// Package serial opens a serial port as JudoWeight does: 8 bits, no parity, one stop bit.
package serial

import (
	"errors"
	"regexp"
)

// What can be wrong, as far as the one at the scale can do something about it.
var (
	ErrMissing = errors.New("missing") // no such port: the cable is not in
	ErrDenied  = errors.New("denied")  // not allowed, or another program has it
	ErrOther   = errors.New("other")   // it is there, but it is no serial port
)

// Port is an open serial port. Read waits at most a fifth of a second and gives 0 when nothing came.
type Port interface {
	Read(b []byte) (int, error)
	Write(c byte) error
	Close()
}

// deviation D-112
var names = regexp.MustCompile(`^((\\\\\.\\)?[Cc][Oo][Mm][1-9][0-9]{0,2}|/dev/(tty(S|USB|ACM|AMA|XRUSB|O|mxc|THS)[0-9]{1,3}|rfcomm[0-9]{1,3}|serial/by-(id|path)/[A-Za-z0-9_:+,@-][A-Za-z0-9_.:+,@-]{0,200}))$`)

// Valid tells whether a name can be that of a serial port. It comes from a web page, and must never
// open any other file.
func Valid(name string) bool { return names.MatchString(name) }

// Open opens a port.
func Open(name string, baud int) (Port, error) {
	if !Valid(name) {
		return nil, ErrMissing
	}
	return open(name, baud)
}
