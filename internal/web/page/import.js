// SPDX-License-Identifier: GPL-3.0-or-later
// Follows menuacts.c, another-shiai.c and import.c in judoshiai/, see NOTICE.
// Athletes from another competition, a text file or JSON, and to JSON.
const VERSION = new URL(import.meta.url).search;
const { $, make, _, send } = await import("./common.js" + VERSION);

let main;
export const start = (o) => { main = o; };

const kg = (grams) => grams ? (grams / 1000).toFixed(2).replace(".", ",") : "";
const text = (t) => make("p", { textContent: t });
const sign = (kind, title, more = "") => make("div", { className: `sign ${kind}`, role: "status" }, make("b", { textContent: title }), more);
const more = (at) => document.querySelectorAll(".act .more")[at];
// A window where the buttons are ours: there is nothing to say OK to yet.
function window_(title, body, ...buttons) {
  main.dialog(title, [make("div", { className: "im" }, ...body)], null, ...buttons);
  $("box-ok").hidden = true;
  $("box-cancel").hidden = false;
}
// The last window of an import.
const done = (title, body, ...buttons) => main.dialog(title, [make("div", { className: "im" }, ...body)], null, ...buttons);
const table = (heads, rows) => make("div", { className: "scr" }, make("table", {}, make("thead", {}, make("tr", {}, ...heads.map((h) => make("th", { textContent: _(h) })))),
  make("tbody", {}, ...rows.map((r) => make("tr", {}, ...r.map((v) => make("td", {}, v)))))));

// A file is one in the hall, or one that is sent in each time something is asked about it. It is not kept there (deviation D-166).
async function post(what, from, how) {
  const r = await fetch(`main/import/${what}?${from.file ? "name" : "file"}=${encodeURIComponent(from.name)}&how=${encodeURIComponent(JSON.stringify(how ?? {}))}`,
    { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: from.file ?? "" }).then(async (r) => ({ ok: r.ok, ...(await r.json()) })).catch(() => ({ ok: false, error: "No contact" }));
  if (r.ok) await main.refresh();
  return r;
}

async function pick(title, kind, next, extra = [], several = false) {
  const r = await fetch(`main/import/files?kind=${kind}`).then((r) => r.ok ? r.json() : null).catch(() => null);
  if (!r) return main.toast(_("No contact"));
  // A tablet or a phone may refuse endings it does not know, so there every file can be chosen.
  const mine = make("input", { type: "file", multiple: several, accept: main.touch.matches ? "" : { shiai: ".shi", text: ".csv,.txt,.tsv", json: ".json" }[kind], hidden: true }), sent = make("p", { className: "sent", hidden: true });
  const when = new Intl.DateTimeFormat(document.documentElement.lang, { dateStyle: "long" }), list = make("div", { className: "files" });
  let chosen = [];
  const show = () => {
    for (const b of list.children) b.setAttribute("aria-pressed", chosen.some((c) => !c.file && c.name === b.dataset.name));
    const here = chosen.filter((c) => c.file);
    sent.hidden = !here.length;
    sent.textContent = `${_("From this screen")}: ${here.map((c) => c.name).join(", ")}`;
    more(1).disabled = !chosen.length;
  };
  list.append(...r.files.map((f) => {
    const b = make("button", { type: "button", textContent: `${f.name}, ${when.format(new Date(`${f.date}T12:00`))}`, onclick: () => {
      const on = chosen.some((c) => !c.file && c.name === f.name);
      chosen = several ? (on ? chosen.filter((c) => c.file || c.name !== f.name) : [...chosen, { name: f.name }]) : [{ name: f.name }];
      show();
    } });
    b.dataset.name = f.name;
    return b;
  }));
  mine.onchange = () => {
    if (!mine.files.length) return;
    const sent = [...mine.files].map((file) => ({ name: file.name, file }));
    chosen = several ? [...chosen.filter((c) => !c.file), ...sent] : sent;
    show();
    more(1).focus();
  };
  const go = async () => {
    more(1).disabled = true;
    $("box-note").textContent = "...";
    const wrong = await next(several ? chosen : chosen[0]);
    if (wrong) { $("box-note").textContent = main.tell(wrong); more(1).disabled = false; }
  };
  window_(title, [list, sent, text(_(r.files.length ? "The files are in the program's folder on the computer in the hall. From another computer or tablet you can send in a file." : "There are no files here yet.")), ...extra, mine],
    [_(several ? "Send in files" : "Send in a file"), () => mine.click()], [_("Open"), go]);
  show();
}

