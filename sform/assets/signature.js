// Podpis: przycisk prosi program, a on sprawdza osobę i podpisuje.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-sign]");
    if (b && sform.form().contains(b)) sform.send({ kind: "element", name: b.getAttribute("data-sf-sign"), arg: "" }, b);
  });
})();
