// Progress: the interrupt button does not wait in the event queue, because it must reach the procedure that is running.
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