const TAG = { new: "New", like: "Like one in another club" };
const people = (rows, before) => table([...(before ? ["Is"] : []), "Last Name", "First Name", "Club", "Reg. Category", "Weight", ...(before ? [] : ["Category"])],
  rows.map((p) => [...(before ? [make("span", { className: `tag ${p.is}`, textContent: _(p.is !== "there" ? TAG[p.is] : p.skip ? "There already, skipped" : "There already, added again") })] : []), p.last, p.first, p.club, p.reg, kg(p.weight), ...(before ? [] : [p.category])]));
// Who would be added, before anything is saved (deviation D-175)
function before(title, r, back, add) {
  const skipped = r.people.filter((p) => p.skip).length;
  window_(title, [people(r.people, true), text(`${r.n} ${_("will be added")}, ${skipped} ${_("skipped")}. ${_("Nothing is saved yet.")}`)], [_("Back"), back], [_("Add"), async () => {
    more(1).disabled = true;
    const wrong = await add();
    if (wrong) { $("box-note").textContent = main.tell(wrong); more(1).disabled = false; }
  }]);
}
const inUnplaced = () => _("They are in the category ? on the tab Competitors.");

/* everybody from another competition */
export function all() {
  const title = _("Add competitors"), ticks = [["weights", "With weights"], ["only", "Weighed only"], ["clean", "Clean up duplicates and update reg. categories"]].map(([k, t]) => [k, main.check(false), t]);
  const open = () => pick(title, "shiai", async (from) => {
    const how = Object.fromEntries(ticks.map(([k, e]) => [k, e.checked]));
    const add = async () => {
      const r = await post("all", from, how);
      if (!r.ok) return r.error;
      main.show("?");
      done(title, [sign("", how.clean ? `${r.n} ${_("competitors added and updated")} (${r.there} ${_("competitors already existed")}).` : `${r.n} ${_("competitors added unchanged")}.`, r.n ? inUnplaced() : ""), ...(r.n ? [people(r.people)] : [])]);
      return "";
    };
    if (!main.extra().import) return add();
    const r = await post("all", from, { ...how, look: true });
    if (!r.ok) return r.error;
    before(title, r, open, add);
    return "";
  }, ticks.map(([, e, t]) => make("label", { className: "sw one" }, e, make("span", { textContent: _(t) }))));
  return open();
}

/* only the weights */
export function weights() {
  const title = _("Update weights");
  return pick(title, "shiai", async (from) => {
    const r = await post("weights", from);
    if (!r.ok) return r.error;
    const names = r.done.map((p) => `${p.name} ${kg(p.weight)}`).join(", ");
    // deviation D-167: one list, where the original has a window for each
    done(title, [sign("", `${r.n} ${_("weights updated")}.`, names && `${names}.`), ...(r.differ.length ? [sign("y", `${r.differ.length} ${_(r.differ.length === 1 ? "weight does not match" : "weights do not match")}`, _("Nothing was changed for them.")),
      table(["Name", "Here", "In the file", "Club"], r.differ.map((p) => [p.name, kg(p.here), kg(p.there) + (p.as ? ` (${p.as})` : ""), p.club]))] : [])]);
    return "";
  });
}

