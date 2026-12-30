// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judoweight/main.c and menus.c in JudoShiai, Copyright 2006-2023 Hannu Jokinen.
const { $, store, make, _, send, lamp, listen, setMenus, notYet, box, field, speakFirst, settings, load, follow, node, ownAddresses, about } = await import("./common.js" + new URL(import.meta.url).search);

// One station per tab. A reload keeps it, and with it the athlete on the screen.
let station = store(sessionStorage, "station");
if (!station) {
  station = [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, "0")).join("");
  store(sessionStorage, "station", station);
}

let view = null, serial = null, autoSend = store(localStorage, "autosend") === "1";

/* what the station says */
const light = (is) => lamp(is, view?.waiting ?? 0);
function show(v) {
  const scaled = view !== null && v.scale !== view.scale;
  view = v;
  light(v.light);
  document.body.classList.toggle("busy", v.busy);
  $("name").textContent = v.name;
  $("scale").textContent = v.scale;
  if (v.serial !== serial) { // another athlete: never write over what is being typed otherwise
    const first = serial === null;
    serial = v.serial;
    $("weight").value = v.weight;
    $("real").textContent = v.real;
    $("control").value = String(v.control);
    if (v.name !== "?") { $("weight").focus(); $("weight").select(); } else if (!first && !v.busy) $("id").focus();
  }
  hits();
  answer();
  if (scaled && autoSend) { fromScale(); $("ok").focus(); }
}
function answer() {
  const a = view?.answer;
  $("answer").hidden = !a;
  $("checked").className = a?.control ? "is" : "";
  $("checked").dataset.is = a?.control ?? 0;
  $("checked").textContent = !a ? "" : ["", "OK", _("NOK")][a.control] || _("WARNING: NO CONTROL");
  if (!a) return;
  $("a-name").textContent = a.name;
  $("a-club").textContent = a.club;
  $("a-weight").textContent = `${a.weight} kg`;
  $("a-cat").textContent = a.category;
  $("a-cat").classList.toggle("moved", a.moved);
}

/* the form */
$("find").addEventListener("submit", async (e) => {
  e.preventDefault();
  if (at >= 0) return pick(list[at]);
  const id = $("id").value.trim();
  if (!id) return;
  if (await send("enter", { station, id }).then((r) => r.ok, () => false)) $("id").value = "";
  else light("down");
});

/* search by last name, when it is turned on */
let list = [], at = -1, wait = 0;
const typed = () => (settings.search && /^\p{L}{2}/u.test($("id").value.trim()) ? $("id").value.trim() : "");
function hits() {
  const f = view?.found, now = typed();
  // Fifteen bytes are all JudoShiai looks at: a longer name starts with what was searched for.
  const fits = now && f && now.startsWith(f.name) && (now === f.name || new TextEncoder().encode(f.name).length > 12);
  list = fits ? f.hits : [];
  if (at >= list.length) at = -1;
  const rows = list.map((h, i) => make("li", { aria: { role: "option", "aria-selected": String(i === at) }, onclick: () => pick(h) },
    make("span", {}, make("b", { textContent: h.last }), `, ${h.rest}`), make("span", { textContent: h.club }), make("span", { className: "k", textContent: h.category })));
  if (fits && (f.full || !list.length)) rows.push(make("li", { className: "more", textContent: _(list.length ? "At most eight are shown. Type more letters." : "Nobody found") }));
  $("hits").replaceChildren(...rows);
  $("hits").hidden = !rows.length;
}
async function pick(h) {
  if (await send("pick", { station, index: h.index }).then((r) => r.sent, () => false)) { $("id").value = ""; hits(); }
  else light("down");
}
$("id").addEventListener("input", () => {
  at = -1;
  clearTimeout(wait);
  hits();
  if (typed()) wait = setTimeout(() => send("search", { station, name: typed() }).catch(() => light("down")), 150);
});
$("id").addEventListener("keydown", (e) => {
  if (!list.length) return;
  if (e.key === "ArrowDown") at = (at + 1) % list.length;
  else if (e.key === "ArrowUp") at = (Math.max(at, 0) - 1 + list.length) % list.length;
  else if (e.key === "Escape") { $("hits").hidden = true; list = []; at = -1; return; }
  else return;
  e.preventDefault();
  hits();
});
let asked = 0;
async function real() {
  const n = ++asked;
  const r = await send("real", { weight: $("weight").value }).catch(() => ({}));
  if (n === asked && r.real !== undefined) $("real").textContent = r.real;
}
function fromScale() {
  $("weight").value = $("scale").textContent;
  real();
}
$("weight").addEventListener("input", real);
$("weigh").addEventListener("submit", (e) => e.preventDefault()); // Enter in the weight does nothing, as in JudoWeight
$("scale").addEventListener("click", fromScale);
$("ok").addEventListener("click", async () => {
  ++asked;
  const r = await send("ok", { station, weight: $("weight").value, control: Number($("control").value) }).catch(() => null);
  if (!r) light("down"); // what was typed stays on the screen
  else if (r.sent) $("id").focus();
});

