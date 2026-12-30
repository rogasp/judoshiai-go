// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, Copyright 2006-2023 Hannu Jokinen.

package link

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"runtime"
	"strings"
	"time"
)

var group = &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: 1900}

// Discover looks for JudoShiai on the local network and shows JudoShiai that we are here.
func Discover(ctx context.Context, known func() bool, found func(ip string)) error {
	out, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return err
	}
	in, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		in = nil // another program may hold the port: we can still ask
	}
	go func() {
		<-ctx.Done()
		out.Close()
		if in != nil {
			in.Close()
		}
	}()
	listen := func(c *net.UDPConn) {
		buf := make([]byte, 2048)
		for {
			n, from, err := c.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if fromJudoShiai(string(buf[:n])) {
				found(from.IP.String())
			}
		}
	}
	go listen(out)
	if in != nil {
		go listen(in)
	}
	uid := rand.Uint32()
	search := []byte("M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nMAN: \"ssdp:discover\"\r\n" +
		"ST:urn:judoshiai:service:all:4.4.2\r\nMX:3\r\n\r\n")
	notify := hello("JudoWeight/4.4.2", uid)
	go func() {
		for i := 0; ; i++ {
			if !known() || i%2 == 0 {
				toAll(out, search)
			}
			if i%2 == 0 {
				toAll(out, notify)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}()
	return nil
}

func hello(program string, uid uint32) []byte {
	system := "Linux"
	if runtime.GOOS == "windows" {
		system = "Windows"
	}
	return []byte(fmt.Sprintf("NOTIFY * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nCACHE-CONTROL: max-age=1800\r\n"+
		"NT:urn:judoshiai:service:all:4.4.2\r\nNTS: ssdp-alive\r\nSERVER:%s/1 UPnP/1.0 %s\r\n"+
		"USN: uuid:%08x-cafe-babe-7374-000000000000\r\n\r\n", system, program, uid))
}

// Announce tells the network every four seconds which other programs we stand in for, all at once.
func Announce(ctx context.Context, programs func() []string) {
	out, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return
	}
	uid := rand.Uint32()
	go func() {
		defer out.Close()
		for {
			for _, p := range programs() {
				toAll(out, hello(p, uid))
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(4 * time.Second):
			}
		}
	}()
}

// toAll sends on every network the computer is on. By itself it would only use the one with the way out,
// and the competition is often on the other.
func toAll(c *net.UDPConn, b []byte) {
	raw, err := c.SyscallConn()
	if err != nil {
		return
	}
	sent := false
	all, _ := net.Interfaces()
	for _, i := range all {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagMulticast == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, _ := i.Addrs()
		for _, a := range addresses {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil {
				continue
			}
			var chosen error
			if err := raw.Control(func(fd uintptr) { chosen = throughNetwork(fd, [4]byte(n.IP.To4())) }); err != nil || chosen != nil {
				continue
			}
			if _, err := c.WriteToUDP(b, group); err == nil {
				sent = true
			}
			break
		}
	}
	if !sent {
		_, _ = c.WriteToUDP(b, group)
	}
}

func fromJudoShiai(text string) bool {
	if !strings.HasPrefix(text, "HTTP/1.1 200 OK") && !strings.HasPrefix(text, "NOTIFY") {
		return false
	}
	return strings.Contains(text, "UPnP/1.0 JudoShiai")
}
