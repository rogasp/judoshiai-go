# JudoShiai 4.4.2 and JudoShiaiGO, item by item

Read 2027-01-01, from the source of JudoShiai 4.4.2 and its handbook, against the branch `feat/standard-pages` (5274cb0).
The items come from the source: the texts in the menus and on the buttons (looked for twice, in two ways), every saved setting, every property and column in the file, the
messages, ports and web addresses, the keys of the clock, the systems and the rules of the countries. Then the windows, the
mouse and what the handbook tells of. Each one was looked for in our code.

- **A** The same, and compared with the original when it runs, or with files and answers recorded from it. The note says which test.
  For most of them the functions were compared, and the windows not pressed. Paper was laid beside that of the original by eye.
- **B** Built. Compared with the code of the original only, not with the program.
- **C** Not built, and known. Either in the plan for part 6 or grey in the menu. The note says when it is in the menu but on no list.
- **D** Missing or different, and not known before.
- **E** Left out on purpose, or not to be seen in the original either. The note says why.

D-nn is a number in [deviations.md](deviations.md). F-n and U-nn are below. A gap may have several rows: the older points
for a win are six properties, and so six rows. So the number of rows says nothing about how much work is left.

| Program | A | B | C | D | E | Rows |
| --- | --: | --: | --: | --: | --: | --: |
| JudoShiai | 72 | 46 | 68 | 16 | 13 | 215 |
| The file .shi | 8 | 14 | 42 | 0 | 2 | 66 |
| JudoTimer | 0 | 76 | 10 | 10 | 11 | 107 |
| JudoInfo | 0 | 18 | 2 | 1 | 2 | 23 |
| JudoWeight | 2 | 9 | 5 | 1 | 1 | 18 |
| JudoProxy | 0 | 0 | 0 | 7 | 0 | 7 |
| Network | 7 | 7 | 42 | 7 | 4 | 67 |
| Other programs | 1 | 0 | 31 | 2 | 5 | 39 |
| Languages | 0 | 20 | 0 | 0 | 1 | 21 |
| **All** | **90** | **190** | **200** | **44** | **39** | **563** |

## Faults found

Found when the two were laid side by side, and corrected on the same day but for F-3.

- **F-1. Older files counted other points in a pool. Corrected 2027-01-01.** Older versions wrote the points for a win as a
  choice, such as `UsePts_10_7_5_1`. 4.4.2 turns that into `IpponValue` 20, `WazaariValue` 14 and `YukoValue` 10 when it opens the
  file, fills in every setting that is missing or empty, and writes all of them to the file at once. Ours now does the same,
  each time a competition is opened (`internal/shiai/complete.go`). In the Finnish system the choice *IJF points* (20, 2, 0) is
  filled in first and then goes before the others, as in the original. An empty line in the table of default systems is for
  everybody in the original, and the country then decides. Ours went on to the next line. That is corrected too.
- **F-2. *Medal only if a contest was won*, as an exception for one age group, was not followed. Corrected 2027-01-01.** The
  lists of results now follow the exception. The medal sheet does not, in either program: it asks for the whole
  competition only. Of two exceptions for the same rule only the first counts, as in the original.
- **F-3. The same rule together with *Two pool bronzes*. A choice to make.** The lists of results are as they were. The medal sheet
  follows the original since F-5. See the table below.
- **F-4. "Three matches for two" in older files. Corrected 2027-01-01.** When the file is opened, a drawn category with two gets the system
  Best of 3 and the rule is turned off, as in 4.4.2. Categories that are not drawn, and exceptions for an age group, are left as they are.
  If such a category had been drawn with one match, both programs wait for two more that are not there.
- **F-5. The medal sheet after a double hansoku-make or a walkover. Run 2027-01-01, corrected.** In pools and Best of 3 it is now worked out
  as in the original, with three who share a medal and the fifth row. Two things there are faults in the original and are not copied: D-91
  and D-92. The original also has special rules for codes that no window can give a match (24 to 26, double hansoku-make and
  no-show), so an organiser never meets them.

Found in the same runs and corrected: the last page of *Double Pool 2* lacked the points of the one who lost when *Keep losers' points* is on,
the third place twice with *Two pool bronzes*, and the crosses in the Canadian system. A sheet lacked the "?" for an athlete without a grade.
After a match where nobody was left to lose, one who came fifth was missing. The place "2" twice was missing when both were out in some finals.
A rest that the original forgets for some athletes was found too: D-95.

### F-3: what the original shows

*Medal only if a contest was won* and *Two pool bronzes* are both on for the whole competition, and the last one in the pool has no win.
Seen in JudoShiai 4.4.2.

| The one without a win | Lists of results, paper and web | The sheet, paper and web | Medal sheet | File of the matches (CSV) |
| --- | --- | --- | --- | --- |
| Pool of 2, last | **2nd** | 2nd | no medal | no places at all |
| Best of 3, last | **2nd** | 2nd | no medal | no places at all |
| Pool of 3, last | **3rd** | 3rd | bronze | no places at all |
| Pool of 4, last | **3rd** | 3rd | no medal | no places at all |
| Pool of 5, last | not in the list | 5th | no medal | no places at all |

In ours everything is the same but the first column in bold: there the one without a win is not in the list. With only
*Medal only if a contest was won* on, the original leaves them out of the list too, in every size. Both programs then agree.

Until the choice is made, ours does not agree with itself in one case: the last one in a pool of 3 has a bronze on the medal sheet, as in
the original, and is not in the list of results. Before 2027-01-01 ours gave no bronze there either.

The choice: **(a)** as the original, so that the list has the first four with or without a win, or **(b)** as now, without them, with a number in
deviations.md. With (b) the bronze in a pool of 3 has to be decided too.

### How F-1 to F-5 were looked for

Made-up competitions were opened, drawn, fought and printed by JudoShiai 4.4.2 itself in a container, and then again by our code with the same random
numbers. The files as opened, every match after every result, the lists of results, the medal sheets and every page of every sheet were
compared. There were 420 competitions with 12,261 categories and about 150,000 results. 418 were compared to the end, and nothing is left
that is not explained. In the other two the next match became another one because of D-95, and they were compared up to there only.
Six of them are in the repository and run with the other tests (TestManyAsRecorded).

- Each of these was missing, empty, 0 and 1, by chance, in all 14 drawing systems: three matches for two, medal only after a win, seeded to fixed
  places, seeded without byes, first places only, one point for golden score, the rules of 2017, 2018 and 2025, points carried forward in Double Pool 2, two pool bronzes, the three ways to
  part three who are equal, tie-breaker, matches mixed in rounds, switched gis, the second set of points, and losers' points.
- The six old choices of points, and the eight values of now: set, missing, empty and a mix.
- The table of default systems: of the country, missing, empty, mixed, or from another country.
- Up to four exceptions for age groups, also the same rule twice.
- Categories: pools of 2 to 7, Best of 3, pairs drawn beforehand with one or three matches, all double and quadruple pools, and
  knockouts with up to 70.
- Forms of knockout, by the number of the table in the file: for 8 and for 16 all of 0 to 16. For 32 all but 6 (Spanish double). For 64 only 0, 1, 4, 7, 9
  and 11: *Double Repechage*, Swedish double, *No Repechage*, Spanish double repechage, *Modified* and *Double Lost*. For 128 only 0 and 7.
- One to four mats, and rests of 0, 60 and 180 seconds.
- Results by clock and by points, both out, hansoku-make on an athlete, every code for how a match ended, and competitions that were not finished.

Not compared: other forms of knockout for 32, 64 and 128 than those above, team events, systems of one's own, the settings that are only for teams, the look of anything but the text on a sheet, and results that
are changed after the next match is fought. Only the differences with a number in [deviations.md](deviations.md) (D-44, D-53, D-54, D-65, D-78 and D-91 to D-96) and F-3 are left out of the comparison.

A mat with a match in a team event or a system of one's own gets no matches at all in ours, for clocks and boards,
until that match is fought or moved. That is known, but an organiser with one such category feels it on the whole mat.

## Differences without a number

They are in neither [deviations.md](deviations.md) nor the code. Each one needs a number there, or to be made as in the original.

- **U-01** An athlete cannot be moved into a category that is drawn. The original only stops someone who has a match of their own. (Code only.)
- **U-02** *Delete Removed* asks first. The original deletes at once.
- **U-03** *Show Sheet* goes to the tab. The original opens a window for each sheet.
- **U-04** A second program is noticed by the port. The original asks when it starts.
- **U-05** Columns of a newer version are left in the file. The original takes them away.
- **U-06** At the clock the name format, the mat and the correction of the time are windows. In the original they are menus.
- **U-07** *Manual* is a few lines. The original opens the handbook.
- **U-08** *View Log* at the clock shows results only.
- **U-09** *Quit* in the main program closes the competition. The original closes the program.

## Not gone through

- JudoJudogi, which is looked at on its own.
- The pages for browsers and phones (the folder `flutter`) and the older ones in `etc/html`: only that they are there and what they are for.
- Line by line: the scripts, the 252 pictures for sheets, the language of systems of one's own, the copying to a server, the SQL window
  and the checks of the file. They are not built, so there was nothing to compare with.
- The windows were not pressed beside each other, neither in the main program nor at the clock. B for a window means that the same
  fields and rules are in the code.
- Languages: that the same ones are there. Not every text.
- No real file with a team event or a system of one's own was run. One was made by hand, without the original, and opened in ours. Opening, *Draw All*,
  *Create Categories*, *Remove Empty* and a result in another category on the same mat left every such row, and a table we do not know, as they were.
  *Place to 3 Tatamis* gave the member categories a mat, as the code of the original seems to do too. *Remove Drawing* took away the matches of a system of one's own, which ours cannot draw again. It now says no: D-90.
- The fields in the windows were not listed one by one. They are judged with the window they are in.
- Small things GTK does by itself: how a list scrolls, focus and the like.

## Deviations

All 85 in deviations.md have a mark in the code. Those that are not named in a row are our own additions, or faults of the original put right that are no item of their own: D-01, D-02, D-03, D-04, D-08, D-09, D-10, D-11, D-13, D-14, D-15, D-16, D-17, D-18, D-23, D-25, D-26, D-30, D-34, D-36, D-37, D-40, D-41, D-44, D-45, D-46, D-47, D-48, D-49, D-50, D-51, D-53, D-54, D-55, D-59, D-61, D-64, D-69, D-74, D-75, D-76, D-78, D-80, D-93, D-94, D-96.


## JudoShiai


