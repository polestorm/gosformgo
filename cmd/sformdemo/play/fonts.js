// Zestawienie czcionek: styl i czcionka są wspólne ze stroną kontrolek, bo leżą w tej samej pamięci przeglądarki.
(function () {
  "use strict";
  var theme = document.getElementById("theme");
  function store(key, value) { try { localStorage.setItem(key, value); } catch (e) { /* bez pamięci też działa */ } }
  function paint() { document.documentElement.setAttribute("data-sf-theme", theme.value); }
  try {
    var saved = localStorage.getItem("sform-play-theme");
    if (saved !== null) theme.value = saved;
  } catch (e) { /* jak wyżej */ }
  theme.addEventListener("change", function () { store("sform-play-theme", theme.value); paint(); });
  document.querySelector("main").addEventListener("click", function (e) {
    if (e.target.tagName !== "BUTTON") return;
    store("sform-play-font", e.target.value);
    location.href = "../";
  });
  paint();
})();
