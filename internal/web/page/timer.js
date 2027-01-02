// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judotimer/main.c, menus.c and comm.c in JudoShiai, see NOTICE.
const query = new URL(import.meta.url).search;
const common = await import("./common.js" + query);
const { $, store, make, _, own, lamp, listen, setMenus, notYet, closeMenu, box, field, speakFirst, settings, load, follow, node, ownAddresses, about } = common;
const { Engine, defaults, person, FIRST, SECOND } = await import("./engine.js" + query);
const boards = await import("./boards.js" + query);

const MATS = 20, HEARTBEAT = 3000, LEGENDS = ["?", "(T)", "(H)", "(C)", "(L)", "TH", "HT", "TT", "HH", "FG", "HM", "/HM\\", "KG", "/P\\", "T", "H", "S"];
const read = (where, key, start) => { try { return JSON.parse(store(where, key)) ?? start; } catch { return start; } };
const random = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, "0")).join("");

/* what this screen has chosen */
const mine = { mat: 0, layout: 6, format: 0, red: false, bare: false, slave: false, font: "Arial" };
// Two windows on one computer, the clock and the audience's, choose for themselves. A new window starts like the
// last one, but never as a slave and never without the menu.
const kept = { ...read(localStorage, "timer", {}), slave: false, bare: false, ...read(sessionStorage, "timer", {}) };
for (const k of Object.keys(mine)) if (typeof kept[k] === typeof mine[k]) mine[k] = kept[k];
const params = new URLSearchParams(location.search), asked = Number(params.get("mat")); // ?mat=2: two windows on one computer can have a mat each
const mat = asked >= 1 && asked <= MATS ? asked : mine.mat;
// deviation D-218
// The screen of the audience: looks like the clock that opened it, follows it, and can change nothing.
const audience = params.has("public") && mat > 0;
if (audience) Object.assign(mine, { mat, slave: true, bare: true });
const keep = (change) => { if (audience) return; Object.assign(mine, change); for (const s of [localStorage, sessionStorage]) store(s, "timer", JSON.stringify(mine)); build(); };
const extra = (k) => !!settings.timer?.[k];

/* the clock. The rules run here, so they go on when the network is gone */
const id = random(), before = store(sessionStorage, `timer-${mat}`) ?? "";
let engine = new Engine(happened, { opt: options() }), running = false; // running: this screen runs the clock
let epoch = 0, seq = 0, seen = "", view = null, nextNo = -1;
const log = [];

function options() {
  const o = read(localStorage, "timer-rules", {});
  return Object.fromEntries(Object.entries(defaults).map(([k, v]) => [k, typeof o[k] === typeof v ? o[k] : v]));
}

/* results wait on this screen until they have arrived. One that this screen did not make while it had the clock is
   never sent without asking: it may be yesterday's, and the numbers of the matches are the same each time */
const waitingKey = `timer-results-${mat}`;
let results = read(localStorage, waitingKey, []);
const fromHere = () => results.find((r) => r.by === id), others = () => results.find((r) => r.by !== id);
const drop = (r) => { results = results.filter((x) => x !== r); keepResults(); };
const keepResults = () => store(localStorage, waitingKey, JSON.stringify(results));
function happened(what, value) {
  if (what === "beep") return;
  const { cur } = engine.s, name = `${person(cur.blue1).last} - ${person(cur.white1).last}`;
  if (what === "result") {
    const score = (x) => `${x >> 16}${(x >> 12) & 15}${(x >> 8) & 15}/${x & 15}`;
    note(`${cur.cat1} ${name} ${score(value.blueScore)} - ${score(value.whiteScore)}`);
    results.push({ by: id, path: "timer/result", name: `${cur.cat1}: ${name}, ${score(value.blueScore)} - ${score(value.whiteScore)}`, body: { mat, rid: random(), result: value } });
  } else results.push({ by: id, path: "timer/cancel", name, body: { mat, rid: random(), ...value } });
  keepResults();
  setTimeout(deliver);
}
const note = (text) => { log.push(`${new Date().toLocaleTimeString("sv")} ${text}`); if (log.length > 500) log.shift(); };

async function post(path, body) {
  const r = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body), signal: AbortSignal.timeout?.(5000) });
  return { ok: r.ok, status: r.status, ...(await r.json().catch(() => ({}))) };
}

