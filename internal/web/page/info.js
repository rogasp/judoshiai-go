// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judoinfo/main.c and menus.c in JudoShiai, see NOTICE.
const common = await import("./common.js" + new URL(import.meta.url).search);
const { $, store, make, _, own, send, lamp, listen, setMenus, notYet, box, field, speakFirst, settings, load, follow, node, ownAddresses, about } = common;

const MATS = 20, LINES = [10, 6, 3], [NORMAL, , HORIZONTAL] = [0, 1, 2];

/* What this screen has chosen. Kept on the screen, as JudoInfo keeps it on its computer. */
const mine = { view: NORMAL, mirror: false, red: false, tree: false, bare: false, mats: [], font: "Arial", layout: false, flags: false, time: false, club: "" };
try {
  const kept = JSON.parse(store(localStorage, "info") ?? "{}");
  for (const k of Object.keys(mine)) if (typeof kept[k] === typeof mine[k]) mine[k] = kept[k];
  mine.mats = mine.mats.filter((n) => Number.isInteger(n) && n > 0 && n <= MATS);
} catch { /* not ours: start from the beginning */ }
const keep = (change) => { Object.assign(mine, change); store(localStorage, "info", JSON.stringify(mine)); draw(); };
// An extra function is used when the organiser allows it and this screen has chosen it.
const extra = (k) => settings.info?.[k] && mine[k];

let view = null, seen = {}, tab = 0;

const matName = (n) => (view?.alpha ? String.fromCharCode(64 + n) : String(n));
// The mats this screen has chosen. Until then JudoInfo shows the ones that have matches.
const chosen = () => (mine.mats.length ? [...mine.mats] : (view?.mats ?? []).filter((m) => m.live).map((m) => m.number)).sort((a, b) => a - b);
// Green until the first winner, as in JudoInfo.
const isSeen = (n, r) => (seen[n] ?? "0-0") === r.key;
const rowsOf = (n) => view?.mats.find((m) => m.number === n)?.rows ?? [];

/* a round is a type, a half and a number in one */
function round(r, word) {
  if (!r) return "";
  const n = r & 0xff, half = { 0x1000: " 1", 0x2000: " 2" }[r & 0xf000] ?? "";
  return { 0: `${word("Round")} ${n}`, 1: word("Round Robin"), 2: word("Repechage"), 3: word("Semifinal") + half, 4: word("Bronze") + half, 5: word("Silver medal match"), 6: word("Final") }[(r >> 8) & 15] ?? "";
}
const mmss = (s) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
const clock = (t) => new Date(t * 1000).toLocaleTimeString("sv", { hour: "2-digit", minute: "2-digit" });
const resting = (r) => (r.restEnd ? Math.max(0, Math.ceil((r.restEnd - Date.now()) / 1000)) : 0);
// deviation D-15
const flag = (p) => (extra("flags") && p.flag ? make("img", { className: "f", src: `flag/${p.flag}.svg`, alt: "" }) : "");
// deviation D-17
const ours = (p) => (extra("club") && p?.club && p.club === mine.club ? " mine" : "");
// Counts down by itself: only the text changes, so that a finger never loses what it is on.
const countdown = (r, text, element) => { element.dataset.end = r.restEnd; element.dataset.text = text; element.textContent = text.replace("%", mmss(resting(r))); return element; };

/* as JudoInfo */
function oldMat(n, lines) {
  const mat = make("div", { className: "mat" }, make("h3", { textContent: `${own("Tatami")} ${matName(n)}` }));
  mat.dataset.mat = n;
  const person = (p, c) => make("div", { className: p ? c + ours(p) : "" },
    ...(p ? [make("span", { textContent: p.first }), make("b", { textContent: p.last }), make("span", {}, flag(p), p.club)] : []));
  rowsOf(n).slice(0, lines).forEach((r, k) => {
    if (k === 0) {
      mat.append(make("div", { className: `m pw${isSeen(n, r) ? " ok" : ""}` }, make("div", { textContent: own("Prev. winner:") }), make("div"),
        make("b", { textContent: r.label }), person(r.blue, "")));
      return;
    }
    const rest = k === 1 && resting(r) > 0, say = make("span");
    if (rest) countdown(r, "** % **", say);
    else say.textContent = r.first && !r.round ? own("Category starts") : round(r.round, own);
    mat.append(make("div", { className: "m" }, make("b", { textContent: r.label }),
      make("div", { className: `rd${rest ? " w" : r.first ? " s" : ""}` }, say, extra("time") && r.start ? make("span", { className: "tm", textContent: `${_("about")} ${clock(r.start)}` }) : ""),
      person(r.blue, ""), person(r.white, "bl")));
  });
  return mat;
}

