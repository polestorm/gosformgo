// Okno w programie z wieloma formularzami: ostrzeżenie przed wygaśnięciem i przycisk „od nowa”.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var root = document.documentElement;
  var notice = document.querySelector(".sf-notice");
  var inert = function () { var f = document.querySelector(".sf-form"); return !f || f.inert; };

  // Egzemplarz bez zdarzeń wygasa; strona ostrzega wcześniej i pozwala go przedłużyć.
  var idle = Number(root.getAttribute("data-sf-idle"));
  if (idle > 0 && notice) {
    var warnAfter = Math.max(idle - 300, idle * 0.8) * 1000;
    var timer = null;
    var arm = function () {
      clearTimeout(timer);
      timer = setTimeout(function () {
        if (inert()) return;
        sform.notice(notice.getAttribute("data-expires"), notice.getAttribute("data-extend"), function () {
          sform.post("touch").then(function () { notice.hidden = true; arm(); });
        });
      }, warnAfter);
    };
    arm();
    sform.hooks.done.push(function () { if (!inert()) { notice.hidden = true; arm(); } });
  }

  // „Od nowa”: program tworzy egzemplarz ponownie; gdy coś wpisano, strona najpierw pyta.
  // Pinezka i ustawienia domyślne: decyduje program, a strona rysuje się po nich od nowa.
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-pin],[data-sf-defaults]");
    if (b) sform.send({ kind: "view", name: b.hasAttribute("data-sf-pin") ? "pin" : "defaults" }, b);
  });

  var tools = document.querySelector(".sf-window-tools");
  if (!tools || !tools.querySelector("[data-sf-startover]")) return;
  var typed = false;
  document.addEventListener("input", function () { typed = true; });
  var button = tools.querySelector("[data-sf-startover]");
  function startOver(confirmed) {
    sform.post("startover" + (confirmed ? "?confirm=1" : "")).then(function (r) {
      if (r.status === 409) ask();
      else if (r.ok) location.reload();
    });
  }
  function ask() {
    button.hidden = true;
    var box = document.createElement("span");
    box.className = "sf-window-confirm";
    box.textContent = tools.getAttribute("data-confirm") + " ";
    [["data-yes", true], ["data-no", false]].forEach(function (pair) {
      var b = document.createElement("button");
      b.type = "button";
      b.className = "sf-button";
      b.setAttribute(pair[1] ? "data-sf-yes" : "data-sf-no", "");
      b.textContent = tools.getAttribute(pair[0]);
      b.addEventListener("click", function () {
        box.remove();
        button.hidden = false;
        if (pair[1]) startOver(true);
      });
      box.appendChild(b);
      box.appendChild(document.createTextNode(" "));
    });
    tools.appendChild(box);
  }
  button.addEventListener("click", function () { if (typed) ask(); else startOver(false); });
})();
