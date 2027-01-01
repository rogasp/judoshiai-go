// SPDX-License-Identifier: GPL-3.0-or-later

// The standard pages of competitions that CompDesk has, for anyone who has the address. See docs/standard-pages.md.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"judoshiaigo/internal/pages"
)

func main() {
	listen := flag.String("listen", ":4395", "address and port")
	memory := flag.Int64("memory", 192, "the most megabytes of pages and pictures to keep")
	check := flag.String("check", "", "only see whether the program at this address answers, for a health check")
	flag.Parse()
	if *check != "" {
		c := http.Client{Timeout: 3 * time.Second}
		r, err := c.Get(*check)
		if err != nil || r.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	if err := run(*listen, max(*memory, 16)<<20); err != nil {
		log.Fatal(err)
	}
}

func run(listen string, memory int64) error {
	h, err := pages.New(os.Getenv("STANDARD_PAGES_CLOUD"), os.Getenv("STANDARD_PAGES_SECRET"), memory)
	if err != nil {
		return err
	}
	debug.SetMemoryLimit(2 * memory)
	s := &http.Server{Addr: listen, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: time.Minute, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		end, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = s.Shutdown(end)
	}()
	log.Printf("the standard pages at %s", listen)
	if err := s.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
