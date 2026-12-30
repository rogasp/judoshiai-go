# JudoShiaiGO (working name)

JudoShiai rewritten in Go: the same functions and the same way of working, on a computer, a tablet or a
phone. Free and open, GPL-3.0-or-later. Not made by, or connected to, the authors of JudoShiai.

Built so far: **the scale** (JudoWeight), **the info board** (JudoInfo) and **the clock** (JudoTimer), as
close to the originals as possible, against a real JudoShiai. One program shows them all: `/weight`,
`/info` and `/timer`.

    judoshiai-go --demo        try it with made-up matches and athletes: T-1, T-2, T-3, T-42, T-81
    judoshiai-go               finds JudoShiai on the network, page on http://localhost:4390
    judoshiai-go --lan         tablets and phones on the same network can open the page too
    judoshiai-go --judoshiai 192.168.1.10

`--lan` has no sign-in, as JudoShiai itself has none: use it on the organiser's own network only.

## Develop

    tools/go.sh test ./...     Go in a container, nothing to install
    tools/go.sh build -o judoshiai-go .

    node --test tests/*.test.mjs   the rules of the clock

Only Go's own library is used. `docs/scale.md`, `docs/info-board.md` and `docs/timer.md` say how they
work and where they differ from the originals.

## Credit

Follows the source of JudoShiai 4.4.2, Copyright 2006-2026 Hannu Jokinen, and Steve Horvath for parts.
The language flags and translations come from there. See COPYING.
The flags of the countries: flag-icons, MIT, see `internal/web/page/flag/LICENSE`.
