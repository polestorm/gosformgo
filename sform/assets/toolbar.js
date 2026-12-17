// Pasek narzędzi (ADR 0038): jedno miejsce w kolejności Tab, po przyciskach chodzą strzałki, Home i End
// (wzorzec ARIA toolbar). Kliknięcie idzie do programu jak każdy przycisk (data-sf-button).
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  function tools(bar) { return Array.prototype.slice.call(bar.querySelectorAll(".sf-tool:not([disabled]):not([hidden])")); }
  function roam(bar, to) {
    bar.querySelectorAll(".sf-tool").forEach(function (t) { t.tabIndex = t === to ? 0 : -1; });
  }
  document.addEventListener("keydown", function (e) {
    var bar = e.target.closest && e.target.closest(".sf-toolbar");
    if (!bar || !e.target.classList.contains("sf-tool")) return;
    var list = tools(bar), i = list.indexOf(e.target), to = null;
    if (e.key === "ArrowRight") to = list[(i + 1) % list.length];
    else if (e.key === "ArrowLeft") to = list[(i - 1 + list.length) % list.length];
    else if (e.key === "Home") to = list[0];
    else if (e.key === "End") to = list[list.length - 1];
    if (!to) return;
    e.preventDefault();
    roam(bar, to);
    to.focus();
  });
  // Po każdym rysowaniu: do paska wchodzi się na przycisk, który ostatnio miał fokus, albo na pierwszy dostępny.
  function scan() {
    var form = sform.form();
    if (!form) return null;
    form.querySelectorAll(".sf-toolbar").forEach(function (bar) {
      var list = tools(bar);
      roam(bar, list.indexOf(document.activeElement) >= 0 ? document.activeElement : list[0]);
    });
    return null;
  }
  sform.hooks.applied.push(scan);
  scan();
})();
