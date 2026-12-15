// Postęp: przycisk przerwania nie czeka w kolejce zdarzeń, bo ma dotrzeć do procedury, która właśnie trwa.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("button[data-sf-cancel]");
    if (!button || !sform.form().contains(button)) return;
    button.disabled = true;
    sform.post("cancel?name=" + encodeURIComponent(button.getAttribute("data-sf-cancel")));
  });
})();
