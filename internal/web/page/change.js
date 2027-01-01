// SPDX-License-Identifier: GPL-3.0-or-later
// Follows etc/html/weight.html and etc/js/weight.js in JudoShiai, see NOTICE.
// deviation D-116: the tab Competitor on the page for the scale.
const { $, make, _, send, box, field, settings } = await import("./common.js" + new URL(import.meta.url).search);

const WRONG = { contact: "No answer from JudoShiai. Nothing may have been saved: look for the competitor again.", nobody: "Nobody found", name: "Type a last name",
  unsure: "Sent, but JudoShiai has something else. Look for the competitor again." };
const GRADES = ["?", "6. kyu", "5. kyu", "4. kyu", "3. kyu", "2. kyu", "1. kyu", ...Array.from({ length: 9 }, (_x, i) => `${i + 1}. dan`)];
const NUMBERS = new Set(["birthYear", "belt", "seeding", "clubSeeding", "gender", "control"]);
let station = "", index = 0, before = null, busy = false, looked = 0;

export function start(id) {
  station = id;
  $("t-weight").onclick = () => show(false);
  $("t-change").onclick = () => show(true);
  $("c-find").onsubmit = (e) => { e.preventDefault(); const id = $("c-id").value.trim(); if (id) { $("c-id").value = ""; open({ id }); } };
  $("c-look").onsubmit = (e) => { e.preventDefault(); look(); };
  $("c-new").onclick = () => edit(null);
  $("c-form").onsubmit = (e) => { e.preventDefault(); save(); };
}

export function speak() {
  const on = !!settings.edit;
  $("tabs").hidden = !on;
  if (!on) show(false);
  for (const [id, text] of Object.entries({ "t-weight": "Weight", "t-change": "Competitor", "l-c-id": "ID:", "l-c-name": "Last Name:", "c-new": "New Competitor" })) $(id).textContent = _(text);
  if (!$("c-form").hidden && !busy) $("c-ok").textContent = _("OK");
}
function show(change) {
  $("weighing").hidden = change;
  $("changing").hidden = !change;
  $("t-weight").setAttribute("aria-selected", String(!change));
  $("t-change").setAttribute("aria-selected", String(change));
  (change ? $("c-id") : $("id")).focus();
}
const say = (text, good = false) => { $("c-say").textContent = text; $("c-say").className = good ? "good" : ""; };

// ask sends, and asks for the password when it is needed. It is given once for each screen.
async function ask(path, body, then) {
  const r = await send(path, { station, ...body }).catch(() => ({ ok: false, error: "contact" }));
  if (r.ok) return then(r);
  if (r.error !== "closed") return say(_(WRONG[r.error] ?? "ERROR"));
  const [word, row] = field(_("Password:"), { type: "password" });
  box(_("Password"), [row], async () => {
    if (!(await send("unlock", { station, password: word.value })).ok) return _("Wrong password!");
    setTimeout(() => ask(path, body, then));
    return "";
  });
}
function look() {
  const name = $("c-name").value.trim(), n = ++looked;
  say("");
  if (!name) return $("c-hits").replaceChildren();
  return ask("people", { name }, ({ hits }) => {
    if (n !== looked) return;
    $("c-hits").replaceChildren(...(hits.length ? hits.map((h) => make("button", { type: "button", onclick: () => { $("c-hits").replaceChildren(); $("c-name").value = ""; open({ index: h.index }); } },
      make("b", { textContent: h.last }), `, ${h.rest}, ${h.club}${h.category ? `, ${h.category}` : ""}`)) : [make("p", { textContent: _("Nobody found") })]));
    if (hits.length === 8) $("c-hits").append(make("p", { textContent: _("At most eight are shown. Type more letters.") }));
  });
}
const open = (who) => ask("competitor", who, (f) => { say(""); edit(f); });

let f = {};
function edit(who) {
  index = who?.index ?? 0;
  const is = who?.is ?? { last: "", first: "", birthYear: 0, belt: 0, club: "", country: "", regCategory: "", weight: "0", seeding: 0, clubSeeding: 0, id: "", coachID: "", gender: 0, control: 0, hansokuMake: false, comment: "" };
  const input = (value, props = {}) => make("input", { value, autocomplete: "off", ...props }), num = { inputMode: "numeric" };
  const select = (all, value) => { const e = make("select", {}, ...all.map((t, i) => make("option", { value: i, textContent: t }))); e.value = String(value); return e; };
  const grades = [...GRADES];
  if (who?.beltName) grades[is.belt] = who.beltName; // the competition may have names of its own
  // deviation D-116: as long as there is room for in the message. JudoShiai cuts without a word.
  f = { last: input(is.last, { maxLength: 31 }), first: input(is.first, { maxLength: 31 }), birthYear: input(is.birthYear || "", num), belt: select(grades, is.belt), club: input(is.club, { maxLength: 31 }), country: input(is.country, { maxLength: 19 }),
    regCategory: input(is.regCategory, { maxLength: 19 }), weight: input(is.weight, { inputMode: "decimal" }), seeding: select([_("No seeding"), ..."12345678"], is.seeding), clubSeeding: input(is.clubSeeding || "", num),
    id: input(is.id, { maxLength: 19 }), coachID: input(is.coachID, { maxLength: 19 }), gender: select(["?", _("Male"), _("Female")], is.gender), control: select(["?", _("OK"), _("NOK")], is.control),
    hansokuMake: make("input", { type: "checkbox", checked: is.hansokuMake }), comment: input(is.comment, { maxLength: 19 }) };
  const words = { last: "Last Name:", first: "First Name:", birthYear: "Year of Birth:", belt: "Grade:", club: "Club:", country: "Country:", regCategory: "Reg. Category:", weight: "Weight:", seeding: "Seeding:", clubSeeding: "Club Seeding:", id: "Id:", coachID: "Coach Id:",
    gender: "Gender:", control: "Control:", hansokuMake: "Hansoku-make:", comment: "Comment:" };
  const row = ([k, e]) => make("label", {}, make("span", { textContent: _(words[k]) }), e);
  const rows = Object.entries(f).map(row);
  rows.splice(7, 0, make("p", {}, make("span", { textContent: _("Category:") }), make("output", { textContent: who?.category ?? "" })));
  $("c-fields").replaceChildren(...rows);
  before = value();
  $("c-form").hidden = false;
  $("c-ok").textContent = _("OK");
  f.last.focus();
}
const value = () => Object.fromEntries(Object.entries(f).map(([k, e]) => [k, e.type === "checkbox" ? e.checked : NUMBERS.has(k) ? parseInt(e.value, 10) || 0 : e.value.trim()]));
async function save() {
  if (busy) return;
  const now = value(), isNew = !index;
  if (!now.last) { say(_("Type a last name")); f.last.focus(); return; }
  // Only what was changed: someone may be weighed meanwhile.
  const change = Object.fromEntries(Object.entries(now).filter(([k, v]) => isNew || v !== before[k]));
  busy = $("c-ok").disabled = true;
  say(_("Wait..."));
  try {
    await ask("save", { index, change }, (r) => {
      $("c-form").hidden = true;
      index = 0;
      say(`${now.first} ${now.last} ${_("saved")}`.trim() + (r.category ? ` (${r.category})` : ""), true);
      $("c-id").focus();
    });
  } finally { busy = $("c-ok").disabled = false; }
}
