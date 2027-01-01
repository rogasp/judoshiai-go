// SPDX-License-Identifier: GPL-3.0-or-later
// Follows common/serial.c in JudoShiai, see NOTICE.

package serial

import (
	"errors"
	"io"
	"strings"

	"golang.org/x/sys/unix"
)

type port struct {
	fd  int
	old unix.Termios
}

var speeds = map[int]uint32{1200: unix.B1200, 9600: unix.B9600, 19200: unix.B19200, 38400: unix.B38400, 115200: unix.B115200}

func open(name string, baud int) (Port, error) {
	if !strings.HasPrefix(name, "/dev/") {
		return nil, ErrMissing
	}
	// Without waiting here for a scale that is turned off.
	fd, err := unix.Open(name, unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	switch {
	case errors.Is(err, unix.EACCES), errors.Is(err, unix.EPERM), errors.Is(err, unix.EBUSY):
		return nil, ErrDenied
	case err != nil:
		return nil, ErrMissing
	}
	old, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err == nil {
		err = unix.SetNonblock(fd, false)
	}
	if err != nil { // not a serial port
		_ = unix.Close(fd)
		return nil, ErrOther
	}
	speed := speeds[baud]
	t := unix.Termios{Cflag: speed | unix.CRTSCTS | unix.CS8 | unix.CLOCAL | unix.CREAD, Iflag: unix.IGNPAR, Ispeed: speed, Ospeed: speed}
	t.Cc[unix.VTIME] = 2 // tenths of a second
	_ = unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
	if err := unix.IoctlSetTermios(fd, unix.TCSETS, &t); err != nil {
		_ = unix.Close(fd)
		return nil, ErrOther
	}
	return &port{fd, *old}, nil
}

func (p *port) Read(b []byte) (int, error) {
	n, err := unix.Read(p.fd, b)
	if errors.Is(err, unix.EINTR) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if n == 0 { // nothing came, or the cable is out: the kernel says the same for both
		at := []unix.PollFd{{Fd: int32(p.fd), Events: unix.POLLIN}} //nolint:gosec // a small number
		if _, err := unix.Poll(at, 0); err == nil && at[0].Revents&(unix.POLLHUP|unix.POLLERR|unix.POLLNVAL) != 0 {
			return 0, io.EOF
		}
	}
	return n, nil
}

// Write gives up when there is no room: a scale that does not listen must not stop the reading.
func (p *port) Write(c byte) error {
	at := []unix.PollFd{{Fd: int32(p.fd), Events: unix.POLLOUT}} //nolint:gosec // a small number
	if n, err := unix.Poll(at, 0); err != nil || n == 0 {
		return nil //nolint:nilerr // the next read tells if it is gone
	}
	_, err := unix.Write(p.fd, []byte{c})
	return err
}

func (p *port) Close() {
	_ = unix.IoctlSetInt(p.fd, unix.TCFLSH, unix.TCIOFLUSH) // or it may wait half a minute for the scale to listen
	_ = unix.IoctlSetTermios(p.fd, unix.TCSETS, &p.old)
	_ = unix.Close(p.fd)
}
