// SPDX-License-Identifier: GPL-3.0-or-later
// Follows JudoShiai, see NOTICE.

// Package shiai is the main program: the competition with its athletes and categories.
//
// Everything that is read from or written to the file goes through Store, and nothing else knows that it
// is a .shi file. That is where another place for the competition fits in one day.
package shiai

// Bits in Person.Deleted and Category.Deleted.
const (
	Deleted     = 0x01
	HansokuMake = 0x02
	Team        = 0x04 // categories
	TeamEvent   = 0x08 // categories
	ControlOK   = 0x20
	ControlNOK  = 0x40
	Male        = 0x80
	Female      = 0x100
	poolTie     = 0x200 // one of three who are equal
	HideName    = 0x400
)

// Numbers: 1 is a bye and athletes start at 10, categories at 10000.
const (
	firstPerson   = 10
	lastPerson    = 8191
	firstCategory = 10000
	lastCategory  = 0xffff
	realPerson    = 9 // from here on someone who can fight
	bye           = 1
)

// Unplaced is the category of those who have none yet.
const Unplaced = "?"

// Person is one athlete.
type Person struct {
	Index                int32
	Last, First          string
	BirthYear, Belt      int32
	Club, RegCategory    string
	Weight, Visible      int32
	Category             string
	Deleted              int32
	Country, ID          string
	Seeding, ClubSeeding int32
	Comment, CoachID     string
}

// Category is one weight class on its mat.
type Category struct {
	Index                        int32
	Name                         string
	Mat, Deleted, Group          int32
	System, Count, Table, Wanted int32
	Color                        string
	written                      *ownSystem // the system, when somebody has written it
}

// Class is one weight of one age group: what the categories are made from.
type Class struct {
	Age        int32
	Name       string
	Flags      int32 // 1 men, 2 women
	Weight     int32
	WeightText string
	times
}

// times of an age group, in seconds.
type times struct {
	match, golden, repechage, rest int32
	koka, yuko, wazaari, ippon     int32 // of holding
	layout                         string
}

// fight is one match. Blue is the one named first, whatever the colour of the judogi.
type fight struct {
	category, number        int32 // the category has more bits in a team event
	blue, white             int32 // 0 not known yet, bye nobody
	blueScore, whiteScore   int32 // ippon<<16 | wazaari<<12 | yuko<<8 | hansoku-make 8 | shido
	bluePoints, whitePoints int32 // of 10, 7, 5, 2 and 1, or both 11 for a draw
	seconds                 int32
	comment                 int32 // isNext, isPreparing or isWaiting
	deleted                 int32
	mat, order              int32 // not zero: moved to that mat, and frozen in this order
	date, legend            int32
}

type fightID struct{ category, number int32 }

func (f fight) id() fightID   { return fightID{f.category, f.number} }
func (f fight) fought() bool  { return f.bluePoints != 0 || f.whitePoints != 0 }
func (f fight) blueWon() bool { return f.bluePoints > f.whitePoints }

// What a match is waiting for.
const (
	isNext      = 1
	isPreparing = 2
	isWaiting   = 3
)

// Data is a whole competition.
type Data struct {
	People     []Person // the removed ones too
	Categories []Category
	Classes    []Class
	Info       map[string]string

	systems []*ownSystem // what somebody has written, in the order of their numbers
	fights  []fight
	moves   map[int32][]Moved // by athlete
}

// Moved is one time an athlete changed category, or was left in a wrong one by whoever weighed.
type Moved struct {
	index  int32
	At     int64  `json:"at"` // seconds since 1970
	From   string `json:"from"`
	To     string `json:"to"`    // empty: stayed
	Where  string `json:"where"` // atScale or atMain
	Weight int32  `json:"weight"`
}

const atScale, atMain = "scale", "main"

// Change is saved all together or not at all.
type Change struct {
	Add, Update       []Person
	Erase             []int32 // athletes, for good
	AddCat, UpdateCat []Category
	DropCat           []int32   // with their matches
	Undrawn           []int32   // categories whose matches go, before Fights come
	Gone              []fightID // single matches, so too
	Fights            []fight   // new ones and changed ones
	Info              map[string]string
	Classes           [][]any // all the ages and weights, instead of those there are
	Moves             []Moved
	Systems           []*ownSystem // instead of those with the same numbers
}

// Store keeps a competition.
type Store interface {
	Load() (*Data, error)
	Save(Change) error
	// Changed tells if another program has written to it since the last Load or Save.
	Changed() (bool, error)
	// Copy is the whole file as it is now.
	Copy() ([]byte, error)
	// Raw is the competitors and the categories as they are, for the check.
	Raw() (people, categories *rawTable, err error)
	Close() error
}

// Settings are what this computer remembers.
type Settings struct {
	File     string `json:"file"`             // the competition that is open
	System   *int   `json:"system,omitempty"` // one of Systems, chosen with the first competition
	Password string `json:"password"`         // for other devices, not as it was typed
	Extra    Extras `json:"extra"`
	Still    bool   `json:"still"` // Automatic Match Delay is off
	Format   Format `json:"format"`
	// How a text file was read the last time.
	Text *TextFile `json:"text,omitempty"`
	// For the web pages with the results.
	Links  []ExtraLink `json:"links,omitempty"`
	Limits AgeLimits   `json:"limits"`
}

// Extras are what JudoShiai does not have. All of it is off until someone turns it on.
type Extras struct {
	Bar     bool `json:"bar"`     // search while typing, and only those without a weight (deviation D-40)
	Count   bool `json:"count"`   // how many of a category are weighed (deviation D-41)
	Place   bool `json:"place"`   // the place has a column of its own (deviation D-51)
	Rest    bool `json:"rest"`    // the rest is counted down on the tab Matches (deviation D-61)
	Site    bool `json:"site"`    // a new page with the results, for phones too (deviation D-73)
	Online  bool `json:"online"`  // the results are shown on the web while the competition goes on (deviation D-79)
	Rules   bool `json:"rules"`   // what the rules of a year mean is told in the properties (deviation D-142)
	Log     bool `json:"log"`     // everything that is changed is logged, with the program and the screen (deviation D-149)
	Check   bool `json:"check"`   // a warning in the database check opens the competitor (deviation D-150)
	Several bool `json:"several"` // other computers work in the same competition and can take it over (deviation D-151)
	Clubs   bool `json:"clubs"`   // the clubs in a list, to change and to merge (deviation D-164)
	Import  bool `json:"import"`  // who would be added is shown before anything is read in (deviation D-175)
	Teams   bool `json:"teams"`   // the window for a team is emptied, and a team's own come first when somebody is changed (deviation D-195)
	Weigh   bool `json:"weigh"`   // the scale asks when the category is wrong, and the list shows who has moved or has to
}
