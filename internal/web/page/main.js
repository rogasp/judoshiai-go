// SPDX-License-Identifier: GPL-3.0-or-later
// Follows competitors.c, categories.c, popup-menu.c, search.c and menus.c in judoshiai/, see NOTICE.
// The rules are in the program: this page shows the list and sends what is changed.
const common = await import("./common.js" + new URL(import.meta.url).search), day = await import("./day.js" + new URL(import.meta.url).search), results = await import("./results.js" + new URL(import.meta.url).search), online = await import("./online.js" + new URL(import.meta.url).search), props = await import("./properties.js" + new URL(import.meta.url).search), clubs = await import("./clubs.js" + new URL(import.meta.url).search), several = await import("./several.js" + new URL(import.meta.url).search), cable = await import("./serial.js" + new URL(import.meta.url).search), imports = await import("./import.js" + new URL(import.meta.url).search), safety = await import("./safety.js" + new URL(import.meta.url).search);
const { $, store, make, _, send, lamp, listen, setMenus, showMenu, closeMenu, notYet, box, speakFirst, settings, load, follow, about } = common;

let list = null, file = null, access = null, rev = 0, tab = "Competitors";
let sort = "last", dir = 1, open = new Set(), chosen = new Set(), anchor = null, only = { q: "", unweighed: false };
const small = matchMedia("(max-width:700px)"), touch = matchMedia("(pointer:coarse)");
let order = JSON.parse(store(localStorage, "main-order") ?? "[]"), dragged = "";
let hidden = new Set(JSON.parse(store(localStorage, "main-hidden") ?? "[]"));
if (!hidden.delete("2")) for (const k of ["comment1", "comment2", "comment3"]) hidden.add(k); // saved before these columns came, or never


/* texts */
const kg = (grams) => grams ? (grams / 1000).toFixed(2).replace(".", ",") : "0";
const grade = (belt) => list.grades[belt] ?? "?";
// What the program says is a text, sometimes with who or what it is about.
const tell = (said) => {
  const [text, ...who] = String(said ?? "ERROR").split("|"), about = who.join("|");
  return about ? `${about}: ${_(text)}` : _(text);
};
const dots = (text) => _(text).replace(/\.*$/, "") + "...";
let quiet = 0;
function toast(text) {
  $("toast").textContent = text;
  $("toast").hidden = false;
  clearTimeout(quiet);
  quiet = setTimeout(() => { $("toast").hidden = true; }, 3500);
}
async function ask(path, body = {}) {
  const r = await send(`main/${path}`, body).catch(() => ({ error: "No contact" }));
  if (r.ok) await fetchList(); // what was saved here shows at once
  return r;
}
// The result of something done to many: how many, and who was left as they were.
const many = (r, text) => toast(!r.ok ? tell(r.error) : `${r.n} ${_(text)}` + (r.not?.length ? `. ${_("Not changed")}: ${r.not.slice(0, 5).join(", ")}${r.not.length > 5 ? "..." : ""}` : ""));

/* the list */
const COLUMNS = [["last", "Last Name", (p) => p.last], ["first", "First Name", (p) => p.first], ...[1, 2, 3].map((n) => [`comment${n}`, `Comment ${n}`, (p) => p.comment[n - 1], "m"]), ["place", "Placing", (p) => p.place || "", "m"], ["year", "Year of Birth", (p) => p.year, "m"], ["belt", "Grade", (p) => grade(p.belt)],
  ["club", "Club", (p) => p.club], ["country", "Country", (p) => p.country], ["reg", "Reg. Category", (p) => p.reg, "m"], ["weight", "Weight", (p) => kg(p.weight)],
  ["status", "Status"], ["id", "Id", (p) => p.id], ["seeding", "Seeding", (p) => p.seeding || ""], ["clubSeeding", "Club Seeding", (p) => p.clubSeeding || ""]];
const THEN = { club: ["last"], country: ["club"], reg: ["weight"], belt: ["weight"], last: ["first"], first: ["last"] };
const text = new Intl.Collator(undefined, { numeric: true });
const by = (key) => (a, b) => typeof a[key] === "number" ? a[key] - b[key] : text.compare(a[key], b[key]);
const extra = () => settings.main ?? {};
const ONLY = { status: "weigh", place: "place" }; // columns that an extra function brings
const columnsNow = () => inOrder(order).filter(([k]) => !ONLY[k] || extra()[ONLY[k]]);

// The columns as this screen has them. One that is not in the saved order, since it is new, stands after its neighbour.
function inOrder(order) {
  const all = [...order.map((k) => COLUMNS.find((c) => c[0] === k)).filter(Boolean)];
  COLUMNS.forEach((c, i) => { if (!all.includes(c)) all.splice(i ? all.indexOf(COLUMNS[i - 1]) + 1 : 0, 0, c); });
  return [COLUMNS[0], ...all.filter((c) => c !== COLUMNS[0])];
}
const AWAY = ["comment1", "comment2", "comment3"]; // hidden from the start
function keepColumns(now, gone) {
  order = now;
  hidden = gone;
  store(localStorage, "main-order", JSON.stringify(order));
  store(localStorage, "main-hidden", JSON.stringify([...hidden, "2"]));
  draw();
}
// Moves a column before another one, or to the end.
function moveColumn(key, before) {
  const now = inOrder(order).map(([k]) => k).filter((k) => k !== key);
  now.splice(before ? now.indexOf(before) : now.length, 0, key);
  keepColumns(now, hidden);
}

