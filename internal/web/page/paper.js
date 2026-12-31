// SPDX-License-Identifier: GPL-3.0-or-later
// Follows sheets.c in judoshiai/, see NOTICE.
// Draws a page of a sheet that the program has worked out: a knockout, or a double or quadruple pool.
const NS = "http://www.w3.org/2000/svg", FONT = 'Arial,"Liberation Sans",sans-serif', WIDTH = 630, HEIGHT = 891, THIN = "0.9";
const pen = document.createElement("canvas").getContext("2d");
const wide = (text, size, bold) => { pen.font = `${bold ? "bold " : ""}${size * 10}px ${FONT}`; return pen.measureText(text).width / 10; };

function put(to, name, attributes, text) {
  const e = document.createElementNS(NS, name);
  for (const [k, v] of Object.entries(attributes)) if (v !== undefined && v !== "") e.setAttribute(k, v);
  if (text !== undefined) e.textContent = text;
  to.append(e);
  return e;
}
// deviation D-44: what there is no room for is cut, the end of the club first and then of the name
function fit(name, rest, tail, room, size, bold) {
  if (wide(name + rest + tail, size, bold) <= room) return name + rest + tail;
  while (rest.length > 3 && wide(`${name}${rest.trimEnd()}…${tail}`, size, bold) > room) rest = [...rest].slice(0, -1).join("");
  if (rest.length > 3) return `${name}${rest.trimEnd()}…${tail}`;
  while (name.length > 1 && wide(`${name.trimEnd()}…${tail}`, size, bold) > room) name = [...name].slice(0, -1).join("");
  return `${name.trimEnd()}…${tail}`;
}

// o: word (translates), people, grade, title, count
export function draw(p, o) {
  const svg = document.createElementNS(NS, "svg");
  for (const [k, v] of [["viewBox", `0 0 ${WIDTH} ${HEIGHT}`], ["font-family", FONT], ["role", "img"], ["aria-label", o.title.at(-1)]]) svg.setAttribute(k, v);
  const text = (x, y, size, s, more = {}) => put(svg, "text", { x, y, "font-size": size, ...more }, s);
  const middle = { "text-anchor": "middle" }, bold = { "font-weight": 700 };
  const struck = (who) => o.people.get(who)?.out ? { "text-decoration": "line-through" } : {};
  const last = (who) => o.people.get(who)?.last ?? "", first = (who) => o.people.get(who)?.first ?? "", club = (who) => o.people.get(who)?.club ?? "";
  const grade = (who) => o.grade(o.people.get(who)?.belt);

  const head = text(WIDTH / 2, 59, 21.4, o.title.join("\u00a0\u00a0\u00a0"), { ...middle, ...bold });
  if (p.pages > 1) put(head, "tspan", { "font-size": 14.3, "font-weight": 400 }, `\u00a0 (${p.page + 1}/${p.pages})`);
  text(WIDTH * 0.95, 75, 10.7, `${o.word("Competitors")}: ${o.count}`, { "text-anchor": "end" });
  const room = WIDTH - 20, long = wide(head.textContent, 21.4, true);
  if (long > room) head.setAttribute("font-size", 21.4 * room / long);

  put(svg, "path", { d: p.lines, fill: "none", stroke: "#000", "stroke-width": THIN });
  for (const r of p.rings) {
    put(svg, "circle", { cx: r.x, cy: r.y, r: r.r, fill: "#fff", stroke: "#000", "stroke-width": THIN });
    const size = r.n > 99 ? r.size * 0.8 : r.size; // deviation D-44
    text(r.x, r.y + size * 0.36, size, r.n, middle);
  }
  for (const t of p.texts) text(t.x, t.y, t.size, t.t);
  for (const n of p.names) {
    const [name, more, tail] = n.full ? [`${n.n ? `${n.n}. ` : ""}${first(n.who)} ${last(n.who)}`, club(n.who) ? `, ${club(n.who)}` : "", grade(n.who) ? ` (${grade(n.who)})` : ""] : [last(n.who), "", ""];
    const size = Math.max(n.size * 0.8, Math.min(n.size, n.size * 0.99 * n.w / wide(name + more + tail, n.size, n.b))); // deviation D-44
    text(n.x, n.y, size, fit(name, more, tail, n.w, size, n.b), { ...(n.b ? bold : {}), ...struck(n.who) });
  }

  for (const t of p.tables) {
    const all = t.w.reduce((a, b) => a + b), size = Math.min(10.7, t.h * 0.8), [title, letter] = t.title.split(" ");
    text(t.x + all / 2, t.y - 6.3, 12.8, letter ? o.word(`${title} ${letter}`) : o.word(title), { ...middle, ...bold });
    let lines = "", border = ""; // between those in the pool and what they have won
    t.rows.forEach((_r, i) => { lines += `M${t.x} ${t.y + t.h * (i + 1)}h${all}`; });
    let x = t.x;
    t.w.forEach((w, k) => {
      if (t.heads[k] === "Wins") border = `M${x} ${t.y}v${t.h * (t.rows.length + 1)}`;
      else if (k) lines += `M${x} ${t.y + t.h}v${t.h * t.rows.length}`;
      const base = (row) => t.y + t.h * (row + 0.5) + size * 0.36;
      const label = t.heads[k] && o.word(t.heads[k]);
      if (label) text(x + w / 2, base(0), Math.min(size, size * (w - 3) / wide(label, size, true)), label, { ...middle, ...bold });
      t.rows.forEach((r, i) => {
        const c = r[k] ?? {}, who = c.who;
        if (!who) { if (c.t) text(x + w / 2, base(i + 1), size, c.t, middle); return; }
        const name = `${first(who)} ${last(who)}`, left = w - 9;
        const s = c.what === "both" ? fit(name, club(who) ? `, ${club(who)}` : "", "", left, size, c.b) : fit({ name, grade: grade(who), club: club(who) }[c.what] ?? "", "", "", left, size, c.b);
        if (c.what === "grade") text(x + w / 2, base(i + 1), size, s, middle);
        else text(x + 6.3, base(i + 1), size, s, { ...(c.b ? bold : {}), ...(c.what === "name" && t.heads[1] === "Name" || c.what === "both" ? struck(who) : {}) });
      });
      x += w;
    });
    put(svg, "path", { d: lines, fill: "none", stroke: "#000", "stroke-width": THIN });
    if (border) put(svg, "path", { d: border, fill: "none", stroke: "#000", "stroke-width": 2 });
    put(svg, "rect", { x: t.x, y: t.y, width: all, height: t.h * (t.rows.length + 1), fill: "none", stroke: "#000", "stroke-width": 2 });
  }
  return svg;
}
