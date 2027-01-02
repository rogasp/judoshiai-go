// SPDX-License-Identifier: GPL-3.0-or-later
// Follows db.c, db-competitors.c and db-categories.c in JudoShiai, see NOTICE.

package shiai

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite" // a .shi file is an SQLite database
)

//go:embed defaults.json
var defaultsFile []byte

type system struct {
	Info    [][2]string `json:"info"`
	Classes [][]any     `json:"classes"`
}

var defaults = func() (d struct {
	Systems    []system `json:"systems"`
	Women, Men []uint32
}) {
	if err := json.Unmarshal(defaultsFile, &d); err != nil {
		panic(err)
	}
	return
}()

// column of a table. An older file gets the ones it lacks, filled in with init.
type column struct{ name, kind, init string }

type table struct {
	name    string
	columns []column
	unique  string
}

var tables = []table{
	{"competitors", []column{{"index", "INTEGER", ""}, {"last", "TEXT", ""}, {"first", "TEXT", ""}, {"birthyear", "INTEGER", ""},
		{"belt", "INTEGER", ""}, {"club", "TEXT", ""}, {"regcategory", "TEXT", ""}, {"weight", "INTEGER", ""}, {"visible", "INTEGER", ""},
		{"category", "TEXT", ""}, {"deleted", "INTEGER", ""}, {"country", "TEXT", ""}, {"id", "TEXT", ""},
		{"seeding", "INTEGER", `"seeding"=("deleted">>2)&7`}, {"clubseeding", "INTEGER", `"clubseeding"=0`},
		{"comment", "TEXT", `"comment"=''`}, {"coachid", "TEXT", `"coachid"=''`}}, `UNIQUE("index")`},
	{"categories", []column{{"index", "INTEGER", ""}, {"category", "TEXT", ""}, {"tatami", "INTEGER", ""}, {"deleted", "INTEGER", ""},
		{"group", "INTEGER", ""}, {"system", "INTEGER", ""}, {"numcomp", "INTEGER", ""}, {"table", "INTEGER", ""},
		{"wishsys", "INTEGER", `"table"=("system">>20)&15, "numcomp"="system"&255, "wishsys"=("system">>24)&15, "system"=("system">>16)&15`},
		{"pos1", "INTEGER", ""}, {"pos2", "INTEGER", ""}, {"pos3", "INTEGER", ""}, {"pos4", "INTEGER", ""}, {"pos5", "INTEGER", ""},
		{"pos6", "INTEGER", ""}, {"pos7", "INTEGER", ""}, {"pos8", "INTEGER", ""}, {"color", "TEXT", `"color"='rgb(255,255,255)'`}}, `UNIQUE("index")`},
	{"matches", []column{{"category", "INTEGER", ""}, {"number", "INTEGER", ""}, {"blue", "INTEGER", ""}, {"white", "INTEGER", ""},
		{"blue_score", "INTEGER", ""}, {"white_score", "INTEGER", ""}, {"blue_points", "INTEGER", ""}, {"white_points", "INTEGER", ""},
		{"time", "INTEGER", ""}, {"comment", "INTEGER", ""}, {"deleted", "INTEGER", ""}, {"forcedtatami", "INTEGER", ""},
		{"forcednumber", "INTEGER", `"forcednumber"=0`}, {"date", "INTEGER", `"date"=0`}, {"legend", "INTEGER", `"legend"=0`}}, `UNIQUE("category", "number")`},
	{"info", []column{{"item", "TEXT", ""}, {"value", "TEXT", ""}}, `UNIQUE("item")`},
	{"catdef", []column{{"age", "INTEGER", ""}, {"agetext", "TEXT", ""}, {"flags", "INTEGER", ""}, {"weight", "INTEGER", ""},
		{"weighttext", "TEXT", ""}, {"matchtime", "INTEGER", ""}, {"pintimekoka", "INTEGER", ""}, {"pintimeyuko", "INTEGER", ""},
		{"pintimewazaari", "INTEGER", ""}, {"pintimeippon", "INTEGER", ""}, {"resttime", "INTEGER", ""}, {"gstime", "INTEGER", ""},
		{"reptime", "INTEGER", ""}, {"layout", "TEXT", ""}}, ""},
}

