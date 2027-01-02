# What is new

[På svenska](CHANGELOG.sv.md)

Every change that somebody in the hall can notice, the newest first. There is no numbered version yet: the headings are the
days when the changes came here. What differs from JudoShiai has a number, such as D-87, in [docs/deviations.md](docs/deviations.md).
**Extra** means a function that JudoShiai does not have. It is off until the organiser turns it on.

## 2027-01-02

### Corrected

- *Sheets* and the info board show the matches of a category with a system of its own. Only the heading was there.
- The system of a category cannot be changed in its window when it is drawn, as in JudoShiai. Remove the drawing first.
- *Sheets* shows the heading of a category that is not drawn, as in JudoShiai. It was empty.

### New

- **Load Custom Systems** in the *Tournament* menu: choose a folder, or files on a tablet or a phone. The systems are then in the lists of systems for a category and under *Default systems*. A drawing with them can be made by the program or by hand.
- **Sheets of your own** in SVG are filled in and printed. If a system has no sheet one is made, which you can save and change. *Messages* says what was read and what is wrong, with the line (D-197, D-198, D-199, D-200, D-201, D-202, D-203, D-204, D-205, D-206, D-207, D-208, D-209, D-210, D-211, D-212, D-213, D-214, D-215, D-216, D-217).
- **New Team Category and New Team** in the *Categories* menu. You choose the weight classes and then add one team after the other.
- **Change competitor** in a match between teams: right-click the name, or hold a finger on the match. *Hikiwake* is a button in *Set score*.
- **Team events:** the weight classes are fought one by one, and the teams get their result from them. An extra match is drawn when two teams are equal (D-176, D-177, D-178, D-179, D-180, D-181, D-182, D-183, D-184, D-185, D-186, D-187, D-188, D-189, D-190, D-191, D-192, D-193, D-194, D-196).
- **Everybody from another competition** can be added, with or without weights, or only those weighed. Athletes who are there twice can be cleaned up at the same time (D-166).
- **Weights from another competition**, for those who weigh in on a computer of their own. Weights that differ are shown in one list and are not changed (D-167).
- **Choose from another competition:** one athlete, or a whole category with its draw, matches and results (D-168, D-172).
- **Competitors from a text file**, for example from a spreadsheet. You choose which column is what, and the choices are remembered (D-169, D-170, D-171, D-174).
- **JSON:** weights and athletes are read in from files, and all competitors can be written to one (D-173).
- A backup of the competition is made before anything is read in, except for a single athlete.

### Extra

- **Public screen** in the clock: *Preferences*, *Open public screen* opens the board for the audience and the referees on screen 2, without a menu. It only shows. The same choice closes it (D-218).
- **Easier teams:** the window for a new team is emptied after every team, and at a change those in the same team come first (D-195).
- **Show before import:** a list of who is new, who is there already and who has the same name as someone in another club, before anything is saved (D-175).

## 2027-01-01

### Corrected

- **Places and medals.** Older competition files counted other points in a pool than JudoShiai. Their settings are now brought up to date when the file is opened, and a backup is made first.
- *Medal only if a contest was won* now also follows an exception for one age group.
- With *Two pool bronzes* on, the first four in a pool are in the list of results also without a win, as in JudoShiai.
- The medal sheet is right after a double hansoku-make and after a walkover.
- "Three matches for two" in an older file now gives Best of 3.
- Everybody gets the rest between matches that is set. JudoShiai forgets it for some athletes (D-95).
- *Remove Drawing* leaves teams and systems of one's own alone, as this program cannot draw them again yet (D-90).
- Under *Delayed* in *Matches* stand the round, and the mat that the match has been moved to, such as "T1:Final", as in JudoShiai.
- The info board has the bracket and the flags from this program itself, and long names end at their own place (D-130 to D-135).

### New

