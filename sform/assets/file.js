// Wybór pliku: plik idzie do programu od razu po wybraniu, razem ze zdarzeniem zmiany.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  document.addEventListener("change", function (e) {
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-file");
    if (!key || !sform.form().contains(e.target) || !e.target.files.length) return;
    sform.send({ kind: "change", name: key }, null, e.target.files[0]);
  });
})();
