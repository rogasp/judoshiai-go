// SPDX-License-Identifier: GPL-3.0-or-later
// Follows sheets.c, category-graph.c, match-graph.c, matches.c and popup-menu.c in judoshiai/, see NOTICE.
// The tabs Sheets, Categories, Matches and one for each mat. The program works everything out: this shows it.
const VERSION = new URL(import.meta.url).search;
const { $, make, _, sheetText, showMenu } = await import("./common.js" + VERSION);
const { draw } = await import("./paper.js" + VERSION);

export let day = null;
let main, people = new Map(), sheet = 0, page = 0, version = 0, shown = 1, dragging = null, done = new Map(), tied = new Map(), heard = 0, told = -1;
const seen = {}, open = new Set(), small = matchMedia("(max-width:700px)");
export const start = (o) => { main = o; };

const tatami = (t) => `${_("Tatami")} ${t}`;
const category = (i) => day.cats.find((c) => c.i === (i & 0xffff));
const matchName = (who) => who === 1 ? "-" : people.has(who) ? full(people.get(who)) : "?";
const full = (p) => `${p.first} ${p.last}`;
const div = (className, ...inside) => make("div", { className }, ...inside);
const span = (text, className = "") => make("span", { className, textContent: text });
const cell = (text, className = "") => make("td", { className, textContent: text });
const clock = (s) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
const rounds = (r) => {
  const half = r & 0x1000 ? " 1" : r & 0x2000 ? " 2" : "", kind = ["", "Round Robin", "Repechage", "Semifinal", "Bronze", "Silver medal match", "Final"][(r >> 8) & 15];
  return !r ? "" : !kind ? `${_("Round")} ${r & 255}` : _(kind) + (kind === "Semifinal" || kind === "Bronze" ? half : "");
};
const now = () => day.now + Math.floor((performance.now() - heard) / 1000);

// news takes in how it stands. A result shows its sheet, when Automatic Sheet Update is on.
export function news(d, list) {
  day = d;
  version++;
  heard = performance.now();
  people = new Map((list?.people ?? []).map((p) => [p.i, p]));
  if (!day) { done = new Map(); tied = new Map(); sheet = 0; open.clear(); return; }
  // deviation D-49
  for (const c of day.cats) if (c.tie && tied.has(c.i) && !tied.get(c.i)) says.push([c.name, _("Three-way tie detected!"), ...(c.tie.startsWith("Tie") ? [_(c.tie)] : [])]);
  for (const t of day.told) if (t.n > told) { if (told >= 0) says.push(["", t.t.replace(/^Match /, `${_("Match")} `).replace(/ (canceled|changed)!$/, (_all, w) => ` ${_(w)}!`)]); told = t.n; }
  told = Math.max(told, 0);
  sayNext();
  tied = new Map(day.cats.map((c) => [c.i, c.tie]));
  const last = day.cats.find((c) => done.has(c.i) && c.all.done > done.get(c.i));
  if (last && main.sheetFollows()) turnTo(last.i);
  done = new Map(day.cats.map((c) => [c.i, c.all.done]));
  if (!category(sheet)) sheet = 0;
}
// Never in the way of someone who is writing: it waits until the window is closed.
const says = [];
function sayNext() {
  if (document.querySelector("dialog[open]") || !says.length) return;
  const [title, ...lines] = says.shift();
  main.dialog(title, lines.map((textContent) => make("p", { textContent })));
}
for (const d of document.querySelectorAll("dialog")) d.addEventListener("close", () => setTimeout(sayNext));
export const forget = () => { says.length = 0; told = -1; turnTo(0); shown = 1; open.clear(); for (const k of Object.keys(seen)) delete seen[k]; };
export function showSheet(i) {
  turnTo(i);
  main.go("Sheets");
}
export const busy = () => !!dragging; // the page is not drawn anew while something is dragged

// deviation D-46: on a phone one mat at a time
const mats = (first) => div("pt", ...[...(first ? [0] : []), ...day.mats.map((_m, i) => i + 1)].map((t) => make("button", { type: "button", textContent: t ? tatami(t) : first, aria: { "aria-pressed": String(shown === t) },
  onclick: () => { shown = t; main.draw(); } })));
