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
				_, _ = out.WriteToUDP(search, group)
			}
			if i%2 == 0 {
				_, _ = out.WriteToUDP(notify, group)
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
				_, _ = out.WriteToUDP(hello(p, uid), group)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(4 * time.Second):
			}
		}
	}()
}

func fromJudoShiai(text string) bool {
	if !strings.HasPrefix(text, "HTTP/1.1 200 OK") && !strings.HasPrefix(text, "NOTIFY") {
		return false
	}
	return strings.Contains(text, "UPnP/1.0 JudoShiai")
}
