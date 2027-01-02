# The main program

Where the competition itself is run: `/main`. It is being built in parts. The first was the competitors,
the categories and the weigh-in. The second is a competition in pools, from the draw to the places. The third is
knockouts with every kind of repechage, and double and quadruple pools. The fourth is what is done by hand during the
day: results, the order of the matches and the draw. The fifth is [results and printing](results.md). Teams and systems of
your own still need JudoShiai.

The competition is a `.shi` file, the same as in JudoShiai 4.4.2, so it can be opened there at any time.
**Only one program at a time may have the file open.** Close it here first: *Tournament, Quit*.
JudoShiai does not notice that the file is open here, and opens it without a warning.

## What works

- *Tournament:* new, open, send in a file from another device, quit. All the properties. Under *Initialize*
  the rules are reset to those of a country. The ages, times and weights are changed, and reset, under
  *Categories, Properties*, as in JudoShiai. The tab *Team event* is saved, but teams are not built yet. A new competition starts with the country chosen last on this computer.
- *Tournament, Tournament Backup:* choose a folder, best on a memory stick. A copy is saved there when the competition is opened, after
  each result and weight, and when a competitor is changed. The latest 15 are kept. If the stick is taken out
  the lamp turns yellow, everything goes on, and the copies start again when it is back.
- *Competitors* also reads in from other files: everybody from another competition, only the weights, one athlete or a whole category
  with its matches, a text file, and JSON. The files are in the folder of the program, or are sent in from the screen in use. A backup
  is made first, except for a single athlete. `Show before import` among the extra functions shows who would be added before it is saved.
- *Tournament, Validate Database:* looks for double seedings, athletes and clubs, missing categories, typing errors, strange weights,
  different athletes with the same ID and uneven draws. It changes nothing.
- *Competitors:* new, change, search by last name, remove those without a weight, restore, delete for good.
- *Categories:* new, change, remove the empty ones, create from weight, age and gender.
- The row menu (right button, or a finger held on the row): expand, collapse, move to a category, remove.
  Ctrl and Shift choose several rows; a category stands for everyone in it.
- *Categories, Place to n Tatamis:* those without a mat are placed. Afterwards they are moved on the tab
  *Categories*: drag one to a mat. Dropped on another category it gets that one's group, in the empty space a
  new group. The groups are fought in order. The one with an anchor is on now and stays.
- *Drawing:* all of them, or those chosen in the list. Every system in the menu: up to 64 athletes, and 128 in *Double
  Repechage* and *IJF Quarter Final Repechage*. Seeded athletes and those of the same club are kept apart. What cannot be
  drawn is left as it was and named. *Remove Drawing* is in the row menu until the first match is fought.
- *Draw Manually* and *Edit Drawing*, in the row menu: press an athlete and then a number. Press a number that is taken to
  empty it. *Next* draws the one chosen, *Rest* all that are left. In a knockout *Edit Drawing* has scissors, that take
  out one without a place. When a knockout can be drawn better the program shows how: both *Apply* and *Cancel* save,
  the first one with the better draw.
- *Sheets:* the sheet of a category, and what is next on each mat. A large one has several pages: press the sheet for
  the next. Winners and losers go on by themselves, and so does one without an opponent. If a result is
  corrected so that a later match no longer holds, that one is undone and a window says so. The buttons 10, 7, 5, 3 and 1
  at the next match save the result at once. *X* takes back the last match of the mat.
- *Matches:* the matches to come. Red has another match before it, blue needs more rest. The winner of the last
  match is yellow until it is pressed. Drag a match to the upper or lower half of another one, on any mat or
  among the delayed. The menu (right button, or a finger held) says which is next, delays a match, and freezes the order
  of up to 40 matches. Dark yellow is frozen, pale yellow only moved to the mat.
- *Categories*, menu: *Move Matches* moves whole rounds to another mat. They are there in a paler colour.
- *Tatami 1, 2...:* all the matches of a mat, by group and category, with results. Right button on the points or the
  score: *Set score* for that side. On the time: *Set time*. Elsewhere: the comment. With a finger all of it is in the menu.
- *Print* in the row menus, *Print All*, *Print Schedule*, *Print Accreditation Cards*, the matches as CSV and the web pages
  with the results: [results.md](results.md).
