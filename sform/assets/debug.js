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
  // Zwijanie robi przeglądarka; okno tylko pamięta, czy dziennik jest zwinięty (jak zwijana grupa).
  document.addEventListener("click", function (e) {
    var head = e.target.closest && e.target.closest(".sf-debug > summary");
    if (!head) return;
    var box = head.parentElement; // w chwili kliknięcia ma jeszcze poprzedni stan
    sform.send({ kind: "open", name: box.getAttribute("data-sf-node"), arg: String(!box.open) });
    if (!box.open) setTimeout(function () { fit(box); }, 0);
  });
  sform.hooks.applied.push(function (form) { fit(form); return null; });
  fit(document);
})();