func quote(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

func (t table) create() string {
	parts := []string{}
	for _, c := range t.columns {
		parts = append(parts, quote(c.name)+" "+c.kind)
	}
	if t.unique != "" {
		parts = append(parts, t.unique)
	}
	return "CREATE TABLE " + t.name + " (" + strings.Join(parts, ", ") + ")"
}

// moves is a table of our own (deviation D-09). It is not one of tables: a file gets it with the first
// move that is recorded, and never while the extra function is off.
const moves = "judoshiaigo_moves"

var moveColumns = strings.Fields("index at from to place weight")

type file struct {
	db      *sql.DB
	conn    *sql.Conn // the one and only: what other programs write is seen by comparing with it
	version int64
}

var bg = context.Background()

func connect(path string) (*file, error) {
	// A competition may come from anywhere: nothing in it may run code of its own. JudoShiai turns the
	// waiting for the disk off; here a saved weight is on the disk before the scale hears of it. (deviation D-36)
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=synchronous(2)&_pragma=trusted_schema(0)&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(bg)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &file{db: db, conn: conn}, nil
}

func (f *file) Close() error { return errors.Join(f.conn.Close(), f.db.Close()) }

// OpenFile opens a .shi file to see what is in it. An older one gets the columns it lacks, as when JudoShiai opens it.
func OpenFile(path string) (Store, error) {
	return openFile(path, -1, func(string) error { return nil })
}

// openFile lets copied take the file as it was, before anything is written. With a drawing system the settings are made
// complete, as JudoShiai does each time it opens a competition.
func openFile(path string, draw int, copied func(string) error) (Store, error) {
	if s, err := os.Stat(path); err != nil {
		return nil, err
	} else if s.IsDir() {
		return nil, errors.New("a folder")
	}
	f, err := connect(path)
	if err != nil {
		return nil, err
	}
	// Reading first: that puts the file in order if a program stopped in the middle of writing.
	if _, err := f.columns("competitors"); err != nil {
		f.Close()
		return nil, fmt.Errorf("not a competition from JudoShiai: %w", err)
	}
	if err := copied(path); err != nil {
		f.Close()
		return nil, fmt.Errorf("no copy: %w", err)
	}
	err = f.upgrade()
	if err == nil && draw >= 0 {
		err = f.complete(draw)
	}
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("not a competition from JudoShiai: %w", err)
	}
	return f, nil
}

// CreateFile makes an empty competition with the rules, grades and weights of a drawing system.
func CreateFile(path string, system int) (Store, error) {
	if system < 0 || system >= len(defaults.Systems) {
		return nil, errors.New("system")
	}
	made, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	made.Close()
	f, err := connect(path)
	if err == nil {
		err = f.fill(system)
		if err != nil {
			f.Close()
		}
	}
	if err != nil {
		os.Remove(path)
		return nil, err
	}
	return f, nil
}

func (f *file) write(do func(run func(string, ...any) error) error) error {
	tx, err := f.conn.BeginTx(bg, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := do(func(q string, a ...any) error { _, err := tx.Exec(q, a...); return err }); err != nil {
		return err
	}
	return tx.Commit()
}

func (f *file) fill(draw int) error {
	s := defaults.Systems[draw]
	return f.write(func(run func(string, ...any) error) error {
		for _, t := range tables {
			if err := run(t.create()); err != nil {
				return err
			}
		}
		for _, i := range s.Info {
			if err := run("INSERT INTO info VALUES (?, ?)", i[0], i[1]); err != nil {
				return err
			}
		}
		return classes(run, classesOf(draw, func(item string) string {
			for _, i := range s.Info {
				if i[0] == item {
					return i[1]
				}
			}
			return ""
		}))
	})
}

func classes(run func(string, ...any) error, all [][]any) error {
	for _, c := range all {
		if err := run("INSERT INTO catdef VALUES (?"+strings.Repeat(", ?", len(c)-1)+")", c...); err != nil {
			return err
		}
	}
	return nil
}

func (f *file) columns(t string) (map[string]bool, error) {
	rows, err := f.conn.QueryContext(bg, "SELECT name FROM pragma_table_info(?)", t)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	has := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		has[n] = true
	}
	return has, rows.Err()
}

