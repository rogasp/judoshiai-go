// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"judoshiaigo/internal/weigh"
)

// A port is opened from a web page: only on the computer itself, or with a password, and only a port (deviation D-110, D-112).
func TestSerialIsGuarded(t *testing.T) {
	const at, port = `{"station":"aaaaaaaaaaaaaaaa","used":true,"baud":1,"kind":0,"device":"`, `/dev/ttyUSB97"`
	ask := func(o Options, body, from string) int {
		r, w := httptest.NewRequest("POST", "http://localhost/serial", strings.NewReader(body)), httptest.NewRecorder()
		r.Header.Set("Content-Type", "application/json")
		r.RemoteAddr = from
		Handler(o).ServeHTTP(w, r)
		return w.Code
	}
	h, _ := weigh.NewHost("")
	hall, demo := Options{Host: h}, Options{Host: h, Demo: true}
	const here, there = "127.0.0.1:5000", "192.168.1.77:5000"
	if ask(hall, at+port+`}`, there) != 422 || ask(hall, at+port+`,"password":"x"}`, there) != 422 {
		t.Error("another device, and there is no password")
	}
	if ask(demo, at+port+`}`, here) != 422 {
		t.Error("the demo is on the net")
	}
	for _, name := range []string{"/etc/passwd", "/dev/sda", "/dev/ttyUSB0/../sda", `\\\\server\\share`, ""} {
		if ask(hall, at+name+`"}`, here) != 422 {
			t.Error(name)
		}
	}
	if ask(hall, at+port+`}`, here) != 200 {
		t.Error("on the computer itself")
	}
	_ = h.Change(func(s *weigh.Settings) error { s.Password = weigh.PasswordSum("secret"); return nil })
	if ask(hall, at+port+`}`, there) != 422 || ask(hall, at+port+`,"password":"guess"}`, there) != 422 {
		t.Error("the wrong password")
	}
	if ask(hall, at+port+`,"password":"secret"}`, there) != 200 || ask(hall, at+port+`}`, there) != 200 {
		t.Error("the password, once")
	}
}
