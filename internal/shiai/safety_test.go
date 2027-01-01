// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"judoshiaigo/internal/wire"
)

func within(t *testing.T, what string, is func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !is(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("never: " + what)
		}
	}
}

// hall is a program with the made-up competition open.
func hall(t *testing.T, dir string) (*Host, string) {
	t.Helper()
	h := newHost(t, dir)
	name := "Prov.shi"
	if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
		_, err = h.Upload(name, bytes.NewReader(Example))
		ok(t, err)
	}
	ok(t, h.Open(name, drawSwedish))
	return h, name
}

func TestBackups(t *testing.T) {
	was := tryAgain
	tryAgain = 50 * time.Millisecond
	t.Cleanup(func() { tryAgain = was })
	dir, stick := t.TempDir(), filepath.Join(t.TempDir(), "stick")
	ok(t, os.Mkdir(stick, 0o700))
	theirs := filepath.Join(stick, "shiai_20200101_000000.shi") // from a real JudoShiai in the same folder
	ok(t, os.WriteFile(theirs, []byte("x"), 0o600))
	h, _ := hall(t, dir)
	c := h.Contest()
	var second atomic.Int64 // each copy has a second of its own
	h.copies.now = func() time.Time { return time.Unix(1798800000+second.Add(1), 0) }
	count := func() int {
		all, err := os.ReadDir(stick)
		if err != nil {
			return -1
		}
		for _, f := range all {
			if strings.HasSuffix(f.Name(), ".tmp") { // never for long
				return -2
			}
		}
		return len(all) - 1
	}
	said(t, h.SetCopies(Source{}, "stick", true), "The whole path")
	said(t, h.SetCopies(Source{}, stick+"x", true), "There is no such folder")
	if h.Copies().On {
		t.Error("on")
	}
	ok(t, h.SetCopies(Source{}, stick, true))
	within(t, "the first copy", func() bool { return h.Copies().Last > 0 && count() == 1 })
	who := c.data.People[0].Index
	for i := range 20 {
		_, err := c.By(Source{}).weighTest(who, int32(30000+i*10))
		ok(t, err)
		last := h.Copies().File
		within(t, "one more copy", func() bool { return h.Copies().File != last })
	}
	within(t, "fifteen of ours", func() bool { return count() == 15 })
	if _, err := os.Stat(theirs); err != nil {
		t.Error("someone else's copy is gone")
	}
	s, err := OpenFile(filepath.Join(stick, h.Copies().File))
	ok(t, err)
	d, err := s.Load()
	ok(t, err)
	if d.People[0].Weight != 30190 {
		t.Error("the copy is not the last one", d.People[0].Weight)
	}
	_ = s.Close()

	// What the original does not copy either.
	last := h.Copies()
	_, _, err = c.DrawCategories(nil)
	ok(t, err)
	time.Sleep(4 * tryAgain)
	if h.Copies() != last {
		t.Error("a drawing makes a copy")
	}

	// The stick is pulled out.
	ok(t, os.Rename(stick, stick+"-out"))
	_, err = c.weighTest(who, 31000)
	ok(t, err)
	within(t, "the warning", func() bool { return h.View().Bad != "" })
	if _, err := os.Stat(stick); err == nil {
		t.Error("the folder was made on the computer's own disk")
	}
	time.Sleep(4 * tryAgain)
	ok(t, os.Rename(stick+"-out", stick))
	within(t, "it goes on by itself", func() bool { return h.View().Bad == "" && count() == 15 })
	n := 0
	for _, l := range h.Log() {
		if strings.HasPrefix(l.Text, "Cannot save the backup") {
			n++
		}
	}
	if n != 1 {
		t.Error("told", n, "times")
	}

	// It is not forgotten when the program is started again. The one who closes gets the last change too.
	_, err = c.weighTest(who, 32000)
	ok(t, err)
	ok(t, h.Stop())
	h, _ = hall(t, dir)
	h.copies.now = func() time.Time { return time.Unix(1798800000+second.Add(1), 0) }
	if s := h.Copies(); !s.On || s.Dir != stick {
		t.Fatal(s)
	}
	_, err = h.Contest().weighTest(who, 33000)
	ok(t, err)
	within(t, "a copy after the start", func() bool { return h.Copies().Last > 0 && count() == 15 })
	ok(t, h.SetCopies(Source{}, "", false))
	if s := h.Copies(); s.On || s.Dir != stick {
		t.Error(s)
	}
}

