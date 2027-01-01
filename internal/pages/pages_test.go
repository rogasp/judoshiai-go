// SPDX-License-Identifier: GPL-3.0-or-later

package pages

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	secret = "a-secret-that-is-only-for-this-test-0123"
	key    = "abcdefghijklmnopqrstuvwx"
)

// inside is CompDesk.
type inside struct {
	mu    sync.Mutex
	down  bool
	slow  time.Duration
	open  bool
	moved string
	name  string // of one athlete
	n     int    // versions
	asks  atomic.Int32
	big   int // categories
}

func (x *inside) set(do func()) { x.mu.Lock(); x.n++; do(); x.mu.Unlock() }

func (x *inside) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	x.asks.Add(1)
	x.mu.Lock()
	defer x.mu.Unlock()
	time.Sleep(x.slow)
	slug, is := strings.CutPrefix(r.URL.Path, "/api/standard-pages/")
	switch {
	case x.down:
		w.WriteHeader(500)
	case r.Header.Get("Authorization") != "Bearer "+secret:
		w.WriteHeader(401)
	case !is || !strings.HasPrefix(slug, "cup") || !x.open && r.Header.Get("X-Preview-Key") != key:
		w.WriteHeader(404)
	case x.moved != "":
		fmt.Fprintf(w, `{"moved":%q}`, x.moved)
	case r.URL.Query().Get("has") == fmt.Sprint(x.n):
		fmt.Fprintf(w, `{"version":"%d","same":true}`, x.n)
	default:
		_ = json.NewEncoder(w).Encode(x.whole())
	}
}

func (x *inside) whole() map[string]any {
	score, classes := map[string]int{"ippon": 1}, []any{}
	for k := range max(x.big, 1) {
		at := k * 10
		person := func(n int, name string) map[string]any {
			return map[string]any{"id": 10 + at + n, "first": "Kim", "last": name, "club": "Klubb"}
		}
		match := func(n, a, b int, winner any) map[string]any {
			return map[string]any{"number": n, "first": 10 + at + a, "second": 10 + at + b, "winner": winner, "points": 10, "firstScore": score, "secondScore": map[string]int{}, "seconds": 61}
		}
		name := "U15-50"
		if k > 0 {
			name = fmt.Sprintf("K%d", k)
		}
		classes = append(classes, map[string]any{"class": 10001 + k, "name": name, "mat": 1, "system": 1, "table": 0, "count": 3,
			"athletes": []any{person(1, x.name), person(2, "Berg"), person(3, "Dal")}, "matches": []any{match(1, 1, 2, 1), match(2, 1, 3, 1), match(3, 2, 3, nil)}, "places": []any{}})
	}
	return map[string]any{"version": fmt.Sprint(x.n), "event": map[string]any{"name": "Cupen", "startsOn": "2027-01-31"}, "venue": "Hallen", "settings": []any{},
		"show": map[string]bool{"mats": true, "tree": true, "results": true}, "mats": []any{map[string]any{"mat": 1, "next": []any{map[string]int{"class": 10001, "number": 3}}}}, "classes": classes}
}

type visitor struct {
	t  *testing.T
	at string
}

func (v visitor) get(path string, head ...string) (*http.Response, string) {
	v.t.Helper()
	r, _ := http.NewRequest("GET", v.at+path, nil)
	for i := 0; i < len(head); i += 2 {
		r.Header.Set(head[i], head[i+1])
	}
	res, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		v.t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		v.t.Fatal(err)
	}
	return res, string(b)
}

func begin(t *testing.T, x *inside, memory int64) (visitor, *server) {
	t.Helper()
	c := httptest.NewServer(x)
	t.Cleanup(c.Close)
	h, err := New(c.URL, secret, memory)
	if err != nil {
		t.Fatal(err)
	}
	o := httptest.NewServer(h)
	t.Cleanup(o.Close)
	return visitor{t, o.URL}, h.(*server)
}