let delivering = false;
async function deliver() {
  if (delivering || !running) return;
  delivering = true;
  try {
    for (let one; running && (one = fromHere());) {
      const { path, body } = one, r = await post(path, { ...body, id });
      if (r.error === "taken") { await lostIt(); break; }
      if (!r.ok && r.error !== "state") break; // state: it can never be sent
      drop(one);
    }
  } catch { /* no network: they wait */ }
  delivering = false;
}

let telling = false, again = false, told = 0;
async function tell() {
  if (!running) return;
  if (telling) { again = true; return; }
  telling = true;
  const { s } = engine, winner = engine.winner(true);
  try {
    const r = await post("timer/state", { mat, id, epoch, seq, state: s, said: { text: boards.say(s.text), big: boards.sayBig(s.big, mine.format), winner, hikiwake: s.hikiwake ? own("Hikiwake") : "" } });
    told = Date.now();
    if (r.error === "taken") await lostIt();
    else if (fromHere()) deliver();
  } catch { /* no network: the clock goes on, and the newest state is sent when it is back */ }
  telling = false;
  if (again) { again = false; tell(); }
}

// deviation D-24
/* one screen runs the clock of a mat */
const record = `timer-clock-${mat}`;
const write = () => store(localStorage, record, JSON.stringify({ id, seq, wall: Date.now(), state: engine.s }));

async function take(force = false, first = false) {
  const v = await post("timer/take", { mat, id, before: first ? before : id, force });
  if (!v.ok) return false;
  epoch = v.epoch;
  if (!running) {
    const local = first ? read(localStorage, record, null) : null;
    if (local && local.id === before && before && local.seq >= v.seq) { // loaded again: this screen knows best
      engine = new Engine(happened, local.state);
      seq = local.seq;
      engine.pass(Math.max(0, (Date.now() - local.wall) / 1000));
    } else if (v.state) {
      engine = new Engine(happened, v.state);
      engine.pass(v.age);
      seq = v.seq;
    }
    seq = Math.max(seq, v.seq) + 1;
  }
  engine.s.opt.clocks = mine.layout === boards.CLOCKS_ONLY; // goes with what this screen shows
  if (first && before) for (const r of results) if (r.by === before) r.by = id; // loaded again
  running = true;
  store(sessionStorage, `timer-${mat}`, id);
  if (v.next && v.nextNo !== nextNo) { nextNo = v.nextNo; engine.next(v.next); }
  build();
  tell();
  deliver();
  if (first) unsent();
  return true;
}

// Someone else has the clock now, or the program in the hall has been started again and has forgotten us.
async function lostIt() {
  if (await take().catch(() => true)) return;
  if (!running) return;
  running = false;
  closeMenu();
  build();
  for (const r of results) r.by = "";
  keepResults();
  if (!unsent()) box(_("Another screen has taken over the clock."), [make("p", { textContent: _("Another screen runs this clock. This one follows it.") })]);
}
function unsent() {
  for (const r of results.filter((r) => r.by !== id && r.path !== "timer/result")) drop(r);
  const r = others(), done = () => { drop(r); setTimeout(unsent); };
  if (!r) return false;
  box(_("Result not sent"), [make("p", {}, make("b", { textContent: r.name })), make("p", { textContent: _("JudoShiai has not got this result from here. Send it only if the other screen has not.") })], async () => {
    if (!(await post(r.path, { ...r.body, id, force: true })).ok) return _("ERROR");
    done();
    return "";
  });
  $("box-ok").textContent = _("Send");
  $("box-extra").textContent = _("Throw away");
  $("box-extra").hidden = false;
  $("box-extra").onclick = () => { $("box").close(); done(); };
  return true;
}
function takeOver() {
  box(_("Take over the clock"), [make("p", { textContent: _(view?.silent ? "The screen that ran this clock has not been heard for a while." : "Another screen runs this clock. This one follows it.") }),
    make("p", { textContent: _("Then this screen runs the clock, from where it is now, and the other one follows.") })], async () => {
    if (!(await take(true))) return _("ERROR");
    keep({ slave: false });
    return "";
  });
  $("box-ok").textContent = _("Take over");
}
const leave = () => { if (running) fetch("timer/leave", { method: "POST", keepalive: true, headers: { "Content-Type": "application/json" }, body: JSON.stringify({ mat, id }) }).catch(() => {}); };
addEventListener("pagehide", () => { if (running) { write(); leave(); } });
addEventListener("pageshow", (e) => { if (e.persisted) location.reload(); });
function toMat(n) {
  keep({ mat: n });
  location.href = `timer?mat=${n}`;
}

