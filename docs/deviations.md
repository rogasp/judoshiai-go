# Every deviation from JudoShiai

JudoShiaiGO does what JudoShiai 4.4.2 does, no more and no less. This is the whole list of exceptions, in one
place. If you find a difference that is not here, it is a fault: please report it.

Each one has a number that stands in the code too, where it is done: search for `deviation D-09`. A test
(`tests/deviations.test.mjs`) fails when a number is missing in the code or here.

**Why it is there**

- *fault*: a plain fault in the original that we do not copy.
- *browser*, *touch*, *several devices*: the original is a program on one computer. A page on a tablet or a phone needs it.
- *needed*: without it the rest could not be turned on.
- *toggle*: something new. It is off until someone turns it on under *Preferences, Extra functions...*, and has the name given here.

What is not built yet is not here. The page for each part lists it, and the menus show it in grey.

## The list

| No. | Part | JudoShiai | Here | Why | Since |
| --- | --- | --- | --- | --- | --- |
| D-01 | All parts | No extra functions | A last row in Preferences, *Extra functions...*, always there. All of it is off from the start | needed | 2026-12-30 |
| D-02 | All parts | Lamp green or red | Yellow too: still looking, or an answer is more than 3 s late. The lamp has a sign as well as a colour | several devices | 2026-12-30 |
| D-03 | All parts | Lamp knows only JudoShiai | Red also when the page has lost the program. It is shown even when the menu is hidden, as long as it is not green | several devices | 2026-12-30 |
| D-04 | All parts | A message being sent when the connection breaks is lost | Sent again when there is a connection | fault | 2026-12-30 |
| D-05 | Scale | Keeps the previous athlete until the next answer comes: a quick OK gives that one the weight 0 | Forgets at once | fault | 2026-12-30 |
| D-06 | Scale | Takes answers to questions from other scales, which can empty the screen | Only its own | fault | 2026-12-30 |
| D-07 | Scale, judogi control | Sends a quotation mark in the ID as it is, into a question to the database | Takes it away | fault | 2026-12-30 |
| D-08 | Scale | Search by ID only | Search by last name | toggle: Search by last name | 2026-12-30 |
| D-09 | Scale | Saves the weight and leaves the athlete in the category | Asks when the weight is not right for the category: move or stay. The list gets the column Status, those who have moved are remembered with from, to, when and where, and *Competitors* gets *Moved competitors...*. The file gets the table `judoshiaigo_moves` with the first move. Nothing of it goes over the protocol, so a real JudoWeight is as before | toggle: Right category at the weigh-in | 2026-12-31 |
| D-10 | Info board | All mats beside each other | On a phone one mat at a time, with tabs | touch | 2026-12-30 |
| D-11 | Info board | Ctrl+M hides the menu | Also a press on the name of a mat | touch | 2026-12-30 |
| D-12 | Info board | Writes a file on its own computer | The same lines at an address that is always up to date | several devices | 2026-12-30 |
| D-13 | Info board | Each screen fetches the bracket | Once for each match, for all screens | several devices | 2026-12-30 |
| D-14 | Info board | One look | New layout | toggle: New layout | 2026-12-30 |
| D-15 | Info board | No flags | Flags | toggle: Flags | 2026-12-30 |
| D-16 | Info board | No times | Approximate time of each match | toggle: Approximate time | 2026-12-30 |
| D-17 | Info board | All clubs look the same | Highlight a club | toggle: Highlight a club | 2026-12-30 |
| D-18 | Clock | The right button takes a point away | Also a press that lasts half a second | touch | 2026-12-30 |
| D-19 | Clock | Ctrl+N and Ctrl+W | 0, and the menu: a browser keeps those keys to itself | browser | 2026-12-30 |
| D-20 | Clock | Letters by the height of the window alone | Smaller on a screen that stands up, or the digits would run into each other | touch | 2026-12-30 |
| D-21 | Clock | Without the question about a new match, a result gets the technique chosen last, from another match | No technique | fault | 2026-12-30 |
| D-22 | Clock | After several golden scores the result has the time of the last one | The times are added | toggle: Add up golden scores | 2026-12-30 |
| D-23 | Clock | Sends its board again every four seconds | Only what is new. One who connects gets all of it | several devices | 2026-12-30 |
| D-24 | Clock | One computer is one clock | Several screens can show the same mat: one runs the clock, the others follow and can take over | several devices | 2026-12-30 |
| D-25 | Clock | The buttons are the digits on the board | Control panel with large buttons | toggle: Control panel | 2026-12-30 |
| D-26 | Clock | Seven layouts | One more, new | toggle: New board | 2026-12-30 |
| D-27 | Clock | A press cannot be taken back | Undo | toggle: Undo | 2026-12-30 |
| D-28 | Clock | No flags on the board | Flags | toggle: Flags | 2026-12-30 |
| D-29 | Main program | A screen saves the whole athlete | Only what was changed, so two people can change the same athlete | several devices | 2026-12-30 |
| D-30 | Main program | A weight also sets gender, hansoku-make and more to what the scale last heard | Only the weight and the control (OK or NOK) | fault | 2026-12-30 |
| D-33 | Main program | Ctrl+N for a new competitor | Insert too: a browser keeps Ctrl+N to itself | browser | 2026-12-30 |
| D-34 | Main program | The right button opens the row menu | Also a finger held on the row, and one touch opens the athlete | touch | 2026-12-30 |
| D-35 | Main program | Any folder | One folder, `competitions`, and files can be sent in from another device. A copy is made before a file is opened, the latest ten are kept | several devices | 2026-12-30 |
| D-36 | Main program | Does not wait for the disk | A change is on the disk before the screen or the scale is told | fault | 2026-12-30 |
| D-37 | Main program | Does not notice when another program writes to the file | Reads it again and says so in the log | fault | 2026-12-30 |
| D-38 | Main program | Whoever sits at the computer | Other devices too, with a password | several devices | 2026-12-30 |
| D-39 | Main program | Cuts long names of clubs when an athlete is saved, at about 30 bytes | Saves the whole name | fault | 2026-12-30 |
| D-40 | Main program | Search in a window of its own | Also a bar that searches name, club, country and category while you type, and shows only those without a weight | toggle: Search bar and filter | 2026-12-30 |
| D-41 | Main program | The number of competitors in a category | How many of them are weighed | toggle: Count the weighed | 2026-12-30 |
| D-42 | Main program | The first time a file without its own rules is open, the rules of 2018 count though those of 2025 are chosen: a hold never gives yuko, Y is grey in *Set score*, an ippon is 10 points instead of 100, and those of the one who loses are not shown. It lasts until the file is opened again | The rules of 2025 from the start, as the original has them after the file is opened again | fault | 2026-12-31 |
| D-43 | Main program | On Sheets the names of the categories lie on top of each other above the next matches | They stand after *Match* and *Next* | fault | 2026-12-31 |
| D-44 | Main program | A long name, a number over 99 or a long title is written over what is beside it, on Sheets and Matches, and on paper | It is written a little smaller, and cut if that is not enough | fault | 2026-12-31 |
| D-45 | Main program | A category is moved to another mat by dragging it | With a mouse the same. A finger held on it opens the menu, where the mat and the group are chosen | touch | 2026-12-31 |
| D-46 | Main program | All the mats beside each other | On a phone one at a time, and the sheet, trees too, keeps a size that can be read and is wider than the screen | touch | 2026-12-31 |
| D-47 | Main program | The column for categories without a mat is headed "Tatami 0" | "Unlocated", the text JudoShiai has for it but never shows | fault | 2026-12-31 |
| D-48 | Main program | The words on the sheets have a language of their own | The language of the screen, with the same words | several devices | 2026-12-31 |
| D-49 | Main program | Says that three are equal, or that a corrected result has undone a later match, in a window on the computer | On every screen that has the main program open, with the category | several devices | 2026-12-31 |
| D-50 | Main program | The place after the last name is shown first when somebody has opened the sheet of the category, and stays when a result is corrected | As soon as the category is finished, and always as on the sheet | fault | 2026-12-31 |
| D-51 | Main program | The place is part of the last name | A column of its own that can be sorted | toggle: Placing in a column of its own | 2026-12-31 |
| D-52 | Main program | A draw is improved for one second, so a slow computer may keep a worse one | Until no better one is found | fault | 2026-12-31 |
| D-53 | Main program | Both tables of matches in a double pool have the heading of pool A | The second one has that of pool B | fault | 2026-12-31 |
| D-54 | Main program | When both are out in a match, the one in white is written as the winner on the sheet | Nobody is | fault | 2026-12-31 |
| D-55 | Main program | Long names go outside the list of results on the sheet of a knockout, one without a club has a comma after the name, and the number of the page is at the edge of the paper | The list is wider, no comma, the number is beside the title | fault | 2026-12-31 |
| D-56 | Clock | When a rest is over the clock has the last seconds of the rest, until it hears of the match again. Started then, the match is a second or two long | It has the time of the match at once | fault | 2026-12-31 |
| D-57 | Main program | A match is moved with the mouse, and the score and the time are changed by pressing their columns | The same with a mouse. With a finger held on the match, the menu has *Move to...* with mat and place, the score of each side, and the time | touch | 2026-12-31 |
| D-58 | Main program | Three shido give the other one ippon. If the number is lowered the ippon stays, and *Clear* can leave it too | The ippon goes away with the shido that gave it | fault | 2026-12-31 |
| D-59 | Main program | When a match gets no points, the second one is named as the previous winner. One who won by *Hantei* in the window *Set score* may be named wrong | Nobody without points is named, and with *Hantei* the one who won | fault | 2026-12-31 |
| D-60 | Main program | Only one computer can draw by hand | Several can. If the category was changed on another screen meanwhile, the draw is not saved and the window says so | several devices | 2026-12-31 |
| D-61 | Main program | The rest is not shown on the tab *Matches* | It is counted down at the next match of each mat | toggle: Rest time in Matches | 2026-12-31 |
| D-62 | Main program | *X*, when the next match on the mat has not got both its athletes: another match than the next one may lose or get the comment *Preparing* | The next one is to be prepared, as otherwise | fault | 2026-12-31 |
| D-63 | Main program | With equal scores the one with fewer shido wins, whatever rules are chosen, though the clock knows better | Not with the rules of 2018 and 2025: nobody has won until there is a score, hansoku-make or *Hantei* | fault | 2026-12-31 |
| D-64 | Results | Any letter the computer has | In the files (PDF and PNG) the letters of Liberation Sans: Latin, Greek, Cyrillic and Hebrew. Arabic letters in a name become question marks, and with Persian chosen the words on the sheets are English. What is printed from the browser has every letter the browser has | needed | 2026-12-31 |
| D-65 | Results | The medal sheet does not say which category it is for, and is empty after four pools | The category stands in the empty row at the top, and the sheet is filled in for every system | fault | 2026-12-31 |
| D-66 | Results | On the weigh-in sheets and medal sheets the names begin at different places, and a long one is written over the next column | They begin at the same edge. A long one is a little smaller, or cut | fault | 2026-12-31 |
| D-67 | Results | In the schedule the grey fields for every other hour are drawn over the text, and lines go through it | The text is on the grey, between the lines | fault | 2026-12-31 |
| D-68 | Results | The program prints itself, also straight *To Default Printer* | *Printer* opens a page and the browser's own window, where the printer is chosen. A web page cannot print without it, so *To Default Printer* is not there. A PDF is among the files the browser has fetched | browser | 2026-12-31 |
| D-69 | Results | On the accreditation cards the club is written over the category when its name is longer than a few letters | The club begins after the category, and is cut if there is no room | fault | 2026-12-31 |
| D-70 | Results | A quote in a name breaks the line in the file of the matches, and a name with `<` or `&` can break a web page or run a script there | The quote is written twice, as spreadsheets want it. On the web pages all names are escaped, in `coach.js` too | fault | 2026-12-31 |
| D-71 | Results | The age limits (*GDPR*) and *Do not show the name* hide the young in the lists and on the sheets, but the names are still in the next matches, on the pages of those they met and in the files for the coaches, with the year of birth. A hidden category still has its page, its picture and its PDF. What was written before a limit was set stays in the folder | Everything that is written goes through one filter, so a hidden name is in no file. No link leads to a page that is not there. A new limit counts at once for the pages written since the competition was opened, and for older ones the window says that they have not been changed. Files that are no longer written are removed. The rest is as before: the statistics count everyone, medals of the hidden are not counted, and on paper nothing is hidden | fault | 2026-12-31 |
| D-72 | Results | A window where any folder on the computer is chosen | The folder is `results/<name of the competition>` beside the competitions, and can be changed only on the computer itself. A folder where someone else's page is is left alone. Afterwards *Open* shows the pages, on tablets and phones too | browser, several devices | 2026-12-31 |
| D-73 | Results | The link *Mobile* leads to a page that does not come with the source code we have | It is there when the new page is on, and leads to it: results, medals and next matches on one page, for phones too. Otherwise there is no link | toggle: New page with the results | 2026-12-31 |
| D-74 | Results | In the files for other programs an athlete without a match to come has 0 or -1 matches to wait for, and the round is how many times the order has been worked out | Always -1 in `competitors.json`, and the round is 1 or 0. The page for the coaches says the same as before | fault | 2026-12-31 |
| D-75 | Results | *Automatic Web Page Update* renews the sheets, the next matches and the files for the coaches. The lists of results, competitors and medals are as they were until *Print All* is chosen again | All of it is renewed, about a second after a change. Only files that have changed are written, and each one is replaced whole. It stops when another competition is opened | fault | 2026-12-31 |
| D-76 | Results | Touching a name on a sheet does not work the first time the pages are written, nor on the second page of a sheet, and without statistics *Matches* under a sheet leads nowhere | It works on every page of a sheet, and the link is there when its page is | fault | 2026-12-31 |
| D-77 | Results | Anything can be written as an extra link | Only web addresses: a script in a link would run for whoever presses it | fault | 2026-12-31 |
| D-78 | Sheets | Where the last winner is written before the ring, as in Double Lost, `000 - 000` stands there before the match is fought. Every other match is empty until then. When it is fought the score is there and at the ring | Empty until the match is fought | fault | 2026-12-31 |
| D-79 | Results | Writes web pages to a folder, and copies them to the organiser's own server | *Results, Show on the web...* also shows the competition at an address at CompDesk while it goes on, on their live page. Nothing is sent before the organiser has signed in, chosen what is shown and pressed *Publish*. What is sent and what is not: [results](results.md#on-the-web) | toggle: Show the results on the web | 2026-12-31 |
| D-80 | Results | Has one look for the web pages | The page at CompDesk (D-79) is their live page or the standard pages, and can be changed at any time. The standard pages are made at CompDesk by the program in `cmd/standard-pages`, from what is sent, so there is no grade, no country, no row with who won the last match, no page for the coaches and nobody who has neither a match nor a place: [the standard pages](standard-pages.md). The choice is there only when CompDesk has them. Then the place and the settings for pools are sent too | toggle: Show the results on the web | 2027-01-01 |
| D-81 | Judogi control | A place where nobody is known yet is yellow, as if it were chosen, when nobody is chosen | Only the one who is chosen is yellow | fault | 2027-01-01 |
| D-82 | Judogi control | The name from before stays until the next answer comes, so a quick *OK* after a scan marks the wrong athlete. An answer to a scale can also change the name | The name goes away at once when an ID is sent, and only the answer to that ID is used | fault | 2027-01-01 |
| D-83 | Judogi control | An unknown ID with letters leaves the line for the name empty | `?`, as for an unknown number | fault | 2027-01-01 |
| D-84 | Judogi control | The rest, *Category starts* and the round are written on top of each other | One of them: the rest, otherwise the round, otherwise *Category starts* | fault | 2027-01-01 |
| D-85 | Judogi control | Always two mats above each other. *Quit* closes the program | On a phone that stands up the mats are below each other and the page scrolls. *Quit* goes to the start page | touch, browser | 2027-01-01 |
| D-86 | Judogi control | An ID is scanned or written | A name can also be touched, or searched for. Larger buttons, signs as well as colours, and how many are left | toggle: Touch the name | 2027-01-01 |
| D-87 | Clock | A match can be started even if the judogi have not been approved | The clock and the hold do not start before both are approved. *Start anyway* is always there, for a click or a finger only, never a key. It never waits without contact with the main program, without two names, in golden score, or once the match has begun | toggle: The clock waits for the judogi control | 2027-01-01 |
| D-88 | Clock | A picture of a judogi with a line through it blinks when the control is required and an athlete is not approved | The same sign, drawn by us. It is still on a screen that is set to show less motion | browser | 2027-01-01 |
| D-89 | Clock | The sign for a judogi that is not approved stays on its row when the sides are switched and the names change places, so it is shown at the wrong athlete | It follows the athlete | fault | 2027-01-01 |
| D-90 | Main program | *Remove Drawing* takes away any drawing, and *Remove Empty* a category with a drawing but no athletes | A drawing of a team or a system of one's own stays, and *Remove Drawing* says why: this program cannot make it again yet. Everything else is removed as before. To be taken out when such categories can be drawn | needed | 2027-01-01 |
| D-91 | Results | In Best of 3 the second has no silver on the medal sheet when both matches were won with TT, two throws for waza-ari: the sheet has that number down as "did not go on". The list of results has the second | Only KG counts as "did not go on" | fault | 2027-01-01 |
| D-92 | Results | When both are out in the final, the medal sheet gives gold to one of them and silver to the other, and after a semifinal where both were out a medal can go to someone who was not third, or to the same person twice. The lists of results do not | Both from the final have silver, as on the sheet, and the bronzes are those in the results | fault | 2027-01-01 |
| D-93 | Sheets | *No Repechage* with 33 to 64: on the sheet the two from the final are also the two thirds, and those who lost the semifinals come under them | The thirds are those who lost the semifinals, as in the lists of results | fault | 2027-01-01 |
| D-94 | Sheets | After four pools, numbers of other matches stand under some of the lines on the last page | No such numbers | fault | 2027-01-01 |
| D-95 | Main program | Some athletes never get their rest between matches: the program cannot find when they last had one. Which ones depends on the names in the competition. With made-up names, one competition in four had such athletes | Everybody gets the rest that is set for the category | fault | 2027-01-01 |
| D-96 | Sheets | When both are out in a semifinal and there is no repechage, or the *modified* one, their names are written under the table of results, without a place. The lists of results do not have them | Not written there | fault | 2027-01-01 |
| D-110 | Scale | One scale for each JudoWeight, on its own computer | The scale belongs to the screen where *In Use* is ticked, and that can be a tablet: the cable is in the computer that runs the program. Each screen can have a port of its own. If two want the same one, the last one gets it and the other one says so. The port can be chosen only on that computer, or with the password if there is one | several devices | 2027-01-01 |
| D-111 | Scale, main program | Says nothing when the port cannot be opened. If the cable has been out the scale is dead until the dialog is opened again, the last weight stays on the button, and the program uses a whole processor | Says what is wrong under the weight, shows `---`, and goes on by itself when the cable is back | fault | 2027-01-01 |
| D-112 | Scale, main program | Opens whatever is written as *Device* | Only names of serial ports: `COM1`, `/dev/ttyUSB0`, `/dev/serial/by-id/...` and such. The name comes from a web page, and must not open any other file. `COM10` and higher work as they are | several devices | 2027-01-01 |
| D-113 | Scale | With *Automatic send* every weight from the scale moves the cursor to *OK*. With a scale that says its weight all the time no ID can be typed | The weight is filled in only when there is a competitor, and the cursor is not taken from someone who is typing an ID or choosing the control | fault | 2027-01-01 |
| D-114 | Scale | *No margins* makes the label as large as the paper but still begins it at the margin, so the right and lower edges are lost | It begins at the edge of the paper | fault | 2027-01-01 |
| D-115 | Scale | The template is a file on the computer, and a text in it longer than 15 letters becomes rubbish | Each screen has a template of its own, kept in the browser, and the texts can be long. `weight-label.svg` comes with the program. A file with a script is not taken, and nothing is fetched from the net for a template. A label is printed once for each *OK*, by the screen where it was pressed, also when the connection has been away | browser, fault | 2027-01-01 |
| D-116 | Scale | Competitors can be searched, corrected and added on JudoShiai's own web page for the scale, without a password, but not in JudoWeight | A tab *Competitor* with the same fields and the same messages. Only what was changed is sent on top of what JudoShiai has then, and we look afterwards whether it was saved: JudoShiai does not say. Its own page clears *Hide name*, this one does not | toggle: Change competitors at the scale | 2027-01-01 |
| D-117 | Main program | When a competitor is changed at a scale, everything in the message goes into the file: the category and *Hide name* as that screen has them, long names as they were cut for the message, and one who has been removed comes back | The category and *Hide name* stay, so do long texts that were not changed, and nobody comes back | fault | 2027-01-01 |
| D-118 | Scale | The last weight stays on the button when somebody steps off the scale, as only weights over 5 kg are listened to. The next one can get it by mistake | The button goes back to `---` when the scale says 5 kg or less, and `---` cannot be put in the field. What is already in the field stays | toggle: Clear the weight when the scale is empty | 2027-01-01 |
| D-130 | Info board | The bracket of a category in two or four pools changes to the last page two to seven matches before the pools are ended. In four pools of different sizes it often shows the two pools that the match is not in, and in two pools where the semifinals are the last matches it disappears when there are ten athletes or fewer | Our own main program shows the page that the match stands on. From a real JudoShiai we show what it sends | fault | 2027-01-01 |
| D-131 | Info board | The name of a category from before the connection broke stays, also when it is another competition. Those of the athletes are sent again when they come up | It stays on the screen too, but is asked for again at once | fault | 2027-01-01 |
| D-132 | Info board | The bracket comes from the web server of JudoShiai (port 8088), in the language of the main program | Our own main program draws it, and gives the countries for the flags, without that port. The few words on it are in the language of the screen | several devices | 2027-01-01 |
| D-133 | Info board | A long name runs on over the other athlete and the next mat, and after a long category the number of the match is cut off | It ends at the edge of its own place. The number is kept in the text, and is cut only when there is no room | fault | 2027-01-01 |
| D-134 | Info board | A mat that is chosen but has never been heard of is filled with blue boxes and `#0` | It is empty under its heading | fault | 2027-01-01 |
| D-135 | Info board | The athlete with number 1000 in the file has no name | Has one | fault | 2027-01-01 |
| D-136 | Main program | *Edit* for one category deletes the weights of the other gender when both have the same age text | Only the gender that is edited changes. It is refused when the other gender, or another group, already has that text and would be written over | fault | 2027-01-01 |
| D-137 | Main program | *Apply* under *Initialize* counts at once, also when *Cancel* follows, until the program is started again | It fills the window and nothing is saved before *OK*. *Reset to Defaults* in the window *Categories* on top of it still saves the ages at once, as there | fault | 2027-01-01 |
| D-138 | Main program | New times from *Edit* for one category reach the clock with the next match only. From *Categories, Properties* they do at once | At once from both | fault | 2027-01-01 |
| D-139 | Main program | 16 boxes for weights in one row, and 16 age groups, most of them empty. An age text longer than there is room for spoils the memory | Those that are used and an empty one, and a button for a new age group. Up to 16 as there. At most 21 bytes. Where the list has no columns the colour of a category is at the end of its row | browser | 2027-01-01 |
| D-140 | Main program | *OK* writes every property again | Only those that were changed in this window, so that two can work at the same time | several devices | 2027-01-01 |
| D-141 | Main program | Black chosen as a colour is white the next time the file is opened | Almost black is saved | fault | 2027-01-01 |
| D-142 | Main program | What the rules of 2017, 2018 and 2025 mean is not told | A question mark at each of them in the properties lists what they do in the program, and that the clock has a choice of its own | toggle: Explain the rules | 2027-01-01 |
| D-143 | Main program | The folder for the backups is forgotten when the program is closed. The 16 names are for the program, whichever file is open, so 15 copies are left | The folder is remembered, and a copy is made when a competition is opened. 15 copies of each competition, and nothing else in the folder is ever removed | fault | 2027-01-01 |
| D-144 | Main program | One window saying that the backup file cannot be opened, each time, and no other sign | One line in the log, a yellow lamp and the reason in the window of the backups. It is tried again every 5 s and goes on by itself | fault | 2027-01-01 |
| D-145 | Main program | The copy is written row by row while everything else waits, and a full or slow memory stick leaves half a file | Written beside the work and given its name when it is whole. Results that come meanwhile are in the next one, and the last one is made when the competition is closed | fault | 2027-01-01 |
| D-146 | Main program | The database check: the last ID is never compared, corrupted categories are never found, an extra space in the name of a category shows the wrong row, those who are removed are warned for, and uneven draws are shown but not counted | All of it is right | fault | 2027-01-01 |
| D-147 | Main program | The log file is in the language of the screen and in ISO-8859-1, with two kinds of lines | In English and UTF-8, and a third kind for what went wrong. The tab Log is in the language of each screen | several devices | 2027-01-01 |
| D-148 | Main program | The folder is chosen in the window of the system | A list of the folders of the computer that runs the program. It can only be seen and chosen there, not from another device. A path can be typed | browser, security | 2027-01-01 |
| D-149 | Main program | The log has about ten kinds of events, without who did them | Everything that is changed: from what to what, in which program, from which device, with search, filters and sorting. *Delete Removed* takes the names and details of those athletes out of it too | toggle: Extended log | 2027-01-01 |
| D-150 | Main program | The database check is a text | A warning about an athlete opens that athlete | toggle: Open from the check | 2027-01-01 |
| D-151 | Main program | One main program for a competition | Other computers connect to the main computer with its password and work in the same competition: competitors, weights, draws, the order of matches, results, printing and properties. The file is only on the main computer. New, open and close, the folder for backups, extra functions, *Delete Removed* and results on the web are done there. When two change the same thing the last one counts | toggle: Several main programs | 2027-01-01 |
| D-152 | Main program | Copies after results and weights, in a folder | Each connected computer also gets the file after every change, with what is not in it: the drawing system, extra functions, age limits and the password in its protected form | toggle: Several main programs | 2027-01-01 |
| D-153 | Main program | Nothing | *Take over...* on a connected computer, when the main computer does not answer. It opens the latest copy as a file of its own and never replaces one. It is never done by itself | toggle: Several main programs | 2027-01-01 |
| D-154 | Main program | Nothing | A competition that has been taken over is closed on the old main computer when it is back, after asking the computers it has worked with. Its file stays, and is opened again only after a question, since it lacks what was done on the other one | toggle: Several main programs | 2027-01-01 |
| D-155 | Main program | *clubs.txt* is looked for among the folders of JudoShiai, and read when the program starts | It is in the folder of this program, beside the settings. A change counts within seconds, without a new start. Other computers in the same competition use the list of the main computer | several devices | 2027-01-01 |
| D-156 | Main program | While the name of a club is typed, the clubs in *clubs.txt* and those typed since the start are offered | Also those of the competition that is open | needed | 2027-01-01 |
| D-157 | Main program | *Club Text Selection*, *Name Format* and *Sheet Layout* are menus in the menu | All three open one window, where a sheet of the competition shows what the choices do before they are made | browser | 2027-01-01 |
| D-158 | Main program | Club text, name format, the look of sheets and letters for the mats belong to one computer | They belong to the main program: the same on every screen, on paper and on the web | several devices | 2027-01-01 |
| D-159 | Main program | A sheet is larger only while the wheel is turned with the button down, and small again after | + and − make it larger and smaller in the window of the sheet, and it stays | touch | 2027-01-01 |
| D-160 | Main program | The window of a sheet is a window of the program | It is a window of the browser, or a tab on a phone or tablet, with the same picture as on paper. When the browser does not allow one, the sheet is shown on the tab Sheets | browser | 2027-01-01 |
| D-161 | Main program | *Use Belt Colors* can be ticked, but changes nothing | It is not in the menu | fault | 2027-01-01 |
| D-162 | Main program | *Bar Code Search* says nothing when nobody has the number. Its window is open all the time beside the others | It says so. The window comes back, empty and ready, when that of the competitor is closed. A weight that came with the code is marked, and is saved with OK as in the original | browser | 2027-01-01 |
| D-163 | Main program | The order of the columns is changed by dragging the headings. *Show* is a menu in the menu | Headings can be dragged with a mouse. *Show* is a window, where arrows move a column too | touch | 2027-01-01 |
| D-164 | Main program | Abbreviations and home towns are written in *clubs.txt* by hand | Also a list of the clubs with how many each has, where both can be changed, and where clubs with almost the same name can be merged | toggle: Club list | 2027-01-01 |
| D-165 | Main program | *Move Medal Matches* with a delay also marks a match that has been fought as delayed, on some mats and not on others | A match that has been fought is moved as in the original, and never marked as delayed | fault | 2027-01-01 |
| D-166 | Main program | The other file is chosen in the file window of the computer, and opened where it is | It is chosen in a list of the files on the computer in the hall, or sent in from the screen in use. It is read from a copy that is deleted at once, and a file sent in is not kept | browser | 2027-01-02 |
| D-167 | Main program | *Update Weights* shows a window for each weight that differs | All of them in one list, with both weights | several devices | 2027-01-02 |
| D-168 | Main program | *Select From Another Shiai* copies what is double-clicked | There is also a button that copies what is chosen | touch | 2027-01-02 |
| D-169 | Main program | With an empty *Girl Text* everybody in a text file becomes female | Nobody does | fault | 2027-01-02 |
| D-170 | Main program | *First line is header* is forgotten. The mark at the start of a UTF-8 file becomes a part of the first field | It is remembered like the other choices. The mark is skipped | fault | 2027-01-02 |
| D-171 | Main program | *Cancel* in *Add From a Text File* says how many were added | It says nothing | fault | 2027-01-02 |
| D-172 | Main program | In a category copied from another competition, matches that were moved stay on the mat of that competition, and the marks for next match come along | They start on the mat of the category, without marks | fault | 2027-01-02 |
| D-173 | Main program | *JSON* reads a folder and writes to a file there | Files are chosen in the list or sent in, and the file written is downloaded | browser | 2027-01-02 |
| D-174 | Main program | Some texts for reading in have no Swedish, or the words of something else | Swedish of our own | fault | 2027-01-02 |
| D-175 | Main program | Everybody is added at once | A list can be shown first: who is new, who is there already, and who has the same name as someone in another club | toggle: Show before import | 2027-01-02 |
| D-176 | Main program | In a match between teams somebody put in the place of another is replaced once more, by the one of the team, if the club or last name happens to match a team | Only the team itself is replaced by its athlete | fault | 2027-01-02 |
| D-177 | Main program | When another team goes on after a result was corrected, the athletes of the first team stay in the weight classes of the next match | The classes get the athletes of the right team, and results already there are taken away, with a message | fault | 2027-01-02 |
| D-178 | Main program | An extra match stays also when a corrected result has made it unnecessary, and the teams have no result until it is fought | It is taken away | fault | 2027-01-02 |
| D-179 | Main program | When a correction makes two teams equal, the old result between them stays until the extra match is fought | There is no result until then | fault | 2027-01-02 |
| D-180 | Main program | In the extra match somebody who was put in the place of another is forgotten, and the one of the team comes | The two who met in that weight class meet again | fault | 2027-01-02 |
| D-181 | Clock | The weight class is told for an extra match that comes next, but not when it is the one after | It is told for both | fault | 2027-01-02 |
| D-182 | Info board | A weight class is called a final, or a repechage, by its own number: the third class of every match can be a final | By the number of the match between the teams | fault | 2027-01-02 |
| D-183 | Main program | An extra match is not in the log, and *Last winner* goes on showing the one before | It is there like other matches | fault | 2027-01-02 |
| D-184 | Main program | When somebody is put in the place of another in a match that was moved, the clock goes on showing the one before | The clock and the boards are told at once | fault | 2027-01-02 |
| D-185 | Main program | With points given by hand before both teams are known, an extra match can be written that is in no category | An extra match is made only between two teams | fault | 2027-01-02 |
| D-186 | Main program | *Remove Drawing* of a team event takes the results away too, as long as no team has won a match | Not when a weight class has been fought. Clear the results first | fault | 2027-01-02 |
| D-187 | Main program | When the weight classes of a team event are on several mats, the other mats go on showing matches that are decided or gone | All the mats are told | fault | 2027-01-02 |
| D-188 | Main program | When a result is taken back after an extra match was drawn, the extra match still comes, and its result is thrown away | It waits until all the weight classes have been fought | fault | 2027-01-02 |
| D-189 | Main program | In the web list by club, those without a club, such as teams, are counted on from 2 | From 1, as for every club | fault | 2027-01-02 |
| D-190 | Main program | Long results of teams on a sheet, such as 3/300-2/200, run into the next column | The text is made smaller, so that it has room | fault | 2027-01-02 |
| D-191 | Main program | *Move Medal Matches* moves only the match between the teams. The weight classes, which are what is fought, stay where they were | They go with it | fault | 2027-01-02 |
| D-192 | Main program | A category with teams can be copied from another competition, without its weight classes, its teams and most of its results | It says no | fault | 2027-01-02 |
| D-193 | Main program | When both names of a weight class are emptied in the window for a new team, a competitor without a name is made | Nobody is made for that class | fault | 2027-01-02 |
| D-194 | Main program | With a new name, a category with teams loses its weight classes | They go with the name | fault | 2027-01-02 |
| D-195 | Main program | In the window for a new team, what was written stays after every team. At a change in a match all competitors are shown alike | The window is emptied, and those in the same team come first | toggle: teams | 2027-01-02 |
| D-196 | Main program | *Place to N Tatamis* and the *Categories* tab treat every team as a category with matches of its own, so teams take time on the mats | Teams are not placed on a mat and take no time. Their category does | fault | 2027-01-02 |
| D-197 | Main program | A text file in the folder that is not a system can make the program read the same line for ever | It is skipped, and *Messages* says so | fault | 2027-01-02 |
| D-198 | Main program | A misspelt name, a match without a side or a number larger than the system is read without a word, and the draw goes wrong later | The file is not read, and *Messages* says what is wrong | fault | 2027-01-02 |
| D-199 | Main program | In a system with several pools, those after one that is not finished are not worked out | Every pool is worked out by itself | fault | 2027-01-02 |
| D-200 | Main program | When three are equal in a pool of one's own system and time or weight decides, the order can be wrong when the second in the list is the lowest | The order is right | fault | 2027-01-02 |
| D-201 | Main program | A place that comes from a pool or from a best of three always takes the winner first, whatever number is written | The number that is written counts | fault | 2027-01-02 |
| D-202 | Main program | The white side that comes from a best of three is filled in only when the blue side does too | It is filled in by itself | fault | 2027-01-02 |
| D-203 | Main program | When the result of a pool changes, the competitors in a later match that has been fought are exchanged, and its points stay | The points of that match are taken away, as for other systems | fault | 2027-01-02 |
| D-204 | Main program | Whether a later match is to be cancelled is asked of the points of one side only | Both sides count | fault | 2027-01-02 |
| D-205 | Main program | A page of a sheet can be hundreds of megabytes (see D-215), and is read each time the competition is opened | Pages over 8 MB are not read. A system that cannot be read is skipped, and the others are still there | fault | 2027-01-02 |
| D-206 | Main program | The winners of one's own systems are only on the sheet: not on the web pages, among the medals or in the results of a competitor | They are there as for other systems | fault | 2027-01-02 |
| D-207 | Main program | Wins and points of a best of three are always 0 in a template | They are counted | fault | 2027-01-02 |
| D-208 | Main program | With *Keep losers' points*, a winner by hansoku-make or decision has 0 on a sheet of one's own | The points of the match are shown, and = after a draw | fault | 2027-01-02 |
| D-209 | Main program | On a sheet of one's own the word for how a match was won is wrong for waza-ari and yuko | It is the right one | fault | 2027-01-02 |
| D-210 | Main program | The name of a pool can be used in a template only when it has small letters and no digits | Any name that can be written in the system | fault | 2027-01-02 |
| D-211 | Main program | The name of somebody with hansoku-make is meant to be struck through on a sheet of one's own, but is not | It is | fault | 2027-01-02 |
| D-212 | Main program | The whole sheet is empty when the word for hansoku-make is put inside a tag | The sheet is drawn | fault | 2027-01-02 |
| D-213 | Main program | The program stops when a template asks for a place, a match or a word that does not exist, and programs (*lisp*) in a template are run | Nothing is written there. Programs in a template are not run | fault | 2027-01-02 |
| D-214 | Main program | The folder is on the computer of the program, and is remembered | It is on the computer of the screen. On a tablet or a phone the files are chosen instead. They are read in the order of their names | browser | 2027-01-02 |
| D-215 | Main program | The example that is made when a sheet is missing can be 9999 wide and take hundreds of megabytes | It is as large as a page, and can be saved from *Messages*, changed and read in again | fault | 2027-01-02 |
| D-216 | Main program | Nothing is said about things in a template that cannot be drawn | *Messages* says what will not be on the sheet: pictures, shades and clipped parts | needed | 2027-01-02 |
| D-217 | Main program | When a system is replaced by one with fewer pages, the old pages stay. Two names can have the same number, and then one replaces the other | Only the new pages are there. Two such names are refused | fault | 2027-01-02 |
| D-218 | Clock | The screen of the audience is a second JudoTimer as slave, set by hand: slave mode, no menu, full screen | *Open public screen* under Preferences opens it in a window that is a slave without a menu from the start, on screen 2 where the browser can. One press makes it fill the screen. Nothing pressed there changes the match, and the clock says so when the keys go to the wrong window. On a tablet the address is shown instead | toggle: public | 2027-01-02 |

