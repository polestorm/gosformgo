// Wybór zapisu: strona wysyła wpisany tekst, program odsyła listę; strzałki chodzą po niej, Enter wybiera.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var timers = {};
  var typed = null; // {id, value}: co użytkownik wpisał, zanim przyszła odpowiedź

  function boxOf(el) { return el && el.closest && el.closest("[data-sf-lookup]"); }
  // W komórce tabeli zdarzenie należy do tabeli i niesie adres komórki.
  function tell(box, arg) {
    var cell = box.getAttribute("data-sf-cell");
    if (cell) arg = "look-" + arg.replace(":", ":" + cell + ":");
    sform.send({ kind: "element", name: box.getAttribute("data-sf-lookup"), arg: arg });
  }
  function keyOf(box) { return box.getAttribute("data-sf-lookup") + "#" + (box.getAttribute("data-sf-cell") || ""); }
  function options(box) { return box.querySelectorAll("[data-sf-pick]"); }
  function mark(box, index) {
    var rows = options(box);
    rows.forEach(function (row, i) { row.classList.toggle("sf-lookup-at", i === index); });
    var input = box.querySelector("input");
    if (rows[index]) input.setAttribute("aria-activedescendant", rows[index].id);
    else input.removeAttribute("aria-activedescendant");
  }
  function marked(box) {
    var rows = options(box);
    for (var i = 0; i < rows.length; i++) if (rows[i].classList.contains("sf-lookup-at")) return i;
    return -1;
  }

  document.addEventListener("input", function (e) {
    var box = boxOf(e.target);
    if (!box || e.target.readOnly) return;
    var key = keyOf(box);
    typed = { id: e.target.id, value: e.target.value };
    clearTimeout(timers[key]);
    timers[key] = setTimeout(function () { tell(box, "find:" + e.target.value); }, 200);
  });

  document.addEventListener("keydown", function (e) {
    var box = boxOf(e.target);
    if (!box || e.target.readOnly) return;
    var open = e.target.hasAttribute("data-sf-open");
    var count = options(box).length;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) { tell(box, "find:" + e.target.value); return; }
      if (count) mark(box, (marked(box) + (e.key === "ArrowDown" ? 1 : count - 1) + (marked(box) < 0 && e.key === "ArrowUp" ? 1 : 0)) % count);
    } else if (e.key === "Enter" && open) {
      e.preventDefault();
      var at = marked(box);
      if (at < 0 && count === 1) at = 0;
      if (at >= 0) { typed = null; tell(box, "pick:" + at); }
    } else if (e.key === "Escape" && open) {
      e.preventDefault();
      typed = null;
      tell(box, "close:");
    }
  }, true); // przed rdzeniem: Enter i Esc przy otwartej liście należą do listy, nie do przycisków formularza

  // mousedown, nie click: pole nie może wcześniej stracić fokusu i zamknąć listy.
  document.addEventListener("mousedown", function (e) {
    var row = e.target.closest && e.target.closest("[data-sf-pick]");
    var box = row && boxOf(row);
    if (!box) return;
    e.preventDefault();
    typed = null;
    tell(box, "pick:" + row.getAttribute("data-sf-pick"));
  });

  // Wyjście z pola: puste pole znaczy „nic nie wybrano”, inaczej wraca wybrany zapis.
  document.addEventListener("focusout", function (e) {
    var box = boxOf(e.target);
    if (!box || e.target.readOnly || !e.target.matches("input")) return;
    var key = keyOf(box);
    clearTimeout(timers[key]);
    var input = e.target;
    setTimeout(function () {
      if (document.activeElement && document.activeElement.id === input.id) return; // podmiana pola, nie wyjście
      var now = document.getElementById(input.id);
      if (!now) return;
      typed = null;
      if (now.value === "" && (now.defaultValue !== "" || now.hasAttribute("data-sf-open"))) tell(boxOf(now), "clear:");
      else if (now.hasAttribute("data-sf-open")) tell(boxOf(now), "close:");
    }, 150);
  });

  // Tabela przycina to, co z niej wystaje, więc lista w komórce stoi względem okna, nie komórki.
  function place() {
    document.querySelectorAll("[data-sf-cell] .sf-lookup-list").forEach(function (list) {
      var at = list.parentNode.querySelector("input").getBoundingClientRect();
      list.style.position = "fixed";
      list.style.minWidth = at.width + "px";
      list.style.left = Math.max(0, Math.min(at.left, window.innerWidth - list.offsetWidth - 4)) + "px";
      var below = at.bottom + list.offsetHeight <= window.innerHeight || at.top < list.offsetHeight;
      list.style.top = (below ? at.bottom : at.top - list.offsetHeight - 4) + "px";
    });
  }
  window.addEventListener("scroll", place, true);
  window.addEventListener("resize", place);

  // Odpowiedź programu podmienia pole: to, co użytkownik dopisał w międzyczasie, wraca i idzie do szukania.
  sform.hooks.applied.push(function () {
    place();
    if (!typed) return null;
    var input = document.getElementById(typed.id);
    if (!input || !input.hasAttribute("data-sf-open")) { typed = null; return null; }
    if (input.value !== typed.value) {
      input.value = typed.value;
      var box = boxOf(input);
      clearTimeout(timers[keyOf(box)]);
      timers[keyOf(box)] = setTimeout(function () { tell(box, "find:" + input.value); }, 200);
    }
    if (document.activeElement !== input) input.focus();
    input.setSelectionRange(input.value.length, input.value.length);
    return null;
  });
})();
