// Controls page: the form file goes to the program, which checks it and runs it with sample data.
// The preview is a separate, working form page in a frame; here there is only the editor and what surrounds it.
(function () {
  "use strict";
  function byId(id) { return document.getElementById(id); }
  var source = byId("source"), preview = byId("preview"), problems = byId("problems"), values = byId("values");
  var contract = byId("contract"), attributes = byId("attributes"), log = byId("log"), state = byId("state"), theme = byId("theme"), font = byId("font");
  var bools = {}, texts = {}, timer = null, seq = 0, scroll = 0;
  var live = null; // address of the program's running form, as long as nobody has changed the source
  // Two files of a sample: the form template and its data (ADR 0061). The editor shows one of them at a time.
  var files = { form: "", data: "" }, active = "form", tabs = { form: byId("tab-form"), data: byId("tab-data") };
  function choose(which) {
    files[active] = source.value;
    active = which;
    ["form", "data"].forEach(function (k) { tabs[k].setAttribute("aria-selected", String(k === which)); });
    source.setAttribute("aria-labelledby", "tab-" + which);
    source.value = files[which];
    source.scrollTop = source.scrollLeft = 0;
    painted = { text: [], html: [] };
    color();
  }
  function named(form, data) {
    byId("file-form").textContent = form || "";
    byId("file-data").textContent = data || (files.data ? "" : "(brak)");
  }

  function el(tag, text, cls) {
    var e = document.createElement(tag);
    if (text != null) e.textContent = text;
    if (cls) e.className = cls;
    return e;
  }
  function remember(key, value) { try { localStorage.setItem(key, value); } catch (e) { /* works without storage too */ } }
  function recall(key) { try { return localStorage.getItem(key); } catch (e) { return null; } }

  // Splitter: the source width in pixels, and the preview takes the rest. Remembered between visits.
  (function () {
    var split = byId("split"), main = split.parentNode, view = preview.parentNode, badge = byId("view-width");
    var minSource = 160, minView = 240, hide = null;
    function sourceWidth() { return split.previousElementSibling.getBoundingClientRect().width; }
    function room() { return main.getBoundingClientRect().right - split.previousElementSibling.getBoundingClientRect().left - split.offsetWidth; }
    // A narrower window does not squash the preview: the remembered source width gives way.
    function fit(px) { return "min(" + Math.round(px) + "px, calc(100vw - 13rem - " + minView + "px))"; }
    function show() {
      var w = Math.round(view.getBoundingClientRect().width);
      split.setAttribute("aria-valuenow", w);
      split.setAttribute("aria-valuetext", "podgląd " + w + " px");
      badge.textContent = w + " px";
      badge.hidden = false;
      clearTimeout(hide);
      hide = setTimeout(function () { if (!split.classList.contains("play-dragging")) badge.hidden = true; }, 1200);
    }
    function set(px, keep) {
      if (px == null) {
        main.style.removeProperty("--play-source");
      } else {
        px = Math.max(minSource, Math.min(px, room() - minView));
        main.style.setProperty("--play-source", fit(px));
      }
      if (keep) remember("play-source", px == null ? "" : String(Math.round(px)));
      show();
    }
    var saved = parseInt(recall("play-source"), 10);
    if (saved > 0) main.style.setProperty("--play-source", fit(saved));
    var start = 0, from = 0;
    split.addEventListener("pointerdown", function (e) {
      if (e.button !== 0) return;
      e.preventDefault();
      split.setPointerCapture(e.pointerId);
      start = e.clientX; from = sourceWidth();
      split.classList.add("play-dragging");
      document.body.classList.add("play-dragging-page");
      show();
    });
    split.addEventListener("pointermove", function (e) {
      if (split.classList.contains("play-dragging")) set(from + e.clientX - start, false);
    });
    function stop() {
      if (!split.classList.contains("play-dragging")) return;
      split.classList.remove("play-dragging");
      document.body.classList.remove("play-dragging-page");
      set(sourceWidth(), true);
    }
    split.addEventListener("pointerup", stop);
    split.addEventListener("pointercancel", stop);
    split.addEventListener("dblclick", function () { set(null, true); });
    split.addEventListener("keydown", function (e) {
      var step = e.shiftKey ? 80 : 16;
      if (e.key === "ArrowLeft") set(sourceWidth() - step, true);
      else if (e.key === "ArrowRight") set(sourceWidth() + step, true);
      else if (e.key === "Home") set(minSource, true);
      else if (e.key === "End") set(room() - minView, true);
      else if (e.key === "Escape" || e.key === "Enter") set(null, true);
      else return;
      e.preventDefault();
    });
  })();

  // The program computes the syntax colours. Until it answers, unchanged lines keep their colours and changed ones show
  // as plain text, so typing waits for nothing. The colour tags do not cross a line end.
  var colored = byId("colored"), painted = { text: [], html: [] }, colorSeq = 0;
  function escaped(line) { return line.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;"); }
  function put(text, html) {
    painted = { text: text, html: html };
    colored.innerHTML = html.join("\n") + "\n";
    follow();
  }
  function color() {
    var mine = ++colorSeq;
    var value = source.value, now = value.split("\n"), was = painted.text, top = 0, end = 0;
    while (top < now.length && top < was.length && now[top] === was[top]) top++;
    while (end < now.length - top && end < was.length - top && now[now.length - 1 - end] === was[was.length - 1 - end]) end++;
    put(now, painted.html.slice(0, top).concat(now.slice(top, now.length - end).map(escaped), end ? painted.html.slice(-end) : []));
    fetch("color", { method: "POST", headers: { "Content-Type": "text/plain" }, body: value })
      .then(function (r) { return r.ok ? r.text() : null; })
      .then(function (html) { if (html !== null && mine === colorSeq) put(now, html.split("\n")); })
      .catch(function () { /* without colours the editor still works */ });
  }
  function follow() { colored.style.transform = "translate(" + -source.scrollLeft + "px," + -source.scrollTop + "px)"; }
  source.addEventListener("scroll", follow);

  // quiet: the user is typing in the editor, so the preview must not take the cursor away.
  function render(quiet) {
    var mine = ++seq;
    files[active] = source.value;
    remember("sform-play", files.form);
    remember("sform-play-data", files.data);
    fetch("render", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ xml: files.form, data: files.data, bools: bools, texts: texts }) })
      .then(function (r) { return r.json(); })
      .then(function (resp) { if (mine === seq) show(resp, quiet); })
      .catch(function () { state.textContent = "Brak połączenia z programem"; });
  }

  function show(resp, quiet) {
    problems.replaceChildren.apply(problems, (resp.problems || []).map(function (p) {
      var li = el("li");
      var where = (p.file === "data" ? "dane, " : "") + (p.line ? "wiersz " + p.line + ": " : "");
      var b = el("button", where + p.message + (p.code ? " [" + p.code + "]" : ""));
      b.type = "button";
      b.addEventListener("click", function () {
        var file = p.file === "data" ? "data" : "form";
        if (file !== active) choose(file);
        goToLine(p.line);
      });
      li.appendChild(b);
      return li;
    }));
    preview.classList.toggle("play-stale", !resp.run);
    textView.classList.toggle("play-stale", !resp.run);
    if (!resp.run) {
      // A form with an error does not start: the last valid one stays, dimmed.
      state.textContent = "Błędów: " + (resp.problems || []).length;
      return;
    }
    state.textContent = "Poprawny";
    try { scroll = quiet ? preview.contentWindow.scrollY : 0; } catch (e) { scroll = 0; }
    preview.inert = quiet;
    // A program form shows as the real one, with data and procedures; the file preview only after the source changes.
    preview.src = live || "run/" + resp.run + "/";
    byId("log-panel").hidden = !!live;
    showValues(live ? [] : resp.values || []);
    contract.replaceChildren.apply(contract, (resp.contract || []).map(function (line) { return el("li", line); }));
    attributes.replaceChildren();
    (resp.elements || []).forEach(function (e) {
      attributes.appendChild(el("h3", "<" + e.name + ">"));
      var dl = el("dl");
      (e.attributes || []).forEach(function (at) {
        dl.appendChild(el("dt", at.name));
        dl.appendChild(el("dd", at.note));
      });
      attributes.appendChild(dl);
    });
  }

  function paint() {
    document.documentElement.setAttribute("data-sf-theme", theme.value);
    document.documentElement.setAttribute("data-demo-font", font.value);
    var doc = preview.contentDocument;
    if (doc && doc.documentElement) {
      doc.documentElement.setAttribute("data-sf-theme", theme.value);
      doc.documentElement.setAttribute("data-demo-font", font.value);
    }
  }

  // Text view: the same running form (also the one from the program), drawn with characters by the server.
  // The frame stays in the background, so values typed in HTML show after switching to text.
  var view = byId("view"), textView = byId("text-view"), textWidth = byId("text-width"), textSeq = 0;
  function charWidth() {
    var probe = el("span", "0000000000");
    probe.style.visibility = "hidden";
    probe.style.position = "absolute";
    textView.appendChild(probe);
    var w = probe.getBoundingClientRect().width / 10;
    probe.remove();
    return w || 8;
  }
  function columns() {
    var typed = parseInt(textWidth.value, 10);
    if (typed > 0) return Math.max(20, Math.min(typed, 200));
    var style = getComputedStyle(textView);
    var room = textView.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
    return Math.max(20, Math.floor(room / charWidth()));
  }
  function showText() {
    var mode = view.value;
    preview.hidden = !!mode;
    textView.hidden = !mode;
    byId("text-width-label").hidden = !mode;
    if (!mode) return;
    var path;
    try { path = preview.contentWindow.location.pathname; } catch (e) { path = null; }
    if (!path || path === "blank") return;
    var mine = ++textSeq, width = columns();
    textWidth.placeholder = "auto: " + width;
    fetch(path + "text?width=" + width + (mode === "unicode" ? "&unicode=1" : ""))
      .then(function (r) { return r.ok ? r.text() : null; })
      .then(function (text) { if (text !== null && mine === textSeq) textView.textContent = text; })
      .catch(function () { /* the text will appear at the next refresh */ });
  }
  view.addEventListener("change", function () { remember("sform-play-view", view.value); showText(); });
  textWidth.addEventListener("input", showText);
  var resized = null;
  new ResizeObserver(function () {
    clearTimeout(resized);
    resized = setTimeout(function () { if (view.value && !textWidth.value) showText(); }, 120);
  }).observe(preview.parentNode);
  var savedView = recall("sform-play-view");
  if (savedView !== null) view.value = savedView;
  if (view.selectedIndex < 0) view.value = "";

  preview.addEventListener("load", function () {
    paint();
    showText();
    preview.inert = false;
    preview.contentWindow.scrollTo(0, scroll);
    var sform = preview.contentWindow.sform;
    if (!sform || live) return;
    sform.hooks.done.push(showCalls);
    showCalls();
  });

  function showCalls() {
    fetch(preview.contentWindow.location.pathname + "calls")
      .then(function (r) { return r.ok ? r.json() : []; })
      .then(function (calls) { log.replaceChildren.apply(log, calls.reverse().map(function (c) { return el("li", c); })); })
      .catch(function () { /* the log will appear at the next event */ });
  }

  function showValues(list) {
    values.replaceChildren();
    byId("values-panel").hidden = !list.length;
    list.forEach(function (v) {
      var label = el("label");
      var input = el("input");
      if (v.type === "bool") {
        input.type = "checkbox";
        input.checked = v.name in bools ? bools[v.name] : v.on;
        input.addEventListener("change", function () { bools[v.name] = input.checked; render(true); });
        label.append(input, " {" + v.name + "}");
      } else {
        input.type = "text";
        input.value = v.name in texts ? texts[v.name] : "";
        input.placeholder = v.type;
        input.addEventListener("change", function () {
          if (input.value) texts[v.name] = input.value; else delete texts[v.name];
          render(true);
        });
        label.append("{" + v.name + "} ", input);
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

  function mark(button) {
    document.querySelectorAll("[data-sample]").forEach(function (b) { b.removeAttribute("aria-current"); });
    if (button) button.setAttribute("aria-current", "true");
    live = button && button.getAttribute("data-live");
    byId("live").hidden = !live;
    byId("edited").hidden = true;
    if (live) byId("live-link").href = live;
  }
  function open(button) {
    mark(button);
    remember("sform-play-sample", button.getAttribute("data-sample"));
    var n = button.getAttribute("data-sample");
    Promise.all([fetch("sample/" + n).then(function (r) { return r.text(); }),
      fetch("sample/" + n + "/files").then(function (r) { return r.json(); })]).then(function (got) {
      files = { form: got[0], data: got[1].data || "" };
      named(got[1].form, got[1].dataFile && got[1].data ? got[1].dataFile : "");
      active = "data"; // choose will copy the editor into the file that was open
      source.value = files.data;
      choose(recall("sform-play-tab") === "data" ? "data" : "form");
      bools = {};
      texts = {};
      render(false);
    });
  }
  byId("samples").addEventListener("click", function (e) {
    var button = e.target.closest("[data-sample]");
    if (button) open(button);
  });

  source.addEventListener("input", function () {
    remember("sform-play-sample", ""); // from now on this is own text, not a sample
    if (live) {
      live = null;
      byId("live").hidden = true;
      byId("edited").hidden = false;
    }
    color();
    clearTimeout(timer);
    timer = setTimeout(function () { render(true); }, 300);
  });
  // Tab in the editor inserts an indent; one leaves the field with Escape and Tab.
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

  byId("back").addEventListener("click", function () { open(document.querySelector('[data-sample][aria-current]')); });
  byId("restart").addEventListener("click", function () { render(false); });
  theme.addEventListener("change", function () { remember("sform-play-theme", theme.value); paint(); });

  font.addEventListener("change", function () { remember("sform-play-font", font.value); paint(); });
  var savedFont = recall("sform-play-font");
  if (savedFont !== null) font.value = savedFont;
  if (font.selectedIndex < 0) font.value = ""; // a remembered font that no longer exists
  var savedTheme = recall("sform-play-theme");
  if (savedTheme !== null) theme.value = savedTheme;
  paint();
  // The last sample, or own text someone was working on, comes back.
  // The address may point to a sample (?sample=N, e.g. from /play/keys); then it takes precedence.
  var asked = new URLSearchParams(location.search).get("sample");
  var last = asked !== null ? asked : recall("sform-play-sample"), text = asked !== null ? "" : recall("sform-play");
  ["form", "data"].forEach(function (k) {
    tabs[k].addEventListener("click", function () { if (k !== active) { choose(k); remember("sform-play-tab", k); } });
  });
  if (last === "" && text) {
    files = { form: text, data: recall("sform-play-data") || "" };
    named("", "");
    active = "data";
    source.value = files.data;
    choose(recall("sform-play-tab") === "data" ? "data" : "form");
    render(false);
  }
  else open(document.querySelector('[data-sample="' + (last || "0") + '"]') || document.querySelector("[data-sample]"));
})();