## Changes

The newest first. A number is never used again.

### 2027-01-02

- D-218 new: the screen of the audience is opened from the menu of the clock. Making a slave by hand works as before.
- D-197 to D-217 new: competition systems of one's own, with their sheets. Sixteen made-up days with the examples of JudoShiai and with
  systems of our own were run in JudoShiai 4.4.2, and the draws, the matches and the places are the same here, but for these numbers.
  A sheet with every word that a template can have was filled in by both, and every line is the same.
- D-176 to D-196 new: matches between teams. D-90 no longer holds for team events. Seven made-up competitions with teams
  were run in JudoShiai 4.4.2 by a clock, and 28 by hand. The matches, the lists and the web pages are the same here, but for these numbers.
- D-166 to D-175 new: competitors, weights and categories from another competition, from text files and from JSON, and to JSON.
  The same made-up files were read in by JudoShiai 4.4.2 and here, and the competitions afterwards are the same. The JSON file
  written is the same to the last character.

### 2027-01-01

- D-162 to D-165 new: *Bar Code Search*, the columns and the list of clubs. *Move Medal Matches* was laid beside the original
  with three choices in two competitions, and every match is where the original put it.
  Only the mark for a delay on matches that have been fought is not the same, D-165.
- D-155 to D-161 new: club text, name format, the look of sheets, letters for the mats, *clubs.txt* and sheets in windows of
  their own. 952 web pages with results in seven combinations were laid beside those of JudoShiai and are the same, and the
  sheets beside its own pictures.