const columns = (first, column) => {
  if (shown > day.mats.length) shown = 1;
  if (small.matches) return [mats(first), [shown].map(column)];
  return [null, [0, ...day.mats.map((_m, i) => i + 1)].map(column)];
};

/* the sheet of a category, as on paper */
const S = sheetText;
const head = (texts) => make("tr", {}, ...texts.map((t) => make("td", { className: "hd", textContent: t })));
function table(widths, ...rows) {
  const e = make("table", {}, make("colgroup", {}, ...widths.map((w) => { const c = make("col"); c.style.width = `${w}cqw`; return c; })), make("tbody", {}, ...rows));
  e.style.width = `${widths.reduce((a, b) => a + b)}cqw`;
  return e;
}
const title = (text, widths) => { const e = make("h5", { textContent: text }); e.style.width = `${widths.reduce((a, b) => a + b)}cqw`; return e; };
function paper(c) {
  const s = c.sheet, out = (who) => people.get(who)?.out ? "gone" : "", club = (who) => people.get(who)?.club ?? "", name = (who) => people.has(who) ? full(people.get(who)) : "";
  const top = [make("h3", {}, ...[day.name, day.date, day.place, c.name].filter(Boolean).map((t) => span(t))), make("small", { textContent: `${S("Competitors")}: ${c.n}` })];
  const ends = (w) => [title(S("Results"), w), table(w, head([S("Pos"), S("Name")]), ...s.order.map((o) => make("tr", {}, cell(o.place, "c"), cell(o.who ? `${name(o.who)}, ${club(o.who)}` : "", out(o.who)))))];
  if (s.wide) { // seven: a column for each match
    const w = [2, 12, ...s.columns.map(() => 67.6 / 21), 2.4, 3.4, 2.6];
    const rows = s.rows.flatMap((r, i) => {
      const cells = (first) => s.columns.map((_n, k) => cell(first ? r.cells[k] : "", s.lines[k].at.includes(i + 1) ? "c" : "c no"));
      return [make("tr", { className: "one" }, cell(r.who ? i + 1 : "", "c"), cell(name(r.who), out(r.who)), ...cells(true), cell(r.wins, "c"), cell(r.points, "c"), cell(r.place, "c")),
        make("tr", { className: "two" }, cell(""), cell(club(r.who)), ...cells(false), cell(""), cell(""), cell(""))];
    });
    return div("sh wide", div("", ...top, table(w, head([S("No"), S("Name"), ...s.columns, S("Wins"), S("Pts"), S("Pos")]), ...rows), ...ends([5, 40])));
  }
  const w1 = [3, 23.2, 7.4, 20, ...s.columns.map(() => 3), 4.6, 6, 5.2], w2 = [6, 27, 3, 3, 30, 10, 7], left = day.whiteFirst ? ["White", "Blue"] : ["Blue", "White"];
  const who = (l, side) => make("td", {}, make(l.won === side + 1 ? "b" : "span", { textContent: l.who[side] ? name(l.who[side]) : "" }));
  return div("sh", div("", ...top, title(S("Competitors"), w1),
    table(w1, head([S("No"), S("Name"), S("Grade"), S("Club"), ...s.columns, S("Wins"), S("Pts"), S("Pos")]),
      ...s.rows.map((r, i) => make("tr", {}, cell(r.who ? i + 1 : "", "c"), cell(name(r.who), out(r.who)), cell(r.who ? main.grade(people.get(r.who)?.belt) : "", "c"), cell(club(r.who)), ...r.cells.map((t) => cell(t, "c")), cell(r.wins, "c"), cell(r.points, "c"), cell(r.place, "c")))),
    title(S("Matches"), w2), table(w2, head([S("Match"), S(left[0]), "", "", S(left[1]), S("Result"), S("Time")]),
      ...s.lines.map((l, i) => make("tr", {}, cell(l.who[0] ? i + 1 : "", "c"), who(l, 0), cell(l.at[0], "c"), cell(l.at[1], "c"), who(l, 1), cell(l.result, "c"), cell(l.time, "c")))),
    ...ends([5, 40])));
}

