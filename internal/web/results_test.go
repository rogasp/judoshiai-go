// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"judoshiaigo/internal/results"
	"judoshiaigo/internal/shiai"
	"judoshiaigo/internal/weigh"
)

func withResults(t *testing.T) (hall, tablet *asker, dir string) {
	t.Helper()
	h, _ := weigh.NewHost("")
	dir = t.TempDir()
	s, err := shiai.NewHost(t.Context(), filepath.Join(dir, "competitions"), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	page := Handler(Options{Host: h, Main: s, Results: &results.Keeper{Host: s, Dir: filepath.Join(dir, "results"), Saved: func() shiai.Settings { return h.Settings().Main }}})
	hall, tablet = &asker{t: t, page: page, from: "127.0.0.1", host: "localhost:4390"}, &asker{t: t, page: page, from: "192.168.1.50", host: "192.168.1.2:4390"}
	hall.want(200, "POST", "/main/upload?name=Cup.shi", string(shiai.Example))
	hall.want(200, "POST", "/main/open", `{"name":"Cup.shi"}`)
	hall.want(200, "POST", "/main/password", `{"password":"tatami 1234"}`)
	return hall, tablet, dir
}

func TestPrints(t *testing.T) {
	hall, tablet, _ := withResults(t)
	for _, p := range []string{"print?kind=sheets", "matches.csv", "site", "results/index.html"} {
		tablet.want(401, "GET", "/main/"+p, "")
	}
	for _, p := range []string{"printed", "site", "limits"} {
		tablet.want(401, "POST", "/main/"+p, "{}")
	}
	for _, kind := range []string{"sheets", "weigh", "medal", "schedule", "cards"} {
		if s := hall.want(200, "GET", "/main/print?kind="+kind, ""); !strings.Contains(s, "<svg") {
			t.Error(kind, "is not a page")
		}
		if s := hall.want(200, "GET", "/main/print?as=pdf&kind="+kind, ""); !strings.HasPrefix(s, "%PDF-") {
			t.Error(kind, "is not a PDF")
		}
	}
	if code, _ := hall.ask("GET", "/main/print?kind=else", ""); code < 400 {
		t.Error("printed something else")
	}
	hall.want(200, "GET", "/main/matches.csv?name=x&unmatched=1", "")
	hall.want(200, "POST", "/main/printed", `{"list":[10001]}`)
}

func TestSite(t *testing.T) {
	hall, tablet, dir := withResults(t)
	tablet.want(200, "POST", "/main/login", `{"password":"tatami 1234"}`)
	hall.want(404, "GET", "/main/results/index.html", "")
	other := t.TempDir()
	to, _ := json.Marshal(filepath.Join(other, "web"))
	tablet.want(422, "POST", "/main/site", `{"dir":`+string(to)+`}`)
	if all, _ := os.ReadDir(other); len(all) != 0 {
		t.Error("a tablet chose the folder")
	}
	tablet.want(422, "POST", "/main/site", `{"links":[{"name":"x","href":"javascript:alert(1)"}]}`)
	if s := tablet.want(200, "POST", "/main/site", `{"statistics":true,"lang":"sv","grade":true}`); strings.Contains(s, dir) || !strings.Contains(s, `"results/Cup"`) {
		t.Error("tells a tablet where the files are:", s)
	}
	if s := tablet.want(200, "GET", "/main/site", ""); strings.Contains(s, dir) || !strings.Contains(s, `"here":false`) {
		t.Error("tells a tablet where the files are:", s)
	}
	if s := tablet.want(200, "GET", "/main/results/index.html", ""); !strings.Contains(s, "Resultat") {
		t.Error("not in Swedish")
	}
	for _, p := range []string{"..%2f..%2fcompetitions%2fCup.shi", "judoshiaigo.json", "%2e%2e", "..%5c..%5cx"} {
		if code, _ := hall.ask("GET", "/main/results/"+p, ""); code == 200 {
			t.Error("gave", p)
		}
	}
	young := hall.want(200, "GET", "/main/results/competitors.html", "")
	hall.want(200, "POST", "/main/limits", `{"category":12,"name":16}`)
	if s := hall.want(200, "GET", "/main/results/competitors.html", ""); len(s) >= len(young) || strings.Contains(s, "U11") {
		t.Error("the young are still there")
	}
	hall.want(200, "POST", "/main/extras", `{"site":true}`)
	hall.want(200, "GET", "/main/results/index1.html", "")
	hall.want(200, "POST", "/main/extras", `{}`)
	hall.want(404, "GET", "/main/results/index1.html", "")
	hall.want(200, "POST", "/main/site", `{"dir":`+string(to)+`}`)
	if _, err := os.Stat(filepath.Join(other, "web", "index.html")); err != nil {
		t.Error(err)
	}
}