/* the weigh-in at a glance (deviation D-09): a scale for everyone, an arrow for those who have moved or have to */
const svg = (className, inside) => `<svg class="ic ${className}" viewBox="0 0 24 24" aria-hidden="true">${inside}</svg>`;
const scale = (className, needle, sign) => svg(className, `<rect class="f" x="1.5" y="1.5" width="21" height="21" rx="4.5"/><path class="d" d="M5 11a7 7 0 0 1 14 0z"/><path d="${needle}"/><path class="h" d="${sign}"/>`);
const ARROW = 'd="M6.500 12h10.500m-4-4.500 4.500 4.500-4.500 4.500"';
const SIGNS = {
  right: ["Weighed, right category", scale("go", "M12 10.500V6", "m8.500 16.700 2.500 2.300 4.500-4.300")],
  wrong: ["Wrong weight for the category", scale("no", "m12 10.500 4.300-3", "M12 14v3.200m0 2.600v.1")],
  none: ["Not weighed", scale("un", "m12 10.500-4.300-3", "M8.500 17h7")],
  unsure: ["Weighed, but the limits of the category are not known", scale("so", "M12 10.500V6", "M8.500 17h7")],
  moved: ["Has been moved", svg("go", `<circle class="f" cx="12" cy="12" r="11"/><path class="h" ${ARROW}/>`)],
  must: ["Has to be moved", svg("no", `<circle class="o" cx="12" cy="12" r="10"/><path ${ARROW}/>`)],
};
const hasMoved = (p) => { const first = p.moves?.find((m) => m.to); return !!first && first.from !== p.cat; };
const signs = (p) => [!p.weight ? "none" : ["unsure", "right", "wrong"][p.fit], ...(p.fit === 2 && p.right ? ["must"] : hasMoved(p) ? ["moved"] : [])];
const ORDER = ["wrong must", "wrong moved", "wrong", "none", "none moved", "unsure", "unsure moved", "right moved", "right"];
function status(p) {
  const all = signs(p), text = all.map((s) => _(SIGNS[s][0])).join(", ");
  const e = make("button", { type: "button", className: "st", tabIndex: -1, title: text, aria: { "aria-label": `${p.last}: ${text}` } });
  e.innerHTML = all.map((s) => SIGNS[s][1]).join("");
  return e;
}
const when = (m) => new Date(m.at * 1000).toLocaleString(document.documentElement.lang, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
const moveTable = (rows, who) => make("div", { className: "moves" }, make("table", {}, make("tr", {}, ...[...(who ? ["Name"] : []), "When", "From", "To", "Where"].map((t) => make("th", { textContent: _(t) }))),
  ...rows.map(([p, m]) => make("tr", {}, ...[...(who ? [`${p.first} ${p.last}`] : []), when(m), m.from || "?", m.to || `${_("stayed in")} ${m.from || "?"}`, `${_(m.where === "scale" ? "The scale" : "Main window")}, ${kg(m.weight)} kg`].map((t) => make("td", { textContent: t }))))));
function showMoves(p) {
  const about = !p.weight ? _("Not weighed") : `${_("Weight")} ${kg(p.weight)} kg. ` + (p.fit === 2 ? p.right ? `${_("Right category")}: ${p.right}` : _("No category fits the weight") : _(SIGNS[signs(p)[0]][0]));
  dialog(`${p.first} ${p.last}`, [make("p", { textContent: `${_("Entered in")} ${p.reg || "?"}, ${_("is now in")} ${p.cat || "?"}.` }), make("p", { textContent: `${about}.` }),
    p.moves ? moveTable(p.moves.map((m) => [p, m])) : make("p", { textContent: _("Has not been moved.") })]);
}
function allMoves() {
  const rows = list.people.flatMap((p) => (p.moves ?? []).map((m) => [p, m])).sort((a, b) => b[1].at - a[1].at);
  dialog(_("Moved competitors"), [rows.length ? moveTable(rows, true) : make("p", { textContent: _("Nobody has been moved.") })]);
}
const filtering = () => extra().bar && (only.q || only.unweighed);

// The categories with those in them, as they are to be shown.
function groups() {
  const all = new Map(list.cats.map((c) => [c.name, { ...c, all: [], people: [] }])), q = only.q.toLowerCase();
  for (const p of list.people) {
    const c = all.get(p.cat);
    if (!c) continue;
    c.all.push(p);
    if (filtering() && (q && !`${p.last} ${p.first} ${p.last} ${p.club} ${p.country} ${p.cat} ${p.id}`.toLowerCase().includes(q) || only.unweighed && p.weight)) continue;
    c.people.push(p);
  }
  const orders = [sort, ...(THEN[sort] ?? [])].map(by);
  const last = (p) => sort === "place" && !p.place; // without a place: at the end, whichever way it is sorted
  for (const c of all.values()) c.people.sort((a, b) => last(a) - last(b) || dir * (orders[0](a, b) || (orders[1]?.(a, b) ?? 0)));
  return [...all.values()].filter((c) => !filtering() || c.people.length);
}
const isOpen = (c) => filtering() || open.has(c.name);
const weighed = (c) => {
  const n = c.all.filter((p) => p.weight).length;
  return make("span", { className: n < c.all.length ? "miss" : "done", textContent: `${n}/${c.all.length} ${_("weighed")}` });
};
const nameOf = (p, wide) => make("span", { className: "n", title: p.comment.filter(Boolean).join("\n"), textContent: (p.tie ? "! " : "") + p.last + (p.seeding ? ` (${p.seeding})` : "") + (p.comment.some(Boolean) ? " *" : "") + (p.place && !(wide && extra().place && !hidden.has("place")) ? ` [${p.place}]` : "") });
const mat = (c) => `T ${clubs.mat(c.mat)}`;
const catClass = (c) => `c${c.team ? " team" : ""}${c.event ? " event" : ""}${c.name.startsWith("_") || c.team ? " grey" : c.known || c.name === "?" ? "" : " unknown"}`;
const personClass = (p) => `k${p.out ? " out" : ""}${p.hide ? " hid" : ""}${["", " ok", " nok"][p.control] || (p.late ? " late" : "")}`;

function rowOf(tag, id, className, ...inside) {
  const e = make(tag, { className: className + (chosen.has(id) ? " on" : ""), aria: { "aria-selected": String(chosen.has(id)) } }, ...inside);
  e.dataset.id = id;
  return e;
}
function catRow(c, wide) {
  const name = [make("span", { className: "tri", textContent: isOpen(c) ? "⌄" : "›" }), make("span", { className: "n", textContent: (c.short ? "! " : "") + (c.name || " ") })];
  let e;
  if (wide) {
    const at = { last: name, first: [c.team ? _("Team") : c.system], year: [`[${c.all.length}]${c.paper ? "P" : ""}`], belt: [mat(c)], club: extra().count ? [weighed(c)] : [], weight: [`${_("Group")} ${c.group}`] };
    e = rowOf("tr", `c${c.name}`, catClass(c), ...shownColumns().map(([k, , , m]) => make("td", { className: `${m ?? ""}${k === "year" && c.all.length < 3 ? " few" : ""}` }, ...(at[k] ?? []))));
  } else e = rowOf("div", `c${c.name}`, catClass(c), make("span", {}, ...name), make("small", {}, extra().count ? weighed(c) : `[${c.all.length}]${c.paper ? "P" : ""}`, ` ${mat(c)}`));
  if (c.is) e.dataset.is = c.is;
  if (coloured() && c.i) { // in the column Club, and at the end of the row where there are no columns
    const at = wide ? e.children[shownColumns().findIndex(([k]) => k === "club")] : e;
    if (at) at.style[wide ? "background" : "borderInlineEnd"] = wide ? c.color : `14px solid ${c.color}`;
  }
  e.setAttribute("aria-expanded", String(!!isOpen(c)));
  return e;
}
const missing = (p) => extra().count && !p.weight ? " miss" : "";
const personRow = (p, wide) => wide
  ? rowOf("tr", `p${p.i}`, personClass(p), ...shownColumns().map(([k, , value, m]) => k === "last" ? make("td", {}, nameOf(p, true)) : k === "status" ? make("td", {}, status(p)) : make("td", { className: (m ?? "") + (k === "weight" ? missing(p) : ""), textContent: value(p) })))
  : rowOf("div", `p${p.i}`, personClass(p), make("span", {}, make("b", {}, nameOf(p)), ` ${p.first}`), make("span", {}, ...(extra().weigh ? [status(p), " "] : []), make("span", { className: missing(p), textContent: kg(p.weight) })),
    make("small", { textContent: [p.year || "", grade(p.belt), p.club, p.country].filter(Boolean).join(", ") }));
const shownColumns = () => columnsNow().filter(([k]) => k === "last" || !hidden.has(k));

function competitors() {
  const wide = !small.matches, all = groups(), rows = [];
  for (const c of all) {
    rows.push(catRow(c, wide));
    if (isOpen(c)) for (const p of c.people) rows.push(personRow(p, wide));
  }
  $("shown").textContent = `${all.reduce((n, c) => n + c.people.length, 0)} ${_("competitors")}`;
  if (!wide) return make("div", { className: "lst" }, ...rows);
  const head = shownColumns().map(([k, t]) => {
    const e = make("th", {}, make("button", { type: "button", textContent: _(t), onclick: () => { if (AWAY.includes(k)) return; /* the original does not sort on these either */ dir = k === sort ? -dir : 1; sort = k; draw(); } }));
    if (k === sort) e.setAttribute("aria-sort", dir > 0 ? "ascending" : "descending");
    if (k !== "last") e.draggable = true;
    e.ondragstart = (d) => { dragged = k; d.dataTransfer.effectAllowed = "move"; d.dataTransfer.setData("text/plain", _(t)); };
    e.ondragend = () => { dragged = ""; };
    e.ondragover = (d) => { if (dragged) d.preventDefault(); };
    e.ondrop = (d) => {
      if (!dragged || dragged === k) return;
      d.preventDefault();
      const r = e.getBoundingClientRect(), after = (d.clientX > r.left + r.width / 2) !== (document.dir === "rtl") || k === "last", all = inOrder(order).map(([x]) => x);
      moveColumn(dragged, after ? all.slice(all.indexOf(k) + 1).find((x) => x !== dragged) : k);
    };
    return e;
  });
  return make("table", {}, make("thead", {}, make("tr", {}, ...head)), make("tbody", {}, ...rows));
}

/* the window */
function draw() {
  if (!access?.in || !settings.version || day.busy()) return;
  if (ONLY[sort] && !extra()[ONLY[sort]]) { sort = "last"; dir = 1; }
  document.title = (file ? `JudoShiaiGO - ${file}` : "JudoShiaiGO") + several.title();
  $("title").textContent = document.title;
  const mats = list?.mats ?? 0;
  const names = [["Competitors"], ["Sheets"], ["Categories"], ["Matches"], ...Array.from({ length: mats }, (_x, i) => ["Tatami", ` ${i + 1}`, ` ${clubs.mat(i + 1)}`]), ["Log"]];
  if (!names.some(([t, n = ""]) => t + n === tab)) tab = "Competitors";
  $("tabs").replaceChildren(...names.map(([t, n = "", as = n]) => make("button", { type: "button", textContent: _(t) + as, aria: { role: "tab", "aria-selected": String(t + n === tab) }, onclick: () => { tab = t + n; draw(); } })));
  $("bar").hidden = !(extra().bar && tab === "Competitors" && list);
  $("q").placeholder = _("Search name, club, country, category");
  $("q").setAttribute("aria-label", $("q").placeholder);
  $("l-unweighed").textContent = _("No weight");
  const same = $("body").dataset.tab === tab, at = same ? $("body").scrollTop : 0, left = same ? $("body").scrollLeft : 0, sides = same ? [...$("body").querySelectorAll(".pt,.wide")].map((e) => e.scrollLeft) : [];
  $("body").dataset.tab = tab;
  if (tab === "Log") showLog();
  else if (!list && several.away()) $("body").replaceChildren(make("div", { className: "none" }, make("p", { textContent: several.nothing() })));
  else if (!list) $("body").replaceChildren(make("div", { className: "none" }, make("p", { textContent: _("No competition is open") }),
    make("div", { className: "go" }, make("button", { type: "button", textContent: _("New Tournament"), onclick: newFile }), make("button", { type: "button", textContent: _("Open Tournament"), onclick: openFile }))));
  else if (tab === "Competitors") $("body").replaceChildren(competitors());
  else if (day.day) $("body").replaceChildren({ Sheets: day.sheets, Categories: day.categories, Matches: day.matches }[tab]?.() ?? day.mat(+tab.slice(7)));
  $("body").querySelectorAll(".pt,.wide").forEach((e, i) => { e.scrollLeft = sides[i] ?? 0; });
  $("body").scrollTo(left, at);
}
async function showLog() {
  if (await safety.showLog(() => tab === "Log")) return;
  const lines = await fetch("main/log").then((r) => r.json()).catch(() => []);
  if (tab !== "Log") return;
  $("body").replaceChildren(make("table", { className: "log" }, make("thead", {}, make("tr", {}, ...["Time", "Class", "Tatami", "Message"].map((t) => make("th", {}, make("button", { type: "button", tabIndex: -1, textContent: _(t) }))))),
    make("tbody", {}, ...lines.map((l) => { const e = make("tr", {}, ...[l.time, l.class, l.mat ? clubs.mat(l.mat) : "", tell(l.text)].map((t) => make("td", { textContent: t }))); e.dataset.class = l.class; return e; }))));
}

/* what is new. The numbers go up: an answer that was late never replaces a newer one */
let asked = 0, got = 0;
async function fetchList() {
  const n = ++asked, [r, d] = await Promise.all(["list", "day"].map((p) => fetch(`main/${p}`).catch(() => null)));
  if (r?.status === 401) return location.reload();
  if (!r?.ok || !d?.ok) return;
  const [people, matches] = await Promise.all([r.json(), d.json()]);
  if (n < got) return;
  got = n;
  list = people;
  day.news(matches, list);
  for (const p of list?.people ?? []) { p.status = ORDER.indexOf(signs(p).join(" ")); p.place ??= 0; }
  file = list?.file ?? null;
  const there = new Set([...(list?.people ?? []).map((p) => `p${p.i}`), ...(list?.cats ?? []).map((c) => `c${c.name}`)]);
  chosen = new Set([...chosen].filter((id) => there.has(id)));
  draw();
}
let bad = "";
function show(v) {
  const gone = several.news(v.several);
  lamp(gone ? "down" : v.file && !v.bad ? "ok" : "wait");
  $("lamp").title = gone || (v.bad ? safety.why(v.bad) : v.file || _("No competition is open")); // deviation D-144
  if (v.bad && v.bad !== bad) toast(safety.why(v.bad));
  bad = v.bad;
  $("lamp").setAttribute("aria-label", $("lamp").title);
  follow(v.set, draw);
  if (v.rev !== rev) { rev = v.rev; fetchList(); safety.news(); }
}

/* choosing rows */
const person = (id) => list.people.find((p) => `p${p.i}` === id);
const category = (id) => list.cats.find((c) => `c${c.name}` === id);
// A chosen category stands for everyone in it, but never for someone the filter hides.
const people = () => (filtering() ? groups().flatMap((c) => c.people) : list.people).filter((p) => chosen.has(`p${p.i}`) || chosen.has(`c${p.cat}`));
const ids = () => [...$("body").querySelectorAll("[data-id]")].map((e) => e.dataset.id);
function mark() {
  for (const e of $("body").querySelectorAll("[data-id]")) {
    e.classList.toggle("on", chosen.has(e.dataset.id));
    e.setAttribute("aria-selected", String(chosen.has(e.dataset.id)));
  }
}
function choose(id, e = {}) {
  const all = ids(), from = all.indexOf(anchor), to = all.indexOf(id);
  if (e.shiftKey && from >= 0) chosen = new Set(all.slice(Math.min(from, to), Math.max(from, to) + 1));
  else {
    if (!(e.ctrlKey || e.metaKey)) chosen = new Set([id]);
    else if (!chosen.delete(id)) chosen.add(id);
    anchor = id;
  }
  mark();
}
const turn = (name, on = !open.has(name)) => { if (on) open.add(name); else open.delete(name); draw(); };
const openRow = (id) => id[0] === "p" ? editPerson(person(id)) : category(id).i ? editCategory(category(id)) : null;
const idAt = (e) => e.target.closest?.("[data-id]")?.dataset.id;

let hold = 0, held = false, last = { id: "", at: 0 }, finger = false;
// deviation D-34
function menuAt(e) {
  if (tab !== "Competitors") return void day.menuAt(e, finger);
  const id = idAt(e), before = people();
  if (!id) return;
  if (!chosen.has(id)) choose(id);
  $("toast").hidden = true;
  showMenu(rowMenu(id[0] === "c" ? category(id) : list.cats.find((c) => c.name === person(id).cat), before), document.dir === "rtl" ? innerWidth - e.clientX : e.clientX, e.clientY);
}
$("body").addEventListener("contextmenu", (e) => {
  if (!idAt(e) && (tab === "Competitors" || tab === "Log" || !list)) return;
  e.preventDefault();
  clearTimeout(hold);
  if (!held) menuAt(e);
  held = finger;
});
$("body").addEventListener("pointerdown", (e) => {
  held = false;
  finger = e.pointerType !== "mouse";
  clearTimeout(hold);
  if (finger && $("menu").hidden) hold = setTimeout(() => { held = true; menuAt(e); }, 550);
});
// The finger that opened the menu is lifted: that is not a press on what is below it.
$("body").addEventListener("click", (e) => { if (held) { held = false; e.stopPropagation(); e.preventDefault(); } }, true);
for (const n of ["pointerup", "pointercancel"]) $("body").addEventListener(n, () => clearTimeout(hold));
$("body").addEventListener("scroll", () => clearTimeout(hold));
$("body").addEventListener("click", (e) => {
  const id = idAt(e);
  if (!id) return;
  if (e.target.closest(".st")) { choose(id); return showMoves(person(id)); }
  const again = last.id === id && Date.now() - last.at < 450;
  last = { id, at: Date.now() };
  choose(id, e);
  if (e.shiftKey || e.ctrlKey || e.metaKey) return;
  if (id[0] === "p") { if (again || finger) openRow(id); }
  else if (again && !finger) { open.has(id.slice(1)) || turn(id.slice(1)); openRow(id); }
  else if (!filtering()) turn(id.slice(1));
});
$("body").addEventListener("keydown", (e) => {
  if (e.target !== $("body") || !list || tab !== "Competitors") return;
  const all = ids(), at = all.indexOf(anchor), id = all[at];
  if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    const next = all[e.key === "ArrowDown" ? Math.min(at + 1, all.length - 1) : Math.max(at - 1, 0)];
    if (next) { choose(next); $("body").querySelector(".on")?.scrollIntoView({ block: "nearest" }); }
  } else if (id && e.key === "Enter") openRow(id);
  else if (id?.[0] === "c" && (e.key === "ArrowRight" || e.key === "ArrowLeft")) turn(id.slice(1), e.key === "ArrowRight");
  else return;
  e.preventDefault();
});

