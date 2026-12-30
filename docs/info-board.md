# The info board

The matches to come on each mat, as JudoInfo shows them, on any screen: `/info`. All the screens share
one connection to JudoShiai (program type INFO), so twenty televisions take one of its 32 places.

JudoShiai sends the matches as numbers. The names are asked for one at a time, ten a second, and less
often when another info board is asking, because JudoShiai sends every answer to all of them.

Each screen keeps its own choices: view, mats, mirroring, colours, font, language. Until a screen has
chosen mats it shows the ones that have matches, as JudoInfo does.

## Different from JudoInfo, on purpose

| JudoInfo | Here | Why |
|---|---|---|
| All mats beside each other | On a phone one mat at a time, with tabs | Too narrow |
| Ctrl+M hides the menu | Also a press on the name of a mat | No keyboard on a tablet |
| Nothing shows that the connection is lost when the menu is hidden | The lamp comes back when it is not green | Old matches look like new ones |
| Writes a file on its own computer | The same lines at an address that is always up to date | The screen can be any device |
| Fetches the bracket on each screen | Once for each match | Many screens, one busy JudoShiai |

## The same, also where it could be better

JudoShiai tells the info boards when the timekeeper cancels a rest (message 12). JudoInfo has that part
switched off in its source and waits for the next list of matches. So do we.

## Not built

SVG templates, and the video stream (`-mjpeg`).

## Extra functions

All off from the start. The organiser says which of them the screens may use (Preferences, "Extra
functions...", with the password when there is one). Then each screen chooses for itself; on
the screen where the organiser turned it on, it is used at once.

- **New layout.** The match that is on is the largest, then those who should get ready.
- **Flags.** The country is not in what JudoShiai sends to an info board. Asking for each athlete as the
  scale does would show that athlete on every real JudoWeight in the hall, so we read the list from
  JudoShiai's own web pages (8088) once a minute. When those have a password there are no flags.
- **Approximate time.** From the time between the last ten results on the mat, the one in the middle, so
  that a break does not count. Four minutes until three matches have ended. Nothing is shown before the
  first result, or half an hour after the last one.
- **Highlight a club.**

## Tried

Against JudoShiai 4.4.2 with 104 made-up athletes on three mats: 60 of 60 rows the same as what it sent,
before and after played matches; brackets, flags and the file too. The three views were compared with
pictures of the real JudoInfo. Team events are only tested with made-up messages. Not tried: a real
television, a competition day, several real JudoInfo at the same time.
