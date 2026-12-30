// Application bar (ADR 0052): the style changes on the page at once, and the program only remembers the choice; closing
// asks the program to close all windows of the user.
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
