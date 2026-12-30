// Grid: the selected row. The page marks it at once, the program learns of it by an event (e.g. whether the
// button „Usuń”, "Delete", is available may depend on the selected row).
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;

  sform.hooks.values.push(function (out, form) {
    form.querySelectorAll("[data-sf-grid]").forEach(function (el) {
      out[el.getAttribute("data-sf-grid")] = Number(el.getAttribute("data-sf-selected"));
      // The checked rows of a grid with multiselect go with every event.
      if (el.querySelector("[data-sf-checkall]")) {
        out[el.getAttribute("data-sf-grid") + "#checked"] = Array.prototype.map.call(
          el.querySelectorAll("[data-sf-check]:checked"), function (box) { return Number(box.getAttribute("data-sf-check")); });
      }
    });
  });

  // The program selected a different row than the page had (e.g. after „Dodaj pozycję”, "Add item"): the cursor goes to
  // the first editable cell of that row.
  sform.hooks.applied.push(function (form, sent) {
    var moved = null;
    form.querySelectorAll("[data-sf-grid]").forEach(function (grid) {
      var key = grid.getAttribute("data-sf-grid");
      var row = grid.getAttribute("data-sf-selected");
      if (key in sent && String(sent[key]) !== row && row !== "-1") {
        moved = grid.querySelector('tr[data-sf-row="' + row + '"] :is([data-sf-value],[data-sf-cell] input):not([disabled]):not([readonly])') || moved;
      }
    });
    return moved;
  });

  function selectRow(target) {
    var tr = target.closest && target.closest("tr[data-sf-row]");
    var grid = tr && tr.closest("[data-sf-grid]");
    if (!grid || !sform.form().contains(grid)) return;
    var row = tr.getAttribute("data-sf-row");
    if (grid.getAttribute("data-sf-selected") === row) return;
    grid.querySelectorAll("tr.sf-selected").forEach(function (el) { el.classList.remove("sf-selected"); });
    tr.classList.add("sf-selected");
    grid.setAttribute("data-sf-selected", row);
    sform.send({ kind: "select", name: grid.getAttribute("data-sf-grid") });
  }
  // Browse grid: order, pages, actions on a row, opening a row and moving with the arrows.
  function gridOf(el) {
    var grid = el && el.closest && el.closest(".sf-browse[data-sf-grid]");
    return grid && sform.form().contains(grid) ? grid : null;
  }
  function tell(grid, arg, button) {
    sform.send({ kind: "element", name: grid.getAttribute("data-sf-grid"), arg: arg }, button);
  }
  // Selecting several rows: the program learns at once (e.g. buttons depend on the selection).
  document.addEventListener("change", function (e) {
    var box = e.target.matches && e.target.matches("[data-sf-check],[data-sf-checkall]") && e.target;
    var grid = box && gridOf(box);
    if (!grid) return;
    if (box.hasAttribute("data-sf-checkall")) {
      grid.querySelectorAll("[data-sf-check]").forEach(function (b) { b.checked = box.checked; });
    }
    sform.send({ kind: "select", name: grid.getAttribute("data-sf-grid") });
  });

  var usable = ":is([data-sf-value],[data-sf-cell] input):not([disabled]):not([readonly])";
  // Row editing: on entering editing the cursor goes to the first field of the row, on leaving it returns to the row.
  var goEdit = false, goRow = false, goPast = null, tries = 0;
  sform.hooks.applied.push(function (form) {
    // The response to an earlier event (e.g. selecting a row) may come first, so the intent
    // survives one response in which there was nowhere to go.
    var el = null;
    if (goEdit) el = form.querySelector("tr.sf-editing " + usable);
    else if (goPast) {
      // After the last field of a row, when the fields are always open: the first field of the next row, and in the last
      // row the cursor stays. A row with an error does not let you go on.
      var past = form.querySelector('[data-sf-grid="' + goPast.key + '"] tr[data-sf-row="' + goPast.row + '"]');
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
    var grid = tr && gridOf(tr);
    if (!grid || e.target === tr || e.defaultPrevented) return; // the cell editor has already handled the key
    if (e.key === "Enter" && grid.hasAttribute("data-sf-next") && e.target.matches("input:not([data-sf-check]),select")) {
      // nextonenter: Enter goes to the next field of the row, and in the last one it commits the row.
      e.preventDefault();
      e.stopPropagation();
      var cells = Array.prototype.slice.call(tr.querySelectorAll(usable));
      var next = cells[cells.indexOf(e.target) + 1];
      if (!next) {
        if (tr.matches(".sf-editing")) goRow = true;
        else goPast = { key: grid.getAttribute("data-sf-grid"), row: tr.getAttribute("data-sf-row") };
        tell(grid, "post:");
        return;
      }
      next.focus();
      if (next.select) next.select();
      return;
    }
    if (!tr.matches(".sf-editing,.sf-pending")) return;
    if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); goRow = true; tell(grid, "cancel:" + tr.getAttribute("data-sf-row")); }
    else if (e.key === "Enter" && tr.matches(".sf-editing") && !e.target.matches("textarea,button")) { e.preventDefault(); e.stopPropagation(); goRow = true; tell(grid, "post:"); }
  }, true);

  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-sort],[data-sf-page],[data-sf-action],[data-sf-nofilter],[data-sf-shift],[data-sf-insert],[data-sf-edit],[data-sf-post],[data-sf-undo],[data-sf-delete]");
    var grid = gridOf(b);
    if (!grid || b.disabled) return;
    var tr = b.closest("tr[data-sf-row]");
    var at = tr ? tr.getAttribute("data-sf-row") : "";
    if (b.hasAttribute("data-sf-insert")) { goEdit = true; tell(grid, "insert:"); }
    else if (b.hasAttribute("data-sf-edit")) { goEdit = true; tell(grid, "edit:" + at); }
    else if (b.hasAttribute("data-sf-post")) { goRow = true; tell(grid, "post:"); }
    else if (b.hasAttribute("data-sf-undo")) { goRow = true; tell(grid, "cancel:" + at); }
    else if (b.hasAttribute("data-sf-delete")) { goRow = true; tell(grid, "delete:" + at); }
    else if (b.hasAttribute("data-sf-nofilter")) tell(grid, "nofilter:");
    else if (b.hasAttribute("data-sf-shift")) tell(grid, "shift:" + b.getAttribute("data-sf-shift"));
    else if (b.hasAttribute("data-sf-sort")) tell(grid, "sort:" + b.getAttribute("data-sf-sort"));
    else if (b.hasAttribute("data-sf-page")) tell(grid, "page:" + b.getAttribute("data-sf-page"));
    else tell(grid, "action:" + b.getAttribute("data-sf-action") + ":" + b.closest("tr").getAttribute("data-sf-row"), b);
  });
  // dragselect: dragging the pressed mouse over rows checks or unchecks them, depending on what the first one
  // was. Going back up reverts the rows the mouse left. A program response may replace the grid in the meantime,
  // so we remember row numbers, not elements.
  var drag = null;
  function boxesOf(key) {
    return Array.prototype.slice.call(sform.form().querySelectorAll('[data-sf-grid="' + key + '"] [data-sf-check]'));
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
    var grid = tr && gridOf(tr);
    if (!grid || !grid.hasAttribute("data-sf-drag") || e.button !== 0 || e.pointerType === "touch") return;
    if (e.target.closest("button,select,textarea,a,input:not([data-sf-check])")) return;
    var row = tr.getAttribute("data-sf-row"), was = {};
    boxesOf(grid.getAttribute("data-sf-grid")).forEach(function (b) { was[b.getAttribute("data-sf-check")] = b.checked; });
    drag = { key: grid.getAttribute("data-sf-grid"), from: row, to: row, was: was, on: !was[row], moved: false };
  });
  document.addEventListener("pointermove", function (e) {
    if (!drag) return;
    if (!(e.buttons & 1)) { drag = null; return; }
    var at = document.elementFromPoint(e.clientX, e.clientY);
    var tr = at && at.closest("tr[data-sf-row]");
    var grid = tr && gridOf(tr);
    if (!grid || grid.getAttribute("data-sf-grid") !== drag.key) return;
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
      // A click after releasing the mouse on the same box would toggle it once more.
      var stop = function (e) { e.preventDefault(); e.stopPropagation(); };
      document.addEventListener("click", stop, { capture: true, once: true });
      setTimeout(function () { document.removeEventListener("click", stop, true); }, 0);
      sform.send({ kind: "select", name: done.key });
    }
    drag = null;
    document.documentElement.classList.remove("sf-dragging");
  });

  // Column filter: the condition goes to the program after the value is committed (Enter or leaving the field) and after
  // a change of the condition kind. The grid then comes back redrawn, so the cursor must be given back to the filter field.
  var back = null;
  function sendFilter(el, keep) {
    var grid = gridOf(el);
    var box = el.closest(".sf-filter");
    if (!grid || !box) return;
    var value = box.querySelector("[data-sf-filter]");
    var to = box.querySelector("[data-sf-filter-to]");
    var op = box.querySelector("[data-sf-filter-op]");
    var field = value ? value.getAttribute("data-sf-filter") : op.getAttribute("data-sf-filter-op");
    back = keep ? el.id : null;
    tell(grid, "filter:" + JSON.stringify({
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
    if (e.target.sfSent === e.target.value) return; // Enter has already sent this value
    sendFilter(e.target, e.target.matches("select"));
  });
  document.addEventListener("keydown", function (e) {
    if (e.key !== "Enter" || !e.target.matches || !e.target.matches("input[data-sf-filter],input[data-sf-filter-to]")) return;
    e.preventDefault();
    e.stopPropagation(); // Enter commits the filter and does not press the form's default button
    e.target.sfSent = e.target.value;
    sendFilter(e.target, true);
  }, true);

  // Column layout: width (dragging the header edge), visibility and order (the list „Kolumny”, "Columns",
  // or dragging a header onto another). The script sets the width, because the page has no styles in attributes.
  function applyWidths(root) {
    root.querySelectorAll(".sf-browse th[data-sf-width]").forEach(function (th) {
      var w = th.getAttribute("data-sf-width") + "px";
      th.style.width = th.style.minWidth = th.style.maxWidth = w;
      var at = th.cellIndex;
      // Every cell of the column, also in the filter row: otherwise the widest of them widens the column.
      Array.prototype.forEach.call(th.closest("table").rows, function (tr) {
        var td = tr.cells[at];
        if (td && td !== th && td.colSpan === 1) { td.style.maxWidth = w; td.classList.add("sf-clip"); }
      });
    });
  }
  applyWidths(document);
  var openMenus = {};
  document.addEventListener("toggle", function (e) {
    var grid = e.target.matches && e.target.matches("details[data-sf-columns]") && gridOf(e.target);
    if (grid) openMenus[grid.getAttribute("data-sf-grid")] = e.target.open;
  }, true);
  sform.hooks.applied.push(function (form) {
    applyWidths(form);
    form.querySelectorAll("details[data-sf-columns]").forEach(function (d) {
      var grid = gridOf(d);
      if (grid && openMenus[grid.getAttribute("data-sf-grid")]) d.open = true;
    });
    return null;
  });
  document.addEventListener("change", function (e) {
    var box = e.target.matches && e.target.matches("[data-sf-colshow]") && e.target;
    var grid = box && gridOf(box);
    if (grid) tell(grid, (box.checked ? "show:" : "hide:") + box.getAttribute("data-sf-colshow"));
  });
  var sizing = null;
  document.addEventListener("pointerdown", function (e) {
    var grip = e.target.closest && e.target.closest("[data-sf-resize]");
    var grid = grip && gridOf(grip);
    if (!grid) return;
    e.preventDefault();
    var th = grip.closest("th");
    sizing = { grid: grid, th: th, field: grip.getAttribute("data-sf-resize"), x: e.clientX, w: th.getBoundingClientRect().width };
  });
  document.addEventListener("pointermove", function (e) {
    if (!sizing) return;
    var w = Math.max(40, Math.round(sizing.w + e.clientX - sizing.x));
    sizing.th.setAttribute("data-sf-width", w);
    applyWidths(sizing.grid);
  });
  document.addEventListener("pointerup", function () {
    if (!sizing) return;
    var s = sizing;
    sizing = null;
    tell(s.grid, "width:" + s.field + ":" + s.th.getAttribute("data-sf-width"));
  });
  var moving = null;
  document.addEventListener("dragstart", function (e) {
    var th = e.target.closest && e.target.closest("th[data-sf-move]");
    if (!th || sizing || !gridOf(th)) { if (sizing) e.preventDefault(); return; }
    moving = { grid: gridOf(th), field: th.getAttribute("data-sf-move") };
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", moving.field);
  });
  function dropTarget(e) {
    var th = moving && e.target.closest && e.target.closest("th[data-sf-move]");
    return th && gridOf(th) === moving.grid && th.getAttribute("data-sf-move") !== moving.field ? th : null;
  }
  document.addEventListener("dragover", function (e) { if (dropTarget(e)) e.preventDefault(); });
  document.addEventListener("drop", function (e) {
    var th = dropTarget(e);
    if (!th) return;
    e.preventDefault();
    tell(moving.grid, "move:" + moving.field + ":" + th.getAttribute("data-sf-move"));
    moving = null;
  });
  document.addEventListener("dragend", function () { moving = null; });

  document.addEventListener("dblclick", function (e) {
    var tr = e.target.closest && e.target.closest("tr[data-sf-row]");
    var grid = gridOf(tr);
    var enter = grid && grid.getAttribute("data-sf-enter");
    if (!enter || e.target.closest("button,input,select,textarea")) return;
    goEdit = enter === "edit";
    tell(grid, enter + ":" + tr.getAttribute("data-sf-row"));
  });
  document.addEventListener("keydown", function (e) {
    var tr = e.target;
    if (!tr.matches || !tr.matches("tr[data-sf-row]")) return;
    var grid = gridOf(tr);
    if (!grid) return;
    var row = tr.getAttribute("data-sf-row");
    var enter = grid.getAttribute("data-sf-enter");
    if (e.key === "Enter" && enter) {
      e.preventDefault();
      e.stopPropagation(); // Enter opens or edits the row and does not press the form's default button
      goEdit = enter === "edit";
      tell(grid, enter + ":" + row);
    } else if (e.key === "F2" && grid.querySelector("[data-sf-edit]")) {
      e.preventDefault();
      goEdit = true;
      tell(grid, "edit:" + row);
    } else if (e.key === "Insert" && grid.querySelector("[data-sf-insert]")) {
      e.preventDefault();
      goEdit = true;
      tell(grid, "insert:");
    } else if (e.key === "Delete" && tr.querySelector("[data-sf-delete]")) {
      e.preventDefault();
      goRow = true;
      tell(grid, "delete:" + row);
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
