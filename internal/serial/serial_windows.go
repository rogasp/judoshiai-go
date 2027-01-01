// SPDX-License-Identifier: GPL-3.0-or-later
// Follows common/serial.c in JudoShiai, see NOTICE.

package serial

import (
	"errors"
	"strings"

	"golang.org/x/sys/windows"
)

type port windows.Handle

func open(name string, baud int) (Port, error) {
	if strings.HasPrefix(name, "/") {
		return nil, ErrMissing
	}
	if !strings.HasPrefix(name, `\\.\`) { // Windows wants this from COM10 on
		name = `\\.\` + name
	}
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, ErrMissing
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	switch {
	case errors.Is(err, windows.ERROR_ACCESS_DENIED), errors.Is(err, windows.ERROR_SHARING_VIOLATION):
		return nil, ErrDenied
	case err != nil:
		return nil, ErrMissing
	}
	var d windows.DCB
	d.DCBlength = 28
	if err = windows.GetCommState(h, &d); err == nil {
		d.BaudRate, d.ByteSize, d.StopBits, d.Parity = uint32(baud), 8, windows.ONESTOPBIT, windows.NOPARITY //nolint:gosec // from our own table
		if err = windows.SetCommState(h, &d); err == nil {
			err = windows.SetCommTimeouts(h, &windows.CommTimeouts{ReadIntervalTimeout: 50, ReadTotalTimeoutConstant: 50, ReadTotalTimeoutMultiplier: 10,
				WriteTotalTimeoutConstant: 50, WriteTotalTimeoutMultiplier: 10})
		}
	}
	if err != nil {
		_ = windows.CloseHandle(h)
		return nil, ErrOther
	}
	return port(h), nil
}

func (p port) Read(b []byte) (int, error) {
	var n uint32
	if err := windows.ReadFile(windows.Handle(p), b, &n, nil); err != nil {
		return 0, err
	}
	if n == 0 { // some drivers say nothing when the cable is out
		var d windows.DCB
		d.DCBlength = 28
		if err := windows.GetCommState(windows.Handle(p), &d); err != nil {
			return 0, err
		}
	}
	return int(n), nil
}

func (p port) Write(c byte) error {
	var n uint32
	return windows.WriteFile(windows.Handle(p), []byte{c}, &n, nil)
}

func (p port) Close() { _ = windows.CloseHandle(windows.Handle(p)) }