/* one athlete, or a category with its matches */
const COLUMNS = [["last", "Last Name"], ["first", "First Name"], ["year", "Year of Birth"], ["grade", "Grade"], ["club", "Club"], ["country", "Country"], ["reg", "Reg. Category"], ["weight", "Weight"], ["id", "Id"]];
const order = new Intl.Collator(undefined, { numeric: true });
export function choose() {
  return pick(_("Choose from another competition"), "shiai", async (from) => {
    const r = await post("inside", from);
    if (!r.ok) return r.error;
    inside(from, r, { sort: "last", dir: 1, open: new Set(r.cats.length === 1 ? [r.cats[0].name] : []), on: null });
    return "";
  });
}
function inside(from, r, state, said = null) {
  const message = make("div", {}, said ?? text(_("Press a row and then the button, or double-click the row."))), body = make("tbody");
  const press = (e, act) => Object.assign(e, { tabIndex: 0, onclick: act, onkeydown: (k) => { if (k.target === e && (k.key === "Enter" || k.key === " ")) { k.preventDefault(); act(); } } });
  const select = (key) => {
    state.on = key;
    for (const e of body.children) e.setAttribute("aria-selected", e.dataset.key === key);
    const b = more(0); // deviation D-168
    b.disabled = !key;
    b.textContent = _(key?.startsWith("p") ? "Copy the competitor" : "Copy the whole category");
  };
  const copy = async () => {
    const key = state.on, value = key.slice(1), b = more(0);
    if (b.disabled) return;
    b.disabled = true;
    message.replaceChildren(text("..."));
    const c = key[0] === "c" ? await post("category", from, { name: value }) : await post("person", from, { index: +value });
    b.disabled = false;
    if (!c.ok) { message.replaceChildren(sign("y", main.tell(c.error))); return; }
    if (key[0] === "c") {
      main.show(value);
      message.replaceChildren(sign("", `${c.name} ${_("has been copied with competitors and matches")}.`, `${c.people} ${_("competitors")}, ${c.matches} ${_("matches")}${c.fought ? `, ${c.fought} ${_("of them fought already")}` : ""}${c.mat ? `. ${_("Tatami")} ${main.mat(c.mat)}` : ""}.`));
      return;
    }
    const p = r.people.find((p) => p.i === +value);
    main.show("?");
    // The news that a window has closed comes a little later: wait for it, or the next window is taken for closed.
    $("box").addEventListener("close", () => setTimeout(() => { // its window, with the weight marked. Afterwards this one comes back.
      main.edit(c.i);
      $("box").addEventListener("close", () => setTimeout(() => inside(from, r, state, sign("", `${p.first} ${p.last} ${_("copied")}.`, _(p.weight ? "The competitor is in the category ? with the weight." : "The competitor is in the category ?.")))), { once: true });
    }), { once: true });
    $("box").close();
  };
  const fill = () => {
    const by = (a, b) => state.dir * (typeof a[state.sort] === "number" ? a[state.sort] - b[state.sort] : order.compare(a[state.sort], b[state.sort])) || order.compare(a.last, b.last) || order.compare(a.first, b.first);
    body.replaceChildren(...r.cats.flatMap((c) => {
      const inIt = r.people.filter((p) => p.category === c.name).sort(by).map((p) => {
        const e = press(make("tr", { className: "p" }, ...COLUMNS.map(([k]) => make("td", { textContent: k === "weight" ? kg(p.weight) : p[k] || "" }))), () => select(`p${p.i}`));
        e.dataset.key = `p${p.i}`;
        return e;
      });
      const arrow = make("span", { className: "arrow", aria: { "aria-hidden": "true" } }), head = make("tr", { className: "g" }, make("td", { colSpan: COLUMNS.length }, arrow, `${c.name || "-"} (${inIt.length})${c.mat ? `, ${_("Tatami")} ${main.mat(c.mat)}` : ""}`));
      const unfold = () => { const on = state.open.has(c.name); head.setAttribute("aria-expanded", on); arrow.textContent = on ? "▾" : "▸"; for (const e of inIt) e.hidden = !on; };
      press(head, () => { if (!state.open.delete(c.name)) state.open.add(c.name); unfold(); select(`c${c.name}`); });
      head.dataset.key = `c${c.name}`;
      unfold();
      return [head, ...inIt];
    }));
    select(state.on);
  };
  body.ondblclick = (e) => { const key = e.target.closest("tr")?.dataset.key; if (key) { select(key); copy(); } };
  const heads = COLUMNS.map(([k, t]) => {
    const th = make("th", {}, make("button", { type: "button", textContent: _(t), onclick: () => {
      state.dir = state.sort === k ? -state.dir : 1;
      state.sort = k;
      for (const o of heads) o.removeAttribute("aria-sort");
      th.setAttribute("aria-sort", state.dir > 0 ? "ascending" : "descending");
      fill();
    } }));
    if (k === state.sort) th.setAttribute("aria-sort", state.dir > 0 ? "ascending" : "descending");
    return th;
  });
  window_(from.name, [message, make("div", { className: "scr tree" }, make("table", {}, make("thead", {}, make("tr", {}, ...heads)), body))], ["", copy], [_("Close"), () => $("box").close()]);
  $("box-cancel").hidden = true;
  fill();
}

