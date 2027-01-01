# The standard pages

An organiser who shows a competition [on the web](results.md#on-the-web) chooses between CompDesk's live page and the
standard pages, those that JudoShiai makes. CompDesk does not have the code for them and must not: it is under the GPL. This
is a small program of its own that does, `cmd/standard-pages`. It runs beside CompDesk, for all competitions at once. Whoever
runs JudoShiaiGO in a hall does not need it.

## What it does

It asks CompDesk what may be shown of a competition, makes the pages with the same code as in the hall, and gives them out.

- No database, no files, no sign-in, no cookies, nothing in the log about visitors. It speaks to CompDesk and to nobody else.
- CompDesk is asked at most once a second for each competition, however many look. A closed page or a hidden name is gone
  after about a second. A large competition is made anew at most every few seconds.
- When CompDesk has not answered for ten seconds nothing is shown until it does: a name may have been hidden since.
- A picture is drawn when someone looks at it, and again only when something on it has changed.
- It keeps a set amount of pages and pictures in memory. What was wanted longest ago goes first.
- The addresses are `/<competition>/<file>`, with the names the files have in the hall. When the organiser has chosen the other
  look the visitor is sent there. A page that is not published is at `/<competition>/<key>/`.
- Every page has rules for the browser: nothing from elsewhere, no `eval`, not inside another page, not in search engines.
- The language is the browser's, among those that JudoShiai has. Otherwise English.

## What is different from the pages from the hall

The hall sends less than it knows, so the pages have less:

- The column for the grade is there and empty. There is no country.
- No page for the coaches, and no files for other programs.
- Who has neither a match nor a place is not in the lists.
- There is no row with who won the last match on the mat.
- A name that is hidden is a blank, and a child has the first name only, if the organiser has chosen that.
- The statistics have no table for the age groups.
- Three who are equal and are told apart by weight have no place on the sheet until it is in the results.
- The time of a match that both lost is empty, and a pool has no places before its first match.

## Running it

```
docker build -f cmd/standard-pages/Dockerfile -t standard-pages .
docker run --read-only --cap-drop ALL --security-opt no-new-privileges --memory 512m \
  -e STANDARD_PAGES_CLOUD=http://compdesk-cloud:4320 -e STANDARD_PAGES_SECRET=... standard-pages
```

| | |
| --- | --- |
| `STANDARD_PAGES_CLOUD` | Where CompDesk is on the inside. Never over the internet without https: the secret is in every question |
| `STANDARD_PAGES_SECRET` | At least 32 characters, the same as CompDesk has |
| `-listen` | `:4395` |
| `-memory` | Megabytes of pages and pictures to keep, 128 |

`/healthz` says that it lives. It has no https of its own: put it behind something that has.
