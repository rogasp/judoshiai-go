# The scale

One program runs on a computer in the hall. It speaks JudoShiai's own protocol (TCP 2310, message
format 5, releases 4.3.1 to 4.4.2) and shows the scale as a web page. Each open page is a station with
its own connection, as each JudoWeight has. JudoShiai takes 32 programs; we use at most 16.

## Different from JudoWeight, on purpose

| JudoWeight | Here | Why |
|---|---|---|
| Keeps the previous athlete until the next answer comes | Forgets at once | A quick OK gave the person before the weight 0 |
| Takes answers to questions from other scales | Only its own | Another scale's unknown ID emptied the screen |
| Lamp green or red | Yellow too: looking, or an answer is more than 3 s late | |
| A message being sent when the connection breaks is lost | Sent again | Setting the same weight twice does no harm |
| Lamp knows only JudoShiai | Red also when the page has lost the program | A tablet that has slept |

The same, also where it could be better: an ID that does not exist gives an empty name, a weight outside
every category gives an empty category, a missing translation is shown in English, and an empty row in the
correction table counts as an empty scale showing 0.

## Not built

- The serial cable to a physical scale. The part that reads the characters is there and tested.
- Printing labels, SVG templates, multicast. The menu says "Not built yet".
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

## How it was compared

2026-12-30: five weigh-ins (no control, OK, NOK, another category, by number, comma) done in the real
JudoWeight 4.4.2 and here, each against its own JudoShiai 4.4.2 with the same file. The ten messages were
the same byte for byte except the sender's number, and all athletes in the two files were equal after.
Weights and the correction table are tested against answers from the original C functions
(`internal/weigh/testdata`).
