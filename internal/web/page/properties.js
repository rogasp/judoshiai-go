// SPDX-License-Identifier: GPL-3.0-or-later
// Follows properties.c and set-categories.c in judoshiai/, see NOTICE.
// The properties of the competition and of the age groups, and the colours.
const common = await import("./common.js" + new URL(import.meta.url).search);
const { $, make, _, load, settings } = common;

let main;
export const start = (o) => { main = o; };

const read = (path) => fetch(`main/${path}`).then((r) => r.json());
const div = (className, ...inside) => make("div", { className }, ...inside);
const number = (value, maxLength, label) => main.input(value, { inputMode: "numeric", maxLength, ...(label ? { aria: { "aria-label": label } } : {}) });
// Tabs, where a hidden one keeps what was written in it.
function tabs(all) {
  const pages = all.map(([, e]) => e), heads = all.map(([t], i) => make("button", { type: "button", textContent: _(t), aria: { role: "tab" }, onclick: () => show(i) }));
  const show = (i) => { heads.forEach((b, j) => b.setAttribute("aria-selected", String(i === j))); pages.forEach((e, j) => { e.hidden = i !== j; }); };
  show(0);
  return [make("div", { className: "sub", aria: { role: "tablist" } }, ...heads), ...pages];
}

/* the competition */
const DATES = [["%Y-%M-%D", "1999-12-31"], ["%d.%m.%Y", "31.2.1999"], ["%D.%M.%Y", "31.02.1999"], ["%D.%M.%y", "31.02.99"], ["%d.%m.%y", "31.2.99"], ["%D/%M/%Y", "31/12/1999"], ["%M/%D/%Y", "12/31/1999"], ["%Y/%M/%D", "1999/12/31"], ["%Y/%D/%M", "1999/31/12"]];
// Twice the points, so that the half is a whole number.
const VALUES = [["200", "100"], ["20", "10"], ["2", "1"], ["0", "0"], ["14", "7"], ["10", "5"], ["1", "½"], ["18", "9"], ["16", "8"], ["12", "6"], ["8", "4"], ["6", "3"], ["4", "2"]];
const YEARS = ["Rules2017", "Rules2018", "Rules2025"];
// What a year means in the program, as the code has it (deviation D-142).
const SHIDO = ["The third shido loses the match.", "Fewer shido does not win a match."];
const MEANS = {
  Rules2017: ["There is no yuko.", "Two waza-ari do not make an ippon.", "A hold: waza-ari after 10 seconds, ippon after 20.", "The clock counts leg grabs. Each of them is a shido too, and the second one loses the match.",
    SHIDO[0], "When the scores are equal, the one with fewer shido wins. In golden score, the one who gets a shido and then has the most loses at once.", "The time a category takes is estimated to be a sixth longer."],
  Rules2018: ["There is no yuko.", "Two waza-ari make an ippon.", "A hold: waza-ari after 10 seconds, ippon after 20. It ends at waza-ari for the one who already has one.", ...SHIDO],
  Rules2025: ["There is yuko.", "Two waza-ari make an ippon.", "A hold: yuko after 5 seconds, waza-ari after 10, ippon after 20. It ends at waza-ari for the one who already has one.", ...SHIDO],
};
const ALWAYS = ["The times of a hold are set for each age group, under Categories, Properties. Reset to Defaults there gives those of the year. Up to 10 years they are always 5, 10 and 15 seconds.",
  "The clock has a choice of rules of its own, in its menu. Choose the same year there."];
