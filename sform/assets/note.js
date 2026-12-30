// A link in markdown text opens in a new tab: the form the user is filling in stays.
document.addEventListener("click", function (e) {
  var link = e.target.closest && e.target.closest(".sf-markdown a[href]");
  if (!link || link.getAttribute("href").charAt(0) === "#") return;
  link.target = "_blank";
  link.rel = "noopener noreferrer";
}, true);
