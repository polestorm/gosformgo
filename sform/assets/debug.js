// Dziennik debugowania (ADR 0051): wysokość w wierszach z data-sf-lines (CSP nie pozwala na style w znaczniku)
// i przewinięcie do ostatniego wiersza po każdej zmianie.
(function () {
  var sform = window.sform;
  if (!sform) return;
  function fit(root) {
    root.querySelectorAll(".sf-debug-log[data-sf-lines]").forEach(function (log) {
      var lines = parseInt(log.getAttribute("data-sf-lines"), 10) || 8;
      log.style.height = "calc(" + lines + " * 1.35em + 0.8rem)";
      log.scrollTop = log.scrollHeight;
    });
  }
  sform.hooks.applied.push(function (form) { fit(form); return null; });
  fit(document);
})();
