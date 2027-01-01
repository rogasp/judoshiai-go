// SPDX-License-Identifier: GPL-3.0-or-later
// Several main programs in the same competition: to connect, to see how it goes, and to take over.
// deviation D-151, all of this file
const common = await import("./common.js" + new URL(import.meta.url).search);
const { $, make, _, settings, load } = common;

let main, now = null, open = null;
export const start = (o) => { main = o; };

const fill = (text, ...words) => _(text).replaceAll("%s", () => words.shift() ?? "");
const clock = (ms) => new Date(ms).toLocaleTimeString("sv");
const read = () => fetch("main/several").then((r) => r.json());

export const away = () => now?.role === "connected";
export const there = () => `${_("That is done on the main computer")}: ${now?.other ?? ""}`;
export const title = () => away() ? ` (${now.other})` : "";
const copy = () => now.copy ? fill("The latest copy is from %s.", clock(now.copy)) : _("No copy has come here yet.");

// What is wrong, in a line. Empty when nothing is.
function wrong() {
  if (now?.role === "stopped") return fill("%s has taken over the competition", now.other);
  if (!away()) return "";
  if (now.next) return fill("%s runs the competition now", now.next.name);
  if (now.up) return now.file ? "" : fill("%s has no competition open", now.other);
  if (now.why === "password") return fill("%s wants the password again", now.other);
  if (now.why) return `${now.other}: ${main.tell(now.why)}`;
  return now.last ? fill("%s has not answered since %s", now.other, clock(now.last)) : fill("%s does not answer", now.other);
}
export const nothing = () => wrong() || _("No competition is open");

// The line under the menu is there only when somebody has to do something.
function strip() {
  const text = wrong();
  $("away").hidden = !text;
  if (!text) return;
  const buttons = now.role === "stopped" ? [[_("Show") + "...", status]]
    : now.next ? [[fill("Connect to %s", now.next.name) + "...", () => connect(now.next.addr)]]
      : [...(now.why === "password" ? [[_("Write the password again") + "...", () => connect(now.addr)]] : []), ...(now.copy ? [[_("Take over") + "...", take]] : [])];
  $("away").replaceChildren(make("b", { textContent: text }), make("span", { textContent: now.role === "stopped" ? "" : `${now.up ? "" : `${_("You can look at what has been shown, but not change.")} `}${copy()}` }),
    ...buttons.map(([t, act]) => make("button", { type: "button", textContent: t, onclick: act })));
}

// news gets what the program says now, and gives what is wrong.
export function news(state) {
  const was = JSON.stringify(now), other = `${now?.role}${now?.up}`;
  now = state ?? null;
  if (JSON.stringify(now) !== was) {
    strip();
    open?.();
    if (`${now?.role}${now?.up}` !== other) load().then(main.draw);
  }
  return away() && (!now.up || now.next) || now?.role === "stopped" ? wrong() : "";
}
export const language = () => { if (now) strip(); };

export const menu = () => !main.extra().several && !now ? [] : [...(away() ? [] : [["Connect to the main computer", () => connect()]]), ["Connected computers", status]];

const say = (kind, head, ...text) => make("div", { className: `how ${kind}` }, make("b", { textContent: head }), ...text.filter(Boolean).map((t) => make("span", { textContent: t })));
const p = (text) => make("p", { textContent: text });

export async function connect(to) {
  const s = await read(), address = main.input(to ?? s.found, { spellcheck: false, inputMode: "url", placeholder: "192.168.1.10" }), word = main.input("", { type: "password", autocomplete: "off" });
  if (!s.here) return main.dialog(_("Connect to the main computer"), [p(_("This is done on the computer itself"))]);
  main.dialog(_("Connect to the main computer"), [...(s.state.lan ? [] : [say("off", _("Start this program with --lan first: the other computers have to reach it"))]), p(_("This computer then shows the competition of the main computer. What you do here is saved there.")),
    main.form(["Address:", address], ["Password:", word]), p(_("The password is the one chosen on the main computer under Preferences, Password.")), ...(s.state.role !== "connected" && $("title").textContent !== "JudoShiaiGO" ? [p(_("The competition that is open here is closed. Its file stays."))] : [])], async () => {
    const r = await main.ask("several/connect", { address: address.value, password: word.value });
    if (!r.ok) return main.tell(r.error);
    main.clear();
    setTimeout(status, 50);
    return "";
  });
  (address.value ? word : address).focus();
}

