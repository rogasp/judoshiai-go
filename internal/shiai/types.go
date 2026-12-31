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
	HideName    = 0x400
)

// Numbers: 1 is a bye and athletes start at 10, categories at 10000.
const (
	firstPerson   = 10
	lastPerson    = 8191
	firstCategory = 10000
	lastCategory  = 0xffff
	realPerson    = 9 // from here on someone who can fight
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
}

// Class is one weight of one age group: what the categories are made from.
type Class struct {
	Age        int32
	Name       string
	Flags      int32 // 1 men, 2 women
	Weight     int32
	WeightText string
}

// fight is what this part needs to know of a match.
type fight struct{ category, blue, white, bluePoints, whitePoints, deleted, comment int32 }

// Data is a whole competition.
type Data struct {
	People     []Person // the removed ones too
	Categories []Category
	Classes    []Class
	Info       map[string]string

	fights []fight
}

// Change is saved all together or not at all.
type Change struct {
	Add, Update       []Person
	Erase             []int32 // athletes, for good
	AddCat, UpdateCat []Category
	DropCat           []int32 // with their matches
	MovedCat          []int32 // to another mat: their matches are no longer the next ones
	Info              map[string]string
}

// Store keeps a competition.
type Store interface {
	Load() (*Data, error)
	Save(Change) error
	// Changed tells if another program has written to it since the last Load or Save.
	Changed() (bool, error)
	Close() error
}

// Settings are what this computer remembers.
type Settings struct {
	File     string `json:"file"`             // the competition that is open
	System   *int   `json:"system,omitempty"` // one of Systems, chosen with the first competition
	Password string `json:"password"`         // for other devices, not as it was typed
	Extra    Extras `json:"extra"`
}

// Extras are what JudoShiai does not have. All of it is off until someone turns it on.
type Extras struct {
	Bar   bool `json:"bar"`   // search while typing, and only those without a weight
	Count bool `json:"count"` // how many of a category are weighed
	Fit   bool `json:"fit"`   // the weight green or red, for the category
	Move  bool `json:"move"`  // a weight moves the athlete to the category it is right for
}