/* a text file */
const FIELDS = ["Last Name:", "First Name:", "Year of Birth:", "Grade:", "Club:", "Country:", "Category:", "Weight:", "Id:", "Coach Id:", "Seeding:", "Club Seeding:", "Sex:", "Comment 1", "Comment 2", "Comment 3"];
export function textFile() {
  return pick(_("Add From a Text File"), "text", async (from) => {
    const r = await post("text", from, { do: "start" });
    if (!r.ok) return r.error;
    fields(from, r.how, r);
    return "";
  });
}
function fields(from, how, look) {
  const title = _("Add From a Text File"), first = make("p", { className: "first" });
  const rows = FIELDS.map((t, i) => {
    const e = main.select(Array.from({ length: 21 }, (_x, n) => [n, n ? `${_("Column")} ${n}` : _("Not used")]), how.columns[i]), value = make("span"), id = `im${i}`;
    e.id = id;
    e.onchange = () => { how.columns[i] = +e.value; show(); };
    return [e, value, make("label", { htmlFor: id, textContent: _(t) })];
  });
  const show = () => {
    first.textContent = look.first;
    rows.forEach(([, value], i) => { value.textContent = look.values[how.columns[i] - 1] ?? ""; });
  };
  let wait = 0, asked = 0;
  const again = () => {
    clearTimeout(wait);
    wait = setTimeout(async () => {
      const n = ++asked, r = await post("text", from, { do: "look", how });
      if (n !== asked || !first.isConnected) return;
      if (r.ok) { look = r; show(); }
      $("box-note").textContent = r.ok ? "" : main.tell(r.error);
    }, 200);
  };
  const box = (k, t, size) => { const e = main.input(how[k], { maxLength: size, id: `im-${k}` }); e.oninput = () => { how[k] = e.value; again(); }; return [make("label", { htmlFor: e.id, textContent: _(t) }), e]; };
  const tick = (k, t) => { const e = main.check(how[k]); e.onchange = () => { how[k] = e.checked; again(); }; return make("label", { className: "sw one" }, e, make("span", { textContent: _(t) })); };
  const back = () => fields(from, how, look);
  const add = async () => {
    const r = await post("text", from, { do: "add", how });
    if (!r.ok) return r.error;
    if (r.nameless) {
      done(title, [sign("r", _("Nobody was added"), _("The column for the last name or the first name is missing in every line. Check the columns and the column separator."))], [_("Back"), back]);
      return "";
    }
    main.show("?");
    done(title, [sign("", `${r.n} ${_("competitors added")}, ${r.errors} ${_("errors")} (${r.there} ${_("competitors existed already")}, 0 ${_("syntax errors")}).`, r.n ? inUnplaced() : ""), ...(r.n ? [people(r.people)] : [])], [_("Back"), back]);
    return "";
  };
  // deviation D-171: with Cancel nothing is said about how many were added
  main.dialog(title, [make("div", { className: "im" }, first, make("div", { className: "fields" }, ...rows.flatMap(([e, value, label]) => [label, e, value])),
    make("div", { className: "sets" }, ...box("girl", "Girl Text:", 19), ...box("separator", "Column Separator:", 7), ...box("quote", "Quote Character:", 7)), make("div", { className: "two" }, tick("header", "First line is header"), tick("utf8", "UTF-8")))], async () => {
    if (!main.extra().import) return keep(add);
    const r = await post("text", from, { do: "who", how });
    if (!r.ok) return main.tell(r.error);
    return keep(r.nameless ? add : () => before(title, r, back, add));
  });
  show();
}
// OK closes its window, unless there is something to say. Here the next one has taken its place.
const keep = async (next) => main.tell(await next() || " ");

