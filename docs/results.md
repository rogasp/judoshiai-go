# Results and printing

A part of [the main program](main.md): what goes on paper, into files, and on a web page for the audience.

## On paper

- The sheet, the weigh-in sheet and the medal sheet of a category: right button on it, or a finger held, *Print*. On the
  tab *Sheets* there is a printer in the corner. *Categories, Print All* takes every sheet.
- *Drawing, Draw and Print Selected* draws those that are chosen and prints them.
- *Results, Print Schedule:* the day on every mat, from a time you give.
- *Competitors, Print Accreditation Cards:* cards with a bar code, for all or for those chosen in the list.

*Printer* opens a page and the browser's own window for printing. *PDF* gives a file. A category that has been printed
has a *P* in the list, as in JudoShiai.

*Categories, Print Matches (CSV)* gives a file with the matches for a spreadsheet.

## Web pages with the results

*Results, Print All (Web And PDF)* writes a folder with web pages: results, competitors, every sheet as a picture and a
PDF. With *Create Statistics* also medals, statistics and a page for every athlete. With *Automatic Web Page Update* also
the next matches and a page for the coaches, and everything is written again about a second after something changes. Then
there are no PDF files.

The folder is `results/<name of the competition>` beside the competitions, on the computer where the program runs. It can
be changed there, not from a tablet or a phone. *Open* shows the pages. The program does not send these pages anywhere: copy the
folder to your own web site, or let another program do it. *Copy to Server* and *Run Script* are not built yet.

The folder has a file `judoshiaigo.json` with the names of what was written. The program removes what it no longer writes,
and nothing else.

*Automatic Web Page Update* stops when the program is closed or another competition is opened. Choose *Print All* again.

### Hide the young

*Results, GDPR* has two limits: hide categories, and hide names, for those who are younger. A hidden name is `Xxx` on the
sheets and is in none of the other lists. This goes for every file, the next matches and the files for the coaches too, and
pages that are there already are written again at once. When they are from before the program was started or the competition
opened, the window says that they have not been changed: choose *Print All* again. The limits are remembered on this computer, for all competitions.
They are for the web pages: sheets on paper have the names.

A category is hidden by the age in its class: 12 hides U11 and keeps U13. A name is hidden by the year of birth. **Who has no
year of birth in the list is not hidden by an age**, because the program counts from the year 0, as JudoShiai does.
The statistics and the number of athletes of each club count everyone. Medals of those who are hidden are not counted. Both
are as in JudoShiai.

### The new page

An extra function, off from the start: *Preferences, Extra functions..., New page with the results*. It has results,
medals and next matches in one page that fits a phone. The link *Mobile* leads to it.

## On the web

An extra function, off from the start: *Preferences, Extra functions..., Show the results on the web*. Then *Results* has
*Show on the web...* at the end. It shows the competition at an address at [CompDesk](https://compdesk.app), on a page made
for the phone, while the competition goes on.

1. **Account.** Your e-mail address, the code that comes there, and your club. A club that is new there has to be approved
   before its page can be public. All can be prepared until then, and looked at.
2. **Show.** Next matches, brackets and results, each on or off, and the names of children: first name, whole name or none.
3. **Look.** Their live page, or the standard pages, the way JudoShiai makes them ([what is different](standard-pages.md)).
   The standard pages are grey when CompDesk does not have them. The look can be changed at any time, and whoever has the
   old address is sent on to the new one.
4. **Publish.** Nothing about the competition is sent before this.

Afterwards the same window shows how it goes, the address, and *Close the page*. A result is seen after about a second.
Without the internet the competition goes on as usual, and what has changed is sent when it is back, also when the
program has been restarted in between. A result that is taken back disappears there too.

What is sent: the name and the day of the competition, the names of the categories, first name, last name and club of those
who are in them, their country, matches with scores and times, places, what comes next on each mat, and which kind of bracket it is. Year of birth
is not sent, but two answers from it are: a child or not, and under 18 or not. Everyone has a number, the row in the file.
CompDesk does not show country, the two answers or the kind of bracket's number to the audience. Not sent: ID, year of birth, weight,
grade, coach, comments, and categories that are not drawn. The score while a match goes on is not sent either.

When the standard pages can be chosen, two more things are sent: the place of the competition, and the settings that decide how
pools are counted and drawn. They are numbers. The one that sorts three equal by weight is not sent.

The strictest of these decides about a name, and it is shortened before it leaves the computer:

- *Hide* on the athlete: neither name, club nor country. The matches stay, with a blank.
- *Results, GDPR*: neither name, club nor country under the limit, and a category under its limit is not sent at all. Here, unlike
  in the web pages above, who has no year of birth counts as under the limit.
- The names of children at CompDesk, until the year after the one they reach the age chosen there. Who has no year of birth counts as a child.

One program at a time sends a competition. When another one does already, this one says so and asks before it takes over.

A sign-in lasts until the program is closed. What was published goes on without it, and the page can be closed. To change
what is shown, sign in again.

## How it is made

`internal/paper` draws a page once and writes it as PDF, PNG or SVG with Go's standard library, so the files are the same
without a browser. It has the typeface Liberation Sans, Regular and Bold (SIL Open Font License, about 0.4 MB), because the
program cannot count on the computer having one. It has Latin, Greek and Cyrillic letters. Others, such as Arabic,
Georgian and Armenian, become `?`.

`internal/shiai/site.go` makes the web pages from a copy of the competition, where those that are to be hidden are taken away
before anything is written. `internal/results` keeps the folder.

## How it was tested

Against files that JudoShiai 4.4.2 wrote in a container without a network, from the same competition with 13 categories in
different systems, of which 10 were finished:

- Four runs with 203, 313, 82 and 247 files: with statistics, with automatic update, with the limits 12 and 16, and with all of it at once. The text
  files are the same, letter by letter, but for the deviations D-70, D-71, D-73, D-74 and D-76 (`TestSiteKey`). The places
  on the sheets that can be pressed are within three points (`TestMapKey`). The pictures were compared by eye.
- Those who are hidden were looked for in every file and in what is drawn on every sheet (`TestHidden`), also when the limit
  was set after the pages were written (`TestLimitAfterwards`).
- The weigh-in sheets, the medal sheets, the schedule, the cards and the CSV file were laid beside those of JudoShiai.

The results on the web: every match, winner, score, name and place, and the next matches, were compared between the program and the public answer of
a CompDesk on the same computer, for nine files with 172 categories and all systems. Also with the network broken, the program
restarted, results taken back, two programs, and an unapproved club. The places are those of the result lists, also with the
rules of each country. The list of competitors can have a place more, for someone without a win where one is needed.

The first two tests need the files of JudoShiai (`SHIAI_KEY`) and are left out without them.

Not tried: a real printer, Windows, and a competition that goes on for a whole day with automatic update.
