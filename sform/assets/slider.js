// Slider: the browser moves it, and here the value in the program's notation (data-sf-text) and the text beside it arise. A slider
// nobody has moved has no value, so the first move chooses the start of the scale instead of skipping it.
(function () {
  "use strict";
  function slider(e) { return e.target.matches && e.target.matches("input.sf-range") ? e.target : null; }
  function box(input) { return input.closest(".sf-slider"); }
  function stops(input) { return Array.prototype.slice.call(box(input).querySelectorAll("[data-sf-stop]")); }

  function places(text) { return (text.split(".")[1] || "").length; }

  // show writes the value the slider points to; chosen=false goes back to "nothing chosen".
  function show(input, chosen) {
    var named = stops(input), at = Number(input.value), text = "", said = input.getAttribute("data-none");
    if (chosen && named.length) {
      text = named[at].getAttribute("data-sf-stop");
      said = named[at].textContent;
    } else if (chosen) {
      text = at.toFixed(Math.max(places(input.min), places(input.step))).replace(".", input.getAttribute("data-sf-point") || ".");
      said = (text + " " + (input.getAttribute("data-unit") || "")).trim();
    }
    input.setAttribute("data-sf-text", text);
    input.setAttribute("aria-valuetext", said);
    box(input).toggleAttribute("data-empty", !chosen);
    box(input).querySelector(".sf-slider-value").textContent = chosen && named.length ? "" : said;
    named.forEach(function (stop, i) { stop.classList.toggle("sf-slider-on", chosen && i === at); });
  }
  function commit(input, chosen) {
    show(input, chosen);
    input.dispatchEvent(new Event("change", { bubbles: true }));
  }
  function empty(input) { return box(input).hasAttribute("data-empty"); }

  // Capture phase: the core collects the values only afterwards.
  document.addEventListener("input", function (e) {
    var input = slider(e);
    if (input) show(input, true);
  }, true);

  document.addEventListener("click", function (e) {
    var input = slider(e);
    if (input) {
      if (empty(input)) commit(input, true); // a click where the slider already stands is not a move
      return;
    }
    var near = e.target.closest && e.target.closest(".sf-slider");
    input = near && near.querySelector("input.sf-range");
    if (!input || input.disabled) return;
    var stop = e.target.closest("[data-sf-stop]");
    if (stop) input.value = String(stops(input).indexOf(stop));
    else if (e.target.closest(".sf-slider-clear")) input.value = input.min;
    else return;
    input.focus();
    commit(input, !!stop);
  });

  document.addEventListener("keydown", function (e) {
    var input = slider(e);
    if (!input || input.disabled || e.altKey || e.ctrlKey || e.metaKey) return;
    if (empty(input) && /^(Arrow.*|Home| )$/.test(e.key)) {
      e.preventDefault();
      input.value = input.min;
      commit(input, true);
    } else if (!empty(input) && !input.required && (e.key === "Delete" || e.key === "Backspace")) {
      e.preventDefault();
      input.value = input.min;
      commit(input, false);
    }
  }, true);
})();
