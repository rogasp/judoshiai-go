// SPDX-License-Identifier: GPL-3.0-or-later

package shiai

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

// Example is a competition with a hundred made-up athletes, for trying the program.
//
//go:embed example.shi
var Example []byte

const (
	ending     = ".shi"
	keptCopies = 10
	keptLines  = 100
	// Biggest is the largest file taken in from another device.
	Biggest = 64 << 20
	lookFor = 2 * time.Second // changes by other programs
)

// Host has the competitions of this computer, one of them open at a time. While one is open this
// computer is what JudoShiai is otherwise: the scales, boards and clocks connect here. (deviation D-35)
type Host struct {
	Room   int64 // the most bytes in the folder, 0 for no limit: a trial is open to visitors
	dir    string
	listen func() (net.Listener, error)
	// Opened is told what is open and with which drawing system, to remember it. No file when it is closed.
	Opened func(file string, system int)
	// Extra tells which extra functions are on. Set it before a competition is opened.
	Extra func() Extras
	// Format tells how names and clubs are written, and ClubFile is where the clubs are. Call Rewrite when they are another.
	Format   func() Format
	ClubFile string
	writing  atomic.Pointer[writing]
	text     sync.Mutex // the file with the clubs
	textAt   string     // which one was read
	rewrites atomic.Int64

	// Still tells whether Automatic Match Delay is off.
	Still func() bool

	// Before is asked when a competition is about to be opened, and may say no. It must not open or close anything itself.
	Before func(file string) error

	mu     sync.Mutex // opening and closing
	server *server
	open   atomic.Pointer[Contest]

	// Screens knows where the scales, clocks and judogi controls of ours are.
	Screens Screens
	copies  *copies
	wide    atomic.Bool // everything is logged

	logs   sync.Mutex // the files with the logs
	all    []Entry
	allOf  string // the competition they are about
	allGen int64

	seen  sync.Mutex // never held while anything else is locked
	at    string
	rev   int64
	watch map[chan struct{}]bool
	lines []Line
}

// Line is a row on the log page. The text may have "|" and what it is about.
type Line struct {
	Time  string `json:"time"`
	Class int    `json:"class"` // logInfo, logWarning or logError
	Mat   int    `json:"mat"`
	Text  string `json:"text"`
}

// NewHost keeps the competitions in dir. listen opens the port that JudoShiai has.
func NewHost(ctx context.Context, dir string, listen func() (net.Listener, error)) (*Host, error) {
	if err := os.MkdirAll(filepath.Join(dir, "backup"), 0o700); err != nil {
		return nil, err
	}
	h := &Host{dir: dir, listen: listen, rev: time.Now().UnixMilli(), watch: map[chan struct{}]bool{}, Opened: func(string, int) {}}
	h.copies = newCopies(filepath.Join(dir, "backup", "folder.json"), func(c *Contest, class int, text string) { h.sayIn(c.File, class, 0, text) }, h.changed)
	go h.copies.run(ctx.Done())
	go func() {
		tick := time.NewTicker(lookFor)
		defer tick.Stop()
		last := ""
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			h.lookAtClubs()
			c, now := h.open.Load(), ""
			if c != nil {
				if err := c.Look(); err != nil && h.open.Load() == c {
					now = err.Error()
				}
			}
			if now != "" && now != last { // once, not every other second
				h.say(logError, "The file cannot be read|"+now)
			}
			last = now
		}
	}()
	return h, nil
}

// Listen opens JudoShiai's port, unless JudoShiai has it.
func Listen(at string, port int) (net.Listener, error) {
	// Windows would let us have the port on one address while another program has it on all of them.
	if c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", fmt.Sprint(port)), 300*time.Millisecond); err == nil {
		c.Close()
		return nil, errors.New("in use")
	}
	return net.Listen("tcp", net.JoinHostPort(at, fmt.Sprint(port)))
}

// Contest is the one that is open, or nil.
func (h *Host) Contest() *Contest { return h.open.Load() }

// Address is where the other programs reach it from this computer. Empty when nothing is open.
func (h *Host) Address() string {
	h.seen.Lock()
	defer h.seen.Unlock()
	return h.at
}