- *Preferences:* which columns to show, *Automatic Sheet Update* (off, for each screen: the sheet follows the
  results), *Automatic Match Delay* (on: spreads the matches so that everyone can rest), the password, extra functions.

What is not built is grey in the menus and says so.

## Several main programs

An extra function, off from the start: *Preferences, Extra functions..., Several main programs*. Turn it on on each computer.

1. All the computers run the same version, started with `--lan`. The main computer has a password (*Preferences, Password*) and the competition open.
2. On the other one: *Tournament, Connect to the main computer...*, with the address that *Connected computers...* shows on the
   main computer, and its password. A competition open there is closed, its file stays.
3. Work on any of them. The file is only on the main computer. What is only done there says so.

When the main computer does not answer, a red line says since when. You can look at what was shown before but not change anything. If the computer
has stopped for good, press *Take over...* on one of the others. Compare with the protocols at the mats: what was done after
the copy is missing. Tablets that had opened pages from the old computer have to open them from the new one. JudoTimer and
JudoWeight look for the new one by themselves, but when a cable was pulled out they may hang on to the old one: start them again. An address that was typed in has to be changed.

When the old main computer is back it asks the others first, closes the competition and offers to connect. Its file is older now. It is not opened by itself
again, also when the other computer is off, and by hand only after a question. That works as long as the
computers keep their addresses on the network. Two competitions are never put together into one.

The connection is not encrypted, like everything else between the programs: use the hall's own closed network.

## Scales, boards and clocks

