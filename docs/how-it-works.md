# How it works

One program in the hall. It talks to JudoShiai, and serves the pages to the screens.

It can also be the main program itself: see [the main program](main.md).

    JudoShiai  <-- TCP 2310, its own protocol -->  judoshiai-go  <-- web page -->  tablets, phones, televisions

A page gets what it shows as a stream of events (`/events` and the like), at every change and at least every
five seconds. When nothing has come for a while the lamp turns red: the page has lost the program, whatever
it said last. What a page does goes back as small POST requests.

| Folder | What is in it |
| --- | --- |
| `main.go` | The options, and putting it together |
| `internal/wire` | JudoShiai's messages, to and from bytes |
| `internal/link` | One connection to JudoShiai: finds it, comes back after a break, keeps what is not sent |
| `internal/shiai` | The main program: the competition, its rules, the file and those who connect |
| `internal/paper` | Pages as PDF, PNG and SVG |
| `internal/results` | The folder with the web pages, and when they are written again |
| `internal/online` | The results on the web: signing in, what is chosen, and sending what has changed to CompDesk |
| `cmd/standard-pages`, `internal/pages` | Another program, for a server: [the standard pages](standard-pages.md) at CompDesk |
| `internal/weigh` | The scale, and the settings all parts share |
| `internal/info` | The info board |
| `internal/timer` | The clock's side in the hall: who runs which mat, results, and those who listen to a JudoTimer |
| `internal/judogi` | The judogi control: who is chosen on each screen, and the marks that are sent |
| `internal/web` | The pages and their addresses. `page/engine.js` holds the rules of the clock |
| `internal/demo` | A stand-in for JudoShiai, for `--demo` and the tests |
| `tools` | Go in a container, the translations, and what new competitions start with |

One package from others: `modernc.org/sqlite`, because a `.shi` file is an SQLite database. It is all Go, so
the program is still a single file for every system.

The parts and how they differ from the originals: [scale](scale.md), [info board](info-board.md),
[clock](timer.md), [judogi control](judogi.md), [main program](main.md). The ports: [network](network.md).

The settings are in `judoshiai-go/judoweight.json` in your settings folder (`--data` chooses another), and the competitions in `competitions` there. A log
of the weights sent is beside it. It has names in it: delete it when the competition is over.

`online.json` is there when a competition has been published on the web. It has the key to send that competition, and
only the user who runs the program can read it. On Windows it has the rights of the folder it is in, so do not put `--data`
in a folder that others can read. Disconnect the program at CompDesk if the file has been lost.
