// Pole z tekstem markdown: przyciski i skróty wstawiają znaczniki, Enter ciągnie listę dalej. Zmiany idą przez
// edycję przeglądarki, więc Cofnij działa jak przy zwykłym pisaniu.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var mac = /Mac|iPhone|iPad/.test(navigator.platform);
  var list = /^(\s*)(?:[-*+] \[[ xX]\] |[-*+] |\d+[.)] )/;
  var lead = /^\s*(?:> ?)*(?:#{1,6} |[-*+] \[[ xX]\] |[-*+] |\d+[.)] )?/;
  var marks = { bold: "**", italic: "*", strike: "~~", code: "`" };

  function put(area, from, to, text, start, end) {
    area.focus();
    if (area.value.slice(from, to) !== text) {
      area.setSelectionRange(from, to);
      var done = false;
      try { done = document.execCommand(text ? "insertText" : "delete", false, text); } catch (e) { /* niżej */ }
      if (!done) {
        area.setRangeText(text, from, to, "end");
        area.dispatchEvent(new Event("input", { bubbles: true }));
      }
    }
    area.setSelectionRange(start, end);
  }

  // Gwiazdki są wspólne dla pogrubienia i kursywy, więc liczy się długość ciągu: 1 kursywa, 2 pogrubienie, 3 oba.
  function run(text, at, step, c) {
    var n = 0;
    while (text.charAt(at + n * step) === c) n++;
    return n;
  }
  function marked(n, mark) {
    return mark === "*" ? n === 1 || n >= 3 : n >= mark.length;
  }

  // Zakłada albo zdejmuje znacznik z fragmentu jednego wiersza; on wymusza jedno z dwojga. Oddaje nowy fragment.
  function wrapped(text, from, to, mark, on) {
    while (from < to && /\s/.test(text.charAt(from))) from++;
    while (to > from && /\s/.test(text.charAt(to - 1))) to--;
    var c = mark.charAt(0);
    while (to - from > 2 && text.charAt(from) === c && text.charAt(to - 1) === c) { from++; to--; }
    var has = marked(Math.min(run(text, from - 1, -1, c), run(text, to, 1, c)), mark);
    if (on === undefined) on = !has;
    var body = text.slice(from, to), size = mark.length;
    if (on === has) return { from: from, to: to, text: body, start: 0, end: body.length, has: has };
    if (on) return { from: from, to: to, text: mark + body + mark, start: size, end: size + body.length, has: has };
    return { from: from - size, to: to + size, text: body, start: 0, end: body.length, has: has };
  }

  function linesAt(area) {
    var text = area.value, from = text.lastIndexOf("\n", area.selectionStart - 1) + 1;
    var last = area.selectionEnd;
    if (last > area.selectionStart && text.charAt(last - 1) === "\n") last--; // zaznaczenie do początku następnego wiersza
    var to = text.indexOf("\n", last);
    if (to < 0) to = text.length;
    return { from: from, to: to, lines: text.slice(from, to).split("\n") };
  }

  function mark(area, sign) {
    var text = area.value, from = area.selectionStart, to = area.selectionEnd;
    if (text.slice(from, to).indexOf("\n") < 0) {
      if (from === to) {
        // Bez zaznaczenia: słowo, w którym stoi kursor.
        while (from > 0 && /[\p{L}\p{N}_]/u.test(text.charAt(from - 1))) from--;
        while (to < text.length && /[\p{L}\p{N}_]/u.test(text.charAt(to))) to++;
      }
      var one = wrapped(text, from, to, sign);
      put(area, one.from, one.to, one.text, one.from + one.start, one.from + one.end);
      return;
    }
    // Wyróżnienie nie przechodzi przez akapity ani punkty listy, więc każdy wiersz dostaje własne.
    var at = linesAt(area);
    var pieces = function (on) {
      return at.lines.map(function (line) {
        var skip = lead.exec(line)[0].length;
        if (!line.slice(skip).trim()) return { line: line, has: null };
        var w = wrapped(line, skip, line.length, sign, on);
        return { line: line.slice(0, w.from) + w.text + line.slice(w.to), has: w.has };
      });
    };
    var all = pieces(true).every(function (p) { return p.has !== false; });
    var out = pieces(!all).map(function (p) { return p.line; }).join("\n");
    put(area, at.from, at.to, out, at.from, at.from + out.length);
  }

  // Początki wierszy: lista, cytat, nagłówek. Drugie naciśnięcie zdejmuje to, co założyło pierwsze.
  function prefix(area, op) {
    var at = linesAt(area), caret = area.selectionStart === area.selectionEnd && area.selectionStart;
    var only = at.lines.length === 1;
    var full = at.lines.filter(function (line) { return only || line.trim(); });
    var kind = { bullets: /^\s*[-*+] (?!\[[ xX]\] )/, numbers: /^\s*\d+[.)] /, tasks: /^\s*[-*+] \[[ xX]\] /, quote: /^\s*> ?/ }[op];
    var level = op === "heading" && /^(#{1,6}) /.exec(full[0]);
    var off = op === "heading" ? level && level[1].length >= 3 : full.every(function (line) { return kind.test(line); });
    var count = 0;
    var out = at.lines.map(function (line) {
      if (!only && !line.trim()) return line;
      if (op === "heading") return (off ? "" : level && level[1].length === 2 ? "### " : "## ") + line.replace(/^#{1,6} /, "");
      if (op === "quote") return off ? line.replace(kind, "") : "> " + line;
      var indent = /^\s*/.exec(line)[0], body = line.replace(list, "").replace(/^\s+/, "");
      if (off) return indent + body;
      return indent + { bullets: "- ", tasks: "- [ ] ", numbers: ++count + ". " }[op] + body;
    }).join("\n");
    var moved = caret === false ? null : Math.max(at.from, caret + out.length - (at.to - at.from));
    put(area, at.from, at.to, out, moved === null ? at.from : moved, moved === null ? at.from + out.length : moved);
  }

  function code(area) {
    if (area.value.slice(area.selectionStart, area.selectionEnd).indexOf("\n") < 0) return mark(area, "`");
    var at = linesAt(area), last = at.lines.length - 1;
    var off = last > 0 && /^\s*```/.test(at.lines[0]) && /^\s*```\s*$/.test(at.lines[last]);
    var out = (off ? at.lines.slice(1, last) : ["```"].concat(at.lines, "```")).join("\n");
    put(area, at.from, at.to, out, at.from, at.from + out.length);
  }

  function link(area) {
    var from = area.selectionStart, to = area.selectionEnd, text = area.value.slice(from, to);
    if (text.indexOf("\n") >= 0) return;
    if (/^(https?:\/\/|mailto:)\S+$/.test(text)) return put(area, from, to, "[](" + text + ")", from + 1, from + 1);
    var start = from + text.length + 3; // zaznaczony adres czeka na wpisanie
    put(area, from, to, "[" + text + "](https://)", text ? start : from + 1, text ? start + 8 : from + 1);
  }

  function act(area, op) {
    if (!area || area.disabled || area.readOnly || area.inert) return;
    if (op === "code") code(area);
    else if (op === "link") link(area);
    else if (marks[op]) mark(area, marks[op]);
    else prefix(area, op);
  }

  function fieldOf(el) {
    var frame = el.closest && el.closest("[data-sf-markdown]");
    return frame && sform.form().contains(frame) ? frame.querySelector("textarea") : null;
  }

  document.addEventListener("mousedown", function (e) {
    if (e.target.closest && e.target.closest("[data-sf-md]")) e.preventDefault(); // zaznaczenie zostaje w polu
  });
  // Pisownia w jednym polu: wybór pola ma pierwszeństwo przed wyborem dla całego formularza.
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-markdown] [data-sf-spelling]");
    var frame = b && b.closest("[data-sf-markdown]");
    if (!frame || !sform.form().contains(frame)) return;
    var on = String(b.getAttribute("aria-pressed") !== "true");
    b.setAttribute("aria-pressed", on);
    b.setAttribute("data-sf-own", "");
    frame.setAttribute("spellcheck", on);
    frame.querySelectorAll("textarea, [contenteditable]").forEach(function (el) { el.setAttribute("spellcheck", on); });
    sform.send({ kind: "spelling", name: b.getAttribute("data-sf-spelling"), arg: on });
  });
  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("[data-sf-md],[data-sf-preview]");
    var area = button && fieldOf(button);
    if (!area) return;
    if (button.hasAttribute("data-sf-md")) return act(area, button.getAttribute("data-sf-md"));
    sform.send({ kind: "element", name: button.getAttribute("data-sf-preview"), arg: button.getAttribute("aria-pressed") === "true" ? "write" : "preview" });
  });

  document.addEventListener("keydown", function (e) {
    if (e.defaultPrevented || e.isComposing || !e.target.matches) return;
    if (e.target.matches(".sf-markdown-bar button")) {
      var step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
      if (!step) return;
      var all = Array.prototype.slice.call(e.target.parentElement.querySelectorAll("button:not([disabled])"));
      e.preventDefault();
      all[(all.indexOf(e.target) + step + all.length) % all.length].focus();
      return;
    }
    if (!e.target.matches("[data-sf-markdown] textarea")) return;
    var area = e.target;
    if ((mac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey) && !e.altKey && !e.shiftKey) {
      var op = { b: "bold", i: "italic", k: "link" }[e.key.toLowerCase()];
      if (op) { e.preventDefault(); act(area, op); }
      return;
    }
    if (e.key !== "Enter" || e.shiftKey || e.altKey || e.ctrlKey || e.metaKey || area.readOnly || area.selectionStart !== area.selectionEnd) return;
    var at = area.selectionStart, from = area.value.lastIndexOf("\n", at - 1) + 1, line = area.value.slice(from, at);
    var start = /^\s*(?:> ?)*(?:[-*+] \[[ xX]\] |[-*+] |\d+[.)] )?/.exec(line)[0];
    if (!start.trim()) return;
    if ((area.value.slice(0, from).match(/^\s*(?:```|~~~)/gm) || []).length % 2) return; // w bloku kodu
    e.preventDefault();
    var rest = area.value.slice(at).split("\n")[0];
    if (!line.slice(start.length).trim() && !rest.trim()) return put(area, from, at, "", from, from); // pusty punkt kończy listę
    var next = "\n" + start.replace(/\[[xX]\]/, "[ ]").replace(/(\d+)([.)] )$/, function (_, n, dot) { return Number(n) + 1 + dot; });
    put(area, at, at, next, at + next.length, at + next.length);
  });
})();
