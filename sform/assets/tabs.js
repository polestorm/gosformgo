// Zakładki przełącza arkusz; skrypt mówi programowi, która jest otwarta, i pilnuje, żeby nie została otwarta
// zakładka, którą program właśnie ukrył.
(function () {
  document.addEventListener("change", function (e) {
    if (!e.target.matches || !e.target.matches(".sf-tab-radio")) return;
    sform.send({ kind: "open", name: e.target.parentElement.getAttribute("data-sf-tabs"), arg: e.target.getAttribute("data-sf-vis") });
  });
  sform.hooks.applied.push(function (form) {
    form.querySelectorAll(".sf-tab-radio:checked[hidden]").forEach(function (radio) {
      var first = radio.parentElement.querySelector(":scope > .sf-tab-radio:not([hidden])");
      if (first) first.checked = true;
    });
  });
})();
