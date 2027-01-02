// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"judoshiaigo/internal/several"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

// pc is a computer in the hall with the whole program, at an address of its own.
type pc struct {
	t    *testing.T
	name string
	dir  string
	at   string
	cut  atomic.Bool // the cable is out
	host *weigh.Host
	main *shiai.Host
	stop func()
	page http.Handler
}

func (p *pc) start() {
	p.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var err error
	if p.host, err = weigh.NewHost(p.dir); err != nil {
		p.t.Fatal(err)
	}
	if p.main, err = shiai.NewHost(ctx, filepath.Join(p.dir, "competitions"), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") }); err != nil {
		p.t.Fatal(err)
	}
	host := p.host // the one of this start: something from before may still be asking the other
	p.main.Extra = func() shiai.Extras { return host.Settings().Main.Extra }
	p.main.Still = func() bool { return host.Settings().Main.Still }
	p.main.Format = func() shiai.Format { return host.Settings().Main.Format }
	p.main.ClubFile = filepath.Join(p.dir, "clubs.txt")
	p.main.Rewrite()
	l, err := net.Listen("tcp", p.at)
	if err != nil {
		p.t.Fatal(err)
	}
	p.at = l.Addr().String()
	k, err := several.New(ctx, several.Options{Dir: filepath.Join(p.dir, "others"), Name: p.name, Port: l.Addr().(*net.TCPAddr).Port, Lan: true, Build: Build("test"), Main: p.main, Host: p.host})
	if err != nil {
		p.t.Fatal(err)
	}
	p.main.Before = k.Before
	p.main.Opened = func(file string, system int) {
		k.Opened(file)
		_ = host.Change(func(s *weigh.Settings) error {
			s.Main.File = file
			if file != "" {
				s.Main.System = &system
			}
			return nil
		})
	}
	p.page = Handler(Options{Host: p.host, Main: p.main, Several: k, Version: "test"})
	if s := p.host.Settings().Main; s.File != "" {
		_ = p.main.Open(s.File, *s.System)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p.cut.Load() {
			<-r.Context().Done()
			return
		}
		p.page.ServeHTTP(w, r)
	})}
	go func() { _ = server.Serve(l) }()
	p.stop = func() { cancel(); _ = server.Close(); _ = p.main.Stop() }
}

// ask as the one who sits at the computer.
func (p *pc) ask(code int, method, path, body string) string {
	p.t.Helper()
	a := &asker{t: p.t, page: p.page, from: "127.0.0.1", host: "localhost:4390"}
	return a.want(code, method, path, body)
}

func (p *pc) state() (s several.State) {
	p.t.Helper()
	var v struct{ State several.State }
	if err := json.Unmarshal([]byte(p.ask(200, "GET", "/main/several", "")), &v); err != nil {
		p.t.Fatal(err)
	}
	return v.State
}