- D-151 to D-154 new: several main programs in the same competition.
- D-143 to D-150 new, with the backups, the database check and the log. The check was laid beside JudoShiai's own answers
  for 48 competitions with planted faults. That the folder is forgotten and the 15 copies were seen there. D-144, D-145 and the faults in D-146 are read in its code.
- D-142 new: what the rules of a year mean.
- D-136 to D-141 new, with the properties of the competition and of the age groups, and the colours. D-136 and D-137 were
  tried in JudoShiai, D-138, D-141 and the long age text in D-139 are read in its code.
- D-118 new, found by Roger when somebody stepped off the scale.
- D-130 to D-135 new, found when the info board was laid beside the real JudoInfo, one screen at a time. The numbers
  between are not used.
- D-110 to D-117 new, with the cable to the scale, the labels and changing competitors at the scale. The numbers between
  are not used.
- D-81 to D-89 new, with the judogi control. D-07 is for it too.
- D-87 changed after Roger's test: a second press on Space started the match by mistake. Now only a click on *Start anyway* does.
- D-90 to D-96 new, found when JudoShiai was run with many random competitions and settings. D-91 to D-96 are faults of
  the original, in the medal sheet, on sheets and in the rest between matches, D-90 protects what this program cannot make again.
- D-80 new, with the standard pages at CompDesk.

