// SPDX-License-Identifier: GPL-3.0-or-later
// Follows judoweight/svg.c and judoweight/print.c in JudoShiai, see NOTICE.
// The label after a weigh-in: an SVG file with the competitor filled in, and the browser prints it.

const ENTITY = { "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&apos;", '"': "&quot;" };
const escaped = (t) => String(t).replace(/[&<>'"]/g, (c) => ENTITY[c]).replace(/[\x00-\x08\x0b\x0c\x0e-\x1f]/g, "");
const two = (n) => String(n).padStart(2, "0");
export const moment = (d) => `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${two(d.getHours())}:${two(d.getMinutes())}:${two(d.getSeconds())}`;

// fill puts the competitor in the template: %c-first-s-last, %c-weight, %c-'any text', %d for the time.
export function fill(template, who, when) {
  const letter = (c) => c !== undefined && /[a-zCM#=]/.test(c), digit = (c) => c !== undefined && /[0-9]/.test(c);
  let out = "", i = 0;
  while (i < template.length) {
    if (template[i] !== "%" || !letter(template[i + 1])) { out += template[i++]; continue; }
    i++;
    const parts = [];
    while (letter(template[i]) || digit(template[i]) || "-'|!".includes(template[i] ?? " ")) {
      let code = "";
      while (letter(template[i])) code += template[i++];
      if (template[i] === "-") i++;
      while (digit(template[i])) i++;
      if (template[i] === "-") i++;
      parts.push({ code });
      if (template[i] === "'" || template[i] === "|") {
        let text = "";
        for (i++; i < template.length && template[i] !== "'" && template[i] !== "|"; i++) text += template[i];
        i++;
        parts.push({ text });
      }
      if (template[i] === "!") { i++; break; }
    }
    const kind = parts[0].code[0], values = { first: who.first, last: who.last, club: who.club, country: who.country, weight: who.weight, s: " " };
    if (kind === "c") for (const p of parts.slice(1)) out += p.text !== undefined ? p.text : escaped(Object.hasOwn(values, p.code) ? values[p.code] : "");
    else if (kind === "d") out += moment(when);
  }
  return out;
}

// JudoWeight without a template: the time and the weight, bold, 14 points, 18 points in from the margins.
export const plain = (who, when) => `<svg xmlns="http://www.w3.org/2000/svg" width="250" height="60" viewBox="0 0 250 60"><g font-family="Arial,sans-serif" font-weight="bold" font-size="14"><text x="18" y="18">${moment(when)}</text><text x="18" y="33.5">${escaped(who.weight)} kg</text></g></svg>`;

// JudoShiai reads sizes at 90 to an inch, and prints that many points.
const UNIT = { "": 1, px: 1, pt: 1.25, pc: 15, mm: 90 / 25.4, cm: 90 / 2.54, in: 90 };
function size(text, otherwise) {
  const m = /^\s*([0-9]*\.?[0-9]+(?:e[+-]?[0-9]+)?)\s*([a-z%]*)\s*$/i.exec(text ?? "");
  return m && m[2].toLowerCase() in UNIT && Number(m[1]) > 0 ? Number(m[1]) * UNIT[m[2].toLowerCase()] : otherwise;
}

// read gives the template as a document, or nothing when it is no SVG. Scripts are never let in. As a picture,
// which is how it is shown, the browser also fetches nothing for it. (deviation D-115)
export function read(text) {
  const doc = new DOMParser().parseFromString(text, "image/svg+xml"), svg = doc.documentElement;
  if (svg.localName !== "svg" || svg.namespaceURI !== "http://www.w3.org/2000/svg" || doc.querySelector("parsererror")) return null;
  for (const e of doc.querySelectorAll("*")) {
    if (["script", "foreignobject", "iframe"].includes(e.localName.toLowerCase())) return null;
    for (const a of e.attributes) if (/^on/i.test(a.localName)) return null;
  }
  return svg;
}

export function picture(text, fit) {
  const svg = read(text);
  if (!svg) return null;
  const view = (svg.getAttribute("viewBox") ?? "").trim().split(/[\s,]+/).map(Number), known = view.length === 4 && view[2] > 0 && view[3] > 0;
  const width = size(svg.getAttribute("width"), known ? view[2] : 100), height = size(svg.getAttribute("height"), known ? view[3] : 100);
  if (!known) svg.setAttribute("viewBox", `0 0 ${width} ${height}`);
  if (fit) svg.setAttribute("preserveAspectRatio", "none"); // both ways, as JudoWeight
  svg.setAttribute("width", width);
  svg.setAttribute("height", height);
  return { text: new XMLSerializer().serializeToString(svg), width, height };
}

// print opens the browser's print window for one label, as JudoWeight does after each weight.
export async function print(who, { template = "", bare = false, fit = false } = {}) {
  const when = new Date(), fitted = fit && !!template;
  const pic = picture(template ? fill(template, who, when) : plain(who, when), fitted);
  if (!pic) return false;
  const img = document.getElementById("label"), address = URL.createObjectURL(new Blob([pic.text], { type: "image/svg+xml" }));
  // The page itself has no margins (weight.css), we keep them here: then a label that is too large goes out over the
  // lower margin, as JudoWeight's does, and the browser writes no address on it. They are GTK's own, in points.
  // deviation D-114: really without margins. JudoWeight makes the label as large as the paper, and starts it at the margin.
  // The choice is for templates only, there and here.
  const [edge, bottom] = bare && template ? [0, 0] : [18, 40.3];
  img.style.left = img.style.top = `${edge}pt`;
  img.src = address;
  img.style.width = fitted ? `calc(100% - ${2 * edge}pt)` : `${pic.width}pt`;
  img.style.height = fitted ? `calc(100% - ${edge + bottom}pt)` : `${pic.height}pt`;
  try {
    await img.decode();
    document.documentElement.classList.add("label");
    await new Promise((done) => {
      // Some browsers go on at once, others when the window is closed.
      addEventListener("afterprint", done, { once: true });
      window.print();
      setTimeout(done, 60000);
    });
  } finally {
    document.documentElement.classList.remove("label");
    img.removeAttribute("src");
    URL.revokeObjectURL(address);
  }
  return true;
}
