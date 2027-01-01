// SPDX-License-Identifier: GPL-3.0-or-later

package online

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"bytes"
	"judoshiaigo/internal/shiai"
)

// standIn takes what CompDesk takes, and remembers it.
type standIn struct {
	*httptest.Server
	mu       sync.Mutex
	has      map[int32]string
	calls    int
	contents int
	last     letter
	down     bool
	tooMuch  int            // contents in one call, 0 for no limit
	bad      map[int32]bool // categories it cannot read
	status   int            // answered instead
	settings Chosen
	hold     chan struct{} // an answer waits for this
	tokens   map[string]int
	noMore   bool // the place and the settings are not taken
}

func newStandIn(t *testing.T) *standIn {
	t.Helper()
	c := &standIn{has: map[int32]string{}, bad: map[int32]bool{}, tokens: map[string]int{}, settings: Chosen{Children: "first", ChildAge: 13, Open: true, URL: "https://live.example.org/a"}}
	c.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		hold := c.hold
		c.mu.Unlock()
		if hold != nil {
			<-hold
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		switch {
		case c.down:
			w.WriteHeader(http.StatusBadGateway)
			return
		case c.status != 0:
			w.WriteHeader(c.status)
			_, _ = fmt.Fprint(w, `{"error":"x"}`)
			return
		}
		c.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]++
		if r.URL.Path == "/api/device/followed/page" {
			var in struct{ Open bool }
			_ = json.NewDecoder(r.Body).Decode(&in)
			c.settings.Open, c.settings.MayOpen = in.Open, !in.Open
			_ = json.NewEncoder(w).Encode(c.settings)
			return
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		var l letter
		var raw map[string]json.RawMessage
		if err := errors.Join(json.Unmarshal(b, &l), json.Unmarshal(b, &raw)); err != nil {
			t.Error(err)
		}
		for _, x := range []string{"classes", "mats", "changed"} {
			if len(raw[x]) == 0 || raw[x][0] != '[' {
				t.Errorf("%s is not a list: %s", x, raw[x])
			}
		}
		if c.noMore && (raw["venue"] != nil || raw["settings"] != nil) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		c.last = l
		c.calls++
		if c.tooMuch > 0 && len(l.Changed) > c.tooMuch {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		digests := map[string]int32{}
		for _, k := range l.Classes {
			digests[k.Digest] = k.Class
		}
		for _, x := range l.Changed {
			if c.bad[digests[x.Digest]] {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			c.contents++
			c.has[digests[x.Digest]] = x.Digest
		}
		missing := []int32{}
		for _, k := range l.Classes {
			if c.has[k.Class] != k.Digest {
				missing = append(missing, k.Class)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"outcome": "saved", "missing": missing, "settings": c.settings})
	}))
	t.Cleanup(c.Close)
	return c
}

func (c *standIn) set(do func()) { c.mu.Lock(); do(); c.mu.Unlock() }

