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

Every difference, with its reason and number, is in [deviations.md](deviations.md).

## Extra functions, off until the organiser turns them on

Control panel (large buttons on tablets and phones), new board, undo, flags, adding up the times of several golden scores, waiting
for the [judogi control](judogi.md), and the public screen.
They hold for all the clocks.

## The public screen

The audience and the referees see the board on a second screen, which must extend the first, not repeat it.
By hand, as in JudoTimer: open the clock of the same mat in a second window, move it to screen 2, choose *Slave mode*,
then Ctrl+M for no menu and F for full screen.

With the extra function *Public screen* there is *Open public screen* under Preferences. The window looks like the clock,
follows it and cannot change anything. Chrome and Edge ask once for leave to put it on screen 2; in other browsers it is
moved by hand. Press it once for full screen. The same choice in the menu closes it. If the last press was on the public
screen the keys go there: the clock then shows a yellow line to press. On a tablet or a phone the choice shows an address to open on
another screen.

## The judogi control

*Require judogi control* under Preferences is as in JudoTimer: the name of one who is not approved is shown, and a
sign blinks at the name before the match. The match can still be started.

With the extra function *The clock waits for the judogi control* neither the clock nor a hold starts before both are
approved. A line below the board says who is missing, with the button *Start anyway*. Only a click or
a finger on that button starts the match then, never a key, so that nobody starts it by mistake with Space. The log says who was missing. It never waits:

- without contact with the main program, as nobody could be approved then
- without a match with two names
- in golden score, or after the match has begun once, also on a screen that takes over

## Good to know

A tablet goes dark by itself after a while: the page can only prevent that at a secure address (https),
so set it in the tablet. The clock is right again when the screen is lit.

## Not built

Video, sound, advertisements, SVG and own layout files.
