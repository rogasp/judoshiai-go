// SPDX-License-Identifier: GPL-3.0-or-later
// Every deviation from JudoShiai stands in docs/deviations.md and in the code, with the same number.
import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";

const root = new URL("../", import.meta.url);
const code = ["main.go", ...readdirSync(new URL("internal", root), { recursive: true }).map((f) => `internal/${f}`)]
  .filter((f) => /\.(go|js|css|html)$/.test(f) && !f.endsWith("_test.go")).map((f) => readFileSync(new URL(f, root), "utf8")).join("\n");
const doc = readFileSync(new URL("docs/deviations.md", root), "utf8");

test("the list and the code have the same deviations", () => {
  const listed = [...doc.matchAll(/^\| (D-\d+) \|/gm)].map((m) => m[1]), done = new Set([...code.matchAll(/deviation (D-\d+)/g)].map((m) => m[1]));
  assert.ok(listed.length > 0);
  assert.equal(new Set(listed).size, listed.length, "a number is used twice");
  assert.deepEqual([...done].sort(), listed.toSorted());
});

test("everything new has a toggle with a name that is in the program", () => {
  for (const [, name] of doc.matchAll(/\| toggle: ([^|]+?) \|/g)) assert.ok(code.includes(`"${name}"`), name);
});
