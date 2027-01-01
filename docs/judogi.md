# The judogi control

The control of the judogi before the match, as in JudoJudogi, on any screen: `/judogi`. Several screens can be used
at once, beside JudoJudogi too.

## How it works

Choose the mats under Preferences, *Show Tatami*. No mat is chosen from the start, as in JudoJudogi. The choice is
kept on the screen. The next three matches of each mat are shown, as the main program sends them.

Scan or write the ID. The name is shown, and the athlete is yellow among the matches. *OK* makes the name green. *NOK*
makes it red with a line through it. *No match soon* means that the athlete is not in the matches on the screen. The
right button on the matches asks for all of them again.

The mark belongs to the match, not to the athlete: the judogi is controlled again before the next one. Scan again to
correct a mark. An *OK* for the judogi at the scale counts as approved in every match. A *NOK* at the scale is not
shown here. A mark made at the scale after the draw is seen when the matches are sent again, as in JudoShiai: use the
right button on the matches.

The program (`internal/judogi`) has one connection to the main program, as program type JUDOGI, for all the screens,
and only while one of them is open. The main program can be JudoShiai or ours (`internal/shiai/judogi.go`), and ours
works with JudoJudogi.

Compared with JudoShiai and JudoJudogi 4.4.2 on 2027-01-01, in both directions: the same marks in the file.

## The clock

What the clock does with the marks: [the clock](timer.md#the-judogi-control).

## Different from JudoJudogi, on purpose

Every difference, with its reason and number, is in [deviations.md](deviations.md).

## Extra functions, off until the organiser turns them on

*Touch the name*: choose in the list instead of scanning, or search by name. Larger buttons, signs as well as colours,
and how many are left. It holds for all the screens.
