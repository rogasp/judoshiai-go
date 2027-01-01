// SPDX-License-Identifier: GPL-3.0-or-later
// What a clock looks like. The places and colours follow judotimer/main.c in JudoShiai, see NOTICE.
const query = new URL(import.meta.url).search;
const { make, _, own, lang } = await import("./common.js" + query);
const { person, FIRST, SECOND } = await import("./engine.js" + query);

export const white = "#fff";
const YUKO = 2, IPPON = 4, LETTER = ["-", "", "Y", "W", "I"], WORD = ["", "", "Yuko", "Waza-ari", "Ippon", "Shido"];
const LETTERS = ["I", "W", "Y", "S"];

/* words */
export const who = (w) => (w === FIRST ? _("white") : _("blue"));
export const points = (n) => WORD[n] ?? "";
export function say(t) {
  if (!t) return "";
  const first = t.who === FIRST;
  switch (t.what) {
    case "Points going to": return own(first ? "Points going to white" : "Points going to blue");
    case "won the voting": return own(first ? "White won the voting" : "Blue won the voting");
    case "Hansoku-make to": return own(first ? "Hansoku-make to white" : "Hansoku-make to blue");
    case "judogi problem": return own(first ? "White has a judogi problem." : "Blue has a judogi problem.");
  }
  return own(t.what);
}
export const sayBig = (b, format) => (b ? own(b.what) + (b.name ? `: ${called(person(b.name), format)}` : "") : "");

// The eleven ways JudoTimer can write a name.
export const FORMATS = ["Name Surname, Country/Club", "Surname, Name, Country/Club", "Country/Club  Surname, Name", "Country  Surname, Name", "Club  Surname, Name",
  "Country Surname", "Club Surname", "Surname, Name", "Surname", "Country", "Club"];
export function called({ last, first, country, club }, format = 0) {
  const from = country && club ? `${country}/${club}` : country || club;
  if (!last && !first) return "";
  return [`${first} ${last}, ${from}`, `${last}, ${first}, ${from}`, `${from}  ${last}, ${first}`, `${country}  ${last}, ${first}`, `${club}  ${last}, ${first}`,
    `${country}  ${last}`, `${club}  ${last}`, `${last}, ${first}`, last, country, club][format];
}
export function round(r) {
  if (!r) return "";
  const n = r & 0xff, half = { 0x1000: " 1", 0x2000: " 2" }[r & 0xf000] ?? "";
  return { 0: `${_("Round")} ${n}`, 1: _("Round Robin"), 2: _("Repechage"), 3: _("Semifinal") + half, 4: _("Bronze") + half, 5: _("Silver medal match"), 6: _("Final") }[(r >> 8) & 15] ?? "";
}

// Only what has changed is written: a finger must never lose the button it is on.
const put = (e, text) => { if (e && e.textContent !== String(text)) e.textContent = text; };
const css = (e, k, v) => { if (e && e.dataset[`s${k}`] !== v) { e.dataset[`s${k}`] = v; e.style[k] = v; } };
const act = (e, a) => { if (a) e.dataset.a = a; return e; };
// deviation D-28
const flagOf = (p, flags) => (flags?.[p.country] ? make("img", { className: "f", src: `flag/${flags[p.country]}.svg`, alt: p.country }) : "");

/* as JudoTimer: [left, top, width, height] in parts of the board */
const k = 0.125, top = 0.128, bh = (1 - 0.128) / 3, sh = 0.032;
const POS = { 1: { f: [0, 0, 0.12, sh], n: [0.5, 0, 0.12, sh], a: [0.12, 0, 0.38, sh], b: [0.12, sh, 0.38, sh], a2: [0.62, 0, 0.38, sh], b2: [0.62, sh, 0.38, sh],
  cat: [0, sh, 0.12, sh], cat2: [0.5, sh, 0.12, sh], txt: [0, 2 * sh, 1, sh],
  c0: [0.5, top + bh, k, bh], c1: [0.625, top + bh, k, bh], c2: [0.75, top + bh, k, bh], c3: [0.875, top + bh, k, bh],
  o0: [0.5, top + 2 * bh, k, bh], o1: [0.625, top + 2 * bh, k, bh], pt: [0.8125, top + 2 * bh, 0.1875, bh], w0: [0.75, top + 2 * bh, 0.0625, bh / 2], w1: [0.75, top + 2.5 * bh, 0.0625, bh / 2] } };
