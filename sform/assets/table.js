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
  // Tabela przeglądowa: porządek, strony, akcje na wierszu, otwarcie wiersza i chodzenie strzałkami.
  function tableOf(el) {
    var table = el && el.closest && el.closest(".sf-browse[data-sf-table]");
    return table && sform.form().contains(table) ? table : null;
  }
  function tell(table, arg, button) {
    sform.send({ kind: "element", name: table.getAttribute("data-sf-table"), arg: arg }, button);
  }
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-sort],[data-sf-page],[data-sf-action]");
    var table = tableOf(b);
    if (!table || b.disabled) return;
    if (b.hasAttribute("data-sf-sort")) tell(table, "sort:" + b.getAttribute("data-sf-sort"));
    else if (b.hasAttribute("data-sf-page")) tell(table, "page:" + b.getAttribute("data-sf-page"));
    else tell(table, "action:" + b.getAttribute("data-sf-action") + ":" + b.closest("tr").getAttribute("data-sf-row"), b);
  });
  document.addEventListener("dblclick", function (e) {
    var tr = e.target.closest && e.target.closest("tr[data-sf-row]");
    var table = tableOf(tr);
    if (table && !e.target.closest("button")) tell(table, "open:" + tr.getAttribute("data-sf-row"));
  });
  document.addEventListener("keydown", function (e) {
    var tr = e.target;
    if (!tr.matches || !tr.matches("tr[data-sf-row]")) return;
    var table = tableOf(tr);
    if (!table) return;
    if (e.key === "Enter") {
      e.preventDefault();
      e.stopPropagation(); // Enter otwiera wiersz, a nie naciska przycisk domyślny formularza
      tell(table, "open:" + tr.getAttribute("data-sf-row"));
    } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      var next = e.key === "ArrowDown" ? tr.nextElementSibling : tr.previousElementSibling;
      if (next && next.matches("tr[data-sf-row]")) {
        e.preventDefault();
        next.focus();
      }
    }
  }, true);

  document.addEventListener("focusin", function (e) { selectRow(e.target); });
  document.addEventListener("click", function (e) { selectRow(e.target); }, true);
})();
