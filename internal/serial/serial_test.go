// SPDX-License-Identifier: GPL-3.0-or-later

package serial

import "testing"

func TestValid(t *testing.T) {
	for _, n := range []string{"COM1", "com12", "COM256", `\\.\COM10`, "/dev/ttyUSB0", "/dev/ttyS3", "/dev/ttyACM11", "/dev/rfcomm0", "/dev/serial/by-id/usb-Prolific_USB-Serial_Controller-if00-port0"} {
		if !Valid(n) {
			t.Error(n)
		}
	}
	for _, n := range []string{"", "COM", "COM0", "COM1\n", " COM1", "COM1.txt", `C:\COM1`, `\\server\COM1`, "/dev/sda", "/dev/tty", "/dev/mem", "/etc/passwd", "/dev/ttyUSB0/../sda", "/dev/serial/by-id/../../sda", "/dev/serial/by-id/..", "/dev/serial/by-id/.x", "ttyUSB0", "/dev/ttyUSB0\x00", "/dev/serial/by-id/"} {
		if Valid(n) {
			t.Error(n)
		}
	}
}
