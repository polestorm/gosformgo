// Załączniki: wybrane pliki idą do programu od razu, po jednym; „Usuń” podaje numer i nazwę pliku.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  document.addEventListener("change", function (e) {
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-files");
    if (!key || !sform.form().contains(e.target) || !e.target.files.length) return;
    var chosen = Array.prototype.slice.call(e.target.files); // odpowiedź na pierwszy plik podmieni to pole
    sform.send({ kind: "element", name: key, arg: "pick:" });
    chosen.forEach(function (file) { sform.send({ kind: "change", name: key }, null, file); });
  });
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-unfile]");
    if (!b || !sform.form().contains(b)) return;
    sform.send({ kind: "element", name: b.getAttribute("data-sf-unfile"), arg: "remove:" + b.getAttribute("data-sf-at") }, b);
  });
})();
