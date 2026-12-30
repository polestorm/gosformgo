// Viewer: a name on the file list shows the file beside it instead of opening a new tab; an image can be rotated and zoomed.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  function place(pane) {
    var box = pane.firstElementChild, img = box.firstElementChild, w = img.naturalWidth, h = img.naturalHeight;
    if (!w || !h || !pane.clientWidth) return;
    var turn = +(pane.getAttribute("data-turn") || 0), across = turn % 2 === 1;
    var bw = across ? h : w, bh = across ? w : h;
    var k = pane.hasAttribute("data-full") ? 1 : Math.min(1, pane.clientWidth / bw, pane.clientHeight / bh);
    box.style.width = Math.floor(bw * k) + "px";
    box.style.height = Math.floor(bh * k) + "px";
    img.style.width = w * k + "px";
    img.style.height = h * k + "px";
    // Rotation around the top left corner, then a shift back into the box.
    var move = [[0, 0], [h * k, 0], [w * k, h * k], [0, w * k]][turn];
    img.style.transform = "translate(" + move[0] + "px," + move[1] + "px) rotate(" + turn * 90 + "deg)";
    box.setAttribute("data-ready", "");
  }
  // load does not bubble up the tree, so we listen in the capture phase.
  document.addEventListener("load", function (e) {
    var pane = e.target.closest && e.target.closest(".sf-viewer-image");
    if (pane) { place(pane); sizes.observe(pane); }
  }, true);
  var sizes = new ResizeObserver(function (entries) { entries.forEach(function (e) { place(e.target); }); });
  document.querySelectorAll(".sf-viewer-image").forEach(function (pane) { place(pane); sizes.observe(pane); });
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-image]");
    if (b) {
      var pane = b.closest(".sf-viewer").querySelector(".sf-viewer-image");
      if (b.getAttribute("data-sf-image") === "turn") pane.setAttribute("data-turn", (+(pane.getAttribute("data-turn") || 0) + 1) % 4);
      else b.setAttribute("aria-pressed", String(pane.toggleAttribute("data-full")));
      place(pane);
      return;
    }
    var link = e.target.closest && e.target.closest(".sf-files li a");
    if (!link || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey || !sform.form().contains(link)) return;
    var at = new URL(link.href).searchParams;
    // A viewer in a closed tab would show nothing; then the file opens as usual.
    var viewers = Array.prototype.filter.call(sform.form().querySelectorAll("[data-sf-viewer-from]"), function (v) {
      return v.getAttribute("data-sf-viewer-from") === at.get("name") && v.getClientRects().length;
    });
    if (!viewers.length) return;
    e.preventDefault();
    viewers.forEach(function (v) { sform.send({ kind: "element", name: v.getAttribute("data-sf-viewer"), arg: at.get("i") + ":" + link.textContent }); });
  });
})();
