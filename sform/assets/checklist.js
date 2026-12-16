// Lista kontrolna: odpowiedzi i komentarze składa w jedną wartość (data-sf-text), zanim rdzeń ją wyśle.
(function () {
  "use strict";
  function collect(list) {
    var out = {}, done = 0;
    list.querySelectorAll("[data-sf-question]").forEach(function (q) {
      var chosen = q.querySelector("input:checked"), comment = q.querySelector("textarea");
      out[q.getAttribute("data-sf-question")] = [chosen ? chosen.value : "", comment.value];
      comment.required = !!chosen && chosen.getAttribute("data-comment") === "required";
      if (chosen) done++;
    });
    list.setAttribute("data-sf-text", JSON.stringify(out));
    list.querySelector("[data-sf-answered]").textContent = done;
  }
  function clear(question) {
    var chosen = question.querySelector("input:checked");
    if (!chosen || chosen.disabled) return;
    chosen.checked = false;
    chosen.focus();
    chosen.dispatchEvent(new Event("change", { bubbles: true }));
  }
  // Faza przechwytywania: rdzeń zbiera wartości dopiero potem.
  ["input", "change"].forEach(function (type) {
    document.addEventListener(type, function (e) {
      var list = e.target.closest && e.target.closest(".sf-checklist");
      if (list) collect(list);
    }, true);
  });
  document.addEventListener("click", function (e) {
    if (e.target.closest && e.target.closest(".sf-answer-clear")) clear(e.target.closest(".sf-question"));
  });
  document.addEventListener("keydown", function (e) {
    if ((e.key === "Delete" || e.key === "Backspace") && e.target.matches && e.target.matches(".sf-answer input")) {
      e.preventDefault();
      clear(e.target.closest(".sf-question"));
    }
  });
})();
