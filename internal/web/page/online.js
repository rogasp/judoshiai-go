// SPDX-License-Identifier: GPL-3.0-or-later
// Follows src/page/guide.js in CompDesk's program for the hall (https://github.com/rogasp/compdesk-hall), see NOTICE.
// deviation D-79: the results on the web while the competition goes on
const common = await import("./common.js" + new URL(import.meta.url).search);
const { $, make, _ } = common;

let main, plan, timer;
export const start = (o) => { main = o; };

const PICTURES = {
  standard: [["#fff","M0 0h160v90H0z"],["#003060","M48 6h64v5H48z"],["#c8d7e6","M5 18h36v7H5zm0 9h36v7H5zm0 9h36v7H5zm0 9h36v7H5z"],["#e0e8ef","M5 55h36v30H5z"],["#777","M52 20h22v3H52zm6 7h36v2H58zm0 6h30v2H58zm0 6h34v2H58zm-6 9h22v3H52zm6 7h38v2H58zm0 6h28v2H58zm0 6h33v2H58z"]],
  live: [["#f5f7fa","M0 0h160v90H0z"],["#0b1a3b","M0 0h160v24H0zM6 30h46v18H6zm51 0h46v18H57zm51 0h46v18h-46z"],["#fff","M6 7h58v6H6zm0 41h46v32H6zm51 0h46v32H57zm51 0h46v32h-46zM10 38h24v3H10zm51 0h24v3H61zm51 0h24v3h-24z"],["#f3c332","M45 33h4v15h-4zm51 0h4v15h-4zm51 0h4v15h-4z"],["#c9d0da","M10 53h30v3H10zm0 8h26v3H10zm0 8h28v3H10zm51-16h30v3H61zm0 8h26v3H61zm0 8h28v3H61zm51-16h30v3h-30zm0 8h26v3h-26zm0 8h28v3h-28z"]],
};
// Those countries have by their two letters. The browser has their names.
const COUNTRIES = "AD AE AF AG AL AM AO AR AT AU AW AZ BA BB BD BE BF BG BH BI BJ BM BN BO BR BS BT BW BY BZ CA CD CF CG CH CI CL CM CN CO CR CU CV CY CZ DE DJ DK DM DO DZ EC EE EG ER ES ET FI FJ FM FO FR GA GB GD GE GH GI GL GM GN GQ GR GT GW GY HK HN HR HT HU ID IE IL IN IQ IR IS IT JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MG MH MK ML MM MN MO MR MT MU MV MW MX MY MZ NA NE NG NI NL NO NP NR NZ OM PA PE PG PH PK PL PR PS PT PW PY QA RO RS RU RW SA SB SC SD SE SG SI SK SL SM SN SO SR SS ST SV SY SZ TD TG TH TJ TL TM TN TO TR TT TV TW TZ UA UG US UY UZ VC VE VI VN VU WS XK YE ZA ZM ZW".split(" ");
const HERE = { sv: "SE", fi: "FI", nb: "NO", da: "DK", de: "DE", fr: "FR", es: "ES", et: "EE", is: "IS", pl: "PL", sk: "SK", nl: "NL", cs: "CZ", uk: "UA", he: "IL", en: "GB", en_US: "US", en_CA: "CA", fr_CA: "CA" };

const get = () => fetch("main/online").then((r) => r.json());
const p = (text, className = "") => make("p", { textContent: _(text), className });
const group = (title, ...inside) => make("section", { className: "grp" }, ...(title ? [make("h2", { textContent: title })] : []), ...inside);
const button = (text, onclick) => make("button", { type: "button", textContent: _(text), onclick });
const tick = (text, checked = false) => {
  const e = make("input", { type: "checkbox", checked });
  return [e, make("label", { className: "sw one" }, e, typeof text === "string" ? make("span", { textContent: _(text) }) : text)];
};
const radio = (name, all, at) => {
  const inputs = all.map(([value, , disabled]) => make("input", { type: "radio", name, value, checked: value === at, disabled: !!disabled }));
  return [() => inputs.find((e) => e.checked)?.value ?? "", make("div", { className: "radio" }, ...all.map(([, text], i) => make("label", {}, inputs[i], make("span", { textContent: text })))), inputs];
};
const kids = (at) => radio("children", [["first", _("Only the first name")], ["full", _("The whole name")], ["none", _("No name")]], at);
const under = (age) => _("Children under %d").replace("%d", age);
const web = (href, text) => make("a", { href, target: "_blank", rel: "noopener", textContent: text });

