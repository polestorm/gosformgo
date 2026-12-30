// Matrix: the chosen cell is the value of the whole control (data-sf-text); the arrows move over the grid in both directions.
(function () {
  "use strict";
  function changed(input) { input.dispatchEvent(new Event("change", { bubbles: true })); }
  function clear(matrix) {
    var chosen = matrix.querySelector("input:checked");
    if (!chosen || chosen.disabled) return;
    chosen.checked = false;
    chosen.focus();
    changed(chosen);
  }
  // Capture phase: the core collects the values only afterwards.
  document.addEventListener("change", function (e) {
    var matrix = e.target.closest && e.target.closest(".sf-matrix");
    if (!matrix) return;
    var chosen = matrix.querySelector("input:checked");
    matrix.setAttribute("data-sf-text", chosen ? chosen.value : "");
    matrix.querySelector("output").textContent = chosen ? chosen.getAttribute("aria-label") : matrix.getAttribute("data-none");
  }, true);
  document.addEventListener("click", function (e) {
    if (e.target.closest && e.target.closest(".sf-matrix-clear")) clear(e.target.closest(".sf-matrix"));
  });
  var steps = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] };
  document.addEventListener("keydown", function (e) {
    if (!e.target.matches || !e.target.matches(".sf-matrix-cell input") || e.ctrlKey || e.altKey || e.metaKey) return;
    if (e.key === "Delete" || e.key === "Backspace") {
      e.preventDefault();
      clear(e.target.closest(".sf-matrix"));
      return;
    }
    var step = steps[e.key];
    if (!step) return;
    e.preventDefault();
    var td = e.target.closest("td"), rows = td.closest("tbody").rows;
    var row = rows[td.parentNode.rowIndex - rows[0].rowIndex + step[0]];
    var next = row && row.cells[td.cellIndex + step[1]], input = next && next.querySelector("input");
    if (!input) return;
    input.focus();
    input.checked = true;
    changed(input);
  });
})();
