// Ramka przewijana w bok: pokazuje, po której stronie schowały się kolumny, a strzałka je odsłania.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var places = {}; // przewinięcie ramek: odpowiedź programu podmienia element, a widok ma zostać
  var known = new WeakSet();
  var sizes = new ResizeObserver(function (list) {
    var frames = new Set(list.map(function (entry) { return entry.target.closest(".sf-scroll"); }));
    frames.forEach(function (frame) { if (frame) mark(frame); });
  });

  function names(table, from, to, side) {
    var row = table.tHead && table.tHead.rows[0];
    return Array.prototype.filter.call(row ? row.cells : [], function (th) {
      var box = th.getBoundingClientRect();
      return !th.matches(".sf-actions") && (side < 0 ? box.left < from - 1 : box.right > to + 1);
    }).map(function (th) { return th.textContent.replace(/\s*\*\s*$/, "").trim(); }).filter(Boolean).join(", ");
  }

  function mark(frame) {
    var area = frame.firstElementChild, table = area.querySelector("table");
    if (!table || !area.clientWidth) return; // ramka niewidoczna; odezwie się po pokazaniu
    // Przyklejona kolumna przycisków zasłania prawy brzeg, więc dane kończą się przed nią.
    var last = table.querySelector("th.sf-actions");
    var edge = last && getComputedStyle(last).position === "sticky" ? last.offsetWidth : 0;
    var box = area.getBoundingClientRect(), head = table.rows[0] && table.rows[0].getBoundingClientRect();
    frame.style.setProperty("--sf-edge", edge + "px");
    if (head) {
      var size = 1.7 * parseFloat(getComputedStyle(document.documentElement).fontSize);
      frame.style.setProperty("--sf-head", Math.max(2, head.top - box.top + (Math.min(head.height, 2 * size) - size) / 2) + "px");
    }
    var left = area.scrollLeft, rest = area.scrollWidth - area.clientWidth - left;
    frame.querySelectorAll(":scope > [data-sf-side]").forEach(function (strip) {
      var side = Number(strip.getAttribute("data-sf-side")), button = strip.firstElementChild;
      var hide = (side < 0 ? left : rest) <= 1;
      if (hide && button === document.activeElement) {
        // Strzałka znika po dojściu do końca, więc kursor przechodzi na przeciwną.
        var other = frame.querySelector('[data-sf-side="' + -side + '"]');
        other.hidden = false;
        other.firstElementChild.focus({ preventScroll: true });
      }
      strip.hidden = hide;
      if (hide) return;
      var label = button.getAttribute("data-sf-label"), list = names(table, box.left, box.right - edge, side);
      if (list) label += ": " + list;
      if (button.title !== label) { button.title = label; button.setAttribute("aria-label", label); }
    });
  }

  function scan() {
    document.querySelectorAll("[data-sf-scroll]").forEach(function (frame) {
      if (known.has(frame)) return;
      known.add(frame);
      var area = frame.firstElementChild, table = area.querySelector("table");
      area.scrollLeft = places[frame.getAttribute("data-sf-scroll")] || 0;
      area.addEventListener("scroll", function () {
        places[frame.getAttribute("data-sf-scroll")] = area.scrollLeft;
        mark(frame);
      }, { passive: true });
      sizes.observe(area);
      if (table) sizes.observe(table);
      mark(frame);
    });
  }

  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("[data-sf-more]");
    if (!button) return;
    var frame = button.closest(".sf-scroll"), area = frame.firstElementChild;
    var page = area.clientWidth - (parseFloat(frame.style.getPropertyValue("--sf-edge")) || 0);
    area.scrollBy({ left: Number(button.getAttribute("data-sf-more")) * Math.max(80, page * 0.8),
      behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
  });

  // Przed powrotem kursora do pola, żeby samo pole mogło jeszcze przewinąć ramkę do siebie.
  sform.hooks.applied.push(function () { scan(); return null; });
  // Elementy podmienione poza zwykłą odpowiedzią (postęp długiej procedury).
  new MutationObserver(scan).observe(document.body, { childList: true, subtree: true });
  scan();
})();
