// The browser collapses the group; the script tells the program what the user collapsed or expanded.
(function () {
  document.addEventListener("click", function (e) {
    var summary = e.target.closest && e.target.closest(".sf-collapsible > summary");
    if (!summary) return;
    var group = summary.parentElement; // at the moment of the click it still has the previous state
    sform.send({ kind: "open", name: group.getAttribute("data-sf-vis"), arg: String(!group.open) });
  });
})();
