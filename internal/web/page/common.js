// SPDX-License-Identifier: GPL-3.0-or-later
// What the pages share: texts, menus, dialogs, the lamp. Follows JudoShiai, see NOTICE.
export const $ = (id) => document.getElementById(id);
export const store = (where, key, value) => {
  try {
    if (value === undefined) return where.getItem(key);
    where.setItem(key, value);
  } catch { /* private window: works, forgets */ }
  return value ?? null;
};
export const make = (tag, props = {}, ...inside) => {
  const { aria, ...rest } = props;
  const e = Object.assign(document.createElement(tag), rest);
  for (const [k, v] of Object.entries(aria ?? {})) e.setAttribute(k, v);
  e.append(...inside);
  return e;
};

const langs = await (await fetch("texts.json" + new URL(import.meta.url).search)).json();
export let lang = langs[0];
// Our own texts, for what JudoShiai does not have.
const ours = { sv: { "Folder:": "Mapp:", "The folder is on the computer that runs the program, and can only be changed there.": "Mappen finns på datorn där programmet körs, och kan bara ändras där.",
  "Writing the pages...": "Skriver sidorna...", "files are written to the folder": "filer är skrivna till mappen", "They are written again when something changes.": "De skrivs om när något ändras.", "Open": "Öppna",
  "categories and": "kategorier och", "more names are hidden on the web pages. Sheets printed on paper are not changed.": "namn till döljs på webbsidorna. Blad som skrivs ut på papper ändras inte.",
  "The web pages from before are still in the folder and have not been changed. Choose Print All (Web And PDF) again.": "Webbsidorna från tidigare ligger kvar i mappen och är inte ändrade. Välj Skriv ut alla (Web och PDF) igen.",
  "There are other files in the folder. Choose another one.": "Det finns andra filer i mappen. Välj en annan.", "The folder has to be written in full": "Mappen måste skrivas med hela sökvägen", "The folder can only be changed on the computer itself": "Mappen kan bara ändras på själva datorn", "The link has to begin with https://": "Länken måste börja med https://",
  "The web pages could not be written": "Webbsidorna kunde inte skrivas", "New page with the results": "Ny resultatsida", "The web pages get a new page with results, medals and next matches, made for phones too. The link Mobile leads to it.": "Webbsidorna får en ny sida med resultat, medaljer och nästa matcher, gjord även för mobilen. Länken Mobile leder dit.",
  "ID / Name:": "ID / Namn:", "Extra functions": "Extra funktioner", "Search by last name": "Sök på efternamn",
  "Type the start of the last name in the ID field and choose in the list.": "Skriv början av efternamnet i fältet ID och välj i listan.",
  "Nothing extra is on: just like JudoShiai.": "Inget extra är på: precis som JudoShiai.", "Extra functions are on.": "Extra funktioner är på.",
  "Turn all off": "Stäng av alla", "Nobody found": "Ingen hittades",
  "New layout": "Ny layout", "The match that is on is the largest, then those who should get ready.": "Matchen på tur syns störst, sedan de som ska göra sig redo.",
  "Flags": "Flaggor", "The flag of the country at the name.": "Landets flagga vid namnet.",
  "Approximate time": "Ungefärlig tid", "Counted from how long the matches have taken so far.": "Räknas från hur lång tid matcherna har tagit hittills.",
  "Highlight a club": "Framhäv en klubb", "None": "Ingen", "This screen": "Den här skärmen", "The screens may use": "Skärmarna får använda",
  "The organiser has not turned on any extra functions.": "Arrangören har inte slagit på några extra funktioner.",
  "Mat": "Matta", "Winner": "Vinnare", "Now": "På tur", "Get ready": "Gör er redo", "rest": "vila", "about": "ca", "Not known yet": "Inte klart än", "No matches yet": "Inga matcher än",
  "This is done on the computer in the hall.": "Det görs på datorn i hallen.", "Not possible in this browser.": "Det går inte i den här webbläsaren.",
  "The matches of the first mat shown, as a file that is always up to date:": "Matcherna på den första mattan som visas, som en fil som alltid är aktuell:",
  "Weigh-in": "Invägning", "Info board": "Infotavla",
  "Control panel": "Styrpanel", "Large buttons instead of the board, on tablets and phones.": "Stora knappar i stället för tavlan, på platta och mobil.",
  "New board": "Ny tavla", "Large names, shido as cards and a bar for the hold.": "Stora namn, shido som kort och en stapel för fasthållningen.",
  "Undo": "Ångra", "Takes back the last press. Ctrl+Z on a computer.": "Tar tillbaka det senaste trycket. Ctrl+Z på dator.",
  "They are the same for all the clocks.": "De gäller alla klockor.", "Which mat is this screen for?": "Vilken matta är skärmen för?",
  "Take over the clock": "Ta över klockan", "Take over": "Ta över", "Another screen runs this clock. This one follows it.": "En annan skärm styr klockan. Den här följer med.",
  "The screen that ran this clock has not been heard for a while.": "Skärmen som styrde klockan har inte hörts på ett tag.",
  "Then this screen runs the clock, from where it is now, and the other one follows.": "Då styr den här skärmen klockan, från där den är nu, och den andra följer med.",
  "Follows": "Följer", "Silent": "Tyst", "Another screen has taken over the clock.": "En annan skärm har tagit över klockan.", "Result not sent": "Resultatet är inte skickat",
  "JudoShiai has not got this result from here. Send it only if the other screen has not.": "JudoShiai har inte fått det här resultatet härifrån. Skicka det bara om den andra skärmen inte har gjort det.",
  "Send": "Skicka", "Throw away": "Kasta", "white": "vit", "blue": "blå", "to": "till", "removed": "borttagen", "hold": "fasthållning", "Hold": "Fasthållning", "against": "mot",
  "Release": "Släpp", "White holds": "Vit håller", "Blue holds": "Blå håller", "To white": "Till vit", "To blue": "Till blå", "Next match": "Nästa match",
  "Touch to start": "Tryck för att starta", "Touch to stop": "Tryck för att stoppa", "min": "min", "Technique": "Teknik", "Pin time": "Fasthållning",
  "Press a digit to give a point. Hold the finger on it, press it with the right button or hold Shift to take one away.": "Tryck på en siffra för att ge en poäng. Håll kvar fingret, högerklicka eller håll Shift för att ta bort en.",
  "Press the clock to start and stop it, and the digits below it for a hold. The question marks say who holds.": "Tryck på klockan för att starta och stoppa, och på siffrorna under den för en fasthållning. Frågetecknen säger vem som håller.",
  "Keys: Space clock, Enter hold, up and down who holds, F1 to F4 the first, F5 to F8 the second, 0 next match, 9 golden score, Ctrl+M hides the menu.": "Tangenter: mellanslag klockan, Enter fasthållning, upp och ner vem som håller, F1 till F4 den första, F5 till F8 den andra, 0 nästa match, 9 golden score, Ctrl+M döljer menyn.", "Hide the menu: Ctrl+M, or touch the name of a mat.": "Dölj menyn: Ctrl+M, eller tryck på mattans namn.",
  "Round": "Omgång", "Round Robin": "Poolmatch", "Repechage": "Återkval", "Silver medal match": "Silvermatch", "At most eight are shown. Type more letters.": "Högst åtta visas. Skriv fler bokstäver.",
  "The category is on now and cannot be moved": "Kategorin pågår och kan inte flyttas", "Delayed": "Fördröjd", "categories drawn": "kategorier lottade", "Cannot be drawn by this program yet": "Kan inte lottas av det här programmet än", "Nothing to draw": "Det finns inget att lotta", "Place to one Tatami": "Placera på en matta", "Place to %d Tatamis": "Placera på %d mattor", "Three-way tie detected!": "Tre står lika!", "Tie-breaker draw is Golden Score!": "Omlottningen avgörs med golden score!", "Not built yet.": "Inte byggt än.", "No competition is open": "Ingen tävling är öppen", "Type a last name": "Skriv ett efternamn",
  "Last name is missing": "Efternamn saknas", "saved": "sparad", "moved to": "flyttad till",
  "No such category": "Kategorin finns inte", "The competitor is no longer there": "Den tävlande finns inte längre", "Matches exist. Undo the drawing first.": "Det finns matcher. Ta bort lottningen först.",
  "The name is missing": "Namnet saknas", "No such system": "Systemet finns inte", "No such file": "Filen finns inte",
  "No room for more categories": "Det får inte plats fler kategorier", "No room for more competitors": "Det får inte plats fler tävlande", "Not saved": "Inte sparat",
  "The date is not right": "Datumet är inte rätt", "The number of mats is not right": "Antalet mattor är inte rätt", "Cannot move": "Kan inte flytta",
  "JudoShiai is running on this computer. Close it first.": "JudoShiai är igång på den här datorn. Stäng det först.", "The file cannot be opened": "Filen kan inte öppnas", "The file cannot be read": "Filen kan inte läsas",
  "Opened": "Öppnad", "Closed": "Stängd", "Weight not saved": "Vikten är inte sparad",
  "The file was changed by another program and has been read again": "Filen ändrades av ett annat program och har lästs in igen", "Send in a file": "Skicka in en fil", "The files are in the program's folder on the computer in the hall. From another computer or tablet you can send in a file.": "Filerna ligger i programmets mapp på halldatorn. Från en annan dator eller platta kan du skicka in en fil.",
  "There are no files here yet.": "Det finns inga filer här än.", "the rules change when you press OK. The ages and weights are reset under Categories, Properties.": "reglerna ändras när du trycker OK. Åldrar och vikter återställs under Kategorier, Egenskaper.", "Apply": "Verkställ", "Not built yet: changing them one by one.": "Inte byggt än: att ändra dem en och en.", "Add up golden scores": "Lägg ihop golden score", "The time of a match with several golden scores is all of it, not only the last one.": "Tiden för en match med flera golden score är hela tiden, inte bara den sista.",
  "Close the competition? Then JudoShiai can open the file.": "Stänga tävlingen? Då kan JudoShiai öppna filen.", "without a weight removed. They can be restored.": "utan vikt togs bort. De kan återställas.", "removed. They can be restored.": "borttagna. De kan återställas.",
  "restored": "återställda", "Nobody to restore": "Ingen att återställa", "Delete those who are removed for good?": "Ta bort de borttagna för alltid?",
  "deleted": "raderade", "empty categories removed": "tomma kategorier borttagna", "got a category": "fick en kategori",
  "Not changed": "Inte ändrade", "Print": "Skriv ut", "Remove Competitors": "Ta bort tävlande", "Move Competitors to Category": "Flytta tävlande till kategori", "Extra functions...": "Extra funktioner...", "Search bar and filter": "Sökrad och filter",
  "Search name, club, country and category while typing, and show only those without a weight.": "Sök på namn, klubb, land och kategori medan du skriver, och visa bara dem som saknar vikt.", "Count the weighed": "Räkna vägda", "Every category shows how many are weighed.": "Varje kategori visar hur många som är vägda.",
  "Moved": "Flyttad",
  "Rest time in Matches": "Vilotid i Matcher", "The time that is left of the rest is counted down at the next match on each mat.": "Den tid som är kvar av vilan räknas ned vid nästa match på varje matta.",
  "The browser stopped the new window. Allow it and try again.": "Webbläsaren stoppade det nya fönstret. Tillåt det och försök igen.", "Page Size": "Pappersstorlek", "Schedule": "Tidtabell",
  "Accreditation cards": "Ackrediteringskort", "Medals": "Medaljer", "GDPR": "GDPR",
  "Move to": "Flytta till", "Place": "Plats", "Sec": "Sek", "Another match has been fought since": "En annan match har gått sedan dess", "The category has changed. Start again.": "Kategorin har ändrats. Börja om.", "The match cannot be moved there": "Matchen kan inte flyttas dit", "No such match": "Matchen finns inte", "The score is not right": "Poängen är inte rätt", "The time is not right": "Tiden är inte rätt", "The system of this category cannot be run yet": "Systemet för den här kategorin kan inte köras än",
  "Placing": "Placering", "Placing in a column of its own": "Placering i egen kolumn", "The place is shown in a column that can be sorted, not after the last name.": "Placeringen visas i en kolumn som går att sortera, i stället för efter efternamnet.",
  "Right category at the weigh-in": "Rätt kategori vid invägningen", "The scale asks when a weight is not right for the category: move or stay. The list gets a column that shows who is weighed right, who has moved and who has to. Everyone who has moved is remembered, with from where, to where and when.": "Vågen frågar när en vikt inte stämmer med kategorin: flytta eller stanna. Listan får en kolumn som visar vilka som är rätt vägda, vilka som har flyttats och vilka som måste flyttas. Alla flyttar sparas, med varifrån, vart och när.", "Status": "Status", "Weighed, right category": "Vägd, rätt kategori", "Wrong weight for the category": "Fel vikt för kategorin", "Not weighed": "Inte vägd", "Weighed, but the limits of the category are not known": "Vägd, men kategorins gränser är inte kända", "Has been moved": "Har flyttats", "Has to be moved": "Behöver flyttas", "Has not been moved.": "Har inte flyttats.", "Nobody has been moved.": "Ingen har flyttats.", "Moved competitors": "Flyttade tävlande", "Name": "Namn", "When": "När", "From": "Från", "To": "Till", "Where": "Var", "stayed in": "stannade i", "The scale": "Vågen", "Main window": "Huvudprogrammet", "Right category": "Rätt kategori", "No category fits the weight": "Ingen kategori passar vikten", "Entered in": "Anmäld till", "is now in": "är nu i", "Stayed": "Stannade", "The weight is not right for the category": "Vikten stämmer inte med kategorin", "weighs": "väger", "and is in": "och är i", "The weight is saved.": "Vikten är sparad.", "over": "över", "at most": "högst", "Move to": "Flytta till", "Stay in": "Stanna i", "Right for the weight": "Rätt för vikten", "Whoever runs the competition sees it in the list and decides": "Ledningen ser det i listan och bestämmer", "Move to another category": "Flytta till en annan kategori", "drawn": "lottad", "The competitor has a match and cannot be moved until the drawing is removed.": "Den tävlande har en match och kan inte flyttas förrän lottningen är borttagen.", "The right category is drawn, so nobody can be moved to it.": "Rätt kategori är lottad, så ingen kan flyttas dit.", "The extra function is off": "Extrafunktionen är avstängd", "Someone else has changed this competitor": "Någon annan har ändrat den här tävlande", "nothing to decide": "Det finns inget att välja längre",
  "weighed": "vägda", "Search name, club, country, category": "Sök namn, klubb, land, kategori", "No weight": "Saknar vikt",
  "competitors": "tävlande", "Time": "Tid", "Class": "Klass",
  "Message": "Meddelande", "Open": "Öppna", "Log in": "Logga in",
  "Wrong password!": "Fel lösenord!", "Too many attempts. Wait a minute.": "För många försök. Vänta en minut.", "At least 6 characters": "Minst 6 tecken",
  "Write the password for the main program.": "Skriv lösenordet för huvudprogrammet.", "To use the main program from here, someone has to set a password for it on the computer in the hall: Preferences, Password.": "För att använda huvudprogrammet härifrån måste någon ange ett lösenord för det på datorn i hallen: Inställningar, Lösenord.", "Other computers, tablets and phones need it to open the main program. Leave it empty to allow only this computer.": "Andra datorer, plattor och mobiler behöver det för att öppna huvudprogrammet. Lämna det tomt för att bara tillåta den här datorn.",
  "Double click a row to open it, or touch it on a tablet or phone. The right button, or a finger held on the row, gives more to choose from. Everything is saved at once.": "Dubbelklicka på en rad för att öppna den, eller tryck på den på platta och mobil. Högerknappen, eller fingret kvar på raden, ger fler val. Allt sparas direkt.", "already exists!": "finns redan!", "Remove drawing first": "Ta bort lottningen först" } };