/* on the screen */
let update = () => {}, built = "", shown = "";
const flags = {};
const now = () => ({ s: engine.s, seconds: engine.seconds, holding: engine.holding, shidos: engine.shidos, flags: extra("flags") ? flags : null });
const finger = matchMedia("(pointer:coarse)");
function build() {
  document.body.classList.toggle("bare", mine.bare);
  document.body.classList.toggle("follow", !running);
  away();
  $("follows").hidden = running || !mat;
  $("follows").textContent = _(view?.silent && view.owned ? "Silent" : "Follows");
  $("follows").classList.toggle("silent", !!view?.silent && view.owned);
  const layout = { layout: mine.layout, format: mine.format, red: mine.red, font: mine.font };
  if (!$("board").clientHeight) return;
  if (running && extra("panel") && finger.matches) update = boards.panel($("board"), now(), layout, extra("undo"));
  else if (extra("board")) update = boards.modern($("board"), now(), layout);
  else update = boards.original($("board"), now(), layout);
  built = still();
  update(now());
  shown = "";
  screens();
}
// What the board is built from. Everything else is only changed in place.
const still = () => { const { cur, switched, opt, pins } = engine.s; return JSON.stringify([cur, switched, opt.rules, pins]); };
function draw() {
  wait();
  if (still() !== built) build();
  else { update(now()); screens(); }
}

/* the winner, who is to fight, and the question about golden score */
function screens() {
  const { s } = engine, winner = engine.winner(true), is = [s.screen, running, s.screen === "ask" ? winner : 0, s.screen === "show" ? s.control : 0, common.lang.code].join();
  if (is === shown) return;
  shown = is;
  const f = $("full"), button = (textContent, onclick, className = "") => make("button", { textContent, onclick, className });
  const golden = s.screen === "golden" && running;
  if (golden) askGolden();
  else if ($("box").open && $("box").dataset.golden) $("box").close();
  f.hidden = s.screen !== "ask" && s.screen !== "show";
  if (f.hidden) return f.replaceChildren();
  const bar = make("div", { className: "ask" }), text = boards.lines(s, winner, mine.red);
  if (!running) bar.append("- - -");
  else if (s.screen === "show") bar.append(button("OK", () => did(() => engine.show(false)), "wide"));
  else {
    const legend = make("select", { aria: { "aria-label": _("Technique") } }, make("option", { value: 0, textContent: "" }), ...LEGENDS.map((textContent, value) => make("option", { value, textContent })));
    bar.append(make("span", { textContent: own("Start New Match?") }), button("OK", () => did(() => engine.answer(true, Number(legend.value)))), button(_("Cancel"), () => did(() => engine.answer(false))), legend);
  }
  f.classList.toggle("only", !text.length);
  f.replaceChildren(bar, ...text);
}
function askGolden() {
  const say = (t) => () => { did(() => engine.golden(t, extra("times"))); $("box").close(); };
  box(own("Start Golden Score?"), [make("div", { className: "gs" }, ...[["Auto", "auto"], [own("No Limit"), 0], ...[60, 90, 120, 150, 180, 240, 300].map((t) => [`${Math.floor(t / 60)}:${String(t % 60).padStart(2, "0")} ${_("min")}`, t])]
    .map(([textContent, t]) => make("button", { type: "button", textContent, onclick: say(t) })))]);
  $("box").dataset.golden = "1";
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
}
$("box").addEventListener("close", () => {
  $("box-ok").textContent = "OK";
  if (!$("box").dataset.golden) return;
  delete $("box").dataset.golden;
  if (running && engine.s.screen === "golden") did(() => engine.golden(null));
});