// deviation D-14
/* the new layout */
function newMat(n, count) {
  const rows = rowsOf(n), last = rows[0], section = make("section");
  section.dataset.mat = n;
  const known = (p) => p && (p.last || p.first);
  section.append(make("h3", {}, make("span", { textContent: `${common.lang.code === "sv" ? _("Mat") : common.lang.texts.Tatami ?? _("Mat")} ${matName(n)}` }),
    make("small", { className: last && isSeen(n, last) ? "ok" : "", textContent: known(last?.blue) ? `${_("Winner")}: ${last.blue.first} ${last.blue.last}` : "" })));
  const person = (p, c) => (known(p)
    ? make("div", { className: `p ${c}${ours(p)}` }, make("div", { className: "n" }, make("b", { textContent: p.last }), ` ${p.first}`), flag(p), make("div", { className: "k", textContent: p.club }))
    : make("div", { className: `p ${c} none` }, make("div", { textContent: _("Not known yet") })));
  const when = (r, k, before) => {
    const e = make("em"), start = extra("time") && r.start ? (k > 2 ? `${_("about")} ` : "") + clock(r.start) : "";
    if (resting(r)) return countdown(r, [before, _("rest"), "%"].filter(Boolean).join(" "), e);
    e.textContent = [before, start].filter(Boolean).join(" ");
    return e;
  };
  const head = (r, k, before) => make("header", {}, make("b", { textContent: r.category }), make("span", { textContent: round(r.round, _) }), when(r, k, before));
  rows.slice(1, 3).forEach((r, i) => section.append(make("div", { className: `card${i ? "" : " now"}` }, head(r, i + 1, _(i ? "Get ready" : "Now")), person(r.blue, "a"), person(r.white, "z"))));
  const short = (p) => make("span", { className: ours(p).trim() }, p ? flag(p) : "", known(p) ? `${p.last} ${p.first}` : _("Not known yet"));
  rows.slice(3, 3 + count).forEach((r, i) => section.append(make("div", { className: "row" }, head(r, i + 3, ""), make("div", { className: "two" }, short(r.blue), short(r.white)))));
  if (rows.length < 2) section.append(make("div", { className: "row" }, make("header", { textContent: _("No matches yet") })));
  return section;
}

// deviation D-13
/* JudoShiai's own picture of the bracket, new when the match that is on changes */
let picture = null;
function bracket(n) {
  const rows = rowsOf(n), src = rows.length > 1 ? `info/sheet?mat=${n}&lang=${common.lang.code}&k=${rows[0].key}_${rows[1].key}` : "";
  if (!src) return "";
  if (picture?.dataset.src !== src) {
    picture = make("img", { className: "t", src, alt: _("Show bracket") });
    picture.dataset.src = src;
    // JudoShiai hangs up when it is busy: ask again while it is the same match.
    picture.onerror = (e) => { e.target.hidden = true; setTimeout(() => { if (picture === e.target) { picture = null; draw(); } }, 5000); };
  }
  return picture;
}