func some(n int, version string) (x shiai.Online) {
	x.Mats = []shiai.OnlineMat{{Mat: 1, Next: []shiai.OnlineNext{}}}
	x.Classes = []shiai.OnlineClass{}
	for i := range n {
		x.Classes = append(x.Classes, shiai.OnlineClass{Class: int32(10000 + i), Digest: fmt.Sprintf("%s-%d", version, i), Content: json.RawMessage(`{}`)})
	}
	return x
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSender(t *testing.T) {
	c, ctx := newStandIn(t), context.Background()
	s := newSender(c.URL, "secret", "1", c.settings)
	ok(t, s.send(ctx, some(120, "a")))
	if len(c.has) != 120 || c.calls != 4 { // the list, then 50, 50 and 20
		t.Fatalf("%d in %d calls", len(c.has), c.calls)
	}
	ok(t, s.send(ctx, some(120, "a")))
	if c.calls != 4 {
		t.Error("nothing new was sent again")
	}
	x := some(120, "a")
	x.Classes[7].Digest = "b"
	ok(t, s.send(ctx, x))
	if c.contents != 121 {
		t.Errorf("%d contents for one change", c.contents-120)
	}
	// After a restart only what is new goes.
	s = newSender(c.URL, "secret", "1", c.settings)
	x.Classes[8].Digest = "b8"
	ok(t, s.send(ctx, x))
	if c.contents != 122 {
		t.Errorf("%d contents after a restart", c.contents-121)
	}
	// Out and back.
	c.down = true
	x.Classes[9].Digest = "b9"
	if s.send(ctx, x) == nil {
		t.Error("nobody was there")
	}
	c.down = false
	ok(t, s.send(ctx, x))
	if c.has[10009] != "b9" || c.contents != 123 {
		t.Error("it did not catch up")
	}
	// Nothing left to show, also that is said.
	ok(t, s.send(ctx, some(0, "a")))
	if len(c.last.Classes) != 0 {
		t.Error("they are still in the list")
	}
}

// deviation D-80
func TestSenderSettings(t *testing.T) {
	c, ctx := newStandIn(t), context.Background()
	x := some(3, "a")
	x.Venue, x.Settings = "Hallen", []shiai.GivenSetting{{Class: 0, Name: "IpponValue", Value: 100}}
	// A CompDesk that does not know of them gets nothing it does not know.
	s := newSender(c.URL, "secret", "1", Chosen{Children: "first", ChildAge: 13, Standard: true})
	c.set(func() { c.noMore = true })
	ok(t, s.send(ctx, x))
	if len(c.has) != 3 || c.last.Venue != nil || c.last.Settings != nil {
		t.Errorf("%+v", c.last)
	}
	// One that does has them before the first round is over.
	c.set(func() { c.noMore, c.settings.Standard = false, true })
	s = newSender(c.URL, "secret", "1", c.settings)
	ok(t, s.send(ctx, x))
	if c.last.Venue == nil || *c.last.Venue != "Hallen" || c.last.Settings == nil || len(*c.last.Settings) != 1 {
		t.Errorf("%+v", c.last)
	}
	calls := c.calls
	ok(t, s.send(ctx, x))
	if c.calls != calls {
		t.Error("sent again with nothing new")
	}
	x.Venue = "Andra hallen"
	ok(t, s.send(ctx, x))
	if c.calls != calls+1 || *c.last.Venue != "Andra hallen" {
		t.Error("a change is not sent")
	}
	// Should it say that it takes them and then not do so, the results still go.
	c.set(func() { c.noMore, c.has = true, map[int32]string{} })
	s = newSender(c.URL, "secret", "1", c.settings)
	y := some(3, "b")
	for range 4 {
		_ = s.send(ctx, y)
	}
	if len(c.has) != 3 || len(s.refused) != 0 {
		t.Errorf("%d categories are there, %d are refused", len(c.has), len(s.refused))
	}
}

func TestLookIsOnlySaidWhenThereIsAChoice(t *testing.T) {
	for _, x := range []struct {
		can        bool
		look, want string
		bad        bool
	}{{false, "", "", false}, {false, "live", "", false}, {false, "standard", "", true}, {true, "", "", false}, {true, "standard", "standard", false}, {true, "live", "live", false}, {true, "x", "", true}} {
		got, err := page{Standard: x.can}.with(map[string]any{}, x.look)
		if look, _ := got["look"].(string); look != x.want || (err != nil) != x.bad {
			t.Errorf("%+v: %v %v", x, got, err)
		}
	}
}

func TestSenderRefused(t *testing.T) {
	c, ctx := newStandIn(t), context.Background()
	c.tooMuch, c.bad = 7, map[int32]bool{10003: true}
	s := newSender(c.URL, "secret", "1", c.settings)
	ok(t, s.send(ctx, some(30, "a")))
	if len(c.has) != 29 || len(s.refused) != 1 {
		t.Fatalf("%d there, %d refused", len(c.has), len(s.refused))
	}
	c.bad = nil
	x := some(30, "a")
	x.Classes[3].Digest = "corrected"
	ok(t, s.send(ctx, x))
	if c.has[10003] != "corrected" || len(s.refused) != 0 {
		t.Error("the corrected one was not sent")
	}
}

func TestSenderOther(t *testing.T) {
	c, ctx := newStandIn(t), context.Background()
	s := newSender(c.URL, "secret", "1", c.settings)
	ok(t, s.send(ctx, some(3, "a")))
	c.has[10001] = "of another program"
	x, before := some(3, "a"), c.contents
	x.Classes[2].Digest = "a match later"
	if err := s.send(ctx, x); !errors.Is(err, errOther) {
		t.Errorf("%v", err)
	}
	if c.has[10001] != "of another program" || c.contents-before > 1 {
		t.Error("it wrote over the other one")
	}
	// The organiser has chosen something else: what was made for the old choice is not sent.
	s = newSender(c.URL, "secret", "1", Chosen{Children: "full", ChildAge: 13})
	c.has, before = map[int32]string{}, c.contents
	if err := s.send(ctx, some(3, "whole names")); !errors.Is(err, errChosen) || c.contents != before {
		t.Errorf("%v, %d sent", err, c.contents-before)
	}
}

type hallOf struct {
	*Keeper
	host     *shiai.Host
	settings *shiai.Settings
	mu       *sync.Mutex
}

func hallWith(t *testing.T, dir, cloud string) hallOf {
	t.Helper()
	host, err := shiai.NewHost(t.Context(), filepath.Join(dir, "competitions"), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	ok(t, err)
	t.Cleanup(func() { _ = host.Stop() })
	h := hallOf{host: host, settings: &shiai.Settings{Extra: shiai.Extras{Online: true}}, mu: &sync.Mutex{}}
	h.Keeper, err = NewKeeper(host, filepath.Join(dir, "online.json"), cloud, "1", func() shiai.Settings { h.mu.Lock(); defer h.mu.Unlock(); return *h.settings })
	ok(t, err)
	return h
}

func (h hallOf) tied(t *testing.T, token string) {
	t.Helper()
	h.Keeper.mu.Lock()
	defer h.Keeper.mu.Unlock()
	h.look()
	c := h.contest
	name, date := c.Same()
	ok(t, h.put(pairing{Cloud: h.Cloud, Token: token, Event: "e", File: c.File, Name: name, Date: date, Chosen: Chosen{Children: "first", ChildAge: 13, Open: true}}))
}

func (h hallOf) is(t *testing.T, state string) {
	t.Helper()
	h.round(t.Context())
	if got := h.State().State; got != state {
		t.Fatalf("%s, not %s", got, state)
	}
}

func TestKeeper(t *testing.T) {
	c, dir := newStandIn(t), t.TempDir()
	h := hallWith(t, dir, c.URL)
	h.is(t, "no-competition")
	for _, name := range []string{"a.shi", "b.shi"} {
		_, err := h.host.Upload(name, bytes.NewReader(shiai.Example))
		ok(t, err)
	}
	ok(t, h.host.Open("a.shi", 2))
	_, _, err := h.host.Contest().DrawCategories(nil)
	ok(t, err)
	h.is(t, "not-paired")
	h.settings.Extra.Online = false
	h.tied(t, "secret")
	h.is(t, "off")
	if c.calls != 0 {
		t.Fatal("something was sent")
	}
	h.settings.Extra.Online = true
	h.is(t, "online")
	n := len(c.has)
	if s := h.State(); n == 0 || s.All == 0 || s.Waiting != 0 || !s.Open {
		t.Fatalf("%d, %+v", n, s)
	}
	info, err := os.Stat(filepath.Join(dir, "online.json"))
	ok(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("anyone can read it: %v", info.Mode())
	}
	b, err := json.Marshal(h.State())
	ok(t, err)
	if strings.Contains(string(b), "secret") {
		t.Error("the page gets the token")
	}
	// Another file is never sent to the same place, and the first is known again.
	ok(t, h.host.Open("b.shi", 2))
	h.is(t, "not-paired")
	ok(t, h.host.Open("a.shi", 2))
	h.is(t, "online")
	// A new name while it is open is a corrected one. In a file that comes back it is a question.
	_, err = h.host.Contest().SetProperties(nil, map[string]string{"Competition": "Corrected"})
	ok(t, err)
	h.is(t, "online")
	ok(t, h.host.Open("b.shi", 2))
	h.is(t, "not-paired")
	h.Keeper.mu.Lock()
	h.ties[0].Name = "Last year"
	h.Keeper.mu.Unlock()
	ok(t, h.host.Open("a.shi", 2))
	h.is(t, "other")
	calls := c.calls
	h.is(t, "other")
	if c.calls != calls {
		t.Error("sent before the question was answered")
	}
	ok(t, h.Do(t.Context(), Ask{What: "same"}))
	h.is(t, "online")
	// Restart without internet.
	c.set(func() { c.down = true })
	h = hallWith(t, dir, c.URL)
	ok(t, h.host.Open("a.shi", 2))
	h.is(t, "offline")
	c.set(func() { c.down = false })
	h.is(t, "online")
	// Closed and opened again by the computer itself, nobody signed in.
	ok(t, h.Do(t.Context(), Ask{What: "close"}))
	if s := h.State(); s.Open || !s.MayOpen {
		t.Errorf("%+v", s)
	}
	ok(t, h.Do(t.Context(), Ask{What: "open"}))
	if !h.State().Open {
		t.Error("closed")
	}
	if err := h.Do(t.Context(), Ask{What: "children", Children: "full"}); err == nil || err.Error() != errSignIn.Error() {
		t.Errorf("%v", err)
	}
	// Another program takes over.
	c.set(func() { c.has[10000], c.has[10001] = "x", "x" })
	h.host.Contest() // nothing new here
	h.sender.last = ""
	h.is(t, "stopped")
	h.is(t, "stopped")
	ok(t, h.Do(t.Context(), Ask{What: "take"}))
	h.is(t, "online")
	c.set(func() { c.status = 401 })
	h.sender.last = ""
	h.is(t, "ended")
}

// The file is changed while an answer is on its way: that answer is not for the new one.
func TestSwitchMeanwhile(t *testing.T) {
	c, dir := newStandIn(t), t.TempDir()
	h := hallWith(t, dir, c.URL)
	for _, name := range []string{"a.shi", "b.shi"} {
		_, err := h.host.Upload(name, bytes.NewReader(shiai.Example))
		ok(t, err)
		ok(t, h.host.Open(name, 2))
		h.tied(t, name)
	}
	hold := make(chan struct{})
	c.set(func() { c.hold = hold; c.settings.Children = "none" })
	done := make(chan struct{})
	go func() { h.round(t.Context()); close(done) }()
	time.Sleep(50 * time.Millisecond)
	ok(t, h.host.Open("a.shi", 2))
	h.State()
	close(hold)
	<-done
	h.Keeper.mu.Lock()
	defer h.Keeper.mu.Unlock()
	for _, p := range h.ties {
		if p.Chosen.Children != "first" {
			t.Errorf("%s got the choice of the other", p.File)
		}
	}
}

func TestLogHasNoSecrets(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	dir := t.TempDir()
	ok(t, os.WriteFile(filepath.Join(dir, "online.json"), []byte(`[{"token":"secret"`), 0o600))
	h := hallWith(t, dir, "http://127.0.0.1:1")
	if len(h.ties) != 0 || strings.Contains(out.String(), "secret") {
		t.Error(out.String())
	}
	_, err := call(t.Context(), "http://127.0.0.1:1", "GET", "/x?code=secret", bearer("secret"), nil, nil)
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Error(err)
	}
}

func TestAddress(t *testing.T) {
	for in, good := range map[string]bool{Production: true, "https://compdesk.app/x": true, "http://127.0.0.1:4320": true, "http://localhost:1": true, "http://compdesk.app": false, "ftp://localhost": false, "": false, "https://a:b@compdesk.app": false, "http://127.0.0.1.example.org": false} {
		if _, err := Address(in); (err == nil) != good {
			t.Errorf("%s: %v", in, err)
		}
	}
	if link("javascript:alert(1)") != "" || link("https://live.compdesk.app/a") == "" {
		t.Error("link")
	}
}
