// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The disk of the computer in the hall is for those who sit at it. (deviation D-148)
func TestFoldersAreGuarded(t *testing.T) {
	hall, tablet, _ := mainPage(t, false)
	stick := filepath.Join(t.TempDir(), "stick")
	if err := os.Mkdir(stick, 0o700); err != nil {
		t.Fatal(err)
	}
	in, _ := json.Marshal(map[string]any{"dir": stick, "on": true})
	for _, path := range []string{"backup", "folders", "check", "changes"} { // nothing without the password
		tablet.want(401, "GET", "/main/"+path, "")
	}
	hall.want(200, "POST", "/main/new", `{"name":"Cup"}`)
	hall.want(200, "POST", "/main/password", `{"password":"hemligt"}`)
	tablet.want(200, "POST", "/main/login", `{"password":"hemligt"}`)
	tablet.want(403, "GET", "/main/folders", "")
	if got := tablet.want(422, "POST", "/main/backup", string(in)); !strings.Contains(got, "only be changed on the computer itself") {
		t.Error(got)
	}
	hall.want(200, "POST", "/main/backup", string(in))
	if got := hall.want(200, "GET", "/main/backup", ""); !strings.Contains(got, stick) {
		t.Error(got)
	}
	if got := tablet.want(200, "GET", "/main/backup", ""); strings.Contains(got, filepath.Dir(stick)) || !strings.Contains(got, `"dir":"stick"`) {
		t.Error(got)
	}
	if got := hall.want(200, "GET", "/main/folders?at="+filepath.Dir(stick), ""); !strings.Contains(got, `"name":"stick"`) {
		t.Error(got)
	}
	hall, _, _ = mainPage(t, true) // and never in the trial
	hall.want(403, "GET", "/main/folders", "")
	hall.want(422, "POST", "/main/backup", string(in))
}
