// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judoweight/main.c and menus.c in JudoShiai, see NOTICE.
const { $, store, make, _, send, lamp, listen, setMenus, box, field, speakFirst, settings, load, follow, node, ownAddresses, about } = await import("./common.js" + new URL(import.meta.url).search);
const label = await import("./label.js" + new URL(import.meta.url).search), cable = await import("./serial.js" + new URL(import.meta.url).search), change = await import("./change.js" + new URL(import.meta.url).search);

// One station per tab. A reload keeps it, and with it the athlete on the screen.
let station = store(sessionStorage, "station");
if (!station) {
  station = [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, "0")).join("");
  store(sessionStorage, "station", station);
}

let asking = ""; // the question on the screen
let view = null, serial = null, autoSend = store(localStorage, "autosend") === "1";

/* what the station says */
const light = (is) => lamp(is, view?.waiting ?? 0);
function show(v) {
  const scaled = view !== null && v.reading > view.reading; // the same weight again is a weight too
  view = v;
  light(v.light);
  document.body.classList.toggle("busy", v.busy);
  $("name").textContent = v.name;
  $("scale").textContent = v.scale;
  $("cable").textContent = cable.state(v.cable, v.device);
  $("cable").dataset.is = v.cable;
  $("cable").hidden = !$("cable").textContent;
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
  question(v.ask);
  // deviation D-113: only when there is someone to weigh, and the cursor is not taken from who is typing an ID.
  if (scaled && autoSend && !asking && v.name !== "?") {
    fromScale();
    if (!$("box").open && (document.activeElement === $("weight") || !document.activeElement?.matches("input,select"))) $("ok").focus();
  }
  if (v.answer && store(sessionStorage, "label") === "1") printed(v.answer);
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

/* the label: printed once for each OK on this screen, however often the answer is heard (deviation D-115) */
const setting = (key) => store(localStorage, key) === "1", flip = (key) => () => store(localStorage, key, setting(key) ? "0" : "1");
async function printed(a) {
  store(sessionStorage, "label", "0");
  if (!setting("printlabel")) return;
  const ok = await label.print({ ...a.label, weight: a.weight }, { template: store(localStorage, "svgfile") ?? "", bare: setting("nomarg"), fit: setting("scale") }).catch(() => false);
  if (!ok) box(_("Print label"), [make("p", { textContent: _("The label could not be printed. Choose another template.") })]);
}
async function templates() {
  const name = store(localStorage, "svgname") || _("No template");
  const file = make("input", { type: "file", accept: ".svg,image/svg+xml", aria: { "aria-label": _("Choose a file") } });
  const use = (text, called) => {
    if (text && !label.picture(text, false)) return _("That is not an SVG file, or there is a script in it");
    store(localStorage, "svgfile", text);
    if ((store(localStorage, "svgfile") ?? "") !== text) return _("There is no room for that file");
    store(localStorage, "svgname", called);
    return "";
  };
  const pick = (act) => async () => { const wrong = await act(); if (wrong) $("box-note").textContent = wrong; else $("box").close(); };
  box(_("SVG Templates"), [make("p", {}, `${_("Used now")}: `, make("b", { textContent: name })), file,
    make("div", { className: "picks" }, make("button", { type: "button", textContent: "weight-label.svg", onclick: pick(async () => use(await fetch("weight-label.svg").then((r) => r.text()), "weight-label.svg")) }),
      make("button", { type: "button", textContent: _("No template"), onclick: pick(() => use("", "")) }))], async () => {
    const f = file.files[0];
    if (!f) return "";
    return f.size > 2 << 20 ? _("There is no room for that file") : use(await f.text(), f.name);
  });
}
const serialPort = async () => { await load(); cable.dialog(settings.serial, !["", "taken"].includes(view?.cable ?? ""), (is) => send("serial", { station, ...is }), settings.password); };

/* the weight is wrong for the category: ask what to do (deviation D-09) */
const kilos = (grams) => (grams / 1000).toFixed(2).replace(".", ",");
const between = (l) => [l.over && `${_("over")} ${l.over / 1000}`, l.to && `${_("at most")} ${l.to / 1000}`].filter(Boolean).join(", ") + " kg";
function question(q) {
  const now = q ? JSON.stringify(q) : "";
  if (now === asking) return;
  const was = asking;
  asking = now;
  if (!q) { if (was) $("box").close(); return; }
  const free = q.drawn ? [] : q.others.filter((o) => !o.drawn), canGo = free.some((o) => o.name === q.right);
  const known = (l) => (l.over || l.to ? between(l) : "");
  const radio = (value, on, title, small, ...more) => make("label", { className: "way" }, make("input", { type: "radio", name: "way", value, checked: on }), make("b", { textContent: title }), make("small", { textContent: small }), ...more);
  const other = make("select", { aria: { "aria-label": _("Category") } }, ...q.others.map((o) => make("option", { value: o.name, disabled: o.drawn, textContent: o.name + (o.drawn ? ` (${_("drawn")})` : "") })));
  other.value = free[0]?.name ?? "";
  const ways = [];
  if (canGo) ways.push(radio("right", true, `${_("Move to")} ${q.right}`, `${_("Right for the weight")}: ${between(q.within)}`));
  ways.push(radio("stay", !canGo, `${_("Stay in")} ${q.category || "?"}`, _("Whoever runs the competition sees it in the list and decides")));
  if (free.length) ways.push(radio("other", false, _("Move to another category"), "", other));
  other.onfocus = other.onchange = () => { $("box").querySelector("[value=other]").checked = true; };
  const why = q.drawn ? "The competitor has a match and cannot be moved until the drawing is removed." : !q.right ? "No category fits the weight" : !canGo ? "The right category is drawn, so nobody can be moved to it." : "";
  const about = known(q.limits);
  box(_("The weight is not right for the category"), [make("p", {}, make("b", { textContent: q.name }), ` ${_("weighs")} `, make("b", { className: "moved", textContent: `${kilos(q.weight)} kg` }), ` ${_("and is in")} `, make("b", { textContent: q.category || "?" }), `${about ? ` (${about})` : ""}. ${_("The weight is saved.")}`),
    ...(why ? [make("p", { textContent: `${_(why)}${q.right && !canGo ? ` ${_("Right category")}: ${q.right}.` : ""}` })] : []), ...ways], async () => {
    const way = $("box").querySelector("[name=way]:checked")?.value;
    const r = await send("decide", { station, to: way === "right" ? q.right : way === "other" ? other.value : "" });
    if (r.ok) { asking = ""; view.ask = null; return ""; }
    const [text, ...who] = String(r.error).split("|");
    return `${who.join("|") ? `${who.join("|")}: ` : ""}${_(text)}`;
  });
  $("box-cancel").hidden = true; // it has to be one of them, and the weight is saved anyway
}
// One press on Escape is easily made by mistake.
$("box").addEventListener("cancel", (e) => { if (asking) e.preventDefault(); });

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
  if (settings.empty && $("scale").textContent === "---") return; // deviation D-118
  $("weight").value = $("scale").textContent;
  real();
}
$("weight").addEventListener("input", real);
$("weigh").addEventListener("submit", (e) => e.preventDefault()); // Enter in the weight does nothing, as in JudoWeight
$("scale").addEventListener("click", fromScale);
$("ok").addEventListener("click", async () => {
  ++asked;
  store(sessionStorage, "label", "1");
  const r = await send("ok", { station, weight: $("weight").value, control: Number($("control").value) }).catch(() => null);
  if (!r) light("down"); // what was typed stays on the screen
  else if (r.sent) $("id").focus();
  else store(sessionStorage, "label", "0"); // nobody to weigh
});

