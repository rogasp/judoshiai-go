// SPDX-License-Identifier: GPL-3.0-or-later

import { test } from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const source = await readFile(new URL("../internal/web/page/label.js", import.meta.url), "utf8");
const { fill, plain, moment } = await import("data:text/javascript," + encodeURIComponent(source));
const when = new Date(2027, 0, 1, 9, 5, 7);
const who = { first: "Åsa", last: "O'Test & <b>", club: "Testbyns Judo", country: "SWE", weight: "65.35" };

test("the tags of a template as JudoWeight fills them", () => {
  for (const [template, want] of [
    ["%c-first-s-last-s-club", "Åsa O&apos;Test &amp; &lt;b&gt; Testbyns Judo"],
    ["%c-weight kg", "65.35 kg"],
    ["%c-weight!kg", "65.35kg"],
    ["%c-country-'/'-club", "SWE/Testbyns Judo"],
    ["%c-first-|a text longer than fifteen letters|-weight", "Åsaa text longer than fifteen letters65.35"],
    ["%d", "2027-01-01 09:05:07"],
    ["%c-nothing.", "."],
    ["%c-constructor.", "."],
    ["width=100% 50%;", "width=100% 50%;"],
  ]) assert.equal(fill(template, who, when), want, template);
});

test("a name cannot become a part of the file (deviation D-115)", () => {
  const bad = { ...who, first: `</text><script>alert(1)</script>`, last: "\x00%c-weight" };
  const out = fill("<text>%c-first-last</text>", bad, when);
  assert.ok(!out.includes("<script") && !out.includes("\x00") && out.includes("%c-weight"));
  assert.ok(!plain({ weight: "<b>" }, when).includes("<b>"));
});

test("the example has the competitor, the time and the weight", async () => {
  const label = fill(await readFile(new URL("../internal/web/page/weight-label.svg", import.meta.url), "utf8"), who, when);
  for (const text of ["Åsa O&apos;Test", "Testbyns Judo", moment(when), "65.35"]) assert.ok(label.includes(text), text);
  assert.ok(!/%[cd]/.test(label));
});
