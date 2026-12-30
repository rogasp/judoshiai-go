// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judoweight/main.c and menus.c in JudoShiai, Copyright 2006-2023 Hannu Jokinen.
const $ = (id) => document.getElementById(id);
const store = (where, key, value) => {
  try {
    if (value === undefined) return where.getItem(key);
    where.setItem(key, value);
  } catch { /* private window: works, forgets */ }
  return value ?? null;
};
const make = (tag, props = {}, ...inside) => {
  const { aria, ...rest } = props;
  const e = Object.assign(document.createElement(tag), rest);
  for (const [k, v] of Object.entries(aria ?? {})) e.setAttribute(k, v);
  e.append(...inside);
  return e;
};

// One station per tab. A reload keeps it, and with it the athlete on the screen.
let station = store(sessionStorage, "station");
if (!station) {
  station = [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, "0")).join("");
  store(sessionStorage, "station", station);
}

const langs = await (await fetch("texts.json" + new URL(import.meta.url).search)).json();
let lang = langs[0];
// Our own texts, for what JudoShiai does not have.
const ours = { sv: { "ID / Name:": "ID / Namn:", "Extra functions": "Extra funktioner", "Search by last name": "Sök på efternamn",
  "Type the start of the last name in the ID field and choose in the list.": "Skriv början av efternamnet i fältet ID och välj i listan.",
  "Nothing extra is on: just like JudoShiai.": "Inget extra är på: precis som JudoShiai.", "Extra functions are on.": "Extra funktioner är på.",
  "Turn all off": "Stäng av alla", "Nobody found": "Ingen hittades", "At most eight are shown. Type more letters.": "Högst åtta visas. Skriv fler bokstäver." } };
const _ = (text) => lang.texts[text] ?? ours[lang.code]?.[text] ?? text;
let view = null, serial = null, settings = {}, autoSend = store(localStorage, "autosend") === "1";

async function send(path, body) {
  const r = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  return { ok: r.ok, ...(await r.json().catch(() => ({}))) };
}

/* what the station says */
function light(is) {
  $("lamp").dataset.is = is;
  const waiting = view?.waiting ?? 0;
  $("queue").textContent = waiting > 0 ? waiting : "";
  const say = { ok: "Connected to JudoShiai", wait: "Looking for JudoShiai, or waiting for its answer", down: "No contact. Weights wait here and are sent when it is back" }[is];
  $("lamp").title = say;
  $("lamp").setAttribute("aria-label", say + (waiting ? ` (${waiting})` : ""));
}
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

let events, heard = 0;
function listen() {
  events?.close();
  heard = Date.now();
  events = new EventSource(`events?station=${station}`);
  events.onmessage = (e) => { heard = Date.now(); show(JSON.parse(e.data)); follow(view.rev); };
  events.onerror = () => light("down");
}
// The server speaks every five seconds. Silence means this screen has lost it, whatever the lamp said.
setInterval(() => {
  if (Date.now() - heard > 12000) { light("down"); listen(); }
}, 2000);
document.addEventListener("visibilitychange", () => { if (!document.hidden && Date.now() - heard > 6000) { light("down"); listen(); } });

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
const notYet = (title) => box(title, [make("p", { textContent: "Not built yet." })]);
const menus = {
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
    [_("About"), () => box(_("About"), [make("div", { className: "mid" }, make("img", { src: "icon.svg", alt: "" }),
      ...["JudoWeight " + (settings.version ?? ""), "Free and open: GPL-3.0-or-later, without any warranty.", "Built on JudoShiai,", "Copyright 2006-2026 Hannu Jokinen"].map((t) => make("p", { textContent: t })))])],
  ],
};
function closeMenu() {
  $("menu").hidden = true;
  for (const b of ["pref", "help"]) $(b).setAttribute("aria-expanded", "false");
}
async function openMenu(id) {
  const was = !$("menu").hidden && $(id).getAttribute("aria-expanded") === "true";
  closeMenu();
  if (was) return;
  await load();
  $("menu").replaceChildren(...menus[id]().map((item) => {
    if (!item) return make("hr");
    const [text, act, checked] = item;
    const tick = checked !== undefined;
    return make("button", { textContent: text, aria: { role: tick ? "menuitemcheckbox" : "menuitem", ...(tick ? { "aria-checked": String(!!checked) } : {}) },
      onclick: () => { closeMenu(); act(); } });
  }));
  const at = $(id).getBoundingClientRect();
  $("menu").style.top = `${at.bottom + scrollY}px`;
  $("menu").style.insetInlineStart = `${document.dir === "rtl" ? innerWidth - at.right : at.left}px`;
  $(id).setAttribute("aria-expanded", "true");
  $("menu").hidden = false;
  $("menu").querySelector("button").focus();
}
$("pref").onclick = () => openMenu("pref");
$("help").onclick = () => openMenu("help");
document.addEventListener("pointerdown", (e) => { if (!e.target.closest("#menu,#pref,#help")) closeMenu(); });
document.addEventListener("keydown", (e) => {
  if ($("menu").hidden) return;
  const all = [...$("menu").querySelectorAll("button")], at = all.indexOf(document.activeElement);
  if (e.key === "Escape") closeMenu();
  else if (e.key === "ArrowDown") all[(at + 1) % all.length].focus();
  else if (e.key === "ArrowUp") all.at(at - 1).focus();
  else return;
  e.preventDefault();
});

