// Tabela: wskazany wiersz. Strona zaznacza go od razu, program dowiaduje się zdarzeniem (od wskazanego
// wiersza może zależeć np. dostępność przycisku „Usuń”).
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;

  sform.hooks.values.push(function (out, form) {
    form.querySelectorAll("[data-sf-table]").forEach(function (el) {
      out[el.getAttribute("data-sf-table")] = Number(el.getAttribute("data-sf-selected"));
      // Zaznaczone wiersze tabeli z multiselect idą z każdym zdarzeniem.
      if (el.querySelector("[data-sf-checkall]")) {
        out[el.getAttribute("data-sf-table") + "#checked"] = Array.prototype.map.call(
          el.querySelectorAll("[data-sf-check]:checked"), function (box) { return Number(box.getAttribute("data-sf-check")); });
      }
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
        moved = table.querySelector('tr[data-sf-row="' + row + '"] :is([data-sf-value],[data-sf-cell] input):not([disabled]):not([readonly])') || moved;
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
  // Zaznaczanie wielu wierszy: program dowiaduje się od razu (od zaznaczenia zależą np. przyciski).
  document.addEventListener("change", function (e) {
    var box = e.target.matches && e.target.matches("[data-sf-check],[data-sf-checkall]") && e.target;
    var table = box && tableOf(box);
    if (!table) return;
    if (box.hasAttribute("data-sf-checkall")) {
      table.querySelectorAll("[data-sf-check]").forEach(function (b) { b.checked = box.checked; });
    }
    sform.send({ kind: "select", name: table.getAttribute("data-sf-table") });
  });

  var usable = ":is([data-sf-value],[data-sf-cell] input):not([disabled]):not([readonly])";
  // Edycja wiersza: po wejściu w edycję kursor idzie do pierwszego pola wiersza, po wyjściu wraca na wiersz.
  var goEdit = false, goRow = false, goPast = null, tries = 0;
  sform.hooks.applied.push(function (form) {
    // Odpowiedź na wcześniejsze zdarzenie (np. wskazanie wiersza) może przyjść pierwsza, więc zamiar
    // przeżywa jedną odpowiedź, w której nie było dokąd pójść.
    var el = null;
    if (goEdit) el = form.querySelector("tr.sf-editing " + usable);
    else if (goPast) {
      // Po ostatnim polu wiersza, gdy pola stoją otwarte zawsze: pierwsze pole następnego wiersza, a w ostatnim
      // wierszu kursor zostaje. Wiersz z błędem nie puszcza dalej.
      var past = form.querySelector('[data-sf-table="' + goPast.key + '"] tr[data-sf-row="' + goPast.row + '"]');
      var after = past && past.nextElementSibling;
      el = past && past.querySelector("[aria-invalid=true]") || after && after.matches("tr[data-sf-row]") && after.querySelector(usable) ||
        past && Array.prototype.slice.call(past.querySelectorAll(usable)).pop() || null;
    } else if (goRow) el = form.querySelector(":is(tr.sf-editing,tr.sf-pending) [aria-invalid=true]") || form.querySelector(".sf-browse tr.sf-selected[tabindex]") ||
      form.querySelector(".sf-browse tr.sf-selected " + usable);
    if (el || tries > 0) goEdit = goRow = goPast = null;
    tries = el ? 0 : tries + 1;
    return el;
  });
  document.addEventListener("keydown", function (e) {
    var tr = e.target.closest && e.target.closest("tr[data-sf-row]");
    var table = tr && tableOf(tr);
    if (!table || e.target === tr || e.defaultPrevented) return; // klawisz obsłużył już edytor komórki
    if (e.key === "Enter" && table.hasAttribute("data-sf-next") && e.target.matches("input:not([data-sf-check]),select")) {
      // nextonenter: Enter idzie do następnego pola wiersza, a w ostatnim zatwierdza wiersz.
      e.preventDefault();
      e.stopPropagation();
      var cells = Array.prototype.slice.call(tr.querySelectorAll(usable));
      var next = cells[cells.indexOf(e.target) + 1];
      if (!next) {
        if (tr.matches(".sf-editing")) goRow = true;
        else goPast = { key: table.getAttribute("data-sf-table"), row: tr.getAttribute("data-sf-row") };
        tell(table, "post:");
        return;
      }
      next.focus();
      if (next.select) next.select();
      return;
    }
    if (!tr.matches(".sf-editing,.sf-pending")) return;
    if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); goRow = true; tell(table, "cancel:" + tr.getAttribute("data-sf-row")); }
    else if (e.key === "Enter" && tr.matches(".sf-editing") && !e.target.matches("textarea,button")) { e.preventDefault(); e.stopPropagation(); goRow = true; tell(table, "post:"); }
  }, true);

  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-sort],[data-sf-page],[data-sf-action],[data-sf-nofilter],[data-sf-shift],[data-sf-insert],[data-sf-edit],[data-sf-post],[data-sf-undo],[data-sf-delete]");
    var table = tableOf(b);
    if (!table || b.disabled) return;
    var tr = b.closest("tr[data-sf-row]");
    var at = tr ? tr.getAttribute("data-sf-row") : "";
    if (b.hasAttribute("data-sf-insert")) { goEdit = true; tell(table, "insert:"); }
    else if (b.hasAttribute("data-sf-edit")) { goEdit = true; tell(table, "edit:" + at); }
    else if (b.hasAttribute("data-sf-post")) { goRow = true; tell(table, "post:"); }
    else if (b.hasAttribute("data-sf-undo")) { goRow = true; tell(table, "cancel:" + at); }
    else if (b.hasAttribute("data-sf-delete")) { goRow = true; tell(table, "delete:" + at); }
    else if (b.hasAttribute("data-sf-nofilter")) tell(table, "nofilter:");
    else if (b.hasAttribute("data-sf-shift")) tell(table, "shift:" + b.getAttribute("data-sf-shift"));
    else if (b.hasAttribute("data-sf-sort")) tell(table, "sort:" + b.getAttribute("data-sf-sort"));
    else if (b.hasAttribute("data-sf-page")) tell(table, "page:" + b.getAttribute("data-sf-page"));
    else tell(table, "action:" + b.getAttribute("data-sf-action") + ":" + b.closest("tr").getAttribute("data-sf-row"), b);
  });
  // dragselect: przeciągnięcie wciśniętą myszą po wierszach zaznacza je albo odznacza, zależnie od tego, jaki był
  // pierwszy. Powrót w górę cofa wiersze, z których mysz zeszła. Tabelę w tym czasie może podmienić odpowiedź
  // programu, więc pamiętamy numery wierszy, a nie elementy.
  var drag = null;
  function boxesOf(key) {
    return Array.prototype.slice.call(sform.form().querySelectorAll('[data-sf-table="' + key + '"] [data-sf-check]'));
  }
  function paintDrag() {
    var boxes = boxesOf(drag.key);
    var rows = boxes.map(function (b) { return b.getAttribute("data-sf-check"); });
    var a = rows.indexOf(drag.from), z = rows.indexOf(drag.to);
    if (a < 0 || z < 0) return;
    boxes.forEach(function (b, i) {
      b.checked = i >= Math.min(a, z) && i <= Math.max(a, z) ? drag.on : !!drag.was[rows[i]];
    });
  }
  document.addEventListener("pointerdown", function (e) {
    drag = null;
    var tr = e.target.closest && e.target.closest("tr[data-sf-row]");
    var table = tr && tableOf(tr);
    if (!table || !table.hasAttribute("data-sf-drag") || e.button !== 0 || e.pointerType === "touch") return;
    if (e.target.closest("button,select,textarea,a,input:not([data-sf-check])")) return;
    var row = tr.getAttribute("data-sf-row"), was = {};
    boxesOf(table.getAttribute("data-sf-table")).forEach(function (b) { was[b.getAttribute("data-sf-check")] = b.checked; });
    drag = { key: table.getAttribute("data-sf-table"), from: row, to: row, was: was, on: !was[row], moved: false };
  });
  document.addEventListener("pointermove", function (e) {
    if (!drag) return;
    if (!(e.buttons & 1)) { drag = null; return; }
    var at = document.elementFromPoint(e.clientX, e.clientY);
    var tr = at && at.closest("tr[data-sf-row]");
    var table = tr && tableOf(tr);
    if (!table || table.getAttribute("data-sf-table") !== drag.key) return;
    var row = tr.getAttribute("data-sf-row");
    if (row === drag.to) return;
    drag.to = row;
    drag.moved = true;
    document.documentElement.classList.add("sf-dragging");
    window.getSelection().removeAllRanges();
    paintDrag();
  });
  sform.hooks.applied.push(function () { if (drag && drag.moved) paintDrag(); return null; });
  document.addEventListener("pointerup", function () {
    var done = drag;
    if (done && done.moved) {
      paintDrag();
      // Kliknięcie po puszczeniu myszy na tym samym polu przestawiłoby je jeszcze raz.
      var stop = function (e) { e.preventDefault(); e.stopPropagation(); };
      document.addEventListener("click", stop, { capture: true, once: true });
      setTimeout(function () { document.removeEventListener("click", stop, true); }, 0);
      sform.send({ kind: "select", name: done.key });
    }
    drag = null;
    document.documentElement.classList.remove("sf-dragging");
  });

  // Filtr kolumny: warunek idzie do programu po zatwierdzeniu wartości (Enter albo wyjście z pola) i po
  // zmianie rodzaju warunku. Tabela wraca wtedy narysowana od nowa, więc kursor trzeba oddać polu filtra.
  var back = null;
  function sendFilter(el, keep) {
    var table = tableOf(el);
    var box = el.closest(".sf-filter");
    if (!table || !box) return;
    var value = box.querySelector("[data-sf-filter]");
    var to = box.querySelector("[data-sf-filter-to]");
    var op = box.querySelector("[data-sf-filter-op]");
    var field = value ? value.getAttribute("data-sf-filter") : op.getAttribute("data-sf-filter-op");
    back = keep ? el.id : null;
    tell(table, "filter:" + JSON.stringify({
      field: field,
      op: op ? op.value : value.getAttribute("data-sf-op"),
      value: value ? value.value : "",
      to: to ? to.value : ""
    }));
  }
  sform.hooks.applied.push(function () {
    var el = back && document.getElementById(back);
    back = null;
    return el || null;
  });
  document.addEventListener("change", function (e) {
    if (!e.target.matches || !e.target.matches("[data-sf-filter],[data-sf-filter-to],[data-sf-filter-op]")) return;
    if (e.target.sfSent === e.target.value) return; // Enter już wysłał tę wartość
    sendFilter(e.target, e.target.matches("select"));
  });
  document.addEventListener("keydown", function (e) {
    if (e.key !== "Enter" || !e.target.matches || !e.target.matches("input[data-sf-filter],input[data-sf-filter-to]")) return;
    e.preventDefault();
    e.stopPropagation(); // Enter zatwierdza filtr, a nie naciska przycisk domyślny formularza
    e.target.sfSent = e.target.value;
    sendFilter(e.target, true);
  }, true);

  // Układ kolumn: szerokość (przeciąganie krawędzi nagłówka), widoczność i kolejność (lista „Kolumny”
  // albo przeciągnięcie nagłówka na inny). Szerokość nadaje skrypt, bo strona nie ma stylów w atrybutach.
  function applyWidths(root) {
    root.querySelectorAll(".sf-browse th[data-sf-width]").forEach(function (th) {
      var w = th.getAttribute("data-sf-width") + "px";
      th.style.width = th.style.minWidth = th.style.maxWidth = w;
      var at = th.cellIndex;
      // Każda komórka kolumny, także w wierszu filtrów: inaczej najszersza z nich rozpycha kolumnę.
      Array.prototype.forEach.call(th.closest("table").rows, function (tr) {
        var td = tr.cells[at];
        if (td && td !== th && td.colSpan === 1) { td.style.maxWidth = w; td.classList.add("sf-clip"); }
      });
    });
  }
  applyWidths(document);
  var openMenus = {};
  document.addEventListener("toggle", function (e) {
    var table = e.target.matches && e.target.matches("details[data-sf-columns]") && tableOf(e.target);
    if (table) openMenus[table.getAttribute("data-sf-table")] = e.target.open;
  }, true);
  sform.hooks.applied.push(function (form) {
    applyWidths(form);
    form.querySelectorAll("details[data-sf-columns]").forEach(function (d) {
      var table = tableOf(d);
      if (table && openMenus[table.getAttribute("data-sf-table")]) d.open = true;
    });
    return null;
  });
  document.addEventListener("change", function (e) {
    var box = e.target.matches && e.target.matches("[data-sf-colshow]") && e.target;
    var table = box && tableOf(box);
    if (table) tell(table, (box.checked ? "show:" : "hide:") + box.getAttribute("data-sf-colshow"));
  });
  var sizing = null;
  document.addEventListener("pointerdown", function (e) {
    var grip = e.target.closest && e.target.closest("[data-sf-resize]");
    var table = grip && tableOf(grip);
    if (!table) return;
    e.preventDefault();
    var th = grip.closest("th");
    sizing = { table: table, th: th, field: grip.getAttribute("data-sf-resize"), x: e.clientX, w: th.getBoundingClientRect().width };
  });
  document.addEventListener("pointermove", function (e) {
    if (!sizing) return;
    var w = Math.max(40, Math.round(sizing.w + e.clientX - sizing.x));
    sizing.th.setAttribute("data-sf-width", w);
    applyWidths(sizing.table);
  });
  document.addEventListener("pointerup", function () {
    if (!sizing) return;
    var s = sizing;
    sizing = null;
    tell(s.table, "width:" + s.field + ":" + s.th.getAttribute("data-sf-width"));
  });
  var moving = null;
  document.addEventListener("dragstart", function (e) {
    var th = e.target.closest && e.target.closest("th[data-sf-move]");
    if (!th || sizing || !tableOf(th)) { if (sizing) e.preventDefault(); return; }
    moving = { table: tableOf(th), field: th.getAttribute("data-sf-move") };
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", moving.field);
  });
  function dropTarget(e) {
    var th = moving && e.target.closest && e.target.closest("th[data-sf-move]");
    return th && tableOf(th) === moving.table && th.getAttribute("data-sf-move") !== moving.field ? th : null;
  }
  document.addEventListener("dragover", function (e) { if (dropTarget(e)) e.preventDefault(); });
  document.addEventListener("drop", function (e) {
    var th = dropTarget(e);
    if (!th) return;
    e.preventDefault();
    tell(moving.table, "move:" + moving.field + ":" + th.getAttribute("data-sf-move"));
    moving = null;
  });
  document.addEventListener("dragend", function () { moving = null; });

  document.addEventListener("dblclick", function (e) {
    var tr = e.target.closest && e.target.closest("tr[data-sf-row]");
    var table = tableOf(tr);
    var enter = table && table.getAttribute("data-sf-enter");
    if (!enter || e.target.closest("button,input,select,textarea")) return;
    goEdit = enter === "edit";
    tell(table, enter + ":" + tr.getAttribute("data-sf-row"));
  });
  document.addEventListener("keydown", function (e) {
    var tr = e.target;
    if (!tr.matches || !tr.matches("tr[data-sf-row]")) return;
    var table = tableOf(tr);
    if (!table) return;
    var row = tr.getAttribute("data-sf-row");
    var enter = table.getAttribute("data-sf-enter");
    if (e.key === "Enter" && enter) {
      e.preventDefault();
      e.stopPropagation(); // Enter otwiera albo edytuje wiersz, a nie naciska przycisk domyślny formularza
      goEdit = enter === "edit";
      tell(table, enter + ":" + row);
    } else if (e.key === "F2" && table.querySelector("[data-sf-edit]")) {
      e.preventDefault();
      goEdit = true;
      tell(table, "edit:" + row);
    } else if (e.key === "Insert" && table.querySelector("[data-sf-insert]")) {
      e.preventDefault();
      goEdit = true;
      tell(table, "insert:");
    } else if (e.key === "Delete" && tr.querySelector("[data-sf-delete]")) {
      e.preventDefault();
      goRow = true;
      tell(table, "delete:" + row);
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
