// SPDX-License-Identifier: GPL-3.0-or-later
{
const $ = (id) => document.getElementById(id);
const still = matchMedia("(prefers-reduced-motion: reduce)").matches;

/* texts */
const SV = { n3: "Vad som är nytt", q0: "Standard", q1: "Sök på namn", r0: "Standard", r1: "Ny tavla", m1: "Det här har vi lagt till", m2: "Allt är avstängt från början. Arrangören slår på det som passar hallen, en sak i taget.", m3: "Klockans kontrollpanel på en platta: stora knappar, och ångra för senaste poängen.", m4: "Och mer är på väg.", m5: "Saknas något i din hall? Berätta på GitHub.",
  n1: "Döm en match", n2: "Vad som är klart", h: "Sköt judohallen från vilken skärm som helst", hp: "Tävlande, lottning, våg, infotavla och klocka. Ett program på en dator, och varje platta, mobil och tv öppnar det som en webbsida.", b1: "Döm en match", b2: "Prova själv",
  s1: "Vågen, nu med sökning", s2: "Skriv ID, skriv vikten, tryck OK. Svaret visar direkt om den tävlande hamnar i en annan klass än den anmälda.", s3: "Inget ID till hands? Två bokstäver av efternamnet räcker.",
  i1: "Tavlan du känner, och en ny", i2: "Den börjar i layouten du känner. Slå på den nya, så blir matchen som pågår störst, med flaggor och tiden då varje match väntas.", k0: "Standard", k1: "Ny layout", i3: "Alla mattor får plats på tv:n, en matta i taget på mobilen.",
  c1: "Du sköter klockan", c2: "Tryck, och titta på poängtavlan i hallen.", c3: "Den nya tavlan har stora namn, flaggor och shido som kort.",
  w1: "Byt en skärm i taget", w2: "Det fungerar ihop med JudoShiai. Börja med vågen, behåll resten och fortsätt när du vill.", d0: "sköter tävlingen", d1: "Vågen", d2: "Infotavlan", d3: "Klockan",
  p1: "Vad som är klart, och inte", p2: "Tidigt skede: inte använt på en riktig tävling än, så ha en reserv till hands.",
  o1: "Fritt och öppet", o2: "Använd det, läs det, ändra det. Licensen är GPL version 3 eller senare.", o4: "Har du kört det på en träning? Berätta hur det gick, även när allt gick bra.", o5: "Se koden på GitHub", o6: "Det här är en alfa, för dig som gillar att testa. Just nu bygger du programmet själv och behöver vara van vid Docker. Senare blir det en fil att ladda ner och starta.", o7: "Kopiera",
  f: "Copyright 2026 Roger Aspelin med flera. Byggt på JudoShiai, Copyright 2006-2026 Hannu Jokinen, 2023-2025 Steve Horvath. Alla tävlande som visas är påhittade." };
const EN = {};
document.querySelectorAll("[data-t]").forEach((e) => { EN[e.dataset.t] = e.textContent; });
const PLAN = [["y", "The scale", "Vågen", "Weigh-in with or without a cable to the scale, labels, several scales at once", "Invägning med eller utan kabel till vågen, etiketter, flera vågar samtidigt"], ["y", "Judogi control", "Dräktkontroll", "Scan or type the number, OK or NOK, and the clock sees it at once", "Skanna eller skriv numret, OK eller NOK, och klockan ser det direkt"], ["y", "The info board", "Infotavlan", "Matches to come on every mat, and the bracket", "Kommande matcher på varje matta, och trädet"], ["y", "The clock", "Klockan", "Points, holds, golden score, results sent on at once", "Poäng, fasthållning, golden score, resultat direkt vidare"],
  ["y", "Competitors", "Tävlande", "Open a .shi file, add and edit athletes and categories", "Öppna en .shi-fil, lägg till och ändra tävlande och klasser"], ["y", "Draw and matches", "Lottning och matcher", "Pools and knockout with repechage, match order, sheets and places", "Pooler och utslagning med återkval, matchordning, blad och placeringar"], ["y", "The competition day", "Tävlingsdagen", "Correct a result, move and delay matches, draw by hand", "Rätta ett resultat, flytta och skjut upp matcher, lotta för hand"], ["y", "Results", "Resultat", "Printing, web pages with the results and a timetable", "Utskrifter, resultatsida för webben och tidtabell"]];
const ADDED = [["The scale", "Vågen", ["Search by last name", "Sök på efternamn"], ["Change competitors at the scale", "Ändra tävlande vid vågen"], ["Clear the weight when the scale is empty", "Töm vikten när vågen är tom"]], ["The info board", "Infotavlan", ["New layout, with the match that is on the largest", "Ny layout, med pågående match störst"], ["Flags", "Flaggor"], ["The time each match is expected", "Tiden då varje match väntas"], ["Your own club stands out", "Den egna klubben syns tydligare"]], ["The clock", "Klockan", ["New scoreboard with large names", "Ny poängtavla med stora namn"], ["Control panel for tablets and phones", "Kontrollpanel för platta och mobil"], ["Undo", "Ångra"], ["Flags", "Flaggor"], ["Wait for the judogi control", "Vänta på dräktkontrollen"]], ["Judogi control", "Dräktkontroll", ["Touch the name instead of scanning", "Tryck på namnet i stället för att skanna"]]];
let sv = navigator.language.startsWith("sv");
const PAD = [["w", "i", "Ippon"], ["w", "w", "Waza-ari"], ["w", "y", "Yuko"], ["w", "s", "Shido"], ["b", "i", "Ippon"], ["b", "w", "Waza-ari"], ["b", "y", "Yuko"], ["b", "s", "Shido"]];
function speak() {
  document.documentElement.lang = sv ? "sv" : "en";
  document.querySelectorAll("[data-t]").forEach((e) => { e.textContent = (sv ? SV : EN)[e.dataset.t]; });
  $("lang").textContent = sv ? "English" : "Svenska"; $("lang").lang = sv ? "en" : "sv";
  $("list").replaceChildren(...PLAN.map(([c, en, s, de, ds]) => {
    const li = document.createElement("li"); li.className = c;
    for (const [tag, text] of [["b", sv ? s : en], ["span", sv ? ds : de], ["i", c === "y" ? (sv ? "Klart att prova" : "Ready to try") : c === "w" ? (sv ? "Byggs nu" : "Being built") : (sv ? "Sedan" : "Later")]]) li.append(Object.assign(document.createElement(tag), { textContent: text }));
    return li;
  }));
  $("added").replaceChildren(...ADDED.map(([en, se, ...all]) => {
    const li = document.createElement("li"), ul = document.createElement("ul");
    ul.append(...all.map((x) => Object.assign(document.createElement("li"), { textContent: x[+sv] })));
    li.append(Object.assign(document.createElement("b"), { textContent: sv ? se : en }), ul);
    return li;
  }));
  $("pad").replaceChildren(...[["t", "", ""], ["n", "", sv ? "Ny match" : "New match"], ...PAD].map(([side, what, text]) => {
    const b = Object.assign(document.createElement("button"), { textContent: text, className: side });
    if (what) b.ariaLabel = `${text}, ${side === "w" ? (sv ? "vit" : "white") : (sv ? "blå" : "blue")}`;
    b.onclick = () => (side === "t" ? toggle() : side === "n" ? fresh() : point(side, what));
    if (side === "t") b.id = "run";
    return b;
  }));
  paint();
}
$("lang").onclick = () => { sv = !sv; speak(); };
$("copy").onclick = () => navigator.clipboard?.writeText($("code").textContent).then(() => { $("copy").textContent = sv ? "Kopierat" : "Copied"; }, () => getSelection().selectAllChildren($("code")));

/* the match on the scoreboard */
const canvas = (w, h) => Object.assign(document.createElement("canvas"), { width: w, height: h });
const faces = [canvas(1280, 720), canvas(1280, 720)];
let pen;
let m, shifts = null;
const blank = () => ({ i: 0, w: 0, y: 0, s: 0 });
function fresh() { m = { left: 240, on: false, over: "", w: blank(), b: blank() }; paint(); }
function toggle() { if (m.over) fresh(); m.on = !m.on; paint(); }
function point(side, what) {
  if (m.over) return;
  const me = m[side], other = m[side === "w" ? "b" : "w"];
  me[what]++;
  if (me.w === 2) { me.w = 0; me.i = 1; }
  if (me.s === 3) other.i = 1;
  if (me.i || other.i) { m.over = me.i ? side : side === "w" ? "b" : "w"; m.on = false; }
  paint();
}
const f = (s, w = 700) => { pen.font = `${w} ${s}px Archivo,Arial,sans-serif`; }, say = (x, X, Y, c, a = "center", max) => { pen.fillStyle = c; pen.textAlign = a; pen.fillText(x, X, Y, max); };
const fill = (c, x, y, w, h) => { pen.fillStyle = c; pen.fillRect(x, y, w, h); };
const end = () => (m.over ? (sv ? "SEGRARE" : "WINNER") : m.on ? "" : "MATTE");
function asBefore(clock) {
  fill("#000", 0, 0, 1280, 720);
  for (const [k, y, bg, ink, who] of [["w", 100, "#fff", "#000", "Å. Provholm, FIN"], ["b", 420, "#0a22e8", "#fff", "K. Mallberg, GER"]]) {
    fill(bg, 0, y, 690, 200);
    f(46); say(who, 24, k === "w" ? 76 : 676, "#fff", "start");
    ["i", "w", "y", "s"].forEach((p, n) => { f(p === "s" ? 120 : 168, 900); say(m[k][p], 92 + n * 168, y + (p === "s" ? 142 : 160), p === "s" ? "#ff8a1f" : ink); });
  }
  f(48); ["I", "W", "Y", "S"].forEach((x, n) => say(x, 92 + n * 168, 378, "#fff"));
  f(92, 900); say("U13-42", 985, 190, "#fff");
  f(230, 900); say(clock, 985, 450, m.on ? "#fff" : "#ffd23f", "center", 560);
  f(64, 900); say(end(), 985, 570, m.over === "w" ? "#fff" : m.over ? "#7fb2ff" : "#ffd23f");
}
function asNew(clock) {
  fill("#0a1222", 0, 0, 1280, 720);
  f(42, 900); say("U13-42", 28, 56, "#fff", "start"); f(27, 500); say(sv ? "Omgång 1" : "Round 1", 214, 54, "#fff", "start"); say(sv ? "Nästa: Exempelholm mot Demogren" : "Next: Exempelholm against Demogren", 1252, 54, "#b9c8e4", "end");
  for (const [k, y, bg, ink, who, club] of [["w", 84, "#fff", "#0a1222", "Provholm Åke", "Testilän Judo"], ["b", 402, "#1a5fd6", "#fff", "Mallberg Kalle", "JC Musterstadt"]]) {
    fill(bg, 0, y, 810, 318);
    f(80, 900); say(who, 28, y + 104, ink, "start", 760);
    if (k === "w") { fill("#c9d2e0", 27, y + 135, 58, 44); fill("#fff", 28, y + 136, 56, 42); fill("#002f6c", 28, y + 151, 56, 12); fill("#002f6c", 43, y + 136, 12, 42); } else ["#000", "#d00", "#ffce00"].forEach((c, n) => fill(c, 28, y + 136 + n * 14, 56, 14));
    f(36, 500); say(club, 102, y + 170, ink, "start");
    [["Ippon", "i", 28, 160], ["Waza-ari", "w", 204, 206], ["Yuko", "y", 426, 150]].forEach(([t, p, x, w]) => {
      pen.globalAlpha = m[k][p] ? 1 : .5; pen.strokeStyle = ink; pen.lineWidth = 3; pen.strokeRect(x, y + 204, w, 82);
      f(26, 500); say(t, x + 14, y + 254, ink, "start"); f(66, 900); say(m[k][p], x + w - 14, y + 268, ink, "end"); pen.globalAlpha = 1;
    });
    for (let n = 0; n < 3; n++) { if (m[k].s > n) fill(n === 2 ? "#e02020" : "#ffc400", 604 + n * 58, y + 212, 44, 66); pen.strokeStyle = m[k].s > n ? "#0a1222" : ink; pen.globalAlpha = m[k].s > n ? 1 : .4; pen.strokeRect(604 + n * 58, y + 212, 44, 66); pen.globalAlpha = 1; }
  }
  f(196, 900); say(clock, 1045, 400, m.on ? "#fff" : "#ffd23f", "center", 430);
  f(56, 900); say(end(), 1045, 510, m.over === "w" ? "#fff" : m.over ? "#7fb2ff" : "#ffd23f");
}
function paint() {
  const t = Math.ceil(m.left), clock = `${Math.floor(t / 60)}:${String(t % 60).padStart(2, "0")}`;
  pen = faces[0].getContext("2d"); asBefore(clock);
  pen = faces[1].getContext("2d"); asNew(clock);
  if ($("run")) $("run").textContent = m.over ? (sv ? "Nästa match" : "Next match") : m.on ? "Matte" : "Hajime";
  shifts?.clock.hang();
}
m = { left: 214, on: !still, over: "", w: { i: 0, w: 1, y: 0, s: 0 }, b: { i: 0, w: 0, y: 1, s: 1 } };
speak();
document.fonts?.load("900 20px Archivo").then(paint);

const bar = document.querySelector("header"), after = document.querySelector(".more");
addEventListener("scroll", () => bar.classList.toggle("solid", after.getBoundingClientRect().top < 70), { passive: true });

/* a screen as in JudoShiai, and with what we have added: one sweeps in over the other */
function shift(pick, w, h, looks) {
  const all = canvas(w, h), c = all.getContext("2d"), me = { all, face: null, to: 0, at: 0, wait: 0, chosen: false };
  me.hang = () => {
    const x = Math.round(w * (1 - (1 - me.at) ** 3)), full = (i) => i.complete !== false && i.width;
    if (full(looks[0])) c.drawImage(looks[0], 0, 0, w, h);
    if (x > 0 && full(looks[1])) { c.drawImage(looks[1], 0, 0, x * looks[1].width / w, looks[1].height, 0, 0, x, h); if (x < w) { c.fillStyle = "#ffd23f"; c.fillRect(x - 6, 0, 12, h); } }
    if (me.face) me.face.needsUpdate = true;
  };
  me.show = (n) => { me.to = n; me.wait = 0; [...$(pick).children].forEach((b, i) => { b.ariaPressed = String(i === n); }); if (still) { me.at = n; me.hang(); } };
  me.turn = (dt, here) => {
    if (me.at !== me.to) { me.at = me.to ? Math.min(1, me.at + dt / 1.1) : Math.max(0, me.at - dt / 1.1); me.hang(); }
    else if (still || me.chosen) return;
    else if (!here) { me.wait = 0; if (me.to) me.show(0); }
    else if ((me.wait += dt) > (me.to ? 6 : 3)) me.show(1 - me.to);
  };
  [...$(pick).children].forEach((b, n) => { b.onclick = () => { me.chosen = true; me.show(n); }; });
  for (const i of looks) i.addEventListener("load", () => { me.hang(); dispatchEvent(new Event("drawn")); });
  me.hang();
  return me;
}
const load = (src) => Object.assign(new Image(), { src });
shifts = { scale: shift("pickS", 780, 840, [load("scale.png"), load("scale-new.png")]), board: shift("pickB", 1650, 930, [load("board.png"), load("board-new.png")]), clock: shift("pickC", 1280, 720, faces) };

/* the hall */
const T = self.THREE, hall = $("hall");
let gl = null;
try { gl = new T.WebGLRenderer({ antialias: true, powerPreference: "high-performance" }); } catch { /* the blue stays */ }
if (gl) {
  hall.append(gl.domElement);
  gl.setPixelRatio(Math.min(devicePixelRatio, 1.75));
  gl.shadowMap.enabled = true; gl.shadowMap.type = T.PCFSoftShadowMap;
  gl.toneMapping = T.ACESFilmicToneMapping; gl.toneMappingExposure = 1.12;
  const scene = new T.Scene(); scene.background = new T.Color("#2458ad"); scene.fog = new T.Fog("#2458ad", 17, 46);
  const eye = new T.PerspectiveCamera(38, 1, .1, 90);
  scene.add(new T.HemisphereLight("#dfeaff", "#1b3f80", 1.7));
  const sun = new T.DirectionalLight("#fff4d6", 3.1); sun.position.set(-7, 14, 8); sun.castShadow = true; sun.shadow.mapSize.set(2048, 2048); sun.shadow.radius = 6; sun.shadow.bias = -.0006;
  Object.assign(sun.shadow.camera, { left: -13, right: 13, top: 13, bottom: -13, far: 40 }); scene.add(sun);
  const mat = (color, rough = .7, metal = 0) => new T.MeshStandardMaterial({ color, roughness: rough, metalness: metal });
  const add = (g, k, x, y, z, up = scene) => { const o = new T.Mesh(g, k); o.position.set(x, y, z); o.castShadow = o.receiveShadow = true; up.add(o); return o; };
  const box = (w, h, d, k, x, y, z, up) => add(new T.BoxGeometry(w, h, d), k, x, y, z, up);

  // the mat: yellow to fight on, blue around, laid in tiles of one metre by two
  const tiles = document.createElement("canvas"); tiles.width = tiles.height = 1792;
  { const c = tiles.getContext("2d"), u = 128;
    for (let x = 0; x < 14; x++) for (let z = 0; z < 7; z++) {
      const Z = z * 2 + (x % 2 ? 1 : 0);
      for (const zz of [Z, Z + 1]) { const inn = x > 2 && x < 11 && zz % 14 > 2 && zz % 14 < 11; c.fillStyle = inn ? ["#ffd23f", "#fbcb33"][(x + z) % 2] : ["#1d57b8", "#1b50ab"][(x + z) % 2]; c.fillRect(x * u, (zz % 14) * u, u, u); }
      c.strokeStyle = "#0c2a5a55"; c.lineWidth = 3; c.strokeRect(x * u, Z * u, u, 2 * u); if (Z === 13) c.strokeRect(x * u, -u, u, 2 * u);
    }
    c.fillStyle = "#0000000b"; for (let i = 0; i < 9000; i++) c.fillRect((i * 7919) % 1792, (i * 104729) % 1792, 5, 2); }
  const skin = new T.CanvasTexture(tiles); skin.colorSpace = T.SRGBColorSpace; skin.anisotropy = gl.capabilities.getMaxAnisotropy();
  box(14, .16, 14, [mat("#17469a"), mat("#17469a"), new T.MeshStandardMaterial({ map: skin, roughness: .82 }), mat("#17469a"), mat("#17469a"), mat("#17469a")], 0, .02, 0);
  const floor = add(new T.PlaneGeometry(120, 120), mat("#3f7bd6", .42, .05), 0, -.06, 0); floor.rotation.x = -Math.PI / 2; floor.castShadow = false;
  // the stand behind, in soft steps, and lamps in the roof
  for (let i = 0; i < 6; i++) box(44, .7, 1.5, mat(["#2a62bd", "#2459b0"][i % 2], .9), 0, .3 + i * .7, -13 - i * 1.5);
  const glow = new T.MeshBasicMaterial({ color: "#ffffff", fog: false });
  if (innerWidth > 800) for (let i = -3; i < 4; i++) { const l = add(new T.BoxGeometry(3.2, .08, .32), glow, i * 5.2, 11.2, -12); l.castShadow = false; }

  const dark = mat("#0a1220", .35, .4), steel = mat("#cfd8e6", .3, .7), white = mat("#f4f7fc", .5);
  const live = (o) => { o.face = new T.CanvasTexture(o.all); o.face.colorSpace = T.SRGBColorSpace; o.face.anisotropy = 8; return new T.MeshBasicMaterial({ map: o.face, toneMapped: false }); };
  let dirty = true;
  const screen = (w, h, k, up, z = .07) => { const p = add(new T.PlaneGeometry(w, h), k, 0, 0, z, up); p.castShadow = p.receiveShadow = false; return p; };

  // scoreboard
  const score = new T.Group(); score.position.set(0, 3.05, -5.9); scene.add(score);
  box(6.5, 3.76, .16, dark, 0, 0, 0, score); screen(6.3, 3.544, live(shifts.clock), score, .09);
  for (const x of [-2.2, 2.2]) { box(.14, 2.6, .14, steel, x, -2.1, -.16, score); box(.7, .08, 1.3, steel, x, -2.92, 0, score); }
  // out of the way while the info board is looked at
  score.traverse((o) => { if (o.material) { o.material = o.material.clone(); o.material.transparent = true; } });
  let gone = 0;
  const clear = (to, k) => { gone += (to - gone) * k; score.visible = gone < .97; score.traverse((o) => { if (o.material) o.material.opacity = 1 - gone; }); };
  // info board
  const tv = new T.Group(); tv.position.set(8.6, 2.5, -5.2); tv.rotation.y = -.42; scene.add(tv);
  box(5, 2.86, .14, dark, 0, 0, 0, tv); screen(4.86, 2.739, live(shifts.board), tv, .08); box(.16, 2.4, .16, steel, 0, -1.6, -.2, tv); box(1.7, .08, 1.1, steel, 0, -2.44, 0, tv);
  // the scale, and the tablet beside it
  const weigh = new T.Group(); weigh.position.set(11, 0, 2.6); weigh.rotation.y = -.5; scene.add(weigh);
  box(1.75, .2, 1.75, steel, -1.75, .08, .25, weigh); box(1.55, .05, 1.55, dark, -1.75, .2, .25, weigh);
  box(2.3, .1, 1.3, white, .75, 1.32, 0, weigh); for (const x of [-.25, 1.75]) for (const z of [-.5, .5]) box(.08, 1.32, .08, steel, x, .66, z, weigh);
  const pad = new T.Group(); pad.position.set(.75, 2.14, .05); pad.rotation.x = -.24; weigh.add(pad);
  box(1.62, 1.74, .07, dark, 0, 0, 0, pad); screen(1.5, 1.615, live(shifts.scale), pad, .04); const leg = box(.6, 1.2, .05, steel, 0, -.3, -.3, pad); leg.rotation.x = .5;

  // where the camera is at each stop: from, to, and how far the picture is pushed aside for the text
  const wide = () => !matchMedia("(max-width:800px),(max-aspect-ratio:1/1)").matches, far = () => Math.max(1, 1.9 / (innerWidth / innerHeight));
  const from = (o, local) => o.localToWorld(new T.Vector3(...local));
  scene.updateMatrixWorld(true);
  const STOPS = [
    () => (wide() ? [new T.Vector3(0, 6, 19.5), new T.Vector3(2.1, 2.1, -1), -.21, 0] : [new T.Vector3(-1.5, 7.5, 21), new T.Vector3(0, 2, -2), 0, -.27]),
    () => [from(weigh, wide() ? [.2, 2.5, 5.3] : [.75, 2.7, 8]), from(weigh, wide() ? [.15, 1.55, 0] : [.75, 2, 0]), wide() ? .2 : 0, wide() ? 0 : .22],
    () => [from(tv, [0, .1, wide() ? 8.2 * far() : Math.max(9, 15.5 * .5 * innerHeight / innerWidth)]), from(tv, [0, -.15, 0]), wide() ? -.21 : 0, wide() ? 0 : .22],
    () => [new T.Vector3(.6, 3.1, wide() ? 9.8 * far() - 5.9 : Math.max(6, 20 * .5 * innerHeight / innerWidth - 5.9)), new T.Vector3(0, 2.9, -5.9), wide() ? .2 : 0, wide() ? 0 : .22],
  ];
  const parts = [...document.querySelectorAll(".stop")];
  const now = { p: null, t: new T.Vector3(), x: 0, y: 0 };
  let W = 0, H = 0;
  const size = () => { W = hall.clientWidth; H = hall.clientHeight; gl.setSize(W, H, false); eye.aspect = W / H; dirty = true; };
  function aim(k) {
    const mid = scrollY + innerHeight * .5;
    let i = 0; parts.forEach((e, n) => { if (e.offsetTop <= mid) i = n; });
    frame.stop = i;
    const e = parts[i], f = Math.min(1, Math.max(0, (mid - e.offsetTop) / e.offsetHeight));
    const near = Math.max(0, (f - .72) / .28), q = i + 1 < parts.length ? .5 * near * near : 0, back = i > 0 && f < .28 ? .5 * (1 - f / .28) ** 2 : 0;
    const A = STOPS[i](), B = back ? STOPS[i - 1]() : STOPS[Math.min(i + 1, 3)](), u = back || q;
    const P = A[0].lerp(B[0], u), L = A[1].lerp(B[1], u), X = A[2] + (B[2] - A[2]) * u, Y = A[3] + (B[3] - A[3]) * u;
    P.y += Math.sin(u * Math.PI) * 1.4; P.z += Math.sin(u * Math.PI) * 3;
    clear(i === 2 && u < .3 ? 1 : 0, still ? 1 : k);
    if (!now.p) { now.p = P; now.t = L; now.x = X; now.y = Y; } else { now.p.lerp(P, k); now.t.lerp(L, k); now.x += (X - now.x) * k; now.y += (Y - now.y) * k; }
    eye.position.copy(now.p); eye.lookAt(now.t);
    eye.setViewOffset(W, H, now.x * W, now.y * H, W, H);
  }
  let last = performance.now();
  function frame(t) {
    requestAnimationFrame(frame);
    const dt = Math.min(.1, (t - last) / 1000); last = t;
    if (m.on) { const s = Math.ceil(m.left); m.left = Math.max(0, m.left - dt); if (Math.ceil(m.left) !== s) paint(); if (!m.left) m.on = false; }
    if (parts.at(-1).getBoundingClientRect().bottom < 0 || document.hidden) return; // out of sight
    if (still && !dirty && scrollY === frame.at) return;
    Object.values(shifts).forEach((o, n) => o.turn(dt, n + 1 === frame.stop));
    frame.at = scrollY; dirty = false;
    aim(still ? 1 : 1 - Math.exp(-dt * 4.2));

    gl.render(scene, eye);
  }
  addEventListener("resize", size); addEventListener("drawn", () => { dirty = true; }); size(); requestAnimationFrame(frame);
  if (still) for (const p of ["pickS", "pickB", "pickC"]) $(p).addEventListener("click", () => { dirty = true; });
  if (still) $("pad").addEventListener("click", () => { dirty = true; });
} else setInterval(() => { if (m.on) { m.left = Math.max(0, m.left - .25); paint(); } }, 250);
}
