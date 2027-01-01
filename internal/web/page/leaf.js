// SPDX-License-Identifier: GPL-3.0-or-later
// A page of a sheet on the screen. The program draws it, the same as on paper.
const common = await import("./common.js" + new URL(import.meta.url).search);
const { make } = common;

export const leaf = (cat, page = 0, as = null) => fetch(`main/sheet?${new URLSearchParams({ cat, page, lang: common.lang.code, ...(as ? { as: JSON.stringify(as) } : {}) })}`)
  .then((r) => r.ok ? r.json() : null).catch(() => null);
export function picture(p) {
  const svg = document.importNode(new DOMParser().parseFromString(p.svg, "image/svg+xml").documentElement, true);
  svg.setAttribute("role", "img");
  svg.setAttribute("aria-label", p.name);
  return svg;
}
// A window for each category, or a tab on a tablet or phone. The same category again brings its window forward.
export function show(cat) {
  const w = open(`sheet?cat=${cat}`, `sheet-${cat}`, matchMedia("(pointer:coarse)").matches ? "" : "popup,width=720,height=980");
  w?.focus();
  return !!w;
}