func (f *file) upgrade() error {
	var todo []string
	for _, t := range tables {
		has, err := f.columns(t.name)
		if err != nil {
			return err
		}
		if len(has) == 0 {
			if t.name == "competitors" || t.name == "categories" || t.name == "matches" {
				return errors.New("no " + t.name)
			}
			todo = append(todo, t.create())
			continue
		}
		for _, c := range t.columns {
			if has[c.name] {
				continue
			}
			todo = append(todo, "ALTER TABLE "+t.name+" ADD "+quote(c.name)+" "+c.kind)
			if c.init != "" {
				todo = append(todo, "UPDATE "+t.name+" SET "+c.init)
			}
		}
	}
	if len(todo) == 0 {
		return nil
	}
	return f.write(func(run func(string, ...any) error) error {
		for _, q := range todo {
			if err := run(q); err != nil {
				return err
			}
		}
		return nil
	})
}

// select one table. Old files can have NULL, or text where a number belongs.
func read[T any](f *file, from, order string, columns []string, to func(*T) []any, got func(T)) error {
	list := []string{}
	var one T
	for i, p := range to(&one) {
		if _, ok := p.(*string); ok {
			list = append(list, "CAST(COALESCE("+quote(columns[i])+", '') AS TEXT)")
		} else if n := "CAST(COALESCE(" + quote(columns[i]) + ", 0) AS INTEGER)"; columns[i] == "table" { // a system of one's own can have one under zero
			list = append(list, `CASE WHEN "system"=13 OR "wishsys"=22 THEN ((`+n+` & 0xffffffff) + 0x80000000 & 0xffffffff) - 0x80000000 ELSE `+n+" & 0x7fffffff END")
		} else {
			list = append(list, n+" & 0x7fffffff")
		}
	}
	rows, err := f.conn.QueryContext(bg, "SELECT "+strings.Join(list, ", ")+" FROM "+from+order)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v T
		if err := rows.Scan(to(&v)...); err != nil {
			return err
		}
		got(v)
	}
	return rows.Err()
}

var personColumns = strings.Fields("index last first birthyear belt club regcategory weight visible category deleted country id seeding clubseeding comment coachid")

func (p *Person) fields() []any {
	return []any{&p.Index, &p.Last, &p.First, &p.BirthYear, &p.Belt, &p.Club, &p.RegCategory, &p.Weight, &p.Visible, &p.Category,
		&p.Deleted, &p.Country, &p.ID, &p.Seeding, &p.ClubSeeding, &p.Comment, &p.CoachID}
}

var categoryColumns = strings.Fields("index category tatami deleted group system numcomp table wishsys color")

func (c *Category) fields() []any {
	return []any{&c.Index, &c.Name, &c.Mat, &c.Deleted, &c.Group, &c.System, &c.Count, &c.Table, &c.Wanted, &c.Color}
}

var fightColumns = strings.Fields("category number blue white blue_score white_score blue_points white_points time comment deleted forcedtatami forcednumber date legend")

func (m *fight) fields() []any {
	return []any{&m.category, &m.number, &m.blue, &m.white, &m.blueScore, &m.whiteScore, &m.bluePoints, &m.whitePoints,
		&m.seconds, &m.comment, &m.deleted, &m.mat, &m.order, &m.date, &m.legend}
}

// putFight writes a match where it is, or last: the order of the rows counts when the next match is chosen.
var putFight = func() string {
	names, sets := []string{}, []string{}
	for i, c := range fightColumns {
		names = append(names, quote(c))
		if i > 1 {
			sets = append(sets, quote(c)+"=excluded."+quote(c))
		}
	}
	return "INSERT INTO matches (" + strings.Join(names, ", ") + ") VALUES (?" + strings.Repeat(", ?", len(names)-1) +
		`) ON CONFLICT("category", "number") DO UPDATE SET ` + strings.Join(sets, ", ")
}()

