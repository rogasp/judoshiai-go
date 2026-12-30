// SPDX-License-Identifier: GPL-3.0-or-later

package link

import "syscall"

func throughNetwork(fd uintptr, ip [4]byte) error {
	return syscall.SetsockoptInet4Addr(syscall.Handle(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, ip)
}
