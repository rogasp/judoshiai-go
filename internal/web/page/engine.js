// SPDX-License-Identifier: GPL-3.0-or-later
// The rules of the clock. Follows judotimer/stopwatch.c, menus.c and comm.c in JudoShiai, see NOTICE.
// No screen, no network and no clock of its own in here: the page tells how much time has passed.

// The one named first has the white judogi. JudoShiai's own programs call that one "blue".
export const FIRST = 1, SECOND = 2;
export const I = 0, W = 1, Y = 2, S = 3, L = 4; // L: leg grabs in the 2017 rules
const YUKO = 2, WAZAARI = 3, IPPON = 4; // what a hold is worth, as JudoShiai counts it
const REST_FIRST = 8, JUDOGI = [0x800, 0x2000], JUDOGI_NOK = [0x1000, 0x4000], JUDOGI_ALL = 0x7800, REPECHAGE = 0x8000, ROUND_GS = 0x20000;
const OPEN = 10000; // seconds: the clock shows -:-- and does not start
const STEP = 0.1, WAITING = 8, HISTORY = 30;

export const defaults = { rules: 2025, confirm: true, stopIppon: false, quiet: false, names: true, judogi: false, clocks: false };
export const noMatch = { tatami: 0, category: 0, number: 0, minutes: 0, cat1: "", blue1: "", white1: "", cat2: "", blue2: "", white2: "", flags: 0, round: 0 };
export const person = (text = "") => {
  const [last = "", first = "", country = "", club = ""] = text.split("\t");
  return { last, first, country, club };
};

const fresh = () => ({
  opt: { ...defaults }, cur: { ...noMatch },
  pts: [[0, 0, 0, 0, 0], [0, 0, 0, 0, 0]], vote: 0, hansoku: 0, hikiwake: false, // vote: who won it; hansoku: who got it
  total: OPEN, el: 0, run: false, pins: [0, 5, 10, 20], // koka, yuko, waza-ari, ippon
  hold: false, hel: 0, who: 0, score: 0, wait: [], // holds that ended without anyone being given the points
  gs: false, gsTime: 0, gsOf: "", played: 0, lastShido: 0,
  control: null, // the judogi bits when the control is required and someone is not approved: a sign is shown
  free: "", // the match that has begun, or may begin without the control
  rest: false, restFlags: 0, auto: true, action: false, switched: false,
  text: null, big: null, bigShown: false, // texts: [what, who or name]
  screen: "", key: "", // screen: "", ask, golden, show. key: what waits for the answer
  past: [],
});

// Whether the first and the second row before the match have the sign for a judogi that is not approved. The sign
// follows the athlete when the sides are switched.
// deviation D-89
export function signs(s) {
  const missing = s.control === null ? [false, false] : JUDOGI.map((ok) => !(s.control & ok));
  return s.switched ? missing.reverse() : missing;
}

export class Engine {
  // emit(what, value): "result", "cancel" (the rest was cut short), "beep"
  constructor(emit = () => {}, state = {}) {
    this.emit = emit;
    this.s = { ...fresh(), ...structuredClone(state) };
    this.lastKey = "";
    this.since = 1; // seconds since that key
    this.gate = false; // the clock waits for the judogi control (deviation D-87). The page says so, not the state.
  }

  /* time */

  // Time has passed. After a pause, everything that should have happened happens, in order.
  pass(seconds) {
    this.since += seconds;
    for (let left = seconds; left > 1e-9;) {
      const s = this.s;
      if (!s.run) { this.#bigFor(left); return; }
      const d = s.hold || s.total ? Math.min(STEP, left) : left;
      left -= d;
      this.#bigFor(d);
      this.#step(d);
    }
  }

  #bigFor(d) {
    const b = this.s.big;
    if (b && (b.left -= d) <= 0) this.s.big = null;
  }