// deviation D-87
/* the clock waits for the judogi control, but not when we cannot hear that somebody is approved */
function gate() { engine.gate = running && extra("judogi") && $("lamp").dataset.is === "ok"; }
function wait() {
  gate();
  const who = running ? engine.unchecked : [], people = [person(engine.s.cur.blue1), person(engine.s.cur.white1)];
  const text = who.map((w) => people[w - 1].last).join(", ");
  if ($("judogi").hidden !== !text) $("judogi").hidden = !text;
  if (text && $("judogi-who").dataset.is !== text + common.lang.code) {
    $("judogi-who").dataset.is = text + common.lang.code;
    $("judogi-who").textContent = `${_("The judogi has not been checked:")} ${text}`;
    $("judogi-go").textContent = _("Start anyway");
  }
}
$("judogi-go").onclick = () => {
  const { cur } = engine.s, people = [person(cur.blue1), person(cur.white1)], who = engine.unchecked.map((w) => people[w - 1].last).join(", ");
  note(`${_("Started without judogi control:")} ${who}`);
  did(() => engine.anyway());
  $("judogi-go").blur(); // Space is the clock again
};
// No key may start the match by mistake, so the button never gets the focus: it takes a click or a finger.
$("judogi-go").onmousedown = (e) => e.preventDefault();

/* time. The state is sent when something has happened, not because time goes */
let last = performance.now(), hidden = 0, saved = 0;
const signature = () => JSON.stringify(engine.s, (k, v) => (k === "el" || k === "hel" || k === "left" || k === "past" ? undefined : v));
function pass() {
  const t = performance.now();
  engine.pass((t - last) / 1000);
  last = t;
}
// Something was pressed.
function did(what) {
  pass();
  gate();
  const was = JSON.stringify([engine.s.el, engine.s.hel, engine.s.past.length]);
  what();
  changed(JSON.stringify([engine.s.el, engine.s.hel, engine.s.past.length]) !== was);
}
function changed(sure) {
  draw();
  if (!running) return;
  const is = signature();
  if (is !== seen || sure) {
    seen = is;
    seq++;
    write();
    tell();
  } else if (Date.now() - told > HEARTBEAT) {
    told = Date.now();
    tell();
  }
  if (Date.now() - saved > 1000) { saved = Date.now(); write(); }
}
setInterval(() => { if (mat) { pass(); changed(false); } }, 100);
// A sleeping tablet may stop the clock that counts for us, but not the one on its wall.
document.addEventListener("visibilitychange", () => {
  if (document.hidden) hidden = Date.now() - performance.now();
  else {
    const slept = hidden ? (Date.now() - performance.now() - hidden) / 1000 : 0;
    if (slept > 2) engine.pass(slept);
    awake();
  }
});
// Needs a secure address, which the hall's own network seldom has. Then the tablet's own setting decides.
const awake = () => navigator.wakeLock?.request("screen").catch(() => {});