### 2026-12-31

- D-79 new, with the results on the web.
- D-71 to D-77 new, with the web pages with the results. D-70 is for them too.
- D-78 new: it was so already, and was found when the sheets were compared on paper.
- D-65 to D-70 new, with printing. D-44 is for paper too. The row for D-42 says all that the fault does: it was seen
  when the sheets of the original were laid beside ours.
- D-64 new, with the fifth part of the main program: results and printing.
- D-63 new, found by Roger when a score was set by hand.
- D-62 new, found when JudoShiai was run in random order.
- D-57 to D-61 new, with the fourth part of the main program: results, order and draw by hand. D-61 was in the program
  before without a toggle, and is now off from the start. Matches that are delayed have their names, as in the original.
- D-56 new: the time after a rest, found by trying a whole day on one mat.
- D-52 to D-55 new, with the third part of the main program: knockouts, double and quadruple pools. D-44 and D-46 are
  for their sheets too, and D-49 for matches that are undone.
- D-51 new, an extra function: the place in a column of its own.
- D-50 new: the place after the last name in the list of competitors.
- D-43 to D-49 new, with the second part of the main program: mats, draw, sheets and matches of pools.
- D-22 is now as the original, and adding the times is an extra function. It matters: equal pools can be decided by
  the shortest time.
- D-42 new, found when the original was run to compare D-31.
- D-31 removed: a new competition asked for the drawing system. Now it asks for the name of the file and opens the
  properties, and the system is chosen there, as in the original.
- D-32 removed: it was never a difference. We had written that the scale finds athletes by coach ID in JudoShiai. It
  does not; the coach ID is for listing a coach's athletes.
- D-09 new: the question at the scale, the column *Status* and the history of moves. It replaces two extra functions
  that were tried the same day and never released: *Colour on the weight*, and *The weigh-in moves to the
  right category*, which moved without asking.
- This list was put together from the pages of the four parts, and the numbers were put in the code.

### 2026-12-30

- All the others: the scale, the info board, the clock and the first part of the main program.

## Adding one

1. Is it needed? With everything extra off the program must behave as the original.
2. Take the next number. Write `deviation D-nn` in a comment where it is done.
3. Add a row to the list and a line under *Changes*, in the same commit.
4. Something new gets a toggle that is off. Several things may share one.