### JudoShiai: D, missing, not known before (16)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Abbreviations in Sheets | `judoshiai/menus.c:941` | Club Name Abbreviations and Hometowns | `internal/web/page/main.js:565` | Short names of clubs, from clubs.txt, on the sheets and to the clocks. On from the start in the original. See also clubs.txt |
| Menu: Reset to Defaults | `judoshiai/menus.c:961` |  | `internal/web/page/main.js:477` | Shows all the columns again. Small |
| Menu: Manual | `judoshiai/menus.c:971` |  | `internal/web/page/main.js:569` | A few lines, where the original opens the handbook in the language chosen |
| Short names and home towns of clubs, file clubs.txt | `judoshiai/completion.c:212` | Club Name Abbreviations and Hometowns |  | `club=short>town`. The short name goes to the sheets and the clocks, the town to the results. The handbook has a chapter about it |
| The name of the club is filled in while you type | `judoshiai/competitors.c:916` | Club Name Abbreviations and Hometowns |  | From clubs.txt and the clubs already there. Matters for the draw: a club spelled in two ways is not kept apart |
| A log file beside the competition, `<name>.log` | `judoshiai/log.c:242` |  |  | Every line with date, class and mat. Ours shows the log on a tab and forgets it at the end |
| Sheets: zoom with the wheel, move with the right button | `judoshiai/sheets.c:3977` |  |  | Large trees are hard to read without it. Ours has pages and scrolling |
| Competitors: three columns for comments | `judoshiai/competitors.c:89` |  |  | The comments can be written and are kept, but are not seen in the list |
| Competitors: the comment as a tip at the pointer | `judoshiai/competitors.c:2133` |  |  |  |
| Competitors: drag the columns to another order and width, remembered | `judoshiai/competitors.c:191` |  |  |  |
| Competitors: type letters in the list to find a last name | `judoshiai/competitors.c:2030` |  |  | Ours has Ctrl+F, and the search bar as an extra |
| Athlete: the list of everyone with the same coach | `judoshiai/competitors.c:333` |  |  | The button *Competitors* beside *Print* |
| Show Sheet in a window of its own, several at once | `judoshiai/matches.c:3877` |  |  | Ours goes to the tab Sheets, U-03. Two sheets cannot be seen beside each other in one window |
| Double click on a match or category opens its sheet, tabs Matches and Tatami | `judoshiai/match-table.c:1058` |  |  | Small |
| Start with a file: `judoshiai <file.shi>` | `judoshiai/main.c:617` |  |  | A double click on a file opens the program |
| Ctrl+Q | `judoshiai/menus.c:204` |  |  | Small; the browser may keep the key |

### JudoShiai: C, not built, known (68)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Tournament Backup | `judoshiai/menus.c:870` | Backup | `internal/web/page/main.js:555` | Grey, but on no list for part 6. A copy to a folder after every result, weight and change of the order, the last 16 kept. Ours copies only when a file is opened (D-35) |
| Menu: Validate Database | `judoshiai/menus.c:871` | Database Validation | `internal/web/page/main.js:555` | Grey, but on no list for part 6. Finds duplicate seedings, athletes and clubs, missing categories, strange weights, extra spaces, damaged rows, and draws with too many of a club or country in one half |
| Menu: Load Custom Systems | `judoshiai/menus.c:872` |  | `internal/web/page/main.js:555` |  |
| Menu: SQL Dialog | `judoshiai/menus.c:873` |  | `internal/web/page/main.js:555` | Grey, but on no list for part 6. Questions and scripts straight to the file |
| Menu: Select From Another Shiai | `judoshiai/menus.c:878` | Add a Competitor from Another Database | `internal/web/page/main.js:556` | One athlete, or a whole category with its matches |
| Menu: Add From a Text File | `judoshiai/menus.c:879` | Add a Competitor from Another Database | `internal/web/page/main.js:556` | 16 fields, any separator, quote and text for girls, two letter codes, a header, preview and a check for duplicates |
| Menu: Add All From Another Shiai | `judoshiai/menus.c:880` | Add a Competitor from Another Database | `internal/web/page/main.js:556` | With or without weights, and with a clean-up of duplicates |
| Menu: Update Weights From Another Shiai | `judoshiai/menus.c:881` |  | `internal/web/page/main.js:556` |  |
| Menu: JSON | `judoshiai/menus.c:882` | JSON Files |  | Belongs to import and export, but has not even a grey row in our menu. The way to the Android scale and back |
| Menu: Read From Directory | `judoshiai/menus.c:883` | JSON Files |  | Belongs to import and export, but has not even a grey row in our menu. The way to the Android scale and back |
| Menu: Write To File | `judoshiai/menus.c:884` | JSON Files |  | Belongs to import and export, but has not even a grey row in our menu. The way to the Android scale and back |
| Menu: Bar Code Search | `judoshiai/menus.c:888` |  | `internal/web/page/main.js:559` | Grey, but on no list for part 6. Opens the athlete whose number is read from the card |
| Menu: New Team | `judoshiai/menus.c:893` | Team Events | `internal/web/page/main.js:560` |  |
| Menu: New Team Category | `judoshiai/menus.c:894` | Team Events | `internal/web/page/main.js:560` |  |
| Menu: Init Colors | `judoshiai/menus.c:897` |  | `internal/web/page/main.js:561` | Grey, but on no list for part 6 |
| Menu: Show Colors | `judoshiai/menus.c:898` |  | `internal/web/page/main.js:561` | Grey, but on no list for part 6 |
| Menu: Copy to Server | `judoshiai/menus.c:914` | Upload Results to a Server | `internal/web/page/main.js:564` | FTP and SFTP, password or key, and a log file |
| Menu: Run Script | `judoshiai/menus.c:915` |  | `internal/web/page/main.js:564` | Runs the scripts that come with the program, in Lua and Lisp |
| Menu: Communication | `judoshiai/menus.c:923` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Shows which programs are connected |
| Menu: Own IP Addresses | `judoshiai/menus.c:925` | IP Network | `internal/web/page/main.js:565` | Grey here. The clock, the board and the scale have it |
| Menu: Show Attached Connections | `judoshiai/menus.c:926` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Shows which programs are connected |
| Menu: Club Text Selection | `judoshiai/menus.c:937` | Club Names and Countries | `internal/web/page/main.js:565` | Grey, but on no list for part 6. It rules the sheets, the cards, the results and what the clocks and boards are sent. Ours is always the club |
| Menu: Club Name Only | `judoshiai/menus.c:938` | Club Names and Countries | `internal/web/page/main.js:565` | Grey, but on no list for part 6. It rules the sheets, the cards, the results and what the clocks and boards are sent. Ours is always the club |
| Menu: Country Name Only | `judoshiai/menus.c:939` | Club Names and Countries | `internal/web/page/main.js:565` | Grey, but on no list for part 6. It rules the sheets, the cards, the results and what the clocks and boards are sent. Ours is always the club |
| Menu: Both Club and Country | `judoshiai/menus.c:940` | Club Names and Countries | `internal/web/page/main.js:565` | Grey, but on no list for part 6. It rules the sheets, the cards, the results and what the clocks and boards are sent. Ours is always the club |
| Menu: Sheet Layout | `judoshiai/menus.c:943` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: Weights Visible | `judoshiai/menus.c:944` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: Grade Visible | `judoshiai/menus.c:945` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: Name Format | `judoshiai/menus.c:946` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6 |
| Menu: Name Surname, Country/Club | `judoshiai/menus.c:947` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6 |
| Menu: Surname Name, Country/Club | `judoshiai/menus.c:948` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6 |
| Menu: Country/Club,  Surname Name | `judoshiai/menus.c:949` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6 |
| Menu: Pool Style 2 | `judoshiai/menus.c:950` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: Use Belt Colors | `judoshiai/menus.c:951` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: Sheet Font | `judoshiai/menus.c:952` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: SVG Templates | `judoshiai/menus.c:953` | SVG Templates for the Sheets | `internal/web/page/main.js:565` |  |
| Menu: Mirror Tatami Order | `judoshiai/menus.c:955` |  | `internal/web/page/main.js:566` | Grey, but on no list for part 6 |
| Menu: Alpha tatami (eg. A, B, etc.) | `judoshiai/menus.c:956` |  | `internal/web/page/main.js:566` | Grey, but on no list for part 6. Also part of the answer to the other programs |
| Menu: Print Logo | `judoshiai/menus.c:958` |  | `internal/web/page/main.js:565` | Grey, but on no list for part 6. Ours draws them as they are from the start |
| Menu: Scale Serial Interface... | `judoshiai/menus.c:965` |  | `internal/web/page/main.js:567` | Also shows the weight live in the window of the athlete |
| Menu: Medal Matches... | `judoshiai/menus.c:966` |  | `internal/web/page/main.js:567` | Grey, but on no list for part 6. Sends finals, bronze matches and the last of a pool to a mat of their own, and delays them |
| Menu: Scale Serial Interface | `judoshiai/menus.c:968` |  | `internal/web/page/main.js:567` | Also shows the weight live in the window of the athlete |
| Menu: Move Medal Matches | `judoshiai/menus.c:969` |  | `internal/web/page/main.js:567` | Grey, but on no list for part 6. Sends finals, bronze matches and the last of a pool to a mat of their own, and delays them |
| Window of a category: Edit, for one class of its own | `judoshiai/competitors.c:672` |  | `internal/web/page/main.js:362` | Goes with editing the category properties |
| Live weight from a scale in the window of an athlete | `judoshiai/competitors.c:794` |  |  | Needs the serial scale and the message SCALE |
| Tatami tab: put another athlete in a match of a team | `judoshiai/matches.c:4393` | Team Events |  |  |
| Row menu: Compose Unofficial Category | `judoshiai/popup-menu.c:754` |  | `internal/web/page/main.js:542` | Grey, but on no list for part 6. A name from gender, age and weight, such as `U13-38,5` |
| Row menu: Copy Competitors | `judoshiai/popup-menu.c:797` |  | `internal/web/page/main.js:545` | Grey, but on no list for part 6. Makes a second row of the athlete, for a start in two categories |
| Row menu: Random Weigh-In | `judoshiai/popup-menu.c:395` |  | `internal/web/page/main.js:552` | Grey, but on no list for part 6. Picks a number of athletes at random, from each chosen category or from all of them |
| Row menu: Color | `judoshiai/popup-menu.c:863` |  | `internal/web/page/main.js:552` | Grey, but on no list for part 6. A colour for a category |
| Properties, tab Rules | `judoshiai/properties.c:1443` | New Tournament | `internal/web/page/main.js:441` | Not built yet. |
| Properties, tab Pool settings | `judoshiai/properties.c:1444` | New Tournament | `internal/web/page/main.js:441` | Not built yet. |
| Properties, tab Team event | `judoshiai/properties.c:1445` | New Tournament | `internal/web/page/main.js:441` | Not built yet. With team events |
| Properties, tab Default systems | `judoshiai/properties.c:1396` | New Tournament | `internal/web/page/main.js:441` | Not built yet. |
| Properties, tab Grade names | `judoshiai/properties.c:1447` | New Tournament | `internal/web/page/main.js:441` | Not built yet. The names are followed. The French and English ones for Canada do not come by themselves |
| Properties, tab Statistics | `judoshiai/properties.c:1448` | New Tournament | `internal/web/page/main.js:441` | Not built yet. What goes into the statistics |
| Properties, tab Color | `judoshiai/properties.c:1449` | New Tournament | `internal/web/page/main.js:441` | Not built yet. Colours of the categories |
| Category properties: Age text and highest age | `judoshiai/set-categories.c:1205` | Category Properties | `internal/web/page/main.js:469` | The table can be seen and reset, not changed. |
| Category properties: Match, rest, golden score and repechage time | `judoshiai/set-categories.c:1205` | Category Properties | `internal/web/page/main.js:469` | The table can be seen and reset, not changed. |
| Category properties: Pin times | `judoshiai/set-categories.c:1205` | Category Properties | `internal/web/page/main.js:469` | The table can be seen and reset, not changed. |
| Category properties: Weights and their texts | `judoshiai/set-categories.c:1205` | Category Properties | `internal/web/page/main.js:469` | The table can be seen and reset, not changed. |
| Category properties: Layout of the clock for an age group | `judoshiai/set-categories.c:1205` | Category Properties | `internal/web/page/main.js:469` | The table can be seen and reset, not changed. The clock can have a layout of its own for each group |
| Category properties: Four exceptions from the rules | `judoshiai/set-categories.c:1205` | Category Properties | `internal/web/page/main.js:469` | The table can be seen and reset, not changed. Followed from the file, see CatOpts |
| System: Custom | `judoshiai/judoshiai.h:161` | Supported Competition Systems | `internal/shiai/rules.go:478` | Refused with a text. The mat gives no matches at all to clocks and boards as long as such a match is left on it |
| Team events as a whole | `judoshiai/match-data.c:3387` | Team Events | `internal/shiai/pool.go:250` | Refused with a text. The mat gives no matches at all to clocks and boards as long as such a match is left on it |
| Own template for the cards, with bar code and QR code | `judoshiai/print.c:33` | Accreditation Card Customization |  | Ours has the standard card |
| Sheets from SVG templates, 252 of them come with it | `judoshiai/svg.c:1706` | SVG Templates for the Sheets |  |  |
| Matches of a team event in the results | `judoshiai/write-results.c:1216` | Team Events |  |  |

