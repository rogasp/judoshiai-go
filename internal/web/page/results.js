// SPDX-License-Identifier: GPL-3.0-or-later
// Follows print.c and write-results.c in judoshiai/, see NOTICE.
// The windows for what goes on paper and into files.
const common = await import("./common.js" + new URL(import.meta.url).search);
const { make, _ } = common;

let main;
export const start = (o) => { main = o; };

const safe = (name) => name.replace(/[^\p{L}\p{N}+_. -]/gu, "");
const address = (path, q) => `main/${path}?${new URLSearchParams(q)}`;
const look = () => ({ lang: common.lang.code, grade: main.belts() ? 1 : 0 });
function keep(href) {
  const a = make("a", { href, download: "" });
  document.body.append(a);
  a.click();
  a.remove();
}
// deviation D-68: the browser's own window for printing, in a new tab
function out(q, pdf) {
  const href = address("print", { ...look(), ...q, ...(pdf ? { as: "pdf" } : {}) });
  if (pdf) return keep(href);
  if (!open(href, "_blank")) main.toast(_("The browser stopped the new window. Allow it and try again."));
}
// Those that are printed get a P in the list, but not when everything is.
export function sheets(kind, cats, pdf = false) {
  const names = { sheets: "", weigh: _("Weight"), medal: _("Medals") };
  out({ kind, list: cats.map((c) => c.i).join(), name: cats.length === 1 ? safe(`${cats[0].name} ${names[kind]}`).trim() : names[kind] || _("Sheets") }, pdf);
  main.ask("printed", { list: cats.map((c) => c.i) });
}
export const all = (pdf) => out({ kind: "sheets", name: "all" }, pdf);
export async function drawAndPrint(cats) {
  const tab = open("", "_blank"); // before the answer: later the browser would stop it
  await main.drawing(cats.map((c) => c.i));
  const href = address("print", { ...look(), kind: "sheets", list: cats.map((c) => c.i).join() });
  if (tab) tab.location = new URL(href, location.href); else main.toast(_("The browser stopped the new window. Allow it and try again."));
  main.ask("printed", { list: cats.map((c) => c.i) });
}

const tick = (text, on = false, disabled = false) => {
  const e = make("input", { type: "checkbox", checked: on, disabled });
  return [e, make("label", { className: "sw one" }, e, make("span", { textContent: _(text) }))];
};
const radio = (name, texts, at = 0) => {
  const all = texts.map(([text, disabled], i) => make("input", { type: "radio", name, checked: i === at, disabled: !!disabled }));
  return [() => all.findIndex((e) => e.checked), make("div", { className: "radio" }, ...texts.map(([text], i) => make("label", {}, all[i], ` ${_(text)}`)))];
};
const row = (label, e) => [make("span", { textContent: _(label) }), e];
let plan = { to: 0, landscape: true, compressed: false, step: 30 }, card = { to: 0, one: false, size: "Auto", landscape: false };

export function schedule(time) {
  const [to, ways] = radio("to", [["Printer"], ["PDF"]], plan.to);
  const from = main.input(time), step = main.input(plan.step, { type: "number", min: 5, max: 180 }), [wide, wideRow] = tick("Landscape", plan.landscape), [tight, tightRow] = tick("Compressed timeline", plan.compressed);
  main.dialog(_("Print Schedule"), [make("div", { className: "f" }, ...row("Print To:", ways)), main.form(["Start time:", from], ["Resolution (min):", step]), wideRow, tightRow], () => {
    plan = { to: to(), landscape: wide.checked, compressed: tight.checked, step: parseInt(step.value, 10) || 30 };
    out({ kind: "schedule", name: _("Schedule"), start: from.value, step: plan.step, compressed: tight.checked ? 1 : 0, portrait: wide.checked ? 0 : 1 }, plan.to);
    return "";
  });
}

const SIZES = ["Auto", "A4", "A5", "A6", "A7", "A8", "US Legal", "US Letter", "5×7", "6×9 Envelope", "8×10 Envelope"];
export function cards(people) {
  const [, layout] = radio("layout", [["Default"], ["Template", true]]), [to, ways] = radio("to", [["Printer"], ["PDF"]], card.to);
  const [one, oneRow] = tick("One Card Per Page", card.one), size = main.select(SIZES.map((s) => [s, s]), card.size), [wide, wideRow] = tick("Landscape", card.landscape);
  size.setAttribute("aria-label", _("Page Size"));
  main.dialog(_("Print Accreditation Cards"), [make("div", { className: "f" }, ...row("Layout:", layout), ...row("Print To:", ways)), oneRow, make("p", {}, size), wideRow], () => {
    card = { to: to(), one: one.checked, size: size.value, landscape: wide.checked };
    out({ kind: "cards", name: _("Accreditation cards"), list: people.join(), size: card.size, one: card.one ? 1 : 0, landscape: card.landscape ? 1 : 0 }, card.to);
    return "";
  });
}

