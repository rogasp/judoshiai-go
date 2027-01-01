// SPDX-License-Identifier: GPL-3.0-or-later

// JudoShiaiGO: run the competition file, weigh athletes, show the matches to come and run the clocks, with
// JudoShiai or without it, on any screen on the network.
package main

import (
	"bytes"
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
	"syscall"
	"time"

	"judoshiaigo/internal/demo"
	"judoshiaigo/internal/info"
	"judoshiaigo/internal/judogi"
	"judoshiaigo/internal/link"
	"judoshiaigo/internal/online"
	"judoshiaigo/internal/results"
	"judoshiaigo/internal/several"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/timer"
	"judoshiaigo/internal/web"
	"judoshiaigo/internal/weigh"
	"judoshiaigo/internal/wire"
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
	cloud := flag.String("cloud", online.Production, "address of CompDesk, for the results on the web when they are turned on")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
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
	at := "127.0.0.1"
	if *lan {
		at = ""
	}
	folder, listen := filepath.Join(dir, "competitions"), func() (net.Listener, error) { return shiai.Listen(at, wire.Port) }
	var main *shiai.Host
	var pages *results.Keeper
	var sending *online.Keeper
	var others *several.Keeper
	shown := host.Address // what the boards and clocks follow
	if *trial {
		listen = func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") }
		// The made-up competition with its own matches, until something is drawn in the main program.
		shown = func() string {
			if main != nil {
				if c := main.Contest(); c != nil && c.Drawn() {
					return main.Address()
				}
			}
			return *node
		}
		// In a container without room for files the main program is left out.
		if folder, err = os.MkdirTemp("", "judoshiai-go-"); err != nil {
			folder = ""
			log.Printf("no main program: %v", err)
		} else {
			defer os.RemoveAll(folder)
		}
	}
	own := func() string { return "" }
	if folder != "" {
		if main, err = shiai.NewHost(ctx, folder, listen); err != nil {
			return err
		}
		defer func() { _ = main.Stop() }()
		own = main.Address
		host.Own = own
		host.Placed = func(index int32) (in string, red bool, ask any, ok bool) {
			c := main.Contest()
			if c == nil {
				return
			}
			in, red, q, ok := c.Placed(index)
			if q != nil { // a nil Question in an any is not nil
				ask = *q
			}
			return in, red, ask, ok
		}
		host.Decide = func(sender int32, ask any, to string) error {
			c, q := main.Contest(), ask.(shiai.Question)
			if c == nil {
				return shiai.Problem{Text: "No competition is open"}
			}
			at, _ := main.Screens.Of(sender, 0)
			return c.By(shiai.Source{App: shiai.AppScale, From: at}).Answer(q, to)
		}
		main.Format = func() shiai.Format { return host.Settings().Main.Format }
		if main.ClubFile = filepath.Join(dir, "clubs.txt"); *trial {
			main.ClubFile = filepath.Join(folder, "clubs.txt")
		}
		main.Rewrite()
		main.Still = func() bool { return host.Settings().Main.Still }
		main.Extra = func() shiai.Extras { return host.Settings().Main.Extra }
		pages = &results.Keeper{Host: main, Dir: filepath.Join(dir, "results"), Saved: func() shiai.Settings { return host.Settings().Main }}
		if *trial {
			main.Room = 16 << 20
			pages.Dir, pages.Room = filepath.Join(folder, "results"), main.Left
			err = example(main)
		} else {
			name, _ := os.Hostname()
			if others, err = several.New(ctx, several.Options{Dir: filepath.Join(dir, "others"), Name: name, Port: *port, Lan: *lan, Build: web.Build(version), Main: main, Host: host}); err != nil {
				return err
			}
			host.Via, main.Before = others.Via, others.Before
			reopen(host, main, others.Opened)
		}
		if err != nil {
			return err
		}
	}

	if pages != nil {
		go pages.Run(ctx)
	}
	if main != nil && !*trial { // the made-up competition is never sent anywhere
		if sending, err = online.NewKeeper(main, filepath.Join(dir, "online.json"), *cloud, version, func() shiai.Settings { return host.Settings().Main }); err != nil {
			return err
		}
		go sending.Run(ctx)
	}

	board := info.New(shown)
	board.Revision = host.Revision
	board.Allowed = func() info.Extras { return host.Settings().Info }
	board.Web = func() string {
		ip, _, err := net.SplitHostPort(host.Address())
		if err != nil {
			return ""
		}
		return "http://" + net.JoinHostPort(ip, "8088")
	}
	board.Own = func() info.Own {
		if main == nil || own() == "" || shown() != own() {
			return nil
		}
		if c := main.Contest(); c != nil {
			return c
		}
		return nil // not a nil Contest in an Own
	}
	clocks := timer.New(ctx, shown)
	clocks.Revision = host.Revision
	clocks.Allowed = func() timer.Extras { return host.Settings().Timer }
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
		sheets, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		go func() { _ = http.Serve(sheets, shiai.Web()) }()
		board.Web = func() string {
			if shown() != *node {
				return ""
			}
			return "http://" + sheets.Addr().String()
		}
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
			link.Announce(ctx, func() []string {
				all := clocks.Announce()
				if own() != "" {
					all = append(all, "JudoShiai/4.4.2")
				}
				return all
			})
		}
	}

	control := judogi.New(shown)
	control.Revision = host.Revision
	control.Allowed = func() judogi.Extras { return host.Settings().Judogi }
	go board.Run(ctx)
	go control.Run(ctx)

	l, err := net.Listen("tcp", net.JoinHostPort(at, fmt.Sprint(*port)))
	if err != nil {
		return err
	}
	allowed := []string{}
	if *names != "" {
		allowed = strings.Split(*names, ",")
	}
	s := &http.Server{Handler: web.Handler(web.Options{Host: host, Board: board, Timer: clocks, Judogi: control, Main: main, Results: pages, Online: sending, Several: others, Version: version, Demo: *trial, Names: allowed}),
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

func example(main *shiai.Host) error {
	const name, swedish = "Hundramannaslaget.shi", 2
	if _, err := main.Upload(name, bytes.NewReader(shiai.Example)); err != nil {
		return err
	}
	return main.Open(name, swedish)
}

// reopen opens the competition that was open when the program stopped, and remembers from now on.
func reopen(host *weigh.Host, main *shiai.Host, told func(file string)) {
	was, system := host.Settings().Main, 0
	if was.System != nil {
		system = *was.System
	}
	main.Opened = func(file string, system int) {
		told(file)
		if err := host.Change(func(s *weigh.Settings) error {
			s.Main.File = file
			if file != "" {
				s.Main.System = &system
			}
			return nil
		}); err != nil {
			log.Printf("the settings are not saved: %v", err)
		}
	}
	if was.File == "" {
		return
	}
	if err := main.Open(was.File, system); err != nil {
		log.Printf("%s is not open: %v", was.File, err)
	}
}
