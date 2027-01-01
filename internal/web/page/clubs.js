// SPDX-License-Identifier: GPL-3.0-or-later
// Follows menus.c and completion.c in judoshiai/, see NOTICE.
// How names, clubs and sheets are written, and the clubs to choose from.
const VERSION = new URL(import.meta.url).search;
const { $, make, _, load, settings } = await import("./common.js" + VERSION);
const { leaf, picture } = await import("./leaf.js" + VERSION);

let main, made = 0;
export const start = (o) => { main = o; };
export const format = () => settings.format ?? {};
// Tatami 1, or Tatami A
export const mat = (n) => format().letters && n > 0 && n <= 26 ? String.fromCharCode(64 + n) : n;
export async function change(to) {
  const r = await main.ask("format", { ...format(), ...to });
  await load();
  if (!r.ok) main.toast(main.tell(r.error));
  return r;
}

const tick = (text, on) => { const e = main.check(on); return [e, make("label", { className: "sw one" }, e, make("span", { textContent: _(text) }))]; };
const group = (title, ...inside) => make("fieldset", {}, make("legend", { textContent: _(title) }), ...inside);
function choice(texts, at) {
  const name = `c${++made}`, all = texts.map((_t, i) => make("input", { type: "radio", name, checked: i === at }));
  return [() => all.findIndex((e) => e.checked), make("div", { className: "radio up" }, ...texts.map((t, i) => make("label", {}, all[i], ` ${_(t)}`)))];
}
// deviation D-161: Use Belt Colors does nothing in the original, and is not here.
// deviation D-157: one window, where a sheet of the competition shows what it will be like
export async function look() {
  await load();
  const now = format(), [club, clubs] = choice(["Club Name Only", "Country Name Only", "Both Club and Country"], (now.clubs || 1) - 1), [short, shortRow] = tick("Abbreviations in Sheets", !now.full);
  const [name, names] = choice(["Name Surname, Country/Club", "Surname Name, Country/Club", "Country/Club,  Surname Name"], now.names ?? 0);
  const [weights, weightsRow] = tick("Weights Visible", now.weights), [grade, gradeRow] = tick("Grade Visible", !now.noGrade), [wide, wideRow] = tick("Pool Style 2", now.wide);
  const is = () => ({ clubs: club() + 1, full: !short.checked, names: name(), weights: weights.checked, noGrade: !grade.checked, wide: wide.checked });
  const drawn = main.drawn(), which = main.select(drawn.map((c) => [c.i, c.name]), drawn[0]?.i), shown = make("div", { className: "leaf", aria: { "aria-live": "polite" } });
  which.setAttribute("aria-label", _("Example"));
  let asked = 0;
  const show = async () => {
    if (!drawn.length) return;
    const n = ++asked, p = await leaf(+which.value, 0, { ...format(), ...is() });
    if (n === asked && p) shown.replaceChildren(picture(p));
  };
  const body = make("div", { className: "looks" }, make("div", {}, group("Club Text Selection", clubs, shortRow), group("Name Format", names), group("Sheet Layout", weightsRow, gradeRow, wideRow)),
    make("div", {}, ...(drawn.length ? [make("label", { className: "row" }, make("span", { textContent: `${_("Example")}:` }), which), shown] : [make("p", { textContent: _("Draw a category to see an example here.") })])));
  body.addEventListener("change", show);
  main.dialog(_("Names, clubs and sheets"), [body, make("p", { textContent: _("It counts for the whole competition: the lists, the info boards, the printouts and the web pages. The clock has a choice of its own.") })], async () => {
    const r = await change(is());
    return r.ok ? "" : main.tell(r.error);
  });
  show();
}

// The clubs there are, while the name of one is typed.
export async function suggest(field) {
  const r = await fetch("main/clubs").then((r) => r.ok ? r.json() : null).catch(() => null);
  if (!r || !field.isConnected) return;
  const all = make("datalist", { id: `c${++made}` }, ...r.list.map((c) => make("option", { value: c.name })));
  field.after(all);
  field.setAttribute("list", all.id);
}