### JudoShiai: B, built, compared with the code (46)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Tournament | `judoshiai/menus.c:856` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: Competitors | `judoshiai/menus.c:857` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: Categories | `judoshiai/menus.c:858` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: Drawing | `judoshiai/menus.c:860` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: Results | `judoshiai/menus.c:861` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: Preferences | `judoshiai/menus.c:863` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: Help | `judoshiai/menus.c:864` |  | `internal/web/page/main.js:554` | Heading of a menu |
| Menu: New Tournament | `judoshiai/menus.c:866` | New Tournament | `internal/web/page/main.js:397` | One folder, D-35 |
| Menu: Open Tournament | `judoshiai/menus.c:867` |  | `internal/web/page/main.js:409` | One folder, D-35 |
| Menu: Properties | `judoshiai/menus.c:869` | New Tournament | `internal/web/page/main.js:432` | The window, for the tabs General and Initialize. The other tabs are rows of their own |
| Menu: Quit | `judoshiai/menus.c:874` |  | `internal/web/page/main.js:555` | Closes the competition and not the program. No Ctrl+Q |
| Menu: New Competitor | `judoshiai/menus.c:876` | Add One Competitor | `internal/web/page/main.js:525` | Ins instead of Ctrl+N, D-33 |
| Menu: Search Competitor | `judoshiai/menus.c:877` |  | `internal/web/page/main.js:365` | Same rule: the beginning of the last name |
| Menu: Remove Unweighted | `judoshiai/menus.c:885` |  | `internal/shiai/contest.go:530` | Read side by side |
| Menu: Restore Removed | `judoshiai/menus.c:886` |  | `internal/shiai/contest.go:535` | Read side by side |
| Menu: Delete Removed | `judoshiai/menus.c:887` |  | `internal/shiai/contest.go:544` | Asks first, the original does not: U-02 |
| Menu: New Category | `judoshiai/menus.c:892` | New Category | `internal/web/page/main.js:526` |  |
| Menu: Remove Empty | `judoshiai/menus.c:895` |  | `internal/shiai/contest.go:681` | Read side by side: teams without members go too, in both |
| Menu: Properties | `judoshiai/menus.c:902` | New Tournament | `internal/web/page/main.js:432` | The window, for the tabs General and Initialize. The other tabs are rows of their own |
| Menu: Automatic Sheet Update | `judoshiai/menus.c:927` |  | `internal/web/page/main.js:566` | For each screen |
| Menu: Language Selection | `judoshiai/menus.c:930` |  | `internal/web/page/main.js:565` |  |
| Menu: Password | `judoshiai/menus.c:954` |  | `internal/web/page/main.js:567` | Another password: for our own pages, not for port 8088; D-38 |
| Menu: Show | `judoshiai/menus.c:960` |  | `internal/web/page/main.js:477` |  |
| Menu: About | `judoshiai/menus.c:972` |  | `internal/web/page/main.js:570` |  |
| Sort by a column | `judoshiai/competitors.c:1755` |  | `internal/web/page/main.js:40` |  |
| Choose several rows with Ctrl and Shift | `judoshiai/competitors.c:1985` | New Category | `internal/web/page/main.js:214` |  |
| Window of an athlete: every field | `judoshiai/competitors.c:688` | Add One Competitor | `internal/web/page/main.js:325` | Long clubs kept whole, D-39; only what was changed is saved, D-29 |
| Window of a category: name, system, mat, group | `judoshiai/competitors.c:233` | New Category | `internal/web/page/main.js:353` |  |
| Sheets: click on a category shows its sheet | `judoshiai/sheets.c:3868` | Matches | `internal/web/page/day.js:55` | D-43 |
| Matches: last winner yellow until pressed, red and blue for rest | `judoshiai/match-table.c:1058` | Controlling the Matches | `internal/web/page/day.js:403` |  |
| Categories tab: drag to a mat and a group | `judoshiai/category-graph.c:634` | Controlling the Matches | `internal/shiai/desk.go:505` | Its own test only, not recorded from the original |
| Categories tab: colours, estimated time, anchor | `judoshiai/category-graph.c:114` | Controlling the Matches | `internal/shiai/day.go:317` |  |
| Row menu: Move Competitors to Category | `judoshiai/popup-menu.c:723` |  | `internal/web/page/main.js:541` | Ours refuses when the category is drawn, U-01 |
| Row menu: Move Competitors Here | `judoshiai/popup-menu.c:748` |  | `internal/web/page/main.js:542` | As above |
| Row menu: Draw and Print Selected | `judoshiai/popup-menu.c:766` |  | `internal/web/page/main.js:543` |  |
| Row menu: Remove Drawing | `judoshiai/popup-menu.c:782` |  | `internal/shiai/draw.go:461` | Read side by side. Says no for team events and systems of one's own: D-90 |
| Row menu: Remove Competitors | `judoshiai/popup-menu.c:803` |  | `internal/shiai/contest.go:525` |  |
| Row menu: Show Sheet | `judoshiai/popup-menu.c:812` |  | `internal/web/page/main.js:546` | In the tab, U-03 |
| Row menu: Print Selected Medal Sheets | `judoshiai/popup-menu.c:834` |  | `internal/web/page/main.js:547` | The names and medals are compared in TestManyAsRecorded, the look by eye; D-65, D-91, D-92. F-5, corrected |
| Category properties: Reset to Defaults | `judoshiai/set-categories.c:1225` | Category Properties | `internal/shiai/contest.go:798` | TestReset |
| Who gets a place in the results | `judoshiai/write-results.c:416` |  | `internal/shiai/medals.go` | TestManyAsRecorded. Differs in one case, which waits for a choice: F-3 |
| Schedule on paper | `judoshiai/print.c:1614` |  | `internal/shiai/schedule.go:4` | D-67 |
| Statistics in the results | `judoshiai/write-results.c:41` | Online Results | `internal/shiai/site.go:164` | Part of the 557 files. Which columns are chosen in the tab Statistics, not built |
| Row menu: Expand All and Collapse All | `judoshiai/popup-menu.c:707` |  | `internal/web/page/main.js:540` |  |
| Tatami tab, menu: Expand All, Collapse All and Remove comment | `judoshiai/matches.c:3340` |  | `internal/web/page/day.js:467` |  |
| Categories tab, menu: Unfreeze, Move Matches and Show Sheet | `judoshiai/category-graph.c:721` | Controlling the Matches | `internal/web/page/day.js:451` |  |