const four = (f) => Object.assign({}, ...[0, 1, 2, 3].map(f));
Object.assign(POS[1], four((i) => ({ [`l${i}`]: [i * k, top, k, bh], [`p1${i}`]: [i * k, top + bh, k, bh], [`p2${i}`]: [i * k, top + 2 * bh, k, bh] })));
const like1 = (e) => ({ ...POS[1], f: null, ...e });
POS[2] = like1({ cat: [0, 0, 0.5, top], txt: [0, top, 1, sh], a: [0, top + 0.3 * bh, 0.5, 0.2 * bh], b: [0, top + 2.5 * bh, 0.5, 0.2 * bh],
  ...four((i) => ({ [`l${i}`]: [i * k, top + 1.4 * bh, k, 0.2 * bh], [`p1${i}`]: [i * k, top + 0.5 * bh, k, 0.9 * bh], [`p2${i}`]: [i * k, top + 1.6 * bh, k, 0.9 * bh] })) });
for (const [code, x1, x2] of [[3, 0.5, 0], [4, 0, 0.5]]) {
  const y = 0.71;
  POS[code] = like1({ cat: [0, 0, 0.5, top], txt: [0, 0.566, 1, sh], a: [x1, top + 0.3 * bh, 0.5, 0.2 * bh], b: [x2, top + 0.3 * bh, 0.5, 0.2 * bh],
    c0: [0, y, k, bh], c1: [k, y, k, bh], c2: [0.25, y, k, bh], c3: [0.375, y, k, bh], w0: [0.5, y, 0.0625, bh / 2], w1: [0.5, y + bh / 2, 0.0625, bh / 2],
    o0: [0.5625, y, k, bh], o1: [0.6875, y, k, bh], pt: [0.8125, y, 0.1875, bh],
    ...four((i) => ({ [`l${i}`]: null, [`p1${i}`]: [x1 + i * k, top + 0.5 * bh, k, bh], [`p2${i}`]: [x2 + i * k, top + 0.5 * bh, k, bh] })) });
}
{
  const h = 0.436;
  POS[5] = { txt: [0, 0.064, 1, sh], c0: [0, top, 0.25, h], c1: [0.25, top, 0.25, h], c2: [0.5, top, 0.25, h], c3: [0.75, top, 0.25, h], o0: [0, top + h, 0.25, h], o1: [0.25, top + h, 0.25, h],
    w0: [0.5, top + h, k, h / 2], w1: [0.5, top + h * 1.5, k, h / 2], pt: [0.625, top + h, 0.375, h] };
}
// What the menu calls "Display layout 5", and what JudoTimer starts with.
POS[6] = like1({ cat: [0.55, 4 * sh, 0.325, 6 * sh], rnd: [0.55, 10 * sh, 0.325, 2 * sh], txt: [0, 3 * sh, 1, sh], a: [0.01, top + 0.1 * bh, 0.49, 0.3 * bh], b: [0.01, top + 2.5 * bh, 0.49, 0.3 * bh],
  ...four((i) => ({ [`l${i}`]: [i * k, top + 1.3 * bh, k, 0.3 * bh], [`p1${i}`]: [i * k, top + 0.4 * bh, k, 0.9 * bh], [`p2${i}`]: [i * k, top + 1.6 * bh, k, 0.9 * bh] })) });
export const CLOCKS_ONLY = 5;

const LEFT = ["f", "n", "a", "b", "a2", "b2", "cat", "cat2", "rnd"];
const DOES = { n: "next", a2: "next", b2: "next", cat2: "next", cat: "menu", txt: "big", c0: "clock", c1: "clock", c2: "clock", c3: "clock", o0: "hold", o1: "hold", w0: "first", w1: "second", l0: "big", l1: "big", l2: "big", l3: "big" };
const size = (id) => (id[0] === "l" ? 0.6 : id === "p13" || id === "p23" ? 0.6 : id === "w0" || id === "w1" ? 0.5 : 0.8);

