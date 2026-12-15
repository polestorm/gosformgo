// Drzewo: klik wskazuje, znacznik zwija, klawisze jak w drzewach systemowych. Co jest rozwinięte, wie program.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  function treeOf(el) { return el && el.closest && el.closest("[data-sf-tree]"); }
  function tell(tree, verb, tr) { sform.send({ kind: "element", name: tree.getAttribute("data-sf-tree"), arg: verb + ":" + tr.getAttribute("data-sf-item") }); }
  function choose(tree, tr) {
    // Wyróżnienie od razu, nie po odpowiedzi: przy trzymanym klawiszu widać, gdzie się jest.
    tree.querySelectorAll("tr[data-sf-item]").forEach(function (other) {
      other.classList.toggle("sf-selected", other === tr);
      other.setAttribute("aria-selected", String(other === tr));
      other.tabIndex = other === tr ? 0 : -1;
    });
    tr.focus();
    tell(tree, "select", tr);
  }
  function level(tr) { return Number(tr.getAttribute("aria-level")); }

  document.addEventListener("click", function (e) {
    var tree = treeOf(e.target);
    var tr = tree && e.target.closest("tr[data-sf-item]");
    if (!tr) return;
    if (e.target.classList.contains("sf-twist") && tr.hasAttribute("aria-expanded")) tell(tree, "toggle", tr);
    else if (!tr.classList.contains("sf-selected")) choose(tree, tr);
  });
  function enter(tree, tr) {
    if (tree.hasAttribute("data-sf-opens")) tell(tree, "open", tr);
    else if (tr.hasAttribute("aria-expanded")) tell(tree, "toggle", tr);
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
      if (open === "false") tell(tree, "toggle", tr);
      else if (open === "true") to = rows[at + 1];
    } else if (e.key === "ArrowLeft") {
      if (open === "true") tell(tree, "toggle", tr);
      else for (var i = at - 1; i >= 0 && !to; i--) if (level(rows[i]) < level(tr)) to = rows[i];
    } else if (e.key === "Enter") enter(tree, tr);
    else return;
    e.preventDefault(); // strona się nie przewija, a Enter nie naciska przycisku domyślnego
    if (to && to !== tr) choose(tree, to);
  }, true);
})();