// JudoShiai's own words only: English where it has no translation.
export const own = (text) => lang.texts[text] ?? text;
export const _ = (text) => lang.texts[text] ?? ours[lang.code]?.[text] ?? text;
// The words on the sheets. deviation D-48: in the language of the screen.
export const sheetText = (text) => lang.sheet[text] ?? text;
export async function send(path, body) {
  const r = await fetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  return { ok: r.ok, ...(await r.json().catch(() => ({}))) };
}

/* the settings of the computer in the hall, the same for all the pages */
export const settings = {};
export async function load() {
  Object.assign(settings, await fetch("settings").then((r) => r.json()).catch(() => ({})));
  $("trial").hidden = !settings.demo;
}
let rev = 0;
export function follow(now, then) { // someone changed them on another page
  if (now === rev) return;
  rev = now;
  load().then(then);
}

/* the lamp */
export function lamp(is, waiting = 0) {
  $("lamp").dataset.is = is;
  $("queue").textContent = waiting > 0 ? waiting : "";
  const say = { ok: "Connected to JudoShiai", wait: "Looking for JudoShiai, or waiting for its answer", down: "No contact with JudoShiai" }[is];
  $("lamp").title = say;
  $("lamp").setAttribute("aria-label", say + (waiting ? ` (${waiting})` : ""));
}