### JudoShiai: A, the same, compared (72)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Print Accreditation Cards | `judoshiai/menus.c:889` |  | `internal/web/page/main.js:559` | Laid beside the original by eye (results.md); TestCards and TestAllCards look at ours only. The window is ours, D-68 |
| Menu: Create Categories | `judoshiai/menus.c:896` |  | `internal/shiai/contest.go:562` | Compared in the lab, see main.md |
| Menu: Print All | `judoshiai/menus.c:899` |  | `internal/web/page/main.js:561` | TestPrintAll and 164 pages laid beside the original; the window is ours, D-68 |
| Menu: Print All (PDF) | `judoshiai/menus.c:900` |  | `internal/web/page/main.js:561` | TestPrintAll and 164 pages laid beside the original; the window is ours, D-68 |
| Menu: Print Matches (CSV) | `judoshiai/menus.c:901` |  | `internal/shiai/csv.go:4` | Laid beside the original (results.md); TestMatchFile looks at ours only. D-70 |
| Menu: Draw All Categories | `judoshiai/menus.c:909` | Drawing | `internal/shiai/draw.go:422` | TestDrawsTheSame, about 300 categories |
| Menu: Print All (Web And PDF) | `judoshiai/menus.c:911` | Online Results | `internal/shiai/site.go:164` | TestSiteKey, 557 files; D-71 to D-77 |
| Menu: Print Schedule | `judoshiai/menus.c:912` |  | `internal/shiai/schedule.go:4` | Laid beside the original by eye, and its words in TestScheduleKey; D-67 |
| Menu: GDPR | `judoshiai/menus.c:916` | General Data Protection Regulation | `internal/shiai/site_test.go:274` | TestHidden; D-71 |
| Menu: Automatic Match Delay | `judoshiai/menus.c:957` | Automatic Match Delay | `internal/shiai/desk.go:367` | TestAsRecorded with it on and off |
| Sheets: buttons 10 7 5 3 1 and X at the next match | `judoshiai/sheets.c:3868` |  | `internal/shiai/hand.go:340` | TestByHandAsRecorded; the window was not pressed; D-62 |
| Matches: drag to another place or mat | `judoshiai/match-table.c:1183` | Controlling the Matches | `internal/shiai/hand.go:81` | TestByHandAsRecorded; D-57 |
| Matches, menu: Next match | `judoshiai/match-table.c:991` | Controlling the Matches | `internal/shiai/hand.go:61` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Preparing | `judoshiai/match-table.c:997` | Controlling the Matches | `internal/shiai/hand.go:61` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Delay the match | `judoshiai/match-table.c:1003` | Controlling the Matches | `internal/shiai/hand.go:61` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Remove delay | `judoshiai/match-table.c:1009` | Controlling the Matches | `internal/shiai/hand.go:61` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Freeze match order | `judoshiai/match-table.c:1017` | Controlling the Matches | `internal/shiai/hand.go:173` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Unfreeze exported | `judoshiai/match-table.c:1023` | Controlling the Matches | `internal/shiai/hand.go:173` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Unfreeze imported | `judoshiai/match-table.c:1029` | Controlling the Matches | `internal/shiai/hand.go:173` | TestByHandAsRecorded; the window was not pressed |
| Matches, menu: Unfreeze this | `judoshiai/match-table.c:1035` | Controlling the Matches | `internal/shiai/hand.go:173` | TestByHandAsRecorded; the window was not pressed |
| Tatami tab: Set score | `judoshiai/matches.c:3541` | Matches | `internal/shiai/hand.go:394` | TestByHandAsRecorded; D-58, D-63 |
| Tatami tab: Set time | `judoshiai/matches.c:3703` |  | `internal/shiai/hand.go:495` | TestByHandAsRecorded |
| Tatami tab: comment of a match or a whole category | `judoshiai/matches.c:421` | Matches | `internal/shiai/hand.go:61` | TestByHandAsRecorded |
| Row menu: Draw Selected | `judoshiai/popup-menu.c:761` |  | `internal/web/page/main.js:543` | TestDrawsTheSame |
| Row menu: Draw Manually | `judoshiai/popup-menu.c:771` |  | `internal/shiai/drawhand.go:94` | TestDrawByHandAsRecorded, 193 draws; D-60 |
| Row menu: Edit Drawing | `judoshiai/popup-menu.c:787` |  | `internal/shiai/drawhand.go:109` | TestDrawByHandAsRecorded |
| Row menu: Print Selected Sheets | `judoshiai/popup-menu.c:817` |  | `internal/web/page/main.js:546` | Laid beside the original by eye; TestPrintKey only draws them. D-68 |
| Row menu: Print Selected Weigh-in Sheets | `judoshiai/popup-menu.c:829` |  | `internal/web/page/main.js:547` | Laid beside the original by eye; D-66 |
| Row menu: Print Selected Accreditation Cards | `judoshiai/popup-menu.c:840` |  | `internal/web/page/main.js:548` | Laid beside the original by eye |
| Row menu: Move Matches | `judoshiai/popup-menu.c:268` |  | `internal/shiai/hand.go:227` | TestByHandAsRecorded, TestMoveRounds |
| Country rules: International | `judoshiai/judoshiai.h:556` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Finnish | `judoshiai/judoshiai.h:557` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Swedish | `judoshiai/judoshiai.h:558` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Estonian | `judoshiai/judoshiai.h:559` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Spanish | `judoshiai/judoshiai.h:560` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Norwegian | `judoshiai/judoshiai.h:561` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: British | `judoshiai/judoshiai.h:562` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Australian | `judoshiai/judoshiai.h:563` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Danish | `judoshiai/judoshiai.h:564` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Polish | `judoshiai/judoshiai.h:565` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Slovakian | `judoshiai/judoshiai.h:566` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Ukrainian | `judoshiai/judoshiai.h:567` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: German | `judoshiai/judoshiai.h:568` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| Country rules: Canadian | `judoshiai/judoshiai.h:569` | Supported Competition Systems | `internal/shiai/rules.go:425` | The values were compared in the lab, from every system to every other; TestReset keeps some of them |
| System: Pool | `judoshiai/judoshiai.h:139` | Supported Competition Systems | `internal/shiai/rules.go:341` | TestGoesOnTheSame, TestPlacesAsJudoShiai |
| System: Double pool | `judoshiai/judoshiai.h:140` | Supported Competition Systems | `internal/shiai/rules.go:341` | TestGoesOnTheSame, TestPlacesAsJudoShiai |
| System: Double pool 2 | `judoshiai/judoshiai.h:154` | Supported Competition Systems | `internal/shiai/rules.go:341` | TestGoesOnTheSame, TestPlacesAsJudoShiai |
| System: Double pool 3 | `judoshiai/judoshiai.h:160` | Supported Competition Systems | `internal/shiai/rules.go:341` | TestGoesOnTheSame, TestPlacesAsJudoShiai |
| System: Quad pool | `judoshiai/judoshiai.h:147` | Supported Competition Systems | `internal/shiai/rules.go:341` | TestGoesOnTheSame, TestPlacesAsJudoShiai |
| System: Best of 3 | `judoshiai/judoshiai.h:157` | Supported Competition Systems | `internal/shiai/rules.go:341` | TestGoesOnTheSame, TestPlacesAsJudoShiai |
| Knockout: Double Repechage (Finnish) | `judoshiai/judoshiai.h:141` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Swe Dubbelt Återkval | `judoshiai/judoshiai.h:116` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Swe Direkt Återkval | `judoshiai/judoshiai.h:117` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Est D Klass | `judoshiai/judoshiai.h:118` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: No Repechage | `judoshiai/judoshiai.h:119` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Swe Enkelt Återkval | `judoshiai/judoshiai.h:120` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Esp Doble Perdida | `judoshiai/judoshiai.h:121` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Esp Repesca Doble | `judoshiai/judoshiai.h:123` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Esp Repesca Simple | `judoshiai/judoshiai.h:124` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Modified Double Elimination | `judoshiai/judoshiai.h:125` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Double Repechage One Bronze | `judoshiai/judoshiai.h:126` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Double Lost | `judoshiai/judoshiai.h:127` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Gbr Knock Out | `judoshiai/judoshiai.h:128` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Den Double Elimination | `judoshiai/judoshiai.h:129` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Est D Klass One Bronze | `judoshiai/judoshiai.h:130` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Ger Repechage | `judoshiai/judoshiai.h:131` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| Knockout: Cdn Mod Dbl Elimination | `judoshiai/judoshiai.h:132` | Supported Competition Systems | `internal/shiai/rules.go:335` | TestGoesOnTheSame |
| How the draw is made: seeds, clubs, countries | `judoshiai/drawing.c:296` | Draw Algorithm | `internal/shiai/draw.go:60` | TestDrawsTheSame, TestDrawsAsJudoShiai; D-52 |
| The order of the matches and the next match | `judoshiai/db-matches.c:1420` |  | `internal/shiai/desk.go:193` | TestAsRecorded |
| Places in pools, with ties | `judoshiai/matches.c:666` |  | `internal/shiai/pool.go:429` | TestPlacesAsJudoShiai |
| Place to n tatamis | `judoshiai/menus.c:281` | New Category | `internal/shiai/desk.go:425` | TestPlacedAsJudoShiai |
| Web pages of the results, and the files for other programs | `judoshiai/write-results.c:113` | Online Results | `internal/shiai/site.go:164` | 557 files the same |

### JudoShiai: E, left out (13)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: JudoTimer | `judoshiai/menus.c:862` |  |  | Made in the source but never added to the menu bar: nobody sees it |
| Menu: Open Tournament from Net | `judoshiai/menus.c:868` |  |  | Made in the source but not in the menu: nobody sees it. The choice itself is in the window of the results where it is used |
| Menu: Print Competitors With Template | `judoshiai/menus.c:890` |  |  | Made in the source but not in the menu: nobody sees it. The choice itself is in the window of the results where it is used |
| Menu: Print Schedule to PDF | `judoshiai/menus.c:913` |  |  | Made in the source but not in the menu: nobody sees it. The choice itself is in the window of the results where it is used |
| Menu: Communication Node | `judoshiai/menus.c:924` |  |  | Made in the source but not in the menu: nobody sees it. The choice itself is in the window of the results where it is used |
| Menu: Automatic Web Page Update | `judoshiai/menus.c:928` |  |  | Made in the source but not in the menu: nobody sees it. The choice itself is in the window of the results where it is used |
| Asks at the start if another JudoShiai is running | `judoshiai/main.c:562` |  | `internal/shiai/host_test.go:104` | Ours refuses to open when the port is taken, U-04 |
| Place and size of the window remembered | `judoshiai/main.c:130` |  |  | The browser does that |
| Lisp and Lua window, `--lisp`, `--lua`, `-console` | `judoshiai/main.c:627` |  |  | For making scripts. Goes with Run Script if it is ever built |
| Results in a window where any folder can be chosen | `judoshiai/write-results.c:2185` |  | `internal/shiai/site.go:4` | D-72 |
| Row menu: Print Selected Accreditation Cards To Default Printer | `judoshiai/popup-menu.c:845` |  |  | D-68: a web page cannot print without the window of the browser |
| Window of users and passwords | `judoshiai/auth.c:137` |  |  | Commented out in the original |
| Window *Which one is correct?* between two files | `judoshiai/util.c:437` |  |  | Never opened in 4.4.2 |

## The file .shi


### The file .shi: C, not built, known (42)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Custom systems stored in the file | `judoshiai/custom-category.c:688` |  |  | Ours never writes to tables it does not know, so they stay |
| Property three_matches_for_two | `judoshiai/properties.c:198` |  | `internal/shiai/pool.go:62` | Followed, and turned into Best of 3 when the file is opened, as in the original. No window |
| Property WinNeededForMedal | `judoshiai/properties.c:206` |  | `internal/shiai/medals.go` | Followed when it is in the file, but there is no window for changing it. F-3 |
| Property SeededToFixedPlaces | `judoshiai/properties.c:212` |  | `internal/shiai/pool.go:62` | Followed when it is in the file, but there is no window for changing it |
| Property SeededDontGetAutomaticByes | `judoshiai/properties.c:218` |  | `internal/shiai/draw.go:388` | Followed when it is in the file, but there is no window for changing it |
| Property UseFirstPlacesOnly | `judoshiai/properties.c:224` |  | `internal/shiai/pool.go:62` | Followed when it is in the file, but there is no window for changing it |
| Property GoldenScoreWinGives1Point | `judoshiai/properties.c:237` |  | `internal/shiai/pool.go:62` | Followed when it is in the file, but there is no window for changing it |
| Property Rules2017 | `judoshiai/properties.c:243` |  | `internal/shiai/pool.go:62` | Followed when it is in the file, but there is no window for changing it |
| Property Rules2018 | `judoshiai/properties.c:250` |  | `internal/shiai/pool.go:62` | Followed when it is in the file, but there is no window for changing it |
| Property Rules2025 | `judoshiai/properties.c:257` |  | `internal/shiai/pool.go:63` | Followed when it is in the file, but there is no window for changing it |
| Property DefaultCat1 | `judoshiai/properties.c:264` |  | `internal/shiai/rules.go:425` | Followed when it is in the file, but there is no window for changing it |
| Property DefaultCat2 | `judoshiai/properties.c:271` |  | `internal/shiai/rules.go:425` | Followed when it is in the file, but there is no window for changing it |
| Property DefaultCat3 | `judoshiai/properties.c:278` |  | `internal/shiai/rules.go:425` | Followed when it is in the file, but there is no window for changing it |
| Property DefaultCat4 | `judoshiai/properties.c:285` |  | `internal/shiai/rules.go:425` | Followed when it is in the file, but there is no window for changing it |
| Property DefaultCat5 | `judoshiai/properties.c:292` |  | `internal/shiai/rules.go:425` | Followed when it is in the file, but there is no window for changing it |
| Property DefaultCat6 | `judoshiai/properties.c:299` |  | `internal/shiai/rules.go:425` | Followed when it is in the file, but there is no window for changing it |
| Property DPool2CarriedForwardPoints | `judoshiai/properties.c:306` |  | `internal/shiai/pool.go:63` | Followed when it is in the file, but there is no window for changing it |
| Property TwoPoolBronzes | `judoshiai/properties.c:312` |  | `internal/shiai/pool.go:63` | Followed when it is in the file, but there is no window for changing it. Together with the medal rule: F-3 |
| Property Resolve3WayTiesByScoreType | `judoshiai/properties.c:318` |  | `internal/shiai/pool.go:459` | Followed when it is in the file, but there is no window for changing it |
| Property Resolve3WayTiesByTime | `judoshiai/properties.c:324` |  | `internal/shiai/pool.go:460` | Followed when it is in the file, but there is no window for changing it |
| Property Resolve3WayTiesByWeights | `judoshiai/properties.c:330` |  | `internal/shiai/pool.go:461` | Followed when it is in the file, but there is no window for changing it |
| Property TieBreakerDetected | `judoshiai/properties.c:336` |  | `internal/shiai/day.go:273` | Followed when it is in the file, but there is no window for changing it |
| Property MixPoolMatchesIntoRounds | `judoshiai/properties.c:342` |  | `internal/shiai/desk.go:285` | Followed when it is in the file, but there is no window for changing it |
| Property SwitchGis | `judoshiai/properties.c:348` |  | `internal/shiai/pool.go:201` | Followed when it is in the file, but there is no window for changing it |
| Property GradeNames | `judoshiai/properties.c:354` |  | `internal/shiai/contest.go:920` | Followed when it is in the file, but there is no window for changing it |
| Property CatOpts | `judoshiai/properties.c:361` |  | `internal/shiai/pool.go:71` | Exceptions for an age group. Followed. No window for changing it |
| Property UseConf2 | `judoshiai/properties.c:368` |  | `internal/shiai/pool.go:63` | Followed when it is in the file, but there is no window for changing it |
| Property IpponValue | `judoshiai/properties.c:374` |  | `internal/shiai/pool.go:130` | Followed when it is in the file, but there is no window for changing it |
| Property WazaariValue | `judoshiai/properties.c:380` |  | `internal/shiai/pool.go:132` | Followed when it is in the file, but there is no window for changing it |
| Property YukoValue | `judoshiai/properties.c:386` |  | `internal/shiai/pool.go:135` | Followed when it is in the file, but there is no window for changing it |
| Property HanteiValue | `judoshiai/properties.c:392` |  | `internal/shiai/pool.go:140` | Followed when it is in the file, but there is no window for changing it |
| Property IpponValue2 | `judoshiai/properties.c:398` |  | `internal/shiai/pool.go:130` | Followed when it is in the file, but there is no window for changing it |
| Property WazaariValue2 | `judoshiai/properties.c:404` |  | `internal/shiai/pool.go:132` | Followed when it is in the file, but there is no window for changing it |
| Property YukoValue2 | `judoshiai/properties.c:410` |  | `internal/shiai/pool.go:135` | Followed when it is in the file, but there is no window for changing it |
| Property HanteiValue2 | `judoshiai/properties.c:416` |  | `internal/shiai/pool.go:140` | Followed when it is in the file, but there is no window for changing it |
| Property ExtraMatchInTeamsPointsTie | `judoshiai/properties.c:470` |  |  | Team events |
| Property IgnorePointsInTeamEvent | `judoshiai/properties.c:476` |  |  | Team events |
| Property SkipUnnecessaryMatches | `judoshiai/properties.c:482` |  |  | Team events |
| Property ExtraMatchGoldenScore | `judoshiai/properties.c:490` |  |  | Team events |
| Property ExtraMatchIfOneCompMissing | `judoshiai/properties.c:497` |  |  | Team events |
| Property Colors | `judoshiai/properties.c:505` |  |  | Kept in the file, not used and cannot be changed |
| Property KeepLosersPoints | `judoshiai/properties.c:512` |  | `internal/shiai/pool.go:321` | Followed when it is in the file, but there is no window for changing it |