// weighTest is a weight from a scale.
func (c *Contest) weighTest(index, weight int32) (wire.EditCompetitor, error) {
	return c.weighed(index, weight, 0)
}

func TestACopyInTheMiddle(t *testing.T) { // the lock is free while a slow stick is written to
	dir := t.TempDir()
	ok(t, whole(filepath.Join(dir, "a"), []byte("one")))
	ok(t, whole(filepath.Join(dir, "a"), []byte("two")))
	b, err := os.ReadFile(filepath.Join(dir, "a"))
	ok(t, err)
	all, _ := os.ReadDir(dir)
	if string(b) != "two" || len(all) != 1 {
		t.Error(string(b), all)
	}
}

func TestLogFile(t *testing.T) {
	dir := t.TempDir()
	h, _ := hall(t, dir)
	h.Contest().log(logWarning, 2, "Three-way tie detected!|Łódź-60")
	ok(t, h.Close())
	b, err := os.ReadFile(filepath.Join(dir, "Prov.log"))
	ok(t, err)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 {
		t.Fatal(lines)
	}
	for i, want := range []string{" 1   Tournament Prov.shi", " 2 2 Three-way tie detected!: Łódź-60", " 1   Closed: Prov.shi"} {
		if got := lines[i][len(time.DateTime):]; got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

func TestEverythingIsLogged(t *testing.T) {
	dir := t.TempDir()
	h, name := hall(t, dir)
	on := false
	h.Extra = func() Extras { return Extras{Log: on} }
	h.Again()
	c := h.Contest().By(Source{App: AppMain, From: "192.168.1.14"})
	p := c.data.People[0]
	group := int32(2)
	ok(t, c.EditCategory(c.data.Categories[1].Index, CategoryEdit{Group: &group}))
	if _, err := os.Stat(filepath.Join(dir, "Prov.changes.jsonl")); err == nil {
		t.Fatal("written while it is off")
	}
	on = true
	h.Again()
	n := 0
	news := func(want ...string) []Entry {
		t.Helper()
		list := h.Changes(h.allGen, n).List
		n += len(list)
		got := []string{}
		for _, e := range list {
			got = append(got, strings.Join([]string{e.App, e.From, e.Kind, e.About, e.What, e.Was, e.Now}, "|"))
		}
		if !slices.Equal(got, want) {
			t.Errorf("have\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
		}
		return list
	}
	const me = AppMain + "|192.168.1.14|"
	// At the scale.
	_, err := c.By(Source{App: AppScale}).weighTest(p.Index, 41230)
	ok(t, err)
	e := news(AppScale + "||Weight|" + p.Category + "|Weight|" + kilos(p.Weight) + "|41.23")
	if !slices.Equal(e[0].Who, []int32{p.Index}) || e[0].Name == "" {
		t.Error(e)
	}
	// A property and someone who is removed. The first time, what the file did not have is written there too.
	_, err = c.SetProperties(nil, map[string]string{"Place": ""})
	ok(t, err)
	n = h.Changes(0, 0).N
	_, err = c.SetProperties(nil, map[string]string{"Place": "Provhallen"})
	ok(t, err)
	news(me + "Settings||Place|" + "|Provhallen")
	last := c.data.People[len(c.data.People)-1]
	_, _, err = c.Remove([]int32{last.Index})
	ok(t, err)
	news(me + "Competitor|" + last.Category + "|removed||")
	// The drawing is one line for each category, and a match one line.
	var cat Category
	for _, k := range c.data.Categories {
		if len(c.book().members(k.Name)) == 3 {
			cat = k
		}
	}
	_, _, err = c.DrawCategories([]int32{cat.Index})
	ok(t, err)
	news(me + "Drawing|" + cat.Name + "|drawn||")
	var f fight
	for _, m := range c.data.fights {
		if m.category == cat.Index && m.blue > realPerson && m.white > realPerson {
			f = m
			break
		}
	}
	ok(t, c.By(Source{App: appClock, From: "192.168.1.31"}).Result(Ended{Category: f.category, Number: f.number, BlueScore: 0x10000, Seconds: 65}))
	list := h.Changes(h.allGen, n).List
	n += len(list)
	if len(list) != 1 || list[0].Kind != kindResult || list[0].App != appClock || !strings.HasPrefix(list[0].Now, "10-0, 1") || !strings.HasSuffix(list[0].Now, "1:05") {
		t.Errorf("%+v", list)
	}
	// It is there when the program is started again.
	ok(t, h.Close())
	ok(t, h.Open(name, drawSwedish))
	all := h.Changes(0, 0)
	if all.N != n {
		t.Error(all.N, "of", n)
	}

	// Who is deleted for good is forgotten here too, also when the log is off by then.
	on = false
	h.Again()
	b, _ := os.ReadFile(filepath.Join(dir, "Prov.changes.jsonl"))
	if !bytes.Contains(b, []byte(last.Last)) {
		t.Fatal("never there")
	}
	_, err = h.Contest().DeleteRemoved()
	ok(t, err)
	b, _ = os.ReadFile(filepath.Join(dir, "Prov.changes.jsonl"))
	if bytes.Contains(b, []byte(last.Last)) || !bytes.Contains(b, []byte(p.Last)) {
		t.Error("the wrong names are gone")
	}
	for l := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		if json.Unmarshal([]byte(l), &Entry{}) != nil {
			t.Error(l)
		}
	}
}

// Our own screens all send from this computer, others from theirs.
func TestWhoSent(t *testing.T) {
	h, _ := hall(t, t.TempDir())
	h.Extra = func() Extras { return Extras{Log: true} }
	h.Again()
	conn, err := net.Dial("tcp", h.Address())
	ok(t, err)
	defer conn.Close()
	send := func(sender int32, weight int32) {
		_, err := conn.Write(wire.Encode(wire.Message{Type: wire.TypeEditCompetitor, Sender: sender, Edit: &wire.EditCompetitor{Operation: wire.OpSetWeight, Index: h.Contest().data.People[0].Index, Weight: weight}}))
		ok(t, err)
	}
	h.Screens.Seen(77, 0, "192.168.1.40")
	for i, want := range []Source{{AppScale, "192.168.1.40"}, {"JudoWeight", ""}} {
		send(int32(77+i), int32(40000+1000*i))
		var e Entries
		within(t, fmt.Sprint(want), func() bool { e = h.Changes(0, 0); return e.N == i+1 })
		if got := e.List[i]; got.App != want.App || got.From != want.From {
			t.Errorf("%+v, want %+v", got, want)
		}
	}
}

func TestFolders(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"b", "a", ".hidden"} {
		ok(t, os.Mkdir(filepath.Join(dir, n), 0o700))
	}
	ok(t, os.WriteFile(filepath.Join(dir, "file"), nil, 0o600))
	up, list, err := Folders(dir)
	ok(t, err)
	if up != filepath.Dir(dir) || len(list) != 2 || list[0].Name != "a" {
		t.Error(up, list)
	}
	if up, _, err := Folders("/"); err != nil || up != "" {
		t.Error(up, err)
	}
	_, _, err = Folders("x")
	said(t, err, "The whole path")
	if free(dir) <= 0 {
		t.Error("no room")
	}
}
