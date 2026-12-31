// SPDX-License-Identifier: GPL-3.0-or-later

package results

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"judoshiaigo/internal/shiai"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// keeper has the hundred made-up athletes, and settings that a test can change before anything is written.
func keeper(t *testing.T) (*Keeper, *shiai.Settings) {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	dir := t.TempDir()
	h, err := shiai.NewHost(ctx, filepath.Join(dir, "competitions"), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	ok(t, err)
	t.Cleanup(func() { stop(); _ = h.Stop() })
	_, err = h.Upload("Hundra.shi", strings.NewReader(string(shiai.Example)))
	ok(t, err)
	ok(t, h.Open("Hundra.shi", 2))
	s := &shiai.Settings{}
	return &Keeper{Host: h, Dir: filepath.Join(dir, "results"), Saved: func() shiai.Settings { return *s }}, s
}

func names(t *testing.T, dir string) (list []string) {
	t.Helper()
	all, err := os.ReadDir(dir)
	ok(t, err)
	for _, f := range all {
		list = append(list, f.Name())
	}
	return list
}

func text(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	for _, n := range names(t, dir) {
		if x := filepath.Ext(n); x != ".png" && x != ".pdf" {
			one, err := os.ReadFile(filepath.Join(dir, n))
			ok(t, err)
			b.Write(one)
		}
	}
	return b.String()
}

// Those who are hidden later may not be left in the files of before.
func TestLimitAfterwards(t *testing.T) {
	k, s := keeper(t)
	x := shiai.Site{Statistics: true, Auto: true}
	state, err := k.Make(x, shiai.Look{}, "")
	ok(t, err)
	dir := filepath.Join(k.Dir, "Hundra")
	if state.Dir != dir || state.Made != dir || !state.Auto || state.Files != len(names(t, dir))-1 {
		t.Fatal(state, len(names(t, dir)))
	}
	before := names(t, dir)
	ok(t, os.WriteFile(filepath.Join(dir, "own.txt"), []byte("the organiser's"), 0o600))
	ok(t, os.WriteFile(filepath.Join(dir, "c-99999.txt"), []byte("not ours either"), 0o600))

	c := k.Host.Contest()
	s.Limits = shiai.AgeLimits{Category: 14, Name: 18}
	categories, hidden := c.Hides(s.Limits)
	if categories == 0 || hidden == 0 {
		t.Fatal("nobody is hidden", categories, hidden)
	}
	files, err := c.Site(shiai.Site{Statistics: true, Auto: true, Limits: s.Limits}, shiai.Look{})
	ok(t, err)
	want := []string{listFile, "own.txt", "c-99999.txt"}
	for _, f := range append(files, fixed()...) {
		want = append(want, f.Name)
	}
	state, err = k.Again()
	ok(t, err)
	after := names(t, dir)
	if !slices.Equal(after, sorted(want)) || len(after) >= len(before) {
		t.Error("not the files that were to be there", len(before), len(after), len(want))
	}
	if state.Files == 0 || state.Files >= len(files) {
		t.Error("written again:", state.Files)
	}
	all, year := text(t, dir), time.Now().Year()
	seen := 0
	for _, p := range c.List().People {
		full := p.First + " " + p.Last
		if !slices.ContainsFunc(c.List().Categories, func(k shiai.CatRow) bool { return k.Name == p.Category }) || year-int(p.Year) >= 18 {
			continue
		}
		seen++
		if strings.Contains(all, full) || strings.Contains(all, p.Last+"\n"+p.First) || strings.Contains(all, `"last":"`+p.Last+`","first":"`+p.First) {
			t.Error("still there:", full)
		}
	}
	if seen == 0 {
		t.Error("nobody was looked for")
	}
}

// After the program has been started again it is not known how the pages were made. It says so, and does not say that they are changed.
func TestStartedAgain(t *testing.T) {
	k, s := keeper(t)
	if k.State().Old {
		t.Error("there are no pages yet")
	}
	_, err := k.Make(shiai.Site{}, shiai.Look{}, "")
	ok(t, err)
	if k.State().Old {
		t.Error("these are written again at once")
	}
	k = &Keeper{Host: k.Host, Dir: k.Dir, Saved: k.Saved}
	s.Limits = shiai.AgeLimits{Category: 12}
	if state, err := k.Again(); err != nil || !state.Old || state.Made != "" {
		t.Error("says nothing of the pages from before:", state, err)
	}
	_, err = k.Make(shiai.Site{}, shiai.Look{}, "")
	ok(t, err)
	if k.State().Old || strings.Contains(text(t, filepath.Join(k.Dir, "Hundra")), "U11-30") {
		t.Error("still from before")
	}
}

func TestOnlyWhatChanged(t *testing.T) {
	k, _ := keeper(t)
	_, err := k.Make(shiai.Site{Auto: true}, shiai.Look{}, "")
	ok(t, err)
	if s, err := k.Again(); err != nil || s.Files != 0 {
		t.Error("nothing has changed:", s, err)
	}
	if _, err := k.File("index.html"); err != nil {
		t.Error(err)
	}
	for _, n := range []string{"../../competitions/Hundra.shi", listFile, "", ".", "own.txt"} {
		if _, err := k.File(n); err == nil {
			t.Error("gave", n)
		}
	}
	for _, n := range names(t, filepath.Join(k.Dir, "Hundra")) {
		if strings.HasPrefix(n, unready) {
			t.Error("left behind:", n)
		}
	}
}

func TestFollows(t *testing.T) {
	k, _ := keeper(t)
	go k.Run(t.Context())
	time.Sleep(50 * time.Millisecond) // until it watches
	_, err := k.Make(shiai.Site{Auto: true}, shiai.Look{}, "")
	ok(t, err)
	first, last, category := "Sent", "Anmäld", k.Host.Contest().List().Categories[0].Name
	_, err = k.Host.Contest().Add(shiai.Edit{First: &first, Last: &last, Category: &category})
	ok(t, err)
	file := filepath.Join(k.Dir, "Hundra", "competitors.html")
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if b, _ := os.ReadFile(file); strings.Contains(string(b), "Sent ANMÄLD") {
			break
		}
		if time.Now().After(end) {
			t.Fatal("not written again")
		}
	}
	// Another competition never comes in the same folder.
	ok(t, k.Host.New("Annan", 0))
	if s := k.State(); s.Made != "" || s.Auto || filepath.Base(s.Dir) != "Annan" {
		t.Error(s)
	}
	if _, err := k.File("index.html"); err == nil {
		t.Error("the pages of another competition are shown")
	}
}

