// SPDX-License-Identifier: GPL-3.0-or-later
// Follows set_serial_dialog in common/serial.c in JudoShiai, see NOTICE.
const { make, _, box, field } = await import("./common.js" + new URL(import.meta.url).search);

const WRONG = { device: "That is not the name of a serial port. On Windows it is COM1, COM2 and so on, on Linux /dev/ttyUSB0 or /dev/ttyS0.",
  password: "The scale can only be chosen on the computer it is connected to, or with the password if there is one.", trial: "The trial has no scale." };

// dialog asks for the port. save sends it, and gives what the program says. On another device than the computer in
// the hall it can want the password.
export function dialog(saved, used, save, password = false) {
  const choice = (label, all, is) => {
    const e = make("select", {}, ...all.map((t, i) => make("option", { value: i, textContent: t })));
    e.value = String(is);
    return [e, make("label", { className: "row" }, make("span", { textContent: label }), e)];
  };
  const [on, a] = field(_("In Use"), { type: "checkbox", checked: used }), [device, b] = field(_("Device"), { value: saved?.device || "COM1", maxLength: 200, spellcheck: false });
  const [baud, c] = choice(_("Baudrate"), ["1200,N81", "9600,N81", "19200,N81", "38400,N81", "115200,N81"], saved?.baud ?? 0), [type, d] = choice(_("Type"), ["Normal", "Stathmos/Allvåg", "AP-1", "My Weight"], saved?.type ?? 0);
  const [word, e] = field(_("Password:"), { type: "password" });
  e.hidden = true;
  box(_("Serial Communication"), [make("div", { className: "serial" }, a, b, c, d, e)], async () => {
    const r = await save({ used: on.checked, device: device.value, baud: Number(baud.value), type: Number(type.value), password: word.value });
    if (r.error === "password" && password) {
      const again = !e.hidden;
      e.hidden = false;
      word.focus();
      return _(again ? "Wrong password!" : "Write the password");
    }
    return r.ok ? "" : _(WRONG[r.error] ?? "ERROR");
  });
}

// How the scale is, when there is something to say. deviation D-111
const SAY = { wait: "Looking for the scale", missing: "No contact with the scale. Is the cable in?", denied: "The port cannot be used. Another program may have it, or this user is not allowed to.",
  other: "That port cannot be used for a scale", taken: "Another screen uses the scale now" };
export const state = (is, device) => (SAY[is] ? `${_(SAY[is])}${device ? ` (${device})` : ""}` : "");