// The sheets of knockouts and of several pools are worked out by the program, a page at a time.
let has = { key: "" }, wants = "";
const turnTo = (i, to = 0) => { sheet = i; page = to; };
function pages(c) {
  const key = `${c.i}:${page}`, now = `${key}:${version}`;
  if (has.now !== now && wants !== now) {
    wants = now;
    fetch(`main/paper?cat=${c.i}&page=${page}`).then((r) => r.ok ? r.json() : null).catch(() => null).then((p) => {
      if (wants !== now) return;
      wants = "";
      has = { key, now, p };
      if (main.tab() === "Sheets") main.draw();
    });
  }
  const e = div("sh tree", ...(has.key === key && has.p ? [draw(has.p, { word: S, people, grade: main.grade, count: c.n, title: [day.name, day.date, day.place, c.name].filter(Boolean) })] : []));
  if (c.pages > 1) e.onclick = () => { page = (page + 1) % c.pages; main.draw(); };
  return e;
}

// deviation D-43: every name has a line of its own. deviation D-44: a long club name is cut.
function coming(m, t) {
  const line = (who, boxes) => div("l", span(people.has(who) ? `${full(people.get(who))} - ${people.get(who).club}` : ""), ...(boxes ? [boxes] : []));
  const points = (blue) => make("span", { className: blue ? "pb z" : "pb" }, ...[10, 7, 5, 3, 1].map((n) => make("button", { type: "button", textContent: n, onclick: main.later })));
  const [a, b] = m.next, first = day.whiteFirst ? [false, true] : [true, false];
  const section = make("section", {}, make("h4", {}, span(tatami(t)), ...(a ? [make("button", { type: "button", className: "x", textContent: "X", onclick: main.later })] : [])));
  if (m.won) section.append(make("p", { className: "pw", textContent: `${S("Previous winner")}: ${m.won.cat}: ${matchName(m.won.who)}` }));
  if (m.not) section.append(make("p", { textContent: _("Not built yet.") }));
  if (a) {
    section.append(make("p", { textContent: `${S("Match")}: ${category(a.cat)?.name ?? ""}` }), line(a.who[0], points(first[0])), line(a.who[1], points(first[1])),
      make("p", { textContent: `${S("Next")}: ${b ? category(b.cat)?.name ?? "" : ""}` }));
    if (b) section.append(line(b.who[0]), line(b.who[1]));
  }
  return section;
}
export function sheets() {
  const c = category(sheet);
  const list = main.categories().filter((k) => k.i).map((k) => make("button", { type: "button", textContent: k.name, aria: { "aria-pressed": String(k.i === sheet) }, onclick: () => { turnTo(k.i); main.draw(); } }));
  const next = div("nxt", ...day.mats.map((m, i) => coming(m, i + 1)));
  const is = c?.sheet || c?.pages, leaf = c?.sheet ? paper(c) : c?.pages ? pages(c) : div("sh none", ...(c && c.matches.length ? [make("p", { textContent: _("Not built yet.") })] : []));
  if (small.matches) return div("sg", div("pt", ...list), is ? div("wide", leaf) : leaf, next);
  return div("sg", leaf, div("sc", ...list), next);
}

