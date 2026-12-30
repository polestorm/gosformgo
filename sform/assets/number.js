// A number with arrows (as="spinner"): a click and the up/down keys change the value by a step, holding
// repeats. The program gets one change, after release.
(function () {
  "use strict";
  var turn = null; // the change in progress: field, direction and timer

  function fieldOf(id) {
    var input = document.getElementById(id);
    return input && !input.disabled && !input.readOnly ? input : null;
  }

  // We compute decimal numbers on integers, so that 0,1 + 0,2 gives 0,3.
  function parts(text) {
    var m = /^([-+]?)(\d*)(?:[.,](\d*))?$/.exec(text.replace(/[\s  ]/g, ""));
    return m && (m[2] || m[3]) ? { minus: m[1] === "-", whole: m[2] || "0", rest: m[3] || "" } : null;
  }
  function scaled(p, places) {
    var n = BigInt(p.whole + p.rest.padEnd(places, "0"));
    return p.minus ? -n : n;
  }

  // The character that separates thousands in the window's language must not be taken for the decimal one (1,234 in English).
  function plain(input) {
    var group = input.getAttribute("data-sf-group"), point = input.getAttribute("data-sf-point");
    var text = input.value.trim(), whole = text.split(point)[0];
    if (!/[.,]/.test(group) || !/^[-+]?\d{1,3}([.,]\d{3})+$/.test(whole)) return text;
    return whole.split(group).join("") + text.slice(whole.length);
  }

  // Changes the field by a step within min and max. It does not touch text that is not a number.
  function step(input, way) {
    var now = parts(plain(input) || "0"), by = parts(input.getAttribute("data-sf-step"));
    if (!now || !by) return false;
    var min = parts(input.getAttribute("data-min") || ""), max = parts(input.getAttribute("data-max") || "");
    var places = Math.max.apply(null, [now, by, min, max].map(function (p) { return p ? p.rest.length : 0; }));
    var was = scaled(now, places), n = was + scaled(by, places) * BigInt(way);
    // A value already beyond a limit returns to it, but a step in the wrong direction does not carry it over.
    if (max && n > scaled(max, places)) n = scaled(max, places);
    if (min && n < scaled(min, places)) n = scaled(min, places);
    if (n === was && input.value.trim() !== "") return false;
    var digits = String(n < 0n ? -n : n).padStart(places + 1, "0"), cut = digits.length - places;
    var text = (n < 0n ? "-" : "") + digits.slice(0, cut) + (places ? "." + digits.slice(cut) : "");
    input.setAttribute("aria-valuenow", text);
    input.value = text.replace(".", input.getAttribute("data-sf-point"));
    input.dispatchEvent(new Event("input", { bubbles: true }));
    return true;
  }

  function again() {
    var input = fieldOf(turn.id);
    if (input && step(input, turn.way)) turn.moved = true;
  }
  function finish() {
    var done = turn;
    turn = null;
    if (!done) return;
    clearTimeout(done.timer);
    var input = done.moved && fieldOf(done.id);
    if (input) input.dispatchEvent(new Event("change", { bubbles: true }));
  }

  document.addEventListener("pointerdown", function (e) {
    var arrow = e.target.closest && e.target.closest("[data-sf-spin]");
    if (!arrow || e.button !== 0) return;
    finish();
    var input = arrow.parentNode.querySelector("input");
    if (e.pointerType !== "touch") input.focus(); // on a touch screen focus would open the keyboard
    turn = { id: input.id, way: Number(arrow.getAttribute("data-sf-spin")), moved: false };
    var repeat = function () { again(); turn.timer = setTimeout(repeat, 70); };
    again();
    turn.timer = setTimeout(repeat, 400);
  });
  document.addEventListener("mousedown", function (e) {
    if (e.target.closest && e.target.closest("[data-sf-spin]")) e.preventDefault(); // the field keeps focus
  });
  document.addEventListener("pointerup", finish);
  document.addEventListener("pointercancel", finish);
  window.addEventListener("blur", finish);

  document.addEventListener("keydown", function (e) {
    if (!e.target.matches || !e.target.matches("input[data-sf-step]")) return;
    if ((e.key !== "ArrowUp" && e.key !== "ArrowDown") || e.altKey || e.ctrlKey || e.metaKey) {
      if (e.key !== "Shift") finish(); // Enter or Tab right after an arrow: the value is written first
      return;
    }
    e.preventDefault();
    if (!fieldOf(e.target.id)) return;
    if (!turn || turn.id !== e.target.id || turn.timer) { finish(); turn = { id: e.target.id, moved: false }; }
    turn.way = e.key === "ArrowUp" ? 1 : -1;
    again();
  }, true);
  document.addEventListener("keyup", function (e) {
    if (e.key === "ArrowUp" || e.key === "ArrowDown") finish();
  });
  document.addEventListener("focusout", function (e) {
    if (turn && e.target.id === turn.id) finish();
  }, true);
})();