/* dialogs */
let after = null; // Print in a window saves first, as in JudoShiai
const saveAnd = (act) => () => { after = act; $("box-ok").click(); };
function dialog(title, body, ok, ...buttons) {
  for (const b of document.querySelectorAll(".act .more")) b.remove();
  after = null;
  box(title, body, ok && (async () => {
    const wrong = await ok(), then = after;
    after = null;
    if (!wrong && then) setTimeout(then, 50);
    return wrong;
  }));
  $("box-cancel").after(...buttons.map(([t, act]) => make("button", { type: "button", className: "more", textContent: t, onclick: act })));
  $("box-body").scrollTop = 0;
}
$("box").addEventListener("close", () => { for (const b of document.querySelectorAll(".act .more")) b.remove(); });
const later = (title) => Object.assign(() => notYet(title), { later: true });
const note = (t) => { $("box-note").textContent = t; };
const input = (value = "", props = {}) => make("input", { value, autocomplete: "off", ...props });
const check = (on) => make("input", { type: "checkbox", checked: !!on });
const select = (options, value) => {
  const e = make("select", {}, ...options.map(([v, t]) => make("option", { value: v, textContent: t })));
  e.value = String(value);
  return e;
};
let made = 0;
const form = (...rows) => make("div", { className: "f" }, ...rows.flatMap(([label, ...fields]) => fields.flatMap((f, i) => {
  f.id ||= `f${++made}`;
  if (i) f.setAttribute("aria-label", _(label));
  return [make("label", { htmlFor: f.id, textContent: i ? "" : _(label) }), f];
})));
const whole = (e) => parseInt(e.value, 10) || 0;
const grams = (t) => Math.round(parseFloat(t.replace(",", ".")) * 1000) || 0;

