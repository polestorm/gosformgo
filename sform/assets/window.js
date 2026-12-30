// A window in a program with many forms: the warning before expiry and the button „od nowa” ("start over").
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var root = document.documentElement;
  var notice = document.querySelector(".sf-notice");
  var inert = function () { var f = document.querySelector(".sf-form"); return !f || f.inert; };

  // Presence (App.LastPageClosed, ADR 0053): the program wants to know that the last page of the application was closed. One
  // browser page at a time holds the connection (a Web Locks lock), so that many windows do not take all HTTP/1.1
  // connections to the program; when that page goes away, the next one takes over the lock and the connection. Without
  // Web Locks (a page outside a secure context) every page connects.
  var presence = root.getAttribute("data-sf-presence");
  if (presence) {
    var watch = function () { return new Promise(function () { new EventSource(presence); }); };
    if (navigator.locks) navigator.locks.request("sform-presence " + new URL(presence, location.href).href, watch);
    else watch();
  }

  // An instance without events expires; the page warns in advance and lets the user extend it.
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

  // „Od nowa” ("Start over"): the program creates the instance again; when something was typed, the page asks first.
  // The pin and the default settings: the program decides, and the page redraws itself after them.
  document.addEventListener("click", function (e) {
    // Spell checking: the page switches at once, and the program only remembers the choice.
    var s = e.target.closest && e.target.closest(".sf-window-tools [data-sf-spelling]");
    var form = document.querySelector(".sf-form");
    if (s && form) {
      var on = s.getAttribute("aria-pressed") !== "true";
      s.setAttribute("aria-pressed", String(on));
      form.setAttribute("spellcheck", String(on));
      // Chrome does not remove the underlines after a change on an ancestor, only after a change of the attribute of the field
      // itself; a field without its own setting gets it for a moment and then inherits again. When on, it underlines what someone changes.
      form.querySelectorAll("textarea:not([spellcheck]), input:not([spellcheck]), [contenteditable]:not([spellcheck])").forEach(function (el) {
        el.setAttribute("spellcheck", String(on));
        el.removeAttribute("spellcheck");
      });
      // A field without its own choice follows the form; so does its button.
      form.querySelectorAll("[data-sf-markdown] [data-sf-spelling]:not([data-sf-own])").forEach(function (b) { b.setAttribute("aria-pressed", String(on)); });
      sform.send({ kind: "spelling", name: "", arg: String(on) });
      return;
    }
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