// deviation D-19
/* finger, mouse, wheel, keys */
const KEYS = { " ": "space", Enter: "hold", ArrowUp: "first", ArrowDown: "second", F1: "p10", F2: "p11", F3: "p12", F4: "p13", F5: "p20", F6: "p21", F7: "p22", F8: "p23", k: "p12", l: "p22" };
const DOES = { clock: "space", hold: "hold", first: "first", second: "second", next: "0" };
function press(a, minus = false) {
  if (audience) return;
  if (a === "menu") { if (mine.bare) keep({ bare: false }); return; }
  if (!running) { if (!mine.slave) takeOver(); return; }
  did(() => {
    if (a === "big") engine.s.big = null;
    else if (a === "undo") engine.undo();
    else if (a[0] === "p") engine.press(Number(a[1]), Number(a[2]), minus);
    else if (!minus) engine.key(DOES[a]);
  });
}
let hold = 0, down = null;
// deviation D-18
const long = () => { // held down: the browser's own menu may come before our time is up, and then ends the press
  const a = down;
  clearTimeout(hold);
  down = null;
  if (a?.[0] !== "p") return;
  press(a, true);
  navigator.vibrate?.(30);
};
const board = $("board"), part = (e) => e.target.closest("[data-a]")?.dataset.a;
board.addEventListener("pointerdown", (e) => {
  if (e.button) return;
  down = part(e) ?? null;
  clearTimeout(hold);
  if (down?.[0] === "p" && e.pointerType !== "mouse") hold = setTimeout(long, 550);
});
board.addEventListener("pointerup", (e) => {
  if (e.button) return;
  clearTimeout(hold);
  const a = down;
  down = null;
  if (a && part(e) === a) press(a, e.shiftKey);
  setTimeout(() => { if (board.contains(document.activeElement)) document.activeElement.blur(); }); // or Space would press it again
});
board.addEventListener("pointercancel", () => { clearTimeout(hold); down = null; });
board.addEventListener("click", (e) => { if (e.detail === 0 && part(e)) press(part(e)); }); // from the keyboard
board.addEventListener("contextmenu", (e) => {
  e.preventDefault();
  if (e.pointerType === "touch" || e.pointerType === "pen") long();
  else if (part(e)?.[0] === "p") press(part(e), true);
});
board.addEventListener("wheel", (e) => {
  if (!running) return;
  const a = part(e), cell = [...board.querySelectorAll('[data-a="clock"]')].indexOf(e.target), more = e.deltaY > 0 ? 1 : -1;
  if (a === "clock" && cell >= 0 && cell !== 1) did(() => engine.adjust(more * [60, 0, 10, 1][cell]));
  else if (a === "hold") did(() => engine.adjustHold(more));
}, { passive: true });
document.addEventListener("keydown", (e) => {
  if ($("box").open || !$("menu").hidden || e.altKey || e.metaKey) return;
  const key = e.key.length === 1 ? e.key.toLowerCase() : e.key, stop = () => e.preventDefault();
  if (audience) { if (key === "f" && !e.ctrlKey) full(); return; }
  if (e.ctrlKey && key === "m") { stop(); return keep({ bare: !mine.bare }); }
  if (!e.ctrlKey && key === "f") return full();
  if (!running || e.target.closest("nav,select")) return;
  if (!$("full").hidden) {
    if (key === "Enter" || key === " ") { stop(); if (!e.repeat) $("full").querySelector("button")?.click(); } else if (key === "Escape") { stop(); [...$("full").querySelectorAll("button")].at(-1)?.click(); }
    return;
  }
  if (e.ctrlKey) {
    const does = { c: setClocks, b: () => did(() => engine.decide("hantei", SECOND)), e: () => did(() => engine.decide("clear")), g: () => did(() => engine.key("9")), z: () => extra("undo") && did(() => engine.undo()) }[key];
    if (does) { stop(); if (!e.repeat) does(); }
    return;
  }
  if (e.target.closest("#board button") && (key === " " || key === "Enter")) return; // the button itself
  if (KEYS[key]) {
    stop();
    if (!e.repeat) did(() => engine.key(KEYS[key], e.shiftKey));
  } else if (/^[0-69]$/.test(key)) { if (!e.repeat) did(() => engine.key(key)); } else if (key === "t") did(() => engine.show());
});
new ResizeObserver(build).observe(board);
finger.addEventListener("change", build);

