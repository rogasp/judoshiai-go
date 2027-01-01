// SPDX-License-Identifier: GPL-3.0-or-later

package serial

import (
	"errors"
	"fmt"
	"testing"

	"golang.org/x/sys/unix"
)

// The other end of a made-up cable.
func TestPort(t *testing.T) {
	m, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skip(err)
	}
	if err := unix.IoctlSetPointerInt(m, unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(m, unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	p, err := open(fmt.Sprintf("/dev/pts/%d", n), 9600)
	if err != nil {
		t.Fatal(err)
	}
	set, _ := unix.IoctlGetTermios(m, unix.TCGETS)
	if set.Cflag != unix.B9600|unix.CRTSCTS|unix.CS8|unix.CLOCAL|unix.CREAD || set.Lflag != 0 || set.Iflag != unix.IGNPAR || set.Oflag != 0 { // as JudoWeight set it
		t.Errorf("%+v", set)
	}
	b := make([]byte, 31)
	if n, err := p.Read(b); n != 0 || err != nil {
		t.Error("nothing is not a fault", n, err)
	}
	_, _ = unix.Write(m, []byte("65.35\r"))
	if n, err := p.Read(b); string(b[:n]) != "65.35\r" || err != nil {
		t.Error(n, err)
	}
	if err := p.Write(5); err != nil {
		t.Error(err)
	}
	if n, _ := unix.Read(m, b); n != 1 || b[0] != 5 {
		t.Error("asked")
	}
	_ = unix.Close(m)
	for range 3 {
		if _, err = p.Read(b); err != nil {
			break
		}
	}
	if err == nil {
		t.Error("the cable is out")
	}
	p.Close()
}

func TestOpenSaysWhy(t *testing.T) {
	for name, want := range map[string]error{"/dev/ttyUSB99": ErrMissing, "COM1": ErrMissing, "/dev/null": ErrOther, "/etc/hostname": ErrMissing} {
		if _, err := open(name, 9600); !errors.Is(err, want) {
			t.Error(name, err)
		}
	}
	if _, err := Open("/dev/null", 9600); !errors.Is(err, ErrMissing) {
		t.Error("never opened", err)
	}
}
