// SPDX-License-Identifier: GPL-3.0-or-later
// Follows menuacts.c, db-validate.c and log.c in judoshiai/, see NOTICE.
// The backups, the database check and the log.
const common = await import("./common.js" + new URL(import.meta.url).search), clubs = await import("./clubs.js" + new URL(import.meta.url).search);
const { $, make, _ } = common;

let main;
export const start = (o) => { main = o; };

const read = (path) => fetch(`main/${path}`).then((r) => r.json());
const div = (className, ...inside) => make("div", { className }, ...inside);
const clock = (seconds) => new Date(seconds * 1000).toLocaleTimeString("sv");

/* the backups */
const size = (bytes) => bytes >= 1e10 ? `${Math.round(bytes / 1e9)} GB` : bytes >= 1e9 ? `${(bytes / 1e9).toFixed(1).replace(".", ",")} GB` : `${Math.round(bytes / 1e6)} MB`;
const NAMES = { Documents: "Documents", Desktop: "Desktop" };
export const why = (bad) => `${_("Cannot save the backup.")} ${_(bad)}`;
let now = null; // what the open window does when something is new
export const news = () => now?.();

export async function backup() {
  const first = await read("backup");
  let state = first.state;
  const how = div("how"), on = main.input("", { type: "checkbox" });
  on.checked = state.on || first.here && !state.dir;
  const box = (kind, head, text) => { how.className = `how ${kind}`; how.replaceChildren(make("b", { textContent: head }), make("span", { textContent: text })); };
  const path = main.input(state.dir, { spellcheck: false, disabled: !first.here });
  const tellIt = () => {
    if (first.trial) return box("", _("Not in the trial"), _("This is a trial with made-up athletes. Nothing is saved."));
    if (!on.checked) return box("off", _("The backups are off"), _("The program then only saves a copy when the competition is opened."));
    if (!state.on || path.value !== state.dir) return first.here ? box("", _("Ready"), _("The first copy is saved when you press OK.")) : box("off", _("The backups are off"), _("The program then only saves a copy when the competition is opened."));
    const last = state.last ? `${_("The last copy was saved")} ${clock(state.last)}.` : _("No copy has been saved since the program started.");
    if (state.error) return box("off", _("Cannot save the backup"), `${_(state.error)} ${last} ${_("It is tried again by itself.")}`);
    return box("", state.last ? `${_("The last copy")} ${clock(state.last)}` : _("The backups are on"), `${state.file ? `${state.file}. ` : ""}${_("The latest 15 are in the folder.")}`);
  };
  const list = div("dirs"), body = div("bak", main.form(["Folder:", path]));
  let asked = 0;
  async function look(at) {
    const n = ++asked, r = await read(`folders?at=${encodeURIComponent(at)}`).catch(() => ({ error: "No contact" }));
    if (n !== asked) return;
    const rows = r.list ?? [], row = (icon, text, more, act, chosen) => make("button", { type: "button", onclick: act, aria: { pressed: String(!!chosen) } }, make("span", { textContent: icon, ariaHidden: "true" }), make("span", { textContent: text }), make("small", { textContent: more }));
    const go = (to) => { path.value = to; tellIt(); look(to); };
    list.replaceChildren(...(r.error ? [make("p", { textContent: main.tell(r.error) })] : []),
      ...(at ? [row("↰", _("Up"), "", () => r.up ? go(r.up) : look(""))] : []),
      ...rows.map((f) => row(f.stick ? "💾" : "📁", f.stick ? `${_("Memory stick")} (${f.path})` : NAMES[f.name] && !at ? `${_(f.name)} (${f.path})` : f.name, f.free >= 0 ? `${size(f.free)} ${_("free")}` : "", () => go(f.path))),
      ...(!r.error && !rows.length ? [make("p", { textContent: _("There are no folders in it.") })] : []));
    list.scrollTop = 0;
  }
  if (first.here) {
    body.append(list, make("label", { className: "sw one" }, on, make("span", { textContent: _("Do Backup") })));
    look(state.dir);
  } else if (!first.trial) body.append(make("p", { textContent: _("The folder is on the computer that runs the program, and can only be chosen there.") }));
  body.append(how);
  path.onchange = () => { tellIt(); look(path.value); };
  path.oninput = tellIt;
  on.onchange = tellIt;
  tellIt();
  main.dialog(_("Tournament Backup"), [body], first.here ? async () => {
    if (!on.checked && !state.on) return "";
    if (on.checked && state.on && path.value === state.dir) return "";
    if (on.checked && !path.value.trim()) return _("Choose a folder");
    const r = await main.ask("backup", { dir: path.value.trim(), on: on.checked });
    if (!r.ok) return main.tell(r.error);
    main.toast(on.checked ? _("The backups are on") : _("The backups are off"));
    return "";
  } : null);
  now = async () => { state = (await read("backup")).state; tellIt(); };
  $("box").addEventListener("close", () => { now = null; }, { once: true });
}

