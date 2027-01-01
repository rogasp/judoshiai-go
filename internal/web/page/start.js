// SPDX-License-Identifier: GPL-3.0-or-later
if ((localStorage.getItem("language") ?? navigator.language).startsWith("sv")) {
  document.getElementById("t-main").textContent = "Tävlingen";
  document.getElementById("t-weight").textContent = "Invägning";
  document.getElementById("t-info").textContent = "Infotavla";
  document.getElementById("t-timer").textContent = "Klocka och poäng";
  document.getElementById("t-judogi").textContent = "Dräktkontroll";
}