func (v visitor) until(what string, done func() bool) {
	v.t.Helper()
	for end := time.Now().Add(3 * time.Second); !done(); time.Sleep(30 * time.Millisecond) {
		if time.Now().After(end) {
			v.t.Fatalf("not within three seconds: %s", what)
		}
	}
}

const sheet = "/cup/5531352d3530"

func TestPages(t *testing.T) {
	x := &inside{open: true, name: "Alm"}
	v, _ := begin(t, x, 64<<20)
	if r, _ := v.get("/cup"); r.StatusCode != 302 || r.Header.Get("Location") != "/cup/" {
		t.Error(r.StatusCode, r.Header)
	}
	r, s := v.get("/cup/", "Accept-Language", "sv-SE,sv;q=0.9,en;q=0.8")
	if r.StatusCode != 200 || !strings.Contains(s, "Cupen") || !strings.Contains(s, "Hallen") || !strings.Contains(s, "Tävlande") || strings.Contains(s, "coach.html") {
		t.Error(r.StatusCode, s)
	}
	for name, want := range map[string]string{"X-Robots-Tag": "noindex, nofollow", "X-Frame-Options": "DENY", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer", "Cache-Control": "private, no-cache", "Vary": "Accept-Language, Accept-Encoding"} {
		if got := r.Header.Get(name); got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
	if csp := r.Header.Get("Content-Security-Policy"); strings.Contains(csp, "unsafe-eval") || !strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "default-src 'none'") {
		t.Error(csp)
	}
	if r.Header.Get("Set-Cookie") != "" {
		t.Error("a cookie")
	}
	if r, s := v.get(sheet + ".html"); r.StatusCode != 200 || !strings.Contains(s, "<area") {
		t.Error("no sheet")
	}
	r, s = v.get(sheet + ".png")
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "image/png" || !strings.HasPrefix(s, "\x89PNG") {
		t.Error("no picture")
	}
	if r, _ := v.get(sheet+".png", "If-None-Match", r.Header.Get("ETag")); r.StatusCode != 304 {
		t.Error("the picture is sent again")
	}
	if r, s := v.get("/cup/style.css"); r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/css") || s == "" {
		t.Error("no style")
	}
	// Every link in every page leads somewhere.
	seen, todo := map[string]bool{}, []string{"index.html"}
	for len(todo) > 0 {
		name := todo[0]
		if todo = todo[1:]; seen[name] {
			continue
		}
		seen[name] = true
		r, s := v.get("/cup/" + name)
		if r.StatusCode != 200 {
			t.Errorf("%s: %d", name, r.StatusCode)
		}
		if strings.HasSuffix(name, ".html") {
			for _, m := range regexp.MustCompile(`(?:href|src)=["']([^"':]+)["']`).FindAllStringSubmatch(s, -1) {
				todo = append(todo, m[1])
			}
		}
	}
	if len(seen) < 12 {
		t.Error("only", len(seen))
	}
}

func TestStrange(t *testing.T) {
	x := &inside{open: true, name: "Alm"}
	v, _ := begin(t, x, 64<<20)
	for _, p := range []string{"/", "/nothing/", "/cup/nothing.html", "/cup/coach.html", "/cup/c-11.txt", "/cup/../../etc/passwd", "/cup/%2e%2e/x", "/CUP/", "//example.org/", "/cup//example.org", "/cup/a/b.html", "/%0d%0aX:y/", "/cup/" + key + "/x/y"} {
		if r, s := v.get(p); r.StatusCode != 404 || r.Header.Get("Location") != "" || !strings.Contains(s, "Sidan finns inte") {
			t.Errorf("%s: %d %s", p, r.StatusCode, r.Header.Get("Location"))
		}
	}
	if r, _ := v.get("/cup/index.html?preview=" + key); r.StatusCode != 200 {
		t.Error("a question makes a difference")
	}
	res, err := http.Post(v.at+"/cup/", "text/plain", nil)
	if err != nil || res.StatusCode != 405 {
		t.Error("something can be posted")
	}
	for _, bad := range [][2]string{{"", secret}, {"file:///x", secret}, {"http://a/b", secret}, {"http://a", "short"}} {
		if _, err := New(bad[0], bad[1], 1); err == nil {
			t.Error("taken:", bad)
		}
	}
}