function picture(name) {
  const NS = "http://www.w3.org/2000/svg", svg = document.createElementNS(NS, "svg");
  svg.setAttribute("viewBox", "0 0 160 90");
  svg.setAttribute("aria-hidden", "true");
  for (const [fill, d] of PICTURES[name]) {
    const path = document.createElementNS(NS, "path");
    path.setAttribute("fill", fill);
    path.setAttribute("d", d);
    svg.append(path);
  }
  return svg;
}
// deviation D-80: the standard pages can be chosen when CompDesk says that it has them. Otherwise they are grey, so that
// everyone sees what is to come.
function looks(can, at) {
  const all = [["standard", "The standard pages", can ? "As JudoShiai makes them. Without grade, country and the coaches' page." : "As JudoShiai makes them. Coming later.", !can], ["live", "CompDesk's live page", "Made for the phone.", false]];
  const inputs = all.map(([k, , , off]) => make("input", { type: "radio", name: "look", value: k, checked: k === (can ? at : "live"), disabled: off }));
  return [() => (can ? inputs.find((e) => e.checked).value : ""), make("div", { className: "pick", aria: { role: "radiogroup", "aria-label": _("Look") } }, ...all
    .map(([k, t, s, off], i) => make("label", { className: off ? "off" : "" }, inputs[i], picture(k), make("b", { textContent: _(t) }), make("small", { textContent: _(s) })))), inputs];
}

/* the window */
const title = () => _("Show on the web");
function show(body, okText, ok, ...more) {
  clearInterval(timer);
  timer = 0;
  main.dialog(title(), body, ok, ...more);
  $("box-ok").textContent = _(okText);
  $("box-body").classList.add("web");
}
$("box").addEventListener("close", () => {
  clearInterval(timer);
  timer = 0;
  $("box-ok").textContent = "OK";
  $("box-body").classList.remove("web");
});
const STAY = " "; // the window is another one now, and stays open
const signedOut = (r) => !!r.error?.startsWith("Sign in first");
const needsTerms = (r) => !!r.error?.startsWith("Accept the terms");
const again = async (draw) => { await draw(); return STAY; };
async function ask(what, more = {}) {
  $("box-note").textContent = _("Wait...");
  const ok = $("box-ok");
  ok.disabled = true;
  try {
    const r = await main.ask("online", { what, ...more });
    $("box-note").textContent = r.error ? main.tell(r.error) : "";
    return r;
  } finally {
    ok.disabled = false;
  }
}

export async function open() {
  const now = await get();
  if (now.demo) return show([p("This is a trial with made-up athletes. Nothing is sent from it.")], "OK", null);
  if (now.state === "other") return which(now);
  if (now.paired) return control(now);
  plan = { step: 0, show: { mats: true, tree: true, results: true }, children: "first", listed: true, event: "", take: false };
  return first(now);
}

/* the first time */
const STEPS = ["Account", "Show", "Look", "Publish"];
function step(at, body, okText, ok) {
  const bar = make("ol", { className: "steps" }, ...STEPS.map((s, i) => make("li", { textContent: _(s), className: i === at ? "on" : "", aria: i === at ? { "aria-current": "step" } : {} })));
  show([bar, ...body], okText, ok, ...(at ? [[_("Back"), async () => { plan.step--; await first(await get()); }]] : []));
}
const first = (now) => [account, choices, look, publish][plan.step](now);
const forward = async (now) => { plan.step++; await first(now); return STAY; };

