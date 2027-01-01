// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"judoshiaigo/internal/wire"
)

func newHost(t *testing.T, dir string) *Host {
	t.Helper()
	h, err := NewHost(t.Context(), dir, func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	ok(t, err)
	t.Cleanup(func() { _ = h.Stop() })
	return h
}

func TestHostFiles(t *testing.T) {
	dir := t.TempDir()
	h := newHost(t, dir)
	var file string
	h.Opened = func(f string, _ int) { file = f }
	said(t, h.New(" ../ ", 2), "The name is missing")
	ok(t, h.New("Vår/cup: 2026", 2))
	if file != "Vårcup 2026.shi" || h.View().File != file || h.Address() == "" {
		t.Fatalf("%q %+v", file, h.View())
	}
	if h.Contest().General().Name != "" {
		t.Error("the name comes with the properties", h.Contest().General())
	}
	said(t, h.New("Vår/cup: 2026", 2), "already exists!")
	_, err := h.Upload("Vårcup 2026.SHI", bytes.NewReader(Example))
	said(t, err, "already exists!")
	_, err = h.Upload("x.shi", strings.NewReader("no"))
	said(t, err, "The file cannot be opened")
	name, err := h.Upload(`C:\temp\..\hundra.shi`, bytes.NewReader(Example))
	ok(t, err)
	if strings.ContainsAny(name, `/\:`) {
		t.Error(name)
	}
	said(t, h.Open("../secret.shi", 0), "No such file")
	at := h.Address()
	ok(t, h.Open(name, 2))
	if h.Address() != at {
		t.Error("the scales have to look again")
	}
	if l := h.Contest().List(); len(l.People) != 104 {
		t.Error(len(l.People))
	}
	left, err := os.ReadDir(dir)
	ok(t, err)
	if len(left) != 5 { // two competitions with their logs, and the copies
		t.Error(left)
	}
	copies, _ := os.ReadDir(filepath.Join(dir, "backup"))
	if len(copies) != 1 {
		t.Error(copies)
	}
	ok(t, h.Close())
	if h.Address() != "" || h.Contest() != nil || file != "" {
		t.Error("still open")
	}
	if _, err := net.DialTimeout("tcp", at, time.Second); err == nil {
		t.Error("the port is still ours")
	}
	if f, _ := h.Files(); len(f) != 2 {
		t.Error(f)
	}
}

func TestCopiesAreFew(t *testing.T) {
	dir := t.TempDir()
	h := newHost(t, dir)
	ok(t, h.New("A", 0))
	ok(t, h.Close())
	other := filepath.Join(dir, "backup", "A 2 20200101_000000.shi")
	ok(t, os.WriteFile(other, nil, 0o600))
	for i := range 12 {
		ok(t, os.WriteFile(filepath.Join(dir, "backup", fmt.Sprintf("A 202001%02d_000000.shi", i+1)), nil, 0o600))
	}
	ok(t, h.Open("A.shi", 0))
	all, _ := os.ReadDir(filepath.Join(dir, "backup"))
	if len(all) != keptCopies+1 {
		t.Error(len(all))
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("took one from another competition")
	}
}

func TestOnlyOneProgram(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	ok(t, err)
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port
	if _, err := Listen("", port); err == nil {
		t.Error("took the port of another program")
	}
	dir := t.TempDir()
	h, err := NewHost(t.Context(), dir, func() (net.Listener, error) { return nil, errors.New("in use") })
	ok(t, err)
	said(t, h.New("A", 0), "JudoShiai is running on this computer")
	if f, _ := h.Files(); len(f) != 0 || h.Contest() != nil {
		t.Error("made a file all the same", f)
	}
}

/* the programs that connect */

type scale struct {
	t    *testing.T
	conn net.Conn
	in   chan wire.Message
}

func connected(t *testing.T, h *Host, app int32) *scale {
	t.Helper()
	c, err := net.Dial("tcp", h.Address())
	ok(t, err)
	t.Cleanup(func() { c.Close() })
	s := &scale{t, c, make(chan wire.Message, 100)}
	go func() {
		var d wire.Decoder
		buf := make([]byte, 4096)
		for {
			n, err := c.Read(buf)
			d.Feed(buf[:n], func(m wire.Message, err error) {
				if err == nil {
					s.in <- m
				}
			})
			if err != nil {
				return
			}
		}
	}()
	s.say(wire.Message{Type: wire.TypeDummy, App: app})
	return s
}

func (s *scale) say(m wire.Message) {
	m.Sender = 77
	if _, err := s.conn.Write(wire.Encode(m)); err != nil {
		s.t.Error(err)
	}
}

func (s *scale) hear() wire.Message {
	s.t.Helper()
	select {
	case m := <-s.in:
		return m
	case <-time.After(2 * time.Second):
		s.t.Fatal("no answer")
	}
	return wire.Message{}
}

func (s *scale) edit(e wire.EditCompetitor) wire.EditCompetitor {
	s.t.Helper()
	s.say(wire.Message{Type: wire.TypeEditCompetitor, Edit: &e})
	return *s.hear().Edit
}

func TestScale(t *testing.T) {
	h := newHost(t, t.TempDir())
	name, err := h.Upload("e.shi", bytes.NewReader(Example))
	ok(t, err)
	ok(t, h.Open(name, 2))
	c := h.Contest()
	p := c.List().People[0]
	s := connected(t, h, wire.AppWeight)
	got := s.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: fmt.Sprint(p.Index)})
	if got.Operation != wire.OpGet || got.Index != p.Index || got.Last != p.Last {
		t.Errorf("%+v", got)
	}
	// Someone marks hansoku-make here while the athlete stands on the scale.
	yes := true
	ok(t, c.Edit(p.Index, Edit{HansokuMake: &yes, ID: text("ABC-1")}))
	got.Operation, got.Weight, got.Deleted = wire.OpSetWeight, 29870, got.Deleted|ControlOK
	got = s.edit(got)
	if got.Operation != wire.OpConfirm || got.Weight != 29870 || got.EstimCategory == "" {
		t.Errorf("%+v", got)
	}
	if r := row(t, c, p.Index); r.Weight != 29870 || r.Control != 1 || !r.HansokuMake {
		t.Errorf("%+v", r)
	}
	if got = s.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: "ABC-1"}); got.Index != p.Index {
		t.Errorf("%+v", got)
	}
	if got = s.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: "nobody"}); got.Index != 0 || got.Last != "" {
		t.Errorf("%+v", got)
	}
	s.say(wire.Message{Type: wire.TypeLookup, Lookup: &wire.Lookup{Name: strings.ToLower(p.Last[:3])}})
	m := s.hear()
	if m.Lookup == nil || len(m.Lookup.Hits) == 0 {
		t.Fatalf("%+v", m)
	}
	board := connected(t, h, wire.AppInfo)
	board.say(wire.Message{Type: wire.TypeNameReq, Name: &wire.Name{Index: p.Index}})
	if m := board.hear(); m.Name == nil || m.Name.Last != p.Last {
		t.Errorf("%+v", m)
	}
	// An athlete that is not there gets no answer, and it is in the log.
	s.say(wire.Message{Type: wire.TypeEditCompetitor, Edit: &wire.EditCompetitor{Operation: wire.OpSetWeight, Index: 9000, Weight: 1000}})
	if got = s.edit(wire.EditCompetitor{Operation: wire.OpGetByID, ID: "ABC-1"}); got.Operation != wire.OpGet {
		t.Errorf("answered %+v", got)
	}
	if l := h.Log(); l[len(l)-1].Class != logError {
		t.Errorf("%+v", l)
	}
	if len(board.in) != 0 {
		t.Error("the board got what is for the scales")
	}
}