### The file .shi: B, built, compared with the code (14)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Makes a new file with the five tables | `judoshiai/db.c:599` |  | `internal/shiai/file.go:150` | D-42 |
| Gives an older file the columns it lacks | `judoshiai/db.c:538` |  | `internal/shiai/file.go:138` | TestOldFile |
| Property Competition | `judoshiai/properties.c:158` |  | `internal/shiai/print.go:110` |  |
| Property Date | `judoshiai/properties.c:165` |  | `internal/shiai/print.go:110` |  |
| Property DateFormat | `judoshiai/properties.c:170` |  | `internal/shiai/given.go:183` | Read, and the first one is written; cannot be chosen in our window |
| Property Place | `judoshiai/properties.c:175` |  | `internal/shiai/print.go:111` |  |
| Property Time | `judoshiai/properties.c:180` |  | `internal/shiai/print.go:76` |  |
| Property NumTatamis | `judoshiai/properties.c:185` |  | `internal/shiai/contest.go:710` |  |
| Property WhiteFirst | `judoshiai/properties.c:192` |  | `internal/shiai/given.go:63` | Always on, in both |
| Table competitors, 17 columns | `judoshiai/db.c:58` |  | `internal/shiai/file.go:47` | Same columns in the same order |
| Table categories, 18 columns | `judoshiai/db.c:79` |  | `internal/shiai/file.go:52` | Same columns in the same order. The colour is kept and not used |
| Table matches, 15 columns | `judoshiai/db.c:101` |  | `internal/shiai/file.go:57` | Same columns in the same order |
| Table info, 2 columns | `judoshiai/db.c:120` |  | `internal/shiai/file.go:61` | Same columns in the same order |
| Table catdef, 14 columns | `judoshiai/db.c:126` |  | `internal/shiai/file.go:62` | Same columns in the same order |

### The file .shi: A, the same, compared (8)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Fills in the properties an older file lacks | `judoshiai/db.c:457` |  | `internal/shiai/complete.go` | TestManyAsRecorded, TestCompleted. F-1, corrected |
| Turns "three matches for two" into Best of 3 | `judoshiai/db.c:585` |  | `internal/shiai/complete.go` | TestManyAsRecorded. F-4, corrected |
| Property UseIjfPoints | `judoshiai/properties.c:422` |  | `internal/shiai/complete.go` | Points for a win as older versions wrote them. Turned into the new ones when the file is opened, as in the original. TestManyAsRecorded |
| Property UsePts_100_10_1_h | `judoshiai/properties.c:430` |  | `internal/shiai/complete.go` | Points for a win as older versions wrote them. Turned into the new ones when the file is opened, as in the original. TestManyAsRecorded |
| Property UsePts_10_7_5_1 | `judoshiai/properties.c:438` |  | `internal/shiai/complete.go` | Points for a win as older versions wrote them. Turned into the new ones when the file is opened, as in the original. TestManyAsRecorded |
| Property UsePts_10_1_h | `judoshiai/properties.c:446` |  | `internal/shiai/complete.go` | Points for a win as older versions wrote them. Turned into the new ones when the file is opened, as in the original. TestManyAsRecorded |
| Property UsePts_10_3_1 | `judoshiai/properties.c:454` |  | `internal/shiai/complete.go` | Points for a win as older versions wrote them. Turned into the new ones when the file is opened, as in the original. TestManyAsRecorded |
| Property UsePts_10_5_1 | `judoshiai/properties.c:462` |  | `internal/shiai/complete.go` | Points for a win as older versions wrote them. Turned into the new ones when the file is opened, as in the original. TestManyAsRecorded |

### The file .shi: E, left out (2)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Takes away columns it does not know | `judoshiai/db.c:573` |  |  | U-05: ours leaves them, so nothing is lost. 4.4.2 is the newest we know |
| Property EqualScoreLessShidoWins | `judoshiai/properties.c:231` |  |  | The row is commented out in the original |

## JudoTimer


### JudoTimer: D, missing, not known before (10)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: View Log | `judotimer/menus.c:988` | Log File | `internal/web/page/timer.js:382` | Ours has only the results since the page was opened. See the row about the log file |
| Menu: Manual | `judotimer/menus.c:1060` |  | `internal/web/page/timer.js:372` | Some lines, where the original opens the handbook |
| Menu: Quick guide | `judotimer/menus.c:1061` |  |  | One page with the keys. Small |
| Log file `judotimer_<date>.log` with every event | `judotimer/stopwatch.c:146` | Log File | `internal/web/page/timer.js:361` | Start, stop, holds, points, shido, golden score, rest and next match, each with the time on the clock. What one looks at when a result is questioned |
| Window of the competitors: Show Flags | `judotimer/show-ad.c:105` | Preferences |  | Our window has one size. D-28 says that the board has no flags, which is right, but this window has |
| Window of the competitors: Show Initial of Name | `judotimer/show-ad.c:105` | Preferences |  | Our window has one size. D-28 says that the board has no flags, which is right, but this window has |
| Window of the competitors: Flag size | `judotimer/menus.c:817` | Preferences |  | Our window has one size. D-28 says that the board has no flags, which is right, but this window has |
| Window of the competitors: Name size | `judotimer/menus.c:822` | Preferences |  | Our window has one size. D-28 says that the board has no flags, which is right, but this window has |
| Mark when the judogi control is missing, in the window of the competitors | `judotimer/show-ad.c:1706` |  |  | Belongs to JudoJudogi |
| Key Ctrl+Q | `judotimer/menus.c:475` |  |  | Small; the browser may keep the key |

### JudoTimer: C, not built, known (10)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Replay Video | `judotimer/menus.c:990` | Video Stream Setup | `internal/web/page/timer.js:361` | Grey |
| Menu: Confirm SVG File | `judotimer/menus.c:1002` |  | `internal/web/page/timer.js:364` | Grey |
| Menu: Display customized layout | `judotimer/menus.c:1016` | JudoTimer Display Layout Customization | `internal/web/page/timer.js:366` | Grey. The choice *Display customized layout* is not there |
| Menu: Custom Layout File | `judotimer/menus.c:1017` | JudoTimer Display Layout Customization | `internal/web/page/timer.js:366` | Grey. The choice *Display customized layout* is not there |
| Menu: Video server | `judotimer/menus.c:1042` | Video Stream Setup | `internal/web/page/timer.js:368` | Grey |
| Menu: Advertise | `judotimer/menus.c:1056` | Preferences | `internal/web/page/timer.js:371` | Grey. Pictures between the matches |
| Menu: Sound | `judotimer/menus.c:1057` | Preferences | `internal/web/page/timer.js:371` | Grey. 14 sounds come with the original, at the end of the time, a hold and a rest |
| Window of the competitors: own SVG picture | `judotimer/menus.c:890` | SVG Templates for the JudoTimer |  |  |
| A layout of its own for an age group | `judotimer/menus.c:785` | Category Properties |  | With Custom Layout File |
| Key V: replay the video | `judotimer/main.c:1897` |  |  | With the video |

