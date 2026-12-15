// Strona do prób formatu: plik formularza idzie do programu, wraca narysowany HTML, błędy i kontrakt.
// Po drugiej stronie nie ma procedur, więc kliknięcia i zmiany trafiają do dziennika.
(function () {
  "use strict";
  var source = document.getElementById("source");
  var preview = document.getElementById("preview");
  var problems = document.getElementById("problems");
  var values = document.getElementById("values");
  var contract = document.getElementById("contract");
  var log = document.getElementById("log");
  var state = document.getElementById("state");
  var sample = document.getElementById("sample");
  var bools = {}, texts = {}, handlers = {}, timer = null, seq = 0;

  function el(tag, text, cls) {
    var e = document.createElement(tag);
    if (text != null) e.textContent = text;
    if (cls) e.className = cls;
    return e;
  }

  function render() {
    var mine = ++seq;
    try { localStorage.setItem("sform-play", source.value); } catch (e) { /* bez pamięci też działa */ }
    fetch("render", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ xml: source.value, bools: bools, texts: texts }) })
      .then(function (r) { return r.json(); })
      .then(function (resp) { if (mine === seq) show(resp); })
      .catch(function () { state.textContent = "Brak połączenia z programem"; });
  }

  function show(resp) {
    problems.replaceChildren();
    (resp.problems || []).forEach(function (p) {
      var li = el("li");
      var b = el("button", (p.line ? "wiersz " + p.line + ": " : "") + p.message + (p.code ? " [" + p.code + "]" : ""));
      b.type = "button";
      b.addEventListener("click", function () { goToLine(p.line); });
      li.appendChild(b);
      problems.appendChild(li);
    });
    if (resp.problems && resp.problems.length) {
      // Formularz z błędem nie jest rysowany: zostaje ostatni poprawny, przygaszony.
      state.textContent = "Błędów: " + resp.problems.length;
      preview.classList.add("play-stale");
      return;
    }
    state.textContent = "Poprawny";
    preview.classList.remove("play-stale");
    handlers = resp.handlers || {};
    // HTML pochodzi z odbiorcy sform, który wszystko, co z pliku, zapisuje jako tekst.
    preview.innerHTML = resp.html;
    showValues(resp.values || []);
    contract.replaceChildren.apply(contract, (resp.contract || []).map(function (line) { return el("li", line); }));
  }

  function showValues(list) {
    values.replaceChildren();
    if (!list.length) values.appendChild(el("p", "Ten formularz nie używa wartości w klamrach.", "play-none"));
    list.forEach(function (v) {
      var label = el("label");
      var input = el("input");
      if (v.type === "bool") {
        input.type = "checkbox";
        input.checked = v.name in bools ? bools[v.name] : true;
        input.addEventListener("change", function () { bools[v.name] = input.checked; render(); });
        label.appendChild(input);
        label.appendChild(document.createTextNode(" {" + v.name + "}"));
      } else {
        input.type = "text";
        input.value = texts[v.name] || "";
        input.placeholder = v.type;
        input.addEventListener("change", function () {
          if (input.value) texts[v.name] = input.value; else delete texts[v.name];
          render();
        });
        label.appendChild(document.createTextNode("{" + v.name + "} "));
        label.appendChild(input);
      }
      values.appendChild(label);
    });
  }

  function goToLine(line) {
    if (!line) return;
    var lines = source.value.split("\n");
    var start = lines.slice(0, line - 1).join("\n").length + (line > 1 ? 1 : 0);
    source.focus();
    source.setSelectionRange(start, start + (lines[line - 1] || "").length);
    source.scrollTop = Math.max(0, (line - 4) * parseFloat(getComputedStyle(source).lineHeight));
  }

  function note(text) {
    log.insertBefore(el("li", text), log.firstChild);
    while (log.children.length > 30) log.removeChild(log.lastChild);
  }

  // Zdarzenie w podglądzie: który element i którą procedurę programu by wywołało.
  function report(target, event) {
    var node = target.closest && target.closest("[data-sf-node]");
    while (node && preview.contains(node)) {
      var h = handlers[node.getAttribute("data-sf-node")];
      if (h && h[event]) { note(event + " na „" + node.getAttribute("data-sf-node") + "”: program wywołałby " + h[event] + "()"); return; }
      node = node.parentElement && node.parentElement.closest("[data-sf-node]");
    }
  }
  preview.addEventListener("click", function (e) {
    if (e.target.closest("button")) { e.preventDefault(); report(e.target, "onclick"); }
  });
  preview.addEventListener("change", function (e) { report(e.target, "onchange"); });
  preview.addEventListener("submit", function (e) { e.preventDefault(); });

  source.addEventListener("input", function () {
    sample.value = "";
    clearTimeout(timer);
    timer = setTimeout(render, 300);
  });
  // Tab w edytorze wstawia wcięcie; z pola wychodzi się przez Escape i Tab.
  var leaving = false;
  source.addEventListener("keydown", function (e) {
    if (e.key === "Escape") { leaving = true; return; }
    if (e.key === "Tab" && !leaving && !e.shiftKey) {
      e.preventDefault();
      source.setRangeText("  ", source.selectionStart, source.selectionEnd, "end");
      source.dispatchEvent(new Event("input"));
    }
    leaving = false;
  });
  sample.addEventListener("change", function () {
    if (sample.value === "") return;
    var chosen = sample.value;
    fetch("sample/" + chosen).then(function (r) { return r.text(); }).then(function (text) {
      source.value = text;
      bools = {}; texts = {};
      render();
    });
  });

  var saved = null;
  try { saved = localStorage.getItem("sform-play"); } catch (e) { /* jw. */ }
  if (saved) { source.value = saved; render(); }
  else { sample.value = "0"; sample.dispatchEvent(new Event("change")); }
})();
