// Tabela: wskazany wiersz. Strona zaznacza go od razu, program dowiaduje się zdarzeniem (od wskazanego
// wiersza może zależeć np. dostępność przycisku „Usuń”).
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;

  sform.hooks.values.push(function (out, form) {
    form.querySelectorAll("[data-sf-table]").forEach(function (el) {
      out[el.getAttribute("data-sf-table")] = Number(el.getAttribute("data-sf-selected"));
    });
  });

  // Program wskazał inny wiersz, niż miała strona (np. po „Dodaj pozycję”): kursor idzie do pierwszej
  // komórki tego wiersza, którą da się edytować.
  sform.hooks.applied.push(function (form, sent) {
    var moved = null;
    form.querySelectorAll("[data-sf-table]").forEach(function (table) {
      var key = table.getAttribute("data-sf-table");
      var row = table.getAttribute("data-sf-selected");
      if (key in sent && String(sent[key]) !== row && row !== "-1") {
        moved = table.querySelector('tr[data-sf-row="' + row + '"] [data-sf-value]:not([disabled]):not([readonly])') || moved;
      }
    });
    return moved;
  });

  function selectRow(target) {
    var tr = target.closest && target.closest("tr[data-sf-row]");
    var table = tr && tr.closest("[data-sf-table]");
    if (!table || !sform.form().contains(table)) return;
    var row = tr.getAttribute("data-sf-row");
    if (table.getAttribute("data-sf-selected") === row) return;
    table.querySelectorAll("tr.sf-selected").forEach(function (el) { el.classList.remove("sf-selected"); });
    tr.classList.add("sf-selected");
    table.setAttribute("data-sf-selected", row);
    sform.send({ kind: "select", name: table.getAttribute("data-sf-table") });
  }
  document.addEventListener("focusin", function (e) { selectRow(e.target); });
  document.addEventListener("click", function (e) { selectRow(e.target); }, true);
})();
