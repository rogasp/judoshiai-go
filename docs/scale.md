# The scale

One program runs on a computer in the hall. It speaks JudoShiai's own protocol (TCP 2310, message
format 5, releases 4.3.1 to 4.4.2) and shows the scale as a web page. Each open page is a station with
its own connection, as each JudoWeight has. JudoShiai takes 32 programs; we use at most 16.

## Different from JudoWeight, on purpose

Every difference, with its reason and number, is in [deviations.md](deviations.md).

The same, also where it could be better: an ID that does not exist gives an empty name, a weight outside
every category gives an empty category, a missing translation is shown in English, and an empty row in the
correction table counts as an empty scale showing 0.

In Swedish the menu has our own words where JudoShiai has none, such as *Skriv ut etikett*.

## The cable

*Preferences, Scale Serial Interface...* has the fields of JudoWeight: in use, device, speed and type. The cable goes to
the computer that runs the program. The weight is shown on the button beside the field on the screen where *In Use* is
ticked. Press the button, or the space bar on it, to take the weight. As in JudoWeight the tick is not remembered when
the program is started again, the rest is.

| Type | A weight ends with | Asked once a second with |
| --- | --- | --- |
| Normal | CR | nothing |
| Stathmos/Allvåg | 0x1E, whole grams | 0x05 |
| AP-1 | `k`, 0x04 or 0x03. 0x06 is answered with 0x11 | 0x05 |
| My Weight | `k` or CR | 0x0D |

Always 8 bits, no parity, one stop bit, with the signals RTS and CTS. A weight of 5 kg or less, or 300 kg or more, is
not taken. On Linux the user has to be in the group that may use the port, often `dialout`.

The main program has the same dialog, and then a button with the weight in the window of a competitor.

It is written with `golang.org/x/sys`, which was in the program already through the database.

Not tried: a real scale, and the cable on Windows. That part is compiled and follows the same calls as the original.

## The label

With *Print label* on, the browser's print window is opened when JudoShiai has confirmed the weight. Without a template
the label has the time and the weight. A template is an SVG file:

| In the template | On the label |
| --- | --- |
| `%c-first`, `-last`, `-club`, `-country` | the competitor |
| `%c-weight` | `65.35` |
| `-s` | a space |
| `-'text'` or <code>-&#124;text&#124;</code> | the text |
| `%d` | date and time |
| `!` | ends the tag when a letter comes after it |

They are put together: `%c-first-s-last-s-club`. `weight-label.svg` is JudoShiai's own example and is in the dialog.

The size is as in JudoWeight: a template of 74 × 52 mm is printed 92 × 65 mm. *Fit page* makes it as large as the
paper, in both directions. For labels, choose the size of the label in the print window, and *No margins* and *Fit
page*.

The browser shows its print window every time, as JudoWeight does. It can be left out by starting Chrome or Edge with
`--kiosk-printing`, and then the standard printer is used.

## Not built

- Multicast, the camera as a reader of codes, and weighing without the program.
- Message format 7 (JudoShiai 4.5, not released).

## Extra functions

Everything JudoShiai does not have is off from the start, so the program behaves as JudoShiai until the
organiser turns something on: Preferences, "Extra functions...". The choice is for all pages the program
shows, and asks for the password when there is one. That menu row is always there.

**Search by last name.** Two letters or more in the ID field ask JudoShiai (MSG_LOOKUP_COMP, type 20).
JudoWeight never does. JudoShiai 4.4.2 looks at the start of the last name only, 15 bytes, and gives at
most eight.

- Only the name is sent. With the empty room for the answer after it, 700 bytes, the message does not fit
  JudoShiai's 512 bytes for each connection, and the answer is empty.
- The answer has JudoShiai's own number for each athlete, but JudoShiai can only be asked by ID and tries
  the number after that. We ask for "+14", so that someone whose ID is 14 does not come instead, and take
  no other athlete than number 14 as the answer. Tried against 4.4.2 with that very case.
- A search is not kept in line while the connection is down.

**Change competitors at the scale.** A tab where a competitor is found by ID or by the start of the last name, and can
be corrected, or added. It is what JudoShiai has on its own web page, and sends the same message (EDIT_COMPETITOR with
operation 1). JudoShiai does not answer it, so we ask for the competitor again and compare.

- The password is asked for once on each screen, if there is one. Without one, everybody who can open the page can
  change competitors: set a password when the program is started with `--lan`.
- The message has room for 31 bytes in names and clubs and 19 in the other texts. With a real JudoShiai a longer club or
  comment is cut when anything about that competitor is saved here, as on JudoShiai's own page.
- Nothing is kept in line while the connection is down.
- Ten wrong passwords in a minute, from all screens together, and nobody gets in until a minute has passed.

**Clear the weight when the scale is empty.** JudoWeight only listens to weights over 5 kg and under 300 kg, so the
last weight stays on the button when somebody steps off, and the next one can get it by mistake. With this on, the
button goes back to "---" when the scale says 5 kg or less, and "---" cannot be put in the field. What is already in the
field stays, so one may step off before *OK*. The button in the main program does the same. A scale that only
speaks when somebody stands on it never says that it is empty, and then nothing changes.

## How it was compared

2027-01-01: JudoWeight 4.4.2 with a made-up scale at the other end of the cable, all four types, 9600 to 115200. What
it showed after each of 42 lines is in `internal/weigh/cable_test.go`. Its labels were written to PDF files by its own
drawing code, without template, with the example, and with *Fit page* and *No margins*, and measured beside ours.

2026-12-30: five weigh-ins (no control, OK, NOK, another category, by number, comma) done in the real
JudoWeight 4.4.2 and here, each against its own JudoShiai 4.4.2 with the same file. The ten messages were
the same byte for byte except the sender's number, and all athletes in the two files were equal after.
Weights and the correction table are tested against answers from the original C functions
(`internal/weigh/testdata`).