### JudoTimer: B, built, compared with the code (76)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Hantei: white wins | `judotimer/menus.c:944` | Hantei | `internal/web/page/timer.js:359` |  |
| Menu: Hantei: blue wins | `judotimer/menus.c:945` | Hantei | `internal/web/page/timer.js:359` |  |
| Menu: Hansoku-make to white | `judotimer/menus.c:951` | Hansoku-make | `internal/web/page/timer.js:359` |  |
| Menu: Hansoku-make to blue | `judotimer/menus.c:952` | Hansoku-make | `internal/web/page/timer.js:359` |  |
| Menu: Contest | `judotimer/menus.c:969` |  | `internal/web/page/timer.js:356` | Heading of a menu |
| Menu: Preferences | `judotimer/menus.c:970` |  | `internal/web/page/timer.js:356` | Heading of a menu |
| Menu: Help | `judotimer/menus.c:971` |  | `internal/web/page/timer.js:356` | Heading of a menu |
| Menu: Match duration: automatic | `judotimer/menus.c:974` | New Match | `internal/web/page/timer.js:357` |  |
| Menu: Match duration: 2 min (short pin times) | `judotimer/menus.c:975` | New Match | `internal/web/page/timer.js:357` |  |
| Menu: Match duration: 2 min | `judotimer/menus.c:976` | New Match | `internal/web/page/timer.js:357` |  |
| Menu: Match duration: 3 min | `judotimer/menus.c:977` | New Match | `internal/web/page/timer.js:357` |  |
| Menu: Match duration: 4 min | `judotimer/menus.c:978` | New Match | `internal/web/page/timer.js:357` |  |
| Menu: Match duration: 5 min | `judotimer/menus.c:979` | New Match | `internal/web/page/timer.js:357` |  |
| Menu: Golden Score | `judotimer/menus.c:980` | Golden Score | `internal/web/page/timer.js:358` | D-22 |
| Menu: Hikiwake | `judotimer/menus.c:984` |  | `internal/web/page/timer.js:360` |  |
| Menu: Clear selection | `judotimer/menus.c:985` |  | `internal/web/page/timer.js:360` |  |
| Menu: Switch sides | `judotimer/menus.c:986` |  | `internal/web/page/timer.js:360` |  |
| Menu: Show Competitors | `judotimer/menus.c:989` |  | `internal/web/page/timer.js:361` |  |
| Menu: Red background | `judotimer/menus.c:993` | Preferences | `internal/web/page/timer.js:362` |  |
| Menu: Full screen mode | `judotimer/menus.c:994` | Preferences | `internal/web/page/timer.js:362` |  |
| Menu: Stop clock on Ippon | `judotimer/menus.c:995` | Preferences | `internal/web/page/timer.js:362` |  |
| Menu: Confirm New Match | `judotimer/menus.c:1001` | Preferences | `internal/web/page/timer.js:362` |  |
| Menu: View clocks only | `judotimer/menus.c:1003` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: No SOREMADE/IPPON texts | `judotimer/menus.c:1005` | Preferences | `internal/web/page/timer.js:362` |  |
| Menu: Show competitors | `judotimer/menus.c:1006` | Preferences | `internal/web/page/timer.js:365` | Ours is only on or off, see the rows about the window |
| Menu: Require judogi control | `judotimer/menus.c:1007` | Preferences | `internal/web/page/timer.js:362` |  |
| Menu: Display layout | `judotimer/menus.c:1009` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: Display layout 1 | `judotimer/menus.c:1010` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: Display layout 2 | `judotimer/menus.c:1011` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: Display layout 3 | `judotimer/menus.c:1012` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: Display layout 4 | `judotimer/menus.c:1013` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: Display layout 5 | `judotimer/menus.c:1015` | Preferences | `internal/web/page/timer.js:366` | D-20 |
| Menu: Name format | `judotimer/menus.c:1019` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Name Surname, Country/Club | `judotimer/menus.c:1020` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Surname, Name, Country/Club | `judotimer/menus.c:1021` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Country/Club  Surname, Name | `judotimer/menus.c:1022` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Country  Surname, Name | `judotimer/menus.c:1023` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Club  Surname, Name | `judotimer/menus.c:1024` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Country Surname | `judotimer/menus.c:1025` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Club Surname | `judotimer/menus.c:1026` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Surname, Name | `judotimer/menus.c:1027` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Surname | `judotimer/menus.c:1028` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Country | `judotimer/menus.c:1029` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Club | `judotimer/menus.c:1030` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Contest area | `judotimer/menus.c:1032` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Contest area not chosen | `judotimer/menus.c:1033` | Preferences | `internal/web/page/timer.js:367` | A window and not a menu, U-06 |
| Menu: Communication node | `judotimer/menus.c:1040` | Preferences | `internal/web/page/timer.js:368` |  |
| Menu: Own IP addresses | `judotimer/menus.c:1041` | Preferences | `internal/web/page/timer.js:368` |  |
| Menu: Set time | `judotimer/menus.c:1045` | Preferences | `internal/web/page/timer.js:368` | One window for all of them, U-06 |
| Menu: Increment time | `judotimer/menus.c:1046` | Preferences | `internal/web/page/timer.js:368` | One window for all of them, U-06 |
| Menu: Decrement time | `judotimer/menus.c:1047` | Preferences | `internal/web/page/timer.js:368` | One window for all of them, U-06 |
| Menu: Increment pin time | `judotimer/menus.c:1048` | Preferences | `internal/web/page/timer.js:368` | One window for all of them, U-06 |
| Menu: Decrement pin time | `judotimer/menus.c:1049` | Preferences | `internal/web/page/timer.js:368` | One window for all of them, U-06 |
| Menu: Set clocks | `judotimer/menus.c:1050` | Preferences | `internal/web/page/timer.js:368` | One window for all of them, U-06 |
| Menu: Normal operation | `judotimer/menus.c:1052` | Preferences | `internal/web/page/timer.js:370` | Follows a clock in our own program, D-24. Not a real JudoTimer: see Network |
| Menu: Slave mode | `judotimer/menus.c:1054` | Preferences | `internal/web/page/timer.js:370` | Follows a clock in our own program, D-24. Not a real JudoTimer: see Network |
| Menu: Font | `judotimer/menus.c:1058` |  | `internal/web/page/timer.js:371` |  |
| Menu: About | `judotimer/menus.c:1062` |  | `internal/web/page/timer.js:375` |  |
| Key 0 to 5 a new match | `judotimer/stopwatch.c:1016` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key 6 a new match | `judotimer/main.c:1910` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key 9 golden score | `judotimer/stopwatch.c:1031` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key Space: clock | `judotimer/stopwatch.c:1539` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key Enter: hold | `judotimer/stopwatch.c:1575` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key Up and down: who holds | `judotimer/stopwatch.c:1569` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key F1 to F8: points, with Shift to take away | `judotimer/stopwatch.c:1636` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key K and L: points for the hold | `judotimer/stopwatch.c:1649` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key T: show the competitors | `judotimer/stopwatch.c:1501` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key Ctrl+F: full screen | `judotimer/main.c:1879` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key Ctrl+M: menu | `judotimer/main.c:1844` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Key Ctrl+C, B, E and G | `judotimer/stopwatch.c:1471` | Clocks and Scoreboard | `internal/web/page/engine.js:320` | Compared in the code, line by line |
| Keys Ctrl+N and Ctrl+W | `judotimer/stopwatch.c:1483` |  | `internal/web/page/engine.js:320` | Other keys, D-19 |
| Options -t, -a, -s: mat, address, slave | `judotimer/main.c:2591` |  | `internal/web/page/timer.js:19` | An address with the mat in it, or the menu |
| The clock, holds, points, shido, golden score and winner | `judotimer/stopwatch.c:73` | Golden Score | `internal/web/page/engine.js:6` | About 1,600 lines laid beside each other, no undeclared difference found; D-21, D-22, D-56. The two have not been driven by the same key presses |
| Rest time at the clock | `judotimer/stopwatch.c:135` | Automatic Rest Time | `internal/web/page/engine.js:26` | That our program sends it was seen with two real JudoTimer. Our clock itself was compared with the code; D-56 |
| Wheel over a digit: correct the clock or the hold | `judotimer/main.c:1800` |  | `internal/web/page/timer.js:321` |  |
| Rules 2025, 2018, 2017 and Old | `judotimer/menus.c:48` | Preferences | `internal/web/page/timer.js:363` |  |

### JudoTimer: E, left out (11)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Undo! | `judotimer/menus.c:972` |  |  | Only draws the window again. Our Undo is an extra, D-27 |
| Menu: Quit | `judotimer/menus.c:991` |  |  | The browser closes the page |
| Menu: No free shido | `judotimer/menus.c:997` |  |  | Commented out in the original |
| Menu: White first | `judotimer/menus.c:1004` |  |  | Made in the source but not in the menu |
| Menu: VLC control | `judotimer/menus.c:1043` |  |  | Made in the source but not in the menu |
| Menu: Master mode | `judotimer/menus.c:1053` |  |  | Made in the source but not in the menu |
| Key S: sonomama | `judotimer/stopwatch.c:1542` | Clocks and Scoreboard |  | Empty in the original. The handbook still has it |
| Keys Ctrl+Shift+D and F, options -d -m -SAVE -TEST | `judotimer/main.c:2599` |  |  | For testing |
| Option -transparent, -console | `judotimer/main.c:2168` |  |  | Goes with the TV logo |
| TV logo and VLC | `judotimer/tvlogo.c:231` |  |  | The start of it is commented out in the original |
| Rules for under 12 in Germany, `rulesgeru12` | `judotimer/main.c:96` |  |  | Only by writing in the settings file by hand |

## JudoInfo


### JudoInfo: D, missing, not known before (1)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Manual | `judoinfo/menus.c:452` | JudoInfo | `internal/web/page/info.js:192` | One line, where the original opens the handbook |

### JudoInfo: C, not built, known (2)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: SVG Templates | `judoinfo/menus.c:443` | SVG Templates for the JudoInfo | `internal/web/page/info.js:188` | Grey |
| Options -mjpeg and -fps: the board as a video | `judoinfo/main.c:932` | JudoInfo |  |  |

### JudoInfo: B, built, compared with the code (18)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Preferences | `judoinfo/menus.c:430` | JudoInfo | `internal/web/page/info.js:177` | Heading of a menu |
| Menu: Help | `judoinfo/menus.c:431` | JudoInfo | `internal/web/page/info.js:177` | Heading of a menu |
| Menu: Full screen mode | `judoinfo/menus.c:435` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Normal display | `judoinfo/menus.c:436` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Small display | `judoinfo/menus.c:437` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Horizontal display | `judoinfo/menus.c:438` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Mirror tatami order | `judoinfo/menus.c:439` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Red background | `judoinfo/menus.c:441` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Write to file | `judoinfo/menus.c:442` | JudoInfo | `internal/web/page/info.js:188` | D-12 |
| Menu: Show bracket | `judoinfo/menus.c:444` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Font | `judoinfo/menus.c:445` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Communication node | `judoinfo/menus.c:449` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: Own IP addresses | `judoinfo/menus.c:450` | JudoInfo | `internal/web/page/info.js:178` | Real JudoInfo and ours were shown the same competition |
| Menu: About | `judoinfo/menus.c:453` | JudoInfo | `internal/web/page/info.js:193` |  |
| Click on a winner: seen | `judoinfo/main.c:71` | JudoInfo | `internal/web/page/info.js:161` |  |
| Right click: ask for everything again | `judoinfo/main.c:1112` |  | `internal/web/page/info.js:169` |  |
| Show Tatami 1 to 20 | `judoinfo/menus.c:418` | JudoInfo | `internal/web/page/info.js:184` |  |
| Options -a and -t | `judoinfo/main.c:939` |  | `internal/web/page/info.js:11` | Chosen in the menu, and remembered |

### JudoInfo: E, left out (2)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Quit | `judoinfo/menus.c:433` | JudoInfo |  | The browser closes the page |
| Menu: White first | `judoinfo/menus.c:440` | JudoInfo |  | Made in the source but not in the menu |

## JudoWeight


### JudoWeight: D, missing, not known before (1)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Manual | `judoweight/menus.c:522` | JudoWeight | `internal/web/page/weight.js:161` | One line, where the original opens the handbook |