/* the check */
const phrase = (p) => typeof p === "string" ? p : fill(p);
function fill({ t, a = [] }) {
  const words = a.map(phrase);
  return _(t).replaceAll("%s", () => words.shift() ?? "");
}
export async function check() {
  main.dialog(_("Database Validation"), [make("p", { textContent: _("Wait...") })]);
  const found = await read("check").catch(() => ({ error: "No contact" }));
  if (!$("box").open) return;
  if (!found || found.error) return main.dialog(_("Database Validation"), [make("p", { textContent: main.tell(found?.error ?? "No competition is open") })]);
  const row = (r) => {
    const text = fill(r), who = main.extra().check ? (r.who ?? []).filter((i) => main.person(i)) : [];
    if (!who.length) return make("p", { className: r.red ? "red" : "", textContent: text });
    if (who.length === 1) return make("button", { type: "button", className: r.red ? "red" : "", textContent: text, onclick: () => main.edit(who[0]) }); // deviation D-150
    return div(r.red ? "two red" : "two", make("p", { textContent: text }), ...who.slice(0, 12).map((i) => { const p = main.person(i); return make("button", { type: "button", textContent: `${p.last} ${p.first}`, onclick: () => main.edit(i) }); }));
  };
  main.dialog(_("Database Validation"), [div("chk", ...found.parts.flatMap((p) => [make("h4", { textContent: _(p.title) }), ...p.rows.map(row)]),
    make("h4", { textContent: `* ${found.n === 1 ? _("One warning.") : _("%d warnings.").replace("%d", found.n)} *` }))]);
}

/* the log of everything (deviation D-149) */
const KINDS = ["Tournament", "Competitor", "Weight", "Category", "Drawing", "Result", "Order", "Judogi", "Settings", "Error"];
const filter = { q: "", app: "", mat: "", kind: "", by: 0, down: true };
const SHOWN = 300;
let all = [], gen = "0", most = SHOWN, view = null;

async function fetchAll() {
  const r = await read(`changes?gen=${gen}&n=${gen === "0" ? 0 : all.seen ?? 0}`).catch(() => null);
  if (!r) return;
  const start = r.gen !== gen;
  if (start) all = [];
  all.push(...r.list);
  all.seen = r.n;
  gen = r.gen;
}
const app = (e) => _(e.app.replace(/^Judo(Weight|Timer|Judogi)$/, (w) => ({ JudoWeight: "Scale", JudoTimer: "Clock", JudoJudogi: "Judogi control" })[w]));
const program = (e) => /^Judo(Weight|Timer|Judogi)$/.test(e.app) ? `${app(e)} (${e.app})` : app(e);
const where = (e) => e.app === "Another program" ? "" : e.from || _("The computer in the hall");
const when = (e) => new Date(e.at).toLocaleString("sv");
const bare = (text) => text.replace(/:$/, "").replace(/\s*\n/g, " ");
// JudoShiai has some of the words with a colon only.
const named = (t) => _(t) !== t ? _(t) : bare(_(`${t}:`));
const LONG = ["Colors", "Color", "CatOpts", "GradeNames"]; // nothing to read for anyone
const word = (e, t) => e.what === "System" ? common.system(main.systems().find((s) => String(s.n) === t) ?? { name: t, table: 1 })
  : e.kind === "Settings" && main.ticks.has(e.what) ? _(t === "1" ? "Yes" : t === "0" ? "No" : t) : ["on", "off", "Yes", "No", "Male", "Female", "changed"].includes(t) ? _(t) : t;
const whatOf = (e) => !e.what ? "" : e.kind === "Settings" && main.titles[e.what] ? bare(_(main.titles[e.what])) : named(e.what);
function told(e) {
  const about = [e.name, e.about === "Extra functions" ? _(e.about) : e.about].filter(Boolean).join(", "), what = whatOf(e);
  return about && what ? `${about}: ${what}` : about || what;
}
const change = (e) => LONG.includes(e.what) ? _("changed") : e.was || e.now ? `${e.was ? word(e, e.was) : "–"} → ${e.now ? word(e, e.now) : "–"}` : "";
const plain = (e) => e.text ??= `${when(e)} ${program(e)} ${where(e)} ${e.mat ?? ""} ${_(e.kind)} ${told(e)} ${change(e)}`.toLowerCase();
const KEYS = [(e) => e.at, (e) => program(e) + where(e), (e) => e.mat ?? 0, told];

