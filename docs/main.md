# The main program

Where the competition itself is run: `/main`. It is being built in parts. This is the first: the
competitors, the categories and the weigh-in. Drawing, sheets, matches and results still need JudoShiai.

The competition is a `.shi` file, the same as in JudoShiai 4.4.2, so it can be opened there at any time.
**Only one program at a time may have the file open.** Close it here first: *Tournament, Quit*.
JudoShiai does not notice that the file is open here, and opens it without a warning.

## What works

- *Tournament:* new, open, send in a file from another device, quit. In the properties: *General* and *Initialize*,
  where the rules are reset to those of a country. The ages and weights have their own button for that, under
  *Categories, Properties*, as in JudoShiai. A new competition starts with the country chosen last on this computer.
- *Competitors:* new, change, search by last name, remove those without a weight, restore, delete for good.
- *Categories:* new, change, remove the empty ones, create from weight, age and gender.
- The row menu (right button, or a finger held on the row): expand, collapse, move to a category, remove.
  Ctrl and Shift choose several rows; a category stands for everyone in it.
- *Preferences:* which columns to show, the password, extra functions.

What is not built is grey in the menus and says so.

## Scales, boards and clocks

While a competition is open here this computer is what JudoShiai is otherwise. It answers on TCP 2310, and
with `--lan` it tells the network so. Our own scale and a real JudoWeight find it by themselves, and the
weight is saved in the competition at once. With no competition open, the program follows a JudoShiai as
before. If JudoShiai runs on the same computer a competition cannot be opened: the port is taken.

Matches, results and brackets are not sent yet, so boards and clocks have nothing to show from here. A
program that sends a whole new athlete over the protocol (`EDIT_OP_SET`) is not listened to.

## Who may use it

Whoever sits at the computer. Other devices need `--lan` and a password, chosen on the computer itself under
*Preferences, Password*. It is kept as PBKDF2-SHA256. Ten wrong ones in a minute close the door for a
minute. A device stays in for 16 hours, until the program is restarted or the password is changed. This is
not the password of the scale.

## The file

- The files are in `competitions` in the settings folder (`--data`). Before one is opened it is copied to
  `competitions/backup`, and the ten latest copies are kept. They have names in them: delete them too when
  the competition is over.
- Every change is saved all together or not at all, and is on the disk before the screen or the scale is
  told. JudoShiai does not wait for the disk.
- If another program writes to the file all the same, it is read again within two seconds and the log says so.
- Nothing in the code but `internal/shiai/file.go` knows that it is a `.shi` file.

## Different from JudoShiai, on purpose

Every difference, with its reason and number, is in [deviations.md](deviations.md).

## Extra functions

Off from the start: *Preferences, Extra functions...*

- **Search bar and filter.** Name, club, country and category while you type, and only those without a weight.
- **Count the weighed.** Each category shows how many are weighed.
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

The colour of the *name* is JudoShiai's own: green for control OK, red for NOK. What the control stands for is
up to the organiser.

## How it was compared

2026-12-30, against JudoShiai 4.4.2 in a container without a network, once with each of the 14 drawing
systems. Each time a file with 104 made-up athletes got random weights, years, genders and entered categories,
and both programs got a copy of it.

- 104 questions, weights and searches over the protocol: the same answers, the estimated category included.
- *Create Categories* in both: the tables of athletes and categories were equal in every column.
- The text for how each category will be drawn was the same as what JudoShiai then drew.
- A file changed here opened in JudoShiai with everything in place.
- The program was killed while it was writing, again and again: the file was whole and no weight that had
  been confirmed was missing (`TestKilled`).
