// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judojudogi/main.c and menus.c in JudoShiai, see NOTICE.
const common = await import("./common.js" + new URL(import.meta.url).search);
const { $, store, make, _, own, send, lamp, listen, setMenus, box, field, speakFirst, settings, load, follow, node, ownAddresses, about } = common;

const MATS = 20, LINES = 26, MARK = ["", "✓", "✗"], SAY = ["", "OK", "NOK"];

// One station per tab, as the scale.
let station = store(sessionStorage, "judogi-station");
if (!station) {
  station = [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, "0")).join("");
  store(sessionStorage, "judogi-station", station);
}

/* What this screen has chosen. Kept on the screen, as JudoJudogi keeps it on its computer. No mat is chosen from the start. */
const mine = { mirror: false, mats: [] };
try {
  const kept = JSON.parse(store(localStorage, "judogi") ?? "{}");
  mine.mirror = kept.mirror === true;
  mine.mats = (kept.mats ?? []).filter((n) => Number.isInteger(n) && n > 0 && n <= MATS);
} catch { /* not ours: start from the beginning */ }
const keep = (change) => { Object.assign(mine, change); store(localStorage, "judogi", JSON.stringify(mine)); draw(); };
const extra = () => !!settings.judogi?.touch; // deviation D-86

let view = null, same = "", serial = -1;
const matName = (n) => (view?.alpha ? String.fromCharCode(64 + n) : String(n));
const finger = matchMedia("(pointer:coarse)"), narrow = matchMedia("(max-width:559px)");
const mmss = (s) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
const left = (m) => (m.restEnd ? Math.max(0, Math.ceil((m.restEnd - Date.now()) / 1000)) : 0);

/* the matches */
function person(p) {
  // deviation D-81
  if (!p || !p.last && !p.first) return make(extra() ? "button" : "div", { className: "p", ...(extra() ? { type: "button", disabled: true } : {}) });
  const e = make(extra() ? "button" : "div", { className: `p${p.index === view.index ? " now" : ""}${["", " ok", " nok"][p.judogi]}` },
    make("span", { textContent: p.first }), make("b", { textContent: p.last }), make("span", { textContent: p.club }));
  if (extra()) {
    e.type = "button";
    e.dataset.index = p.index;
    if (p.judogi) e.append(make("em", { textContent: MARK[p.judogi], aria: { role: "img", "aria-label": SAY[p.judogi] } }));
  }
  return e;
}
// deviation D-84
function what(m) {
  const e = make("i");
  if (left(m)) {
    e.className = "rest";
    e.dataset.end = m.restEnd;
    e.textContent = `** ${mmss(left(m))} **`;
  } else if (m.what) e.textContent = own(m.what);
  else if (m.first) { e.className = "first"; e.textContent = own("Category starts"); }
  return e;
}
function draw() {
  document.body.classList.toggle("x", extra());
  $("t-id").textContent = extra() ? _("ID or name:") : own("ID:");
  if (!view) return;
  const mats = [...mine.mats].sort((a, b) => a - b), columns = Math.ceil(mats.length / 2), board = $("board"), focus = document.activeElement?.dataset?.index;
  const all = mats.map((n, i) => {
    const e = make("section", {}, make("h3", { textContent: `Tatami ${matName(n)}` }), ...(view.mats[n - 1] ?? []).map((m) =>
      make("div", { className: "m" }, make("b", { textContent: m.label }), what(m), person(m.blue), person(m.white))));
    // The first above, the second below it. Mirrored, the first pair is on the right.
    if (!narrow.matches) e.style.gridArea = `${i % 2 + 1} / ${mine.mirror ? columns - Math.floor(i / 2) : Math.floor(i / 2) + 1}`; // deviation D-85
    return e;
  });
  board.style.gridTemplateColumns = narrow.matches ? "" : `repeat(${columns || 1},minmax(0,1fr))`;
  board.style.setProperty("--b", `${Math.max(finger.matches || narrow.matches ? 17 : 9, board.clientHeight / LINES)}px`);
  board.replaceChildren(...(narrow.matches && mine.mirror ? all.reverse() : all));
  if (focus) board.querySelector(`[data-index="${focus}"]`)?.focus({ preventScroll: true });
  // Everyone in these matches who is not approved in all of them.
  const wait = new Set(mats.flatMap((n) => view.mats[n - 1] ?? []).flatMap((m) => [m.blue, m.white]).filter((p) => p && p.judogi !== 1).map((p) => p.index));
  const some = mats.some((n) => (view.mats[n - 1] ?? []).some((m) => m.blue || m.white));
  $("left").hidden = !extra() || !some;
  $("left").textContent = wait.size ? `${wait.size} ${_("left to approve")}` : _("Everyone is approved");
  const who = $("who");
  who.className = view.what === "known" ? ["", "ok", "nok"][view.judogi] : "";
  who.textContent = { known: view.name, soon: _("No match soon! Please wait for a while."), unknown: _("Nobody has that number or name."), several: _("Choose who it is") }[view.what] ?? "?";
}
setInterval(() => {
  let done = false;
  for (const e of $("board").querySelectorAll("[data-end]")) {
    const s = Math.max(0, Math.ceil((Number(e.dataset.end) - Date.now()) / 1000));
    if (s) e.textContent = `** ${mmss(s)} **`;
    else done = true;
  }
  if (done) draw();
}, 250);
new ResizeObserver(draw).observe($("board"));
narrow.addEventListener("change", draw);