export async function showLog(still) {
  if (!main.extra().log) { view = null; return false; }
  await fetchAll();
  if (!still()) return true;
  if (!view) view = logView();
  if (!view.top.isConnected) $("body").replaceChildren(view.top, view.table, view.rest);
  view.fill();
  return true;
}
export const language = () => { view = null; for (const e of all) delete e.text; };
function logView() {
  const body = make("tbody"), count = make("output"), rest = make("button", { type: "button", className: "rest", onclick: () => { most += SHOWN; fill(); } });
  const q = main.input(filter.q, { type: "search", placeholder: _("Search name, category, club, screen"), oninput: () => { filter.q = q.value; most = SHOWN; fill(); } });
  q.setAttribute("aria-label", q.placeholder);
  const pick = (k, title) => { const e = make("select", { onchange: () => { filter[k] = e.value; most = SHOWN; fill(); } }); e.setAttribute("aria-label", _(title)); e.title_ = title; return e; };
  const apps = pick("app", "All programs"), mats = pick("mat", "All mats"), kinds = pick("kind", "All events");
  const options = (e, k, list) => {
    const want = ["", ...list.map(([v]) => v)].join("|");
    if (e.dataset.has !== want) e.replaceChildren(make("option", { value: "", textContent: _(e.title_) }), ...list.map(([v, t]) => make("option", { value: v, textContent: t })));
    e.dataset.has = want;
    e.value = filter[k];
  };
  const heads = ["Time", "Source", "Tatami", "Change"].map((t, i) => make("button", { type: "button", textContent: _(t), onclick: () => { filter.down = filter.by === i ? !filter.down : i === 0; filter.by = i; fill(); } }));
  const none = make("button", { type: "button", textContent: _("Show all"), onclick: () => { Object.assign(filter, { q: "", app: "", mat: "", kind: "" }); q.value = ""; most = SHOWN; fill(); } });
  function fill() {
    options(apps, "app", [...new Set(all.map(app))].sort().map((a) => [a, a]));
    options(mats, "mat", [...new Set(all.map((e) => e.mat).filter(Boolean))].sort((a, b) => a - b).map((m) => [String(m), `${_("Tatami")} ${clubs.mat(m)}`]));
    options(kinds, "kind", KINDS.filter((k) => all.some((e) => e.kind === k)).map((k) => [k, _(k)]));
    const words = filter.q.toLowerCase().split(/\s+/).filter(Boolean), key = KEYS[filter.by], way = filter.down ? -1 : 1;
    const rows = all.map((e, i) => [e, i]).filter(([e]) => (!filter.app || app(e) === filter.app) && (!filter.mat || String(e.mat ?? "") === filter.mat) && (!filter.kind || e.kind === filter.kind) && words.every((w) => plain(e).includes(w)))
      .sort(([a, i], [b, j]) => { const x = key(a), y = key(b); return (typeof x === "number" ? x - y : x.localeCompare(y)) * way || (i - j) * (filter.by ? -1 : way); });
    heads.forEach((b, i) => { b.parentElement?.setAttribute("aria-sort", filter.by !== i ? "none" : filter.down ? "descending" : "ascending"); });
    count.textContent = rows.length === all.length ? `${all.length} ${_("changes")}` : `${rows.length} ${_("of")} ${all.length} ${_("changes")}`;
    none.hidden = !(filter.q || filter.app || filter.mat || filter.kind);
    rest.hidden = rows.length <= most;
    rest.textContent = `${_("Show more")} (${rows.length - most})`;
    body.replaceChildren(...rows.slice(0, most).map(([e]) => {
      const tr = make("tr", {}, make("td", { textContent: when(e) }), make("td", {}, program(e), make("small", { textContent: where(e) })), make("td", { textContent: e.mat ? clubs.mat(e.mat) : "" }),
        make("td", {}, make("span", { className: "kind", textContent: _(e.kind) }), `${told(e)} `, ...(change(e) ? [make("b", { textContent: change(e) })] : [])));
      if (e.kind === "Error") tr.dataset.class = 3;
      return tr;
    }));
  }
  const table = make("table", { className: "log all" }, make("thead", {}, make("tr", {}, ...heads.map((b) => make("th", {}, b)))), body);
  return { top: div("logbar", q, apps, mats, kinds, none, count), table, rest, fill };
}