function editPerson(p, inCategory = "?", scanned = "") {
  const isNew = !p;
  p ??= { last: "", first: "", year: 0, belt: 0, club: "", country: "", reg: "", cat: inCategory, weight: 0, seeding: 0, clubSeeding: 0, id: "", coach: "", gender: 0, control: 0, out: false, comment: ["", "", ""], hide: false };
  const num = { inputMode: "numeric" };
  const f = { last: input(p.last), first: input(p.first), birthYear: input(p.year, num), belt: select(list.grades.map((g, i) => [i, g]), p.belt), club: input(p.club), country: input(p.country),
    regCategory: input(p.reg), category: select([...new Set(["?", ...list.cats.map((c) => c.name)])].map((c) => [c, c]), p.cat), weight: input(kg(p.weight), { inputMode: "decimal" }),
    seeding: select([[0, _("No seeding")], ...[1, 2, 3, 4, 5, 6, 7, 8].map((n) => [n, n])], p.seeding), clubSeeding: input(p.clubSeeding, num), id: input(p.id), coachID: input(p.coach),
    gender: select([[0, "?"], [1, _("Male")], [2, _("Female")]], p.gender), control: select([[0, "?"], [1, _("OK")], [2, _("NOK")]], p.control), hansokuMake: check(p.out), hide: check(p.hide) };
  let who = p.i, live = null;
  const weight = settings.mainScale ? make("div", { className: "scale" }, f.weight, live = make("button", { type: "button", textContent: "---", onclick: () => { if (!settings.empty || live.textContent !== "---") f.weight.value = live.textContent; } })) : f.weight;
  const comment = p.comment.map((c) => input(c)), numbers = new Set(["birthYear", "belt", "seeding", "clubSeeding", "gender", "control"]);
  const value = (k) => numbers.has(k) ? whole(f[k]) : f[k].type === "checkbox" ? f[k].checked : f[k].value.trim();
  const before = Object.fromEntries(Object.keys(f).map((k) => [k, value(k)])), said = comment.map((c) => c.value).join("\n");
  dialog(_("Competitor") + (isNew ? "" : ` [${p.i}]`), [form(["Last Name:", f.last], ["First Name:", f.first], ["Year of Birth:", f.birthYear], ["Grade:", f.belt], ["Club:", f.club], ["Country:", f.country],
    ["Reg. Category:", f.regCategory], ["Category:", f.category], ["Weight:", weight], ["Seeding:", f.seeding], ["Club Seeding:", f.clubSeeding], ["Id:", f.id], ["Coach Id:", f.coachID],
    ["Gender:", f.gender], ["Control:", f.control], ["Hansoku-make:", f.hansokuMake], ["Comment:", ...comment], ["Hide name:", f.hide])], async () => {
    if (!value("last")) { f.last.focus(); return _("Type a last name"); }
    // Only what was changed here: someone else may be changing the rest, or the scale the weight.
    const body = { index: p.i ?? 0 };
    for (const k of Object.keys(f)) if (isNew || value(k) !== before[k]) body[k] = value(k);
    if (isNew || comment.map((c) => c.value).join("\n") !== said) body.comment = comment.map((c) => c.value);
    const r = await ask("person", body);
    if (!r.ok) return tell(r.error);
    const now = list.people.find((x) => x.i === r.index);
    if (now) {
      open.add(now.cat);
      chosen = new Set([`p${now.i}`]);
      anchor = `p${now.i}`;
      draw();
      $("body").querySelector(".on")?.scrollIntoView({ block: "nearest" });
      toast(`${now.first} ${now.last} ${_("saved")}`.trim());
    }
    who = r.index;
    return "";
  }, [_("Print"), saveAnd(() => results.cards([who]))]);
  clubs.suggest(f.club);
  if (scanned) {
    f.weight.value = scanned;
    f.weight.classList.add("read");
    note(_("The weight came from the bar code. It is saved when you press OK."));
  }
  if (live) { // the physical scale, as long as the window is open
    f.weight.setAttribute("aria-label", _("Weight:"));
    let first = null, warned = "";
    const events = new EventSource("main/scale");
    events.onmessage = (e) => {
      const v = JSON.parse(e.data);
      first ??= v.reading;
      live.textContent = v.reading > first && v.state === "ok" ? v.weight : "---";
      live.title = cable.state(v.state, v.device);
      if (live.title) note(live.title); else if ($("box-note").textContent === warned) note("");
      warned = live.title;
    };
    $("box").addEventListener("close", () => events.close(), { once: true });
  }
  if (isNew) f.last.focus();
  else if (live) live.focus();
  else if (!touch.matches) { f.weight.focus(); f.weight.select(); }
}
// The category of a team has a name and nothing else.
function editTeam(c) {
  const name = input(c?.name ?? "");
  dialog(c?.name ?? _("New Team"), [form(["Team:", name])], async () => {
    if (c && name.value.trim() === c.name) return "";
    const r = await ask("category", c ? { index: c.i, name: name.value } : { name: name.value, teams: "team" });
    return r.ok ? "" : tell(r.error);
  }, [_("Print"), saveAnd(() => { const k = list.cats.find((k) => k.name === name.value.trim()); if (k?.i) results.sheets("sheets", [k]); })]);
  if (!touch.matches || !c) name.focus();
}
// More teams for a category: one after the other, until somebody presses Cancel.
async function addTeams(c) {
  const all = await fetch(`main/classes?cat=${c.i}`).then((r) => r.json()), weights = all?.ages[all.at]?.weights.filter((w) => w.t) ?? [];
  if (!weights.length) return toast(_("There are no weight classes"));
  const short = (value, label) => input(value, { maxLength: 20, aria: { "aria-label": label } });
  const team = short("", _("Team:")), who = weights.map(({ t }) => ({ t, last: short("", `${t} ${_("Last Name:")}`), first: short(t, `${t} ${_("First Name:")}`) }));
  team.oninput = () => { for (const w of who) w.last.value = team.value; }; // as in JudoShiai: what was written there is gone
  dialog(c.name, [form(["Team:", team]), make("div", { className: "who" }, make("div", {}, make("span"), make("span", { textContent: _("Last Name:") }), make("span", { textContent: _("First Name:") })), ...who.map((w) => make("div", {}, make("b", { textContent: w.t }), w.last, w.first)))], async () => {
    const name = team.value.trim(), r = await ask("team", { cat: c.i, name, members: who.map((w) => ({ last: w.last.value, first: w.first.value })) });
    if (!r.ok) return /^already exists!/.test(r.error) ? `${_("Team")} ${name} ${_("already exists!")}` : tell(r.error);
    open.add(c.name);
    draw();
    toast(`${_("Team")} ${name} ${_("is added")}`);
    if (extra().teams) { // deviation D-195
      team.value = "";
      for (const w of who) { w.last.value = ""; w.first.value = w.t; }
    }
    team.focus();
    return " ";
  });
  $("box-ok").textContent = _("New");
  $("box").addEventListener("close", () => { $("box-ok").textContent = "OK"; }, { once: true });
  team.focus();
}
const closing = (then) => { $("box").addEventListener("close", () => setTimeout(then, 0), { once: true }); };
const classes = (c) => props.edit(c, c.event ? () => addTeams(c) : null);