/* the categories by mat: a box is as high as its matches are many */
const ANCHOR = '<svg class="an" viewBox="0 0 24 24" aria-hidden="true"><g fill="none" stroke="#000" stroke-width="2.6"><circle cx="12" cy="4.500" r="2.500"/><path d="M12 7v14M7 10.500h10M3 13c0 5 4 8 9 8s9-3 9-8"/></g></svg>';
export function categories() {
  const n = day.mats.length, on = Array.from({ length: n + 1 }, () => ({ boxes: [], left: 0, seconds: 0, group: 0 }));
  const box = (c, mat, part, pale) => {
    const share = part.all ? 100 * part.done / part.all : 0, rest = !c.all.all ? "#fff" : !part.done ? pale ? "#ffff80" : "#ff0" : pale ? "#ffbf80" : "#ffa600";
    const e = div("cb", span(c.name + (pale ? ` (T${c.mat})` : "")));
    e.style.background = `linear-gradient(to ${document.dir === "rtl" ? "left" : "right"},${pale ? "#80ff80" : "#0f0"} ${share}%,${rest} ${share}%)`;
    e.style.setProperty("--n", part.left * c.seconds / 30);
    Object.assign(e.dataset, { box: c.i, group: c.group, moved: pale ? 1 : "" });
    if (c.going && !pale) { e.insertAdjacentHTML("beforeend", ANCHOR); e.title = _("The category is on now and cannot be moved"); }
    on[mat].boxes.push(e);
    on[mat].left += part.left;
    on[mat].seconds += part.left * c.seconds;
  };
  for (const g of [...new Set(day.cats.map((c) => c.group))].sort((a, b) => a - b)) for (let t = 0; t <= n; t++) {
    const here = day.cats.filter((c) => c.group === g && c.mat === t);
    for (const c of here) {
      if (c.part.left) box(c, t, c.part, false);
      for (const m of c.moved ?? []) if (m.mat <= n) box(c, m.mat, m, true);
    }
    if (!here.length) continue;
    on[t].group = Math.max(on[t].group, g);
    const end = new Date(Date.now() + on[t].seconds * 1000), time = [end.getHours(), end.getMinutes()].map((v) => String(v).padStart(2, "0")).join(":");
    on[t].boxes.push(div("ge", ...(on[t].left ? [span(time)] : [])));
  }
  // deviation D-47: the first column is for those without a mat
  const [tabs, all] = columns(_("Unlocated"), (t) => {
    const e = div("", make("h4", { textContent: `${t ? tatami(t) : _("Unlocated")}  [${on[t].left}]` }), ...on[t].boxes);
    Object.assign(e.dataset, { mat: t, last: on[t].group + 1 });
    return e;
  });
  const e = div("cg", ...all);
  e.addEventListener("pointerdown", grab);
  return tabs ? make("div", {}, tabs, e) : e;
}

// With a mouse a category is dragged.
function grab(e) {
  const b = e.target.closest("[data-box]"), c = b && category(+b.dataset.box);
  if (!c || e.pointerType !== "mouse" || e.button || c.going) return;
  const from = { x: e.clientX, y: e.clientY }, body = $("body");
  let label = null, to = null, scroll = 0, timer = 0;
  const place = (x, y) => {
    const at = document.elementFromPoint(x, y), mat = at?.closest?.("[data-mat]"), over = at?.closest?.("[data-box]");
    return mat && { mat: +mat.dataset.mat, group: over ? +over.dataset.group : +mat.dataset.last };
  };
  const move = (m) => {
    if (!dragging && Math.hypot(m.clientX - from.x, m.clientY - from.y) < 5) return;
    if (!dragging) {
      dragging = c;
      label = document.body.appendChild(div("drag"));
      timer = setInterval(() => body.scrollBy(0, scroll), 50);
    }
    const r = body.getBoundingClientRect();
    scroll = m.clientY > r.bottom - 50 ? 12 : m.clientY < r.top + 20 ? -12 : 0;
    to = place(m.clientX, m.clientY);
    label.textContent = `${c.name} -> ${to ? `T${to.mat}:${to.group}` : "?"}`;
    label.style.cssText = `left:${m.clientX}px;top:${m.clientY}px`;
  };
  const stop = async (u) => {
    for (const [k, f] of [["pointermove", move], ["pointerup", stop], ["pointercancel", stop], ["keydown", escape]]) removeEventListener(k, f);
    clearInterval(timer);
    label?.remove();
    const was = dragging;
    dragging = null;
    if (was && to && u.type === "pointerup" && (to.mat !== c.mat || to.group !== c.group)) await shift(c, to.mat, to.group);
    main.draw();
  };
  const escape = (k) => { if (k.key === "Escape") stop(k); };
  addEventListener("pointermove", move);
  addEventListener("pointerup", stop);
  addEventListener("pointercancel", stop);
  addEventListener("keydown", escape);
}
async function shift(c, mat, group) {
  const r = await main.ask("shift", { index: c.i, mat, group });
  if (!r.ok) main.toast(main.tell(r.error));
  return r;
}
// deviation D-45: with a finger the mat and the group are chosen
function choose(c) {
  if (c.going) return main.toast(_("The category is on now and cannot be moved"));
  const most = Math.max(0, ...day.cats.map((k) => k.group)) + 1;
  const mat = main.select([[0, _("Unlocated")], ...day.mats.map((_m, i) => [i + 1, tatami(i + 1)])], c.mat), group = main.select(Array.from({ length: most + 1 }, (_x, i) => [i, i]), c.group);
  main.dialog(`${_("Move to")}: ${c.name}`, [main.form(["Tatami:", mat], ["Group:", group])], async () => {
    const r = await main.ask("shift", { index: c.i, mat: +mat.value, group: +group.value });
    if (!r.ok) return main.tell(r.error);
    shown = +mat.value;
    main.draw();
    return "";
  });
}

