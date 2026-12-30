// Tree: a click selects, the marker collapses, keys as in system trees. The program knows what is expanded.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  function treeOf(el) { return el && el.closest && el.closest("[data-sf-tree]"); }
  function tell(tree, verb, tr) { sform.send({ kind: "element", name: tree.getAttribute("data-sf-tree"), arg: verb + ":" + tr.getAttribute("data-sf-item") }); }
  function choose(tree, tr) {
    // Highlight at once, not after the response: while a key is held you can see where you are.
    tree.querySelectorAll("tr[data-sf-item]").forEach(function (other) {
      other.classList.toggle("sf-selected", other === tr);
      other.setAttribute("aria-selected", String(other === tr));
      other.tabIndex = other === tr ? 0 : -1;
    });
    tr.focus();
    tell(tree, "select", tr);
  }
  function level(tr) { return Number(tr.getAttribute("aria-level")); }

  // Collapsing and expanding with motion. The program sends back the tree with or without the branch; a collapsing branch
  // first shrinks to zero, and an expanded one grows from zero after the response, so the rows below do not jump.
  var turned = null; // {tree, item, open}: the node toggled last, waiting for the program response
  var calm = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)");
  function branch(tr) { // rows under the node, up to the first one at its level or higher
    var out = [], lv = level(tr);
    for (var next = tr.nextElementSibling; next && next.matches("tr[data-sf-item]") && level(next) > lv; next = next.nextElementSibling) out.push(next);
    return out;
  }
  function measure(rows) { // the content height the row grows to or shrinks from
    rows.forEach(function (row) {
      row.querySelectorAll(".sf-tree-cell").forEach(function (cell) { cell.style.setProperty("--sf-tree-h", cell.scrollHeight + "px"); });
    });
  }
  function toggle(tree, tr) {
    var opening = tr.getAttribute("aria-expanded") === "false";
    turned = { tree: tree.getAttribute("data-sf-tree"), item: tr.getAttribute("data-sf-item"), open: opening };
    var rows = opening || (calm && calm.matches) ? [] : branch(tr);
    if (!rows.length) { tell(tree, "toggle", tr); return; }
    measure(rows);
    rows.forEach(function (row) { row.classList.add("sf-tree-leave"); });
    var sent = false;
    function go() { if (!sent) { sent = true; tell(tree, "toggle", tr); } }
    rows[0].addEventListener("animationend", go, { once: true });
    setTimeout(go, 250); // in case the animation does not take place
  }
  document.addEventListener("animationend", function (e) { // after the motion the row returns to its normal state
    var tr = e.target.closest && e.target.closest(".sf-tree tr");
    if (tr && !tr.classList.contains("sf-tree-leave")) tr.classList.remove("sf-tree-enter", "sf-twist-open", "sf-twist-shut");
  });
  sform.hooks.applied.push(function (form) {
    if (!turned) return null;
    var t = turned;
    turned = null;
    var tree = form.querySelector('[data-sf-tree="' + t.tree + '"]');
    var tr = tree && tree.querySelector('tr[data-sf-item="' + t.item + '"]');
    if (!tr) return null;
    tr.classList.add(t.open ? "sf-twist-open" : "sf-twist-shut");
    if (t.open) {
      var rows = branch(tr);
      measure(rows);
      rows.forEach(function (row) { row.classList.add("sf-tree-enter"); });
    }
    return null;
  });

  document.addEventListener("click", function (e) {
    var tree = treeOf(e.target);
    var tr = tree && e.target.closest("tr[data-sf-item]");
    if (!tr) return;
    if (e.target.classList.contains("sf-twist") && tr.hasAttribute("aria-expanded")) toggle(tree, tr);
    else if (!tr.classList.contains("sf-selected")) choose(tree, tr);
  });
  function enter(tree, tr) {
    if (tree.hasAttribute("data-sf-opens")) tell(tree, "open", tr);
    else if (tr.hasAttribute("aria-expanded")) toggle(tree, tr);
  }
  document.addEventListener("dblclick", function (e) {
    var tree = treeOf(e.target);
    var tr = tree && e.target.closest("tr[data-sf-item]");
    if (tr && !e.target.classList.contains("sf-twist")) enter(tree, tr);
  });

  document.addEventListener("keydown", function (e) {
    var tr = e.target;
    if (!tr.matches || !tr.matches("tr[data-sf-item]") || e.altKey || e.ctrlKey || e.metaKey) return;
    var tree = treeOf(tr);
    var rows = Array.prototype.slice.call(tree.querySelectorAll("tr[data-sf-item]"));
    var at = rows.indexOf(tr);
    var to = null;
    var open = tr.getAttribute("aria-expanded");
    if (e.key === "ArrowDown") to = rows[at + 1];
    else if (e.key === "ArrowUp") to = rows[at - 1];
    else if (e.key === "Home") to = rows[0];
    else if (e.key === "End") to = rows[rows.length - 1];
    else if (e.key === "ArrowRight") {
      if (open === "false") toggle(tree, tr);
      else if (open === "true") to = rows[at + 1];
    } else if (e.key === "ArrowLeft") {
      if (open === "true") toggle(tree, tr);
      else for (var i = at - 1; i >= 0 && !to; i--) if (level(rows[i]) < level(tr)) to = rows[i];
    } else if (e.key === "Enter") enter(tree, tr);
    else return;
    e.preventDefault(); // the page does not scroll, and Enter does not press the default button
    if (to && to !== tr) choose(tree, to);
  }, true);
})();
