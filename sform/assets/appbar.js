// Pasek aplikacji (ADR 0052): styl zmienia się od razu na stronie, a program tylko zapamiętuje wybór; zamknięcie
// prosi program o zamknięcie wszystkich okien użytkownika.
(function () {
  var sform = window.sform;
  if (!sform) return;
  document.addEventListener("change", function (e) {
    var s = e.target.closest && e.target.closest("[data-sf-theme-choice]");
    if (!s) return;
    document.documentElement.setAttribute("data-sf-theme", s.value);
    sform.send({ kind: "theme", arg: s.value });
  });
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-quit]");
    if (!b) return;
    sform.send({ kind: "quit" }, b);
  });
})();