func TestChanges(t *testing.T) {
	x := &inside{open: true, name: "Alm"}
	v, _ := begin(t, x, 64<<20)
	page := func(path string) string { _, s := v.get(path); return s }
	if !strings.Contains(page("/cup/competitors.html"), "Alm") {
		t.Fatal("no name")
	}
	_, before := v.get(sheet + ".png")
	x.set(func() { x.name = "" }) // hidden
	v.until("the name is gone", func() bool { return !strings.Contains(page("/cup/competitors.html"), "Alm") })
	if _, after := v.get(sheet + ".png"); after == before {
		t.Error("the name is still in the picture")
	}
	status := func(path string) int { r, _ := v.get(path); return r.StatusCode }
	x.set(func() { x.open = false })
	v.until("closed", func() bool { return status("/cup/") == 404 })
	if status(sheet+".png") != 404 || status("/cup/competitors.html") != 404 {
		t.Error("something is still there")
	}
	x.set(func() { x.open = true })
	v.until("open", func() bool { return status("/cup/") == 200 })

	x.set(func() { x.moved = "https://live.example.org/cup" })
	v.until("moved", func() bool {
		r, _ := v.get("/cup/11.html")
		return r.StatusCode == 302 && r.Header.Get("Location") == "https://live.example.org/cup" && r.Header.Get("Cache-Control") == "no-store"
	})
	x.set(func() { x.moved = "" })
	time.Sleep(2 * justNow)
	if status("/cup/") != 200 {
		t.Error("sent away although the look has been changed back")
	}
	x.set(func() { x.moved = "javascript:alert(1)" })
	time.Sleep(lookAgain + 50*time.Millisecond)
	if r, _ := v.get("/cup/"); r.Header.Get("Location") != "" {
		t.Error("sent to", r.Header.Get("Location"))
	}
}

func TestPreview(t *testing.T) {
	x := &inside{name: "Alm"}
	v, _ := begin(t, x, 64<<20)
	if r, _ := v.get("/cup/"); r.StatusCode != 404 {
		t.Error("it is open")
	}
	for _, p := range []string{"/cup?preview=" + key, "/cup/?preview=" + key} {
		if r, _ := v.get(p); r.StatusCode != 302 || r.Header.Get("Location") != "/cup/"+key+"/" {
			t.Error(p, r.StatusCode, r.Header.Get("Location"))
		}
	}
	r, s := v.get("/cup/" + key + "/")
	if r.StatusCode != 200 || !strings.Contains(s, "Cupen") || r.Header.Get("Cache-Control") != "no-store" {
		t.Error(r.StatusCode, r.Header)
	}
	if r, _ := v.get("/cup/" + key + "/competitors.html"); r.StatusCode != 200 {
		t.Error(r.StatusCode)
	}
	if r, _ := v.get("/cup/" + strings.ToUpper(key) + "/"); r.StatusCode != 404 {
		t.Error("another key opens it")
	}
	if r, _ := v.get("/cup/"); r.StatusCode != 404 {
		t.Error("it is open for all")
	}
}