func TestManyAtOnce(t *testing.T) {
	h := newHost(t, t.TempDir())
	name, err := h.Upload("e.shi", bytes.NewReader(Example))
	ok(t, err)
	ok(t, h.Open(name, 2))
	c := h.Contest()
	people := c.List().People[:20]
	var all sync.WaitGroup
	for i, p := range people {
		all.Go(func() {
			if err := c.Edit(p.Index, Edit{Club: text(fmt.Sprint("Klubb ", i))}); err != nil {
				t.Error(err)
			}
		})
		all.Go(func() {
			if _, err := c.weighed(p.Index, int32(20000+i), 0); err != nil {
				t.Error(err)
			}
		})
		all.Go(func() { c.List(); h.View(); h.Log() })
	}
	all.Wait()
	for i, p := range people {
		if r := row(t, c, p.Index); r.Weight != int32(20000+i) || r.Club != fmt.Sprint("Klubb ", i) {
			t.Errorf("%+v", r)
		}
	}
}

/* the power goes */

// TestKilled starts itself as a program that saves weights without stopping, kills it, and looks that
// everything it said was saved is there.
func TestKilled(t *testing.T) {
	if path := os.Getenv("SHIAI_KILLED"); path != "" {
		s, err := OpenFile(path)
		ok(t, err)
		c, err := open("k", s, 2, func() {}, func(int, int32, string) {})
		ok(t, err)
		ok(t, c.start())
		people := c.List().People
		for n := 1; ; n++ {
			if _, err := c.weighed(people[n%len(people)].Index, int32(n), 0); err != nil {
				t.Fatal(err)
			}
			fmt.Println("saved", people[n%len(people)].Index, n)
		}
	}
	path := filepath.Join(t.TempDir(), "k.shi")
	ok(t, os.WriteFile(path, Example, 0o600))
	saved := map[int32]int32{}
	total, broken := 0, 0
	for round := range 15 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestKilled$")
		cmd.Env = append(os.Environ(), "SHIAI_KILLED="+path)
		out, err := cmd.StdoutPipe()
		ok(t, err)
		ok(t, cmd.Start())
		time.AfterFunc(time.Duration(150+round*17)*time.Millisecond, func() { _ = cmd.Process.Kill() })
		last := [2]int32{}
		for lines := bufio.NewScanner(out); lines.Scan(); {
			f := strings.Fields(lines.Text())
			if len(f) == 3 && f[0] == "saved" {
				i, _ := strconv.Atoi(f[1])
				n, err := strconv.Atoi(f[2])
				if err == nil {
					saved[int32(i)], last = int32(n), [2]int32{int32(i), int32(n)}
					total++
				}
			}
		}
		_ = cmd.Wait()
		if _, err := os.Stat(path + "-journal"); err == nil {
			broken++
		}
		s, err := OpenFile(path)
		ok(t, err)
		var is string
		ok(t, s.(*file).conn.QueryRowContext(bg, "PRAGMA integrity_check").Scan(&is))
		if is != "ok" {
			t.Fatal(is)
		}
		d, err := s.Load()
		ok(t, err)
		ok(t, s.Close())
		if len(d.People) != 104 {
			t.Fatal(len(d.People))
		}
		for _, p := range d.People { // the one after the last heard may be saved too
			if want, was := saved[p.Index]; was && p.Weight != want && p.Weight != last[1]+1 {
				t.Errorf("round %d: %d has %d, said %d", round, p.Index, p.Weight, want)
			} else if was {
				saved[p.Index] = p.Weight
			}
		}
	}
	t.Logf("%d saved, killed in the middle of a write %d times of 15", total, broken)
	if total == 0 {
		t.Error("nothing was saved at all")
	}
}

