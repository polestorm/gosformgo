// Window split (ADR 0039): the mouse or the keyboard moves the border (arrows by a step, Home and End to the end),
// the page changes only data-sf-size, and after release tells the program where the border stopped (event open).
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var MIN = 20, STEP = 5;

  function split(bar) { return bar.parentNode; }
  function size(el) { return Number(el.getAttribute("data-sf-size")); }
  function set(el, v) {
    v = Math.min(100 - MIN, Math.max(MIN, Math.round(v / STEP) * STEP));
    el.setAttribute("data-sf-size", String(v));
    el.querySelector(":scope > .sf-split-bar").setAttribute("aria-valuenow", String(v));
    return v;
  }
  function tell(el) { sform.send({ kind: "open", name: el.getAttribute("data-sf-split"), arg: String(size(el)) }); }

  document.addEventListener("pointerdown", function (e) {
    var bar = e.target.closest && e.target.closest(".sf-split-bar");
    if (!bar || e.button !== 0) return;
    e.preventDefault();
    var el = split(bar), box = el.getBoundingClientRect(), start = size(el);
    bar.setPointerCapture(e.pointerId);
    bar.setAttribute("data-sf-dragging", "");
    bar.focus();
    function move(ev) { set(el, (ev.clientX - box.left) / box.width * 100); }
    function up() {
      bar.removeEventListener("pointermove", move);
      bar.removeEventListener("pointerup", up);
      bar.removeEventListener("pointercancel", up);
      bar.removeAttribute("data-sf-dragging");
      if (size(el) !== start) tell(el);
    }
    bar.addEventListener("pointermove", move);
    bar.addEventListener("pointerup", up);
    bar.addEventListener("pointercancel", up);
  });

  document.addEventListener("keydown", function (e) {
    var bar = e.target.closest && e.target.closest(".sf-split-bar");
    if (!bar) return;
    var el = split(bar), v = size(el), to;
    if (e.key === "ArrowLeft") to = v - STEP;
    else if (e.key === "ArrowRight") to = v + STEP;
    else if (e.key === "Home") to = MIN;
    else if (e.key === "End") to = 100 - MIN;
    else return;
    e.preventDefault();
    if (set(el, to) !== v) tell(el);
  });
})();
