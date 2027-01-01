// SPDX-License-Identifier: GPL-3.0-or-later
// node --test tests/*.test.mjs
import test from "node:test";
import assert from "node:assert/strict";
import { Engine, signs, FIRST, SECOND } from "../internal/web/page/engine.js";

const match = (number = 1, more = {}) => ({ tatami: 1, category: 10001, number, minutes: 1 << 20, matchTime: 120, gsTime: 0, repTime: 0, restTime: 0,
  ippon: 20, wazaari: 10, yuko: 5, cat1: "U11-30", blue1: "Testlund\tHugo\tGER\tJC Musterstadt", white1: "Mönstergren\tTor\tSWE\tProvköping",
  cat2: "", blue2: "", white2: "", flags: 0, round: 4097, ...more });
function start(opt = {}, more = {}) {
  const out = [], e = new Engine((what, v) => out.push([what, v]));
  Object.assign(e.s.opt, opt);
  e.next(match(1, more));
  e.show(false);
  const do_ = (...keys) => {
    for (const k of keys) {
      if (typeof k === "number") e.pass(k);
      else { e.key(k.replace("-", ""), k.startsWith("-")); e.pass(0.11); }
    }
    return e.s;
  };
  return { e, do: do_, out, results: () => out.filter(([w]) => w === "result").map(([, r]) => r) };
}
const pts = (s) => s.pts.map((p) => p.slice(0, 4).join("")).join(" ");

test("the same keys as in the recording of the real timer", () => {
  const t = start();
  t.do("space", 2, "p11", "p22", "p23", "hold", "first", 6, "hold", "first", "hold", 6, "hold", "second", "p13", "p13", "p13", 1, "space", "0");
  assert.equal(pts(t.e.s), "0113 1021");
  assert.equal(t.e.winner(true), SECOND);
  t.e.answer(true);
  assert.deepEqual(t.results().map((r) => [r.blueScore, r.whiteScore, r.legend]), [[0x1103, 0x10201, 0]]);
  assert.equal(t.e.s.action, false);
  assert.equal(t.e.seconds, 10000);
  assert.equal(t.e.next(match(2)), true);
  assert.equal(t.e.s.screen, "show");
  assert.equal(t.e.seconds, 120);
});

test("the clock ends at 0:00, and a hold goes on after it", () => {
  const t = start();
  t.do("space", 119.5);
  assert.equal(t.e.seconds, 1);
  t.do("hold", "first", 3);
  assert.equal(t.e.seconds, 0);
  assert.equal(t.e.s.big, null);
  t.do(2.5);
  assert.deepEqual(t.e.holding, { on: true, who: FIRST, score: 2 });
  t.do("hold");
  assert.equal(t.e.s.big.what, "SOREMADE");
  t.do("first", 1);
  assert.equal(pts(t.e.s), "0010 0000");
  assert.equal(t.e.s.run, false);
});

test("a long silence gives the same as many short ones", () => {
  const run = (parts) => {
    const t = start();
    t.do("space", "hold", "second");
    for (let i = 0; i < parts; i++) t.e.pass(300 / parts);
    return [pts(t.e.s), t.e.s.run, Math.round(t.e.s.el)];
  };
  assert.deepEqual(run(1), ["0000 1000", false, 20]);
  assert.deepEqual(run(7), run(1));
  assert.deepEqual(run(3000), run(1));
});

test("holds: waza-ari twice, ippon to nobody yet, yuko in golden score", () => {
  let t = start();
  t.do("space", "p11", "hold", "first", 11);
  assert.equal(pts(t.e.s), "1000 0000");
  t = start();
  t.do("space", "hold", 25);
  assert.deepEqual(t.e.holding, { on: false, who: 0, score: 4 });
  assert.equal(pts(t.e.s), "0000 0000");
  t.e.press(SECOND, 3);
  assert.equal(pts(t.e.s), "0000 1000");
  t = start({ stopIppon: true });
  t.do("space", 121, "0");
  assert.equal(t.e.s.screen, "golden");
  t.e.golden(0);
  assert.equal(t.e.s.text.what, "Golden Score");
  t.do("space", "hold", "second", 6);
  assert.equal(pts(t.e.s), "0000 0010");
  assert.equal(t.e.s.run, false);
  assert.equal(t.e.s.big.what, "Golden Score");
  t.do("0");
  t.e.answer(true, 3);
  const [r] = t.results();
  assert.deepEqual([r.whiteScore, r.legend], [0x100, 0x103]);
  assert.ok(r.seconds >= 125 && r.seconds <= 126, String(r.seconds));
});