func TestRoom(t *testing.T) {
	h, err := NewHost(t.Context(), t.TempDir(), func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") })
	if err != nil {
		t.Fatal(err)
	}
	h.Room = 3 << 20
	if _, err := h.Upload("large", bytes.NewReader(make([]byte, 5<<20))); err == nil || !strings.Contains(err.Error(), "full") {
		t.Error("a file larger than the room:", err)
	}
	if left := h.Left(); left != h.Room {
		t.Error("the refused file is still there:", left)
	}
	for i := range 100 {
		if err = h.New(fmt.Sprint("c", i), 0); err != nil {
			break
		}
	}
	if err == nil || h.Left() == 0 {
		t.Error("no end to new competitions:", err, h.Left())
	}
	_ = h.Close()
}

// The message from a scale that changes competitors, as JudoShiai 4.4.2 took it on 2027-01-01, and what we do not copy.
func TestSetFromTheScale(t *testing.T) {
	c, _ := example(t)
	old := *find(t, c, "T-35")
	yes, long := true, "Den långa klubben för alla som vill träna judo"
	if err := c.Edit(old.Index, Edit{Club: &long, Hide: &yes}); err != nil {
		t.Fatal(err)
	}
	if got := c.byID("+" + strconv.Itoa(int(old.Index))); got.Index != old.Index {
		t.Error("the scale asks for a number with a plus sign", got)
	}
	e, _ := wire.Same(c.byID("T-35"))
	e.Operation, e.Weight, e.Category, e.Deleted, e.First = wire.OpSet, 34000, "U11-50", wire.Female|wire.JudogiNOK, "Åsa"
	if err := c.set(e); err != nil {
		t.Fatal(err)
	}
	p := *find(t, c, "T-35")
	if p.Club != long || p.Weight != 34000 || p.Category != old.Category || p.Deleted != HideName|Female|ControlNOK || p.First != "Åsa" {
		t.Errorf("%+v", p)
	}
	if err := c.set(wire.EditCompetitor{Last: "nykvist", First: "ada", ID: "N-1", Category: "U11-50", Visible: 1}); err != nil {
		t.Fatal(err)
	}
	if p := *find(t, c, "N-1"); p.Last != "nykvist" || p.Category != Unplaced || p.Visible != 1 {
		t.Errorf("%+v", p)
	}
	for _, wrong := range []wire.EditCompetitor{{Index: 5000, Last: "A"}, {Last: " "}, {Last: "A", Weight: -1}} {
		if c.set(wrong) == nil {
			t.Errorf("%+v", wrong)
		}
	}
	e.Deleted |= Deleted
	if err := c.set(e); err != nil || c.byID("T-35").Index != 0 {
		t.Error("removed", err)
	}
	e.Deleted = 0
	if c.set(e) == nil {
		t.Error("nobody comes back")
	}
}