export function matches(name) {
  const all = [["not", "Print Not Started Categories"], ["started", "Print Started Categories"], ["finished", "Print Finished Categories"], ["unmatched", "Print Unmatched"], ["result", "Print Result"], ["score", "Print IWYKS"], ["comment", "Print Comment"]].map(([k, t]) => [k, ...tick(t)]);
  const file = main.input(safe(name));
  main.dialog(_("Match File"), [main.form(["Name:", file]), ...all.map(([, , r]) => r)], () => {
    keep(address("matches.csv", { ...look(), name: file.value, ...Object.fromEntries(all.map(([k, e]) => [k, e.checked ? 1 : 0])) }));
    return "";
  });
}

/* the web pages */

const visit = () => open("main/results/index.html", "_blank", "noopener");
const problem = (e) => { const [text, about] = String(e || "Not saved").split("|"); return _(text) + (about ? ` ${about}` : ""); };
const later = (title, text) => setTimeout(() => main.dialog(title, [make("p", { textContent: text })], null, [_("Open"), visit]), 60);
const where = (s) => s.made.split(/[\\/]/).slice(-2).join("/");

export async function site() {
  const now = await fetch("main/site").then((r) => r.json());
  const title = _("Print All (Web And PDF)"), [stat, statRow] = tick("Create Statistics"), [auto, autoRow] = tick("Automatic Web Page Update", now.state.auto);
  const folder = main.input(now.state.made || now.state.dir, { readOnly: !now.here }), links = [0, 1].map((i) => now.links[i] || { name: "", href: "", embed: false, window: false });
  const cell = (text) => make("span", { textContent: text });
  const rows = links.map((l, i) => {
    const name = main.input(l.name, { ariaLabel: `${_("Name")} ${i + 1}` }), href = main.input(l.href, { ariaLabel: `${_("Link")} ${i + 1}`, inputMode: "url" });
    const embed = make("input", { type: "checkbox", checked: l.embed }), wide = make("input", { type: "checkbox", checked: l.window });
    return [() => ({ name: name.value.trim(), href: href.value.trim(), embed: embed.checked, window: wide.checked }),
      [name, href, make("label", {}, embed, ` ${_("Embed")}`), make("label", {}, wide, ` ${_("New Window")}`)]];
  });
  const grid = make("div", { className: "links" }, cell(_("Name")), cell(_("Link")), cell(""), cell(""), cell(_("Current time")), cell("https://time.is/"), cell(`(${_("Example")})`), cell(""), ...rows.flatMap(([, e]) => e));
  main.dialog(title, [main.form(["Folder:", folder]), ...(now.here ? [] : [make("p", { className: "hint", textContent: _("The folder is on the computer that runs the program, and can only be changed there.") })]), statRow, autoRow,
    make("b", { textContent: _("Extra Links:") }), grid], async () => {
    const moved = now.here && folder.value.trim() !== now.state.dir ? folder.value.trim() : "";
    main.toast(_("Writing the pages..."));
    const r = await main.ask("site", { statistics: stat.checked, auto: auto.checked, links: rows.map(([read]) => read()), dir: moved, lang: common.lang.code, grade: main.belts() });
    if (r.error) return problem(r.error);
    later(title, `${r.files} ${_("files are written to the folder")} ${now.here ? r.made : where(r)}.` + (r.auto ? ` ${_("They are written again when something changes.")}` : ""));
    return "";
  });
}

export async function limits() {
  const now = await fetch("main/site").then((r) => r.json());
  const age = (n) => main.input(n || "", { type: "number", min: 0, max: 120 });
  const category = age(now.limits.category), name = age(now.limits.name);
  main.dialog("General Data Protection Regulation", [main.form(["Hide category if age less than", category], ["Hide name if age less than", name])], async () => {
    const r = await main.ask("limits", { category: parseInt(category.value, 10) || 0, name: parseInt(name.value, 10) || 0 });
    if (r.error) return problem(r.error);
    const text = `${r.categories} ${_("categories and")} ${r.names} ${_("more names are hidden on the web pages. Sheets printed on paper are not changed.")}`;
    if (r.state.made) later("GDPR", text);
    else {
      const old = r.state.old ? [make("p", { className: "miss", textContent: _("The web pages from before are still in the folder and have not been changed. Choose Print All (Web And PDF) again.") })] : [];
      setTimeout(() => main.dialog("GDPR", [...old, make("p", { textContent: text })]), 60);
    }
    return "";
  });
}
