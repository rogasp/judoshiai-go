// SPDX-License-Identifier: GPL-3.0-or-later
// Follows log.c in JudoShiai, see NOTICE.

package shiai

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Class of a line in the log. JudoShiai has the first two, ours tells what went wrong too. (deviation D-147)
const (
	logInfo    = 1
	logWarning = 2
	logError   = 3
)

const (
	biggestLog   = 64 << 20
	biggestTrial = 1 << 20
	logEnding    = ".log"
	allEnding    = ".changes.jsonl"
)

// beside is the name of a file that goes with a competition.
func (h *Host) beside(file, ending string) string {
	return filepath.Join(h.dir, strings.TrimSuffix(file, filepath.Ext(file))+ending)
}

// add writes at the end of a file. Call with h.logs held.
func (h *Host) add(path string, line []byte) {
	most := int64(biggestLog)
	if h.Room > 0 {
		most = biggestTrial
	}
	if i, err := os.Stat(path); err == nil && i.Size() > most {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return // the line is on the page all the same, as in JudoShiai
	}
	_, _ = f.Write(line)
	_ = f.Close()
}

// logLine is a line of the file, as JudoShiai writes it, but with letters of all languages and always in English:
// each screen has its own. (deviation D-147)
func logLine(l Line) string {
	mat := " "
	if l.Mat != 0 {
		mat = fmt.Sprint(l.Mat)
	}
	text, about, _ := strings.Cut(l.Text, "|")
	if about != "" && text != "Tournament" {
		text += ":"
	}
	if about != "" {
		text += " " + about
	}
	return fmt.Sprintf("%s %d %s %s\n", l.Time, l.Class, mat, strings.Join(strings.Fields(text), " "))
}

/* everything that is changed: an extra function (deviation D-149) */

// Entry is one thing that was changed.
type Entry struct {
	At    int64   `json:"at"` // milliseconds since 1970
	App   string  `json:"app"`
	From  string  `json:"from,omitempty"` // the address of the screen, empty for this computer
	Mat   int32   `json:"mat,omitempty"`
	Kind  string  `json:"kind"`
	Who   []int32 `json:"who,omitempty"`   // numbers of athletes, to forget them with Delete Removed
	Name  string  `json:"name,omitempty"`  // of those athletes
	About string  `json:"about,omitempty"` // the category, the match or the file
	What  string  `json:"what,omitempty"`  // the field, or what was done
	Was   string  `json:"was,omitempty"`
	Now   string  `json:"now,omitempty"`
}

// Kinds of changes, to choose among.
const (
	kindTournament = "Tournament"
	kindPerson     = "Competitor"
	kindWeight     = "Weight"
	kindCategory   = "Category"
	kindDrawing    = "Drawing"
	kindResult     = "Result"
	kindOrder      = "Order"
	kindJudogi     = "Judogi"
	kindSettings   = "Settings"
	kindError      = "Error"
)

const (
	maskedName = "–"
	mostShown  = 20000
)

// Entries is what the page has not got yet. Another Gen: it has to begin again.
type Entries struct {
	Gen  int64   `json:"gen,string"` // too large for a number in a browser
	N    int     `json:"n"`          // all there are
	List []Entry `json:"list"`
}

// detailed tells whether everything is to be logged. Ask before taking a lock.
func (h *Host) detailed() bool { return h.Extra != nil && h.Extra().Log }

// Note logs something that is not in the competition file, such as a setting of this computer.
func (h *Host) Note(by Source, list ...Entry) {
	if c := h.Contest(); c != nil {
		h.note(c.File, by, list)
		h.changed()
	}
}

func (h *Host) note(file string, by Source, list []Entry) {
	if by.App == "" || len(list) == 0 || !h.wide.Load() {
		return
	}
	now := time.Now().UnixMilli()
	var b bytes.Buffer
	for i := range list {
		list[i].At, list[i].App, list[i].From = now, by.App, by.From
		line, err := json.Marshal(list[i])
		if err != nil {
			continue
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	h.logs.Lock()
	defer h.logs.Unlock()
	h.add(h.beside(file, allEnding), b.Bytes())
	if h.allOf == file {
		h.all = append(h.all, list...)
	}
}

// recall reads what was logged about a competition before. Call with h.logs held.
func (h *Host) recall(file string) {
	h.all, h.allOf, h.allGen = nil, file, time.Now().UnixNano()
	f, err := os.Open(h.beside(file, allEnding))
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		var e Entry
		if json.Unmarshal(s.Bytes(), &e) == nil { // the last line may be cut off after a power failure
			h.all = append(h.all, e)
		}
	}
}

// Changes are the entries after the first n of a generation.
func (h *Host) Changes(gen int64, n int) Entries {
	h.logs.Lock()
	defer h.logs.Unlock()
	if gen != h.allGen || n < 0 || n > len(h.all) {
		n = 0
	}
	if len(h.all)-n > mostShown {
		n = len(h.all) - mostShown
	}
	return Entries{Gen: h.allGen, N: len(h.all), List: append([]Entry{}, h.all[n:]...)}
}

// forget takes the names of athletes who are deleted for good out of the log, also when the extra function is off now.
func (h *Host) forget(file string, gone []int32) error {
	h.logs.Lock()
	defer h.logs.Unlock()
	path := h.beside(file, allEnding)
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	h.recall(file)
	is := map[int32]bool{}
	for _, i := range gone {
		is[i] = true
	}
	var b bytes.Buffer
	for i := range h.all {
		e := &h.all[i]
		hit := false
		for _, w := range e.Who {
			hit = hit || is[w]
		}
		if hit {
			e.Who, e.Name = nil, maskedName
			if e.Kind != kindResult && e.Kind != kindJudogi && e.Kind != kindOrder {
				e.Was, e.Now = "", ""
			}
		}
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return whole(path, b.Bytes())
}
