<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

**English** · [Svenska](README.sv.md) · [Suomi](README.fi.md)

[JudoShiai](https://judoshiai.sourceforge.io) rewritten in Go: the same functions and the same way of
working, on a computer, a tablet or a phone. One program runs on a computer in the hall. Every screen is
a web page, so there is nothing to install on the others.

![The clock on mat 1](docs/images/clock.png)

**Early days.** The scale, the info board and the clock work together with a real JudoShiai 4.4.2. The
main program, where the competition itself is run, is being built: the competitors and the weigh-in are there. Nothing here has been used at a real
competition yet, so keep JudoShiai's own programs at hand.

> JudoShiaiGO is a project of its own. It is not made by, or connected to, the authors of JudoShiai, and
> it is not the next version of it.

## What there is

| Part | Page | In JudoShiai | Now |
| --- | --- | --- | --- |
| [The scale](docs/scale.md) | `/weight` | JudoWeight | Ready to try |
| [The info board](docs/info-board.md) | `/info` | JudoInfo | Ready to try |
| [The clock](docs/timer.md) | `/timer` | JudoTimer | Ready to try |
| [The competitors and the file](docs/main.md) | `/main` | JudoShiai | Ready to try |
| Draw, matches, results | | JudoShiai | Being built |

It speaks JudoShiai's own protocol, so you can change one screen at a time: our scale beside a real
JudoTimer, or the other way round. The protocol is the same in JudoShiai 4.3.1 to
4.4.2. We have tried it with 4.4.2.

What JudoShiai does not have, such as searching by last name on the scale or large buttons for the clock,
is **off from the start**. Turn it on under Preferences, *Extra functions...*

| The scale | The info board |
| --- | --- |
| ![A weight has been sent](docs/images/scale.png) | ![Three mats with the matches to come](docs/images/info-board.png) |

## Try it

There is no file to download yet. You need [Docker](https://docs.docker.com/get-started/get-docker/) or
[Go](https://go.dev/dl/) 1.26 to build it.

```bash
git clone https://github.com/rogasp/judoshiai-go.git
cd judoshiai-go
tools/go.sh build -o judoshiai-go .    # Go in a container. With your own Go: go build -o judoshiai-go .
./judoshiai-go --demo
```

Open <http://localhost:4390>. The demo has made-up athletes and matches that play by themselves, and
saves nothing. On the scale, try the IDs T-1, T-2, T-3, T-42 and T-81.

With a real JudoShiai:

```bash
./judoshiai-go                              # finds JudoShiai on the network by itself
./judoshiai-go --judoshiai 192.168.1.10     # or say where it is
./judoshiai-go --lan                        # tablets and phones can open the pages too
```

`--lan` has no sign-in, as JudoShiai itself has none, except for the main program, which needs a password. Use it on the organiser's own network, never on the
one for the audience. [docs/network.md](docs/network.md) has every port.

## Help us

Run it beside JudoShiai at a training and [say what happened](../../issues/new/choose), also when all went
well. [CONTRIBUTING.md](CONTRIBUTING.md) says how to change the code, and
[docs/how-it-works.md](docs/how-it-works.md) where things are.

## Licence

GPL-3.0-or-later, the same as JudoShiai: [COPYING](COPYING). JudoShiai is Copyright 2006-2026 Hannu
Jokinen and 2023-2025 Steve Horvath. [NOTICE](NOTICE) says what comes from where.