// The file here has been left behind: it is opened only when someone says so.
const OLD = "This file is older than the competition on another computer";
export const old = (error) => !!error?.startsWith(OLD);
export function anyway(name, error, open) {
  const sure = main.check(false), who = error.split("|")[1];
  main.dialog(_("Open the older file?"), [p(fill("%s lacks what was done on %s after it took over the competition.", name, who)), p(fill("Connect to %s instead, or open the file there, if you can.", who)),
    make("label", { className: "sw one" }, sure, make("span", { textContent: _("Go on with the older file") }))], async () => { await open(); return $("box-note").textContent; });
  red(sure, "Open");
}

function take() {
  const sure = main.check(false);
  main.dialog(_("Take over the competition?"), [p(fill("Only do it if %s has stopped. If both run you get two different competitions.", now.other)), p(copy()), p(fill("The password of %s is then the password here too.", now.other)),
    make("label", { className: "sw one" }, sure, make("span", { textContent: fill("%s is turned off", now.other) }))], async () => {
    const r = await main.ask("several/take");
    if (!r.ok) return main.tell(r.error);
    await load();
    main.clear();
    setTimeout(status, 50);
    return "";
  });
  red(sure, "Take over");
}
function red(sure, text) {
  const ok = $("box-ok"), back = () => { ok.disabled = !sure.checked; };
  ok.textContent = _(text);
  ok.classList.add("danger");
  back();
  sure.onchange = back;
  $("box").addEventListener("close", () => { ok.textContent = "OK"; ok.classList.remove("danger"); ok.disabled = false; }, { once: true });
}

// How it goes, as long as the window is open.
export async function status() {
  await load();
  const s = await read(), body = make("div", { className: "bak" });
  now = s.state.role ? s.state : null;
  const addresses = () => (settings.own ?? []).filter((a) => !a.startsWith("127.")).map((a) => a + (now.port === 4390 ? "" : `:${now.port}`));
  const show = () => {
    if (!now) return body.replaceChildren(p(_("Nobody is connected.")));
    if (now.role === "stopped") return body.replaceChildren(say("bad", fill("%s has taken over the competition", now.other), fill("The competition is closed here, so that there is only one. The file %s is still here, but it may lack what was done afterwards.", now.file), fill("What was saved here just before may be missing on %s. Compare with the protocols at the mats.", now.other)));
    if (now.role === "connected") return body.replaceChildren(wrong() ? say("bad", wrong(), now.up ? "" : _("You can look at what has been shown, but not change."), copy())
      : say("", fill("Connected to %s", now.other), _("It is the same competition."), now.copy ? fill("The latest copy came here %s.", clock(now.copy)) : _("No copy has come here yet.")));
    const list = now.clients;
    body.replaceChildren(...(now.from ? [say("off", _("This computer runs the competition"), fill("Opened from the copy of %s. Compare with the protocols at the mats: results after that time may have to be written in.", clock(now.copy))),
      p(`${fill("Screens that had opened pages from %s have to open them from here", now.from)}: ${(settings.own ?? []).filter((a) => !a.startsWith("127.")).map((a) => `http://${a}:${now.port}`).join(", ")}`), p(_("JudoTimer and JudoWeight find this computer by themselves. Start them again if they do not.")), ...(main.extra().online ? [p(_("Results on the web have to be turned on again here."))] : [])]
      : [make("p", {}, make("b", { textContent: `${_("This computer runs the competition")} (${now.name})` }))]),
    list.length ? say(list.every((c) => c.up) ? "" : "off", fill("Connected computers: %s", list.length), ...list.map((c) => c.up && c.at ? fill("%s works in the same competition and has the latest copy, %s.", c.name, clock(c.at)) : c.up ? fill("%s works in the same competition and is getting a copy.", c.name) : fill("%s does not answer. Its copy is from %s.", c.name, c.at ? clock(c.at) : "-")))
      : say("", _("Nobody is connected."), !now.lan ? _("Start this program with --lan first: the other computers have to reach it") : !s.password ? _("Choose a password first: Preferences, Password.") : `${_("On the other computer choose Tournament, Connect to the main computer, and write this address")}: ${addresses().join(", ")}`),
    p(_("The only file is here. Everything done on the other computers is saved here.")));
  };
  show();
  const role = now?.role, buttons = !s.here ? [] : role === "connected" ? [...(!now.up || !now.file ? [[_("Take over") + "...", take]] : []), [_("Disconnect"), async () => { const r = await main.ask("several/disconnect"); if (!r.ok) return main.toast(main.tell(r.error)); $("box").close(); await load(); main.clear(); }]]
    : role === "stopped" ? [[fill("Connect to %s", now.other) + "...", () => connect(now.addr)]] : [];
  main.dialog(_(role === "connected" ? "The main computer" : "Connected computers"), [body], null, ...buttons);
  open = () => { if (now?.role === role) show(); else status(); };
  $("box").addEventListener("close", () => { open = null; }, { once: true });
}