/* the matches to come */
export function matches() {
  const person = (m, side) => {
    const p = people.get(m.who[side]);
    return div(`q ${m.why[side]}`, ...(p ? [span(p.first), make("b", { textContent: p.last }), span(p.club)] : []));
  };
  const box = (m, k, t) => {
    const c = category(m.cat), round = rounds(m.round), name = t ? m.mat ? `T${c?.mat ?? 0}${round ? `:${round}` : ""}` : round : `T${m.mat || c?.mat || 0}${round ? `:${round}` : ""}`;
    const at = t && k === 0 ? day.mats[t - 1] : null, wait = at ? at.until - now() : 0;
    const e = div(`mb${m.ordered ? " set" : m.mat ? " here" : ""}${t ? "" : " late"}`, div("h", span(`${c?.name ?? "?"} #${m.n}`)), wait > 0 ? div("h rest", span(at.blue ? `<= ${clock(wait)} ==` : `== ${clock(wait)} =>`)) : div("h", span(name)));
    if (t) e.append(person(m, 0), person(m, 1));
    e.dataset.match = m.cat;
    return e;
  };
  const winner = (t) => {
    const w = day.mats[t - 1].won, key = `${w?.cat}:${w?.n}`, e = make("button", { type: "button", className: `mb w${!w || seen[t] === key ? " ok" : ""}` }, span(_("Prev. winner:")), span(w?.cat ?? ""), span(w ? matchName(w.who) : ""));
    e.onclick = () => { if (w) seen[t] = key; main.draw(); };
    return e;
  };
  const [tabs, all] = columns(_("Delayed"), (t) => t
    ? div("", make("h4", { textContent: tatami(t) }), winner(t), ...(day.mats[t - 1].not ? [make("p", { textContent: _("Not built yet.") })] : []), ...day.mats[t - 1].next.map((m, k) => box(m, k, t)))
    : div("", make("h4", { textContent: _("Delayed") }), ...day.delayed.map((m, k) => box(m, k, 0))));
  const e = div("mg", ...all);
  return tabs ? make("div", {}, tabs, e) : e;
}
setInterval(() => { if (day && main.tab() === "Matches" && day.mats.some((m) => m.until > now() - 6)) main.draw(); }, 5000);