// Code by mail, then the club. The same window is for signing in again after the program has been restarted.
function signIn(now, draw, then) {
  const mail = main.input(now.email, { type: "email", autocomplete: "email" });
  if (now.account === "out") return then([main.form(["Mail address", mail]), p("CompDesk sends a code to it. The competition is not sent anywhere yet.", "hint")], "Send the code", async () => {
    const r = await ask("code", { email: mail.value });
    return r.error ? main.tell(r.error) : again(() => draw(r));
  });
  const code = main.input("", { inputMode: "numeric", autocomplete: "one-time-code", placeholder: _("Six digits from the mail") });
  then([main.form(["Mail address", make("span", { textContent: now.email })], ["Code", code]), make("p", {}, button("Another address", async () => { await draw(await ask("out")); }))], "Log in", async () => {
    const r = await ask("login", { code: code.value });
    return r.error ? main.tell(r.error) : again(() => draw(r));
  });
  code.focus();
}
function agreements(now) {
  const text = make("span", { textContent: `${_("We accept CompDesk's terms and the data processing agreement.")} ` });
  [["Terms", 0], ["Data processing agreement", 1], ["Privacy", 2]].forEach(([t, i]) => { if (now.terms[i]) text.append(web(now.terms[i], _(t)), " "); });
  return tick(text);
}
function account(now) {
  const draw = (r) => account(r);
  if (now.account === "out" || now.account === "code-sent") return signIn(now, draw, (body, text, ok) => step(0, body, text, ok));
  const who = make("p", { className: "hint" }, `${now.email} `, button("Another address", async () => { await draw(await ask("out")); }));
  if (now.account === "no-club") {
    const name = main.input(plan.name ?? ""), names = new Intl.DisplayNames([common.lang.code.replace("_", "-")], { type: "region" }), [ok, row] = agreements(now);
    const country = main.select(COUNTRIES.map((c) => [c, names.of(c)]).sort((a, b) => a[1].localeCompare(b[1])), plan.country ?? HERE[common.lang.code] ?? "SE");
    return step(0, [who, main.form(["Club or association", name], ["Country", country]), row, p("Only the first time.", "hint")], "Continue", async () => {
      if (!ok.checked) return _("Accept the terms to go on");
      Object.assign(plan, { name: name.value, country: country.value });
      const r = await ask("club", { name: name.value, country: country.value, terms: true });
      plan.club = r.clubs?.[0]?.id;
      return r.error ? main.tell(r.error) : forward(r);
    });
  }
  if (!now.clubs.length) return step(0, [who, p("This address cannot publish for a club. Write to CompDesk if that is wrong.")], "OK", null);
  plan.club = now.clubs.some((c) => c.id === plan.club) ? plan.club : now.clubs[0].id;
  const club = main.select(now.clubs.map((c) => [c.id, c.name]), plan.club), [ok, row] = agreements(now);
  const need = () => { row.hidden = !now.missing.includes(club.value); };
  club.onchange = need;
  need();
  step(0, [who, main.form(["Club or association", club]), row], "Continue", async () => {
    if (plan.club !== club.value) plan.event = "";
    plan.club = club.value;
    if (row.hidden) return forward(now);
    if (!ok.checked) return _("Accept the terms to go on");
    const r = await ask("terms", { club: club.value, terms: true });
    return r.error ? main.tell(r.error) : forward(r);
  });
}

async function choices(now) {
  const got = await main.ask("online/days", { club: plan.club });
  if (got.error) return step(1, [p("The competitions at CompDesk could not be read."), make("p", { textContent: main.tell(got.error) })], "Try again", () => again(() => choices(now)));
  const days = got.days ?? [], can = days.filter((d) => !d.drawn);
  const text = (d) => `${d.name}. ${d.drawn ? _("It is run at CompDesk, and cannot be shown from here.") : d.followed ? _("It is shown from the hall already.") : `${d.entries} ${_("competitors")}`}`;
  if (plan.event !== "new" && !can.some((d) => d.id === plan.event)) plan.event = days.length ? "" : "new";
  const [event, events] = radio("event", [...days.map((d) => [d.id, text(d), d.drawn]), ["new", _("No, make a new one")]], plan.event);
  const seen = [["mats", "The next matches on every mat"], ["tree", "Brackets and pools"], ["results", "Results"]].map(([k, t]) => [k, ...tick(t, plan.show[k])]), [list, listRow] = tick("In the list of competitions on live.compdesk.app", plan.listed), [children, rows] = kids(plan.children);
  step(1, [...(days.length ? [group(_("Is it one of these?"), p("You have these at CompDesk on the same day."), events)] : []), group(_("What may the audience see?"), ...seen.map(([, , r]) => r), listRow),
    group(under(now.childAge), rows, p("Whoever has no year of birth is shown as a child. The limits under Results, GDPR count too, and the strictest one is used.", "hint"))], "Continue", () => {
    if (!event()) return _("Choose which competition it is");
    Object.assign(plan, { event: event(), show: Object.fromEntries(seen.map(([k, e]) => [k, e.checked])), listed: list.checked, children: children() });
    if (!Object.values(plan.show).some(Boolean)) return _("Choose something to show");
    return forward(now);
  });
}
function look(now) {
  const [value, pick] = looks(now.standardPages, plan.look ?? "live");
  step(2, [p("How is the page to look?"), pick, ...(now.standardPages ? [p("You can change it at any time. Whoever has the old address is sent on to the new one.", "hint")] : [])], "Continue", () => {
    plan.look = value();
    return forward(now);
  });
}