// deviation D-20
export function original(into, v, { layout, format, red, font }) {
  // JudoTimer writes by the height alone. On a screen that stands up, the digits would run into each other.
  const h = Math.min(into.clientHeight, into.clientWidth / 1.05), e = {}, place = POS[layout] ?? POS[6], { cur, opt, switched } = v.s, colour = red ? "#f00" : "#00f";
  const board = make("div", { className: "old", dir: "ltr" });
  board.style.fontFamily = `${JSON.stringify(font)},Arial,"Liberation Sans",sans-serif`;
  for (const [id, at] of Object.entries(place)) {
    if (!at) continue;
    const c = (e[id] = act(make("div", { className: LEFT.includes(id) ? "s" : "" }), /^p[12]/.test(id) ? id : DOES[id]));
    c.own = at[3] * h * size(id);
    Object.assign(c.style, { left: `${at[0] * 100}%`, top: `${at[1] * 100}%`, width: `calc(${at[2] * 100}% + 1px)`, height: `calc(${at[3] * 100}% + 1px)`, fontSize: `${c.own}px` });
    if (/^p[12]/.test(id)) Object.assign(c.style, { background: id[1] === "1" ? white : colour, color: id[2] === "3" ? (id[1] === "1" ? "#dd6c00" : "#ddd89a") : id[1] === "1" ? "#000" : white });
    board.append(c);
  }
  const pair = [person(cur.blue1), person(cur.white1)], next = [person(cur.blue2), person(cur.white2)];
  if (switched) pair.reverse();
  const name = (id, p, short) => {
    if (!e[id]) return;
    const text = called(short && p.first ? { ...p, first: `${[...p.first][0]}.` } : p, format);
    e[id].replaceChildren(flagOf(p, v.flags), make("span", { textContent: text }));
  };
  name("a", pair[0], layout === 6);
  name("b", pair[1], layout === 6);
  name("a2", next[0]);
  name("b2", next[1]);
  put(e.f, own("Match:"));
  put(e.n, own("Next:"));
  put(e.cat, cur.cat1);
  put(e.cat2, cur.cat2);
  put(e.rnd, round(cur.round));
  LETTERS.forEach((t, i) => put(e[`l${i}`], i === 2 && (opt.rules === 2017 || opt.rules === 2018) ? "" : t));
  put(e.c1, ":");
  put(e.w0, "?");
  put(e.w1, "?");
  const big = act(make("div", { className: "big", hidden: true }), "big");
  board.append(big);
  into.replaceChildren(board);
  return (v) => {
    const { s, seconds: t, holding: hold } = v, dash = t >= 3600, dark = Math.floor(performance.now() / 500) % 2 === 1;
    put(e.c0, dash ? "-" : Math.floor(t / 60));
    put(e.c2, dash ? "-" : Math.floor((t % 60) / 10));
    put(e.c3, dash ? "-" : t % 10);
    for (const id of ["c0", "c1", "c2", "c3"]) css(e[id], "color", s.rest ? "#f00" : s.run ? white : "#ff0");
    const o = Math.floor(s.hel + 1e-6), waiting = !s.hold && hold.score > 0;
    put(e.o0, Math.floor(o / 10));
    put(e.o1, o % 10);
    for (const id of ["o0", "o1"]) css(e[id], "color", s.hold ? "#0f0" : "#404040");
    for (const w of [FIRST, SECOND]) {
      css(e[`w${w - 1}`], "background", !s.hold ? "#000" : w === FIRST ? white : colour);
      css(e[`w${w - 1}`], "color", !s.hold ? "#404040" : w === FIRST ? "#000" : white);
      for (const i of [0, 1, 2, 3]) {
        const c = e[`p${w}${i}`], blinks = hold.score >= YUKO && !dark && IPPON - hold.score === i && (hold.who === w || !hold.who);
        put(c, s.pts[w - 1][i]);
        if (c) css(c, "fontSize", `${blinks ? c.own * 0.62 : c.own}px`);
      }
    }
    put(e.pt, LETTER[hold.score] || "-");
    const lit = waiting && !dark;
    css(e.pt, "color", s.hold ? "#0f0" : !lit ? "#404040" : hold.who === FIRST ? "#000" : white);
    css(e.pt, "background", !lit || !hold.who ? "#000" : hold.who === FIRST ? white : colour);
    put(e.txt, say(s.text));
    const words = sayBig(s.big, format);
    big.hidden = !words;
    put(big, words);
    css(big, "fontSize", `${h * (words.length < 12 ? 0.1 : 0.05)}px`);
  };
}

const clock = (t) => (t >= 3600 ? "-:--" : `${Math.floor(t / 60)}:${String(t % 60).padStart(2, "0")}`);
const own2 = (red) => (red ? "#c81e28" : "#1a5fd6");
const people = (s) => {
  const p = [person(s.cur.blue1), person(s.cur.white1)];
  return s.switched ? p.reverse() : p;
};
const nextText = ({ blue2, white2 }) => (blue2 || white2 ? `${_("Next:")} ${person(blue2).last} ${_("against")} ${person(white2).last}` : "");
const DOWN = ["Ippon", "Waza-ari", "Yuko", "Shido"];