### JudoWeight: C, not built, known (5)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Scale Serial Interface | `judoweight/menus.c:512` | JudoWeight | `internal/web/page/weight.js:153` | Grey. The part that reads the characters is there and tested (TestScaleReader) |
| Menu: Print label | `judoweight/menus.c:517` | SVG Templates for the JudoWeight | `internal/web/page/weight.js:156` | Grey |
| Menu: No margins | `judoweight/menus.c:518` | SVG Templates for the JudoWeight | `internal/web/page/weight.js:156` | Grey |
| Menu: Fit page | `judoweight/menus.c:519` | SVG Templates for the JudoWeight | `internal/web/page/weight.js:156` | Grey |
| Menu: SVG Templates | `judoweight/menus.c:520` | SVG Templates for the JudoWeight | `internal/web/page/weight.js:156` | Grey |

### JudoWeight: B, built, compared with the code (9)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Preferences | `judoweight/menus.c:505` | JudoWeight | `internal/web/page/weight.js:150` | Heading of a menu |
| Menu: Help | `judoweight/menus.c:506` | JudoWeight | `internal/web/page/weight.js:150` | Heading of a menu |
| Menu: Communication node | `judoweight/menus.c:510` | JudoWeight | `internal/web/page/weight.js:151` |  |
| Menu: Own IP addresses | `judoweight/menus.c:511` | JudoWeight | `internal/web/page/weight.js:151` |  |
| Menu: No manual edit | `judoweight/menus.c:514` | JudoWeight | `internal/web/page/weight.js:151` |  |
| Menu: Automatic send | `judoweight/menus.c:515` | JudoWeight | `internal/web/page/weight.js:151` |  |
| Menu: Password | `judoweight/menus.c:516` | JudoWeight | `internal/web/page/weight.js:151` |  |
| Menu: About | `judoweight/menus.c:523` | JudoWeight | `internal/web/page/weight.js:162` |  |
| Log file with every weight | `judoweight/main.c:643` | JudoWeight | `internal/weigh/host.go:180` |  |

### JudoWeight: A, the same, compared (2)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Scale Correction Table | `judoweight/menus.c:513` | Scale calibration | `internal/web/page/weight.js:153` | TestSameAsTheOriginal, TestTableOrder |
| Weigh in: ID, weight, control, answer | `judoweight/main.c:269` | JudoWeight | `internal/weigh/station.go:5` | Five weigh-ins with a real JudoWeight, ten messages the same byte for byte; D-05, D-06, D-07 |

### JudoWeight: E, left out (1)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Quit | `judoweight/menus.c:508` | JudoWeight |  | The browser closes the page |

## JudoProxy


### JudoProxy: D, missing, not known before (7)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Menu: Preferences | `judoproxy/menus.c:240` |  |  | The whole program is missing |
| Menu: Help | `judoproxy/menus.c:241` |  |  | The whole program is missing |
| Menu: Quit | `judoproxy/menus.c:243` |  |  | The whole program is missing |
| Menu: Communication node | `judoproxy/menus.c:245` |  |  | The whole program is missing |
| Menu: Own IP addresses | `judoproxy/menus.c:246` |  |  | The whole program is missing |
| Menu: Manual | `judoproxy/menus.c:251` |  |  | The whole program is missing |
| Menu: About | `judoproxy/menus.c:252` |  |  | The whole program is missing |

## Network


### Network: D, missing, not known before (7)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Message SET_COMMENT | `common/comm.h:164` | Protocol |  | JudoShiai tells the network when a comment is set, and takes it from another JudoShiai. Ours does neither. The other programs do not use it |
| Message SET_POINTS | `common/comm.h:165` | Protocol |  | As SET_COMMENT, for points set by hand |
| Message UPDATE_LABEL | `common/comm.h:173` | Protocol |  | From a clock that leads to one that follows. Ours and a real JudoTimer cannot follow each other |
| Message LANG | `common/comm.h:179` | Protocol |  | The words of another language, for the programs in the browser |
| Message LABELS | `common/comm.h:182` | Protocol |  | As UPDATE_LABEL |
| Port 2311: One clock follows another, and the whole competition is sent to *Open Tournament from Net* | `common/comm.h:114` | Protocol |  | A real JudoTimer cannot follow ours, nor the other way. The handbook says 2312. The whole file is not wanted there in ours |
| Port 5001 and 5030: WebSocket in the clock and the board | `common/comm.h:121` | Protocol |  | For showing the clock in a browser. Ours is a browser page already |

### Network: C, not built, known (42)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Message EDIT_COMPETITOR | `common/comm.h:174` | Protocol | `internal/shiai/server.go:178` | Find and weight are there. Save a whole athlete (`EDIT_OP_SET`), and the judogi control (`EDIT_OP_SET_JUDOGI`), are not; nor the flags with the coming matches in the answer |
| Message SCALE | `common/comm.h:175` | Protocol | `internal/shiai/server.go:178` | The live weight |
| Message EVENT | `common/comm.h:177` | Protocol | `internal/shiai/server.go:178` | Port 8088 |
| Message WEB | `common/comm.h:178` | Protocol | `internal/shiai/server.go:178` | Port 8088 |
| Message SETTINGS | `common/comm.h:184` | Protocol | `internal/shiai/server.go:178` | Not the choice Alpha tatami |
| Port 2315: WebSocket for the browser programs | `common/comm.h:115` | Protocol |  | With 8088 |
| Port 2316: Scale in the browser | `common/comm.h:116` | Protocol |  | With the serial scale |
| Port 2317: Between clocks in browsers | `common/comm.h:117` | Protocol |  | With 8088 |
| Port 2318: WebSocket for messages | `common/comm.h:118` | Protocol |  | With 8088 |
| Port 2319: A small database for the browser programs | `common/comm.h:119` | Protocol |  | With 8088 |
| Port 12310 and 12311: Multicast | `common/comm.h:125` | Protocol |  |  |
| 8088: /competitors | `judoshiai/httpd.c:2302` | Web Browser Based Interface |  |  |
| 8088: /delcompetitors | `judoshiai/httpd.c:2304` | Web Browser Based Interface |  |  |
| 8088: /getcompetitor | `judoshiai/httpd.c:2306` | Web Browser Based Interface |  |  |
| 8088: /setcompetitor | `judoshiai/httpd.c:2308` | Web Browser Based Interface |  |  |
| 8088: /categories | `judoshiai/httpd.c:2310` | Web Browser Based Interface |  |  |
| 8088: /judotimer | `judoshiai/httpd.c:2312` | Web Browser Based Interface |  |  |
| 8088: /password | `judoshiai/httpd.c:2314` | Web Browser Based Interface |  |  |
| 8088: /login | `judoshiai/httpd.c:2316` | Web Browser Based Interface |  |  |
| 8088: /logout | `judoshiai/httpd.c:2318` | Web Browser Based Interface |  |  |
| 8088: /matchinfo | `judoshiai/httpd.c:2320` | Web Browser Based Interface |  |  |
| 8088: /nameinfo | `judoshiai/httpd.c:2322` | Web Browser Based Interface |  |  |
| 8088: /nextmatch | `judoshiai/httpd.c:2324` | Web Browser Based Interface |  |  |
| 8088: /matchresult | `judoshiai/httpd.c:2326` | Web Browser Based Interface |  |  |
| 8088: /restcancel | `judoshiai/httpd.c:2328` | Web Browser Based Interface |  |  |
| 8088: /sqlcmd | `judoshiai/httpd.c:2330` | Web Browser Based Interface |  |  |
| 8088: /judoshiai | `judoshiai/httpd.c:2332` | Web Browser Based Interface |  |  |
| 8088: /web | `judoshiai/httpd.c:2334` | Web Browser Based Interface |  |  |
| 8088: /getmatch | `judoshiai/httpd.c:2336` | Web Browser Based Interface |  |  |
| 8088: /js.png | `judoshiai/httpd.c:2338` | Web Browser Based Interface |  |  |
| 8088: /index.html | `judoshiai/httpd.c:2340` | Web Browser Based Interface |  |  |
| 8088, /json: getcomp | `judoshiai/comm.c:403` | Web Browser Based Interface |  |  |
| 8088, /json: setweight | `judoshiai/comm.c:403` | Web Browser Based Interface |  |  |
| 8088, /json: lang | `judoshiai/comm.c:415` | Web Browser Based Interface |  |  |
| 8088, /json: setcomp | `judoshiai/comm.c:423` | Web Browser Based Interface |  |  |
| 8088, /json: sql | `judoshiai/comm.c:428` | Web Browser Based Interface |  |  |
| 8088, /json: matches | `judoshiai/comm.c:446` | Web Browser Based Interface |  |  |
| 8088, /json: draw | `judoshiai/comm.c:461` | Web Browser Based Interface |  |  |
| 8088, /json: validate | `judoshiai/comm.c:475` | Web Browser Based Interface |  |  |
| 8088, /json: accrcard | `judoshiai/comm.c:484` | Web Browser Based Interface |  |  |
| 8088, /json: movcat | `judoshiai/comm.c:494` | Web Browser Based Interface |  |  |
| 8088, /json: categories | `judoshiai/comm.c:520` | Web Browser Based Interface |  |  |

### Network: B, built, compared with the code (7)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Message ACK | `common/comm.h:163` | Protocol | `internal/wire/wire.go:6` |  |
| Message HELLO | `common/comm.h:166` | Protocol | `internal/wire/wire.go:6` | The name of the competition. Sent, see the test; not used when received |
| Message NAME_REQ | `common/comm.h:170` | Protocol | `internal/wire/wire.go:6` | Not the names of the weights in a team event |
| Message ALL_REQ | `common/comm.h:171` | Protocol | `internal/wire/wire.go:6` |  |
| Message CANCEL_REST_TIME | `common/comm.h:172` | Protocol | `internal/wire/wire.go:6` |  |
| Message LOOKUP_COMP | `common/comm.h:180` | Protocol | `internal/wire/wire.go:6` | Search by name |
| Message SETTINGS_REQ | `common/comm.h:183` | Protocol | `internal/wire/wire.go:6` |  |

### Network: A, the same, compared (7)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Message NEXT_MATCH | `common/comm.h:161` | Protocol | `internal/wire/wire.go:6` | TestTimerSameBytes, real JudoTimer |
| Message RESULT | `common/comm.h:162` | Protocol | `internal/wire/wire.go:6` | As above |
| Message DUMMY | `common/comm.h:167` | Protocol | `internal/wire/wire.go:6` |  |
| Message MATCH_INFO | `common/comm.h:168` | Protocol | `internal/wire/wire.go:6` | Real JudoInfo |
| Message NAME_INFO | `common/comm.h:169` | Protocol | `internal/wire/wire.go:6` | Real JudoInfo and JudoTimer. Ours always sends the club, whatever Club Text Selection says |
| Port 2310: The programs | `common/comm.h:113` | Protocol |  | Real JudoTimer, JudoInfo and JudoWeight |
| Found by itself on the network (SSDP) | `common/ip.c:90` | Communication Node | `internal/link/discover.go:4` | Real programs found ours again after a restart |

### Network: E, left out (4)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Message INPUT | `common/comm.h:181` | Protocol |  | Between parts of the browser clock |
| Port 5000: JudoServer | `common/comm.h:120` | Protocol |  | Not used by anything in the menus |
| Port 2309 and 2308: a file service | `judoshiai/main.c:599` | Protocol |  | Not wanted in ours |
| Found under the name judoshiai.local (mDNS) | `common/ip.c:1028` | Web Browser Based Interface |  | Goes with 8088 |

## Other programs