async function publish(now) {
  const text = await main.ask("online/agreement", { lang: common.lang.code });
  if (text.error) return step(3, [make("p", { textContent: main.tell(text.error) })], "Try again", () => again(() => publish(now)));
  const waits = now.account === "waiting", club = now.clubs.find((c) => c.id === plan.club)?.name ?? "";
  const [ok, row] = tick("We organise the competition and let CompDesk show competitors and results for it."), [take, takeRow] = tick("Send from here instead. Close the other program first.");
  takeRow.hidden = true;
  step(3, [...(waits ? [group(_("We look at your club"), make("p", { textContent: `${club} ${_("is new to us and has to be approved before the page can be published. We write to your mail when it is done. You can prepare everything and look at the page now.")}` }))] : []),
    group(text.title, make("ul", {}, ...text.points.map((t) => make("li", { textContent: t }))), make("p", {}, text.rest, " ", ...(text.link ? [web(text.link, _("Read all of it"))] : [])), row), takeRow],
  waits ? "Prepare" : "Publish", async () => {
    if (!ok.checked) return _("Accept the agreement to go on");
    const r = await ask("publish", { club: plan.club, event: plan.event, show: plan.show, listed: plan.listed, children: plan.children, look: plan.look, agreed: text.version, zone: Intl.DateTimeFormat().resolvedOptions().timeZone, take: take.checked });
    if (!r.error) return again(() => control(r));
    if (r.error.startsWith("Another program")) takeRow.hidden = false;
    const is = await get(); // it may have come so far that only the opening is left
    if (!is.paired || is.state === "other") return main.tell(r.error);
    await control(is);
    return main.tell(r.error);
  });
}

/* the file has another name or date than when it was published */
function which(now) {
  show([group(_("Is this the same competition?"), make("p", { textContent: `${now.name}, ${now.day}` }), p("The file has another name or date than when it was published. Nothing is sent before you have answered."))], "Yes, it is the same", async () => {
    const r = await ask("same");
    return r.error ? main.tell(r.error) : again(() => control(r));
  }, [_("No, it is a new one"), begin]);
}
const begin = async () => {
  plan = { step: 0, show: { mats: true, tree: true, results: true }, children: "first", listed: true, event: "", take: false };
  await first(await get());
};