/* the medal matches */
export async function medals() {
  await load();
  const was = format().medals ?? [], rows = ["Final", "Bronze1", "Bronze2", "Pool's last"].map((t, i) => {
    const to = main.select([[0, _("No move")], ...Array.from({ length: main.mats() }, (_x, n) => [n + 1, mat(n + 1)])], Math.min(was[i]?.mat ?? 0, main.mats())), late = main.check(was[i]?.delay);
    to.setAttribute("aria-label", `${_(t)}: ${_("to tatami")}`);
    late.setAttribute("aria-label", `${_(t)}: ${_("delay")}`);
    return [t, to, late];
  });
  main.dialog(_("Move Medal Matches"), [make("table", { className: "medals" }, make("tr", {}, ...["Move match", "to tatami", "delay"].map((t) => make("th", { textContent: _(t) }))),
    ...rows.map(([t, ...of]) => make("tr", {}, make("th", { textContent: _(t) }), ...of.map((e) => make("td", {}, e)))))], async () => {
    const r = await main.ask("medals", { list: rows.map(([, to, late]) => ({ mat: +to.value, delay: late.checked })) });
    return r.ok ? "" : main.tell(r.error);
  });
}

/* the clubs in a list (deviation D-164) */
// How many letters have to be changed to get from one to the other, up to 3.
function apart(a, b) {
  if (Math.abs(a.length - b.length) > 2) return 3;
  let row = Array.from({ length: b.length + 1 }, (_x, i) => i);
  for (let i = 1; i <= a.length; i++) {
    const next = [i];
    for (let j = 1; j <= b.length; j++) next[j] = Math.min(next[j - 1] + 1, row[j] + 1, row[j - 1] + (a[i - 1] !== b[j - 1]));
    row = next;
  }
  return Math.min(3, row[b.length]);
}
const plain = (s) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().replace(/[^\p{L}\p{N}]/gu, "");
const digits = (s) => s.replace(/\D/g, "");
export function alike(list) {
  const pairs = [], all = list.map((c) => [c, plain(c.name)]);
  all.forEach(([a, x], i) => { for (const [b, y] of all.slice(i + 1)) {
    if (a.count + b.count && digits(x) === digits(y) && (x === y || Math.min(x.length, y.length) > 5 && apart(x, y) <= (x.length > 11 ? 2 : 1))) pairs.push(a.count <= b.count ? [a, b] : [b, a]);
  } });
  return pairs;
}
export async function list(said = "") {
  const r = await fetch("main/clubs").then((r) => r.ok ? r.json() : null).catch(() => null);
  if (!r) return main.toast(_("No contact"));
  const rows = r.list.map((c) => [c, ...["short", "town"].map((k) => main.input(c[k], { maxLength: 100, ariaLabel: `${_(k === "short" ? "Abbreviation" : "Home town")}: ${c.name}` }))]);
  const people = (c) => `${c.name} (${c.count} ${_(c.count === 1 ? "competitor" : "competitors")})`;
  const merge = async (from, to) => {
    const wrong = await save();
    if (wrong) { $("box-note").textContent = wrong; return; }
    const r = await main.ask("merge", { from: from.name, to: to.name });
    list(r.ok ? `${r.n} ${_(r.n === 1 ? "competitor was moved from" : "competitors were moved from")} ${from.name} ${_("to")} ${to.name}.` : main.tell(r.error));
  };
  const save = async () => {
    const changed = rows.filter(([c, s, t]) => s.value.trim() !== c.short || t.value.trim() !== c.town).map(([c, s, t]) => ({ name: c.name, short: s.value, town: t.value }));
    if (!changed.length) return "";
    const r = await main.ask("clubs", { list: changed });
    return r.ok ? "" : main.tell(r.error);
  };
  main.dialog(_("Clubs"), [...(said ? [make("p", { className: "said", role: "status", textContent: said })] : []),
    ...alike(r.list).map(([a, b]) => make("div", { className: "same" }, make("b", { textContent: _("Is it the same club?") }), make("span", { textContent: `${people(a)}, ${people(b)}` }), make("button", { type: "button", textContent: `${_("Merge into")} ${b.name}`, onclick: () => merge(a, b) }))),
    rows.length ? make("table", { className: "clubs" }, make("thead", {}, make("tr", {}, ...["Club", "Competitors", "Abbreviation", "Home town"].map((t) => make("th", { textContent: _(t) })))), make("tbody", {}, ...rows.map(([c, s, t]) => make("tr", { className: c.short || c.town ? "" : "un" }, make("td", { textContent: c.name }), make("td", { textContent: c.count || "" }), make("td", {}, s), make("td", {}, t)))))
      : make("p", { textContent: _("There are no clubs yet.") })], save);
}