/* everything on a mat */
const COMMENT = { 1: "Next match", 2: "Preparing", 3: "Delay the match" };
const comment = (m) => [m.comment ? _(COMMENT[m.comment] ?? "?") : "", m.mat ? `(TATAMI ${m.mat})` : ""].filter(Boolean).join(" ");
const flip = (key) => { if (!open.delete(key)) open.add(key); main.draw(); };
const line = (m) => m ? `${category(m.cat)?.name ?? "?"}: ${[0, 1].map((s) => people.has(m.who[s]) ? `${full(people.get(m.who[s]))}, ${people.get(m.who[s]).club}` : "?").join(" - ")}` : "";
export function mat(t) {
  const here = day.cats.filter((c) => c.mat === t && c.matches.length), [a, b] = day.mats[t - 1].next, rows = [];
  const tri = (key) => span(open.has(key) ? "⌄" : "›", "tri");
  const row = (key, ...cells) => make("tr", { className: "x", aria: { "aria-expanded": String(open.has(key)) }, onclick: () => flip(key) }, ...cells);
  const name = (who) => span(matchName(who), people.get(who)?.out ? "gone" : "");
  for (const g of [...new Set(here.map((c) => c.group))]) {
    const key = `${t}g${g}`;
    rows.push(small.matches ? make("div", { className: "t", onclick: () => flip(key) }, tri(key), span(`${_("Group")} ${g}`)) : row(key, make("td", { colSpan: 11 }, tri(key), String(g))));
    if (open.has(key)) for (const c of here.filter((k) => k.group === g)) {
      const id = `c${c.i}`, system = `${_(c.system)} [${c.n}]`;
      rows.push(small.matches ? make("div", { className: "t in", onclick: () => flip(id) }, tri(id), span(c.name), span(system)) : row(id, make("td", { className: "end" }, tri(id)), make("td", {}, make("b", { textContent: c.name })), cell(""), make("td", { colSpan: 8, textContent: system })));
      if (open.has(id)) for (const m of c.matches) {
        const colour = m.done ? "gn" : m.mat ? "yw" : "", said = comment(m);
        const e = small.matches ? div(colour, span(m.n), make("span", {}, name(m.who[0]), make("br"), name(m.who[1])), make("span", { className: "end" }, m.score[0], make("br"), m.score[1]), ...(said || m.seconds ? [make("em", { textContent: [said, m.seconds ? clock(m.seconds) : ""].filter(Boolean).join(" ") })] : []))
          : make("tr", {}, cell(""), cell(""), cell(m.n, "m"), make("td", {}, name(m.who[0])), cell(m.score[0], "m"), cell(m.points[0], "m"), cell(m.points[1], "m"), cell(m.score[1], "m"), make("td", {}, name(m.who[1])), cell(clock(m.seconds)), cell(said, colour));
        e.dataset.row = m.n;
        rows.push(e);
      }
    }
  }
  const left = day.whiteFirst ? ["White", "Blue"] : ["Blue", "White"];
  const top = div("nx", make("p", { textContent: `${_("Match:")} ${line(a)}` }), make("p", { textContent: `${_("Preparing:")} ${line(b)}` }));
  if (small.matches) return make("div", {}, top, div("lm", ...rows));
  return make("div", {}, top, make("table", { className: "tl" }, make("thead", {}, make("tr", {}, ...["Group", "Category", "Match", left[0], "IWY/S", "Points", "Points", "IWY/S", left[1], "Time", "Comment"].map((k) => make("th", {}, make("button", { type: "button", tabIndex: -1, textContent: _(k) }))))), make("tbody", {}, ...rows)));
}

/* the menus of the right button. True when there is one here */
export function menuAt(e, finger) {
  if (!day) return false;
  const { not, item } = main, at = (k) => e.target.closest?.(`[data-${k}]`)?.dataset[k], tab = main.tab();
  let items;
  if (tab === "Categories" && at("box")) {
    const c = category(+at("box"));
    items = [...(finger ? [[`${_("Move to")}...`, () => choose(c)], null] : []), not("Unfreeze exported"), not("Unfreeze imported"), ...(at("moved") ? [not("Unfreeze this")] : []), [`${_("Move Matches")}...`, main.later], item("Show Sheet", () => showSheet(c.i))];
  } else if (tab === "Matches" && at("match")) {
    items = [...["Next match", "Preparing", "Delay the match", "Remove delay"].map(not), null, ...["Freeze match order", "Unfreeze exported", "Unfreeze imported", "Unfreeze this"].map(not), null, item("Show Sheet", () => showSheet(category(+at("match")).i))];
  } else if (tab.startsWith("Tatami")) {
    const t = +tab.slice(7), here = day.cats.filter((c) => c.mat === t);
    items = [...(at("row") ? [...["Next match", "Preparing", "Delay the match", "Remove comment"].map(not), null] : []),
      item("Expand All", () => { for (const c of here) { open.add(`${t}g${c.group}`); open.add(`c${c.i}`); } main.draw(); }), item("Collapse All", () => { for (const c of here) { open.delete(`${t}g${c.group}`); open.delete(`c${c.i}`); } main.draw(); })];
  } else return false;
  showMenu(items, document.dir === "rtl" ? innerWidth - e.clientX : e.clientX, e.clientY);
  return true;
}