/* menus */
const can = (f) => () => (running ? did(f) : takeOver());
const rule = (k, v) => can(() => { engine.s.opt[k] = v; store(localStorage, "timer-rules", JSON.stringify(engine.s.opt)); });
const opt = (text, k) => [own(text), rule(k, !engine.s.opt[k]), engine.s.opt[k]];
const time = (text, key) => [own(text), can(() => engine.key(key)), undefined, undefined, key];
const decide = (text, what, w) => [own(text), can(() => engine.decide(what, w))];
const layout = (text, n) => [own(text), () => { if (running) rule("clocks", n === boards.CLOCKS_ONLY)(); keep({ layout: n }); }, mine.layout === n, true];
const later = (text) => [`${_(text)}...`, () => notYet(_(text))];
setMenus({
  contest: () => [time("Match duration: automatic", "0"), time("Match duration: 2 min (short pin times)", "1"), ...[2, 3, 4, 5].map((n) => time(`Match duration: ${n} min`, String(n))),
    [`${own("Golden Score")}...`, can(() => engine.key("9")), undefined, undefined, "9"], null,
    decide("Hantei: white wins", "hantei", FIRST), decide("Hantei: blue wins", "hantei", SECOND), decide("Hansoku-make to white", "hansoku", FIRST), decide("Hansoku-make to blue", "hansoku", SECOND),
    decide("Hikiwake", "hikiwake"), decide("Clear selection", "clear"), [own("Switch sides"), can(() => { engine.s.switched = !engine.s.switched; }), engine.s.switched], null,
    [own("View Log"), viewLog], [own("Show Competitors"), can(() => engine.show())], later("Replay Video")],
  pref: () => [[_("Red background"), () => keep({ red: !mine.red }), mine.red], [_("Full screen mode"), full, !!document.fullscreenElement, false, "F"],
    ...[[2025, "2025"], [2018, "2018"], [2017, "2017"], [2000, "Old"]].map(([code, text]) => [own(text), rule("rules", code), engine.s.opt.rules === code, true]),
    opt("Stop clock on Ippon", "stopIppon"), null, opt("Confirm New Match", "confirm"), [own("Confirm SVG File"), () => notYet(own("Confirm SVG File"))], null,
    opt("Show competitors", "names"), opt("Require judogi control", "judogi"), opt("No SOREMADE/IPPON texts", "quiet"), null,
    layout("Display layout 1", 1), layout("Display layout 2", 2), layout("Display layout 3", 3), layout("Display layout 4", 4), layout("Display layout 5", 6), layout("View clocks only", boards.CLOCKS_ONLY), later("Custom Layout File"), null,
    [`${own("Name format")}...`, names], [`${own("Contest area")}...`, whichMat], null,
    [`${_("Communication node")}...`, node], [`${_("Own IP addresses")}...`, ownAddresses], later("Video server"), [`${own("Set time")}...`, () => (running ? setClocks() : takeOver())], null,
    [own("Normal operation"), () => { if (mine.slave) keep({ slave: false }); if (!running) take().then((ok) => ok || takeOver(), () => {}); }, !mine.slave, true],
    [own("Slave mode"), () => { leave(); running = false; keep({ slave: true }); }, mine.slave, true],
    ...(extra("public") ? [[_("Open public screen"), publicScreen, shownToAll]] : []), null,
    later("Advertise"), later("Sound"), [`${_("Font")}...`, font], null, [`${_("Extra functions")}...`, extras]],
  help: () => [[_("Manual"), () => box(_("Manual"), ["Press the clock to start and stop it, and the digits below it for a hold. The question marks say who holds.",
    "Press a digit to give a point. Hold the finger on it, press it with the right button or hold Shift to take one away.",
    "Keys: Space clock, Enter hold, up and down who holds, F1 to F4 the first, F5 to F8 the second, 0 next match, 9 golden score, Ctrl+M hides the menu."].map((t) => make("p", { textContent: _(t) })))],
  [_("About"), () => about("JudoTimer")]],
});
function full() {
  if (document.fullscreenElement) document.exitFullscreen();
  else if (document.documentElement.requestFullscreen) document.documentElement.requestFullscreen().catch(() => {});
  else box(_("Full screen mode"), [make("p", { textContent: _("Not possible in this browser.") })]);
}
/* the screen of the audience, in a window of its own. The two windows talk to each other in the browser */
const windows = mat && "BroadcastChannel" in self ? new BroadcastChannel(`timer-public-${mat}`) : null, PUBLIC = `timer?mat=${mat}&public`;
let shownToAll = false;
const tellWindows = (what) => windows?.postMessage(what), wait300 = () => new Promise((done) => setTimeout(done, 300));
if (windows) windows.onmessage = ({ data }) => {
  if (audience) {
    if (data === "there?") tellWindows("here");
    if (data === "close") close();
  } else if (data === "here" || data === "gone") { shownToAll = data === "here"; away(); }
};
async function isShown() {
  shownToAll = false;
  tellWindows("there?");
  await wait300();
  return shownToAll;
}
async function publicScreen() {
  if (await isShown()) {
    tellWindows("close");
    if (await wait300().then(isShown)) box(_("Open public screen"), [make("p", { textContent: _("The browser does not let it be closed from here. Close its window.") })]);
    return;
  }
  away();
  // A tablet has one window at a time: the clock would be gone.
  if (finger.matches) return box(_("Open public screen"), [make("p", { textContent: _("Open this address on the screen that the audience sees:") }), make("p", {}, make("b", { className: "address", textContent: new URL(PUBLIC, location.href).href })), make("p", { textContent: _("Then press the board there for full screen.") })]);
  let place = "popup,width=960,height=540";
  if (window.getScreenDetails && window.screen.isExtended) try { // asks the first time
    const all = await window.getScreenDetails(), other = all.screens.find((s) => s !== all.currentScreen);
    if (other) place = `popup,left=${other.availLeft},top=${other.availTop},width=${other.availWidth},height=${other.availHeight}`;
  } catch { /* not allowed: the window is moved by hand */ }
  const open = () => !!window.open(PUBLIC, `timer-public-${mat}`, place);
  if (open()) return;
  box(_("Open public screen"), [make("p", { textContent: _("The browser stopped the window. Press Open, or allow windows from this address.") })], async () => (open() ? "" : _("The browser stopped the window. Press Open, or allow windows from this address.")));
  $("box-ok").textContent = _("Open");
}
// After a press on the other window the keys go there, and Space would not stop the clock.
function away() {
  if (!audience && shownToAll && !extra("public")) { shownToAll = false; tellWindows("close"); } // turned off
  const lost = running && shownToAll && !document.hasFocus();
  if ($("away").hidden === !lost) return;
  $("away").hidden = !lost;
  $("away").textContent = _("The keys do not reach the clock. Press here.");
}
$("away").onclick = () => { $("away").blur(); focus(); away(); };
addEventListener("focus", away);
addEventListener("blur", away);
function cover() {
  const all = document.fullscreenElement || matchMedia("(display-mode:fullscreen)").matches;
  $("cover").hidden = !audience || !!all;
  $("cover").firstChild.textContent = _("Press here for full screen");
  $("cover").lastChild.textContent = _("This screen only shows. The clock is run in the other window.");
}
if (audience) {
  document.body.classList.add("public");
  addEventListener("pagehide", () => tellWindows("gone"));
  for (const what of ["fullscreenchange", "resize"]) addEventListener(what, cover);
  $("cover").onclick = () => {
    $("cover").hidden = true; // stays away where the browser has no full screen
    Promise.resolve(document.documentElement.requestFullscreen?.()).catch(() => {});
  };
}
const viewLog = () => box(own("View Log"), [make("ul", { className: "log" }, ...log.toReversed().map((textContent) => make("li", { textContent })))]);
function names() {
  box(own("Name format"), boards.FORMATS.map((t, i) => make("label", { className: "radio" }, make("input", { type: "radio", name: "format", checked: mine.format === i, onchange: () => keep({ format: i }) }), own(t))));
}
function whichMat() {
  box(mat ? own("Contest area") : _("Which mat is this screen for?"), [make("div", { className: "mats" }, ...Array.from({ length: MATS }, (x, i) => i + 1).map((n) => make("button", { type: "button", textContent: n, aria: { "aria-pressed": String(n === mat) }, onclick: () => toMat(n) })))]);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = !mat;
}
function setClocks() {
  const digits = (max, value) => make("input", { inputMode: "numeric", pattern: "[0-9]*", maxLength: max, value, autocomplete: "off" });
  const [m, s, o] = [digits(2), digits(2), digits(2)], two = (n) => String(n).padStart(2, "0");
  const now = () => { // as it is, until someone writes something else
    const t = engine.seconds;
    [m.value, s.value, o.value] = t >= 3600 ? ["0", "00", "00"] : [Math.floor(t / 60), two(t % 60), two(Math.floor(engine.s.hel))];
  };
  now();
  let clock = false, hold = false;
  m.oninput = s.oninput = () => { clock = true; };
  o.oninput = () => { hold = true; };
  const step = (text, f) => make("button", { type: "button", textContent: text, onclick: () => { did(f); if (!clock && !hold) now(); } });
  const wide = (label, ...inside) => make("div", { className: "half" }, make("b", { textContent: label }), ...inside);
  box(own("Set clocks"), [wide(own("Clock:"), step("-1", () => engine.adjust(-1)), step("+1", () => engine.adjust(1))), wide(_("Pin time"), step("-1", () => engine.adjustHold(-1)), step("+1", () => engine.adjustHold(1))),
    make("hr"), wide(own("Clock:"), m, ":", s, make("b", { textContent: "Osaekomi:" }), o)], async () => {
    if (clock || hold) did(() => engine.setClocks(clock ? (Number(m.value) || 0) * 60 + (Number(s.value) || 0) : null, hold ? Number(o.value) || 0 : 0));
    return "";
  });
  $("box-cancel").textContent = _("Cancel");
}
function font() {
  const [name, row] = field(_("Font"), { value: mine.font, maxLength: 60 });
  name.setAttribute("list", "fonts");
  box(_("Font"), [row, make("datalist", { id: "fonts" }, ...["Arial", "Arial Narrow", "Calibri", "DejaVu Sans", "Helvetica", "Roboto", "Segoe UI", "Tahoma", "Verdana"].map((value) => make("option", { value })))],
    async () => { keep({ font: name.value.trim() || "Arial" }); return ""; });
}
const EXTRAS = [["panel", "Control panel", "Large buttons instead of the board, on tablets and phones."], ["board", "New board", "Large names, shido as cards and a bar for the hold."],
  ["times", "Add up golden scores", "The time of a match with several golden scores is all of it, not only the last one."],
  // deviation D-27
  ["undo", "Undo", "Takes back the last press. Ctrl+Z on a computer."], ["flags", "Flags", "The flag of the country at the name."],
  ["judogi", "The clock waits for the judogi control", "A match does not start until both judogi are approved. It can always be started anyway."],
  ["public", "Public screen", "A choice in the menu opens the board for the audience on screen 2."]];
