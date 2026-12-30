// Own date and time picker. It reads and writes the value of an ordinary browser field (date, time, datetime-local,
// month), so the program and the rest of the page see no difference. The program gets one change, after the picker closes.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var pop = null; // the open picker: field, chosen moment, month being viewed
  var turning = null; // the held arrow
  var rolled = 0;

  function two(n) { return String(n).padStart(2, "0"); }
  function iso(y, m, d) { return String(y).padStart(4, "0") + "-" + two(m) + "-" + two(d); }
  function shift(day, by) { // an ISO day shifted by by days
    var t = new Date(day + "T00:00:00Z");
    t.setUTCDate(t.getUTCDate() + by);
    return t.toISOString().slice(0, 10);
  }
  function months(day, by) { // the same day of another month, at most its last one
    var y = Number(day.slice(0, 4)), m = Number(day.slice(5, 7)) - 1 + by;
    var last = new Date(Date.UTC(y, m + 1, 0)), d = Math.min(Number(day.slice(8)), last.getUTCDate());
    return iso(last.getUTCFullYear(), last.getUTCMonth() + 1, d);
  }
  function now() {
    var t = new Date();
    return { day: iso(t.getFullYear(), t.getMonth() + 1, t.getDate()), time: two(t.getHours()) + ":" + two(t.getMinutes()) };
  }
  function field() { return pop && document.getElementById(pop.id); }
  function esc(s) { return String(s).replace(/[&<>"]/g, function (c) { return "&#" + c.charCodeAt(0) + ";"; }); }
  function word(key) { return esc(pop.words[key]); }
  function named(day, style) { return esc(new Intl.DateTimeFormat(document.documentElement.lang || "en", Object.assign({ timeZone: "UTC" }, style)).format(new Date(day + "T00:00:00Z"))); }

  // The field's limits are written like its value, so we compare text of the same length.
  function outside(text) {
    var input = field(), low = input.min.slice(0, text.length), high = input.max.slice(0, text.length);
    return !!(low && text < low || high && text > high);
  }
  function written() {
    return { date: pop.day, month: pop.day.slice(0, 7), time: pop.time }[pop.type] || pop.day + "T" + pop.time;
  }
  function write(text) {
    var input = field();
    if (!input || input.value === text) return;
    input.value = text;
    input.dispatchEvent(new Event("input", { bubbles: true }));
  }
  function store() {
    var text = written(), input = field();
    if (input.min && text < input.min) text = input.min;
    if (input.max && text > input.max) text = input.max;
    if (text.indexOf("T") > 0) { pop.day = text.slice(0, 10); pop.time = text.slice(11, 16); }
    pop.set = true;
    write(text);
  }

  function open(id) {
    close(true);
    var input = document.getElementById(id), opener = document.querySelector('[data-sf-picker="' + CSS.escape(id) + '"]');
    if (!input || !opener || input.disabled || input.readOnly) return;
    var t = now(), value = input.value, type = input.type;
    pop = { id: id, type: type, was: value, set: !!value, words: JSON.parse(opener.getAttribute("data-sf-words")),
      step: Math.max(1, Number(input.step) / 60 || 1), day: t.day, time: t.time, el: document.createElement("div") };
    if (type === "time") { if (value) pop.time = value.slice(0, 5); }
    else if (value) {
      pop.day = type === "month" ? value + "-01" : value.slice(0, 10);
      if (value.length > 10) pop.time = value.slice(11, 16);
    } else if (outside(type === "month" ? t.day.slice(0, 7) : t.day)) {
      var near = input.min && t.day < input.min.slice(0, 10) ? input.min : input.max; // the nearest allowed day
      pop.day = (near + "-01").slice(0, 10);
    }
    if (!value) pop.time = pop.time.slice(0, 3) + two(Math.floor(Number(pop.time.slice(3)) / pop.step) * pop.step);
    pop.view = pop.day;
    pop.el.className = "sf-picker" + (type === "time" ? " sf-picker-time" : "");
    pop.el.setAttribute("role", "dialog");
    pop.el.setAttribute("aria-label", opener.getAttribute("aria-label"));
    document.body.appendChild(pop.el);
    draw();
    place();
    focusIn(type === "time" ? '[data-wheel="h"]' : '[tabindex="0"][data-day]');
  }

  // keep: what was chosen stays; without it the value from before opening comes back.
  function close(keep, back) {
    if (!pop) return;
    stop();
    var input = field(), was = pop.was;
    if (input && !keep) write(was);
    pop.el.remove();
    pop = null;
    if (!input) return;
    if (back) input.focus();
    if (input.value !== was) input.dispatchEvent(new Event("change", { bubbles: true }));
  }

  function place() {
    var input = field();
    if (!input) return;
    var at = input.getBoundingClientRect(), box = pop.el;
    var below = at.bottom + box.offsetHeight + 4 <= window.innerHeight || at.top < box.offsetHeight;
    box.style.left = Math.max(4, Math.min(at.left, document.documentElement.clientWidth - box.offsetWidth - 4)) + "px";
    box.style.top = Math.max(4, below ? Math.min(at.bottom + 2, window.innerHeight - box.offsetHeight - 4) : at.top - box.offsetHeight - 2) + "px";
  }
  function focusIn(selector) {
    var el = pop.el.querySelector(selector);
    if (el) el.focus({ preventScroll: true });
  }

  function button(key, label, text, off) {
    return '<button type="button" data-do="' + key + '" aria-label="' + label + '" title="' + label + '"' + (off ? " disabled" : "") + ">" + text + "</button>";
  }
  function foot() {
    var t = now(), timed = pop.type !== "date" && pop.type !== "month";
    var off = pop.type !== "time" && outside(pop.type === "month" ? t.day.slice(0, 7) : t.day);
    return '<div class="sf-picker-foot"><button type="button" data-do="clear">' + word("clear") + '</button><button type="button" data-do="now"' + (off ? " disabled" : "") + ">" +
      word(timed ? "now" : "today") + "</button></div>";
  }
  function head(title, month) {
    return '<div class="sf-picker-head">' + button("year:-1", word("prev-year"), "«") + (month ? button("month:-1", word("prev-month"), "‹") : "") +
      '<strong aria-live="polite">' + title + "</strong>" + (month ? button("month:1", word("next-month"), "›") : "") + button("year:1", word("next-year"), "»") + "</div>";
  }
  function cell(day, text, label, chosen, today, out, away) {
    return '<button type="button" data-day="' + day + '" aria-label="' + label + '" aria-selected="' + chosen + '" tabindex="' + (day === pop.view ? 0 : -1) + '"' +
      (today ? ' aria-current="date"' : "") + (away ? ' class="sf-picker-out"' : "") + (out ? " disabled" : "") + ">" + text + "</button>";
  }
  function drawDays() {
    var month = pop.view.slice(0, 7), first = month + "-01", today = now().day, i, html = "";
    var from = shift(first, -((new Date(first + "T00:00:00Z").getUTCDay() + 6) % 7));
    for (i = 0; i < 7; i++) html += "<span>" + named(shift(from, i), { weekday: "short" }) + "</span>";
    for (i = 0; i < 42; i++) {
      var d = shift(from, i);
      html += cell(d, Number(d.slice(8)), named(d, { dateStyle: "full" }), pop.set && d === pop.day, d === today, outside(d), d.slice(0, 7) !== month);
    }
    return head(named(first, { month: "long", year: "numeric" }), true) + '<div class="sf-picker-grid" role="group">' + html + "</div>";
  }
  function drawMonths() {
    var html = "", today = now().day.slice(0, 7);
    pop.view = pop.view.slice(0, 8) + "01";
    for (var m = 1; m <= 12; m++) {
      var d = iso(Number(pop.view.slice(0, 4)), m, 1);
      html += cell(d, named(d, { month: "short" }), named(d, { month: "long", year: "numeric" }), pop.set && d.slice(0, 7) === pop.day.slice(0, 7), d.slice(0, 7) === today, outside(d.slice(0, 7)));
    }
    return head(pop.view.slice(0, 4), false) + '<div class="sf-picker-grid sf-picker-months" role="group">' + html + "</div>";
  }

  // The value by steps further; wrapping around. A minute off the step (typed by hand) goes to the nearest one on the list.
  function along(wheel, by) {
    var size = wheel === "h" ? 24 : 60, step = wheel === "h" ? 1 : pop.step;
    var at = Number(wheel === "h" ? pop.time.slice(0, 2) : pop.time.slice(3));
    if (!by) return at;
    var base = by > 0 ? Math.floor(at / step) : Math.ceil(at / step), count = Math.ceil(size / step);
    return ((base + by) % count + count) % count * step;
  }
  function drawWheel(wheel, name) {
    var html = "", text = word(name);
    for (var off = -3; off <= 3; off++) {
      html += '<div aria-hidden="true" data-turn="' + wheel + ":" + off + '" data-off="' + Math.abs(off) + '"' + (off ? "" : ' class="sf-picker-now"') + ">" + two(along(wheel, off)) + "</div>";
    }
    var arrow = function (way, key, label) {
      return '<button type="button" class="sf-picker-arrow" tabindex="-1" data-turn="' + wheel + ":" + way + '" aria-label="' + text + ": " + word(key) + '">' + label + "</button>";
    };
    return '<div class="sf-picker-wheel" role="spinbutton" tabindex="0" data-wheel="' + wheel + '" aria-label="' + text + '" aria-valuemin="0" aria-valuemax="' + (wheel === "h" ? 23 : 59) +
      '" aria-valuenow="' + along(wheel, 0) + '">' + arrow(-1, "earlier", "<span>" + text + "</span>") + html + arrow(1, "later", "") + "</div>";
  }
  function draw() {
    var html = "", held = pop.el.contains(document.activeElement) && document.activeElement;
    var back = held && (held.hasAttribute("data-day") ? '[tabindex="0"][data-day]' : held.hasAttribute("data-wheel") ? '[data-wheel="' + held.getAttribute("data-wheel") + '"]' :
      held.hasAttribute("data-do") ? '[data-do="' + held.getAttribute("data-do") + '"]' : "");
    if (pop.type !== "time") html += '<div class="sf-picker-days">' + (pop.type === "month" ? drawMonths() : drawDays()) + foot() + "</div>";
    if (pop.type === "time" || pop.type === "datetime-local") html += '<div class="sf-picker-clock">' + drawWheel("h", "hour") + drawWheel("m", "minute") + "</div>";
    if (pop.type === "time") html += foot();
    pop.el.innerHTML = html;
    if (back) focusIn(back);
  }

  function turn(wheel, by) {
    var n = two(along(wheel, by));
    pop.time = wheel === "h" ? n + pop.time.slice(2) : pop.time.slice(0, 3) + n;
    store();
    draw();
  }
  function pick(day) {
    pop.day = pop.view = day;
    store();
    if (pop.type === "datetime-local") { draw(); return; }
    close(true, true);
  }
  function go(day) { // the cursor on another day; it does not choose anything yet
    pop.view = day;
    draw();
    focusIn('[tabindex="0"][data-day]');
  }
  function act(what) {
    var by = Number(what.split(":")[1]);
    if (what === "clear") { write(""); close(true, true); }
    else if (what === "now") {
      var t = now();
      pop.day = t.day;
      pop.time = t.time;
      store();
      close(true, true);
    } else {
      pop.view = months(pop.view, /^year/.test(what) ? 12 * by : by);
      draw();
    }
  }
  function stop() { if (turning) clearTimeout(turning); turning = null; }

  document.addEventListener("pointerdown", function (e) {
    if (!pop || !e.target.closest) return;
    if (!pop.el.contains(e.target)) {
      if (!e.target.closest("[data-sf-picker]")) close(true);
      return;
    }
    var arrow = e.target.closest(".sf-picker-arrow");
    if (!arrow || e.button !== 0) return;
    e.preventDefault();
    var to = arrow.getAttribute("data-turn").split(":");
    focusIn('[data-wheel="' + to[0] + '"]');
    var again = function () { turn(to[0], Number(to[1])); turning = setTimeout(again, 90); };
    turn(to[0], Number(to[1]));
    turning = setTimeout(again, 400);
  }, true);
  document.addEventListener("pointerup", stop);
  document.addEventListener("pointercancel", stop);
  window.addEventListener("blur", stop);

  document.addEventListener("click", function (e) {
    var opener = e.target.closest && e.target.closest("[data-sf-picker]");
    if (opener) {
      var id = opener.getAttribute("data-sf-picker");
      if (pop && pop.id === id) close(true, true);
      else open(id);
      return;
    }
    if (!pop || !pop.el.contains(e.target)) return;
    var el = e.target.closest("[data-do],[data-day],[data-turn]");
    if (!el || el.disabled) return;
    if (el.hasAttribute("data-do")) act(el.getAttribute("data-do"));
    else if (el.hasAttribute("data-day")) pick(el.getAttribute("data-day"));
    else if (!el.matches(".sf-picker-arrow") || e.detail === 0) { // the press has already handled the mouse arrow
      var to = el.getAttribute("data-turn").split(":");
      focusIn('[data-wheel="' + to[0] + '"]');
      if (Number(to[1])) turn(to[0], Number(to[1]));
      else { store(); draw(); }
    }
  });

  document.addEventListener("wheel", function (e) {
    var wheel = pop && e.target.closest && e.target.closest("[data-wheel]");
    if (!wheel || !pop.el.contains(wheel)) return;
    e.preventDefault();
    rolled += e.deltaMode ? e.deltaY * 30 : e.deltaY;
    var by = Math.trunc(rolled / 30);
    if (!by) return;
    rolled -= by * 30;
    turn(wheel.getAttribute("data-wheel"), Math.max(-3, Math.min(3, by)));
  }, { passive: false });

  document.addEventListener("keydown", function (e) {
    var t = e.target;
    if (!pop) {
      // The shortcuts that open the browser's picker open ours.
      if (!t.matches || !t.matches(".sf-picker-box > input") || !(e.altKey && e.key === "ArrowDown" || e.key === "F4")) return;
      e.preventDefault();
      e.stopPropagation();
      open(t.id);
      return;
    }
    if (!pop.el.contains(t)) {
      if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); close(false, true); }
      return;
    }
    e.stopPropagation();
    var done = true, day = pop.view, month = pop.type === "month";
    if (e.key === "Escape") close(false, true);
    else if (e.key === "Tab") {
      var all = Array.prototype.filter.call(pop.el.querySelectorAll("button,[tabindex]"), function (el) { return el.tabIndex >= 0 && !el.disabled; });
      all[(all.indexOf(t) + (e.shiftKey ? -1 : 1) + all.length) % all.length].focus();
    } else if (t.hasAttribute("data-wheel")) {
      var wheel = t.getAttribute("data-wheel"), by = { ArrowUp: -1, ArrowDown: 1, PageUp: -3, PageDown: 3 }[e.key];
      if (by) turn(wheel, by);
      else if (e.key === "ArrowLeft" || e.key === "ArrowRight") focusIn('[data-wheel="' + (wheel === "h" ? "m" : "h") + '"]');
      else if (e.key === "Enter" || e.key === " ") { store(); close(true, true); }
      else done = false;
    } else if (t.hasAttribute("data-day")) {
      var move = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: month ? -3 : -7, ArrowDown: month ? 3 : 7 }[e.key];
      if (move) go(month ? months(day, move) : shift(day, move));
      else if (e.key === "PageUp" || e.key === "PageDown") go(months(day, (e.key === "PageUp" ? -1 : 1) * (month || e.shiftKey ? 12 : 1)));
      else done = false;
    } else done = false;
    if (done) e.preventDefault();
  }, true);

  window.addEventListener("resize", function () { if (pop) place(); });
  window.addEventListener("scroll", function (e) { if (pop && !pop.el.contains(e.target)) place(); }, true);
  // The program response may have removed the field the picker stands at, or moved it.
  sform.hooks.applied.push(function () {
    if (!pop) return null;
    var input = field();
    if (!input || input.disabled || input.readOnly || !input.getClientRects().length) close(true);
    else place();
    return null;
  });
})();
