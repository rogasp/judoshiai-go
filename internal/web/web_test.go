// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"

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
	got := string(indexPage(files))
	for _, name := range []string{"weight.js", "weight.css"} {
		if !strings.Contains(got, `"`+name+`?v=`) || strings.Contains(got, `"`+name+`"`) {
			t.Error(name)
		}
	}
}