// deviation D-10
function draw() {
  document.body.classList.toggle("bare", mine.bare);
  if (!view) return;
  let mats = chosen();
  if (mine.mirror) mats.reverse();
  const one = innerWidth < 560 && mats.length > 1; // a phone: one mat at a time
  $("tabs").hidden = !one;
  if (one) {
    if (!mats.includes(tab)) tab = mats[0];
    $("tabs").replaceChildren(...mats.map((n) => make("button", { textContent: `${own("Tatami")} ${matName(n)}`, aria: { "aria-pressed": String(n === tab) }, onclick: () => { tab = n; draw(); } })));
    mats = [tab];
  }
  const { clientWidth: W, clientHeight: H } = $("board"), n = mats.length;
  if (!n) {
    $("board").replaceChildren(make("p", { className: "none-yet", textContent: _("No matches yet") }));
    return;
  }
  let g;
  if (extra("layout")) {
    const u = Math.min(H / 33, W / n / 18), free = H / u - 20, tall = free > 7 * 4.2;
    const count = Math.max(0, Math.min(7, Math.floor(free / (tall ? 4.2 : 3))));
    g = make("div", { className: `new${tall ? " tall" : ""}` }, ...mats.map((m) => newMat(m, count)));
    g.style.setProperty("--u", `${u}px`);
    g.style.setProperty("--c2", mine.red ? "#d3222a" : "#1a5fd6");
    g.style.gridTemplateColumns = `repeat(${n},minmax(0,1fr))`;
  } else {
    const wide = mine.view === HORIZONTAL && !one, tree = mine.tree && !wide && n === 1 && innerWidth >= 560, lines = LINES[mine.view];
    g = make("div", { className: `old${wide ? " horiz" : ""}${tree ? " tree" : ""}`, dir: "ltr" }, ...mats.map((m) => oldMat(m, lines)));
    g.style.setProperty("--b", `${H / (4 * (lines + 0.25) * (wide ? 2 : 1))}px`);
    g.style.setProperty("--c", mine.red ? "#f00" : "#00f");
    g.style.fontFamily = `${JSON.stringify(mine.font)},Arial,"Liberation Sans",sans-serif`;
    if (wide) {
      const half = Math.ceil(n / 2);
      g.style.gridTemplateRows = "1fr 1fr";
      g.style.gridTemplateColumns = `repeat(${half},minmax(0,1fr))`;
      mats.forEach((m, i) => { // the first above, the second below it; mirrored, the first pair is on the right
        const c = Math.floor((mine.mirror ? n - 1 - i : i) / 2), up = (mine.mirror ? n - 1 - i : i) % 2 === 0;
        g.children[i].style.gridArea = `${up ? 1 : 2} / ${mine.mirror ? half - c : c + 1}`;
      });
    } else g.style.gridTemplateColumns = tree ? "25%" : `repeat(${n},minmax(0,1fr))`;
    if (tree) g.append(bracket(mats[0]));
  }
  $("board").replaceChildren(g);
}
setInterval(() => {
  let done = false;
  for (const e of $("board").querySelectorAll("[data-end]")) {
    const left = Math.max(0, Math.ceil((Number(e.dataset.end) - Date.now()) / 1000));
    if (left) e.textContent = e.dataset.text.replace("%", mmss(left));
    else done = true;
  }
  if (done) draw();
}, 250);

// deviation D-11
/* A press on a match turns the winner green until there is a new one. A press on the heading hides the menu. */
$("board").addEventListener("click", (e) => {
  const n = Number(e.target.closest("[data-mat]")?.dataset.mat);
  if (!n) return;
  if (e.target.closest("h3") && !e.target.closest("small")) return keep({ bare: !mine.bare });
  if (!e.target.closest(".m,small") || !rowsOf(n).length) return;
  seen[n] = rowsOf(n)[0].key;
  draw();
});
$("board").addEventListener("contextmenu", (e) => { e.preventDefault(); send("info/again", {}).catch(() => {}); });
document.addEventListener("keydown", (e) => {
  if (e.ctrlKey && e.key.toLowerCase() === "m") { e.preventDefault(); keep({ bare: !mine.bare }); }
});
new ResizeObserver(draw).observe($("board"));

/* menus */
const flip = (k) => () => keep({ [k]: !mine[k] });
setMenus({
  pref: () => [
    [_("Full screen mode"), full, !!document.fullscreenElement], null,
    ...["Normal display", "Small display", "Horizontal display"].map((t, i) => [_(t), () => keep({ view: i }), mine.view === i, true]), null,
    [_("Mirror tatami order"), flip("mirror"), mine.mirror], [_("Red background"), flip("red"), mine.red],
    [_("Communication node"), node], [_("Own IP addresses"), ownAddresses], null,
    [_("Show bracket"), flip("tree"), mine.tree],
    ...Array.from({ length: MATS }, (x, i) => i + 1).map((n) => [`${_("Show Tatami")} ${matName(n)}`, () => {
      keep({ mats: mine.mats.includes(n) ? mine.mats.filter((m) => m !== n) : [...mine.mats, n] });
    }, mine.mats.includes(n)]), null,
    [_("Write to file"), toFile], [_("SVG Templates"), () => notYet(_("SVG Templates"))], [_("Font"), font], null,
    [_("Extra functions") + "...", extras],
  ],
  help: () => [
    [_("Manual"), () => box(_("Manual"), [make("p", { textContent: _("Hide the menu: Ctrl+M, or touch the name of a mat.") })])],
    [_("About"), () => about("JudoInfo")],
  ],
});
function full() {
  if (document.fullscreenElement) document.exitFullscreen();
  else if (document.documentElement.requestFullscreen) document.documentElement.requestFullscreen().catch(() => {});
  else box(_("Full screen mode"), [make("p", { textContent: _("Not possible in this browser.") })]);
}
// deviation D-12
function toFile() {
  const n = chosen()[0] ?? 1, path = `info/matches.csv?mat=${n}&lines=${LINES[mine.view]}`;
  box(_("Write to file"), [make("p", { textContent: _("The matches of the first mat shown, as a file that is always up to date:") }),
    make("p", {}, make("a", { href: path, download: `mat-${n}.csv`, textContent: new URL(path, location.href).href }))]);
}
function font() {
  const [name, row] = field(_("Font"), { value: mine.font, maxLength: 60 });
  name.setAttribute("list", "fonts");
  const list = make("datalist", { id: "fonts" }, ...["Arial", "Arial Narrow", "Calibri", "DejaVu Sans", "Helvetica", "Roboto", "Segoe UI", "Tahoma", "Times New Roman", "Verdana"].map((value) => make("option", { value })));
  box(_("Font"), [row, list], async () => { keep({ font: name.value.trim() || "Arial" }); return ""; });
}
const EXTRAS = [["layout", "New layout", "The match that is on is the largest, then those who should get ready."], ["flags", "Flags", "The flag of the country at the name."],
  ["time", "Approximate time", "Counted from how long the matches have taken so far."], ["club", "Highlight a club", ""]];