// A system as it is in a list to choose from: its number, and which one it is among one's own.
const choice = (s) => `${s.n} ${s.table ?? 0}`;

function editCategory(c, teams = "") {
  if (c?.team) return editTeam(c);
  const name = input(c?.name ?? ""), system = select(list.systems.map((s) => [choice(s), common.system(s)]), choice({ n: c?.wanted ?? 0, table: c?.table })), group = input(c?.group ?? 0, { inputMode: "numeric" });
  const on = select([[0, "?"], ...Array.from({ length: list.mats }, (_x, i) => [i + 1, `T ${clubs.mat(i + 1)}`])], c?.mat ?? 0);
  const members = c?.event ? Object.assign(check(false), { disabled: list.people.filter((p) => p.cat === c.name).length < 2 }) : null;
  if (c && drawn(c)) system.disabled = true;
  const was = system.value;
  dialog(_("Category"), [form(["Category:", name], ["System:", system], ["Tatami:", on], ["Group:", group], ...(members ? [["Create default members:", members]] : []))], async () => {
    const body = { index: c?.i ?? 0, ...(teams ? { teams } : {}) };
    if (!c || name.value.trim() !== c.name) body.name = name.value;
    if (system.value !== was && system.value) [body.wanted, body.table] = system.value.split(" ").map(Number);
    if (whole(on) !== (c?.mat ?? 0)) body.mat = whole(on);
    if (whole(group) !== (c?.group ?? 0)) body.group = whole(group);
    if (c && body.name && open.has(c.name)) open.add(name.value.trim());
    if (Object.keys(body).length > 1) {
      const r = await ask("category", body);
      if (!r.ok) return tell(r.error);
    }
    if (members?.checked) {
      const r = await ask("team", { cat: c.i, default: true });
      if (!r.ok) return tell(r.error);
    }
    if (teams) { const k = list.cats.find((k) => k.name === name.value.trim()); if (k) closing(() => classes(k)); }
    return "";
  }, [_("Print"), saveAnd(() => { const k = list.cats.find((k) => k.name === name.value.trim()); if (k?.i) results.sheets("sheets", [k]); })], [_("Edit"), () => c?.i ? classes(c) : note(_("Save it first."))]);
  if (!touch.matches || !c) name.focus();
}
function search() {
  const q = input("", { placeholder: _("Last Name"), aria: { "aria-label": _("Last Name") } }), hits = make("div", { className: "hits" });
  const look = () => {
    const t = q.value.trim().toLowerCase(), found = !t ? [] : groupsAll().filter((p) => p.last.toLowerCase().startsWith(t)).slice(0, 8);
    hits.replaceChildren(...Array.from({ length: 8 }, (_x, i) => found[i]
      ? make("button", { type: "button", textContent: `${found[i].last}, ${found[i].first}, ${found[i].club}${found[i].country ? `/${found[i].country}` : ""}, ${found[i].cat}`, onclick: () => { const p = found[i]; $("box").close(); open.add(p.cat); chosen = new Set([anchor = `p${p.i}`]); draw(); $("body").querySelector(".on")?.scrollIntoView({ block: "nearest" }); editPerson(p); } })
      : make("button", { type: "button", disabled: true, textContent: " " })));
  };
  q.oninput = look;
  look();
  dialog(_("Search"), [q, hits]);
  q.focus();
}
const groupsAll = () => { const at = new Map(list.cats.map((c, i) => [c.name, i])); return list.people.toSorted((a, b) => at.get(a.cat) - at.get(b.cat)); };