  #step(d) {
    const s = this.s;
    let over = false;
    s.el += d;
    if (s.hold) s.hel += d;
    if (s.total && s.el >= s.total) {
      s.el = s.total;
      if (!s.hold) {
        s.run = false;
        if (s.rest) {
          s.rest = false;
          s.el = 0;
          s.hel = 0;
          this.#timeOf(s.cur); // deviation D-56
        } else over = true;
      }
    }
    if (s.run && s.hold) {
      const [, yuko, wazaari, ippon] = s.pins, near = 1e-6, old = s.opt.rules === 2017 || s.opt.rules === 2018;
      const end = (known) => {
        s.run = s.hold = false;
        this.#remember();
        this.#give();
        if (known) this.#approve(0);
        this.#forgetIfSame();
      };
      s.score = 0;
      if (s.hel + near >= yuko && !old) {
        s.score = YUKO;
        if (s.opt.rules === 2025 && s.gs && s.opt.stopIppon) return end(true);
      }
      if (s.hel + near >= wazaari) {
        s.score = WAZAARI;
        if (s.opt.rules !== 2017 && s.who && s.pts[s.who - 1][W]) return end(true);
      }
      if (s.hel + near >= ippon) {
        s.score = IPPON;
        return end(s.who !== 0);
      }
    }
    if (over) this.#beep("SOREMADE");
  }

  // What the clock says, in seconds. The last second is the first one: 0:00 is the end.
  get seconds() {
    const { el, total } = this.s;
    if (el === 0) return Math.trunc(total);
    if (!total) return Math.trunc(el + 1e-6);
    return Math.max(Math.trunc(total - el + 0.9 + 1e-6), total > el + 1e-6 ? 1 : 0);
  }

  // The hold on the board: running, or ended and waiting for someone to be given the points.
  get holding() {
    const s = this.s, w = s.wait.at(-1);
    if (s.hold) return { on: true, who: s.who, score: s.score };
    return w ? { on: false, who: w.who, score: w.score } : { on: false, who: 0, score: 0 };
  }

  #beep(what) {
    const s = this.s;
    if (s.bigShown) return;
    this.#show(what, "", 4);
    s.bigShown = true;
    this.emit("beep", what);
  }

  #show(what, name, seconds) {
    if (!this.s.opt.quiet) this.s.big = { what, name, left: seconds };
  }

  #say(what = "", who = 0) {
    this.s.text = what ? { what, who } : this.s.gs ? { what: "Golden Score", who: 0 } : null;
  }

  /* points */

  winner(final = false) {
    const { pts: [a, b], vote, hansoku, opt: { rules }, gs, lastShido } = this.s;
    for (const i of [I, W, Y]) if (a[i] !== b[i]) return a[i] > b[i] ? FIRST : SECOND;
    if (vote) return vote;
    if (hansoku) return 3 - hansoku;
    if (rules === 2017 && !final) {
      if (gs && lastShido === FIRST && a[S] > b[S]) return SECOND;
      if (gs && lastShido === SECOND && b[S] > a[S]) return FIRST;
      return 0;
    }
    if (rules === 2018 || rules === 2025) {
      if (a[S] >= 3 && b[S] >= 3) return 0;
      return a[S] >= 3 ? SECOND : b[S] >= 3 ? FIRST : 0;
    }
    return a[S] === b[S] ? 0 : a[S] > b[S] ? SECOND : FIRST;
  }

  get shidos() { return this.s.opt.rules === 2000 ? 4 : 3; }

  #count(who, what, minus) {
    const p = this.s.pts[who - 1];
    if (minus) {
      this.s.bigShown = false;
      if (p[what] > 0) p[what]--;
    } else if (p[what] < 99) p[what]++;
  }

  #stopAll() {
    if (this.s.hold) this.#hold();
    if (this.s.run) this.#clock();
  }

  #check() {
    const s = this.s, [a, b] = s.pts, max = this.shidos, rules = s.opt.rules;
    for (const [p, other] of [[a, b], [b, a]]) {
      p[I] = Math.min(p[I], 1);
      if (rules !== 2017 && p[W] >= 2) {
        p[I] = 1;
        p[W] = 0;
      }
      if (rules === 2017 && p[L] >= 2) other[I] = 1;
    }
    const out = a[S] >= max || b[S] >= max;
    if (a[I] || b[I]) {
      if (s.opt.stopIppon) this.#stopAll();
      s.vote = s.hansoku = 0;
      s.hikiwake = false;
      s.text = null;
      this.#beep(out ? "HANSOKUMAKE" : "IPPON");
    } else if (s.gs && this.winner()) this.#beep("Golden Score");
    else if (a[S] >= max && b[S] >= max) {
      s.vote = s.hansoku = 0;
      s.hikiwake = true;
      s.text = { what: "Hikiwake", who: 0 };
      this.#beep("HANSOKUMAKE");
    } else if (out && s.opt.stopIppon) {
      this.#stopAll();
      this.#beep("HANSOKUMAKE");
    }
  }

  // Hantei, hansoku-make and hikiwake from the menu. who: who won the vote, or who got hansoku-make.
  decide(what, who = 0) {
    const s = this.s;
    this.#remember(what, who);
    s.vote = what === "hantei" ? who : 0;
    s.hansoku = what === "hansoku" ? who : 0;
    s.hikiwake = what === "hikiwake";
    s.text = { hantei: { what: "won the voting", who }, hansoku: { what: "Hansoku-make to", who }, hikiwake: { what: "Hikiwake", who: 0 } }[what] ?? null;
    if (what === "clear") s.bigShown = false;
    if (what === "hansoku") s.pts[2 - who][I] = 1;
    this.#check();
    this.#forgetIfSame();
  }

  #shido(who, minus) {
    const s = this.s, own = s.pts[who - 1], other = s.pts[2 - who];
    if (minus) {
      if (own[S] >= this.shidos) other[I] = 0;
      this.#count(who, S, true);
      s.lastShido = 0;
      return;
    }
    own[S] = Math.min(own[S] + 1, this.shidos);
    if (own[S] >= this.shidos) {
      if (other[S] >= this.shidos) own[I] = other[I] = 0;
      else other[I] = 1;
    }
    s.lastShido = who;
  }

  #legGrab(who, minus) {
    const own = this.s.pts[who - 1], other = this.s.pts[2 - who];
    if (minus && own[L] >= 2) other[I] = 0;
    this.#count(who, L, minus);
    if (own[L] >= 2) {
      own[L] = 2;
      other[I] = 1;
    }
    this.#count(who, S, minus);
    own[S] = Math.min(own[S], this.shidos);
    if (own[S] >= this.shidos) other[I] = 1;
  }

  /* the judogi control */

  // Who is not approved in the match that is about to begin, when the clock waits for it: [FIRST], [SECOND], both or
  // none. Never without a match with two names, and never again once the match has begun.
  // deviation D-87
  get unchecked() {
    const { cur, free, gs } = this.s;
    if (!this.gate || gs || cur.category < 10000 || cur.number >= 1000 || free === this.#match() || !person(cur.blue1).last.trim() || !person(cur.white1).last.trim()) return [];
    return [FIRST, SECOND].filter((w) => !(cur.flags & JUDOGI[w - 1]));
  }

  // Start anyway.
  anyway() {
    this.s.free = this.#match();
    if (!this.s.run) this.key("space");
  }

  /* clock and hold */

  #clock() {
    const s = this.s;
    if (s.run) {
      s.run = false;
      if (!s.hold) s.hel = s.score = 0;
    } else if (s.total <= 9000) {
      s.run = true;
      s.free = this.#match();
      if (s.hold) this.#say();
    }
  }

  #hold() {
    const s = this.s;
    if (s.hold) {
      s.hold = false;
      s.hel = 0;
      this.#say();
      if (s.total && s.el >= s.total) this.#beep("SOREMADE");
    } else {
      s.run = s.hold = true;
      s.hel = 0;
      s.free = this.#match();
    }
  }

  #give() {
    const s = this.s;
    if (s.score) {
      if (s.wait.length >= WAITING - 1) s.wait.pop();
      s.wait.push({ who: s.who, score: s.score });
    }
    s.score = s.who = 0;
  }

  #approve(who) {
    const s = this.s, w = s.wait.pop();
    if (!w || s.opt.clocks) return;
    who ||= w.who;
    const what = { [IPPON]: I, [WAZAARI]: W, [YUKO]: Y }[w.score];
    if (who && what !== undefined) this.#count(who, what, false);
    this.#check();
  }

  // Who holds, or who gets the points of the hold that ended.
  #holder(who) {
    if (!this.s.hold) return this.#approve(who);
    this.s.who = who;
    this.#say("Points going to", who);
  }

  // Only while the clock stands still.
  adjust(seconds) { // more time left
    const s = this.s;
    if (s.run) return;
    const to = s.total ? s.el - seconds : s.el + seconds;
    if (to < 0 && !s.total) return;
    s.el = Math.max(0, s.total ? Math.min(to, s.total) : to);
  }

  adjustHold(seconds) {
    const s = this.s;
    if (s.run) return;
    s.hel = Math.min(Math.max(s.hel + seconds, 0), s.pins[3]);
    s.hold = s.hel > 0;
  }

  setClocks(clock, hold) {
    const s = this.s;
    if (s.run) return;
    if (clock !== null) s.el = s.total >= clock ? s.total - clock : clock;
    if (hold) {
      s.hel = hold;
      s.hold = true;
    }
  }

  /* keys: 0-6 9 space hold first second, and p + who + what for points */

  key(key, minus = false) {
    if (this.since < 0.1 && this.lastKey === key) return;
    this.lastKey = key;
    this.since = 0;
    const s = this.s;
    if (s.screen === "ask" || s.screen === "golden") return;
    // Before anything is changed: next() listens until something has been pressed.
    if ((key === "space" && !s.run || key === "hold" && !s.hold) && this.unchecked.length) return;
    s.action = true;
    if (/^[0-69]$/.test(key)) {
      s.auto = key === "0";
      this.reset(key === "0" ? "7" : key);
    } else if (key === "space") this.#clock();
    else if (key === "hold") {
      this.#hold();
      if (!s.hold) this.#give();
    } else if (key === "first" || key === "second") {
      const who = key === "first" ? FIRST : SECOND;
      if (!s.hold && s.wait.length) this.#remember(s.wait.at(-1).score, who);
      this.#holder(who);
      this.#forgetIfSame();
      return this.#check();
    } else if (key[0] === "p") {
      const who = +key[1], what = +key[2], p = s.pts[who - 1];
      this.#remember({ [I]: IPPON, [W]: WAZAARI, [Y]: YUKO, [S]: 5 }[what], who, minus);
      if (what === I) {
        if (minus || !p[I]) this.#count(who, I, minus);
      } else if (what === W) this.#count(who, W, minus);
      else if (what === S) this.#shido(who, minus);
      else if (s.opt.rules === 2017) this.#legGrab(who, minus);
      else if (s.opt.rules !== 2018) this.#count(who, Y, minus);
      this.#check();
      return this.#forgetIfSame();
    }
    this.#check();
  }

  // A press on a digit of the board. While a hold waits for someone, any digit gives the points to that side.
  press(who, what, minus = false) {
    if (!this.s.hold && this.s.wait.length) this.key(who === FIRST ? "first" : "second");
    else this.key(`p${who}${what}`, minus);
  }

  /* next match */

  reset(key, msg = null, asked = false) {
    const s = this.s, [a, b] = s.pts;
    if (s.run && !s.rest || s.hold || s.screen === "ask" || s.screen === "golden") return;
    if (key !== "0") s.gs = false;
    const newer = s.opt.rules !== 2000;
    const even = a[I] === b[I] && a[W] === b[W] && a[Y] === b[Y] && (newer || a[S] === b[S]);
    if (key === "9" || even && !s.hikiwake && !s.vote && s.total > 0 && s.el >= s.total && key !== "0") {
      s.screen = "golden";
      s.key = key;
      return;
    }
    if (key !== "0" && !asked && (s.opt.confirm || s.run && s.rest || !a[I] && !b[I] && s.el > 0.01 && s.el < s.total - 0.01)) {
      s.screen = "ask";
      s.key = key;
      return;
    }
    this.#restart(key, msg, 0);
  }

  // deviation D-21
  // The answer to "Start New Match?". legend: the technique chosen.
  answer(ok, legend = 0) {
    const s = this.s, key = s.key;
    if (s.screen !== "ask") return;
    s.screen = s.key = "";
    if (ok && !(s.run && !s.rest) && !s.hold) this.#restart(key, null, legend);
  }

  // The answer to "Start Golden Score?": seconds, 0 without limit, "auto", or null for cancel.
  // all: count every golden score, not only the last one (deviation D-22).
  golden(time, all = false) {
    const s = this.s, key = s.key;
    if (s.screen !== "golden") return;
    s.screen = s.key = "";
    s.gsOf = "";
    if (time === null && key === "9") return;
    if (time !== null) {
      s.gs = true;
      s.lastShido = 0;
      s.gsOf = this.#match();
      s.auto = time === "auto";
      s.gsTime = time === "auto" ? OPEN : time;
      s.played = all ? s.played + s.el : s.el;
    }
    this.#restart("9", null, 0);
  }

  #timeOf(msg) {
    const s = this.s;
    if (msg.flags & REPECHAGE && msg.repTime) {
      s.total = msg.repTime;
      s.gs = true;
    } else s.total = s.gs ? msg.gsTime : msg.matchTime;
  }

  #match() { return `${this.s.cur.category}:${this.s.cur.number}`; }

  #restart(key, msg, legend) {
    const s = this.s, user = key !== "0";
    if (user && s.rest) this.emit("cancel", { category: s.cur.category, number: s.cur.number, first: !!(s.restFlags & REST_FIRST) });
    s.rest = false;
    if (user && !s.gs) {
      this.#result(legend);
      s.played = 0;
      s.gsOf = "";
      s.switched = false;
    }
    if (!s.gs) s.pts = [[0, 0, 0, 0, 0], [0, 0, 0, 0, 0]];
    s.vote = s.hansoku = 0;
    if (user) s.hikiwake = false;
    s.who = s.score = s.el = s.hel = 0;
    s.bigShown = s.run = s.hold = false;
    s.wait = [];
    s.past = [];
    const { rules } = s.opt, old = rules === 2017 || rules === 2018;
    if (!s.gs) s.pins = old ? [0, 0, 10, 20] : rules === 2025 ? [0, 5, 10, 20] : [0, 10, 15, 20]; // golden score keeps the pin times of U11
    if (msg) {
      this.#timeOf(msg);
      s.pins = [0, msg.yuko, msg.wazaari, msg.ippon];
      const missing = JUDOGI.findIndex((ok) => !(msg.flags & ok));
      s.control = s.opt.judogi && missing >= 0 ? msg.flags & JUDOGI_ALL : null;
      if (s.opt.judogi && missing >= 0) this.#show("CONTROL", missing ? msg.white1 : msg.blue1, 2);
      else if (msg.restTime) {
        s.rest = s.run = true;
        s.restFlags = msg.minutes;
        s.total = msg.restTime;
        this.#show("REST TIME", msg.minutes & REST_FIRST ? msg.blue1 : msg.white1, msg.restTime);
        return;
      }
    } else if (key === "1") {
      s.total = s.gs ? s.gsTime : 120;
      s.pins = [0, old ? 0 : 5, 10, 15];
    } else if (key === "7") s.total = OPEN;
    else if (key === "9") { if (s.gs) s.total = s.gsTime; } else if (user) s.total = s.gs ? s.gsTime : key === "6" ? 150 : key * 60;
    s.action = false;
    if (user) {
      this.#say();
      s.big = null;
    }
  }

  #result(legend) {
    const s = this.s, { cur } = s;
    if (cur.category < 10000 || cur.number >= 1000) return;
    const order = s.switched ? [1, 0] : [0, 1], who = (w) => (s.switched && w ? 3 - w : w);
    const [a, b] = order.map((i) => (s.pts[i][I] << 16) | (s.pts[i][W] << 12) | (s.pts[i][Y] << 8) | s.pts[i][S]);
    if (a === b && !s.vote && !s.hikiwake && !s.hansoku) return;
    const vote = who(s.vote), hansoku = who(s.hansoku);
    this.emit("result", { category: cur.category, number: cur.number, seconds: Math.trunc(s.el + s.played), blueScore: a, whiteScore: b,
      blueVote: +(s.hikiwake || vote === FIRST), whiteVote: +(s.hikiwake || vote === SECOND), blueHansoku: +(hansoku === FIRST), whiteHansoku: +(hansoku === SECOND),
      legend: legend | (s.gsOf === this.#match() ? 0x100 : 0) });
  }

  // JudoShiai says which match this mat should have. It does so every few seconds; nothing happens
  // from the first press until the match is over.
  next(msg) {
    const s = this.s;
    if (s.action) { // the judogi may be approved after the first press
      const same = s.cur.category === msg.category && s.cur.number === msg.number;
      if (same) s.cur = { ...s.cur, flags: s.cur.flags & ~JUDOGI_ALL | msg.flags & JUDOGI_ALL };
      return false;
    }
    const other = s.cur.category !== msg.category || s.cur.number !== msg.number;
    const nok = JUDOGI_NOK.findIndex((no) => msg.flags & no);
    s.text = nok >= 0 ? { what: "judogi problem", who: nok + 1 } : null;
    if (msg.minutes && s.auto) this.reset(msg.round & ROUND_GS && other ? "9" : "0", msg);
    if (s.gs) this.#say();
    s.cur = msg;
    if (other && s.opt.names && !s.screen) s.screen = "show";
    return other;
  }

  show(on = true) {
    if (on ? !this.s.screen : this.s.screen === "show") this.s.screen = on ? "show" : "";
  }

  /* what was pressed last can be taken back: points only, never the clock */

  #points() {
    const { pts, wait, vote, hansoku, hikiwake, text, lastShido } = this.s;
    return JSON.stringify({ pts, wait, vote, hansoku, hikiwake, text, lastShido });
  }

  #remember(what = "hold", who = 0, minus = false) {
    this.s.past.push({ what, who, minus, was: this.#points() });
    if (this.s.past.length > HISTORY) this.s.past.shift();
  }

  #forgetIfSame() {
    if (this.s.past.at(-1)?.was === this.#points()) this.s.past.pop();
  }

  undo() {
    const p = this.s.past.pop();
    if (!p) return;
    Object.assign(this.s, JSON.parse(p.was), { big: null, bigShown: false });
  }
}