- **Move Medal Matches** sends the finals, the bronze matches and the last match of a pool to a mat of your choice, or lets them wait (D-165).
- **Bar Code Search** opens the competitor on the card, or the cards of a coach's competitors. The window is ready for the next card at once (D-162).
- **The columns** in the list can be moved, and there are three for comments (D-163).
- **The clubs are offered** while the name of one is typed (D-156).
- **How names and clubs are written:** club, country or both, three orders of the name, and abbreviations from a file *clubs.txt*. Also weights, grades and *Pool Style 2* on the sheets. One window shows what it will look like, and it counts in the lists, on the info boards, on paper and on the web (D-155, D-157, D-158, D-161).
- **Sheets in windows of their own**, several at once, with print and zoom. They follow the matches by themselves (D-159, D-160).
- **Letters for the mats** (A, B, C), and *Mirror Tatami Order* for the one who sits on the other side.
- **Tournament Backup:** a copy in a folder, best on a memory stick, after each result and weight. The latest 15 are kept. The folder is remembered, and the lamp turns yellow if the stick is out (D-143, D-144, D-145, D-148).
- **Validate Database** looks for double athletes and seedings, typing errors, strange weights and uneven draws (D-146).
- **A log file** beside the competition (D-147).
- **All properties of the competition** can be changed: date format, rules, points, pools, team events, default systems, grade names and colours. *Cancel* takes back what *Apply* filled in. Team events are saved, but teams cannot be run yet (D-137, D-140).
- **Age groups, times and weights** can be changed, under *Categories, Properties* and with *Edit* in the window of a category. Women and men with the same age text both stay, and the clock gets new times at once (D-136, D-138, D-139).
- **Colours** of the categories and the rounds: *Show Colors* and *Init Colors* in the menu *Categories*, and *Color...* in the row menu (D-141).
- **Judogi control**, at `/judogi`: scan or type the number, then OK or NOK. A sign blinks on the clock for the one who is not approved (D-81 to D-89).
- **The scale on a cable**, with the four kinds that JudoWeight knows. The page says when the cable is out, and finds the scale again by itself (D-110 to D-113). Tried with a made-up scale only.
- **Labels after the weigh-in**, plain or from an SVG template (D-114, D-115).
- **The whole program laid beside JudoShiai**, line by line: [docs/parity.md](docs/parity.md).

### Extra

- *Club list*: change abbreviations and home towns in the program, and merge a club that is spelled in two ways (D-164).
- The clock waits for the judogi control. Only a click on *Start anyway* starts the match then, never a key (D-87).
- Touch the name instead of scanning, in the judogi control (D-86).
- Change competitors at the scale (D-116).
- Clear the weight when the scale is empty (D-118).
- *Explain the rules*: a question mark at 2017, 2018 and 2025 tells what the rules mean, and that the clock has a choice of its own (D-142).
- *Extended log*: everything that is changed, from what to what, in which program and from which device. With search, filters and sorting (D-149).
- *Open from the check*: press a warning in *Validate Database* to open the competitor (D-150).
- *Several main programs*: several computers work in the same competition. One is the main computer and has the file, the others get copies all the time and can take over if it stops. That never happens by itself, and the old main computer closes the competition when it is back (D-151 to D-154).
- Show the results on the web while the competition goes on, on CompDesk's live page. Needs an account (D-79). Standard pages that look like JudoShiai's are prepared but cannot be chosen yet (D-80).

## 2026-12-31

### New

- **The main program**, at `/main`: open or make a competition, competitors, categories and weigh-in.
- **Draw and matches:** pools, double and quadruple pools, Best of 3, and knockouts with repechage. Sheets and places.
- **The competition day:** correct a result, move and delay matches, draw by hand.
- **Results:** printing to PDF and PNG, web pages with the results, and a timetable.

### Corrected

- After a rest the clock has the time of the match at once (D-56).

### Extra

- The place as a column of its own in the list of competitors.
- The scale asks what to do when the weight is wrong for the category (D-09).

## 2026-12-30

The first version.

- **The scale**, at `/weight`, **the info board**, at `/info`, and **the clock**, at `/timer`. They work together with JudoShiai.
- **Extra:** search by last name on the scale, a new layout, flags, expected times and one's own club on the info board, and large names, a control panel, undo and flags on the clock.