// It is shown while the mouse is on the question mark, and a click or a finger keeps it there. It lies in the label of the
// tick, so a click on it must not tick. It closes it, as it can cover the question mark on a phone.
function explained(item, text) {
  const tip = make("div", { className: "tip", id: `tip-${item}`, hidden: true, role: "tooltip",
    onmousedown: (e) => e.preventDefault(), onclick: (e) => { e.preventDefault(); show(false); } }, make("b", { textContent: _(text).replace(/:$/, "") }), make("ul", {}, ...MEANS[item].map((t) => make("li", { textContent: _(t) }))), ...ALWAYS.map((t) => make("p", { textContent: _(t) })));
  let kept = false;
  const show = (on) => {
    tip.hidden = !on;
    if (!on) { kept = false; return; }
    const at = b.getBoundingClientRect(), h = tip.offsetHeight, w = tip.offsetWidth;
    tip.style.left = `${Math.max(8, Math.min(at.left, innerWidth - w - 8))}px`;
    tip.style.top = `${at.bottom + h + 12 < innerHeight ? at.bottom + 4 : Math.max(8, at.top - h - 4)}px`;
  };
  const b = make("button", { type: "button", className: "why", textContent: "?", aria: { "aria-label": `${_("Explain the rules")}: ${_(text)}`, "aria-describedby": tip.id },
    onclick: () => { const on = !kept; show(on); kept = on; }, onblur: () => show(false),
    onpointerenter: (e) => { if (e.pointerType === "mouse" && !kept) show(true); }, onpointerleave: (e) => { if (e.pointerType === "mouse" && !kept) show(false); },
    onkeydown: (e) => { if (e.key === "Escape" && !tip.hidden) { e.preventDefault(); e.stopPropagation(); show(false); } } });
  return [b, tip];
}
export const TICKS = {
  rules: [["WinNeededForMedal", "Medal will be awarded \nonly if a contest was won:"], ["SeededToFixedPlaces", "Seeded to fixed places:"], ["SeededDontGetAutomaticByes", "Seeded don't get automatic byes:"], ["UseFirstPlacesOnly", "Use the first places only:"],
    ["GoldenScoreWinGives1Point", "Win in Golden Score gives 1 point"], ["Rules2017", "2017 Rules:"], ["Rules2018", "2018 Rules:"], ["Rules2025", "2025 Rules:"], ["UseConf2", "Use configuration 2:"]],
  pool: [["DPool2CarriedForwardPoints", "Double Pool 2 with carried forward points:"], ["TwoPoolBronzes", "Two pool bronzes:"], ["Resolve3WayTiesByScoreType", "Resolve 3-way ties by score type:"], ["Resolve3WayTiesByTime", "Resolve 3-way ties by time:"],
    ["Resolve3WayTiesByWeights", "Resolve 3-way ties by weights:"], ["TieBreakerDetected", "Tie-breaker draw is Golden Score:"], ["MixPoolMatchesIntoRounds", "Mix pool matches into rounds:"], ["SwitchGis", "Switch gis in 'Best of 3' draws:"], ["KeepLosersPoints", "Keep loser's points"]],
  team: [["ExtraMatchInTeamsPointsTie", "Add extra match in teams points tie:"], ["IgnorePointsInTeamEvent", "Only wins count, ignore match points:"], ["SkipUnnecessaryMatches", "The first team reaching the majority\nof wins is declared the winner.\nThe remaining contests will not be fought:"],
    ["ExtraMatchGoldenScore", "The athletes in the drawn category will\nrefight a golden score contest:"], ["ExtraMatchIfOneCompMissing", "Draw for extra match is done from\nall categories regardless\nif the team has a player or not:"]],
};
// What the settings in the file are called.
export const TITLES = Object.fromEntries([["Competition", "Tournament:"], ["Date", "Date:"], ["DateFormat", "Date format:"], ["Place", "Place:"], ["Time", "Start time:"], ["NumTatamis", "Number of tatamis:"], ["DrawSystem", "Drawing system:"], ["GradeNames", "Grade names"], ["Colors", "Colors"], ["CatOpts", "CatOpts"],
  ...["Ippon", "Wazaari", "Yuko", "Hantei"].flatMap((t) => ["", "_2"].map((n) => [`${t}Value${n}`, `${t.replace("Wazaari", "Waza-ari")} value:`])), ...Object.values(TICKS).flat()]);
