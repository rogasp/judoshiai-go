// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"judoshiaigo/internal/online"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

// deviation D-79: off until it is chosen, behind the same door as the main program, and not there in the trial.
func TestOnline(t *testing.T) {
	asked := 0
	cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { asked++; w.WriteHeader(500) }))
	defer cloud.Close()
	h, _ := weigh.NewHost("")
	s, err := shiai.NewHost(t.Context(), t.TempDir(), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	k, err := online.NewKeeper(s, filepath.Join(t.TempDir(), "online.json"), cloud.URL, "test", func() shiai.Settings { return h.Settings().Main })
	if err != nil {
		t.Fatal(err)
	}
	page := Handler(Options{Host: h, Main: s, Online: k})
	hall, tablet := &asker{t: t, page: page, from: "127.0.0.1", host: "localhost:4390"}, &asker{t: t, page: page, from: "192.168.1.50", host: "192.168.1.2:4390"}
	if got := hall.want(200, "GET", "/main/online", ""); !strings.Contains(got, `"state":"off"`) {
		t.Error(got)
	}
	hall.want(422, "POST", "/main/online", `{"what":"code","email":"a@example.org"}`)
	hall.want(422, "POST", "/main/online/agreement", `{"lang":"sv"}`)
	hall.want(422, "POST", "/main/online/days", `{"club":"x"}`)
	if asked != 0 {
		t.Error("asked the cloud while it was off")
	}
	tablet.want(401, "GET", "/main/online", "")
	for _, p := range []string{"online", "online/agreement", "online/days"} {
		tablet.want(401, "POST", "/main/"+p, "{}")
	}
	trial, _, _ := mainPage(t, true)
	if got := trial.want(200, "GET", "/main/online", ""); !strings.Contains(got, `"demo":true`) {
		t.Error(got)
	}
	if code, _ := trial.ask("POST", "/main/online", `{"what":"code","email":"a@example.org"}`); code < 404 {
		t.Error("the trial can send", code)
	}
}