test("the rules of the year", () => {
  const holds = (rules, pins) => { const t = start({ rules }); t.do("space"); t.e.s.pins = pins; t.do("hold", "first", 7, "hold", "first"); return pts(t.e.s); };
  assert.equal(holds(2025, [0, 5, 10, 20]), "0010 0000");
  assert.equal(holds(2018, [0, 0, 10, 20]), "0000 0000");
  let t = start({ rules: 2018 });
  t.do("space", "p12");
  assert.equal(pts(t.e.s), "0000 0000");
  t = start({ rules: 2017 });
  t.do("space", "p11", "p11", "p22", "p22");
  assert.equal(pts(t.e.s), "1200 0002");
  t = start({ rules: 2000 });
  t.do("space", "p23", "p23", "p23");
  assert.equal(pts(t.e.s), "0000 0003");
  assert.equal(t.e.winner(true), FIRST);
  t.do("p23");
  assert.equal(pts(t.e.s), "1000 0004");
});

test("shido: three, both three, and taken back", () => {
  const t = start();
  t.do("space", "p13", "p13", "p13");
  assert.equal(pts(t.e.s), "0003 1000");
  assert.equal(t.e.s.big.what, "HANSOKUMAKE");
  t.do("-p13");
  assert.equal(pts(t.e.s), "0002 0000");
  t.do("p13", "p23", "p23", "p23");
  assert.equal(pts(t.e.s), "0003 0003");
  assert.equal(t.e.s.hikiwake, true);
  t.do("space", "0");
  t.e.answer(true);
  assert.deepEqual([t.results()[0].blueVote, t.results()[0].whiteVote], [1, 1]);
});

test("next is refused while the clock runs, and cancel changes nothing", () => {
  const t = start();
  t.do("space", 2, "0");
  assert.equal(t.e.s.screen, "");
  t.do("p10", "space", "0");
  assert.equal(t.e.s.screen, "ask");
  t.do("space", "p20");
  assert.equal(pts(t.e.s), "1000 0000");
  t.e.answer(false);
  assert.equal(t.results().length, 0);
  assert.equal(pts(t.e.s), "1000 0000");
  assert.equal(t.e.next(match(2)), false, "a match under way is not replaced");
});

test("hantei, hansoku-make and changed sides", () => {
  let t = start();
  t.do("space", 121);
  t.e.decide("hantei", SECOND);
  t.do("0");
  assert.equal(t.e.s.screen, "ask");
  t.e.answer(true);
  assert.deepEqual([t.results()[0].blueVote, t.results()[0].whiteVote], [0, 1]);
  t = start();
  t.do("space");
  t.e.decide("hansoku", FIRST);
  assert.equal(pts(t.e.s), "0000 1000");
  t = start();
  t.do("space", "p11", "space");
  t.e.s.switched = true;
  t.do("0");
  t.e.answer(true);
  assert.deepEqual([t.results()[0].blueScore, t.results()[0].whiteScore, t.e.s.switched], [0, 0x1000, false]);
});

test("rest: the clock runs down by itself, and starting early says so", () => {
  const t = start({}, { restTime: 90, minutes: (1 << 20) | 8 });
  assert.deepEqual([t.e.s.rest, t.e.s.run, t.e.s.big.what], [true, true, "REST TIME"]);
  t.do(60);
  assert.equal(t.e.seconds, 30);
  t.do("2");
  assert.equal(t.e.s.screen, "ask");
  t.e.answer(true);
  assert.deepEqual(t.out.filter(([w]) => w === "cancel").map(([, v]) => v.first), [true]);
  assert.deepEqual([t.e.s.rest, t.e.s.run, t.e.seconds], [false, false, 120]);
});

test("when a rest is over the clock has the time of the match (deviation D-56)", () => {
  const t = start({}, { restTime: 2, minutes: (1 << 20) | 8 });
  t.do(3);
  assert.deepEqual([t.e.s.rest, t.e.s.run, t.e.seconds], [false, false, t.e.s.cur.matchTime]);
  t.do("space", 5);
  assert.deepEqual([t.e.s.run, t.e.seconds], [true, t.e.s.cur.matchTime - 5]);
});

test("setting the clocks", () => {
  const t = start();
  t.e.setClocks(30, 12);
  assert.deepEqual([t.e.seconds, t.e.s.hold, t.e.s.hel], [30, true, 12]);
  t.do("space", 1);
  assert.equal(t.e.holding.score, 3);
  t.do("space");
  t.e.adjust(10);
  assert.ok(t.e.seconds >= 38);
  t.e.adjustHold(-30);
  assert.equal(t.e.s.hold, false);
});

test("undo takes back points, never time", () => {
  const t = start();
  t.do("space", "p11", 3, "p10");
  const el = t.e.s.el;
  t.e.undo();
  assert.equal(pts(t.e.s), "0100 0000");
  assert.deepEqual([t.e.s.run, t.e.s.el, t.e.s.big], [true, el, null]);
  t.do("hold", "first", 11); // two waza-ari by itself
  assert.equal(pts(t.e.s), "1000 0000");
  t.e.undo();
  assert.equal(pts(t.e.s), "0100 0000");
  assert.equal(t.e.s.past.length, 1);
});