func TestNoContact(t *testing.T) {
	x := &inside{open: true, name: "Alm"}
	v, s := begin(t, x, 64<<20)
	v.get("/cup/")
	x.set(func() { x.down = true })
	time.Sleep(lookAgain + 50*time.Millisecond)
	if r, _ := v.get("/cup/"); r.StatusCode != 200 {
		t.Error("gone at once:", r.StatusCode)
	}
	s.store.now = func() time.Time { return time.Now().Add(stillGood + time.Second) }
	if r, b := v.get("/cup/"); r.StatusCode != 503 || r.Header.Get("Retry-After") == "" || strings.Contains(b, "Cupen") {
		t.Error("old names are shown:", r.StatusCode)
	}
	x.set(func() { x.down = false })
	s.store.now = func() time.Time { return time.Now().Add(stillGood + 3*time.Second) }
	if r, _ := v.get("/cup/"); r.StatusCode != 200 {
		t.Error("it does not come back:", r.StatusCode)
	}
}

// A thousand visitors at once are one question to CompDesk each second, and no more memory than allowed is used.
func TestMany(t *testing.T) {
	x := &inside{open: true, name: "Alm", big: 12}
	v, s := begin(t, x, 16<<20)
	var wait sync.WaitGroup
	start := time.Now()
	for i := range 1000 {
		wait.Go(func() {
			path := fmt.Sprintf("/cup%d/", i%20)
			if i%3 == 0 {
				path += "5531352d3530.png"
			}
			if r, _ := v.get(path); r.StatusCode != 200 {
				t.Errorf("%s: %d", path, r.StatusCode)
			}
		})
	}
	wait.Wait()
	if n, most := x.asks.Load(), int32(20*(2+time.Since(start)/lookAgain)*3); n > most {
		t.Errorf("%d questions", n)
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	sum := int64(0)
	for _, c := range s.store.known {
		sum += c.size
	}
	if sum != s.store.used {
		t.Errorf("%d bytes are counted, and %d are used", s.store.used, sum)
	}
	if s.store.used > s.store.most+sum/int64(max(len(s.store.known), 1))*2 || s.store.pictures.used > s.store.pictures.most {
		t.Errorf("%d and %d bytes of %d", s.store.used, s.store.pictures.used, s.store.most)
	}
}

// What was forgotten to make room cannot be made again while CompDesk is away.
func TestForgottenAndNoContact(t *testing.T) {
	x := &inside{open: true, name: "Alm"}
	v, s := begin(t, x, 16<<20)
	v.get("/cup/")
	s.store.mu.Lock()
	most := s.store.most
	s.store.most = 1
	s.store.mu.Unlock()
	v.get("/cup2/") // takes the room of the first
	s.store.mu.Lock()
	s.store.most = most
	s.store.mu.Unlock()
	x.set(func() { x.down = true })
	if r, _ := v.get("/cup/"); r.StatusCode != 503 {
		t.Error(r.StatusCode)
	}
	x.set(func() { x.down = false })
	time.Sleep(lookAgain + 50*time.Millisecond)
	if r, _ := v.get("/cup/"); r.StatusCode != 200 {
		t.Error(r.StatusCode)
	}
}

// Every language has pages of its own, but one competition does not take all the room.
func TestAllLanguages(t *testing.T) {
	x := &inside{open: true, name: "Alm", big: 90}
	v, s := begin(t, x, 16<<20)
	for range 2 {
		for _, lang := range strings.Fields("fi sv en es et uk is nb pl sk nl cs de da he fr fa") {
			if r, _ := v.get("/cup/competitors.html", "Accept-Language", lang); r.StatusCode != 200 {
				t.Error(lang, r.StatusCode)
			}
			if s.store.used > s.store.most {
				t.Fatalf("%s: %d bytes of %d", lang, s.store.used, s.store.most)
			}
		}
	}
}

// Whoever tries addresses does not fill the memory.
func TestUnknown(t *testing.T) {
	x := &inside{open: true, name: "Alm"}
	v, s := begin(t, x, 16<<20)
	v.get("/cup/")
	var wait sync.WaitGroup
	for i := range 8 {
		wait.Go(func() {
			for n := range 400 {
				v.get(fmt.Sprintf("/x%d-%d/", i, n))
			}
		})
	}
	wait.Wait()
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if n := len(s.store.known); n > mostKnown {
		t.Error(n)
	}
}
