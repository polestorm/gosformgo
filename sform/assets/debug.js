// Debug log (ADR 0051): the height in lines from data-sf-lines (CSP does not allow styles in the tag)
// and scrolling to the last line after each change.
(function () {
  var sform = window.sform;
  if (!sform) return;
  function fit(root) {
    root.querySelectorAll(".sf-debug-log[data-sf-lines]").forEach(function (log) {
      var lines = parseInt(log.getAttribute("data-sf-lines"), 10) || 8;
      log.style.height = "calc(" + lines + " * 1.35em + 0.8rem)";
      log.scrollTop = log.scrollHeight;
    });
  }
  // The browser does the collapsing; the window only remembers whether the log is collapsed (like a collapsible group).
  document.addEventListener("click", function (e) {
    var head = e.target.closest && e.target.closest(".sf-debug > summary");
    if (!head) return;
    var box = head.parentElement; // at the moment of the click it still has the previous state
    sform.send({ kind: "open", name: box.getAttribute("data-sf-node"), arg: String(!box.open) });
    if (!box.open) setTimeout(function () { fit(box); }, 0);
  });
  sform.hooks.applied.push(function (form) { fit(form); return null; });
  fit(document);
})();
