# JudoShiaiGO (working name)

JudoShiai rewritten in Go: the same functions and the same way of working, on a computer, a tablet or a
phone. Free and open, GPL-3.0-or-later. Not made by, or connected to, the authors of JudoShiai.

Built so far: **the scale** (JudoWeight), as close to the original as possible, against a real JudoShiai.

    judoweight --demo          try it with made-up athletes: T-1, T-2, T-3, T-42, T-81
    judoweight                 finds JudoShiai on the network, page on http://localhost:4390
    judoweight --lan           tablets and phones on the same network can open the page too
    judoweight --judoshiai 192.168.1.10

`--lan` has no sign-in, as JudoShiai itself has none: use it on the organiser's own network only.

## Develop

    tools/go.sh test ./...     Go in a container, nothing to install
    tools/go.sh build -o judoweight .

Only Go's own library is used. `docs/scale.md` says how it works and where it differs from JudoWeight.

## Credit

Follows the source of JudoShiai 4.4.2, Copyright 2006-2026 Hannu Jokinen, and Steve Horvath for parts.
Flags and translations come from there. See COPYING.
