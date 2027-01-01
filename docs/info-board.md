# The info board

The matches to come on each mat, as JudoInfo shows them, on any screen: `/info`. All the screens share
one connection to JudoShiai (program type INFO), so twenty televisions take one of its 32 places.

JudoShiai sends the matches as numbers. The names are asked for one at a time, ten a second, and less
often when another info board is asking, because JudoShiai sends every answer to all of them.

Each screen keeps its own choices: view, mats, mirroring, colours, font, language. Until a screen has
chosen mats it shows the ones that have matches, as JudoInfo does.

## Different from JudoInfo, on purpose

Every difference, with its reason and number, is in [deviations.md](deviations.md).

## The same, also where it could be better

JudoShiai tells the info boards when the timekeeper cancels a rest (message 12). JudoInfo has that part
switched off in its source and waits for the next list of matches. So do we.

The handbook says that the names of the match that is on are red in the bracket. They are not in 4.4.2: that
part is switched off in its source too. The picture is made anew when the next match comes up, not when a name
is changed.

The age limits and *Do not show the name* are for the web pages with the results. JudoShiai does not use them for
this picture, nor for the names of the matches, and neither do we. The grade is always on the picture from our own
main program: whether it is hidden is kept by the screen where that was chosen.

Until a mat has had its first winner the box for it is green. Mats are ticked in the menu only when somebody has
chosen them, and the last one taken away gives back the mats that have matches.

## Not built

SVG templates, and the video stream (`-mjpeg`). A real JudoInfo that follows our main program gets everything but
the bracket: it asks for that at port 8088, which we do not open. Brackets of categories with teams or with a
system of somebody's own making are not drawn.

## Extra functions

All off from the start. The organiser says which of them the screens may use (Preferences, "Extra
functions...", with the password when there is one). Then each screen chooses for itself; on
the screen where the organiser turned it on, it is used at once.

- **New layout.** The match that is on is the largest, then those who should get ready.
- **Flags.** The country is not in what JudoShiai sends to an info board. Asking for each athlete as the
  scale does would show that athlete on every real JudoWeight in the hall, so we read the list from
  JudoShiai's own web pages (8088) once a minute. When those have a password there are no flags. Our own main
  program gives them straight away.
- **Approximate time.** From the time between the last ten results on the mat, the one in the middle, so
  that a break does not count. Four minutes until three matches have ended. Nothing is shown before the
  first result, or half an hour after the last one.
- **Highlight a club.**

## Tried

Against JudoShiai 4.4.2 with 104 made-up athletes on three mats: 60 of 60 rows the same as what it sent,
before and after played matches; brackets, flags and the file too. The three views were compared with
pictures of the real JudoInfo. Team events are only tested with made-up messages.

On 1 January 2027 again, with up to seven real JudoInfo beside ours. On a made-up server: all views, all rounds, one
to four mats, letters for the mats, rests and long names. On JudoShiai 4.4.2: results, brackets, JudoShiai away and
back, and the file, the same byte for byte. On our own main program: results, a match moved to another mat, a match
set as the next, frozen matches and new names. Not tried: a real television, a competition day.