/* menus */
setMenus({
  pref: () => [
    [_("Communication node"), node], [_("Own IP addresses"), ownAddresses],
    [_("Scale Serial Interface") + "...", serialPort], [_("Scale Correction Table") + "...", correction], null,
    [_("No manual edit"), manual, settings.noManual], [_("Automatic send"), () => { autoSend = !autoSend; store(localStorage, "autosend", autoSend ? "1" : "0"); }, autoSend],
    [_("Password"), password], null,
    [_("Print label"), flip("printlabel"), setting("printlabel")], [_("No margins"), flip("nomarg"), setting("nomarg")],
    [_("Fit page"), flip("scale"), setting("scale")], [_("SVG Templates"), templates], null,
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
  const on = make("input", { type: "checkbox", checked: settings.search }), edit = make("input", { type: "checkbox", checked: settings.edit }), empty = make("input", { type: "checkbox", checked: !!settings.empty });
  const say = make("p"), tell = () => { say.textContent = _(on.checked || edit.checked || empty.checked ? "Extra functions are on." : "Nothing extra is on: just like JudoShiai."); };
  on.onchange = edit.onchange = empty.onchange = tell;
  tell();
  const [word, row] = field(_("Password:"), { type: "password" });
  box(_("Extra functions"), [say, make("label", { className: "sw" }, on, make("b", { textContent: _("Search by last name") }),
    make("small", { textContent: _("Type the start of the last name in the ID field and choose in the list.") })),
  make("label", { className: "sw" }, edit, make("b", { textContent: _("Change competitors at the scale") }),
    make("small", { textContent: _("A tab where a competitor can be found, corrected or added. Asks for the password, if there is one, once on each screen.") })),
  make("label", { className: "sw" }, empty, make("b", { textContent: _("Clear the weight when the scale is empty") }),
    make("small", { textContent: _("The weight on the button goes away when the scale shows 5 kg or less, so that the next one does not get it. What is already in the field stays.") })), ...(settings.password ? [row] : [])], async () => {
    if (!(await send("extras", { search: on.checked, edit: edit.checked, empty: empty.checked, password: word.value })).ok) return _("Wrong password!");
    await load();
    limits();
    return "";
  });
  $("box-extra").textContent = _("Turn all off");
  $("box-extra").onclick = () => { on.checked = edit.checked = empty.checked = false; tell(); };
  $("box-extra").hidden = false;
}
function limits() {
  $("weight").readOnly = !!settings.noManual;
  $("l-id").textContent = _(settings.search ? "ID / Name:" : "ID:");
  $("id").setAttribute("autocapitalize", settings.search ? "words" : "characters");
  hits();
  change.speak();
}

change.start(station);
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
