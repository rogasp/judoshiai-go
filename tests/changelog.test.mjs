// SPDX-License-Identifier: GPL-3.0-or-later
// What is new stands in CHANGELOG.md and CHANGELOG.sv.md: the same days, as many points, and the same numbers.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

const read = (name) => readFileSync(new URL(`../${name}`, import.meta.url), "utf8").split(/^## /m).slice(1)
  .map((day) => ({ day: day.split("\n")[0], points: (day.match(/^- /gm) ?? []).length, numbers: day.match(/D-\d+/g) ?? [] }));

test("what is new is the same in both languages, the newest first", () => {
  const en = read("CHANGELOG.md"), days = en.map((d) => d.day);
  assert.deepEqual(read("CHANGELOG.sv.md"), en);
  assert.deepEqual(days, [...new Set(days)].sort().reverse());
});

test("every day with a change in the list of deviations has its notes", () => {
  const days = new Set(read("CHANGELOG.md").map((d) => d.day));
  const listed = readFileSync(new URL("../docs/deviations.md", import.meta.url), "utf8").split("## Changes")[1].match(/^### \S+/gm).map((l) => l.slice(4));
  assert.deepEqual(listed.filter((d) => !days.has(d)), []);
});