function move(who = people()) {
  if (!who.length) return;
  const to = select(list.cats.filter((c) => c.name).map((c) => [c.name, c.name]), who[0].cat);
  dialog(_("Move Competitors to Category"), [form(["Category:", to])], async () => {
    const r = await ask("move", { list: who.map((p) => p.i), to: to.value });
    if (!r.ok) return tell(r.error);
    open.add(to.value);
    draw();
    if (r.n === 1 && who.length === 1) toast(`${who[0].last} ${_("moved to")} ${to.value}`);
    else many(r, "moved to");
    return "";
  });
}

/* files */
// Before the first competition nobody has said which country's rules: the language is a good guess.
const files = () => fetch("main/files").then((r) => r.json());
async function newFile() {
  const name = input();
  dialog(_("New Tournament"), [form(["Name:", name])], async () => {
    const r = await ask("new", { name: name.value });
    if (!r.ok) return tell(r.error);
    fresh();
    $("box").addEventListener("close", properties, { once: true });
    return "";
  });
  name.focus();
}
const fresh = () => { day.forget(); open.clear(); chosen.clear(); anchor = null; tab = "Competitors"; draw(); };
async function openFile() {
  const f = await files(), pick = make("input", { type: "file", accept: touch.matches ? "" : ".shi", hidden: true });
  const take = async (name, anyway = false) => {
    const r = await ask("open", { name, anyway });
    if (several.old(r.error)) return several.anyway(name, r.error, () => take(name, true)); // deviation D-154
    if (!r.ok) return note(tell(r.error));
    $("box").close();
    fresh();
  };
  pick.onchange = async () => {
    const one = pick.files[0];
    if (!one) return;
    note("...");
    const r = await fetch(`main/upload?name=${encodeURIComponent(one.name)}`, { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: one }).then(async (r) => ({ ok: r.ok, ...(await r.json()) })).catch(() => ({ error: "Not saved" }));
    pick.value = "";
    if (r.ok) await take(r.name); else note(tell(r.error));
  };
  const when = new Intl.DateTimeFormat(document.documentElement.lang, { dateStyle: "long" });
  dialog(_("Open Tournament"), [make("div", { className: "hits" }, ...f.files.map((x) => make("button", { type: "button", textContent: `${x.name}, ${when.format(new Date(`${x.date}T12:00`))}`, onclick: () => take(x.name) }))),
    make("p", { textContent: _(f.files.length ? "The files are in the program's folder on the computer in the hall. From another computer or tablet you can send in a file." : "There are no files here yet.") }), pick], null,
  [_("Send in a file"), () => pick.click()]);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
}
const properties = () => props.properties();
const sure = (title, text, act) => dialog(title, [make("p", { textContent: _(text) })], async () => { await act(); return ""; });
const quit = () => sure(_("Quit"), "Close the competition? Then JudoShiai can open the file.", async () => { const r = await ask("close"); if (!r.ok) toast(tell(r.error)); });

/* preferences */
// deviation D-163: also the order, which the original changes by dragging the heading only
function columns() {
  const list = make("div", { className: "cols" });
  let now, ticks;
  const fill = (focus) => {
    const all = now.filter((k) => !ONLY[k] || extra()[ONLY[k]]);
    list.replaceChildren(...all.map((k, i) => {
      const name = _(COLUMNS.find((c) => c[0] === k)[1]), fixed = k === "last";
      const go = (by, sign, text) => make("button", { type: "button", textContent: sign, disabled: fixed || !all[i + by] || all[i + by] === "last", aria: { "aria-label": `${_(text)}: ${name}` }, onclick: () => {
        now = now.filter((x) => x !== k);
        now.splice(now.indexOf(all[i + by]) + (by > 0), 0, k);
        fill([k, by]);
      } });
      const row = make("div", {}, make("label", { className: "sw" }, ticks[k], make("span", { textContent: name })), go(-1, "↑", "Move up"), go(1, "↓", "Move down"));
      ticks[k].disabled = fixed;
      if (focus?.[0] === k) setTimeout(() => { const b = row.children[focus[1] < 0 ? 1 : 2]; (b.disabled ? row.children[focus[1] < 0 ? 2 : 1] : b).focus(); });
      return row;
    }));
  };
  const begin = (o, gone) => {
    now = inOrder(o).map(([k]) => k);
    ticks = Object.fromEntries(now.map((k) => [k, check(k === "last" || !gone.has(k))]));
    fill();
  };
  begin(order, hidden);
  dialog(_("Show"), [list], async () => { keepColumns(now, new Set(now.filter((k) => !ticks[k].checked))); return ""; }, [_("Reset to Defaults"), () => begin([], new Set(AWAY))]);
}
// deviation D-162: says when nobody has the number, and comes back for the next card when the competitor is closed
function scan() {
  const code = input("", { autocapitalize: "off", spellcheck: false });
  const look = () => {
    const text = code.value.trim(), all = list.people, one = all.find((p) => p.id && p.id === text), its = text && !one ? all.filter((p) => p.coach && p.coach === text) : [];
    code.value = "";
    note("");
    if (!text) return;
    const p = one ?? all.find((p) => p.i === parseInt(text, 10)), at = text.indexOf("W");
    if (!p && !its.length) return note(`${_("Nobody with that number")}: ${text}. ${_("The number is not in this competition. The field is empty and ready for the next card.")}`);
    if (its.length) results.cards(its.map((p) => p.i)); else editPerson(p, "?", at < 0 ? "" : text.slice(at + 1));
    const back = () => $("box").addEventListener("close", () => setTimeout(() => { if ($("box").open) back(); else if (list) scan(); }, 120), { once: true });
    back();
  };
  dialog(_("Bar code search"), [form(["Type the barcode:", code])], async () => { look(); return $("box-note").textContent || " "; });
  code.focus();
}
async function password() {
  await state();
  if (!access.local) return dialog(_("Password"), [make("p", { textContent: _("This is done on the computer in the hall.") })]);
  const word = input("", { type: "password", autocomplete: "new-password" });
  dialog(_("Password"), [make("p", { textContent: _("Other computers, tablets and phones need it to open the main program. Leave it empty to allow only this computer.") }), form(["New Password:", word])], async () => {
    const r = await send("main/password", { password: word.value });
    return r.ok ? "" : tell(r.error);
  });
  word.focus();
}
const extraOnline = (all) => all.find(([k]) => k === "online")[3].checked;
// Each with its name and what it does.
const EXTRAS = [["bar", "Search bar and filter", "Search name, club, country and category while typing, and show only those without a weight."], ["count", "Count the weighed", "Every category shows how many are weighed."], ["place", "Placing in a column of its own", "The place is shown in a column that can be sorted, not after the last name."], ["rest", "Rest time in Matches", "The time that is left of the rest is counted down at the next match on each mat."], ["site", "New page with the results", "The web pages get a new page with results, medals and next matches, made for phones too. The link Mobile leads to it."], ["weigh", "Right category at the weigh-in", "The scale asks when a weight is not right for the category: move or stay. The list gets a column that shows who is weighed right, who has moved and who has to. Everyone who has moved is remembered, with from where, to where and when."],
  ["rules", "Explain the rules", "In the properties of the competition there is a question mark at the rules of 2017, 2018 and 2025. It tells what they mean in the program."],
  ["online", "Show the results on the web", "The competition is shown at an address at CompDesk while it goes on. Nothing is sent before you have chosen what is shown and pressed Publish."],
  ["log", "Extended log", "Everything that is changed is written down: from what to what, in which program and on which screen. With search, filters and sorting, on the tab Log."],
  ["clubs", "Club list", "Change abbreviations and home towns in the program instead of in a text file. Clubs with almost the same name are shown, and can be merged: a club that is spelled in two ways is not kept apart in the draw."],
  ["import", "Show before import", "When everybody from another competition or a text file is added, a list is shown first: who is new, who is there already, and who has the same name as someone in another club."],
  ["several", "Several main programs", "Several computers work in the same competition at the same time. One of them is the main computer and has the file. The others show the same, and what is done there is saved on the main computer. Every connected computer also gets the copies, so that it can take over if the main computer stops. That never happens by itself."],
  ["teams", "Easier teams", "The window for a new team is emptied after every team. When somebody is changed in a match, those in the same team come first."],
  ["check", "Open from the check", "In Validate Database, press a warning to open the competitor."]];