/* what is done */
const lost = () => lamp("down");
// With a finger the keyboard would cover the matches, where the next one is chosen.
const ready = () => { if (!extra() || !finger.matches) $("id").focus({ preventScroll: true }); };
$("ask").addEventListener("submit", async (e) => {
  e.preventDefault();
  const id = $("id").value.trim();
  if (id && await send("judogi/enter", { station, id, mats: mine.mats }).then((r) => r.ok, () => (lost(), false)) && $("id").value.trim() === id) $("id").value = "";
});
async function set(ok) {
  if (!view?.index) return;
  const index = view.index;
  await send("judogi/set", { station, index, ok }).catch(lost);
  ready();
}
$("ok").onclick = () => set(true);
$("nok").onclick = () => set(false);
const pick = (index) => send("judogi/pick", { station, index, mats: mine.mats }).catch(lost);
$("board").addEventListener("click", (e) => {
  const index = Number(e.target.closest("[data-index]")?.dataset.index);
  if (index) pick(index);
});
$("board").addEventListener("contextmenu", (e) => { e.preventDefault(); send("judogi/again", {}).catch(lost); });
function several(hits) {
  box(_("Choose who it is"), [make("div", { className: "hits" }, ...hits.map((p) => make("button", { type: "button", onclick: () => { $("box").close(); pick(p.index); } },
    make("b", { textContent: `${p.last} ${p.first}` }), make("span", { textContent: p.club }))))]);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
}

/* menus */
setMenus({
  pref: () => [
    [_("Full screen mode"), full, !!document.fullscreenElement], null,
    [_("Mirror tatami order"), () => keep({ mirror: !mine.mirror }), mine.mirror],
    [_("Communication node"), node], [_("Own IP addresses"), ownAddresses], null,
    ...Array.from({ length: MATS }, (x, i) => i + 1).map((n) => [`${_("Show Tatami")} ${matName(n)}`,
      () => keep({ mats: mine.mats.includes(n) ? mine.mats.filter((m) => m !== n) : [...mine.mats, n] }), mine.mats.includes(n)]), null,
    [`${_("Extra functions")}...`, extras], [own("Quit"), () => { location.href = "./"; }], // deviation D-85
  ],
  help: () => [
    [_("Manual"), () => box(_("Manual"), ["Choose the mats under Preferences. Scan or write the ID, and press OK or NOK when the name is shown.",
      "The mark belongs to the match: the judogi is checked again before the next one. Scan again to correct a mark.",
      "The right button on the matches asks for all of them again."].map((t) => make("p", { textContent: _(t) })))],
    [_("About"), () => about("JudoJudogi")],
  ],
});
function full() {
  if (document.fullscreenElement) document.exitFullscreen();
  else if (document.documentElement.requestFullscreen) document.documentElement.requestFullscreen().catch(() => {});
  else box(_("Full screen mode"), [make("p", { textContent: _("Not possible in this browser.") })]);
}
async function extras() {
  await load();
  const touch = make("input", { type: "checkbox", checked: extra() }), state = make("p");
  const any = () => { state.textContent = _(touch.checked ? "Extra functions are on." : "Nothing extra is on: just like JudoShiai."); };
  touch.onchange = any;
  any();
  const [word, pass] = field(_("Password:"), { type: "password" });
  box(_("Extra functions"), [state, make("label", { className: "sw" }, touch, make("b", { textContent: _("Touch the name") }),
    make("small", { textContent: _("Choose in the list instead of scanning, or search by name. Larger buttons, signs as well as colours, and how many are left.") })),
  make("p", { textContent: _("They are the same for all the screens.") }), ...(settings.password ? [pass] : [])], async () => {
    if (!(await send("judogi/extras", { touch: touch.checked, password: word.value })).ok) return _("Wrong password!");
    await load();
    draw();
    return "";
  });
}

/* start */
$("lamp").onclick = node;
speakFirst({ pref: "Preferences", help: "Help" }, draw);
lamp("wait");
await load();
draw();
ready();
listen(`judogi/events?station=${station}`, (v) => {
  const now = Date.now(), rest = (x) => JSON.stringify(x, (k, y) => (k === "rest" || k === "restEnd" ? undefined : y));
  for (const m of v.mats.flat()) if (m.rest) m.restEnd = now + m.rest * 1000;
  const is = rest(v);
  lamp(v.light);
  view = v;
  follow(v.rev, draw);
  if (is !== same || v.mats.flat().some((m) => m.rest)) { same = is; draw(); }
  if (v.serial !== serial && serial >= 0 && v.hits?.length) several(v.hits);
  serial = v.serial;
}, lost);
