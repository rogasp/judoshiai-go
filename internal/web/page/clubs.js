// SPDX-License-Identifier: GPL-3.0-or-later
// Follows menus.c and completion.c in judoshiai/, see NOTICE.
// How names, clubs and sheets are written, and the clubs to choose from.
const VERSION = new URL(import.meta.url).search;
const { make, _, load, settings } = await import("./common.js" + VERSION);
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
  main.dialog(_("Names, clubs and sheets"), [body, make("p", { textContent: _("It counts for the whole competition: every screen, the printouts, the clocks and the web pages.") })], async () => {
    const r = await change(is());
    return r.ok ? "" : main.tell(r.error);
  });
  show();
}
