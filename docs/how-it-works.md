# How it works

One program in the hall. It talks to JudoShiai, and serves the pages to the screens.

    JudoShiai  <-- TCP 2310, its own protocol -->  judoshiai-go  <-- web page -->  tablets, phones, televisions

A page gets what it shows as a stream of events (`/events` and the like), at every change and at least every
five seconds. When nothing has come for a while the lamp turns red: the page has lost the program, whatever
it said last. What a page does goes back as small POST requests.

| Folder | What is in it |
| --- | --- |
| `main.go` | The options, and putting it together |
| `internal/wire` | JudoShiai's messages, to and from bytes |
| `internal/link` | One connection to JudoShiai: finds it, comes back after a break, keeps what is not sent |
| `internal/weigh` | The scale, and the settings all parts share |
| `internal/info` | The info board |
| `internal/timer` | The clock's side in the hall: who runs which mat, results, and those who listen to a JudoTimer |
| `internal/web` | The pages and their addresses. `page/engine.js` holds the rules of the clock |
| `internal/demo` | A stand-in for JudoShiai, for `--demo` and the tests |
| `tools` | Go in a container, and the translations |

The parts and how they differ from the originals: [scale](scale.md), [info board](info-board.md),
[clock](timer.md). The ports: [network](network.md).

The settings are in `judoshiai-go/judoweight.json` in your settings folder (`--data` chooses another). A log
of the weights sent is beside it. It has names in it: delete it when the competition is over.
