<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.svg"><img src="docs/images/logo.svg" alt="JudoShiaiGO" width="420"></picture>

**English** · [Svenska](README.sv.md) · [Suomi](README.fi.md)

Run a judo competition from any screen: a computer, a tablet or a phone. One program runs on a computer in
the hall. Every screen is a web page, so there is nothing to install on the others.

![The clock on mat 1](docs/images/clock.png)

> [!WARNING]
> **This is an alpha, for those who like to test.** Today you build the program yourself, so you need to
> be at home with a command line and Docker (or Go). It will not stay that way: the goal is **one file to
> download and start**, with nothing else to install.
>
> Nothing has been used at a real competition yet, so do not run one on it alone.

The scale reads a weighing scale on a serial cable and prints labels. That has been tried with a made-up scale only,
not yet with a real one.

The scale, the info board, the clock and the judogi control are ready to try, together with
[JudoShiai](https://judoshiai.sourceforge.io) 4.3.1 to 4.4.2 (tried with 4.4.2). The main program is being
built.

## What there is

| Part | Page | Now |
| --- | --- | --- |
| [The scale](docs/scale.md) | `/weight` | Ready to try |
| [The info board](docs/info-board.md) | `/info` | Ready to try |
| [The clock](docs/timer.md) | `/timer` | Ready to try |
| [The judogi control](docs/judogi.md) | `/judogi` | Ready to try |
| [Competitors, draw and sheets](docs/main.md) | `/main` | Ready to try |
| [Printing and web pages with the results](docs/results.md) | `/main` | Ready to try |
| Teams and more | | Being built |

Change one screen at a time: start with the scale, keep the rest.

[What is new](CHANGELOG.md) lists every change, day by day.

New functions, such as searching by last name or changing competitors on the scale, or large buttons for the clock, are **off from
the start**. Turn them on under Preferences, *Extra functions...*

| The scale | The info board |
| --- | --- |
| ![A weight has been sent](docs/images/scale.png) | ![Three mats with the matches to come](docs/images/info-board.png) |

## Try it

For now you need [Docker](https://docs.docker.com/get-started/get-docker/) or
[Go](https://go.dev/dl/) 1.26 to build it.

```bash
git clone https://github.com/rogasp/judoshiai-go.git
cd judoshiai-go
tools/go.sh build -o judoshiai-go .    # Go in a container. With your own Go: go build -o judoshiai-go .
./judoshiai-go --demo
```

Open <http://localhost:4390>. The demo has made-up athletes and matches that play by themselves, and
saves nothing. On the scale, try the IDs T-1, T-2, T-3, T-42 and T-81. In the judogi
control, choose a mat first, under Preferences.

In the hall:

```bash
./judoshiai-go                              # finds JudoShiai on the network by itself
./judoshiai-go --judoshiai 192.168.1.10     # or say where it is
./judoshiai-go --lan                        # tablets and phones can open the pages too
```

`--lan` has no sign-in, except for the main program, which asks for a password. Use it on the organiser's own network, never on the
one for the audience. [docs/network.md](docs/network.md) has every port.

## Help us

Run it at a training and [say what happened](../../issues/new/choose), also when all went
well. [CONTRIBUTING.md](CONTRIBUTING.md) says how to change the code, and
[docs/how-it-works.md](docs/how-it-works.md) where things are.
[docs/deviations.md](docs/deviations.md) lists every way it differs from JudoShiai.

## Licence

GPL-3.0-or-later: [COPYING](COPYING). Built on JudoShiai by Hannu Jokinen and Steve Horvath, see
[NOTICE](NOTICE).