const SHADES = [["Categories", 0, 16], ["Round", 16, 8], ["Repechage", 24, 1], ["Round Robin", 32, 1], ["Semifinal", 33, 1], ["Bronze", 34, 1], ["Silver", 35, 1], ["Final", 36, 1]];
const hex = (v) => `#${(+v || 0xffffff).toString(16).padStart(6, "0")}`;

export async function properties() {
  const [now, files] = await Promise.all([read("properties"), read("files")]);
  if (!now) return;
  const was = { ...now.info, Competition: now.name, Date: now.date, Place: now.place, Time: now.time, NumTatamis: String(now.mats) };
  const fields = {}; // how each setting is shown and read
  let system = null, base = was;
  const field = (item, e) => { fields[item] = { get: () => e.value, set: (v) => { e.value = v; } }; return e; };
  const tick = ([item, text]) => {
    const e = main.check(false);
    fields[item] = { get: () => e.checked ? "1" : "0", set: (v) => { e.checked = v === "1"; } };
    if (YEARS.includes(item)) e.addEventListener("change", () => { // only one of them
      if (e.checked) for (const y of YEARS) if (y !== item) fields[y].set("0");
      ages.classList.add("look");
    });
    return make("label", { className: "tk" }, make("span", {}, _(text), ...(YEARS.includes(item) && settings.main?.rules ? explained(item, text) : [])), e);
  };
  const points = (n, more) => make("fieldset", more ? { title: _("Secondary settings to be used with category definitions.") } : {}, make("legend", { textContent: n }),
    main.form(...["Ippon", "Waza-ari", "Yuko", "Hantei"].map((t) => [`${t} value:`, field(`${t.replace("Waza-ari", "Wazaari")}Value${more}`, main.select(VALUES, "0"))])));

  const general = main.form(["Tournament:", field("Competition", main.input())], ["Date:", field("Date", main.input("", { type: "date" }))], ["Date format:", field("DateFormat", main.select(DATES, DATES[0][0]))],
    ["Place:", field("Place", main.input())], ["Start time:", field("Time", main.input())], ["Number of tatamis:", field("NumTatamis", main.input("", { type: "number", min: 1, max: 20 }))]);

  const to = main.select(files.systems.map((s, i) => [i, _(s)]), files.system), said = make("p", { role: "status" });
  to.id = "reset";
  // deviation D-137: it fills the window, and nothing is saved before OK
  const apply = async () => {
    const draw = +to.value, rules = await read(`preset?system=${draw}`);
    if (!rules) return;
    system = draw;
    base = { ...was, ...rules };
    for (const item in rules) fields[item]?.set(rules[item]);
    ages.classList.add("look");
    said.textContent = `${_(files.systems[draw])}: ${_("the rules change when you press OK. The ages and weights are reset under Categories, Properties.")}`;
  };
  const ages = make("button", { type: "button", textContent: _("Properties"), onclick: () => groups(system ?? files.system, Object.fromEntries(YEARS.map((y) => [y, fields[y].get()]))) });
  const begin = div("init", div("", make("label", { htmlFor: to.id, textContent: _("Reset to") }), to, make("button", { type: "button", textContent: _("Apply"), onclick: apply })), div("", make("span", { textContent: _("Categories") }), ages), said);

  const rules = div("tks", ...TICKS.rules.map(tick), div("pts", points("1", ""), points("2", "2")));
  const pool = div("tks", ...TICKS.pool.map(tick)), team = div("tks", ...TICKS.team.map(tick));

  const row = (i) => {
    const e = ["Max age", "Min", "Max"].map((t) => number("", 5, `${_(t)} ${i}`)), which = main.select(now.systems.map((s) => [`${s.n} ${s.table ?? 0}`, common.system(s)]), "0 0");
    which.setAttribute("aria-label", `${_("System")} ${i}`);
    let given = "", shown = "";
    const get = () => [...e.map((x) => parseInt(x.value, 10) || 0), which.value].join(" ");
    fields[`DefaultCat${i}`] = { // the last number is the table, which goes with the system
      get: () => { const v = get(); return v === shown ? given : v; },
      set: (v) => { const n = v.split(" "); e.forEach((x, k) => { x.value = n[k] || "0"; }); which.value = `${n[3] || 0} ${n[3] === "22" ? n[4] || 0 : 0}`; given = v; shown = get(); } };
    return make("tr", {}, ...[...e, which].map((x) => make("td", {}, x)));
  };
  const head = (t, colSpan = 1) => make("th", { textContent: t && _(t), colSpan });
  const systems = make("table", { className: "sy" }, make("tr", {}, head(""), head("Players", 2), head("")), make("tr", {}, ...["Max age", "Min", "Max", "System"].map((t) => head(t))), ...[1, 2, 3, 4, 5, 6].map(row));

  const belts = Array.from({ length: 64 }, (_x, i) => main.input("", { maxLength: 15, aria: { "aria-label": `${_("Grade")} ${i + 1}` } }));
  fields.GradeNames = { get: () => belts.map((e) => e.value.replaceAll(";", "").trim()).join(";"), set: (v) => { const n = v.split(";"); belts.forEach((e, i) => { e.value = n[i] ?? ""; }); } };

  const count = (v) => make("output", { textContent: v });
  const statistics = main.form(["Competitors:", count(now.people)], ["Weighted:", count(now.weighed)]);

  let shades = []; // all of them, also those that are not shown
  const wells = new Map(SHADES.flatMap(([t, from, n]) => Array.from({ length: n }, (_x, i) => [from + i, make("input", { type: "color", aria: { "aria-label": `${_(t)} ${i + 1}` }, oninput: (e) => { shades[from + i] = String(parseInt(e.target.value.slice(1), 16) || 1); } })])));
  fields.Colors = { get: () => shades.length ? shades.join(";") + ";" : "", set: (v) => { shades = v ? v.replace(/;$/, "").split(";") : []; for (const [i, e] of wells) e.value = hex(shades[i]); } };
  const colours = div("co", make("button", { type: "button", textContent: _("Initialize"), onclick: () => fields.Colors.set(now.standard) }), ...SHADES.flatMap(([t, from, n]) => [make("h4", { textContent: _(t) }), div("", ...Array.from({ length: n }, (_x, i) => wells.get(from + i)))]));

  for (const item in fields) fields[item].set(was[item] ?? "");
  // What a field makes of a value may be written in another way. Only what somebody changed counts.
  const first = Object.fromEntries(Object.keys(fields).map((item) => [item, fields[item].get()]));
  if (!fields.Date.get()) fields.Date.set(new Date().toLocaleDateString("sv"));
  main.dialog(_("Tournament properties"), tabs([["General", general], ["Initialize", begin], ["Rules", rules], ["Pool settings", pool], ["Team event", team], ["Default systems", div("wider", systems)], ["Grade names", div("belts", ...belts)], ["Statistics", statistics], ["Color", colours]]), async () => {
    const set = {};
    for (const item in fields) { // deviation D-140
      const v = fields[item].get(), old = base === was ? first[item] : base[item] ?? first[item];
      if (v !== old) set[item] = v;
    }
    const r = await main.ask("properties", { ...(system === null ? {} : { system }), set });
    if (!r.ok) return main.tell(r.error);
    if (r.said) main.toast(_(r.said));
    return "";
  });
}