async function extras() {
  await load();
  const all = EXTRAS.map(([k, t, s]) => [k, t, s, check(extra()[k])]);
  const say = make("p"), tellIt = () => { say.textContent = _(all.some(([, , , e]) => e.checked) ? "Extra functions are on." : "Nothing extra is on: just like JudoShiai."); };
  for (const [, , , e] of all) e.onchange = tellIt;
  tellIt();
  dialog(_("Extra functions"), [say, ...all.map(([, t, s, e]) => make("label", { className: "sw" }, e, make("b", { textContent: _(t) }), make("small", { textContent: _(s) })))], async () => {
    const web = extra().online, r = await ask("extras", Object.fromEntries(all.map(([k, , , e]) => [k, e.checked])));
    if (!r.ok) return tell(r.error);
    if (web !== extraOnline(all)) after = web ? online.turnedOff : online.turnedOn;
    await load();
    if (!extra().bar) { only = { q: "", unweighed: false }; $("q").value = ""; $("unweighed").checked = false; }
    draw();
    return "";
  }, [_("Turn all off"), () => { for (const [, , , e] of all) e.checked = false; tellIt(); }]);
}
$("q").oninput = () => { only.q = $("q").value.trim(); draw(); };
$("unweighed").onchange = () => { only.unweighed = $("unweighed").checked; draw(); };

/* menus */
const coloured = () => !!store(localStorage, "main-colors");
const sheetFollows = () => !!store(localStorage, "main-sheet");
const not = (name) => [_(name), later(_(name))];
const no = () => toast(_("No competition is open"));
// Everything but the files needs a competition.
const need = (act) => () => (list ? act() : no());
// Some things are only done on the main computer (deviation D-151).
const here = (act) => () => (several.away() ? toast(several.there()) : act());
const item = (name, act, key) => [_(name), act, undefined, false, touch.matches ? undefined : key];
const newPerson = need(() => { const id = [...chosen].at(-1); editPerson(null, !id ? "?" : id[0] === "c" ? id.slice(1) || "?" : person(id)?.cat || "?"); });
const newCategory = need(() => editCategory(null));
const run = (path, text) => need(async () => many(await ask(path), text));
// Draws the categories chosen, or all of them.
async function drawing(list) {
  const r = await ask("draw", { list });
  if (!r.ok) return toast(tell(r.error));
  toast((r.n ? `${r.n} ${_("categories drawn")}` : _("Nothing to draw")) + (r.not?.length ? `. ${_("Cannot be drawn by this program yet")}: ${r.not.slice(0, 5).join(", ")}${r.not.length > 5 ? "..." : ""}` : ""));
}
const says = async (path, body) => { const r = await ask(path, body); if (!r.ok) toast(tell(r.error)); };
const chosenRows = (c) => { const all = list.cats.filter((k) => k.i && chosen.has(`c${k.name}`)); return all.length ? all : [c]; };
const chosenCats = (c) => chosenRows(c).map((k) => k.i);
const drawn = (c) => !!day.day?.cats.find((k) => k.i === c.i)?.n;
const begun = (c) => !!day.day?.cats.find((k) => k.i === c.i)?.all.done;
const rowMenu = (c, before) => [
  item("Expand All", () => { open = new Set(list.cats.map((c) => c.name)); draw(); }), item("Collapse All", () => { open.clear(); draw(); }), null,
  [dots("Move Competitors to Category"), () => move()],
  ...(!drawn(c) ? [item("Move Competitors Here", async () => { if (before.length) many(await ask("move", { list: before.map((p) => p.i), to: c.name }), "moved to"); }), ...(c.team ? [] : [not("Compose Unofficial Category"), null,
    item("Draw Selected", () => drawing(chosenCats(c))), item("Draw and Print Selected", () => results.drawAndPrint(chosenRows(c))), item("Draw Manually", () => day.drawByHand(c.i, false))]), null]
    : begun(c) ? [] : [null, item("Remove Drawing", () => says("undraw", { index: c.i })), item("Edit Drawing", () => day.drawByHand(c.i, true)), null]),
  not("Copy Competitors"), ...(drawn(c) ? [] : [item("Remove Competitors", async () => many(await ask("remove", { list: people().map((p) => p.i) }), "removed. They can be restored.")), null]),
  item("Show Sheet", () => day.showSheet(c.i)), ...(c.i ? [item("Print Selected Sheets (Printer)", () => results.sheets("sheets", chosenRows(c))), item("Print Selected Sheets (PDF)", () => results.sheets("sheets", chosenRows(c), true)),
    item("Print Selected Weigh-in Sheets", () => results.sheets("weigh", chosenRows(c))), item("Print Selected Medal Sheets", () => results.sheets("medal", chosenRows(c)))] : []),
  item("Print Selected Accreditation Cards", () => { // in the order of the list
    const shown = groups().flatMap((k) => k.people), some = shown.filter((p) => chosen.has(`p${p.i}`) || chosen.has(`c${p.cat}`));
    results.cards((some.length ? some : shown.filter((p) => p.cat === c.name)).map((p) => p.i));
  }), null,
  [dots("Move Matches"), () => day.moveRounds(c.i)], null, not("Random Weigh-In..."), null, ...(c.i ? [[dots("Color"), () => props.paint(chosenRows(c))]] : [not("Color...")]),
];
setMenus({
  tournament: () => [item("New Tournament", here(newFile)), item("Open Tournament", here(openFile)), ...several.menu().map((i) => i && [dots(i[0]), i[1]]), item("Properties", need(properties)), item("Tournament Backup", need(safety.backup)), item("Validate Database", need(safety.check)), item("Load Custom Systems", need(imports.systems)), null, not("SQL Dialog"), null, item("Quit", here(need(quit)))],
  competitors: () => [item("New Competitor", newPerson, "Ins"), item("Search Competitor", need(search), "Ctrl+F"), ...(extra().weigh ? [[dots("Moved competitors"), need(allMoves)]] : []), null, item("Select From Another Shiai", need(imports.choose)), item("Add From a Text File", need(imports.textFile)), item("Add All From Another Shiai", need(imports.all)), item("Update Weights From Another Shiai", need(imports.weights)), null,
    item("Remove Unweighted", run("unweighted", "without a weight removed. They can be restored.")),
    item("Restore Removed", need(async () => { const r = await ask("restore"); if (r.ok && !r.n) toast(_("Nobody to restore")); else many(r, "restored"); })),
    item("Delete Removed", here(need(() => sure(_("Delete Removed"), "Delete those who are removed for good?", run("delete", "deleted"))))), null, item("Bar Code Search", need(() => scan())), ...(extra().clubs ? [item("Club list", need(() => clubs.list()))] : []), null, item("Print Accreditation Cards", need(() => results.cards([]))), null,
    [`JSON: ${_("Read From Directory")}`, need(imports.json)], [`JSON: ${_("Write To File")}`, need(imports.write)]],
  categories: () => [item("New Category", newCategory), item("New Team Category", need(() => editCategory(null, "event"))), item("New Team", need(() => editTeam(null))), item("Remove Empty", run("empty", "empty categories removed")), item("Create Categories", run("create", "got a category")), null,
    item("Init Colors", need(() => says("paint"))), [_("Show Colors"), () => { store(localStorage, "main-colors", coloured() ? "" : "1"); draw(); }, coloured()], null, item("Print All", need(() => results.all(false))), item("Print All (PDF)", need(() => results.all(true))), item("Print Matches (CSV)", need(() => results.matches(list.name || file.replace(/\.shi$/, "")))), null, item("Properties", need(() => props.groups())), null, item("Place to one Tatami", need(() => says("place", { mats: 1 }))),
    ...Array.from({ length: Math.max(0, (list?.mats ?? 3) - 1) }, (_x, i) => { const t = _("Place to %d Tatamis").replace("%d", i + 2); return [t, need(() => says("place", { mats: i + 2 }))]; })],
  drawing: () => [item("Draw All Categories", need(() => drawing([])))],
  results: () => [item("Print All (Web And PDF)", need(() => results.site())), item("Print Schedule", need(async () => results.schedule((await fetch("main/general").then((r) => r.json())).time))), not("Copy to Server"), not("Run Script"), item("GDPR", need(() => results.limits())), ...(extra().online ? [[dots("Show on the web"), here(need(() => online.open()))]] : [])],
  pref: () => [not("Communication"), item("Language Selection", () => $("lang").click()), ...["Club Text Selection", "Name Format", "Sheet Layout"].map((t) => item(t, need(clubs.look))), item("Show", columns), null,
    [_("Automatic Sheet Update"), () => store(localStorage, "main-sheet", sheetFollows() ? "" : "1"), sheetFollows()], [_("Mirror Tatami Order"), () => { store(localStorage, "main-mirror", day.mirrored() ? "" : "1"); draw(); }, day.mirrored()], [_("Alpha tatami (eg. A, B, etc.)"), need(() => clubs.change({ letters: !clubs.format().letters })), !!clubs.format().letters],
    [_("Automatic Match Delay"), async () => { await send("main/delay", { on: !!settings.still }); await load(); }, !settings.still], null, item("Password", password), item("Scale Serial Interface", async () => { await load(); cable.dialog(settings.mainSerial, settings.mainScale, async (is) => { const r = await ask("serial", is); await load(); return r; }); }), item("Move Medal Matches", need(clubs.medals)), null,
    [dots("Extra functions"), here(extras)]],
  help: () => [item("Manual", () => dialog(_("Manual"), [make("p", { textContent: _("Double click a row to open it, or touch it on a tablet or phone. The right button, or a finger held on the row, gives more to choose from. Everything is saved at once.") })])),
    item("About", () => about("JudoShiaiGO"))],
});
document.addEventListener("keydown", (e) => {
  if ($("box").open || !access?.in) return;
  const key = e.key.toLowerCase(), ctrl = e.ctrlKey || e.metaKey;
  if (ctrl && key === "f" && list) search();
  // deviation D-33
  else if ((e.key === "Insert" || ctrl && key === "n") && list) newPerson();
  else return;
  closeMenu();
  e.preventDefault();
});

