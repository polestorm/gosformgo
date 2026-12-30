// The stylesheet switches the tabs; the script tells the program which one is open, and makes sure that a tab the
// program has just hidden does not stay open.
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