func (h *Host) changed() {
	h.seen.Lock()
	defer h.seen.Unlock()
	h.rev++
	for c := range h.watch {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// Again makes the pages look again: the settings have changed.
func (h *Host) Again() {
	h.wide.Store(h.detailed())
	h.changed()
}

// Tell writes on the log page what went wrong.
func (h *Host) Tell(text string) { h.say(logError, text) }

func (h *Host) say(class int, text string) { h.sayOf(class, 0, text) }

func (h *Host) sayOf(class int, mat int32, text string) {
	file := ""
	if c := h.Contest(); c != nil {
		file = c.File
	}
	h.sayIn(file, class, mat, text)
}

// sayIn writes in the file beside a competition too.
func (h *Host) sayIn(file string, class int, mat int32, text string) {
	l := Line{Time: time.Now().Format(time.DateTime), Class: class, Mat: int(mat), Text: text}
	if file != "" {
		h.logs.Lock()
		h.add(h.beside(file, logEnding), []byte(logLine(l)))
		h.logs.Unlock()
		if class != logInfo {
			what, about, _ := strings.Cut(text, "|")
			h.note(file, Source{App: AppMain}, []Entry{{Kind: kindError, Mat: mat, What: what, About: about}})
		}
	}
	h.seen.Lock()
	h.lines = append(h.lines, l)
	h.lines = h.lines[max(0, len(h.lines)-keptLines):]
	h.seen.Unlock()
	h.changed()
}

// Log is the last hundred lines.
func (h *Host) Log() []Line {
	h.seen.Lock()
	defer h.seen.Unlock()
	return append([]Line{}, h.lines...)
}

// Watch tells each time there is something new to show.
func (h *Host) Watch() (<-chan struct{}, func()) {
	c := make(chan struct{}, 1)
	h.seen.Lock()
	defer h.seen.Unlock()
	h.watch[c] = true
	return c, func() {
		h.seen.Lock()
		defer h.seen.Unlock()
		delete(h.watch, c)
	}
}

// View is what a page needs to know to fetch the rest.
type View struct {
	Rev  int64  `json:"rev"`
	File string `json:"file"` // empty when nothing is open
	Bad  string `json:"bad"`  // why there are no backups (deviation D-144)
}

// View as it is now.
func (h *Host) View() View {
	bad := h.copies.view().Error
	h.seen.Lock()
	defer h.seen.Unlock()
	v := View{Rev: h.rev, Bad: bad}
	if c := h.open.Load(); c != nil {
		v.File = c.File
	}
	return v
}

/* files */

// Found is a competition in the folder.
type Found struct {
	Name string `json:"name"`
	Date string `json:"date"` // YYYY-MM-DD, last written to
}

// Files are the competitions here, the latest first.
func (h *Host) Files() ([]Found, error) { return h.found(ending) }

func (h *Host) found(endings ...string) ([]Found, error) {
	all, err := os.ReadDir(h.dir)
	if err != nil {
		return nil, err
	}
	type one struct {
		Found
		at time.Time
	}
	list := []one{}
	for _, f := range all {
		i, err := f.Info()
		if err != nil || !i.Mode().IsRegular() || !slices.Contains(endings, strings.ToLower(filepath.Ext(f.Name()))) || strings.HasPrefix(f.Name(), ".") {
			continue
		}
		list = append(list, one{Found{f.Name(), i.ModTime().Format(time.DateOnly)}, i.ModTime()})
	}
	slices.SortStableFunc(list, func(a, b one) int { return b.at.Compare(a.at) })
	out := []Found{}
	for _, f := range list {
		out = append(out, f.Found)
	}
	return out, nil
}

var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`)

// FileName makes a name that is a name on every system and never leads to another folder.
func FileName(name string) string {
	if i := len(name) - len(ending); i >= 0 && strings.EqualFold(name[i:], ending) {
		name = name[:i]
	}
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || strings.ContainsRune(" -_.()", r) {
			return r
		}
		return -1
	}, name)
	for r := []rune(name); len(r) > 60 || len(name) > 150; r = r[:len(r)-1] { // most systems stop at 255 bytes
		name = string(r[:len(r)-1])
	}
	name = strings.Trim(name, " .")
	if reserved.MatchString(name) {
		name = "_" + name
	}
	return name
}

// Left is how many bytes the folder may still grow by.
func (h *Host) Left() int64 {
	if h.Room == 0 {
		return math.MaxInt64
	}
	n := h.Room
	_ = filepath.WalkDir(h.dir, func(_ string, f os.DirEntry, err error) error {
		if err == nil && f.Type().IsRegular() {
			if i, err := f.Info(); err == nil {
				n -= i.Size()
			}
		}
		return nil
	})
	return max(n, 0)
}

func (h *Host) free(name string) (string, error) {
	if h.Left() < 1<<20 { // a copy at each opening needs some too
		return "", Problem{"Not saved", "the trial is full"}
	}
	if name = FileName(name); name == "" {
		return "", Problem{"The name is missing", ""}
	}
	name += ending
	if _, err := os.Lstat(filepath.Join(h.dir, name)); !errors.Is(err, os.ErrNotExist) {
		return "", Problem{"already exists!", name}
	}
	return name, nil
}

// New makes an empty competition and opens it. Its name comes with the properties.
func (h *Host) New(name string, system int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	name, err := h.free(strings.TrimSpace(clean(name, 200)))
	if err != nil {
		return err
	}
	if system < 0 || system >= len(Systems) {
		return Problem{"No such system", ""}
	}
	if err := h.ready(); err != nil { // before there is a file nobody asked for
		return err
	}
	s, err := CreateFile(filepath.Join(h.dir, name), system)
	if err != nil {
		h.rest()
		return Problem{"Not saved", err.Error()}
	}
	return h.use(name, s, system)
}

// Open opens one of Files.
func (h *Host) Open(name string, system int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	all, err := h.Files()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(all, func(f Found) bool { return f.Name == name }) {
		return Problem{"No such file", name}
	}
	if system < 0 || system >= len(Systems) {
		system = 0
	}
	if c := h.open.Load(); c != nil && c.File == name {
		return nil
	}
	if h.Before != nil {
		if err := h.Before(name); err != nil {
			return err
		}
	}
	if err := h.ready(); err != nil {
		return err
	}
	s, err := openFile(filepath.Join(h.dir, name), system, h.backup(name))
	if err != nil {
		h.rest()
		return Problem{"The file cannot be opened", err.Error()}
	}
	return h.use(name, s, system)
}

// ready has the port that JudoShiai has: only one program at a time runs the competition.
func (h *Host) ready() error {
	if h.server != nil {
		return nil
	}
	l, err := h.listen()
	if err != nil {
		return Problem{"JudoShiai is running on this computer. Close it first.", ""}
	}
	h.server = newServer(h, l)
	go h.server.serve()
	go h.server.remind()
	return nil
}

// rest gives the port back when nothing is open.
func (h *Host) rest() {
	if h.open.Load() == nil && h.server != nil {
		h.server.close()
		h.server = nil
	}
}

func (h *Host) use(name string, s Store, system int) error {
	c, err := open(name, s, system, h.changed, func(class int, mat int32, text string) { h.sayIn(name, class, mat, text) })
	if err == nil {
		c.writes.Store(time.Now().UnixMilli()) // never the number of another opening
		c.copy = func() { h.copies.want(c) }
		c.wide = h.wide.Load
		c.note = func(by Source, list []Entry) { h.note(name, by, list) }
		c.forget = func(gone []int32) error { return h.forget(name, gone) }
		h.wide.Store(h.detailed())
		if h.Extra != nil {
			c.extra = h.Extra
		}
		if w := h.writing.Load(); w != nil {
			c.writing.Store(w)
		}
		if h.Still != nil {
			c.Still(h.Still())
		}
		err = c.start()
	}
	if err != nil {
		s.Close()
		h.rest()
		return Problem{"The file cannot be opened", err.Error()}
	}
	c.mu.Lock()
	c.tell = h.server.tell
	c.mu.Unlock()
	h.logs.Lock()
	h.recall(name)
	h.logs.Unlock()
	old := h.open.Swap(c)
	if old != nil {
		h.copies.closing(old)
		if err := old.close(); err != nil {
			log.Printf("closing %s: %v", old.File, err)
		}
	}
	h.seen.Lock()
	h.at = h.server.address()
	h.seen.Unlock()
	h.Opened(name, system)
	h.say(logInfo, "Tournament|"+name)
	h.copies.want(c) // the folder was chosen before: is it there today? (deviation D-143)
	return nil
}

// Close closes the competition, so that JudoShiai can have it.
func (h *Host) Close() error { return h.shut(true) }

// Stop closes it too, but it is opened again the next time the program starts.
func (h *Host) Stop() error { return h.shut(false) }

func (h *Host) shut(forget bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.open.Swap(nil)
	if c == nil {
		return nil
	}
	h.seen.Lock()
	h.at = ""
	h.seen.Unlock()
	h.rest()
	h.copies.closing(c)
	err := c.close()
	if forget {
		h.Opened("", c.draw)
	}
	h.sayIn(c.File, logInfo, 0, "Closed|"+c.File)
	return err
}

// Upload takes in a file from another device and gives the name it got. It never replaces one.
func (h *Host) Upload(name string, from io.Reader) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	name, err := h.free(name)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(h.dir, ".in-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name()) // gone already when all went well
	room := h.Left() / 2      // the other half for its copy
	n, err := io.Copy(f, io.LimitReader(from, room))
	if err == nil && h.Room > 0 && n == room {
		err = errors.New("the trial is full")
	}
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return "", Problem{"Not saved", err.Error()}
	}
	s, err := OpenFile(f.Name())
	if err == nil {
		_, err = s.Load()
		err = errors.Join(err, s.Close())
	}
	if err != nil {
		return "", Problem{"The file cannot be opened", name}
	}
	return name, os.Rename(f.Name(), filepath.Join(h.dir, name))
}

// backup gives a copy of the file as it is before it is opened, and keeps the ten latest.
func (h *Host) backup(name string) func(path string) error {
	base := strings.TrimSuffix(name, filepath.Ext(name)) + " "
	return func(path string) error {
		dir := filepath.Join(h.dir, "backup")
		to := filepath.Join(dir, base+time.Now().Format("20060102_150405")+ending)
		if _, err := os.Stat(to); err == nil { // two within a second: the older one is what nobody else has
			return nil
		}
		if err := copyFile(path, to); err != nil {
			return err
		}
		all, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		ours := []string{} // in the order of time, as ReadDir gives them in the order of names
		for _, f := range all {
			if rest, ok := strings.CutPrefix(f.Name(), base); ok && stamp.MatchString(rest) && f.Type().IsRegular() {
				ours = append(ours, f.Name())
			}
		}
		for len(ours) > keptCopies {
			if err := os.Remove(filepath.Join(dir, ours[0])); err != nil {
				return err
			}
			ours = ours[1:]
		}
		return nil
	}
}

var stamp = regexp.MustCompile(`^\d{8}_\d{6}\.shi$`)

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Sync(), out.Close())
}
