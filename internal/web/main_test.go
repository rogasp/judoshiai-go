// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

type asker struct {
	t      *testing.T
	page   http.Handler
	from   string
	host   string
	cookie *http.Cookie
}

func (a *asker) ask(method, path, body string) (int, string) {
	a.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr, r.Host = a.from+":5000", a.host
	r.Header.Set("Content-Type", "application/json")
	if strings.HasPrefix(path, "/main/upload") {
		r.Header.Set("Content-Type", "application/octet-stream")
	}
	if a.cookie != nil {
		r.AddCookie(a.cookie)
	}
	w := httptest.NewRecorder()
	a.page.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
			a.t.Error("a cookie anyone can use")
		}
		a.cookie = c
	}
	return w.Code, w.Body.String()
}

func (a *asker) want(code int, method, path, body string) string {
	a.t.Helper()
	got, text := a.ask(method, path, body)
	if got != code {
		a.t.Errorf("%s %s: %d %s", method, path, got, text)
	}
	return text
}

func mainPage(t *testing.T, demo bool) (*asker, *asker, *weigh.Host) {
	t.Helper()
	h, _ := weigh.NewHost("")
	s, err := shiai.NewHost(t.Context(), t.TempDir(), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	page := Handler(Options{Host: h, Main: s, Demo: demo, Names: []string{"hall.example"}})
	return &asker{t: t, page: page, from: "127.0.0.1", host: "localhost:4390"}, &asker{t: t, page: page, from: "192.168.1.50", host: "192.168.1.2:4390"}, h
}

func TestMainNeedsPassword(t *testing.T) {
	hall, tablet, h := mainPage(t, false)
	hall.want(200, "POST", "/main/new", `{"name":"Cup","system":2}`)
	paths := []string{"events", "list", "general", "log", "files"}
	for _, p := range paths {
		tablet.want(401, "GET", "/main/"+p, "")
	}
	for _, p := range strings.Fields("new open close upload extras person move remove unweighted restore create delete empty category general") {
		tablet.want(401, "POST", "/main/"+p, "{}")
	}
	tablet.want(403, "POST", "/main/password", `{"password":"mine now"}`)
	tablet.want(422, "POST", "/main/login", `{"password":""}`) // none is set
	hall.want(422, "POST", "/main/password", `{"password":"short"}`)
	hall.want(200, "POST", "/main/password", `{"password":"tatami 1234"}`)
	if k := h.Settings().Main.Password; strings.Contains(k, "tatami") || k == "" {
		t.Error("kept as it was typed", k)
	}
	if strings.Contains(hall.want(200, "GET", "/settings", ""), "pbkdf2") {
		t.Error("told to everyone")
	}
	tablet.want(422, "POST", "/main/login", `{"password":"tatami"}`)
	tablet.want(200, "POST", "/main/login", `{"password":"tatami 1234"}`)
	tablet.want(200, "GET", "/main/list", "")
	tablet.want(403, "POST", "/main/password", `{"password":"mine now"}`)
	// A new password: those who had the old one are out.
	hall.want(200, "POST", "/main/password", `{"password":"tatami 5678"}`)
	tablet.want(401, "GET", "/main/list", "")
	// Something at this computer passing others on is not someone at this computer.
	proxied := &asker{t: t, page: hall.page, from: "127.0.0.1", host: "hall.example"}
	proxied.want(401, "GET", "/main/list", "")
}

func TestMainGuessing(t *testing.T) {
	hall, tablet, _ := mainPage(t, false)
	hall.want(200, "POST", "/main/password", `{"password":"tatami 1234"}`)
	for range mostWrong {
		tablet.want(422, "POST", "/main/login", `{"password":"x"}`)
	}
	if text := tablet.want(422, "POST", "/main/login", `{"password":"tatami 1234"}`); !strings.Contains(text, "Too many") {
		t.Error(text)
	}
	hall.want(200, "GET", "/main/list", "")
}

func TestMainWork(t *testing.T) {
	hall, _, h := mainPage(t, false)
	hall.want(422, "POST", "/main/person", `{"last":"A"}`) // nothing is open
	hall.want(200, "GET", "/main/list", "")
	if text := hall.want(200, "POST", "/main/upload?name=hundra.shi", string(shiai.Example)); !strings.Contains(text, "hundra.shi") {
		t.Error(text)
	}
	hall.want(422, "POST", "/main/upload?name=hundra.shi", string(shiai.Example))
	hall.want(200, "POST", "/main/open", `{"name":"hundra.shi","system":2}`)
	hall.want(200, "POST", "/main/person", `{"last":"Påhittsson","first":"adam","birthYear":2001,"hansokuMake":true,"comment":["a","","b"],"regCategory":"X","clubSeeding":3}`)
	var l shiai.List
	if err := json.Unmarshal([]byte(hall.want(200, "GET", "/main/list", "")), &l); err != nil {
		t.Fatal(err)
	}
	p := l.People[len(l.People)-1]
	if p.Last != "PÅHITTSSON" || p.First != "Adam" || p.Year != 2001 || !p.HansokuMake || p.Comment[2] != "b" || p.Reg != "X" || p.ClubSeeding != 3 {
		t.Errorf("%+v", p)
	}
	if text := hall.want(422, "POST", "/main/category", `{"name":"U11-30"}`); !strings.Contains(text, "already exists!|U11-30") {
		t.Error(text)
	}
	var f struct{ Files []shiai.Found }
	if err := json.Unmarshal([]byte(hall.want(200, "GET", "/main/files", "")), &f); err != nil || len(f.Files) != 1 {
		t.Error(err, f)
	}
	if e := h.Settings().Main.Extra; e != (shiai.Extras{}) {
		t.Error("something extra is on from the start", e)
	}
	hall.want(200, "POST", "/main/extras", `{"bar":true}`)
	if e := h.Settings().Main.Extra; e != (shiai.Extras{Bar: true}) {
		t.Error(e)
	}
	hall.want(200, "POST", "/main/close", `{}`)
	// Another web site cannot send a file through someone's browser.
	r := httptest.NewRequest("POST", "http://localhost/main/upload?name=a.shi", bytes.NewReader(shiai.Example))
	r.Header.Set("Content-Type", "text/plain")
	r.RemoteAddr = "127.0.0.1:1"
	w := httptest.NewRecorder()
	hall.page.ServeHTTP(w, r)
	if w.Code != 415 {
		t.Error(w.Code)
	}
}

func TestWithoutMain(t *testing.T) {
	h, _ := weigh.NewHost("")
	a := &asker{t: t, page: Handler(Options{Host: h}), from: "127.0.0.1", host: "localhost"}
	a.want(404, "GET", "/main", "")
	if start := a.want(200, "GET", "/", ""); strings.Contains(start, `href="main"`) || !strings.Contains(start, `href="weight"`) {
		t.Error(start)
	}
}

func TestMainDemo(t *testing.T) {
	_, visitor, _ := mainPage(t, true)
	visitor.want(200, "GET", "/main/list", "")
	visitor.want(403, "POST", "/main/password", `{"password":"tatami 1234"}`)
}
