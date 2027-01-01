# Contributing

Thank you. A report from a training or a competition is worth as much as code.

## Report what happened

Use the forms under [Issues](../../issues/new/choose). No names of athletes, please, and never attach a
`.shi` file: it holds real people's names and years of birth.

## Send a change

1. Open an issue first if it is more than a small fix.
2. One thing for each pull request, with a test. All the tests below must pass.
3. Sign off your commits (`git commit -s`). It says that you have the right to give us the code
   ([Developer Certificate of Origin](https://developercertificate.org)). You keep your copyright, and the
   change is under GPL-3.0-or-later.

Rules we do not bend:

- **As JudoShiai first.** Somebody who knows JudoShiai must feel at home. What it does not have is off from
  the start and is turned on under *Extra functions...*
- **It must work beside the real programs.** Compare with them before you change what is sent.
- Every deviation from the original has a number, in the code and in [docs/deviations.md](docs/deviations.md), where
  its history is too. A test compares them.
- Whatever somebody in the hall can notice is written in [CHANGELOG.md](CHANGELOG.md) and
  [CHANGELOG.sv.md](CHANGELOG.sv.md), in the same commit, in the words of a user. A test compares the two.
- It works on a computer, a tablet and a phone.
- No new package without a very good reason. A hall computer must be able to run this for years.
- Only made-up names in tests, pictures and examples.

## Work on the code

```bash
tools/go.sh vet ./...
CGO_ENABLED=1 tools/go.sh test -race ./...
node --test tests/*.test.mjs                 # the rules of the clock, Node 24
tools/go.sh build -o judoshiai-go . && ./judoshiai-go --demo
```

`tools/go.sh` runs Go in a container, so nothing but Docker is needed. With Go 1.26 on the computer, write
`go` instead. The pages are plain HTML, CSS and JavaScript without a build step.

A new file starts with `SPDX-License-Identifier: GPL-3.0-or-later`. If it follows a file in JudoShiai, the
next line says which. Names and years are in [NOTICE](NOTICE), once.

The texts come from JudoShiai's own translations:
`python3 -I tools/texts.py <judoshiai source> > internal/web/page/texts.json`. Our own are in `common.js`.
