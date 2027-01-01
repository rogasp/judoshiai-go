// SPDX-License-Identifier: GPL-3.0-or-later
// Follows sheets.c in judoshiai/, see NOTICE.
// A sheet in a window of its own. It asks for the sheet again when the main window says that something is new, and now
// and then by itself (deviation D-160): a stream for each window would use up the connections that a browser has to one address.
const VERSION = new URL(import.meta.url).search;
const common = await import("./common.js" + VERSION);
const { leaf, picture } = await import("./leaf.js" + VERSION);
const { $, make, _, speakFirst } = common;

const cat = +new URLSearchParams(location.search).get("cat"), STEP = 1.2, MOST = 3;
let name = "", page = 0, zoom = 1, pages = 1, was = null, asked = 0;

async function news() {
  const n = ++asked, p = await leaf(cat, page), key = JSON.stringify([p, common.lang.code]);
  if (n !== asked || key === was) return;
  was = key;
  if (!p) return $("body").replaceChildren(make("p", { textContent: _("The category is not there any more, or there is no contact.") }));
  pages = p.pages;
  name = p.name;
  document.title = $("title").textContent = `${p.name}${pages > 1 ? ` ${page + 1}/${pages}` : ""}`;
  $("turn").hidden = pages < 2;
  $("turn").textContent = `${_("Page")} ${page + 1}/${pages}`;
  const { scrollTop, scrollLeft } = $("body");
  $("body").replaceChildren(picture(p));
  $("body").scrollTo(scrollLeft, scrollTop);
}
// deviation D-159: the zoom stays until it is changed
function size(to) {
  const e = $("body"), x = (e.scrollLeft + e.clientWidth / 2) / e.scrollWidth, y = (e.scrollTop + e.clientHeight / 2) / e.scrollHeight;
  zoom = Math.min(MOST, Math.max(1, to));
  e.style.setProperty("--zoom", zoom);
  e.scrollTo(x * e.scrollWidth - e.clientWidth / 2, y * e.scrollHeight - e.clientHeight / 2);
  $("size").textContent = `${Math.round(zoom * 100)} %`;
  $("smaller").disabled = zoom <= 1;
  $("bigger").disabled = zoom >= MOST;
}
const turn = () => { page = (page + 1) % pages; news(); };
$("smaller").onclick = () => size(zoom / STEP);
$("bigger").onclick = () => size(zoom * STEP);
$("whole").onclick = () => size(1);
$("turn").onclick = turn;
$("body").onclick = () => { if (pages > 1) turn(); };
$("print").onclick = () => open(`main/print?${new URLSearchParams({ kind: "sheets", list: cat, name, lang: common.lang.code })}`, "_blank");

speakFirst({}, () => {
  $("print").textContent = _("Print");
  $("whole").textContent = _("Whole sheet");
  for (const [id, text] of [["smaller", "Zoom out"], ["bigger", "Zoom in"], ["turn", "Next page"]]) $(id).setAttribute("aria-label", _(text));
  was = null;
  news();
});
size(1);
new BroadcastChannel("sheets").onmessage = news;
setInterval(() => { if (!document.hidden) news(); }, 5000);
document.addEventListener("visibilitychange", () => { if (!document.hidden) news(); });