func (f *file) Load() (*Data, error) {
	if _, err := f.conn.ExecContext(bg, "BEGIN"); err != nil { // everything from the same moment
		return nil, err
	}
	defer func() { _, _ = f.conn.ExecContext(bg, "ROLLBACK") }()
	d := &Data{Info: map[string]string{}}
	err := errors.Join(
		read(f, "competitors", " ORDER BY rowid", personColumns, (*Person).fields, func(p Person) { d.People = append(d.People, p) }),
		read(f, "categories", " ORDER BY rowid", categoryColumns, (*Category).fields, func(c Category) {
			if c.Deleted&Deleted == 0 {
				d.Categories = append(d.Categories, c)
			}
		}),
		read(f, "matches", " ORDER BY rowid", fightColumns, (*fight).fields, func(m fight) { d.fights = append(d.fights, m) }),
		read(f, "info", "", []string{"item", "value"}, func(i *[2]string) []any { return []any{&i[0], &i[1]} }, func(i [2]string) { d.Info[i[0]] = i[1] }),
		read(f, "catdef", ` ORDER BY "age", "weight", "flags"`, strings.Fields("age agetext flags weight weighttext matchtime gstime reptime resttime pintimekoka pintimeyuko pintimewazaari pintimeippon layout"), func(c *Class) []any {
			return []any{&c.Age, &c.Name, &c.Flags, &c.Weight, &c.WeightText, &c.match, &c.golden, &c.repechage, &c.rest, &c.koka, &c.yuko, &c.wazaari, &c.ippon, &c.layout}
		}, func(c Class) { d.Classes = append(d.Classes, c) }),
	)
	if err != nil {
		return nil, err
	}
	if d.moves, err = f.moves(); err != nil {
		return nil, err
	}
	if d.systems, err = f.systems(); err != nil {
		return nil, err
	}
	for i := range d.Categories {
		if k := &d.Categories[i]; k.System == systemCustom {
			k.written = d.ownSystem(k.Table)
		}
	}
	f.version, err = f.now()
	return d, err
}

func (f *file) moves() (map[int32][]Moved, error) {
	all := map[int32][]Moved{}
	if has, err := f.columns(moves); err != nil || len(has) == 0 {
		return all, err
	}
	return all, read(f, moves, " ORDER BY rowid", moveColumns, func(m *Moved) []any {
		return []any{&m.index, &m.At, &m.From, &m.To, &m.Where, &m.Weight}
	}, func(m Moved) { all[m.index] = append(all[m.index], m) })
}

const mostSheet = 8 << 20 // JudoShiai has made some of hundreds of megabytes by mistake (deviation D-205)

// systems are those of one's own. One that cannot be read is left out: JudoShiai leaves out those after it too.
func (f *file) systems() (list []*ownSystem, err error) {
	if has, err := f.columns("blobs"); err != nil || !has["key"] || !has["value"] {
		return nil, err
	}
	rows, err := f.conn.QueryContext(bg, `SELECT "key", CASE WHEN length("value")<=? THEN CAST("value" AS BLOB) END FROM blobs WHERE typeof("key")='integer' ORDER BY "key"`, mostSheet)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key int64
		var value []byte
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		if key != int64(int32(key)) { //nolint:gosec // that is what is asked
			continue
		}
		last := len(list) - 1
		switch page := int(key & 31); {
		case page == 0 && len(list) < mostOwnSystems:
			if s := decodeSystem(value, int32(key)); s != nil { //nolint:gosec // it fits
				list = append(list, s)
			}
		case last >= 0 && int64(list[last].table) == key&^31 && len(list[last].templates) == page-1 && page <= mostOwnPages:
			list[last].templates = append(list[last].templates, value) // nil when it is too large
		}
	}
	return list, rows.Err()
}

func (f *file) now() (v int64, err error) {
	err = f.conn.QueryRowContext(bg, "PRAGMA data_version").Scan(&v)
	return
}

// Copy is taken through the database: to open the file once more, and close it, would let go of SQLite's locks on it.
func (f *file) Copy() (b []byte, err error) {
	err = f.conn.Raw(func(c any) error {
		s, ok := c.(interface{ Serialize() ([]byte, error) })
		if !ok {
			return errors.New("no copy")
		}
		b, err = s.Serialize()
		return err
	})
	return
}

func (f *file) Raw() (people, categories *rawTable, err error) {
	get := func(name string) (*rawTable, error) {
		rows, err := f.conn.QueryContext(bg, "SELECT * FROM "+name+" ORDER BY rowid")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		t := &rawTable{}
		if t.columns, err = rows.Columns(); err != nil {
			return nil, err
		}
		for rows.Next() {
			v, to := make([]sql.NullString, len(t.columns)), []any{}
			for i := range v {
				to = append(to, &v[i])
			}
			if err := rows.Scan(to...); err != nil {
				return nil, err
			}
			t.rows = append(t.rows, v)
		}
		return t, rows.Err()
	}
	if people, err = get("competitors"); err != nil {
		return
	}
	categories, err = get("categories")
	return
}

func (f *file) Changed() (bool, error) {
	v, err := f.now()
	return v != f.version, err
}

