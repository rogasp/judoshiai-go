// SPDX-License-Identifier: GPL-3.0-or-later
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

const css = readFileSync(new URL("../internal/web/page/main.css", import.meta.url), "utf8");
const rules = [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => [m[1].split(",").map((s) => s.trim()), m[2]]);
const of = (selector) => rules.filter(([list]) => list.includes(selector)).map(([, body]) => body).join(";");

test("a match that is fought is green and a moved one yellow, in the table and on a phone", () => {
  assert.match(of(".tl .gn"), /background:#008000/);
  assert.match(of(".lm .gn"), /background:#dff3e0/);
  assert.match(of(".tl .yw"), /background:#ff0/);
  assert.match(of(".lm .yw"), /background:#ff0/);
});