/* during the competition */
const clock = (ms) => new Date(ms).toLocaleTimeString(common.lang.code.replace("_", "-"), { hour: "2-digit", minute: "2-digit" });
function status(now) {
  const count = `${now.done} ${_("of")} ${now.all} ${_("matches are done.")}`, sent = now.sent ? `${_("Last sent")} ${clock(now.sent)}. ` : "";
  const waits = now.waiting > 0 ? `${now.waiting} ${_("results wait and are sent by themselves.")}` : _("What is new is sent by itself when the internet is back.");
  const bad = { stopped: ["r", "Another program sends", "Another program has begun to send the same competition, so this one has stopped."], ended: ["r", "No longer connected", "CompDesk no longer takes anything from this computer. Publish the competition again."],
    "not-following": ["r", "No longer connected", "The competition is not shown from the hall any more. Publish it again."], off: ["r", "Off", "The function is off."] }[now.state];
  if (bad) return [bad[0], _(bad[1]), _(bad[2])];
  if (now.state === "offline") return ["y", _("Waiting for internet"), `${_("The competition goes on as usual.")} ${waits}`];
  if (now.state !== "online") return ["y", _("Sending"), _("Everything is being sent for the first time.")];
  if (now.open) return ["", _("Shown live"), sent + count];
  if (!now.approved) return ["r", _("Waits for approval"), _("Your club has not been approved yet. We will write to you.")];
  return ["r", _("Closed"), `${_("The audience cannot see the page. You can open it again.")} ${sent}`];
}
async function control(now) {
  const lamp = make("span", { className: "dot" }), head = make("b"), about = make("p"), extra = make("p"), address = make("output"), copy = button("Copy", async () => {
    try { await navigator.clipboard.writeText(address.textContent); copy.textContent = _("Copied"); } catch { getSelection().selectAllChildren(address); }
  });
  const see = button("Look at it", () => window.open(now.open ? now.url : now.preview || now.url, "_blank", "noopener")), turn = button(now.open ? "Close the page" : "Open the page", () => act(now.open ? "close" : "open"));
  turn.className = "more";
  const [children, rows] = kids(now.children), [look, pick] = looks(now.standardPages, now.look);
  const act = async (what, more = {}) => {
    const r = await ask(what, more);
    if (!r.error) return control(r);
    if (signedOut(r)) return signAgain(() => act(what, more));
    if (needsTerms(r)) return acceptAgain(() => act(what, more));
    draw(await get());
    $("box-note").textContent = main.tell(r.error);
  };
  const draw = (x) => {
    now = x;
    const [colour, text, more] = status(now);
    lamp.className = `dot ${colour}`;
    head.textContent = text;
    about.textContent = more;
    address.textContent = now.url;
    see.hidden = !now.open && !now.preview;
    turn.textContent = _(now.open ? "Close the page" : "Open the page");
    turn.hidden = !now.open && (!now.approved || now.state === "stopped" || now.state === "ended" || now.state === "not-following");
    const what = now.state === "stopped" ? [button("Send from here instead", () => act("take"))] : now.state === "ended" || now.state === "not-following" ? [button("Publish again", begin)] : [];
    extra.replaceChildren(...what, ...(now.refused ? [`${now.refused} ${_("categories could not be shown.")}`] : []));
    extra.hidden = !extra.childNodes.length;
  };
  show([group("", make("div", { className: "st", aria: { role: "status" } }, lamp, head), about, extra, make("div", { className: "adr" }, address, copy, see)), group(_("Look"), pick), group(under(now.childAge), rows)], "OK", async () => {
    const other = look() && look() !== now.look;
    if (children() === now.children && !other) return "";
    const more = { children: children(), ...(other ? { look: look() } : {}) }, r = await ask("children", more);
    if (signedOut(r)) return again(() => signAgain(() => act("children", more)));
    if (needsTerms(r)) return again(() => acceptAgain(() => act("children", more)));
    return r.error ? main.tell(r.error) : "";
  });
  $("box-cancel").after(turn); // the window takes it away again
  draw(now);
  let ticks = 0;
  timer = setInterval(async () => {
    // Whether the club has been approved is only told to the one who is signed in.
    const mine = timer, wait = !now.approved && now.mine && ticks++ % 5 === 0;
    const x = await (wait ? main.ask("online", { what: "refresh" }).then((r) => (r.error ? get() : r)) : get()).catch(() => null);
    if (x && mine === timer) draw(x);
  }, 2000);
}
// The sign-in is not kept when the program stops. What was pressed is done after it.
async function signAgain(then) {
  const draw = async (now) => (now.account === "out" || now.account === "code-sent" ? signIn(now, draw, (body, text, ok) => show([p("Sign in to change this."), ...body], text, ok)) : now.mine ? then() : (await control(now), $("box-note").textContent = _("This address may not change the page.")));
  await draw(await get());
}

// The terms have changed since the page was published. What was pressed is done when they are accepted.
async function acceptAgain(then) {
  const now = await ask("refresh"); // who has not accepted them was asked for before they changed
  if (now.error) return void ($("box-note").textContent = main.tell(now.error));
  const clubs = now.clubs.filter((c) => now.missing.includes(c.id));
  if (!clubs.length) return void ($("box-note").textContent = main.tell("Accept the terms to go on"));
  const club = main.select(clubs.map((c) => [c.id, c.name]), clubs[0].id), [ok, row] = agreements(now);
  show([p("CompDesk's terms have changed since the page was published."), main.form(["Club or association", club]), row], "Continue", async () => {
    if (!ok.checked) return _("Accept the terms to go on");
    const r = await ask("terms", { club: club.value, terms: true });
    return r.error ? main.tell(r.error) : again(then);
  });
}

// When the function is turned off the page is still there, and would say the same all day.
export async function turnedOff() {
  const now = await get();
  if (now.demo || !now.paired || !now.open) return;
  show([p("Nothing more is sent from here, but the audience can still see the page as it was."), p("Close it too?")], "Close the page", async () => {
    const r = await ask("close");
    return r.error ? main.tell(r.error) : "";
  });
}
export const turnedOn = () => {
  main.dialog(_("Extra functions"), [make("p", { textContent: _("Now Show on the web... is in the menu Results.") })], null, [_("Open it"), () => { void open(); }]);
};
