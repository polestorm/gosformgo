// Record lookup: the page sends the typed text, the program sends back a list; the arrows move over it, Enter chooses.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var timers = {};
  var typed = null; // {id, value}: what the user typed before the response came

  function boxOf(el) { return el && el.closest && el.closest("[data-sf-lookup]"); }
  // In a grid cell the event belongs to the grid and carries the address of the cell.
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
    if (rows[index]) {
      input.setAttribute("aria-activedescendant", rows[index].id);
      rows[index].scrollIntoView({ block: "nearest" });
    }
    else input.removeAttribute("aria-activedescendant");
  }
  function marked(box) {
    var rows = options(box);
    for (var i = 0; i < rows.length; i++) if (rows[i].classList.contains("sf-lookup-at")) return i;
    return -1;
  }

  function browse(box) {
    var input = box.querySelector("input");
    typed = null;
    tell(box, "browse:" + (input.value === input.defaultValue ? "" : input.value));
  }

  // A list opened without typing shows everything, not only the record already in the field.
  function show(box, input) { tell(box, input.value === input.defaultValue ? "open:" : "find:" + input.value); }

  // The user has finished typing. An empty field clears the choice; a text that points to one record chooses it;
  // otherwise what was chosen comes back. The program decides.
  function leave(input) {
    typed = null;
    var open = input.hasAttribute("data-sf-open");
    if (input.value === "" && (input.defaultValue !== "" || open)) tell(boxOf(input), "clear:");
    else if (open || input.value !== input.defaultValue) tell(boxOf(input), "leave:" + input.value);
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
    if (e.key === "Enter" && (e.ctrlKey || e.metaKey) && box.hasAttribute("data-sf-browse")) {
      e.preventDefault();
      browse(box);
      return;
    }
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) { show(box, e.target); return; }
      if (count) mark(box, (marked(box) + (e.key === "ArrowDown" ? 1 : count - 1) + (marked(box) < 0 && e.key === "ArrowUp" ? 1 : 0)) % count);
    } else if (e.key === "Enter" && open) {
      e.preventDefault();
      var at = marked(box);
      if (at < 0 && count === 1) at = 0;
      if (at >= 0) { typed = null; tell(box, "pick:" + options(box)[at].getAttribute("data-sf-pick")); }
    } else if (e.key === "Escape" && open) {
      e.preventDefault();
      typed = null;
      tell(box, "close:");
    }
  }, true); // before the core: Enter and Esc with an open list belong to the list, not to the form buttons

  // mousedown, not click: the field must not lose focus first and close the list.
  document.addEventListener("mousedown", function (e) {
    var arrow = e.target.closest && e.target.closest("[data-sf-lookup-arrow]");
    // browse="dialog": the button "…" opens the browse window with what was typed (ADR 0013 point 9).
    var more = e.target.closest && e.target.closest("[data-sf-lookup-browse]");
    if (more) {
      e.preventDefault();
      browse(boxOf(more));
      return;
    }
    if (arrow) {
      e.preventDefault();
      var input = boxOf(arrow).querySelector("input");
      input.focus();
      typed = null;
      if (input.hasAttribute("data-sf-open")) tell(boxOf(arrow), "close:");
      else show(boxOf(arrow), input);
      return;
    }
    if (e.target.closest && e.target.closest(".sf-lookup-list")) e.preventDefault(); // the scroll bar too
    var row = e.target.closest && e.target.closest("[data-sf-pick]");
    var box = row && boxOf(row);
    if (!box) return;
    e.preventDefault();
    typed = null;
    tell(box, "pick:" + row.getAttribute("data-sf-pick"));
  });

  // A double click in an empty field opens the list; in a field with text it selects the text, as in any other.
  document.addEventListener("dblclick", function (e) {
    var box = boxOf(e.target);
    if (!box || !e.target.matches("input") || e.target.readOnly || e.target.value !== "" || e.target.hasAttribute("data-sf-open")) return;
    show(box, e.target);
  });

  // Leaving the field. When it is known where the cursor goes, the entry goes to the program at once, before the events
  // of the next field; without a target it may be only a replacement of the field, so we must wait a moment.
  document.addEventListener("focusout", function (e) {
    var box = boxOf(e.target);
    if (!box || e.target.readOnly || !e.target.matches("input")) return;
    clearTimeout(timers[keyOf(box)]);
    var input = e.target;
    if (e.relatedTarget) { leave(input); return; }
    setTimeout(function () {
      if (document.activeElement && document.activeElement.id === input.id) return; // a replacement of the field, not leaving it
      var now = document.getElementById(input.id);
      if (now) leave(now);
    }, 150);
  });

  // A grid clips what sticks out of it, so the list in a cell is positioned against the window, not the cell.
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

  // The program response replaces the field: what the user typed in the meantime comes back and goes to the search.
  sform.hooks.applied.push(function () {
    place();
    // A list opened with a chosen record: the program marked it, the page scrolls to it.
    document.querySelectorAll("[data-sf-lookup] input[data-sf-open]").forEach(function (input) {
      var box = boxOf(input), at = marked(box);
      if (at >= 0 && !input.hasAttribute("aria-activedescendant")) mark(box, at);
    });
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