test("the state survives being written down", () => {
  const t = start();
  t.do("space", 3, "p11", "hold", "first", 2);
  const back = new Engine(() => {}, JSON.parse(JSON.stringify(t.e.s)));
  back.pass(9);
  t.do(9);
  assert.deepEqual(back.s, t.e.s);
});

test("several golden scores: the last one's time as JudoTimer, or all of them (deviation D-22)", () => {
  const seconds = (all) => {
    const t = start({ stopIppon: true });
    t.do("space", 121, "0"); t.e.golden(60, all);
    t.do("space", 61, "0"); t.e.golden(0, all);
    t.do("space", 10, "p11", "space", "0"); t.e.answer(true, 0);
    return Math.round(t.results()[0].seconds);
  };
  assert.equal(seconds(false), 70);
  assert.equal(seconds(true), 190);
});

/* the judogi control */

test("the sign is at the one who is not approved, also with the sides switched (deviation D-89)", () => {
  const t = start({ judogi: true }, { flags: 0x800 });
  assert.deepEqual(signs(t.e.s), [false, true]);
  t.e.s.switched = true;
  assert.deepEqual(signs(t.e.s), [true, false]);
  assert.deepEqual(signs(start({}).e.s), [false, false]);
});

test("a sign is shown until both judogi are approved, when the control is required", () => {
  let t = start({ judogi: true });
  assert.equal(t.e.s.control, 0);
  assert.equal(t.e.s.big.what, "CONTROL");
  t.e.next(match(1, { flags: 0x800 }));
  assert.equal(t.e.s.control, 0x800);
  t.e.next(match(1, { flags: 0x4800 }));
  assert.equal(t.e.s.control, 0x4800);
  assert.equal(t.e.s.text.what, "judogi problem");
  t.do("space"); // JudoTimer does not stop anyone
  assert.equal(t.e.s.run, true);
  t = start({ judogi: true }, { flags: 0x2800 });
  assert.equal(t.e.s.control, null);
  assert.equal(start({}).e.s.control, null);
});

test("the clock waits for the judogi control (deviation D-87)", () => {
  const t = start();
  assert.deepEqual(t.e.unchecked, []);
  t.e.gate = true;
  assert.deepEqual(t.e.unchecked, [FIRST, SECOND]);
  t.do("space", "hold");
  assert.equal(t.e.s.run || t.e.s.hold, false);
  assert.equal(t.e.s.action, false, "it still listens");
  t.do("p11"); // a point first: JudoShiai's news about the match is not taken in, but the approval is
  t.e.next(match(1, { flags: 0x800 }));
  assert.deepEqual(t.e.unchecked, [SECOND]);
  t.e.next(match(2, { flags: 0x2800 }));
  assert.deepEqual(t.e.unchecked, [SECOND], "that was another match");
  t.e.next(match(1, { flags: 0x4800 }));
  assert.deepEqual(t.e.unchecked, [SECOND], "not approved is not approved");
  t.e.next(match(1, { flags: 0x2800 }));
  t.do("space", 2);
  assert.equal(t.e.s.run, true);
  assert.equal(pts(t.e.s), "0100 0000");
  // Once it has begun it never waits again.
  t.e.next(match(1));
  t.do("space");
  assert.equal(t.e.s.run, false);
  t.do("space");
  assert.equal(t.e.s.run, true);
  const again = new Engine(() => {}, JSON.parse(JSON.stringify(t.e.s)));
  again.gate = true;
  again.key("space");
  again.pass(1);
  again.key("space");
  assert.equal(again.s.run, true, "loaded again, or on another screen");
});

test("it can always be started anyway, and the next match waits again", () => {
  const t = start();
  t.e.gate = true;
  t.e.anyway();
  t.e.pass(1);
  assert.equal(t.e.s.run, true);
  t.do("p10", "space", "0");
  t.e.answer(true);
  t.e.next(match(2));
  t.e.show(false);
  assert.deepEqual(t.e.unchecked, [FIRST, SECOND]);
  t.e.gate = false; // no contact: nobody can be approved
  t.do("space");
  assert.equal(t.e.s.run, true);
});

test("no waiting without a match, without names, in golden score, and rest goes on", () => {
  for (const more of [{ number: 1000, blue1: "\t\t\t", white1: "\t\t\t" }, { white1: "\t\t\t" }, { category: 0 }]) {
    const t = start({}, more);
    t.e.gate = true;
    t.do("space");
    assert.deepEqual([t.e.unchecked, t.e.s.run], [[], true], JSON.stringify(more));
  }
  const t = start({}, { restTime: 30 });
  t.e.gate = true;
  t.e.anyway();
  assert.deepEqual([t.e.s.rest, t.e.s.run, t.e.unchecked], [true, true, []]);
  t.do(31);
  assert.equal(t.e.s.run, false);
  t.do("space");
  assert.equal(t.e.s.run, true);
  const g = start();
  g.e.gate = true;
  g.e.anyway();
  g.do(121, "0");
  g.e.golden(0);
  g.do("space");
  assert.equal(g.e.s.run, true);
});