/* the ages and weights */
const g3 = (className, ...all) => div(`g3 ${className}`, ...all.flatMap(([t, e]) => [make("label", { htmlFor: e.id = `a${++named}`, textContent: _(t) }), e]));
let named = 0;
const whole = (e) => parseInt(e.value, 10) || 0;

// A weight and its text. There is always an empty one at the end, as long as there is room (deviation D-139).
function weights(list) {
  const row = div("r");
  const add = (w) => {
    const g = number(w?.g ?? "", 9, _("Highest weight (g):")), t = main.input(w?.t ?? "", { maxLength: 12, aria: { "aria-label": _("Weight text:") } }), e = div("cw", g, t);
    g.oninput = () => { if (g.value && e === row.lastChild && row.children.length < 16) add(); };
    e.read = () => ({ g: whole(g), t: t.value.trim() });
    row.append(e);
  };
  for (const w of list) add(w);
  if (list.length < 16) add();
  return [row, () => [...row.children].map((e) => e.read()).filter((w) => w.g)];
}
// One age group. fixed: the age text cannot be changed.
function block(a, women, fixed = false) {
  const n = (v) => number(v ?? "", 3), name = main.input(a?.name ?? "", { maxLength: 21, readOnly: fixed }), age = number(a?.age ?? "", 4), layout = main.input(a?.layout ?? "", { maxLength: 7 });
  const match = n(a?.match), golden = n(a?.golden), rest = n(a?.rest), rep = n(a?.rep), [row, heavy] = weights(a?.weights ?? []);
  const pins = ["Ippon", "Waza-ari", "Yuko", "Koka"].map((t, i) => number(a?.pins[i] ?? "", 2, t)), options = [0, 1, 2, 3].map((i) => main.check((a?.options ?? 0) >> i & 1));
  const hold = g3("pins", ["Rep. time:", rep]);
  hold.prepend(make("span", { textContent: _("Pin times (IWYK):") }), div("four", ...pins));
  const e = div("age", g3("wide", ["Highest age:", age], ["Age text:", name], ["Layout:", layout]), g3("", ["Match time:", match], ["Golden Score:", golden], ["Rest time:", rest]), hold,
    div("we", div("n", make("span", { textContent: _("Highest weight (g):") }), make("span", { textContent: _("Weight text:") })), row, make("span", { textContent: _("Properties") }),
      div("o", ...options.map((x, i) => make("label", {}, x, String(i + 1))))));
  e.read = () => ({ name: name.value.trim(), women, age: whole(age), match: whole(match), golden: whole(golden), rest: whole(rest), rep: whole(rep), pins: pins.map(whole), layout: layout.value.trim(), options: options.reduce((s, x, i) => s | x.checked << i, 0), weights: heavy() });
  e.was = a ? { name: a.name, women } : null;
  e.before = JSON.stringify(e.read());
  return e;
}
// Only those that were changed are sent (deviation D-140).
const changed = (blocks) => blocks.map((e) => [e, e.read()]).filter(([e, a]) => JSON.stringify(a) !== e.before && (e.was || a.age)).map(([e, now]) => ({ was: e.was, now }));