async function extras() {
  await load();
  const allowed = settings.info ?? {}, here = {}, hall = {};
  const line = (into, k, title, more, checked) => {
    into[k] = make("input", { type: "checkbox", checked });
    return make("label", { className: "sw" }, into[k], make("b", { textContent: _(title) }), make("small", { textContent: more && _(more) }));
  };
  const clubs = [...new Set([mine.club, ...(view?.mats ?? []).flatMap((m) => m.rows).flatMap((r) => [r.blue?.club, r.white?.club])].filter(Boolean))].sort((a, b) => a.localeCompare(b));
  const club = make("select", { aria: { "aria-label": _("Highlight a club") } }, make("option", { value: "", textContent: _("None") }), ...clubs.map((c) => make("option", { value: c, textContent: c })));
  club.value = mine.club;
  const some = EXTRAS.filter(([k]) => allowed[k]);
  const [word, pass] = field(_("Password:"), { type: "password" });
  const open = make("details", { open: !some.length }, make("summary", { textContent: _("The screens may use") }),
    ...EXTRAS.map(([k, t]) => line(hall, k, t, "", !!allowed[k])), ...(settings.password ? [pass] : []));
  box(_("Extra functions"), [
    ...(some.length ? some.map(([k, t, more]) => (k === "club" ? make("label", { className: "row" }, make("b", { textContent: _(t) }), club) : line(here, k, t, more, mine[k])))
      : [make("p", { textContent: _("The organiser has not turned on any extra functions.") })]), open], async () => {
    const want = Object.fromEntries(EXTRAS.map(([k]) => [k, hall[k].checked]));
    const fresh = EXTRAS.map(([k]) => k).filter((k) => want[k] && !allowed[k]);
    if (EXTRAS.some(([k]) => want[k] !== !!allowed[k])) {
      if (!(await send("info/extras", { ...want, password: word.value })).ok) return _("Wrong password!");
      await load();
    }
    // The one who allows it wants to see it, so it comes on here at once. A club has to be chosen first.
    keep({ ...Object.fromEntries([...Object.entries(here).map(([k, e]) => [k, e.checked]), ...fresh.filter((k) => k !== "club").map((k) => [k, true])]), club: club.value });
    if (fresh.includes("club")) setTimeout(extras);
    return "";
  });
  $("box-extra").textContent = _("Turn all off");
  $("box-extra").onclick = () => { for (const e of Object.values(here)) e.checked = false; club.value = ""; };
  $("box-extra").hidden = !some.length;
}

$("lamp").onclick = node;
speakFirst({ pref: "Preferences", help: "Help" }, () => draw());
lamp("wait");
await load();
listen("info/events", (v) => {
  const now = Date.now();
  for (const m of v.mats) for (const r of m.rows) if (r.rest) r.restEnd = now + r.rest * 1000;
  const same = JSON.stringify(v, (k, x) => (k === "rest" || k === "restEnd" ? undefined : x)), before = view?.same;
  view = Object.assign(v, { same });
  lamp(v.light);
  follow(v.rev, draw);
  // Nothing new: leave the screen alone, but keep the clocks right.
  if (same !== before || v.mats.some((m) => m.rows.some((r) => r.rest))) draw();
}, () => lamp("down"));
