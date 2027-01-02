// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	if strings.HasPrefix(path, "/main/upload") || strings.HasPrefix(path, "/main/import/") && !strings.HasPrefix(path, "/main/import/json") && path != "/main/import/systems" {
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
	hall.want(200, "POST", "/main/new", `{"name":"Cup"}`)
	paths := []string{"events", "list", "general", "properties", "preset?system=1", "classes", "log", "files"}
	for _, p := range paths {
		tablet.want(401, "GET", "/main/"+p, "")
	}
	for _, p := range strings.Fields("new open close upload extras person move remove unweighted restore create delete empty category properties classes paint comment drop freeze rounds points again score time hand draft team instead") {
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
	hall.want(200, "POST", "/main/open", `{"name":"hundra.shi"}`)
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
	hall.want(200, "POST", "/main/category", `{"name":"Lagcupen","teams":"event"}`)
	if err := json.Unmarshal([]byte(hall.want(200, "GET", "/main/list", "")), &l); err != nil {
		t.Fatal(err)
	}
	for _, k := range l.Categories {
		if k.Name == "Lagcupen" {
			if text := hall.want(422, "POST", "/main/team", fmt.Sprintf(`{"cat":%d,"name":"Norrby","members":[]}`, k.Index)); !strings.Contains(text, "There are no weight classes") || !k.Event || k.Team {
				t.Error(text, k)
			}
		}
	}
	hall.want(422, "POST", "/main/instead", `{"cat":1,"n":1,"who":10}`)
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

func TestDayByHand(t *testing.T) {
	hall, _, _ := mainPage(t, false)
	hall.want(422, "POST", "/main/points", `{"cat":10001,"n":1,"blue":true,"points":10}`) // nothing is open
	hall.want(200, "POST", "/main/upload?name=a.shi", string(shiai.Example))
	hall.want(200, "POST", "/main/open", `{"name":"a.shi"}`)
	day := func() (d shiai.Day) {
		t.Helper()
		if err := json.Unmarshal([]byte(hall.want(200, "GET", "/main/day", "")), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	// One category is drawn by hand, the others by the program.
	k := day().Categories[0].Index
	step := func(path string, body map[string]any) (d shiai.Draft) {
		b, _ := json.Marshal(body)
		if err := json.Unmarshal([]byte(hall.want(200, "POST", "/main/"+path, string(b))), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := step("hand", map[string]any{"index": k})
	step("draft", map[string]any{"id": d.ID, "what": "rest"})
	if d = step("draft", map[string]any{"id": d.ID, "what": "save"}); d.Better != nil {
		d = step("draft", map[string]any{"id": d.ID, "what": "asis"})
	}
	if !d.Done {
		t.Errorf("not saved: %+v", d)
	}
	hall.want(200, "POST", "/main/draw", `{}`)
	hall.want(200, "POST", "/main/place", `{"mats":2}`)

	sheet := fmt.Sprintf("/main/sheet?cat=%d&lang=en", k)
	if got := hall.want(200, "GET", sheet, ""); !strings.Contains(got, `<svg`) && !strings.Contains(got, `\u003csvg`) {
		t.Errorf("no sheet: %.300s", got)
	}
	hall.want(200, "GET", sheet+"&page=99&as=%7B%22clubs%22%3A2%7D", "")
	hall.want(422, "GET", sheet+"&as=%7B%22clubs%22%3A9%7D", "")
	hall.want(200, "GET", "/main/sheet?cat=1", "") // there is no such category

	n := day().Mats[0].Next
	body := func(i int, more string) string {
		return fmt.Sprintf(`{"cat":%d,"n":%d,%s}`, n[i].Category, n[i].Number, more)
	}
	hall.want(200, "POST", "/main/drop", body(3, `"mat":1,"place":1`))
	if now := day().Mats[0].Next[0]; now.Category != n[3].Category || now.Number != n[3].Number || !now.Ordered {
		t.Errorf("%+v was not dropped first", now)
	}
	hall.want(200, "POST", "/main/freeze", body(3, `"what":"this","mat":1`))
	hall.want(200, "POST", "/main/comment", body(1, `"comment":3`))
	if late := day().Delayed; len(late) != 1 || late[0].Who != n[1].Who {
		t.Errorf("%+v waits", late)
	}
	hall.want(200, "POST", "/main/comment", body(1, `"comment":0,"whole":true`))
	hall.want(200, "POST", "/main/points", body(0, `"blue":true,"points":10`))
	if w := day().Mats[0].Won; w == nil || w.Index != n[0].Category || w.Who != n[0].Who[0] {
		t.Errorf("%+v won", w)
	}
	hall.want(200, "POST", "/main/again", body(0, `"mat":1`))
	hall.want(200, "POST", "/main/score", body(0, `"blue":false,"score":{"wazaari":1,"shido":1,"golden":true,"legend":2}`))
	hall.want(200, "POST", "/main/time", body(0, `"seconds":75`))
	match := func() shiai.DayMatch {
		for _, c := range day().Categories {
			for _, m := range c.Matches {
				if c.Index == n[0].Category && m.Number == n[0].Number {
					return m
				}
			}
		}
		t.Fatal("no match")
		return shiai.DayMatch{}
	}
	if m := match(); m.Won != 2 || m.Raw != [2]int32{0, 0x1001} || m.Legend != 0x102 || m.Seconds != 75 {
		t.Errorf("%+v", m)
	}
	hall.want(200, "POST", "/main/score", body(0, `"clear":true`))
	if m := match(); m.Won != 0 || m.Raw != [2]int32{} || m.Legend != 0 {
		t.Errorf("%+v", m)
	}
	hall.want(200, "POST", "/main/rounds", fmt.Sprintf(`{"index":%d,"list":[{"round":%d,"mat":2}]}`, n[0].Category, match().Round))
	if m := match(); m.Mat != 2 {
		t.Errorf("%+v is not on mat 2", m)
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