func TestFolders(t *testing.T) {
	k, _ := keeper(t)
	for _, dir := range []string{"here", "../x", "/", "./a/../.."} {
		if _, err := k.Make(shiai.Site{}, shiai.Look{}, dir); err == nil {
			t.Error("wrote to", dir)
		}
	}
	// A page of someone else's.
	other := t.TempDir()
	ok(t, os.WriteFile(filepath.Join(other, "index.html"), []byte("mine"), 0o600))
	if _, err := k.Make(shiai.Site{}, shiai.Look{}, other); err == nil || len(names(t, other)) != 1 {
		t.Error("wrote over it", err)
	}
	// Links in the folder that lead out of it are not followed.
	dir, secret := t.TempDir(), filepath.Join(t.TempDir(), "secret")
	ok(t, os.WriteFile(secret, []byte("secret"), 0o600))
	_, err := k.Make(shiai.Site{}, shiai.Look{}, dir)
	ok(t, err)
	ok(t, os.Remove(filepath.Join(dir, "index.html")))
	if err := os.Symlink(secret, filepath.Join(dir, "index.html")); err != nil {
		t.Skip(err)
	}
	if b, err := k.File("index.html"); err == nil {
		t.Error("read outside the folder:", string(b))
	}
	_, err = k.Make(shiai.Site{}, shiai.Look{}, dir)
	ok(t, err)
	if b, _ := os.ReadFile(secret); string(b) != "secret" {
		t.Error("wrote outside the folder")
	}
	// And a list of files that someone has changed takes nothing else away.
	ok(t, os.WriteFile(filepath.Join(dir, listFile), []byte(`{"files":["../`+filepath.Base(filepath.Dir(secret))+`/secret","own/x","`+secret+`"]}`), 0o600))
	_, _ = k.Make(shiai.Site{}, shiai.Look{}, dir)
	if _, err := os.Stat(secret); err != nil {
		t.Error("took away a file outside the folder")
	}
}

func TestRoom(t *testing.T) {
	k, _ := keeper(t)
	k.Room = func() int64 { return 300_000 }
	if _, err := k.Make(shiai.Site{}, shiai.Look{}, ""); err == nil {
		t.Error("no end to it")
	}
	size := int64(0)
	for _, n := range names(t, filepath.Join(k.Dir, "Hundra")) {
		i, err := os.Stat(filepath.Join(k.Dir, "Hundra", n))
		ok(t, err)
		size += i.Size()
	}
	if size > 330_000 {
		t.Error(size)
	}
	k.Room = nil // it goes on where it stopped
	_, err := k.Make(shiai.Site{}, shiai.Look{}, "")
	ok(t, err)
}