func insert(run func(string, ...any) error, table string, columns []string, values []any) error {
	names := []string{}
	for _, c := range columns {
		names = append(names, quote(c))
	}
	return run("INSERT INTO "+table+" ("+strings.Join(names, ", ")+") VALUES (?"+strings.Repeat(", ?", len(values)-1)+")", values...)
}

func update(run func(string, ...any) error, table string, columns []string, values []any) error {
	sets := []string{}
	for _, c := range columns[1:] {
		sets = append(sets, quote(c)+"=?")
	}
	return run("UPDATE "+table+" SET "+strings.Join(sets, ", ")+` WHERE "index"=?`, append(append([]any{}, values[1:]...), values[0])...)
}

func (f *file) Save(c Change) error {
	kept, err := f.columns(moves)
	if err != nil {
		return err
	}
	return f.write(func(run func(string, ...any) error) error {
		for _, p := range c.Add {
			if err := insert(run, "competitors", personColumns, p.fields()); err != nil {
				return err
			}
		}
		for _, p := range c.Update {
			if err := update(run, "competitors", personColumns, p.fields()); err != nil {
				return err
			}
		}
		for _, i := range c.Erase {
			if err := run(`DELETE FROM competitors WHERE "index"=?`, i); err != nil {
				return err
			}
			if len(kept) > 0 { // the next one to get the number has not moved
				if err := run("DELETE FROM "+moves+` WHERE "index"=?`, i); err != nil {
					return err
				}
			}
		}
		for _, k := range c.AddCat {
			columns, values := append([]string{}, categoryColumns...), k.fields()
			for _, p := range strings.Fields("pos1 pos2 pos3 pos4 pos5 pos6 pos7 pos8") {
				columns, values = append(columns, p), append(values, 0)
			}
			if err := insert(run, "categories", columns, values); err != nil {
				return err
			}
		}
		for _, k := range c.UpdateCat {
			if err := update(run, "categories", categoryColumns, k.fields()); err != nil {
				return err
			}
		}
		for _, i := range c.DropCat {
			if err := errors.Join(run(`DELETE FROM categories WHERE "index"=?`, i), run(`DELETE FROM matches WHERE "category"&65535=?`, i)); err != nil {
				return err
			}
		}
		for _, i := range c.Undrawn {
			if err := run(`DELETE FROM matches WHERE "category"&65535=?`, i); err != nil {
				return err
			}
		}
		for _, m := range c.Gone {
			if err := run(`DELETE FROM matches WHERE "category"=? AND "number"=?`, m.category, m.number); err != nil {
				return err
			}
		}
		for _, m := range c.Fights {
			if err := run(putFight, m.fields()...); err != nil {
				return err
			}
		}
		if len(c.Moves) > 0 && len(kept) == 0 {
			if err := run("CREATE TABLE " + moves + ` ("index" INTEGER, "at" INTEGER, "from" TEXT, "to" TEXT, "place" TEXT, "weight" INTEGER)`); err != nil {
				return err
			}
		}
		for _, m := range c.Moves {
			if err := insert(run, moves, moveColumns, []any{m.index, m.At, m.From, m.To, m.Where, m.Weight}); err != nil {
				return err
			}
		}
		if len(c.Classes) > 0 {
			if err := errors.Join(run("DELETE FROM catdef"), classes(run, c.Classes)); err != nil {
				return err
			}
		}
		if len(c.Systems) > 0 {
			if err := run("CREATE TABLE IF NOT EXISTS blobs(key INTEGER PRIMARY KEY, value BLOB)"); err != nil {
				return err
			}
		}
		for _, s := range c.Systems { // and the pages of the one that was there, also when it had more (deviation D-217)
			if err := errors.Join(run("DELETE FROM blobs WHERE key BETWEEN ? AND ?", s.table, s.table+31), run("INSERT INTO blobs(key, value) VALUES(?, ?)", s.table, s.encoded())); err != nil {
				return err
			}
			for i, t := range s.templates {
				if err := run("INSERT INTO blobs(key, value) VALUES(?, ?)", int(s.table)+i+1, t); err != nil {
					return err
				}
			}
		}
		for k, v := range c.Info {
			if err := run("INSERT INTO info VALUES (?, ?) ON CONFLICT(item) DO UPDATE SET value=excluded.value", k, v); err != nil {
				return err
			}
		}
		return nil
	})
}