/* JSON (deviation D-173) */
export function json() {
  const title = _("Read From Directory");
  return pick(title, "json", async (chosen) => {
    const body = { names: chosen.filter((c) => !c.file).map((c) => c.name), files: await Promise.all(chosen.filter((c) => c.file).map(async (c) => ({ name: c.name, text: await c.file.text() }))) };
    const ask = (more) => send("main/import/json", { ...body, ...more }).catch(() => ({ error: "No contact" }));
    const r = await ask({ look: true });
    if (!r.ok) return r.error;
    const yes = [];
    const end = async () => {
      const r = await ask({ yes });
      if (!r.ok) { done(title, [sign("r", _("Nothing was read"), main.tell(r.error))]); return; }
      await main.refresh();
      if (r.added.length) main.show("_NEW");
      done(title, [sign("", _("The files are read"), `${r.n} ${_(r.n === 1 ? "weight changed" : "weights changed")}${r.changed.length ? `: ${r.changed.map((c) => `${c.name}, ${kg(c.was) || "0"} ${_("to")} ${kg(c.now)}`).join("; ")}` : ""}. ${r.added.length ? `${_("Added to the category _NEW")}: ${r.added.join(", ")}.` : _("No new competitor was added.")}`),
        ...(r.skipped ? [sign("y", `${r.skipped} ${_("without a number, an ID or a name were skipped")}`)] : [])]);
    };
    const next = (at) => {
      if (at >= r.new.length) return end();
      const p = r.new[at];
      window_(_("Add competitor"), [make("p", { className: "who", textContent: `${p.reg} ${p.name} ${p.club}` }), text(`${_("Not in the competition. Add?")}${r.new.length > 1 ? ` (${at + 1} ${_("of")} ${r.new.length})` : ""}`)],
        [_("OK"), () => { yes.push(p.at); next(at + 1); }], [_("Add all"), () => { yes.push(...r.new.slice(at).map((p) => p.at)); end(); }], [_("Skip"), () => next(at + 1)]);
      $("box-cancel").hidden = true;
      more(0).focus(); // Enter says OK
    };
    await next(0);
    return "";
  }, [], true);
}
/* competition systems of one's own. The folder is on this screen's computer, and a tablet has no folders to choose (deviation D-214) */
const base64 = (file) => new Promise((done, not) => { const r = new FileReader(); r.onload = () => done(r.result.split(",")[1] ?? ""); r.onerror = not; r.readAsDataURL(file); });
const MOST = 8 << 20; // a file larger than this is not sent
export function systems() {
  const title = _("Load Custom Systems"), folder = !main.touch.matches;
  const mine = make("input", { type: "file", multiple: true, webkitdirectory: folder, hidden: true });
  mine.onchange = async () => {
    if (!mine.files.length) return;
    const all = [...mine.files].filter((f) => (f.webkitRelativePath || "").split("/").length < 3), files = all.filter((f) => /\.(txt|svg)$/.test(f.name)); // not what is in folders inside it
    const from = folder ? `${_("Reading the folder")} ${mine.files[0].webkitRelativePath.split("/")[0]}` : `${_("Reading files:")} ${all.length}`;
    more(0).disabled = true;
    $("box-note").textContent = "...";
    const r = await Promise.all(files.map(async (f) => ({ name: f.name, size: f.size, data: f.size > MOST ? "" : await base64(f) }))).then((files) => send("main/import/systems", { files })).catch(() => ({ error: "No contact" }));
    if (!r.ok) { $("box-note").textContent = main.tell(r.error ?? "The files could not be read");  more(0).disabled = false; mine.value = ""; return; }
    await main.refresh();
    const line = (kind, textContent) => make("p", { className: kind, textContent });
    const word = (m) => (t) => m.text.startsWith("Unexpected symbol") ? _(t) : t; // the others are names from the files
    const told = (m) => { let i = 0; return `${m.line ? `${_("Line")} ${m.line}: ` : ""}${_(m.text).replace(/%/g, () => word(m)(m.words?.[i++] ?? ""))}${m.list ? ` ${m.list.map((t) => _(t)).join(", ")}` : ""}`; };
    const save = () => { for (const e of r.examples) { const href = URL.createObjectURL(new Blob([Uint8Array.from(atob(e.data), (c) => c.charCodeAt(0))], { type: "image/svg+xml" })); make("a", { href, download: e.name }).click(); setTimeout(() => URL.revokeObjectURL(href), 60000); } };
    done(_("Messages"), [make("div", { className: "said", role: "log" }, line("", from), ...r.said.map((m) => line(m.kind, told(m))), ...(r.said.length ? [] : [line("wrong", _("There is no competition system among the files."))]))],
      ...(r.examples.length ? [[_("Save the example template"), save]] : []));
  };
  window_(title, [text(_(folder ? "Choose the folder with the systems. Both .txt and .svg are read." : "Select all files that belong to the systems, both .txt and .svg.")), mine], [_(folder ? "Choose folder" : "Choose files"), () => mine.click()]);
}
export const write = () => make("a", { href: `main/import/json?name=${encodeURIComponent(_("Competitors"))}`, download: "" }).click();
