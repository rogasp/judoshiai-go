// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"

	"judoshiaigo/internal/info"
	"judoshiaigo/internal/judogi"
	"judoshiaigo/internal/weigh"
)

func TestGuard(t *testing.T) {
	h, _ := weigh.NewHost(t.TempDir())
	page := Handler(Options{Host: h, Names: []string{"scale.example"}})
	for _, c := range []struct {
		method, host, origin, kind, path, body string
		want                                   int
	}{
		{"GET", "localhost:4390", "", "", "/", "", 200},
		{"GET", "192.168.1.5:4390", "", "", "/", "", 200},
		{"GET", "scale.example", "", "", "/", "", 200},
		{"GET", "evil.example", "", "", "/settings", "", 403},
		{"POST", "localhost:4390", "http://localhost:4390", "application/json", "/node", `{"node":"192.168.1.10"}`, 200},
		{"POST", "localhost:4390", "http://evil.example", "application/json", "/node", `{"node":"1.2.3.4"}`, 403},
		{"POST", "localhost:4390", "null", "application/json", "/node", `{"node":"1.2.3.4"}`, 403},
		{"POST", "localhost:4390", "", "text/plain", "/node", `{"node":"1.2.3.4"}`, 415},
		{"POST", "localhost:4390", "", "application/json", "/node", `{"node":"1.2.3.4:22"}`, 422},
		{"POST", "localhost:4390", "", "application/json", "/enter", `{"station":"x","id":"T-1"}`, 422},
		{"POST", "localhost:4390", "", "application/json", "/password", `{"old":"wrong","new":"x"}`, 422},
	} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		r.Host = c.host
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		r.Header.Set("Content-Type", c.kind)
		w := httptest.NewRecorder()
		page.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%+v: %d %s", c, w.Code, w.Body)
		}
	}
	if h.Settings().Node != "192.168.1.10" {
		t.Error(h.Settings())
	}
}

func TestNewVersionNewAddresses(t *testing.T) {
	files, _ := fs.Sub(page, "page")
	for html, names := range map[string][]string{"index.html": {"start.js", "start.css", "common.css"},
		"weight.html": {"weight.js", "weight.css", "common.css"}, "info.html": {"info.js", "info.css", "common.css"}, "judogi.html": {"judogi.js", "judogi.css", "common.css"},
		"timer.html": {"timer.js", "timer.css", "common.css"}, "main.html": {"main.js", "main.css", "common.css"}} {
		got := string(pageFile(files, html))
		for _, name := range names {
			if !strings.Contains(got, `"`+name+`?v=`) || strings.Contains(got, `"`+name+`"`) {
				t.Error(html, name)
			}
		}
	}
}

func TestInfoExtras(t *testing.T) {
	h, _ := weigh.NewHost("")
	b := info.New(h.Address)
	page := Handler(Options{Host: h, Board: b, Judogi: judogi.New(h.Address)})
	ask := func(method, path, body string) int {
		r := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		page.ServeHTTP(w, r)
		return w.Code
	}
	for _, path := range []string{"/", "/weight", "/info", "/flag/se.svg", "/info/matches.csv?mat=1&lines=10"} {
		if got := ask("GET", path, ""); got != 200 {
			t.Error(path, got)
		}
	}
	if h.Settings().Info != (info.Extras{}) {
		t.Error("all must be off from the start")
	}
	if ask("POST", "/info/extras", `{"layout":true,"password":""}`) != 200 || h.Settings().Info != (info.Extras{Layout: true}) {
		t.Error(h.Settings().Info)
	}
	_ = h.Change(func(s *weigh.Settings) error { s.Password = weigh.PasswordSum("x"); return nil })
	if ask("POST", "/info/extras", `{"flags":true,"password":"y"}`) == 200 || h.Settings().Info.Flags {
		t.Error("changed with the wrong password")
	}
	_ = h.Change(func(s *weigh.Settings) error { s.Password = 0; return nil })
	if h.Settings().Judogi.Touch || ask("POST", "/judogi/extras", `{"touch":true,"password":""}`) != 200 || !h.Settings().Judogi.Touch {
		t.Error(h.Settings().Judogi)
	}
	for body, want := range map[string]int{`{"station":"0123456789abcdef","id":"1","mats":[1]}`: 422, `{"station":1}`: 400} { // not open
		if got := ask("POST", "/judogi/enter", body); got != want {
			t.Error(body, got)
		}
	}
	if ask("GET", "/judogi", "") != 200 || ask("GET", "/judogi/events?station=x", "") != 503 {
		t.Error("the page")
	}
	if ask("GET", "/info/sheet?mat=99", "") != 404 {
		t.Error("no such mat")
	}
}
