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

## Later: switches

Everything new is off from the start, so that the program behaves as JudoShiai until the organiser turns
something on. First candidate: search by last name. JudoShiai 4.4.2 already answers that question
(MSG_LOOKUP_COMP, up to 8 hits); JudoWeight never asks it.

## How it was compared

2026-12-30: five weigh-ins (no control, OK, NOK, another category, by number, comma) done in the real
JudoWeight 4.4.2 and here, each against its own JudoShiai 4.4.2 with the same file. The ten messages were
the same byte for byte except the sender's number, and all athletes in the two files were equal after.
Weights and the correction table are tested against answers from the original C functions
(`internal/weigh/testdata`).
