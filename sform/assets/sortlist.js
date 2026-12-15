// Listy do układania i przenoszenia (<sortlist>, <transfer>). Strona pamięta tylko zaznaczenie i rysuje miejsce
// upuszczenia; kolejność i skład list zmienia program po jednym zdarzeniu na przesunięcie.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var states = {}; // identyfikator listy -> zaznaczenie

  function listAt(el) {
    var list = el && el.closest && el.closest("[data-sf-list]");
    return list && sform.form().contains(list) ? list : null;
  }
  function state(list) {
    return states[list.id] || (states[list.id] = { active: null, anchor: null, marked: [], index: 0, scroll: 0, show: false, filter: "" });
  }
  // rows to pozycje widoczne: odfiltrowanych nie da się zaznaczyć ani przenieść.
  function rows(list) { return Array.prototype.filter.call(list.children, function (li) { return !li.hidden; }); }
  function value(li) { return li.getAttribute("data-sf-item"); }
  function values(list) { return rows(list).map(value); }

  // Szukanie nie zważa na wielkość liter ani znaki diakrytyczne; pasuje pozycja, która ma wszystkie wpisane słowa.
  function plain(text) {
    return text.toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/ł/g, "l");
  }
  function sift(list) {
    var field = document.getElementById(list.id + "-filter");
    if (!field) return;
    var text = state(list).filter, words = plain(text).split(/\s+/).filter(Boolean), hits = 0;
    if (field.value !== text) field.value = text;
    Array.prototype.forEach.call(list.children, function (li) {
      var own = plain(li.textContent);
      li.hidden = !words.every(function (w) { return own.indexOf(w) >= 0; });
      if (!li.hidden) hits++;
    });
    var none = document.getElementById(list.id + "-none");
    none.textContent = words.length && !hits ? none.getAttribute("data-text") : "";
  }

  // Najbliższa pozycja od podanego miejsca, w dół, a potem w górę; wyłączona tylko wtedy, gdy innych nie ma.
  function nextFree(list, from) {
    var all = rows(list);
    var free = all.filter(function (li) { return !li.hasAttribute("aria-disabled"); });
    var after = free.filter(function (li) { return all.indexOf(li) >= from; });
    var li = after[0] || free[free.length - 1] || all[0];
    return li ? value(li) : null;
  }

  // Zaznaczenie wraca po podmianie listy według wartości. Gdy wskazana pozycja zniknęła, bierze ją następna.
  function paint(list) {
    sift(list);
    var s = state(list), all = values(list);
    s.marked = s.marked.filter(function (v) { return all.indexOf(v) >= 0; });
    if (s.active !== null && all.indexOf(s.active) < 0) {
      s.active = s.marked.length ? s.marked[0] : nextFree(list, s.index);
      s.anchor = s.active;
      if (!s.marked.length && s.active !== null) s.marked = [s.active];
      s.show = true;
    }
    list.removeAttribute("aria-activedescendant");
    if (list.scrollTop !== s.scroll) list.scrollTop = s.scroll;
    rows(list).forEach(function (li) {
      var v = value(li), here = v === s.active;
      li.setAttribute("aria-selected", s.marked.indexOf(v) >= 0 ? "true" : "false");
      li.classList.toggle("sf-active", here);
      if (!here) return;
      list.setAttribute("aria-activedescendant", li.id);
      if (!s.show) return;
      var box = list.getBoundingClientRect(), own = li.getBoundingClientRect();
      if (own.top < box.top + 4) list.scrollTop -= box.top + 4 - own.top;
      if (own.bottom > box.bottom - 4) list.scrollTop += own.bottom - box.bottom + 4;
      s.scroll = list.scrollTop;
    });
    s.show = false;
  }
  function paintAll() {
    sform.form().querySelectorAll("[data-sf-list]").forEach(function (list) { if (states[list.id]) paint(list); });
  }

  // mode: "one" zaznacza tylko tę pozycję, "toggle" dokłada albo odejmuje, "range" zaznacza od ostatniego miejsca.
  function mark(list, v, mode) {
    var s = state(list), all = values(list);
    if (mode === "toggle") {
      var at = s.marked.indexOf(v);
      if (at >= 0) s.marked.splice(at, 1); else s.marked.push(v);
    } else if (mode === "range" && all.indexOf(s.anchor) >= 0) {
      var from = all.indexOf(s.anchor), to = all.indexOf(v);
      s.marked = all.slice(Math.min(from, to), Math.max(from, to) + 1);
    } else {
      s.marked = [v];
    }
    if (mode !== "range") s.anchor = v;
    s.active = v;
    s.show = true;
    paint(list);
  }

  function movable(list) {
    var s = state(list);
    return rows(list).filter(function (li) { return s.marked.indexOf(value(li)) >= 0 && !li.hasAttribute("aria-disabled"); }).map(value);
  }

  // to: lista, do której pozycje trafiają; tam zostają zaznaczone, więc można je od razu dalej układać.
  function move(list, op, before, to) {
    var items = movable(list);
    if (!items.length || !list.hasAttribute("data-sf-movable")) return;
    var s = state(list);
    s.index = values(list).indexOf(items[0]);
    s.show = true;
    if (!to && (op === "add" || op === "remove")) to = other(list);
    if (to && to !== list) {
      var t = state(to);
      t.marked = items.slice();
      t.active = t.anchor = items[0];
      t.show = true;
    }
    var request = { op: op, items: items };
    if (before !== undefined) request.before = before;
    sform.send({ kind: "element", name: list.getAttribute("data-sf-list"), arg: JSON.stringify(request) });
  }
  function other(list) {
    return Array.prototype.filter.call(sform.form().querySelectorAll("[data-sf-list]"), function (l) {
      return l !== list && l.getAttribute("data-sf-list") === list.getAttribute("data-sf-list");
    })[0];
  }
  // across przenosi zaznaczone do drugiego panelu.
  function across(list) {
    var side = list.getAttribute("data-sf-side");
    if (side) move(list, side === "available" ? "add" : "remove");
  }

  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-for]");
    var list = b && document.getElementById(b.getAttribute("data-sf-for"));
    if (list && sform.form().contains(list)) move(list, b.getAttribute("data-sf-op"));
  });
  document.addEventListener("dblclick", function (e) {
    var list = listAt(e.target);
    if (list && e.target.closest("li")) across(list);
  });
  document.addEventListener("focusin", function (e) {
    var list = listAt(e.target);
    if (list && e.target === list && state(list).active === null && rows(list).length && !drag) {
      state(list).active = state(list).anchor = value(rows(list)[0]);
      paint(list);
    }
  });
  document.addEventListener("scroll", function (e) {
    if (e.target.hasAttribute && e.target.hasAttribute("data-sf-list")) state(e.target).scroll = e.target.scrollTop;
  }, true);

  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape" && drag && drag.on) {
      e.preventDefault(); // Esc przerywa przeciąganie, a nie cały formularz
      stop();
      return;
    }
    var list = listAt(e.target);
    if (!list || e.target !== list) return;
    var all = values(list), s = state(list), at = all.indexOf(s.active);
    var step = { ArrowUp: -1, ArrowDown: 1 }[e.key];
    if (step && e.altKey) {
      if (list.hasAttribute("data-sf-ordered")) {
        if (!s.marked.length && s.active !== null) mark(list, s.active, "one");
        move(list, step < 0 ? "up" : "down");
      }
    } else if (step || e.key === "Home" || e.key === "End") {
      if (!all.length) return;
      var to = e.key === "Home" ? 0 : e.key === "End" ? all.length - 1 : at < 0 ? 0 : Math.max(0, Math.min(all.length - 1, at + step));
      mark(list, all[to], e.shiftKey ? "range" : "one");
    } else if (e.key === " " && s.active !== null) {
      mark(list, s.active, "toggle");
    } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "a") {
      s.marked = all;
      if (s.active === null && all.length) s.active = all[0];
      paint(list);
    } else if (e.key === "Enter" || (e.key === "Delete" && list.getAttribute("data-sf-side") === "chosen")) {
      if (!s.marked.length && s.active !== null) mark(list, s.active, "one");
      across(list);
    } else if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey && e.key !== " ") {
      // Litera przenosi do następnej pozycji, która się od niej zaczyna.
      var li = rows(list), hit = -1;
      for (var i = 1; i <= li.length && hit < 0; i++) {
        var k = (Math.max(at, -1) + i) % li.length;
        if (li[k].textContent.trim().toLowerCase().indexOf(e.key.toLowerCase()) === 0) hit = k;
      }
      if (hit >= 0) mark(list, all[hit], "one");
    } else {
      return;
    }
    e.preventDefault();
  });

  // Pole szukania: wpisanie zaznacza pierwszą pasującą pozycję, Enter ją przenosi, strzałka w dół przechodzi na
  // listę, Esc czyści. Nasłuch w fazie przechwytywania, bo Enter i Esc mają też znaczenie dla formularza.
  function filtered(el) {
    var id = el.getAttribute && el.getAttribute("data-sf-filter");
    return id && sform.form().contains(el) ? document.getElementById(id) : null;
  }
  function search(list, text) {
    var s = state(list);
    s.filter = text;
    sift(list);
    s.active = s.anchor = text.trim() ? nextFree(list, 0) : null;
    s.marked = s.active === null ? [] : [s.active];
    s.scroll = 0;
    s.show = true;
    paint(list);
  }
  document.addEventListener("input", function (e) {
    var list = filtered(e.target);
    if (list) search(list, e.target.value);
  });
  document.addEventListener("keydown", function (e) {
    var list = filtered(e.target);
    if (!list || e.isComposing) return;
    if (e.key === "ArrowDown") {
      list.focus();
    } else if (e.key === "Enter" && e.target.value.trim()) {
      across(list);
      e.target.select();
    } else if (e.key === "Escape" && e.target.value) {
      search(list, "");
    } else {
      return;
    }
    e.preventDefault();
  }, true);

  // Przeciąganie. Mysz chwyta całą pozycję, palec i pióro tylko uchwyt, bo reszta listy się przewija.
  var drag = null;
  function clear() {
    document.querySelectorAll(".sf-before,.sf-after,.sf-over,.sf-drag").forEach(function (el) {
      el.classList.remove("sf-before", "sf-after", "sf-over", "sf-drag");
    });
  }
  function stop() {
    if (!drag) return;
    clearInterval(drag.timer);
    if (drag.ghost) drag.ghost.remove();
    clear();
    document.documentElement.classList.remove("sf-dragging");
    drag = null;
  }
  // lift robi kopię chwyconej pozycji, która jedzie obok wskaźnika i nie zasłania miejsca upuszczenia; przy kilku pozycjach podaje, ile ich jest.
  function lift() {
    var from = document.getElementById(drag.list);
    var li = from && rows(from).filter(function (el) { return value(el) === drag.value; })[0];
    if (!li) return;
    var count = movable(from).length;
    var ghost = document.createElement("div");
    ghost.className = "sf-ghost";
    ghost.setAttribute("aria-hidden", "true");
    Array.prototype.forEach.call(li.children, function (el) { ghost.appendChild(el.cloneNode(true)); });
    if (count > 1) {
      var badge = document.createElement("span");
      badge.className = "sf-ghost-count";
      badge.textContent = count;
      ghost.appendChild(badge);
    }
    drag.ghost = document.body.appendChild(ghost);
  }

  // track szuka miejsca upuszczenia pod wskaźnikiem i je pokazuje. Listę źródłową bierze świeżo z dokumentu,
  // bo w trakcie przeciągania program mógł ją podmienić.
  function track() {
    clear();
    drag.to = null;
    var from = document.getElementById(drag.list);
    var el = document.elementFromPoint(drag.x, drag.y), to = listAt(el);
    if (!from) return;
    var items = movable(from);
    rows(from).forEach(function (li) { if (items.indexOf(value(li)) >= 0) li.classList.add("sf-drag"); });
    if (!to || to.getAttribute("data-sf-list") !== from.getAttribute("data-sf-list")) return;
    var box = to.getBoundingClientRect();
    if (drag.y < box.top + 24) to.scrollTop -= 8;
    if (drag.y > box.bottom - 24) to.scrollTop += 8;
    if (!to.hasAttribute("data-sf-ordered")) {
      if (to === from) return;
      to.classList.add("sf-over");
      drag.to = { list: to, op: to.getAttribute("data-sf-side") === "available" ? "remove" : "add" };
      return;
    }
    var li = el.closest("li"), next = null;
    if (li) {
      var own = li.getBoundingClientRect();
      next = drag.y < own.top + own.height / 2 ? li : li.nextElementSibling;
    }
    if (next) next.classList.add("sf-before");
    else if (to.lastElementChild) to.lastElementChild.classList.add("sf-after");
    else to.classList.add("sf-over");
    drag.to = { list: to, op: "place", before: next ? value(next) : undefined };
  }

  document.addEventListener("pointerdown", function (e) {
    var list = listAt(e.target), li = list && e.target.closest("li");
    if (!li || e.button !== 0 || list.getAttribute("aria-disabled") === "true") return;
    var v = value(li), mode = e.shiftKey ? "range" : e.ctrlKey || e.metaKey ? "toggle" : "one";
    var keep = mode === "one" && state(list).marked.indexOf(v) >= 0; // zaznaczone razem przeciąga się razem
    if (!keep) mark(list, v, mode);
    stop();
    if (mode === "toggle" || !list.hasAttribute("data-sf-movable") || li.hasAttribute("aria-disabled")) return;
    if (e.pointerType !== "mouse" && !e.target.closest(".sf-grip")) return;
    drag = { list: list.id, value: v, keep: keep, pointer: e.pointerId, x: e.clientX, y: e.clientY, startX: e.clientX, startY: e.clientY, on: false, to: null };
  });
  document.addEventListener("pointermove", function (e) {
    if (!drag || e.pointerId !== drag.pointer) return;
    drag.x = e.clientX;
    drag.y = e.clientY;
    if (!drag.on) {
      if (Math.abs(drag.x - drag.startX) + Math.abs(drag.y - drag.startY) < 5) return;
      drag.on = true;
      document.documentElement.classList.add("sf-dragging");
      lift();
      drag.timer = setInterval(track, 40); // przewija listę także wtedy, gdy wskaźnik stoi przy krawędzi
    }
    if (drag.ghost) drag.ghost.style.transform = "translate(" + (drag.x + 14) + "px," + (drag.y + 8) + "px)";
    track();
  });
  document.addEventListener("pointerup", function (e) {
    if (!drag || e.pointerId !== drag.pointer) return;
    var done = drag, from = document.getElementById(done.list);
    if (done.on) {
      done.x = e.clientX;
      done.y = e.clientY;
      track();
    }
    var to = done.to;
    stop();
    if (!from) return;
    if (!done.on) {
      if (done.keep) mark(from, done.value, "one");
    } else if (to) {
      move(from, to.op, to.before, to.list);
    }
  });
  document.addEventListener("pointercancel", stop);
  window.addEventListener("blur", stop);

  sform.hooks.applied.push(function () { paintAll(); });
})();