/* menus */
setMenus({
  pref: () => [
    [_("Communication node"), node], [_("Own IP addresses"), ownAddresses],
    [_("Scale Serial Interface") + "...", () => notYet(_("Scale Serial Interface"))], [_("Scale Correction Table") + "...", correction], null,
    [_("No manual edit"), manual, settings.noManual], [_("Automatic send"), () => { autoSend = !autoSend; store(localStorage, "autosend", autoSend ? "1" : "0"); }, autoSend],
    [_("Password"), password], null,
    [_("Print label"), () => notYet(_("Print label")), false], [_("No margins"), () => notYet(_("No margins")), false],
    [_("Fit page"), () => notYet(_("Fit page")), false], [_("SVG Templates"), () => notYet(_("SVG Templates"))], null,
    [_("Extra functions") + "...", extras],
  ],
  help: () => [
    [_("Manual"), () => box(_("Manual"), [make("p", { textContent: "ID, Enter, weight, OK." })])],
    [_("About"), () => about("JudoWeight")],
  ],
});
async function correction() {
  await load();
  const [used, row] = field(_("In Use"), { type: "checkbox", checked: settings.used });
  const cells = settings.rows.map((r, i) => ["real", "display"].map((k) => make("input", { value: r[k], inputMode: "decimal", autocomplete: "off", aria: { "aria-label": `${k} ${i + 1}` } })));
  const table = make("div", { className: "cal" }, ...[_("Real"), _("Display"), _("Error")].map((t) => make("span", { textContent: t })),
    ...cells.flatMap((c, i) => [...c, make("span", { textContent: settings.rows[i].error })]));
  box(_("Scale Correction"), [row, table], async () => {
    const r = await send("correction", { used: used.checked, rows: cells.map(([a, b]) => ({ real: a.value, display: b.value })) });
    if (!r.ok) return _("ERROR");
    if ($("weight").value && $("weight").value !== "?") real();
    return "";
  });
}
async function manual() {
  const off = !settings.noManual;
  const change = async (word) => {
    const r = await send("manual", { off, password: word });
    if (!r.ok) return _("Wrong password!");
    await load();
    limits();
    return "";
  };
  if (!settings.password) return change("");
  const [word, row] = field(_("Password:"), { type: "password" });
  box(_("Password"), [row], () => change(word.value));
}
function password() {
  const [old, a] = field(_("Old Password:"), { type: "password" }), [next, b] = field(_("New Password:"), { type: "password" });
  box(_("Password"), [a, b], async () => ((await send("password", { old: old.value, new: next.value })).ok ? "" : _("Wrong password!")));
}
async function extras() {
  await load();
  const on = make("input", { type: "checkbox", checked: settings.search });
  const say = make("p"), tell = () => { say.textContent = _(on.checked ? "Extra functions are on." : "Nothing extra is on: just like JudoShiai."); };
  on.onchange = tell;
  tell();
  const [word, row] = field(_("Password:"), { type: "password" });
  box(_("Extra functions"), [say, make("label", { className: "sw" }, on, make("b", { textContent: _("Search by last name") }),
    make("small", { textContent: _("Type the start of the last name in the ID field and choose in the list.") })), ...(settings.password ? [row] : [])], async () => {
    if (!(await send("extras", { search: on.checked, password: word.value })).ok) return _("Wrong password!");
    await load();
    limits();
    return "";
  });
  $("box-extra").textContent = _("Turn all off");
  $("box-extra").onclick = () => { on.checked = false; tell(); };
  $("box-extra").hidden = false;
}
function limits() {
  $("weight").readOnly = !!settings.noManual;
  $("l-id").textContent = _(settings.search ? "ID / Name:" : "ID:");
  $("id").setAttribute("autocapitalize", settings.search ? "words" : "characters");
  hits();
}

$("lamp").onclick = node;
speakFirst({ pref: "Preferences", help: "Help", "l-name": "Name:", "l-weight": "Weight:", "l-real": "Corrected:", "l-control": "Control:", ok: "OK", "l-aweight": "Weight:", "l-acat": "Category:" }, () => {
  $("control").options[1].textContent = _("OK");
  $("control").options[2].textContent = _("NOK");
  limits();
  answer();
});
light("wait");
listen(`events?station=${station}`, (v) => { show(v); follow(v.rev, limits); }, () => light("down"));
await load();
limits();