// deviation D-26
/* the new board, an extra function */
export function modern(into, v, { red, format }) {
  const { cur } = v.s, e = {}, board = make("div", { className: "new" }), pair = people(v.s);
  board.style.setProperty("--u", `${into.clientHeight / 100}px`);
  board.style.setProperty("--w", `${into.clientWidth / 100}px`);
  board.style.setProperty("--c2", own2(red));
  const side = (w) => {
    const p = pair[w - 1], all = make("div", { className: "pts" });
    e[w] = [0, 1, 2].map((i) => {
      const n = make("b"), box = act(make("div", {}, make("span", { textContent: DOWN[i] }), n), `p${w}${i}`);
      all.append(box);
      return [box, n];
    });
    e[`s${w}`] = act(make("div", { className: "sh", ariaLabel: "Shido" }, ...Array.from({ length: v.shidos }, () => make("i"))), `p${w}3`);
    all.append(e[`s${w}`]);
    return make("div", { className: `side ${w === FIRST ? "a" : "z"}` }, make("div", { className: "nm", textContent: `${p.last} ${p.first}` }),
      make("div", { className: "cl" }, flagOf(p, v.flags), make("span", { textContent: p.club || p.country })), all);
  };
  e.t = make("b");
  e.x = make("span");
  e.bar = make("i");
  e.n = make("span", { className: "n" });
  const marks = v.s.pins.slice(1, 3).filter(Boolean).map((p) => { const m = make("em"); m.style.insetInlineStart = `${(p / v.s.pins[3]) * 100}%`; return m; });
  e.w1 = act(make("button", { className: "wh", textContent: _("white") }), "first");
  e.w2 = act(make("button", { className: "bl", textContent: _("blue") }), "second");
  e.hold = make("div", { className: "hold" }, make("span", { textContent: _("Hold") }), act(e.n, "hold"), act(make("div", { className: "bar" }, e.bar, ...marks), "hold"), e.w1, e.w2);
  board.append(make("div", { className: "hd" }, act(make("b", { textContent: cur.cat1 }), "menu"), make("span", { textContent: round(cur.round) }), act(make("span", { className: "nx", textContent: nextText(cur) }), "next")),
    side(FIRST), side(SECOND), act(make("div", { className: "ck" }, e.t, e.x), "clock"), e.hold);
  into.replaceChildren(board);
  return (v) => {
    const { s, holding: hold } = v, big = sayBig(s.big, 8), waiting = !s.hold && hold.score > 0;
    put(e.t, clock(v.seconds));
    e.t.className = s.rest ? "rest" : s.run ? "" : "stop";
    put(e.x, big || say(s.text));
    e.x.className = big ? "msg" : "";
    for (const w of [FIRST, SECOND]) {
      e[w].forEach(([box, n], i) => {
        put(n, s.pts[w - 1][i]);
        const c = (s.pts[w - 1][i] ? "on" : "") + (waiting && IPPON - hold.score === i && (!hold.who || hold.who === w) ? " wait" : "");
        if (box.className !== c) box.className = c;
      });
      [...e[`s${w}`].children].forEach((c, i) => { c.className = s.pts[w - 1][3] > i ? (i === v.shidos - 1 ? "r" : "y") : ""; });
      e[`w${w}`].classList.toggle("dim", !s.hold && !waiting || hold.who === 3 - w);
    }
    e.hold.classList.toggle("off", !s.hold);
    put(e.n, Math.floor(s.hel + 1e-6));
    css(e.bar, "width", `${Math.min(100, (s.hel / s.pins[3]) * 100)}%`);
    css(e.bar, "background", !hold.who ? "#2fbf5b" : hold.who === SECOND ? "#5b98ff" : white);
  };
}

