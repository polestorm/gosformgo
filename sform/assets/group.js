// Grupę zwija przeglądarka; skrypt mówi programowi, co użytkownik zwinął albo rozwinął.
(function () {
  document.addEventListener("click", function (e) {
    var summary = e.target.closest && e.target.closest(".sf-collapsible > summary");
    if (!summary) return;
    var group = summary.parentElement; // w chwili kliknięcia ma jeszcze poprzedni stan
    sform.send({ kind: "open", name: group.getAttribute("data-sf-vis"), arg: String(!group.open) });
  });
})();