/* What the server says, all the time. It speaks every five seconds: silence means this screen has lost
   it, whatever the lamp said. */
// deviation D-03
export function listen(address, show, lost) {
  let events, heard = 0;
  const start = () => {
    events?.close();
    heard = Date.now();
    events = new EventSource(address);
    events.onmessage = (e) => { heard = Date.now(); show(JSON.parse(e.data)); };
    events.onerror = lost;
  };
  setInterval(() => { if (Date.now() - heard > 12000) { lost(); start(); } }, 2000);
  document.addEventListener("visibilitychange", () => { if (!document.hidden && Date.now() - heard > 6000) { lost(); start(); } });
  start();
}

/* menus. An item is [text, what it does, ticked, one of several, key] */
const BAR = [...document.querySelectorAll("nav button[aria-haspopup=menu]")].map((b) => b.id);
let menus = {};
export function setMenus(m) { menus = m; }
export const notYet = (title) => box(title, [make("p", { textContent: _("Not built yet.") })]);
export function closeMenu() {
  $("menu").hidden = true;
  for (const b of BAR) $(b).setAttribute("aria-expanded", "false");
}
async function openMenu(id) {
  const was = !$("menu").hidden && $(id).getAttribute("aria-expanded") === "true";
  closeMenu();
  if (was) return;
  await load();
  const at = $(id).getBoundingClientRect();
  $(id).setAttribute("aria-expanded", "true");
  showMenu(menus[id](), document.dir === "rtl" ? innerWidth - at.right : at.left, at.bottom, innerHeight - at.bottom - 4);
}
// showMenu puts it this far from the side where lines start. Without a height it moves up to fit.
export function showMenu(items, side, top, height) {
  $("menu").replaceChildren(...items.map((item) => {
    if (!item) return make("hr");
    const [text, act, checked, one, key] = item;
    const tick = checked !== undefined;
    return make("button", { textContent: text, className: act.later ? "later" : "", aria: { role: tick ? (one ? "menuitemradio" : "menuitemcheckbox") : "menuitem", ...(tick ? { "aria-checked": String(!!checked) } : {}) },
      onclick: () => { closeMenu(); act(); } }, ...(key ? [make("kbd", { textContent: key })] : []));
  }));
  const m = $("menu");
  m.style.maxHeight = `${height ?? innerHeight - 8}px`;
  m.style.insetInlineStart = "0";
  m.hidden = false;
  if (!height) top = Math.max(4, Math.min(top, innerHeight - m.offsetHeight - 4));
  m.style.top = `${top + scrollY}px`;
  m.style.insetInlineStart = `${Math.max(0, Math.min(side, document.documentElement.clientWidth - m.offsetWidth - 2))}px`;
  m.querySelector("button").focus({ preventScroll: true });
}
for (const id of BAR) $(id).onclick = () => openMenu(id);
document.addEventListener("pointerdown", (e) => { if (!e.target.closest("#menu,nav button[aria-haspopup=menu]")) closeMenu(); });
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
export function box(title, body, ok = null) {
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
// Enter would press the first button, and that is Cancel.
$("box").addEventListener("keydown", (e) => {
  if (e.key !== "Enter" || e.target.tagName !== "INPUT") return;
  e.preventDefault();
  if (!$("box-ok").hidden) $("box-ok").click();
});
export const field = (label, props = {}) => {
  const input = make("input", { autocomplete: "off", ...props });
  return [input, make("label", { className: "row" }, make("span", { textContent: label }), input)];
};
/* language */
$("lang").onclick = () => {
  box(_("Language"), [make("div", { className: "langs" }, ...langs.map((l) => make("button", { type: "button", lang: l.code.replace("_", "-"), onclick: () => { $("box").close(); speak(l); } }, make("img", { src: `flags/${l.flag}.png`, alt: "" }), l.own)))]);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
};
let texts = {}, spoken = () => {};
export function speak(l) {
  lang = l;
  store(localStorage, "language", l.code);
  document.documentElement.lang = l.code.replace("_", "-");
  document.dir = l.code === "he" || l.code === "fa" ? "rtl" : "ltr";
  $("flag").src = `flags/${l.flag}.png`;
  $("lang").setAttribute("aria-label", `${_("Language")}: ${l.own}`);
  for (const [id, text] of Object.entries({ "box-cancel": "Cancel", ...texts })) $(id).textContent = _(text);
  spoken();
}
// Starts in the language chosen before, or the browser's own.
export function speakFirst(ids, then) {
  texts = ids;
  spoken = then;
  const wanted = store(localStorage, "language") ?? navigator.language.slice(0, 2);
  speak(langs.find((l) => l.code === wanted) ?? langs.find((l) => l.code === "en"));
}

/* the dialogs all the programs have */
export async function node() {
  await load();
  const [ip, row] = field(_("IP address:"), { value: settings.node, placeholder: settings.address, disabled: !!settings.demo });
  const state = make("p", { textContent: $("lamp").dataset.is === "ok" ? _("(Connection OK)") : _("(Connection broken)") });
  box(_("Address of the communication node"), [row, state], async () => (settings.demo || (await send("node", { node: ip.value })).ok ? "" : _("ERROR")));
}
export async function ownAddresses() {
  await load();
  box(_("Own IP addresses"), (settings.own ?? []).map((a) => make("p", { className: "mid", textContent: a })));
}
export const about = (name) => box(_("About"), [make("div", { className: "mid" }, make("img", { src: "icon.svg", alt: "" }),
  ...[`${name} ${settings.version ?? ""}`, "Free and open: GPL-3.0-or-later, without any warranty.", "Copyright 2026 Roger Aspelin and contributors", "Built on JudoShiai, Copyright 2006-2026 Hannu Jokinen, 2023-2025 Steve Horvath"].map((t) => make("p", { textContent: t })))]);