// deviation D-25
/* the panel for a finger, an extra function */
export function panel(into, v, { red }, undo) {
  const wide = into.clientWidth > into.clientHeight, { cur } = v.s, e = {}, pair = people(v.s);
  const board = make("div", { className: `pan${wide ? " wide" : ""}` });
  board.style.setProperty("--c2", own2(red));
  board.style.setProperty("--u", `${Math.max(12, Math.min(into.clientHeight / (wide ? 36 : 46), into.clientWidth / (wide ? 54 : 23)))}px`);
  const button = (a, className, ...inside) => act(make("button", { className }, ...inside), a);
  e.t = make("b");
  e.x = make("span");
  e.ck = button("clock", "ck", e.t, e.x);
  const side = (w) => make("div", { className: `col ${w === FIRST ? "a" : "z"}` }, make("div", { className: "nm" }, flagOf(pair[w - 1], v.flags), pair[w - 1].last || who(w)),
    ...DOWN.map((t, i) => button(`p${w}${i}`, i === 3 ? "sh" : "", make("span", { textContent: t }), (e[`p${w}${i}`] = make("b")))));
  e.w1 = button("first", "wh");
  e.w2 = button("second", "bl");
  e.n = make("b");
  e.l = make("span");
  e.o = button("hold", "t", e.n, e.l);
  e.oo = make("div", { className: "oo" }, e.w1, e.o, e.w2);
  e.nx = button("next", "", _("Next match"));
  const foot = make("div", { className: "ft" }, e.nx);
  if (undo) foot.prepend((e.u = button("undo", "")));
  board.append(make("div", { className: "hd" }, act(make("b", { textContent: cur.cat1 }), "menu"), make("span", { textContent: nextText(cur) })), e.ck, e.oo, side(FIRST), side(SECOND), foot);
  into.replaceChildren(board);
  return (v) => {
    const { s, holding: hold } = v, big = sayBig(s.big, 8), waiting = !s.hold && hold.score > 0, on = s.hold || waiting;
    put(e.t, clock(v.seconds));
    e.ck.classList.toggle("run", s.run && !s.rest);
    put(e.x, big || (!s.hold && say(s.text)) || (s.run && !s.rest ? _("Touch to stop") : _("Touch to start")));
    e.x.className = big ? "msg" : "";
    for (const w of [FIRST, SECOND]) {
      for (const i of [0, 1, 2, 3]) put(e[`p${w}${i}`], s.pts[w - 1][i]);
      e[`w${w}`].hidden = !on;
      put(e[`w${w}`], s.hold ? _(w === FIRST ? "White holds" : "Blue holds") : _(w === FIRST ? "To white" : "To blue"));
      e[`w${w}`].classList.toggle("dim", hold.who === 3 - w);
    }
    e.oo.classList.toggle("idle", !on);
    put(e.n, s.hold ? Math.floor(s.hel + 1e-6) : "");
    put(e.l, s.hold ? [points(hold.score), _("Release")].filter(Boolean).join(", ") : waiting ? points(hold.score) : _("Hold"));
    e.nx.disabled = s.run && !s.rest || s.hold;
    if (e.u) {
      const p = s.past.at(-1);
      put(e.u, p ? `${_("Undo")}: ${past(p)}` : _("Undo"));
      e.u.disabled = !p;
    }
  };
}
export function past({ what, who: w, minus }) {
  const names = { hold: _("hold"), hantei: "Hantei", hansoku: "Hansoku-make", hikiwake: "Hikiwake", clear: own("Clear selection") };
  return [points(what) || names[what], w && `${_("to")} ${who(w)}`, minus && _("removed")].filter(Boolean).join(" ");
}

/* the winner, and who is to fight: these fill the screen */
// Who is not approved by the judogi control, when it is required. It blinks at the end of the row.
// deviation D-88
const unapproved = (s, w) => (s.control !== null && !(s.control & (((w === FIRST) !== s.switched) ? 0x800 : 0x2000))
  ? [make("img", { className: "ctl", src: w === FIRST ? "judogi-white.svg" : "judogi-blue.svg", alt: _("Judogi not approved") })] : []);
const line = (part, background, color, ...texts) => {
  const e = make("div", { className: "l" }, ...texts.map((textContent) => make("span", { textContent })));
  Object.assign(e.style, { flex: `${part} 1 0`, background, color, "--p": part });
  e.style.setProperty("--p", part);
  return e;
};
export function lines(s, winner, red) {
  const [a, b] = people(s), colour = red ? "#f00" : "#00f";
  if (s.screen === "show") {
    const rows = [line(25, "#000", white, s.cur.cat1, round(s.cur.round)), line(37.5, white, "#000", a.last), line(37.5, colour, white, b.last)];
    rows[1].append(...unapproved(s, FIRST));
    rows[2].append(...unapproved(s, SECOND));
    return rows;
  }
  if (!winner || !s.opt.names) return [];
  const p = winner === FIRST ? a : b, look = winner === FIRST ? [white, "#000"] : [colour, white];
  return [line(25, "#000", white, s.cur.cat1, own("WINNER")), line(37.5, ...look, p.last), line(37.5, ...look, p.first)];
}
export const language = () => lang.code;
