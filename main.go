// SPDX-License-Identifier: GPL-3.0-or-later

// JudoShiaiGO: weigh athletes, show the matches to come and run the clocks for JudoShiai, on any screen
// on the network.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"judoshiaigo/internal/demo"
	"judoshiaigo/internal/info"
	"judoshiaigo/internal/link"
	"judoshiaigo/internal/timer"
	"judoshiaigo/internal/web"
	"judoshiaigo/internal/weigh"
)

var version = "0.1.0-dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	port := flag.Int("port", 4390, "port for the page")
	lan := flag.Bool("lan", false, "let tablets and phones on the network open the page")
	node := flag.String("judoshiai", "", "address of the computer with JudoShiai (default: look for it)")
	data := flag.String("data", "", "folder for settings and log (default: your own settings folder)")
	names := flag.String("name", "", "names the page is opened under, with commas between")
	trial := flag.Bool("demo", false, "try it with made-up athletes, without JudoShiai. Nothing is saved.")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	dir := *data
	if dir == "" && !*trial {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(base, "judoshiai-go")
	}
	if *trial {
		dir = ""
	} else if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	host, err := weigh.NewHost(dir)
	if err != nil {
		return fmt.Errorf("the settings in %s cannot be read: %w", dir, err)
	}
	board := info.New(host.Address)
	board.Revision = host.Revision
	board.Allowed = func() info.Extras { return host.Settings().Info }
	board.Web = func() string {
		ip, _, err := net.SplitHostPort(host.Address())
		if err != nil {
			return ""
		}
		return "http://" + net.JoinHostPort(ip, "8088")
	}
	clocks := timer.New(ctx, host.Address)
	clocks.Revision = host.Revision
	clocks.Allowed = func() timer.Extras { return host.Settings().Timer }
	at := "127.0.0.1"
	if *lan {
		at = ""
	}
	switch {
	case *trial:
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		shiai := demo.New()
		shiai.Timed = clocks.Owned
		go shiai.Serve(l)
		go shiai.Play(ctx, 20*time.Second)
		pages, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		go func() { _ = http.Serve(pages, shiai.Web()) }()
		board.Web = func() string { return "http://" + pages.Addr().String() }
		*node = l.Addr().String()
	case *node == "":
		if err := link.Discover(ctx, func() bool { return host.Address() != "" }, host.Found); err != nil {
			log.Printf("cannot look for JudoShiai on the network: %v", err)
		}
	}
	if *node != "" {
		if err := host.Change(func(s *weigh.Settings) error { s.Node = *node; return nil }); err != nil {
			return err
		}
	}

	if !*trial { // programs that can listen to a JudoTimer can listen to our clocks
		clocks.Open = timer.Ports(at)
		if *lan { // without it nobody else can reach them
			link.Announce(ctx, clocks.Announce)
		}
	}

	go board.Run(ctx)

	l, err := net.Listen("tcp", net.JoinHostPort(at, fmt.Sprint(*port)))
	if err != nil {
		return err
	}
	allowed := []string{}
	if *names != "" {
		allowed = strings.Split(*names, ",")
	}
	s := &http.Server{Handler: web.Handler(web.Options{Host: host, Board: board, Timer: clocks, Version: version, Demo: *trial, Names: allowed}),
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	go func() {
		<-ctx.Done()
		end, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.Shutdown(end)
	}()
	fmt.Printf("JudoShiaiGO %s\nOpen http://localhost:%d on this computer\n", version, *port)
	if err := s.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
