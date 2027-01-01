// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"judoshiaigo/internal/paper"
)

// The choices were laid beside the web pages and sheets of the original, see TestFormatKey. These are the same rules.
func TestWriting(t *testing.T) {
	list := map[string]Club{"Testilän Judo": {"Testilän Judo", "TeJu", "Testilä"}}
	p := &Person{Last: "Mäki", First: "Aino", Club: "Testilän Judo", Country: "FIN"}
	for _, x := range []struct {
		Format
		where clubFor
		want  string
	}{
		{Format{}, inLists, "Aino Mäki, Testilän Judo"},
		{Format{}, inSheets, "Aino Mäki, TeJu"},
		{Format{}, inPages, "Aino Mäki, Testilän Judo, Testilä"},
		{Format{Full: true}, inSheets, "Aino Mäki, Testilän Judo"},
		{Format{Clubs: onlyCountry}, inLists, "Aino Mäki, FIN"},
		{Format{Clubs: onlyClub | onlyCountry, Names: 1}, inLists, "Mäki Aino, FIN/Testilän Judo"},
		{Format{Clubs: onlyClub | onlyCountry}, inSheets, "Aino Mäki, FIN"},
		{Format{Names: clubLastFirst}, inSheets, "TeJu, Mäki Aino"},
	} {
		if got := (&writing{x.Format, list}).both(p, x.where); got != x.want {
			t.Errorf("%+v %d: %q, not %q", x.Format, x.where, got, x.want)
		}
	}
	if got := (&writing{}).both(&Person{Last: "Mäki", First: "Aino"}, inLists); got != "Aino Mäki" {
		t.Error(got)
	}
	// The club gives way for the name, wherever it stands.
	p.Club = "Provköpings Judo- och kampsportsklubb"
	for _, names := range []int{0, 1, 2} {
		got := (&writing{Format: Format{Names: names}}).fit("1. ", p, inLists, " (3.kyu)", 150, 9, false)
		if paper.Width(got, 9, false) > 150 || !strings.Contains(got, "Mäki") || !strings.Contains(got, "Aino") || !strings.HasSuffix(got, " (3.kyu)") || !strings.Contains(got, "…") {
			t.Error(names, got)
		}
	}
}

func TestLetters(t *testing.T) {
	for n, want := range map[int32]string{0: "0", 1: "A", 20: "T", 27: "27"} {
		if got := (Format{Letters: true}).mat(n); got != want {
			t.Error(n, got)
		}
	}
}

func TestClubFile(t *testing.T) {
	text := "\xef\xbb\xbfA Club=AC>Town\r\nOnly=O\nPlain\nx\n\nNo short=>Village\n"
	want := []Club{{"A Club", "AC", "Town"}, {"Only", "O", ""}, {"Plain", "", ""}, {"No short", "", "Village"}}
	if got := readClubs([]byte(text)); !reflect.DeepEqual(got, want) || !reflect.DeepEqual(readClubs(writeClubs(got)), want) {
		t.Errorf("%q", got)
	}
	h := newHost(t, t.TempDir())
	h.ClubFile = filepath.Join(t.TempDir(), "clubs.txt")
	h.Rewrite()
	if h.Clubs() == nil || len(h.Clubs()) != 0 { // no file is no clubs
		t.Error(h.Clubs())
	}
	ok(t, os.WriteFile(h.ClubFile, []byte(text), 0o600))
	h.lookAtClubs() // written by hand while the program runs
	if len(h.Clubs()) != 4 {
		t.Error(h.Clubs())
	}
	ok(t, h.KeepClubs([]Club{{"Only", "ON", "Ö=by>"}, {"New", "", ""}, {" ", "x", ""}}))
	b, err := os.ReadFile(h.ClubFile)
	ok(t, err)
	if string(b) != "A Club=AC>Town\nNew\nNo short=>Village\nOnly=ON>Ö by\nPlain\n" {
		t.Errorf("%q", b)
	}
	// A file that cannot be read is not written over.
	h.ClubFile = t.TempDir()
	if h.KeepClubs([]Club{{"New", "N", ""}}) == nil {
		t.Error("written")
	}
}

func TestMergeClubs(t *testing.T) {
	h := newHost(t, t.TempDir())
	h.ClubFile = filepath.Join(t.TempDir(), "clubs.txt")
	ok(t, os.WriteFile(h.ClubFile, []byte("Testin Judo=TJ>Testby\nTesting Judo=>Old\n"), 0o600))
	h.Rewrite()
	ok(t, h.New("Cup", 2))
	for _, club := range []string{"Testin Judo", "Testing Judo", "Testing Judo", "Another"} {
		_, err := h.Contest().Add(Edit{Last: text("Mäki"), Club: text(club)})
		ok(t, err)
	}
	if _, _, err := h.MergeClubs(Source{}, "Testin Judo", " "); err == nil {
		t.Error("merged into nothing")
	}
	n, not, err := h.MergeClubs(Source{}, "Testin Judo", "Testing Judo")
	ok(t, err)
	want := []KnownClub{{Club{"Another", "", ""}, 1, false}, {Club{"Testing Judo", "TJ", "Old"}, 3, true}}
	if got := h.Known(); n != 1 || len(not) != 0 || !reflect.DeepEqual(got, want) {
		t.Errorf("%d %v %+v", n, not, got)
	}
}