A physical scale can also be connected to this program: *Preferences, Scale Serial Interface...*, see
[the scale](scale.md#the-cable). Then the window of a competitor has a button with the weight. A weight from before the
window was opened is not shown.

While a competition is open here this computer is what JudoShiai is otherwise. It answers on TCP 2310, and
with `--lan` it tells the network so. Our own scale and a real JudoWeight find it by themselves, and the
weight is saved in the competition at once. With no competition open, the program follows a JudoShiai as
before. If JudoShiai runs on the same computer a competition cannot be opened: the port is taken.

Clocks get the next match and send the result back; boards get the matches to come. That goes for our own and
for real JudoTimer and JudoInfo. Brackets are not sent yet, and the web server of JudoShiai (port 8088) is not
here. A program that sends a whole new athlete over the protocol (`EDIT_OP_SET`) is not listened to.

## Who may use it

Whoever sits at the computer. Other devices need `--lan` and a password, chosen on the computer itself under
*Preferences, Password*. It is kept as PBKDF2-SHA256. Ten wrong ones in a minute close the door for a
minute. A device stays in for 16 hours, until the program is restarted or the password is changed. This is
not the password of the scale.

## The file

- The files are in `competitions` in the settings folder (`--data`). Before one is opened it is copied to
  `competitions/backup`, and the ten latest copies are kept. They have names in them, and so do
  those of *Tournament Backup*: delete them too when the competition is over. *Delete Removed* does not reach any copy.
- The log is beside the competition, `<name>.log`. It is never emptied by the program.
- Every change is saved all together or not at all, and is on the disk before the screen or the scale is
  told. JudoShiai does not wait for the disk.
- If another program writes to the file all the same, it is read again within two seconds and the log says so.
- Nothing in the code but `internal/shiai/file.go` knows that it is a `.shi` file.

## Different from JudoShiai, on purpose

Every difference, with its reason and number, is in [deviations.md](deviations.md).

## Extra functions

Off from the start: *Preferences, Extra functions...*

- **Search bar and filter.** Name, club, country and category while you type, and only those without a weight.
- **Club list.** In the menu *Competitors*: every club with how many it has, its abbreviation and its home town, which
  are kept in `clubs.txt` in the folder of the program. Clubs with almost the same name can be merged.
- **Count the weighed.** Each category shows how many are weighed.
- **Placing in a column of its own.** The place is in a column that can be sorted, not after the last name. Those
  without a place come last. On a phone, where there are no columns, it stays after the name.
- **Rest time in Matches.** What is left of the rest is counted down at the next match on each mat.
- **Right category at the weigh-in.** JudoShiai saves the weight and leaves the athlete there; only *Create
  Categories* moves someone, and only out of "?". With this on, our own scale asks when a weight is not right for the
  category, too heavy or too light: move to the right one (chosen from the start), stay, or move to any other. A drawn
  category cannot be chosen, and one who has a match cannot be moved. The weight is saved before the question.
  - The list gets the column *Status*. The scale is always there: green is right, red is wrong, black is not weighed,
    grey is weighed in a category whose limits are not in the properties. The arrow is there only for one
    who has moved (green) or has to (red). Press them for the weight, the right category and every move.
  - *Competitors, Moved competitors...* has all the moves, those made in this window too. They are kept in the
    `.shi` file in a table of our own, made with the first move. JudoShiai 4.4.2 opens, changes and keeps such a file.
    The moves are erased together with the athlete.
  - The scale needs no password for this. It can only decide about the one it has just weighed, once.
  - A real JudoWeight cannot ask: the athlete stays, and the list shows it.
- **Extended log.** Everything that is changed is on the tab *Log* and in `<name>.changes.jsonl` beside the competition: when, in which
  program, from which device, and from what to what. Search, choose program, mat or kind, press a heading to sort.
  The name and the details of an athlete who is deleted with *Delete Removed* are taken out of it. Turned off, it stops and the file stays.
- **Open from the check.** A warning in *Validate Database* opens the competitor, and the check is made again afterwards.
- **Show the results on the web.** The competition at an address, while it goes on: [results](results.md#on-the-web).

The colour of the *name* is JudoShiai's own: green for control OK, red for NOK. What the control stands for is
up to the organiser.

## How it was compared

2026-12-31, the fourth part. The functions behind the windows and menus of JudoShiai 4.4.2 were called in a container,
in random order and with the same clock and random numbers in both. The windows themselves were not pressed one by one:

- Nine competitions with 160 steps each: dragging, freezing, delaying, moving rounds, points, scores, times and
  taking back. The same rows in the file and the same order on every mat after each step (`TestByHandAsRecorded`).
  Left out is *X* when the next match lacks an athlete (D-62), and who is named as the winner in the cases of D-59.
  The tests turn the fault in D-58 on, and it has tests of its own.
- 193 draws by hand, with scissors and with better draws that were taken or not: the same one in every place after
  each press, and the same matches (`TestDrawByHandAsRecorded`).

The third part, against JudoShiai 4.4.2 in a container:

- About 300 categories drawn with the same random numbers in both: the same place for everyone (`TestDrawsTheSame`).
- 94 categories, each of the 17 systems in every size and all double and quadruple pools, about 2,700 results with
  corrections and matches where both were out: the same matches after each one (`TestGoesOnTheSame`).
- Six competitions with knockouts and pools on the same three mats, about 950 results, and in three of them athletes
  taken out and in again while it goes on: the same next match, order on the
  boards, rest, rounds and rows in the file after each one (`TestAsRecorded`).
- The 164 pages of the sheets of the 94 categories were laid beside those of JudoShiai.

The second part, against JudoShiai 4.4.2 in a container:

- The same results were sent to both, match by match, in four competitions, one of them with *Automatic Match
  Delay* off. The next match, the order on the boards, the rest, the points and the places were the same after
  each one (`TestAsRecorded`, `TestPlacesAsJudoShiai`).
- *Place to n Tatamis* with one, two, three and five mats: the same mat and group for every category
  (`TestPlacedAsJudoShiai`).
- 160 draws of each of 13 kinds of categories: every one can come out of ours, and as often (`TestDrawsAsJudoShiai`).
- Two real JudoTimer and a JudoInfo were connected to this program. They showed the matches, the results came
  back, and they found the program again when it had been restarted.

The first part:

2026-12-30, against JudoShiai 4.4.2 in a container without a network, once with each of the 14 drawing
systems. Each time a file with 104 made-up athletes got random weights, years, genders and entered categories,
and both programs got a copy of it.

- 104 questions, weights and searches over the protocol: the same answers, the estimated category included.
- *Create Categories* in both: the tables of athletes and categories were equal in every column.
- The text for how each category will be drawn was the same as what JudoShiai then drew.
- A file changed here opened in JudoShiai with everything in place.
- The program was killed while it was writing, again and again: the file was whole and no weight that had
  been confirmed was missing (`TestKilled`).
