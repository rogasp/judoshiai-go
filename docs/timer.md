# The clock

Clock, points and holds as in JudoTimer, on any screen: `/timer`, or `/timer?mat=2` for a certain mat.

## How it works

The rules of the clock run in the page (`engine.js`), not in the program in the hall. The clock and the
scoring go on when the network is gone. A result waits on the screen until it has been delivered. One that
is left from before, or from when another screen took over, is only sent after a question.

One screen runs the clock of a mat. Every other screen with the same mat follows it, and can take over,
after a question. The screen tells the program how it stands each time something happens, and every three
seconds. Loading the page again goes on where it was.

The program (`internal/timer`) has one connection to JudoShiai for all the mats, as program type TIMER.
It sends each result once, and again after 14 seconds if JudoShiai still asks for the same match.

## Other programs that listen to a JudoTimer

They hear what a JudoTimer would say, so a slave JudoTimer and the hall program of CompDesk work with it.
The first mat gets JudoTimer's own port, 2312, and is announced as a JudoTimer. Every mat after that has
the next free port and is announced as `JudoTimer tatami=2 port=2313`, without the word "master": programs
that know of one mat at each address would else show the wrong mat. They are announced on every network the computer is on, and
only with `--lan`: without it nobody else can listen, and a program on the same computer must be told the
address, for the hall program `1=127.0.0.1, 2=127.0.0.1:2313`. Off in `--demo`.

Compared with JudoTimer 4.4.2 on 2026-12-30, with the same keys: the same results in JudoShiai, and the
same messages apart from their order within one moment.

After "Switch sides" a JudoTimer goes on giving the names in the old order to those who listen, and so do we:
their pictures have the points on the wrong side until the match is over. The result is right.

## Different from JudoTimer, on purpose

| JudoTimer | Here | Why |
|---|---|---|
| The right button takes a point away | Also a press that lasts half a second | Tablets and phones |
| Ctrl+N and Ctrl+W | 0, and the menu | The browser keeps them for itself |
| Letters by the height of the window alone | Smaller on a screen that stands up | The digits would run into each other |
| Without the question about a new match, a result gets the technique chosen last | No technique | It belongs to another match |
| Several golden scores: the last one's time counts | The times are added | It is the length of the match |
| Sends its board again every four seconds | Only what is new | One who connects gets it all |
| No sign that the connection is lost when the menu is hidden | The lamp comes back | Someone must know |

## Extra functions, off until the organiser turns them on

Control panel (large buttons on tablets and phones), new board, undo, flags. They hold for all the clocks.

## Good to know

A tablet goes dark by itself after a while: the page can only prevent that at a secure address (https),
so set it in the tablet. The clock is right again when the screen is lit.

## Not built

Video, sound, advertisements, SVG and own layout files.