// The window on top of the other one.
function over(title, inside, ok, ...buttons) {
  const top = $("over"), wrong = make("p", { role: "alert" });
  const done = async (act) => { const r = await act(); if (r.ok) top.close(); else wrong.textContent = main.tell(r.error); };
  top.replaceChildren(make("h1", { textContent: title }), div("classes", ...inside), wrong, div("act", ...buttons.map(([t, act]) => make("button", { type: "button", textContent: _(t), onclick: () => done(act) })),
    make("button", { type: "button", textContent: _("Cancel"), onclick: () => top.close() }), make("button", { type: "button", textContent: "OK", onclick: () => done(ok) })));
  if (!top.open) top.showModal();
}

const OPTIONS = [[0, ""], [13, "2017 Rules:"], [14, "2018 Rules:"], [15, "2025 Rules:"], [8, "Medal will be awarded \nonly if a contest was won:"], [9, "Seeded to fixed places:"], [11, "Use the first places only:"], [12, "Win in Golden Score gives 1 point"], [23, "Two pool bronzes:"], [32, "Use configuration 2:"]];
// All of them. rules is the year chosen in the window under this one, which is not saved yet.
export async function groups(system, rules) {
  const [all, files] = await Promise.all([read("classes"), system === undefined ? read("files") : null]);
  if (!all) return;
  system ??= files.system;
  const page = (women) => {
    const more = make("button", { type: "button", textContent: _("New age group"), onclick: () => { const e = block(null, women); more.before(e); e.querySelector("input").focus(); room(); } });
    const e = div("", ...all.ages.filter((a) => a.women === women).map((a) => block(a, women)), more), room = () => { more.hidden = e.querySelectorAll(".age").length >= 16; };
    room();
    return e;
  };
  const options = [0, 1, 2, 3].map((i) => {
    const v = +(all.options.split(";")[i] || 0), what = main.select(OPTIONS.map(([n, t]) => [n, t && _(t).replace(/\s*\n/g, " ")]), v >> 2), yes = main.select([[1, _("Yes")], [2, _("No")]], v & 3 || 2);
    what.setAttribute("aria-label", `${_("Properties")} ${i + 1}`);
    yes.setAttribute("aria-label", `${_("Yes")}/${_("No")} ${i + 1}`);
    return [div("op", make("span", { textContent: `${i + 1}.` }), what, yes), () => +what.value ? +what.value << 2 | +yes.value : 0];
  });
  const opts = () => options.map(([, get]) => get()).join(";"), before = opts();
  const men = page(false), women = page(true);
  over(_("Categories"), tabs([["Men", men], ["Women", women], ["Properties", div("", ...options.map(([e]) => e))]]),
    () => main.ask("classes", { changes: changed([...men.querySelectorAll(".age"), ...women.querySelectorAll(".age")]), ...(opts() === before ? {} : { options: opts() }) }),
    ["Reset to Defaults", () => main.ask("classes", { system, rules })]);
}
// The age group of one category.
export async function edit(c, then) {
  const all = await read(`classes?cat=${c.i}`);
  if (!all) return;
  const own = all.ages[all.at], was = own ? { name: own.name, women: own.women } : null, body = div("");
  const sex = main.select([["", _("Men")], ["1", _("Women")]], own?.women ? "1" : ""), from = main.select([["", ""], ...all.ages.map((a, i) => [i, `${a.name}${all.ages.some((b) => b !== a && b.name === a.name) ? ` ${_(a.women ? "Women" : "Men")}` : ""}`])], "");
  from.setAttribute("aria-label", _("Copy"));
  const fill = (a) => body.replaceChildren(block({ ...(a ?? { age: "", weights: [], pins: [] }), name: all.group }, false, true));
  fill(own ?? all.teams);
  const filled = () => ({ ...body.firstChild.read(), women: !!sex.value }), first = JSON.stringify(filled());
  over(c.name, [body, div("copy", make("label", { htmlFor: sex.id = "sex", textContent: _("Gender:") }), sex, from, make("button", { type: "button", textContent: _("Copy"), onclick: () => { const a = all.ages[from.value]; if (a) { fill(a); sex.value = a.women ? "1" : ""; } } }))],
    async () => {
      const r = own && JSON.stringify(filled()) === first || !own && !all.teams && JSON.stringify(filled()) === first ? { ok: true } : await main.ask("classes", { alone: true, changes: [{ was, now: filled() }] }); // deviation D-140
      if (r.ok && then) { // a category with teams: the window for more teams comes after this one
        if ($("box").open) { main.after(then); $("box").close(); } else setTimeout(then, 0);
      }
      return r;
    });
}

/* the colours */
export function paint(cats) {
  const e = make("input", { type: "color", value: cats[0].color });
  main.dialog(_("Color"), [main.form(["Color", e])], async () => {
    const r = await main.ask("paint", { list: cats.map((c) => c.i), color: e.value });
    return r.ok ? "" : main.tell(r.error);
  });
}