/* dialogs. ok gives a text when something is wrong, then the dialog stays */
let onOK = null;
function box(title, body, ok = null) {
  $("box-title").textContent = title;
  $("box-body").replaceChildren(...body);
  $("box-note").textContent = "";
  $("box-cancel").hidden = !ok;
  $("box-ok").hidden = false;
  $("box-extra").hidden = true;
  onOK = ok;
  if (!$("box").open) $("box").showModal();
}
$("box").querySelector("form").addEventListener("submit", async (e) => {
  if (e.submitter?.value === "cancel" || !onOK) return;
  e.preventDefault();
  const wrong = await onOK().catch(() => "No contact");
  if (wrong) $("box-note").textContent = wrong;
  else $("box").close();
});
const field = (label, props = {}) => {
  const input = make("input", { autocomplete: "off", ...props });
  return [input, make("label", { className: "row" }, make("span", { textContent: label }), input)];
};
// Someone changed the settings on another page: they are the same for all.
let rev = 0;
function follow(now) {
  if (now === rev) return;
  rev = now;
  load().then(limits);
}
async function load() {
  settings = await fetch("settings").then((r) => r.json()).catch(() => settings);
  $("trial").hidden = !settings.demo;
}
async function node() {
  await load();
  const [ip, row] = field(_("IP address:"), { value: settings.node, placeholder: settings.address, disabled: !!settings.demo });
  const state = make("p", { textContent: view?.light === "ok" ? _("(Connection OK)") : _("(Connection broken)") });
  box(_("Address of the communication node"), [row, state], async () => (settings.demo || (await send("node", { node: ip.value })).ok ? "" : _("ERROR")));
}
async function ownAddresses() {
  await load();
  box(_("Own IP addresses"), (settings.own ?? []).map((a) => make("p", { className: "mid", textContent: a })));
}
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

/* language */
$("lang").onclick = () => {
  box(_("Language"), [make("div", { className: "langs" }, ...langs.map((l) => make("button", { type: "button", lang: l.code.replace("_", "-"), onclick: () => { $("box").close(); speak(l); } }, make("img", { src: `flags/${l.flag}.png`, alt: "" }), l.own)))]);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
};
function speak(l) {
  lang = l;
  store(localStorage, "language", l.code);
  document.documentElement.lang = l.code.replace("_", "-");
  document.dir = l.code === "he" || l.code === "fa" ? "rtl" : "ltr";
  $("flag").src = `flags/${l.flag}.png`;
  $("lang").setAttribute("aria-label", `${_("Language")}: ${l.own}`);
  for (const [id, text] of Object.entries({ pref: "Preferences", help: "Help", "l-name": "Name:", "l-weight": "Weight:", "l-real": "Corrected:", "l-control": "Control:", ok: "OK", "l-aweight": "Weight:", "l-acat": "Category:", "box-cancel": "Cancel" })) $(id).textContent = _(text);
  $("control").options[1].textContent = _("OK");
  $("control").options[2].textContent = _("NOK");
  limits();
  answer();
}
const wanted = store(localStorage, "language") ?? navigator.language.slice(0, 2);
speak(langs.find((l) => l.code === wanted) ?? langs.find((l) => l.code === "en"));
light("wait");
listen();
await load();
limits();