### Other programs: D, missing, not known before (2)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| JudoProxy: passes the messages between two networks, and shows cameras | `judoproxy/main.c:440` |  |  | For halls with separate networks, and for video |
| In the browser: judoreferee | `flutter/judoreferee/lib/main.dart:20` | Web Browser Based Interface |  | Referees and judges: who is on which mat. *Experimental*, says the handbook |

### Other programs: C, not built, known (31)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| JudoJudogi | `judojudogi/main.c:661` | JudoJudogi |  | Judogi control. Looked at on its own, not in this list |
| Program `serial`: a scale for the browser | `serial/main.c:95` | JudoWeight |  | Types of scale: Normal, Stathmos, AP-1, MyWeight |
| In the browser: judoshiai | `flutter/judoshiai/lib/main.dart:19` | Web Browser Based Interface |  | Competitors, categories and cards in the browser. *Only for experimental usage*, says the handbook |
| In the browser: judotimer | `flutter/judotimer/lib/main.dart:22` | Web version |  | The clock in a browser or a phone, with a file of settings for OBS Studio. Ours is another page that does the same, without OBS |
| In the browser: judoinfo | `flutter/judoinfo/lib/main.dart:18` | Web Browser Based Interface |  | The board in a browser. Ours is a page already |
| In the browser: judoweight | `flutter/judoweight/lib/main.dart:23` | Web Browser Based Interface |  | The scale on a phone: reads the card with the camera, keeps the weights without a network |
| In the browser: results | `flutter/results/lib/main.dart:23` |  |  | Results for phones; ours are the extra functions, D-73 and D-79 |
| Older page: competitors.html | `etc/html/competitors.html:1` | Web Browser Based Interface |  |  |
| Older page: editcomp.html | `etc/html/editcomp.html:1` | Web Browser Based Interface |  |  |
| Older page: editproperties.html | `etc/html/editproperties.html:1` | Web Browser Based Interface |  |  |
| Older page: info.html | `etc/html/info.html:1` | Web Browser Based Interface |  |  |
| Older page: shiai.html | `etc/html/shiai.html:1` | Web Browser Based Interface |  |  |
| Older page: show_comp.html | `etc/html/show_comp.html:1` | Web Browser Based Interface |  |  |
| Older page: timer.html | `etc/html/timer.html:1` | Web Browser Based Interface |  |  |
| Older page: validate.html | `etc/html/validate.html:1` | Web Browser Based Interface |  |  |
| Older page: weight.html | `etc/html/weight.html:1` | Web Browser Based Interface |  |  |
| Older page: ask_new_match.html | `etc/html/ask_new_match.html:1` | Web Browser Based Interface |  |  |
| Script: athletes.lua | `svg-lua/athletes.lua:1` |  |  | With Run Script |
| Script: awards.lua | `svg-lua/awards.lua:1` |  |  | With Run Script |
| Script: controllistbycategory.lua | `svg-lua/controllistbycategory.lua:1` |  |  | With Run Script |
| Script: delegationcontrollist.lua | `svg-lua/delegationcontrollist.lua:1` |  |  | With Run Script |
| Script: delegationcontrollistbyclub.lua | `svg-lua/delegationcontrollistbyclub.lua:1` |  |  | With Run Script |
| Script: medals.lua | `svg-lua/medals.lua:1` |  |  | With Run Script |
| Script: nations.lua | `svg-lua/nations.lua:1` |  |  | With Run Script |
| Script: print-matches.lua | `svg-lua/print-matches.lua:1` |  |  | With Run Script |
| Script: weighin-list.lua | `svg-lua/weighin-list.lua:1` |  |  | With Run Script |
| Script: file-match-statistics.svg | `svg-lisp/file-match-statistics.svg:1` |  |  | With Run Script |
| Script: print-match-statistics.svg | `svg-lisp/print-match-statistics.svg:1` |  |  | With Run Script |
| Script: print-matches.svg | `svg-lisp/print-matches.svg:1` |  |  | With Run Script |
| Script: print-medals.svg | `svg-lisp/print-medals.svg:1` |  |  | With Run Script |
| Examples of systems of your own, for 3, 8 and 16 and a Finnish set | `custom-examples/rr-3.txt:1` |  |  | With Load Custom Systems |

### Other programs: A, the same, compared (1)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Older page: coach.html | `etc/html/coach.html:1` | Web Browser Based Interface | `internal/shiai/site_test.go:50` | Part of the results, compared with them |

### Other programs: E, left out (5)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Auto-update | `auto-update/main.c:417` |  |  | Left out of the build of 4.4.2 too |
| Program `utils`: turns an old file into a new one | `utils/main.c:116` |  |  | For developers |
| JudoLive for Raspberry Pi and for Android |  | JudoLive for Raspberry Pi |  | Programs of their own. Their source is not with JudoShiai 4.4.2. They take the scoreboard from JudoTimer, and ours has nothing for them to connect to |
| JudoWeight for Android |  | JudoWeight for Android |  | The source of that program was not found with 4.4.2. The page for phones in `flutter/judoweight` is a row of its own |
| JudoHttpd |  | JudoHttpd |  | In the handbook, but not in the source of 4.4.2 |

## Languages


### Languages: B, built, compared with the code (20)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Language fi | `common/language.c:68` |  | `internal/web/page/texts.json:3` | The words from the original. New texts in ours are only in English and Swedish |
| Language sv | `common/language.c:68` |  | `internal/web/page/texts.json:411` | The words from the original. New texts in ours are only in English and Swedish |
| Language en | `common/language.c:68` |  | `internal/web/page/texts.json:726` | The words from the original. New texts in ours are only in English and Swedish |
| Language es | `common/language.c:68` |  | `internal/web/page/texts.json:759` | The words from the original. New texts in ours are only in English and Swedish |
| Language et | `common/language.c:68` |  | `internal/web/page/texts.json:1080` | The words from the original. New texts in ours are only in English and Swedish |
| Language uk | `common/language.c:68` |  | `internal/web/page/texts.json:728` | The words from the original. New texts in ours are only in English and Swedish |
| Language is | `common/language.c:68` |  | `internal/web/page/texts.json:1671` | The words from the original. New texts in ours are only in English and Swedish |
| Language nb | `common/language.c:68` |  | `internal/web/page/texts.json:2002` | The words from the original. New texts in ours are only in English and Swedish |
| Language pl | `common/language.c:68` |  | `internal/web/page/texts.json:2367` | The words from the original. New texts in ours are only in English and Swedish |
| Language sk | `common/language.c:68` |  | `internal/web/page/texts.json:2722` | The words from the original. New texts in ours are only in English and Swedish |
| Language nl | `common/language.c:68` |  | `internal/web/page/texts.json:3135` | The words from the original. New texts in ours are only in English and Swedish |
| Language cs | `common/language.c:68` |  | `internal/web/page/texts.json:3506` | The words from the original. New texts in ours are only in English and Swedish |
| Language de | `common/language.c:68` |  | `internal/web/page/texts.json:3824` | The words from the original. New texts in ours are only in English and Swedish |
| Language da | `common/language.c:68` |  | `internal/web/page/texts.json:4218` | The words from the original. New texts in ours are only in English and Swedish |
| Language he | `common/language.c:68` |  | `internal/web/page/texts.json:4562` | The words from the original. New texts in ours are only in English and Swedish |
| Language fr | `common/language.c:68` |  | `internal/web/page/texts.json:4934` | The words from the original. New texts in ours are only in English and Swedish |
| Language fa | `common/language.c:68` |  | `internal/web/page/texts.json:5319` | The words from the original. New texts in ours are only in English and Swedish |
| Language en_CA | `common/language.c:68` |  | `internal/web/page/texts.json:5663` | The words from the original. New texts in ours are only in English and Swedish |
| Language fr_CA | `common/language.c:68` |  | `internal/web/page/texts.json:5709` | The words from the original. New texts in ours are only in English and Swedish |
| Language en_US | `common/language.c:68` |  | `internal/web/page/texts.json:6097` | The words from the original. New texts in ours are only in English and Swedish |

### Languages: E, left out (1)

| Item | Original | Handbook | Ours | Note |
| --- | --- | --- | --- | --- |
| Language ru | `common/language.c:68` |  |  | Commented out in the original |

## Saved settings

Every key the programs save in their own files. They say again what is in the tables above, and are not counted.

| Program | Status | Keys | Why |
| --- | --- | --- | --- |
| judoshiai | B | `autoarrange`, `automatic_sheet_update`, `drawsystem`, `gdprcatage`, `gdprcompage`, `language`, `printlanguagestr`, `showcolumns` | kept in our own settings |
| judoshiai | C | `alphatatami`, `mirror`, `beltcolors`, `gradevisible`, `weightvisible`, `poolstyle`, `printheaders`, `logofile`, `sheetfont`, `svgdir`, `printsvg`, `clubtext`, `namelayout`, `showcolors`, `customdir`, `medalmatchdelays`, `medalmatchtatamis`, `serialbaudrate`, `serialdevice`, `serialtype`, `ftppassword`, `ftppath`, `ftpport`, `ftpproto`, `ftpserver`, `ftpuser`, `sshprivkeyfile`, `sshpubkeyfile`, `webpassword` | with its grey row in the menu, or port 8088 |
| judoshiai | D | `clubabbr`, `ordercompcol` | see the rows about club names and columns |
| judoshiai | E | `nodeipaddress`, `win_x_pos`, `win_y_pos`, `win_width`, `win_height` | not needed: the browser, or a hidden menu |
| judotimer | B | `color`, `confirmmatch`, `displayfont`, `displaylayout`, `fullscreen`, `judogicontrol`, `language`, `namelayout`, `nodeipaddress`, `notexts`, `rules`, `showcompetitornames`, `stopippon`, `tatami` | kept for each screen |
| judotimer | C | `adsvgfile`, `adwin_h`, `adwin_w`, `adwin_x`, `adwin_y`, `confirmsvg`, `customlayoutfile`, `soundfile`, `videoipaddress`, `videoippath`, `videoipport`, `videopassword`, `videoproxyaddress`, `videoproxyport`, `videouser` | with the grey rows |
| judotimer | D | `flagsize`, `namesize`, `showflags`, `showletter` | the window of the competitors |
| judotimer | E | `tvlogoport`, `tvlogoscale`, `tvlogox`, `tvlogoy`, `vlcport`, `whitefirst` | hidden in the original |
| judoinfo | B | `bracket`, `displayfont`, `displaytype`, `fullscreen`, `language`, `mirror`, `nodeipaddress`, `redbackground` | kept for each screen |
| judoinfo | C | `svgfile` | SVG templates |
| judoinfo | E | `whitefirst` | hidden in the original |
| judoweight | B | `autosend`, `language`, `nodeipaddress`, `password`, `pwprotected`, `scalecalibdisplay`, `scalecalibreal`, `scalecalibused` | kept in our own settings |
| judoweight | C | `nomarg`, `printlabel`, `scale`, `serialbaudrate`, `serialdevice`, `serialtype`, `svgfile` | with the grey rows |
| judoproxy | D | `advertise`, `language`, `nodeipaddress` | the program is missing |
| common | C | `serialbaudrate`, `serialdevice`, `serialtype`, `svgfile` | shared code for the above |
| common | B | `nodeipaddress` | shared code for the above |
| judoshiai | C | `importtxt...`, about twenty | with Add From a Text File |