/* the way in */
const state = async () => { access = await fetch("main/state").then((r) => r.json()); };
function door() {
  $("body").replaceChildren(make("div", { className: "none" }, ...(access.password ? [make("p", { textContent: _("Write the password for the main program.") }), entry()]
    : [make("p", { textContent: _("To use the main program from here, someone has to set a password for it on the computer in the hall: Preferences, Password.") })])));
  for (const b of document.querySelectorAll("nav button[aria-haspopup]")) b.hidden = true;
}
function entry() {
  const word = input("", { type: "password", autocomplete: "current-password", aria: { "aria-label": _("Password:") } }), wrong = make("p", { className: "miss", aria: { role: "alert" } });
  return make("form", { onsubmit: async (e) => {
    e.preventDefault();
    const r = await send("main/login", { password: word.value }).catch(() => ({ error: "No contact" }));
    if (r.ok) location.reload(); else { wrong.textContent = tell(r.error); word.select(); }
  } }, make("div", { className: "go" }, word, make("button", { textContent: _("Log in") })), wrong);
}
day.start({ input, extra, print: (c) => results.sheets("sheets", [c]), draw, ask, toast, tell, dialog, form, select, not, item, sheetFollows, colours: () => coloured() ? list.colors : null, tab: () => tab, categories: () => list.cats, go: (t) => { tab = t; draw(); } });
several.start({ dialog, form, input, check, ask, tell, toast, extra, draw, clear: () => fresh() });
online.start({ dialog, form, select, input, ask, tell });
safety.start({ dialog, form, input, ask, tell, toast, extra, person: (i) => person(`p${i}`), titles: { ...props.TITLES, ...Object.fromEntries(EXTRAS.map(([k, t]) => [k, t])) }, ticks: new Set(Object.values(props.TICKS).flat().map(([k]) => k)), systems: () => list?.systems ?? [],
  // The check is made again when the window is closed: the warning may be gone.
  edit: (i) => { $("box").close(); setTimeout(() => { editPerson(person(`p${i}`)); $("box").addEventListener("close", () => setTimeout(safety.check, 0), { once: true }); }, 0); } });
clubs.start({ dialog, select, check, input, ask, mats: () => list.mats, tell, toast, drawn: () => list.cats.filter((c) => day.day?.cats.some((d) => d.i === c.i && d.pages)) });
imports.start({ touch, dialog, select, check, input, tell, toast, extra, mat: clubs.mat, refresh: fetchList, edit: (i) => editPerson(person(`p${i}`)), show: (name) => { open.add(name); draw(); } });
props.start({ after: closing, dialog, form, select, input, check, ask, tell, toast });
results.start({ dialog, form, select, input, ask, toast, drawing, });
await state();
speakFirst({ tournament: "Tournament", competitors: "Competitors", categories: "Categories", drawing: "Drawing", results: "Results", pref: "Preferences", help: "Help" }, () => { safety.language(); several.language(); if (access.in) draw(); else door(); });
small.onchange = draw;
await load();
if (access.in) {
  $("tabs").hidden = false;
  listen("main/events", show, async () => {
    lamp("down");
    await state().catch(() => {});
    if (!access.in) location.reload();
  });
} else {
  $("tabs").hidden = true;
  $("lamp").hidden = true;
}
