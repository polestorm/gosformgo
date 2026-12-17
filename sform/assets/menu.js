// Menu okna (ADR 0037): listy otwiera strona, polecenie wykonuje program przez zwykłe zdarzenie click
// pozycji (data-sf-button, jak przycisk). Skróty: Ctrl z pliku to na Macu Cmd.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var mac = /Mac|iPhone|iPad/.test(navigator.platform || "");

  function heads(level) { return Array.prototype.slice.call(level.querySelectorAll(":scope > .sf-menu-group > .sf-menu-head, :scope > .sf-menu-item")); }
  // Dostępność pozycji: ona sama i jej podmenu nie są ukryte ani wyłączone. Zamknięta lista się nie liczy,
  // bo skrót działa przy zamkniętym menu.
  function usable(el) {
    if (el.disabled || el.hidden) return false;
    for (var g = el.closest(".sf-menu-group"); g; g = g.parentNode.closest(".sf-menu-group")) {
      if (g.hidden || (g.firstElementChild !== el && g.firstElementChild.disabled)) return false;
    }
    return true;
  }
  function listOf(head) { return head.nextElementSibling; }
  function close(group) { // zamyka listę grupy i wszystkie listy pod nią
    group.querySelectorAll(".sf-menu-head[aria-expanded='true']").forEach(function (h) { h.setAttribute("aria-expanded", "false"); listOf(h).hidden = true; });
  }
  // Menu aktywne (jak w Windows): od kliknięcia na pasku do kliknięcia obok, Esc albo wykonania polecenia z listy.
  // Dopóki jest aktywne, najechanie na pozycję paska z podmenu otwiera jej listę, nawet gdy żadna nie jest otwarta.
  function closeAll() {
    document.querySelectorAll(".sf-menu").forEach(function (menu) { close(menu); menu.removeAttribute("data-sf-active"); });
  }
  function open(head, focusFirst) {
    var level = head.closest(".sf-menu-bar, .sf-menu-list");
    level.querySelectorAll(":scope > .sf-menu-group").forEach(function (g) { if (g !== head.parentNode) close(g); });
    head.setAttribute("aria-expanded", "true");
    listOf(head).hidden = false;
    if (focusFirst) {
      var first = heads(listOf(head)).filter(usable)[0];
      if (first) first.focus();
    }
  }
  function isOpen(menu) { return !!menu.querySelector(".sf-menu-bar > .sf-menu-group > .sf-menu-head[aria-expanded='true']"); }

  // Na Macu skrót pokazuje się po macowemu.
  function shown(keys) { return mac ? keys.replace("Ctrl+Shift+", "⇧⌘").replace("Ctrl+", "⌘").replace("Shift+", "⇧") : keys; }

  document.addEventListener("click", function (e) {
    var head = e.target.closest && e.target.closest(".sf-menu-head");
    var bar = e.target.closest && e.target.closest(".sf-menu-bar");
    if (head && usable(head)) {
      var onBar = head.parentNode.parentNode === bar;
      if (head.getAttribute("aria-expanded") !== "true") {
        open(head, false);
        if (onBar) head.closest(".sf-menu").setAttribute("data-sf-active", "");
      } else if (onBar) closeAll(); else close(head.parentNode);
      return;
    }
    var item = e.target.closest && e.target.closest(".sf-menu-item");
    if (!(e.target.closest && e.target.closest(".sf-menu-list"))) {
      closeAll();
      // Polecenie na samym pasku wykonuje się (click przycisku idzie dalej), a menu zostaje aktywne.
      if (item && item.parentNode === bar) bar.parentNode.setAttribute("data-sf-active", "");
    } else if (item) closeAll(); // polecenie z listy idzie dalej jako click przycisku i kończy pracę z menu
  }, true);
  // Przy otwartym menu najechanie przełącza listy, jak w oknach systemu: na pozycję z podmenu otwiera jej listę,
  // na zwykłą pozycję zamyka listy otwarte obok niej (na pasku: wszystkie).
  document.addEventListener("mouseover", function (e) {
    var entry = e.target.closest && e.target.closest(".sf-menu-head, .sf-menu-item");
    if (!entry || entry.getAttribute("aria-expanded") === "true") return;
    var menu = entry.closest(".sf-menu");
    var level = entry.closest(".sf-menu-bar, .sf-menu-list");
    if (level.classList.contains("sf-menu-bar") && !menu.hasAttribute("data-sf-active")) return;
    level.querySelectorAll(":scope > .sf-menu-group").forEach(function (g) { if (g !== entry.parentNode) close(g); });
    if (entry.classList.contains("sf-menu-head") && usable(entry)) open(entry, false);
  });

  function combo(e) {
    if (e.altKey || (mac ? e.ctrlKey : e.metaKey)) return "";
    var key = e.code.indexOf("Key") === 0 ? e.code.slice(3) : /^F\d+$/.test(e.code) || e.code === "Delete" || e.code === "Insert" ? e.code : "";
    if (!key) return "";
    return ((mac ? e.metaKey : e.ctrlKey) ? "Ctrl+" : "") + (e.shiftKey ? "Shift+" : "") + key;
  }

  document.addEventListener("keydown", function (e) {
    var keys = combo(e);
    if (keys) {
      var item = document.querySelector('.sf-menu [data-sf-shortcut="' + keys + '"]');
      if (item) {
        e.preventDefault(); // także gdy pozycja jest wyłączona: skrót należy do okna, nie do przeglądarki
        if (usable(item)) { closeAll(); item.click(); }
        return;
      }
    }
    var at = e.target.closest && e.target.closest(".sf-menu");
    if (!at) {
      if (e.key === "Escape" && document.querySelector(".sf-menu[data-sf-active], .sf-menu-head[aria-expanded='true']")) { closeAll(); e.preventDefault(); }
      return;
    }
    var level = e.target.closest(".sf-menu-bar, .sf-menu-list");
    var items = heads(level).filter(usable);
    var i = items.indexOf(e.target);
    var inBar = level.classList.contains("sf-menu-bar");
    var barHead = (e.target.closest(".sf-menu-bar > .sf-menu-group") || {}).firstElementChild;
    var bar = heads(at.querySelector(".sf-menu-bar")).filter(usable);
    var step = function (list, from, by) { return list[(from + by + list.length) % list.length]; };
    if (e.key === "Escape") {
      var up = level.classList.contains("sf-menu-list") ? level.previousElementSibling : null;
      if (up) { close(up.parentNode); up.focus(); } else closeAll();
    } else if (inBar && (e.key === "ArrowRight" || e.key === "ArrowLeft")) {
      var next = step(items, i, e.key === "ArrowRight" ? 1 : -1);
      next.focus();
      if (isOpen(at) && next.classList.contains("sf-menu-head")) open(next, false); else if (isOpen(at)) closeAll();
    } else if (inBar && e.key === "ArrowDown" && e.target.classList.contains("sf-menu-head")) {
      open(e.target, true);
    } else if (!inBar && (e.key === "ArrowDown" || e.key === "ArrowUp")) {
      step(items, i, e.key === "ArrowDown" ? 1 : -1).focus();
    } else if (!inBar && e.key === "ArrowRight" && e.target.classList.contains("sf-menu-head")) {
      open(e.target, true);
    } else if (!inBar && e.key === "ArrowLeft" && level.parentNode.parentNode.classList.contains("sf-menu-list")) {
      var h = level.previousElementSibling; close(h.parentNode); h.focus();
    } else if (!inBar && (e.key === "ArrowRight" || e.key === "ArrowLeft") && barHead) {
      var to = step(bar, bar.indexOf(barHead), e.key === "ArrowRight" ? 1 : -1);
      closeAll(); to.focus();
      if (to.classList.contains("sf-menu-head")) open(to, true);
    } else return;
    e.preventDefault();
  }, true);

  // Po każdym rysowaniu: skróty po macowemu, a pasek menu to jedno miejsce w kolejności Tab (wchodzi się na
  // pierwszą pozycję, dalej strzałkami).
  function scan() {
    var form = sform.form();
    if (!form) return null;
    form.querySelectorAll(".sf-menu kbd.sf-shortcut").forEach(function (k) {
      var item = k.closest("[data-sf-shortcut]");
      if (item) k.textContent = shown(item.getAttribute("data-sf-shortcut"));
    });
    form.querySelectorAll(".sf-menu-bar").forEach(function (bar) {
      var first = heads(bar).filter(usable)[0];
      if (first) first.tabIndex = 0;
    });
    return null;
  }
  sform.hooks.applied.push(scan);
  scan();
})();
