// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestImport(t *testing.T) {
	hall, tablet, h := mainPage(t, false)
	for _, p := range strings.Fields("all weights inside person category text json systems") {
		tablet.want(401, "POST", "/main/import/"+p, "{}")
	}
	tablet.want(401, "GET", "/main/import/files?kind=shiai", "")
	tablet.want(401, "GET", "/main/import/json", "")
	read := func(name string) string {
		b, err := os.ReadFile("../shiai/testdata/import/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	other := read("other.shi")
	hall.want(422, "POST", "/main/import/all?name=other.shi", other) // nothing is open
	hall.want(200, "POST", "/main/upload?name=host.shi", read("host.shi"))
	hall.want(200, "POST", "/main/upload?name=other.shi", other)
	hall.want(200, "POST", "/main/open", `{"name":"host.shi"}`)
	if got := hall.want(200, "GET", "/main/import/files?kind=shiai", ""); !strings.Contains(got, "other.shi") || strings.Contains(got, "host.shi") {
		t.Error(got)
	}
	how := func(s string) string { return "&how=" + url.QueryEscape(s) }
	if got := hall.want(200, "POST", "/main/import/all?file=other.shi"+how(`{"look":true}`), ""); !strings.Contains(got, `"n":11`) {
		t.Error(got)
	}
	hall.want(422, "POST", "/main/import/all?file=host.shi", "") // the one that is open
	if got := hall.want(200, "POST", "/main/import/weights?name=x.shi", other); !strings.Contains(got, `"n":3`) {
		t.Error(got)
	}
	if got := hall.want(200, "POST", "/main/import/category?name=x.shi"+how(`{"name":"Extra-60"}`), other); !strings.Contains(got, `"matches":3`) {
		t.Error(got)
	}
	hall.want(422, "POST", "/main/import/category?name=x.shi"+how(`{"name":"Extra-60"}`), other)
	if got := hall.want(200, "GET", "/main/import/files?kind=shiai", ""); strings.Contains(got, "x.shi") || strings.Contains(got, "import") {
		t.Error("kept", got)
	}

	list := read("list.txt")
	got := hall.want(200, "POST", "/main/import/text?name=l.txt"+how(`{"do":"start"}`), list)
	var start struct {
		First string
		How   json.RawMessage
	}
	if err := json.Unmarshal([]byte(got), &start); err != nil || !strings.Contains(string(start.How), `"utf8":true`) || start.First == "" {
		t.Error(got)
	}
	add := `{"do":"add","how":{"columns":[2,1,0,0,0,0,0,0,0,0,0,0,0,0,0,0],"separator":",","quote":"\"","header":true,"utf8":true}}`
	if got := hall.want(200, "POST", "/main/import/text?name=l.txt"+how(add), list); !strings.Contains(got, `"n":4`) {
		t.Error(got)
	}
	if k := h.Settings().Main.Text; k == nil || !k.Header || k.Columns[0] != 2 {
		t.Error("not remembered", k)
	}
	file, _ := json.Marshal(map[string]any{"files": []map[string]string{{"name": "a.json", "text": read("in1.json")}}, "look": true})
	if got := hall.want(200, "POST", "/main/import/json", string(file)); !strings.Contains(got, "Jsonsson Jo") {
		t.Error(got)
	}
	if got := hall.want(200, "GET", "/main/import/json?name=T", ""); !strings.HasPrefix(got, `[{"ix":`) {
		t.Error(got[:50])
	}
}

func TestLoadSystems(t *testing.T) {
	hall, _, _ := mainPage(t, false)
	system, err := os.ReadFile("../shiai/testdata/custom/rr-3.txt")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"files": []any{map[string]any{"name": "rr-3.txt", "data": system, "size": len(system)}}})
	hall.want(422, "POST", "/main/import/systems", string(body)) // nothing is open
	hall.want(200, "POST", "/main/new", `{"name":"T","date":"2027-01-02","mats":1}`)
	if got := hall.want(200, "POST", "/main/import/systems", string(body)); !strings.Contains(got, `"n":1`) || !strings.Contains(got, `"name":"rr-3.svg"`) {
		t.Error(got)
	}
	if got := hall.want(200, "GET", "/main/list", ""); !strings.Contains(got, `{"n":22,"name":"* Customized *"},{"n":22,"table":`) {
		t.Error(got)
	}
}
