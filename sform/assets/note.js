// Odnośnik w tekście markdown otwiera się w nowej karcie: formularz, który użytkownik wypełnia, zostaje.
document.addEventListener("click", function (e) {
  var link = e.target.closest && e.target.closest(".sf-markdown a[href]");
  if (!link || link.getAttribute("href").charAt(0) === "#") return;
  link.target = "_blank";
  link.rel = "noopener noreferrer";
}, true);
