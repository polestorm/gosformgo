// Font comparison: the style and the font are shared with the controls page, because they live in the same browser storage.
(function () {
  "use strict";
  var theme = document.getElementById("theme");
  function store(key, value) { try { localStorage.setItem(key, value); } catch (e) { /* works without storage too */ } }
  function paint() { document.documentElement.setAttribute("data-sf-theme", theme.value); }
  try {
    var saved = localStorage.getItem("sform-play-theme");
    if (saved !== null) theme.value = saved;
  } catch (e) { /* as above */ }
  theme.addEventListener("change", function () { store("sform-play-theme", theme.value); paint(); });
  document.querySelector("main").addEventListener("click", function (e) {
    if (e.target.tagName !== "BUTTON") return;
    store("sform-play-font", e.target.value);
    location.href = "../";
  });
  paint();
})();
