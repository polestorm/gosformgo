// Month plan: a click selects a day or an entry, keys move over the days. The program knows the month and the selection.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var goal = null; // the day the cursor should land on when the program sends its month
  function calendarOf(el) { return el && el.closest && el.closest("[data-sf-calendar]"); }
  function tell(cal, arg, button) { sform.send({ kind: "element", name: cal.getAttribute("data-sf-calendar"), arg: arg }, button); }
  function dayIn(cal, iso) { return cal.querySelector('[data-sf-day="' + iso + '"]'); }
  function choose(cal, iso) {
    var td = dayIn(cal, iso);
    if (td) {
      // Highlight at once, not after the response.
      cal.querySelectorAll("[data-sf-day]").forEach(function (other) {
        other.classList.toggle("sf-selected", other === td);
        other.setAttribute("aria-selected", String(other === td));
        other.tabIndex = other === td ? 0 : -1;
      });
      td.focus();
    }
    goal = { name: cal.getAttribute("data-sf-calendar"), iso: iso };
    tell(cal, "day:" + iso);
  }
  sform.hooks.applied.push(function (form) {
    if (!goal) return null;
    var cal = form.querySelector('[data-sf-calendar="' + goal.name + '"]');
    // The cursor is already elsewhere in the form: we do not take it away from there.
    var at = document.activeElement;
    if (at && at !== document.body && !(cal && cal.contains(at))) goal = null;
    if (!goal) return null;
    var td = cal && cal.getAttribute("data-sf-month") === goal.iso.slice(0, 7) && dayIn(cal, goal.iso);
    if (td) goal = null;
    return td || null;
  });

  document.addEventListener("click", function (e) {
    var cal = calendarOf(e.target);
    if (!cal) return;
    var step = e.target.closest("[data-sf-step]");
    var entry = e.target.closest("[data-sf-entry]");
    var td = e.target.closest("[data-sf-day]");
    goal = null;
    if (step) tell(cal, "month:" + step.getAttribute("data-sf-step"));
    else if (entry) tell(cal, "select:" + entry.getAttribute("data-sf-entry"));
    else if (td) choose(cal, td.getAttribute("data-sf-day"));
  });
  function open(cal, el) {
    var entry = el.closest("[data-sf-entry]");
    var td = el.closest("[data-sf-day]");
    if (entry && cal.hasAttribute("data-sf-opens")) tell(cal, "open:" + entry.getAttribute("data-sf-entry"));
    else if (!entry && td && cal.hasAttribute("data-sf-dayopens")) tell(cal, "dayopen:" + td.getAttribute("data-sf-day"));
    else return false;
    return true;
  }
  document.addEventListener("dblclick", function (e) {
    var cal = calendarOf(e.target);
    if (cal) open(cal, e.target);
  });

  function iso(d) { return d.toISOString().slice(0, 10); }
  document.addEventListener("keydown", function (e) {
    var cal = calendarOf(e.target);
    if (!cal || e.altKey || e.ctrlKey || e.metaKey) return;
    if (e.key === "Enter" && e.target.hasAttribute("data-sf-entry")) {
      if (open(cal, e.target)) e.preventDefault();
      return;
    }
    if (!e.target.hasAttribute("data-sf-day")) return;
    // We compute on UTC dates, so a clock change shifts nothing.
    // While a key is held, the day we are already heading to counts, even though its month is not there yet.
    var here = goal && goal.name === cal.getAttribute("data-sf-calendar") ? goal.iso : e.target.getAttribute("data-sf-day");
    var d = new Date(here + "T00:00:00Z");
    var weekday = (d.getUTCDay() + 6) % 7;
    var steps = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7, Home: -weekday, End: 6 - weekday };
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault(); // Enter does not press the default button, space does not scroll
      if (e.key === " " || !open(cal, e.target)) choose(cal, e.target.getAttribute("data-sf-day"));
      return;
    }
    if (e.key === "PageUp" || e.key === "PageDown") {
      var day = d.getUTCDate();
      d.setUTCDate(1);
      d.setUTCMonth(d.getUTCMonth() + (e.key === "PageUp" ? -1 : 1));
      var length = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 0)).getUTCDate();
      d.setUTCDate(Math.min(day, length));
    } else if (e.key in steps) d.setUTCDate(d.getUTCDate() + steps[e.key]);
    else return;
    e.preventDefault();
    if (iso(d) !== here) choose(cal, iso(d));
  }, true);
})();