async function extras() {
  await load();
  const on = settings.timer ?? {}, ticks = {}, state = make("p"), any = () => { state.textContent = _(Object.values(ticks).some((t) => t.checked) ? "Extra functions are on." : "Nothing extra is on: just like JudoShiai."); };
  const rows = EXTRAS.map(([k, title, more]) => {
    ticks[k] = make("input", { type: "checkbox", checked: !!on[k], onchange: any });
    return make("label", { className: "sw" }, ticks[k], make("b", { textContent: _(title) }), make("small", { textContent: _(more) }));
  });
  any();
  const [word, pass] = field(_("Password:"), { type: "password" });
  box(_("Extra functions"), [state, ...rows, make("p", { textContent: _("They are the same for all the clocks.") }), ...(settings.password ? [pass] : [])], async () => {
    if (!(await post("timer/extras", { ...Object.fromEntries(EXTRAS.map(([k]) => [k, ticks[k].checked])), password: word.value })).ok) return _("Wrong password!");
    await load();
    build();
    return "";
  });
  $("box-extra").textContent = _("Turn all off");
  $("box-extra").onclick = () => { for (const t of Object.values(ticks)) t.checked = false; any(); };
  $("box-extra").hidden = false;
}

/* start */
$("lamp").onclick = node;
$("follows").onclick = takeOver;
speakFirst({ contest: "Contest", pref: "Preferences", help: "Help" }, () => { build(); $("box-ok").textContent = "OK"; if (audience) cover(); if (running) tell(); });
lamp("wait");
await load();
build();
awake();
if (audience) { cover(); tellWindows("here"); } else isShown();
if (!mat) whichMat();
else {
  if (!asked) history.replaceState(null, "", `timer?mat=${mat}`);
  if (mine.mat !== mat && !mine.mat) keep({ mat });
  if (!mine.slave) await take(false, true).catch(() => {});
  listen(`timer/events?mat=${mat}&id=${id}`, (v) => {
    const silent = view?.silent, owned = view?.owned;
    view = v;
    lamp(v.light, v.waiting + results.length);
    follow(v.rev, build);
    if (Object.keys(v.flags ?? {}).some((c) => flags[c] !== v.flags[c])) { Object.assign(flags, v.flags); if (extra("flags")) build(); }
    if (running) {
      if (v.owned && !v.yours) lostIt();
      if (v.next && v.nextNo !== nextNo) { nextNo = v.nextNo; pass(); engine.next(v.next); changed(false); }
      return;
    }
    if (v.state) {
      engine = new Engine(() => {}, v.state);
      engine.pass(v.age);
      last = performance.now();
      draw();
    } else if (v.next && !v.owned) { engine.next(v.next); engine.show(false); draw(); }
    if (silent !== v.silent || owned !== v.owned) build();
  }, () => lamp("down", results.length));
}