func (p *pc) until(what string, ok func(several.State) bool) {
	p.t.Helper()
	end := time.Now().Add(15 * time.Second)
	for !ok(p.state()) {
		if time.Now().After(end) {
			p.t.Fatalf("%s: never %s: %+v", p.name, what, p.state())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func hall(t *testing.T, names ...string) []*pc {
	t.Helper()
	several.Hurry()
	out := []*pc{}
	for _, n := range names {
		p := &pc{t: t, name: n, dir: t.TempDir(), at: "127.0.0.1:0"}
		p.start()
		t.Cleanup(func() { p.stop() })
		p.ask(200, "POST", "/main/extras", `{"several":true,"log":true}`)
		out = append(out, p)
	}
	one := out[0]
	one.ask(200, "POST", "/main/new", `{"name":"Cup"}`)
	one.ask(200, "POST", "/main/password", `{"password":"tatami 1"}`)
	one.ask(200, "POST", "/main/category", `{"name":"U15-42"}`)
	for i := range 4 {
		one.ask(200, "POST", "/main/person", fmt.Sprintf(`{"last":"Judoka%d","first":"A","birthYear":2012,"weight":"40,5","category":"U15-42","gender":1,"club":"Club%d"}`, i, i))
	}
	for _, p := range out[1:] {
		p.join(one)
	}
	return out
}

func (p *pc) join(one *pc) {
	p.t.Helper()
	p.ask(200, "POST", "/main/several/connect", fmt.Sprintf(`{"address":%q,"password":"tatami 1"}`, one.at))
	p.until("has a copy", func(s several.State) bool { return s.Role == "connected" && s.Up && s.Copy != 0 })
}

// same waits until the copy is the file as it is now.
func same(one *pc, n int) {
	one.t.Helper()
	one.until("copied", func(s several.State) bool {
		ok := 0
		for _, c := range s.Clients {
			if c.Same {
				ok++
			}
		}
		return ok == n
	})
}

var rids = regexp.MustCompile(`"(rev|now)":\d+`)

func TestWorkOnTwoComputers(t *testing.T) {
	pcs := hall(t, "HALL-1", "HALL-2")
	one, two := pcs[0], pcs[1]
	same(one, 1)
	for _, path := range []string{"list", "day", "general", "properties", "log"} {
		if a, b := one.ask(200, "GET", "/main/"+path, ""), two.ask(200, "GET", "/main/"+path, ""); rids.ReplaceAllString(a, "") != rids.ReplaceAllString(b, "") {
			t.Errorf("%s: %s is not %s", path, b, a)
		}
	}
	// Different things about the same one, from both.
	one.ask(200, "POST", "/main/person", `{"index":10,"club":"One"}`)
	two.ask(200, "POST", "/main/person", `{"index":10,"weight":"41"}`)
	if p := one.ask(200, "GET", "/main/list", ""); !strings.Contains(p, `"club":"One"`) || !strings.Contains(p, `"weight":41000`) {
		t.Error(p)
	}
	two.ask(200, "POST", "/main/category", `{"name":"Lagcupen","teams":"event"}`) // a category with teams is made at the main computer
	if text := two.ask(422, "POST", "/main/team", `{"cat":1,"name":"Norrby"}`); !strings.Contains(text, "No such category") {
		t.Error(text)
	}
	if l := one.ask(200, "GET", "/main/list", ""); !strings.Contains(l, `"event":true`) {
		t.Error("no category with teams", l)
	}
	system, err := os.ReadFile("../shiai/testdata/custom/rr-3.txt")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"files": []any{map[string]any{"name": "rr-3.txt", "data": system}}})
	two.ask(200, "POST", "/main/import/systems", string(body)) // goes into the file at the main computer
	if l := one.ask(200, "GET", "/main/list", ""); !strings.Contains(l, `"name":"Round Robin"`) {
		t.Error("no system", l)
	}
	same(one, 1)
	two.ask(200, "POST", "/main/draw", `{}`)
	if d := one.ask(200, "GET", "/main/day", ""); !strings.Contains(d, `"n":1`) {
		t.Error("not drawn", d)
	}
	if l := one.ask(200, "GET", "/main/changes", ""); !strings.Contains(l, `"HALL-2"`) {
		t.Error("the log does not say where", l)
	}
	for _, c := range []string{"new", "open", "close", "upload", "extras", "delete", "backup"} {
		if got := two.ask(403, "POST", "/main/"+c, `{}`); !strings.Contains(got, "HALL-1") {
			t.Error(c, got)
		}
	}
	two.ask(403, "GET", "/main/files", "")
	two.ask(403, "GET", "/main/folders", "")
	if s := two.ask(200, "GET", "/settings", ""); !strings.Contains(s, `"several":true`) {
		t.Error(s)
	}
	two.ask(422, "POST", "/main/several/take", `{}`) // the other one is there
	two.ask(200, "POST", "/main/several/disconnect", `{}`)
	if s := two.ask(200, "GET", "/main/list", ""); strings.TrimSpace(s) != "null" {
		t.Error(s)
	}
	one.until("alone", func(s several.State) bool { return len(s.Clients) == 0 })
}

// What a connected program may not do, even if it asks the main computer itself.
func TestConnectedIsNotMain(t *testing.T) {
	pcs := hall(t, "HALL-1", "HALL-2")
	one := pcs[0]
	in, _ := json.Marshal(several.Join{Password: "tatami 1", Node: strings.Repeat("N", 26), Name: "HALL-3", Build: Build("test"), Port: 1})
	post := func(path, key, body string) (int, string) {
		q, _ := http.NewRequest("POST", "http://"+one.at+path, strings.NewReader(body))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("X-Forwarded-For", "127.0.0.1")
		if key != "" {
			q.AddCookie(&http.Cookie{Name: "judoshiaigo", Value: key})
		}
		r, err := http.DefaultClient.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(b)
	}
	if c, b := post("/several/join", "", strings.Replace(string(in), "tatami 1", "tatami 2", 1)); c != 422 || !strings.Contains(b, "Wrong password") {
		t.Error(c, b)
	}
	if c, b := post("/several/join", "", strings.Replace(string(in), Build("test"), "older", 1)); c != 422 || !strings.Contains(b, "version") {
		t.Error(c, b)
	}
	_, b := post("/several/join", "", string(in))
	var j several.Joined
	if json.Unmarshal([]byte(b), &j) != nil || j.Key == "" {
		t.Fatal(b)
	}
	for _, c := range []string{"new", "open", "close", "extras", "delete", "backup", "several/take", "several/connect", "serial"} {
		if code, b := post("/main/"+c, j.Key, `{}`); code != 403 {
			t.Error(c, code, b)
		}
	}
	if code, _ := post("/main/password", j.Key, `{"password":"something"}`); code != 403 {
		t.Error("password", code)
	}
	if code, b := post("/main/person", j.Key, `{"last":"New"}`); code != 200 {
		t.Error(code, b)
	}
	if code, _ := post("/several/who", "", `{"id":"x"}`); code != 422 {
		t.Error("answers anyone")
	}
	// A new password: it is out.
	one.ask(200, "POST", "/main/password", `{"password":"tatami 3"}`)
	if code, _ := post("/main/person", j.Key, `{"last":"New"}`); code != 401 {
		t.Error("still in", code)
	}
	pcs[1].until("asks for the password", func(s several.State) bool { return !s.Up && s.Why == "password" })
	one.ask(200, "POST", "/main/extras", `{}`)
	if c, b := post("/several/join", "", string(in)); c != 422 || !strings.Contains(b, "not turned on") {
		t.Error(c, b)
	}
}

func TestTakeOver(t *testing.T) {
	for _, how := range []string{"stopped", "no cable"} {
		t.Run(how, func(t *testing.T) {
			pcs := hall(t, "HALL-1", "HALL-2", "HALL-3")
			one, two, three := pcs[0], pcs[1], pcs[2]
			one.ask(200, "POST", "/main/properties", `{"system":6}`) // not in the file: it has to come along
			one.ask(200, "POST", "/main/format", `{"clubs":3,"names":2,"letters":true}`)
			if err := one.main.KeepClubs([]shiai.Club{{Name: "Testby", Short: "TB"}}); err != nil {
				t.Fatal(err)
			}
			one.ask(200, "POST", "/main/draw", `{}`)
			one.ask(200, "POST", "/main/points", `{"cat":10001,"n":1,"blue":true,"points":10}`)
			same(one, 2)
			// A file with the same name is there already.
			mine := filepath.Join(two.dir, "competitions", "Cup.shi")
			if err := os.WriteFile(mine, []byte("mine"), 0o600); err != nil {
				t.Fatal(err)
			}
			list, day, general := one.ask(200, "GET", "/main/list", ""), one.ask(200, "GET", "/main/day", ""), one.ask(200, "GET", "/main/general", "")
			two.ask(200, "GET", "/main/list", "")
			if how == "stopped" {
				one.stop()
			} else {
				one.cut.Store(true)
			}
			two.until("alone", func(s several.State) bool { return s.Role == "connected" && !s.Up })
			if got := two.ask(200, "GET", "/main/list", ""); got != list { // to look at
				t.Error(got)
			}
			if got := two.ask(503, "POST", "/main/person", `{"index":10,"club":"Lost"}`); !strings.Contains(got, "Nothing was changed") {
				t.Error(got)
			}
			two.ask(200, "POST", "/main/several/take", `{}`)
			if s := two.state(); s.Role != "main" || s.From != "HALL-1" || s.Copy == 0 {
				t.Errorf("%+v", s)
			}
			clean := func(s string) string {
				return strings.ReplaceAll(rids.ReplaceAllString(s, ""), "Cup (2).shi", "Cup.shi")
			}
			if got := two.ask(200, "GET", "/main/list", ""); clean(got) != clean(list) {
				t.Errorf("%s\nis not\n%s", got, list)
			}
			if got := two.ask(200, "GET", "/main/day", ""); clean(got) != clean(day) {
				t.Errorf("%s\nis not\n%s", got, day)
			}
			if got := two.ask(200, "GET", "/main/general", ""); clean(got) != clean(general) {
				t.Errorf("%s\nis not\n%s", got, general)
			}
			// The way names and clubs are written came along.
			if f := two.host.Settings().Main.Format; f.Clubs != 3 || f.Names != 2 || !f.Letters {
				t.Errorf("%+v", f)
			}
			if c := two.main.Clubs(); len(c) != 1 || c[0].Short != "TB" {
				t.Error(c)
			}
			if c := two.main.Contest(); c.File != "Cup (2).shi" || c.Draw() != 6 {
				t.Error(c.File, c.Draw())
			}
			if b, _ := os.ReadFile(mine); string(b) != "mine" {
				t.Error("the file that was there is gone")
			}
			// The third one is told, and cannot take over too.
			three.until("finds the new one", func(s several.State) bool { return s.Next != nil && s.Next.Name == "HALL-2" })
			if got := three.ask(422, "POST", "/main/several/take", `{}`); !strings.Contains(got, "HALL-2") {
				t.Error(got)
			}
			three.join(two) // with the password of the first
			// The old one is back. Only one may run the competition.
			if how == "stopped" {
				one.start()
			} else {
				one.cut.Store(false)
			}
			one.until("stopped", func(s several.State) bool { return s.Role == "stopped" && s.Other == "HALL-2" })
			if one.main.Contest() != nil || one.main.Address() != "" || two.main.Contest() == nil {
				t.Error("two main computers")
			}
			if got := one.ask(422, "POST", "/main/open", `{"name":"Cup.shi"}`); !strings.Contains(got, "HALL-2") {
				t.Error(got)
			}
			one.join(two)
			one.ask(200, "POST", "/main/person", `{"index":10,"club":"Back"}`)
			if got := two.ask(200, "GET", "/main/list", ""); !strings.Contains(got, `"club":"Back"`) {
				t.Error(got)
			}
			same(two, 2)
			// And the other way, when it is closed there.
			two.ask(200, "POST", "/main/close", `{}`)
			one.until("sees it is closed", func(s several.State) bool { return s.Up && s.File == "" })
			one.ask(200, "POST", "/main/several/take", `{}`)
			if got := one.ask(200, "GET", "/main/list", ""); !strings.Contains(got, `"club":"Back"`) || one.main.Contest().File != "Cup (2).shi" {
				t.Error(got)
			}
			if got := two.ask(422, "POST", "/main/open", `{"name":"Cup (2).shi"}`); !strings.Contains(got, "HALL-1") {
				t.Error(got)
			}
			if got := two.ask(422, "POST", "/main/open", `{"name":"Cup (2).shi","anyway":true}`); !strings.Contains(got, "runs this") { // never two
				t.Error(got)
			}
		})
	}
}

// The main computer starts again before anyone has taken over: all goes on.
func TestMainComputerIsBack(t *testing.T) {
	pcs := hall(t, "HALL-1", "HALL-2")
	one, two := pcs[0], pcs[1]
	same(one, 1)
	one.stop()
	two.until("alone", func(s several.State) bool { return !s.Up })
	one.start()
	two.until("connected again", func(s several.State) bool { return s.Up && s.File == "Cup.shi" })
	two.ask(200, "POST", "/main/person", `{"index":10,"club":"Again"}`)
	same(one, 1)
	// The connected one starts again: it has its copy and wants the password.
	two.stop()
	two.start()
	two.until("asks", func(s several.State) bool {
		return s.Role == "connected" && !s.Up && s.Why == "password" && s.Copy != 0
	})
	one.stop()
	two.ask(200, "POST", "/main/several/take", `{}`)
	if got := two.ask(200, "GET", "/main/list", ""); !strings.Contains(got, `"club":"Again"`) {
		t.Error(got)
	}
	for _, f := range []string{"connected.json", "this.txt"} {
		if b, _ := os.ReadFile(filepath.Join(two.dir, "others", f)); bytes.Contains(b, []byte("tatami")) {
			t.Error("the password is on the disk")
		}
	}
}

// Another competition on the main computer: the copy has to be of that one.
func TestAnotherCompetition(t *testing.T) {
	pcs := hall(t, "HALL-1", "HALL-2")
	one, two := pcs[0], pcs[1]
	same(one, 1)
	one.ask(200, "POST", "/main/close", `{}`)
	two.until("sees it", func(s several.State) bool { return s.Up && s.File == "" })
	for _, next := range []string{"Second", "Third"} { // the second time without closing first
		one.ask(200, "POST", "/main/new", fmt.Sprintf(`{"name":%q}`, next))
		one.ask(200, "POST", "/main/person", fmt.Sprintf(`{"last":%q}`, next+"person"))
		two.until("follows", func(s several.State) bool { return s.File == next+".shi" && s.Copy != 0 })
		same(one, 1)
	}
	one.ask(200, "POST", "/main/open", `{"name":"Cup.shi"}`) // that they have worked in before
	same(one, 1)
	one.ask(200, "POST", "/main/open", `{"name":"Third.shi"}`)
	same(one, 1)
	if got := one.ask(200, "GET", "/main/list", ""); !strings.Contains(got, "THIRDPERSON") {
		t.Error("not even there", got)
	}
	one.stop()
	two.until("alone", func(s several.State) bool { return !s.Up })
	two.ask(200, "POST", "/main/several/take", `{}`)
	if got := two.ask(200, "GET", "/main/list", ""); !strings.Contains(got, "THIRDPERSON") {
		t.Error(got)
	}
}

// A file that was left behind never wins over the later one, also when the other computer is closed or off.
func TestOldFile(t *testing.T) {
	for _, how := range []string{"closed", "off"} {
		t.Run(how, func(t *testing.T) {
			pcs := hall(t, "HALL-1", "HALL-2")
			one, two := pcs[0], pcs[1]
			same(one, 1)
			one.stop()
			two.until("alone", func(s several.State) bool { return !s.Up })
			two.ask(200, "POST", "/main/several/take", `{}`)
			two.ask(200, "POST", "/main/person", `{"index":10,"club":"Later"}`)
			if how == "off" { // it was seen once, and is off the next time
				one.start()
				one.until("stopped", func(s several.State) bool { return s.Role == "stopped" })
				one.stop()
				two.stop()
			} else {
				two.ask(200, "POST", "/main/close", `{}`)
			}
			one.start()
			one.until("does not open", func(s several.State) bool { return s.Role == "stopped" && s.Other == "HALL-2" })
			if one.main.Contest() != nil {
				t.Fatal("the old file is open")
			}
			if got := one.ask(422, "POST", "/main/open", `{"name":"Cup.shi"}`); !strings.Contains(got, several.Old) {
				t.Error(got)
			}
			if how == "off" {
				two.start()
			} else {
				two.ask(200, "POST", "/main/open", `{"name":"Cup.shi"}`)
			}
			if got := two.ask(200, "GET", "/main/list", ""); !strings.Contains(got, "Later") {
				t.Error("its own later file", got)
			}
			two.stop() // for good
			one.ask(200, "POST", "/main/open", `{"name":"Cup.shi","anyway":true}`)
			if one.main.Contest() == nil {
				t.Error("there is no way out")
			}
			two.start() // now that one is the old one
			two.until("stopped", func(s several.State) bool { return s.Role == "stopped" })
		})
	}
}

// Every address of the main program is either sent on, of this computer, or only for the main computer.
func TestShared(t *testing.T) {
	known := map[string]bool{}
	for p := range ownBusiness {
		known[p] = true
	}
	for p := range mainOnly {
		if known[p] {
			t.Error("both", p)
		}
		known[p] = true
	}
	files, _ := filepath.Glob("*.go")
	route := regexp.MustCompile(`\b(get|set)\("([^"]+)"`)
	found := map[string]bool{}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, m := range route.FindAllStringSubmatch(string(b), -1) {
			found[map[string]string{"get": "GET ", "set": "POST "}[m[1]]+m[2]] = true
		}
	}
	for p := range known {
		if p != "POST delete" && !found[p] {
			t.Error("there is no", p)
		}
	}
}
