// Writing in formatted text (ADR 0027). The model is the truth: a list of blocks, and in a block characters with marks. Keys
// change the model, and the page is drawn from it, so every browser behaves the same. Blocks are immutable:
// a change creates a new one, so Undo is simply the previous list. The program takes care of conversion to markdown.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var mac = /Mac|iPhone|iPad/.test(navigator.platform);
  var BOLD = 1, ITALIC = 2, STRIKE = 4, CODE = 8;
  var bits = { bold: BOLD, italic: ITALIC, strike: STRIKE, code: CODE };
  var tags = [[BOLD, "strong"], [ITALIC, "em"], [STRIKE, "del"], [CODE, "code"]];
  var listOf = { bullets: "ul", numbers: "ol", tasks: "task" };
  var CLIP = "application/x-sform-text";
  var states = {}; // field identifier → state

  // --- model ---

  function isList(b) { return b.k === "ul" || b.k === "ol" || b.k === "task"; }
  function isRaw(b) { return b.k === "raw" || b.k === "table"; } // frame; the program will write a pasted table
  function isCode(b) { return b.k === "code"; }
  function isHead(b) { return /^h[1-6]$/.test(b.k); }
  function changed(b, by) { return Object.assign({}, b, { s: "" }, by); }
  function fresh(k, t) { return { k: k || "p", d: 0, t: t || [] }; }
  function size(b) { return isRaw(b) ? 0 : b.t.length; }
  function textOf(b) { return b.t.map(function (c) { return c[0]; }).join(""); }
  function chars(text, m, a) { return text.split("").map(function (c) { return [c, m || 0, a || ""]; }); }
  function copy(list) { return list.slice(); }

  function fromWire(b) {
    var t = [];
    (b.t || []).forEach(function (s) { t = t.concat(chars(s.t, s.m, s.a)); });
    var r = b.r && b.r.map(function (row) { return row.map(function (cell) { return fromWire({ t: cell }).t; }); });
    return { k: b.k, d: b.d || 0, r: r, x: b.x, n: b.n, l: b.l, c: b.c, f: b.f, i: b.i, s: b.s || "", g: b.g, e: b.e, t: t };
  }
  function runs(t) {
    var out = [];
    t.forEach(function (c) {
      var last = out[out.length - 1];
      if (last && last.m === c[1] && last.a === c[2]) last.t += c[0];
      else out.push({ t: c[0], m: c[1], a: c[2] });
    });
    return out;
  }
  function toWire(b) {
    return { k: b.k, d: b.d, x: !!b.x, n: b.n || 0, l: !!b.l, c: b.c || "", f: b.f || "", i: b.i || 0, s: b.s || "", g: b.g || "", e: b.e || 0, t: runs(b.t), r: b.r && b.r.map(function (row) { return row.map(runs); }) };
  }
  // Content without origin: by it we recognise that the program sent back the same as what is already shown.
  function content(blocks) {
    return JSON.stringify(blocks.filter(function (b) { return b.k !== "p" || textOf(b).trim(); }).map(function (b) {
      return [b.k, b.d, !!b.x, b.f || "", isRaw(b) ? b.s || toWire(b).r : runs(b.t)];
    }));
  }
  function before(p, q) { return p.b < q.b || p.b === q.b && p.o <= q.o; }
  function ordered(sel) { return before(sel.a, sel.f) ? [sel.a, sel.f] : [sel.f, sel.a]; }
  function collapsed(sel) { return sel.a.b === sel.f.b && sel.a.o === sel.f.o; }
  function at(b, o) { return { a: { b: b, o: o }, f: { b: b, o: o } }; }

  // --- drawing ---

  function fill(el, t) {
    runs(t).forEach(function (run) {
      var into = el;
      function nest(tag) { into = into.appendChild(document.createElement(tag)); }
      if (run.a) { nest("a"); into.title = run.a.replace(/^<|>$/g, ""); into.setAttribute("data-a", run.a); }
      tags.forEach(function (p) { if (run.m & p[0]) nest(p[1]); });
      run.t.split("\n").forEach(function (part, i) {
        if (i) into.appendChild(document.createElement("br"));
        if (part) into.appendChild(document.createTextNode(part));
      });
    });
    if (!t.length || t[t.length - 1][0] === "\n") el.appendChild(document.createElement("br")).setAttribute("data-fill", "");
  }

  function tableOf(b) {
    var table = document.createElement("table"), width = Math.max.apply(null, b.r.map(function (row) { return row.length; }));
    b.r.forEach(function (row, i) {
      var tr = table.appendChild(document.createElement(i ? "tbody" : "thead")).appendChild(document.createElement("tr"));
      for (var j = 0; j < width; j++) fill(tr.appendChild(document.createElement(i ? "td" : "th")), row[j] || []);
    });
    return table;
  }

  function build(state, b) {
    var el = document.createElement(isHead(b) ? b.k : isCode(b) ? "pre" : "div");
    el._b = b;
    if (isRaw(b)) {
      el.className = "sf-rich-raw";
      el.contentEditable = "false";
      if (b.r) el.appendChild(tableOf(b)); else el.innerHTML = state.raws[b.s] || "";
      return el;
    }
    el.className = isList(b) ? "sf-rich-item" : isHead(b) ? "sf-rich-head" : isCode(b) ? "sf-rich-code" : "sf-rich-text";
    if (isCode(b)) { el.spellcheck = false; if (b.f) el.setAttribute("data-info", b.f); }
    if (isList(b)) el.style.marginLeft = b.d * 1.5 + "rem";
    if (b.k === "task") el.setAttribute("data-done", b.x ? "true" : "false");
    fill(el, b.t);
    return el;
  }

  function render(state) {
    var root = state.el, old = new Map();
    Array.prototype.forEach.call(root.childNodes, function (el) { if (el._b) old.set(el._b, el); });
    var counts = [], kinds = [], place = root.firstChild;
    state.blocks.forEach(function (b) {
      var el = old.get(b);
      if (!el) el = build(state, b);
      old.delete(b);
      if (el === place) place = place.nextSibling;
      else root.insertBefore(el, place);
      if (!isList(b)) { counts = []; kinds = []; return; }
      var kind = b.k === "ol" ? "ol" : "ul";
      counts.length = kinds.length = Math.min(counts.length, b.d + 1);
      counts[b.d] = kinds[b.d] === kind ? counts[b.d] + 1 : b.n || 1;
      kinds[b.d] = kind;
      var marker = b.k === "task" ? "" : kind === "ol" ? counts[b.d] + (b.c === ")" ? ")" : ".") : "•◦▪"[b.d % 3];
      if (el.getAttribute("data-marker") !== marker) el.setAttribute("data-marker", marker);
    });
    while (place) { var next = place.nextSibling; root.removeChild(place); place = next; }
    var only = state.blocks.length === 1 && state.blocks[0];
    root.toggleAttribute("data-empty", !!only && only.k === "p" && !only.t.length);
  }

  // --- selection: a position in the model is a block and the number of characters before the cursor ---

  function filler(node) { return node.nodeType === 1 && node.hasAttribute("data-fill"); }

  function toModel(state, node, off) {
    var root = state.el, last = state.blocks.length - 1;
    if (node === root) return off > last ? { b: last, o: size(state.blocks[last]) } : { b: off, o: 0 };
    var el = node;
    while (el && el.parentNode !== root) el = el.parentNode;
    if (!el) return null;
    var b = Array.prototype.indexOf.call(root.childNodes, el);
    if (b < 0 || b > last || isRaw(state.blocks[b])) return { b: Math.max(0, Math.min(b, last)), o: 0 };
    var n = 0, done = false;
    (function walk(x) {
      if (done) return;
      if (x === node) {
        if (x.nodeType === 3) n += off;
        else for (var i = 0; i < off && i < x.childNodes.length; i++) walk(x.childNodes[i]);
        done = true;
      } else if (x.nodeType === 3) n += x.data.length;
      else if (x.tagName === "BR") n += filler(x) ? 0 : 1;
      else Array.prototype.forEach.call(x.childNodes, walk);
    })(el);
    return { b: b, o: Math.min(n, size(state.blocks[b])) };
  }

  function toPage(state, p) {
    var el = state.el.childNodes[p.b];
    if (isRaw(state.blocks[p.b])) return [state.el, p.b];
    var walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT), n = 0, x;
    while ((x = walker.nextNode())) {
      if (x.nodeType === 3) {
        if (p.o <= n + x.data.length) return [x, p.o - n];
        n += x.data.length;
      } else if (x.tagName === "BR") {
        if (p.o === n) return [x.parentNode, Array.prototype.indexOf.call(x.parentNode.childNodes, x)];
        if (!filler(x)) n++;
      }
    }
    return [el, el.childNodes.length];
  }

  function showSel(state) {
    if (document.activeElement !== state.el) return;
    var a = toPage(state, state.sel.a), f = toPage(state, state.sel.f);
    getSelection().setBaseAndExtent(a[0], a[1], f[0], f[1]);
    var caret = state.el.childNodes[state.sel.f.b]; // the cursor stays in the visible part
    if (caret) {
      var box = state.el.getBoundingClientRect(), range = document.createRange();
      range.setStart(f[0], f[1]);
      var r = range.getClientRects()[0] || caret.getBoundingClientRect();
      if (r.bottom > box.bottom - 6) state.el.scrollTop += r.bottom - box.bottom + 10;
      else if (r.top < box.top + 6) state.el.scrollTop -= box.top - r.top + 10;
    }
    paint(state);
  }

  function readSel(state) {
    var s = getSelection();
    if (!s.anchorNode || !state.el.contains(s.anchorNode) || !state.el.contains(s.focusNode)) return;
    var a = toModel(state, s.anchorNode, s.anchorOffset), f = toModel(state, s.focusNode, s.focusOffset);
    if (!a || !f) return;
    var was = state.sel;
    if (was.a.b !== a.b || was.a.o !== a.o || was.f.b !== f.b || was.f.o !== f.o) {
      state.pending = null;
      state.last = "";
    }
    state.sel = { a: a, f: f };
  }

  // Pressed buttons show what applies at the cursor position.
  function paint(state) {
    var frame = state.el.closest("[data-sf-markdown]"), focused = document.activeElement === state.el;
    var ends = ordered(state.sel), block = state.blocks[ends[0].b], m = focused ? marksHere(state) : 0;
    frame.querySelectorAll("[data-sf-md]").forEach(function (button) {
      var op = button.getAttribute("data-sf-md");
      var set = focused && ((bits[op] ? !!(m & bits[op]) : op === "heading" ? isHead(block) : block.k === listOf[op]) || op === "code" && isCode(block) || op === "link" && !!linkAt(state));
      button.setAttribute("aria-pressed", set ? "true" : "false");
    });
    Array.prototype.forEach.call(state.el.childNodes, function (el, i) {
      if (!el._b || !isRaw(el._b)) return;
      el.classList.toggle("sf-rich-picked", focused && ends[0].b <= i && i <= ends[1].b);
    });
  }

  // --- changes ---

  // Tidying after every change. A list level cannot jump by two, and items that were next to each other stay next to
  // each other; a heading has one line, code has no marks, and below the last frame and code block one can always write.
  function tidy(blocks) {
    var open = []; // levels of the open lists before the fix
    var out = blocks.map(function (b) {
      if (isHead(b) && b.t.some(function (c) { return c[0] === "\n"; })) return changed(b, { t: oneLine(b.t) });
      if (isCode(b) && b.t.some(function (c) { return c[1] || c[2]; })) return changed(b, { t: chars(textOf(b)) });
      if (!isList(b)) { open = []; return b; }
      while (open.length && open[open.length - 1] >= b.d) open.pop();
      var d = open.length;
      open.push(b.d);
      return d === b.d ? b : changed(b, { d: d });
    });
    var last = out[out.length - 1];
    if (!last || isRaw(last) || isCode(last)) out.push(fresh());
    return out;
  }
  function oneLine(t) { return t.map(function (c) { return c[0] === "\n" ? [" ", c[1], c[2]] : c; }); }

  // The reason why nothing happened; it disappears at the next move.
  function say(state, why) {
    var hint = state.el.closest("[data-sf-markdown]").querySelector(".sf-rich-hint");
    if (hint) hint.textContent = why ? hint.getAttribute("data-" + why) : "";
  }

  // Pasting reports only that content was lost or numbers changed; a lost typeface and colour are visible anyway.
  function sayLost(state, lost) {
    var hint = state.el.closest("[data-sf-markdown]").querySelector(".sf-rich-hint");
    function word(name) { return hint.getAttribute("data-" + name); }
    var what = ["images", "comments"].filter(function (k) { return lost[k]; }).map(function (k) { return word(k) + " (" + lost[k] + ")"; });
    if (hint) hint.textContent = [what.length ? word("dropped") + " " + what.join(", ") + "." : "", lost.numbers ? word("numbers") : ""].join(" ").trim();
  }

  function commit(state, blocks, sel, kind) {
    var now = Date.now();
    if (!(kind && kind === state.last && now - state.time < 1000)) {
      state.back.push({ blocks: state.blocks, sel: state.sel });
      if (state.back.length > 300) state.back.shift();
    }
    state.ahead = [];
    state.last = kind || "";
    state.time = now;
    show(state, tidy(blocks), sel);
  }

  function show(state, blocks, sel) {
    say(state);
    state.blocks = blocks;
    state.sel = sel;
    state.pending = null;
    state.unsent = true;
    render(state);
    showSel(state);
    state.el.removeAttribute("data-sf-kept");
    state.el.dispatchEvent(new Event("input", { bubbles: true }));
  }

  function undo(state, from, to) {
    var step = from.pop();
    if (!step) return;
    to.push({ blocks: state.blocks, sel: state.sel });
    state.last = "";
    show(state, step.blocks, step.sel);
  }

  // Cuts out a piece; the block at the start stays and takes over the rest of the last one.
  function cut(blocks, from, to) {
    var first = blocks[from.b], last = blocks[to.b], out = copy(blocks), left;
    var tail = isRaw(last) ? [] : last.t.slice(to.o);
    if (isRaw(first)) left = isRaw(last) ? fresh() : changed(last, { t: tail });
    else left = changed(first, { t: first.t.slice(0, from.o).concat(tail) });
    out.splice(from.b, to.b - from.b + 1, left);
    return { blocks: out, b: from.b, o: isRaw(first) ? 0 : from.o };
  }

  // The marks the next typed character will get.
  function marksHere(state) {
    if (state.pending !== null) return state.pending;
    var ends = ordered(state.sel), t = state.blocks[ends[0].b].t, o = ends[0].o;
    if (isCode(state.blocks[ends[0].b]) && ends[0].b === ends[1].b) return 0;
    if (!collapsed(state.sel)) {
      var all = -1;
      each(state, function (c) { if (/\S/.test(c[0])) all &= c[1]; });
      return all === -1 ? 0 : all;
    }
    return o > 0 ? t[o - 1][1] : t.length ? t[0][1] & ~CODE : 0;
  }

  // Each character of the selection; the function may return a new one.
  function each(state, fn) {
    var ends = ordered(state.sel);
    return state.blocks.map(function (b, i) {
      if (i < ends[0].b || i > ends[1].b || isRaw(b) || isCode(b)) return b;
      var from = i === ends[0].b ? ends[0].o : 0, to = i === ends[1].b ? ends[1].o : b.t.length;
      var t = b.t.map(function (c, j) { return j >= from && j < to ? fn(c) || c : c; });
      return t.some(function (c, j) { return c !== b.t[j]; }) ? changed(b, { t: t }) : b;
    });
  }

  function insert(state, text, kind) {
    var ends = ordered(state.sel), b = state.blocks[ends[0].b], o = ends[0].o, m, a = "";
    if (collapsed(state.sel) && isRaw(b)) { // typing on a selected piece starts a paragraph under it
      var more = copy(state.blocks);
      more.splice(ends[0].b + 1, 0, fresh("p", chars(text)));
      return commit(state, more, at(ends[0].b + 1, text.length));
    }
    if (collapsed(state.sel) || isRaw(b)) {
      m = marksHere(state);
      if (o > 0 && b.t[o] && b.t[o - 1][2] === b.t[o][2]) a = b.t[o][2]; // inside a link
    } else {
      m = state.pending !== null ? state.pending : b.t[o] ? b.t[o][1] : 0;
      a = b.t[o] ? b.t[o][2] : "";
    }
    var r = cut(state.blocks, ends[0], ends[1]), into = r.blocks[r.b], t = copy(into.t);
    t.splice.apply(t, [r.o, 0].concat(chars(text, m, a)));
    r.blocks[r.b] = changed(into, { t: t });
    var pending = state.pending;
    commit(state, r.blocks, at(r.b, r.o + text.length), kind);
    if (pending !== null) state.last = "";
    if (text === " ") shorthand(state);
  }

  // "- ", "1. ", "[] " and "# " at the start of a paragraph work like a button; Undo restores what was typed.
  function shorthand(state) {
    var p = state.sel.f, b = state.blocks[p.b];
    if (b.k !== "p") return;
    var m = /^(?:([-*])|(1)([.)])|(\[ ?\])|(#{1,3})) $/.exec(textOf(b).slice(0, p.o));
    if (!m) return;
    var blocks = copy(state.blocks), by = { t: b.t.slice(p.o) };
    by.k = m[1] ? "ul" : m[2] ? "ol" : m[4] ? "task" : "h" + m[5].length;
    if (m[3]) by.c = m[3];
    blocks[p.b] = changed(b, by);
    commit(state, blocks, at(p.b, 0));
  }

  function enter(state) {
    var ends = ordered(state.sel), r = cut(state.blocks, ends[0], ends[1]), b = r.blocks[r.b];
    if (collapsed(state.sel) && isRaw(state.blocks[ends[0].b])) {
      r.blocks = copy(state.blocks);
      r.blocks.splice(r.b + 1, 0, fresh());
      return commit(state, r.blocks, at(r.b + 1, 0));
    }
    if (isCode(b)) {
      var text = textOf(b), from = text.lastIndexOf("\n", r.o - 1) + 1, line = text.slice(from, r.o);
      if (from > 0 && r.o === text.length && !line.trim()) { // an empty last line: leaving the block
        r.blocks.splice(r.b, 1, changed(b, { t: b.t.slice(0, from - 1) }), fresh());
        return commit(state, r.blocks, at(r.b + 1, 0));
      }
      return insert(state, "\n" + /^[ \t]*/.exec(line)[0]); // the next line starts with the same indent
    }
    var fence = b.k === "p" && collapsed(state.sel) && r.o === b.t.length && /^```([^`\s]*)$/.exec(textOf(b));
    if (fence) {
      r.blocks[r.b] = Object.assign(fresh("code"), { f: fence[1] });
      return commit(state, r.blocks, at(r.b, 0));
    }
    if (isList(b) && !b.t.length) { // an empty item moves back one level, and at the first level it ends the list
      r.blocks[r.b] = b.d ? changed(b, { d: b.d - 1 }) : fresh();
      return commit(state, r.blocks, at(r.b, 0));
    }
    var head = b.t.slice(0, r.o), tail = b.t.slice(r.o), next;
    if (isList(b)) next = { k: b.k, d: b.d, l: b.l, c: b.c, t: tail };
    else next = fresh(isHead(b) && tail.length ? b.k : "p", tail);
    if (isHead(b) && !head.length && tail.length) { // a plain paragraph appears before the heading
      r.blocks.splice(r.b, 0, fresh());
      return commit(state, r.blocks, at(r.b + 1, 0));
    }
    r.blocks.splice(r.b, 1, changed(b, { t: head }), next);
    commit(state, r.blocks, at(r.b + 1, 0));
  }

  function erase(state, forward, e) {
    var sel = state.sel, ends = ordered(sel), blocks = copy(state.blocks), i = ends[0].b, b = blocks[i];
    if (!collapsed(sel)) {
      var r = cut(blocks, ends[0], ends[1]);
      return commit(state, r.blocks, at(r.b, r.o));
    }
    if (isRaw(b)) {
      blocks.splice(i, 1);
      if (!blocks.length) blocks.push(fresh());
      i = Math.min(i, blocks.length - 1);
      return commit(state, blocks, at(i, 0));
    }
    var edge = forward ? ends[0].o === b.t.length : ends[0].o === 0;
    if (!edge) {
      var from = ends[0], to = ends[0], range = e && e.getTargetRanges && e.getTargetRanges()[0];
      if (range) {
        from = toModel(state, range.startContainer, range.startOffset) || from;
        to = toModel(state, range.endContainer, range.endOffset) || to;
      }
      if (from.b !== i) from = { b: i, o: 0 }; // a word and a line end at the edge of the block
      if (to.b !== i) to = { b: i, o: b.t.length };
      if (from.o === to.o) { if (forward) to = { b: i, o: to.o + 1 }; else from = { b: i, o: from.o - 1 }; }
      var c = cut(blocks, from, to);
      return commit(state, c.blocks, at(c.b, c.o), "erase");
    }
    if (!forward && isCode(b)) {
      var lines = linesOf(b);
      blocks.splice.apply(blocks, [i, 1].concat(lines));
      return commit(state, blocks, at(i, 0));
    }
    if (!forward && (isList(b) || isHead(b))) {
      blocks[i] = isList(b) && b.d ? changed(b, { d: b.d - 1 }) : changed(b, { k: "p", d: 0, x: false });
      return commit(state, blocks, at(i, 0));
    }
    var j = forward ? i + 1 : i - 1, other = blocks[j];
    if (!other) return;
    if (isRaw(other)) { // an untouchable piece is selected first; only the second press deletes it
      pick(state, j);
      return;
    }
    var one = cut(blocks, { b: Math.min(i, j), o: size(blocks[Math.min(i, j)]) }, { b: Math.max(i, j), o: 0 });
    commit(state, one.blocks, at(one.b, one.o));
  }

  function pick(state, i) {
    state.sel = at(i, 0);
    showSel(state);
    say(state, "framed");
  }

  // The lines of a code block as paragraphs.
  function linesOf(b) {
    var out = textOf(b).split("\n").filter(function (line) { return line.trim(); }).map(function (line) { return fresh("p", chars(line.trim())); });
    return out.length ? out : [fresh()];
  }

  // The blocks covered by the selection; a selection up to the start of the next block does not cover that block.
  function span(state) {
    var ends = ordered(state.sel), last = ends[1].b;
    if (last > ends[0].b && ends[1].o === 0) last--;
    return { from: ends[0].b, to: last, blocks: state.blocks.slice(ends[0].b, last + 1) };
  }

  // The button „Kod” ("Code"): in one line a mark, in several lines one block, and in a block a return to paragraphs.
  function code(state) {
    var at_ = span(state), ends = ordered(state.sel), b = at_.blocks[0], more, blocks = copy(state.blocks);
    if (at_.blocks.some(isRaw)) return say(state, "untouched");
    if (at_.blocks.every(isCode)) {
      more = Array.prototype.concat.apply([], at_.blocks.map(linesOf));
    } else {
      var one = at_.blocks.length === 1, empty = one && !b.t.length && !isList(b);
      var part = one ? textOf(b).slice(ends[0].o, ends[1].b === ends[0].b ? ends[1].o : b.t.length) : "";
      if (one && !empty && part.indexOf("\n") < 0) return mark(state, CODE);
      more = [fresh("code", chars(at_.blocks.map(textOf).join("\n")))];
    }
    blocks.splice.apply(blocks, [at_.from, at_.blocks.length].concat(more));
    var end = { b: at_.from + more.length - 1, o: more[more.length - 1].t.length };
    commit(state, blocks, { a: { b: at_.from, o: 0 }, f: end });
  }

  function letter(c) { return !!c && /[\p{L}\p{N}_]/u.test(c[0]); }

  function mark(state, bit) {
    var sel = state.sel, b = state.blocks[sel.f.b], o = sel.f.o;
    if (collapsed(sel)) {
      if (isRaw(b)) return say(state, "framed");
      if (isCode(b)) return say(state, "in-code");
      if (state.pending !== null || !letter(b.t[o - 1]) || !letter(b.t[o])) {
        state.pending = marksHere(state) ^ bit; // applies to what will be typed
        return paint(state);
      }
      var from = o, to = o;
      while (letter(b.t[from - 1])) from--;
      while (letter(b.t[to])) to++;
      state.sel = { a: { b: sel.f.b, o: from }, f: { b: sel.f.b, o: to } };
    }
    var plain = span(state).blocks;
    if (plain.every(isRaw)) return say(state, "untouched");
    if (plain.every(function (x) { return isRaw(x) || isCode(x); })) return say(state, "in-code");
    var has = !!(marksHere(state) & bit);
    var blocks = each(state, function (c) { return c[0] === "\n" ? c : [c[0], has ? c[1] & ~bit : c[1] | bit, c[2]]; });
    var done = state.sel;
    state.sel = sel;
    commit(state, blocks, collapsed(sel) ? sel : done);
  }

  function kindTo(state, op) {
    var part = span(state);
    if (part.blocks.every(isRaw)) return say(state, part.blocks.length === 1 && collapsed(state.sel) ? "framed" : "untouched");
    var all = copy(state.blocks), sel = state.sel, from = part.from, last = part.to;
    if (part.blocks.some(isCode)) { // code lines become separate paragraphs, and those become items
      var more = Array.prototype.concat.apply([], part.blocks.map(function (b) { return isCode(b) ? linesOf(b) : [b]; }));
      all.splice.apply(all, [from, part.blocks.length].concat(more));
      last = from + more.length - 1;
      sel = { a: { b: from, o: 0 }, f: { b: last, o: size(all[last]) } };
    }
    var mine = all.slice(from, last + 1).filter(function (b) { return !isRaw(b); });
    var k = listOf[op], first = mine[0], above = all[from - 1];
    if (op === "heading") k = first.k === "h2" ? "h3" : isHead(first) ? "p" : "h2";
    else if (mine.every(function (b) { return b.k === k; })) k = "p";
    var blocks = all.map(function (b, i) {
      if (i < from || i > last || isRaw(b)) return b;
      var by = { k: k, x: false, d: listOf[op] && k !== "p" && isList(b) ? b.d : 0, n: 0, c: "" };
      if (listOf[op] && k !== "p") {
        if (above && isList(above) && (above.k === "ol") === (k === "ol")) { by.c = above.c; by.l = above.l; }
      } else by.l = false;
      return changed(b, by);
    });
    commit(state, blocks, sel);
  }

  // Indents an item together with what is under it. Returns false when there is nothing to change.
  function indent(state, step) {
    var ends = ordered(state.sel), i = ends[0].b, last = ends[1].b, b = state.blocks[i];
    if (!isList(b)) return false;
    var above = state.blocks[i - 1];
    if (step < 0 ? b.d === 0 : !above || !isList(above) || above.d < b.d || b.d >= 8) return false;
    while (state.blocks[last + 1] && isList(state.blocks[last + 1]) && state.blocks[last + 1].d > state.blocks[ends[1].b].d) last++;
    commit(state, state.blocks.map(function (x, j) {
      return j < i || j > last || !isList(x) ? x : changed(x, { d: Math.max(0, Math.min(8, x.d + step)), n: 0 });
    }), state.sel);
    return true;
  }

  // Tab in code: an indent at the cursor or of whole selected lines, the same as in the rest of the block.
  function indentCode(state, back) {
    var ends = ordered(state.sel), i = ends[0].b, b = state.blocks[i], text = textOf(b), step = /^\t/m.test(text) ? "\t" : "  ";
    if (!back && collapsed(state.sel)) return insert(state, step);
    var from = text.lastIndexOf("\n", ends[0].o - 1) + 1, to = ends[1].o, first = 0, sum = 0;
    var out = text.slice(from, to).split("\n").map(function (line, n) {
      var gone = /^(?:\t| {1,2})/.exec(back && n === 0 ? text.slice(from) : line);
      var by = back ? -(gone ? gone[0].length : 0) : step.length;
      if (n === 0) first = by;
      sum += by;
      return back ? line.slice(-by) : step + line;
    }).join("\n");
    if (!sum) return;
    if (back && to - from < -first) { out = ""; to = from - first; sum = 0; } // the cursor stands within the indent
    var blocks = copy(state.blocks), end = sum ? to + sum : from;
    blocks[i] = changed(b, { t: chars(text.slice(0, from) + out + text.slice(to)) });
    commit(state, blocks, { a: { b: i, o: Math.max(from, ends[0].o + first) }, f: { b: i, o: Math.max(from, end) } });
  }

  function act(state, op) {
    if (state.el.hasAttribute("disabled")) return;
    if (document.activeElement !== state.el) { state.el.focus(); showSel(state); }
    say(state);
    if (op === "code") code(state);
    else if (op === "link") openLink(state);
    else if (bits[op]) mark(state, bits[op]);
    else if (op === "heading" || listOf[op]) kindTo(state, op);
  }

  // --- links ---

  // The link the cursor stands in or at the edge of, or the first one in the selection: its bounds and its notation.
  function linkAt(state) {
    var ends = ordered(state.sel), b = state.blocks[ends[0].b], o = ends[0].o, to = ends[1].b === ends[0].b ? ends[1].o : size(b), i;
    if (isRaw(b) || isCode(b)) return null;
    if (o === to) i = b.t[o] && b.t[o][2] ? o : o > 0 && b.t[o - 1][2] ? o - 1 : -1;
    else for (i = o; i < to && !b.t[i][2]; i++);
    if (i < 0 || o !== to && i === to) return null;
    var a = b.t[i][2], from = i;
    while (from > 0 && b.t[from - 1][2] === a) from--;
    while (i < b.t.length && b.t[i][2] === a) i++;
    return { from: from, to: i, a: a };
  }

  // Turns a piece of a block into a link; an empty address removes it. Marks stay when the text did not change.
  function putLink(state, i, from, to, text, a) {
    var b = state.blocks[i], part = b.t.slice(from, to), blocks = copy(state.blocks);
    if (text === part.map(function (c) { return c[0]; }).join("").replace(/\n/g, " ")) part = part.map(function (c) { return [c[0], c[1], c[0] === "\n" ? "" : a]; });
    else part = chars(text, part.length ? part[0][1] & ~CODE : from ? b.t[from - 1][1] & ~CODE : 0, a);
    blocks[i] = changed(b, { t: b.t.slice(0, from).concat(part, b.t.slice(to)) });
    commit(state, blocks, at(i, from + part.length));
  }

  function panelOf(state) {
    var box = state.el.closest("[data-sf-markdown]").querySelector(".sf-rich-link");
    function part(name) { return box.querySelector('[data-sf-link="' + name + '"]'); }
    return { box: box, text: part("text"), address: part("address"), remove: part("remove"), save: part("save"), why: box.querySelector("[data-bad]") };
  }

  function openLink(state) {
    var ends = ordered(state.sel), i = ends[0].b, b = state.blocks[i], from = ends[0].o, to = ends[1].o;
    if (isRaw(b)) return say(state, collapsed(state.sel) ? "framed" : "untouched");
    if (span(state).blocks.length > 1) return say(state, "one-block");
    if (isCode(b)) return say(state, "in-code");
    if (ends[1].b !== i) to = size(b);
    var link = linkAt(state);
    if (link) { from = Math.min(from, link.from); to = Math.max(to, link.to); }
    else if (from === to && letter(b.t[from - 1]) && letter(b.t[from])) {
      while (letter(b.t[from - 1])) from--;
      while (letter(b.t[to])) to++;
    }
    var text = b.t.slice(from, to).map(function (c) { return c[0]; }).join("").replace(/\n/g, " ");
    // A link's notation is the address and, after a space, the title; the title stays.
    var parts = link ? /^(<[^>]*>|\S*)([^]*)$/.exec(link.a) : ["", "", ""], p = panelOf(state);
    state.link = { b: b, from: from, to: to, a: link ? link.a : "", shown: parts[1].replace(/^<|>$/g, ""), title: parts[2] };
    p.text.value = text;
    p.address.value = state.link.shown;
    p.remove.hidden = !link;
    p.why.textContent = "";
    p.address.removeAttribute("aria-invalid");
    p.box.hidden = false;
    place(state, p.box, i, from, to);
    (text ? p.address : p.text).focus();
    if (text) p.address.select();
  }

  // The popup stands below the selection, or above it when the window lacks room. The selection stays visible, though the cursor left it.
  function place(state, box, i, from, to) {
    var a = toPage(state, { b: i, o: from }), f = toPage(state, { b: i, o: to }), range = document.createRange();
    range.setStart(a[0], a[1]);
    range.setEnd(f[0], f[1]);
    var frame = box.parentNode.getBoundingClientRect(), r = range.getClientRects()[0] || state.el.childNodes[i].getBoundingClientRect();
    var bottom = Math.max(r.bottom, range.getBoundingClientRect().bottom), h = box.offsetHeight;
    var under = bottom + 6 + h <= window.innerHeight || r.top - 6 - h < 0;
    box.style.top = (under ? bottom + 6 : r.top - 6 - h) - frame.top - 1 + "px";
    box.style.left = Math.max(4, Math.min(r.left - frame.left, frame.width - box.offsetWidth - 6)) + "px";
    if (window.CSS && CSS.highlights && window.Highlight) CSS.highlights.set("sf-rich-link", new Highlight(range));
  }

  function closeLink(state, back) {
    var p = panelOf(state);
    if (p.box.hidden) return;
    state.link = null;
    p.box.hidden = true;
    if (window.CSS && CSS.highlights) CSS.highlights.delete("sf-rich-link");
    if (back) { state.el.focus(); showSel(state); }
  }

  function saveLink(state, remove) {
    var p = panelOf(state), l = state.link, i = l ? state.blocks.indexOf(l.b) : -1, typed = p.address.value.trim();
    if (i < 0) return closeLink(state, true); // the text changed in the meantime
    var a = remove ? "" : typed === l.shown ? l.a : sform.linkAddress(typed);
    if (!remove && !a) {
      p.why.textContent = p.why.getAttribute("data-bad");
      p.address.setAttribute("aria-invalid", "true");
      return p.address.focus();
    }
    if (a && a !== l.a) a += l.title;
    closeLink(state, true);
    putLink(state, i, l.from, l.to, p.text.value.trim() ? p.text.value : remove ? "" : typed, a);
  }

  function setUpLink(state) {
    var p = panelOf(state), box = p.box;
    if (box._set) return;
    box._set = true;
    // These are not form fields, so the form must not know about them.
    ["input", "change"].forEach(function (type) { box.addEventListener(type, function (e) { e.stopPropagation(); }); });
    box.addEventListener("keydown", function (e) {
      if (e.isComposing) return;
      if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); closeLink(state, true); }
      else if (e.key === "Enter" && e.target.tagName === "INPUT") { e.preventDefault(); e.stopPropagation(); saveLink(state); }
    });
    box.addEventListener("click", function (e) {
      var op = e.target.getAttribute("data-sf-link");
      if (op === "cancel") closeLink(state, true);
      else if (op === "save" || op === "remove") saveLink(state, op === "remove");
    });
  }

  // --- clipboard ---

  function picked(state) {
    var ends = ordered(state.sel);
    return state.blocks.slice(ends[0].b, ends[1].b + 1).map(function (b, i, all) {
      if (isRaw(b)) return b;
      var from = i === 0 ? ends[0].o : 0, to = i === all.length - 1 ? ends[1].o : b.t.length;
      return from === 0 && to === b.t.length && all.length > 1 ? b : changed(b, { t: b.t.slice(from, to) });
    });
  }

  function toClipboard(state, e) {
    var raw = isRaw(state.blocks[state.sel.f.b]);
    if (collapsed(state.sel) && !raw) return false;
    var blocks = picked(state), box = document.createElement("div");
    blocks.forEach(function (b) {
      var el = document.createElement(isHead(b) ? b.k : isCode(b) ? "pre" : "p");
      if (b.r) el = tableOf(b);
      else if (isRaw(b)) el.textContent = b.s;
      else fill(el, b.t);
      box.appendChild(el);
    });
    e.clipboardData.setData("text/plain", blocks.map(function (b) {
      return b.r ? b.r.map(function (row) { return row.map(function (t) { return textOf({ t: t }); }).join("\t"); }).join("\n") : isRaw(b) ? b.s : textOf(b);
    }).join("\n"));
    e.clipboardData.setData("text/html", box.innerHTML);
    e.clipboardData.setData(CLIP, JSON.stringify(blocks.map(toWire)));
    e.preventDefault();
    return true;
  }

  // Own clipboard first, then HTML from another program, finally plain text (Ctrl+Shift+V also comes in this way).
  function pastedBlocks(state, data, lost) {
    try {
      return inPlace(state, JSON.parse(data.getData(CLIP)).map(function (w) {
        var b = fromWire(w);
        if (isRaw(b)) return b.r || state.raws[b.s] ? changed(b, { s: b.s, i: 0 }) : fresh("p", chars(b.s));
        if (!/^(p|h[1-6]|ul|ol|task|code)$/.test(b.k)) b.k = "p";
        b.i = 0; b.s = ""; b.g = ""; b.e = 0;
        return b;
      }));
    } catch (err) { /* clipboard from another program */ }
    var html = data.getData("text/html");
    if (html) {
      var got = sform.readClip(html);
      Object.assign(lost, got.lost);
      if (got.blocks.length || lost.images || lost.comments) return inPlace(state, got.blocks);
    }
    var text = data.getData("text/plain").replace(/\r\n?/g, "\n").replace(/[\x00-\x08\x0b-\x1f]/g, "").replace(/\t/g, " ");
    if (!text) lost.images = Array.prototype.filter.call(data.files || [], function (f) { return /^image\//.test(f.type); }).length;
    var lines = text.split("\n").filter(function (line) { return line.trim(); });
    if (!lines.length && text) lines = [" "];
    return inPlace(state, lines.map(function (line) { return fresh("p", chars(line)); }));
  }

  // Bare text takes the marks at the cursor, paragraphs in a list become items, and a pasted list becomes its sublist.
  function inPlace(state, blocks) {
    var here = state.blocks[ordered(state.sel)[0].b], m = isRaw(here) ? 0 : marksHere(state);
    var text = blocks.every(function (b) { return b.k === "p"; });
    var bare = text && blocks.every(function (b) { return b.t.every(function (c) { return !c[1] && !c[2]; }); });
    return blocks.map(function (b) {
      if (bare && m) b = changed(b, { t: b.t.map(function (c) { return [c[0], m, ""]; }) });
      if (!isList(here)) return b;
      if (text) return { k: here.k, d: here.d, l: here.l, c: here.c, t: b.t };
      return isList(b) ? changed(b, { d: Math.min(8, b.d + here.d), n: 0 }) : b;
    });
  }

  function paste(state, data) {
    var lost = {};
    pasteInto(state, data, lost);
    if (lost.images || lost.comments || lost.numbers) sayLost(state, lost);
  }

  function pasteInto(state, data, lost) {
    var ends = ordered(state.sel);
    if (isCode(state.blocks[ends[0].b])) { // in code, empty lines and indents stay
      var text = data.getData("text/plain").replace(/\r\n?/g, "\n").replace(/[\x00-\x08\x0b-\x1f]/g, "");
      if (text) insert(state, text);
      return;
    }
    // An address pasted over selected text turns it into a link; over a selected address it simply replaces it.
    var url = data.getData("text/plain").trim(), one = state.blocks[ends[0].b];
    if (!collapsed(state.sel) && ends[0].b === ends[1].b && !isRaw(one) && /^(?:https?:\/\/|mailto:)\S+$/i.test(url) && sform.linkAddress(url)) {
      var over = textOf(one).slice(ends[0].o, ends[1].o);
      if (over.trim() && !/^\s*(?:https?:\/\/|www\.|mailto:)\S*\s*$/i.test(over)) return putLink(state, ends[0].b, ends[0].o, ends[1].o, over.replace(/\n/g, " "), sform.linkAddress(url));
    }
    var more = pastedBlocks(state, data, lost);
    if (!more.length) return;
    var r = cut(state.blocks, ends[0], ends[1]), b = r.blocks[r.b];
    if (collapsed(state.sel) && isRaw(state.blocks[ends[0].b])) {
      r.blocks = copy(state.blocks);
      r.blocks.splice(++r.b, 0, b = fresh());
      r.o = 0;
    }
    var first = more[0], last = more[more.length - 1], head = b.t.slice(0, r.o), tail = b.t.slice(r.o);
    var empty = !b.t.length && !isList(b); // an empty paragraph or heading gives way to what is pasted
    if (more.length === 1 && !isRaw(first) && (empty || !isCode(first) || textOf(first).indexOf("\n") < 0)) {
      r.blocks[r.b] = changed(empty ? first : b, { t: head.concat(first.t, tail) });
      return commit(state, r.blocks, at(r.b, r.o + first.t.length));
    }
    var out = [];
    var apart = isRaw(first) || isCode(first) || isList(first) && !isList(b); // a list in the middle of a paragraph starts under it
    if (head.length || isRaw(first) || isCode(first)) {
      if (head.length) out.push(changed(b, { t: apart ? head : head.concat(first.t) }));
      if (apart) out.push(first);
    } else out.push(changed(empty || isList(b) && isList(first) ? first : b, { t: first.t }));
    out = out.concat(more.slice(1, -1));
    if (more.length > 1) out.push(last);
    var end = out.length - 1, o = size(last);
    if (isRaw(last)) { end++; o = 0; } // the cursor goes below the frame
    if (isRaw(last) || isCode(last)) { if (tail.length) out.push(fresh("p", tail)); } else out[end] = changed(last, { t: last.t.concat(tail) });
    r.blocks.splice.apply(r.blocks, [r.b, 1].concat(out));
    commit(state, r.blocks, at(r.b + end, o));
  }

  // --- page events ---

  // Dead-key typing, on-screen keyboards and input method editors change the page themselves; after them the model reads the page.
  function reread(state) {
    var pos = getSelection(), sel = null, blocks = [], nodes = Array.prototype.slice.call(state.el.childNodes);
    function read(el) {
      var t = [], lined = el._b && isCode(el._b);
      (function walk(x, m, a) {
        if (x.nodeType === 3) { t = t.concat(chars((lined ? x.data : x.data.replace(/ /g, " ").replace(/\n/g, " ")), m, a)); return; }
        if (x.nodeType !== 1) return;
        if (x.tagName === "BR") { if (!filler(x) && (x.nextSibling || x.parentNode !== el)) t.push(["\n", 0, ""]); return; }
        tags.forEach(function (p) { if (x.tagName === p[1].toUpperCase()) m |= p[0]; });
        if (x.tagName === "A") a = x.getAttribute("data-a") || "";
        Array.prototype.forEach.call(x.childNodes, function (y) { walk(y, m, a); });
      })(el, 0, "");
      return t;
    }
    var same = nodes.length === state.blocks.length;
    nodes.forEach(function (el) {
      var b = el._b;
      if (b && isRaw(b)) return blocks.push(b);
      var t = read(el);
      blocks.push(b && JSON.stringify(t) === JSON.stringify(b.t) ? b : b ? changed(b, { t: t }) : fresh("p", t));
    });
    if (same && blocks.every(function (b, i) { return b === state.blocks[i]; })) return;
    if (pos.anchorNode && state.el.contains(pos.anchorNode)) {
      var was = state.blocks;
      state.blocks = blocks; // we compute the position on the page as it is now
      sel = { a: toModel(state, pos.anchorNode, pos.anchorOffset), f: toModel(state, pos.focusNode, pos.focusOffset) };
      state.blocks = was;
    }
    commit(state, blocks, sel && sel.a && sel.f ? sel : at(0, 0));
  }

  function beforeInput(state, e) {
    if (e.isComposing || /Composition/.test(e.inputType)) return;
    readSel(state);
    e.preventDefault();
    var type = e.inputType;
    if (type === "insertText" || type === "insertReplacementText") {
      var text = e.data !== null && e.data !== undefined ? e.data : e.dataTransfer ? e.dataTransfer.getData("text/plain") : "";
      var range = type === "insertReplacementText" && e.getTargetRanges && e.getTargetRanges()[0]; // a spelling correction
      if (range) state.sel = { a: toModel(state, range.startContainer, range.startOffset), f: toModel(state, range.endContainer, range.endOffset) };
      if (text) insert(state, text, "type");
    } else if (type === "insertParagraph") enter(state);
    else if (type === "insertLineBreak") {
      if (isHead(state.blocks[ordered(state.sel)[0].b])) enter(state); else insert(state, "\n");
    } else if (type === "deleteByDrag") return;
    else if (/^delete/.test(type)) erase(state, /Forward$/.test(type), e);
    else if (type === "historyUndo") undo(state, state.back, state.ahead);
    else if (type === "historyRedo") undo(state, state.ahead, state.back);
    else if (type === "formatBold") mark(state, BOLD);
    else if (type === "formatItalic") mark(state, ITALIC);
    else if (type === "formatStrikeThrough") mark(state, STRIKE);
  }

  function keyDown(state, e) {
    if (e.isComposing || e.defaultPrevented) return;
    readSel(state);
    if (!/^(?:Shift|Control|Alt|Meta|AltGraph)$/.test(e.key)) say(state);
    var key = e.key.toLowerCase(), ctrl = mac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey;
    if (ctrl && !e.altKey) { // AltGr is Ctrl and Alt together, so this does not apply to Polish letters
      if (key === "z" || key === "y" && !mac) {
        e.preventDefault();
        if (key === "y" || e.shiftKey) undo(state, state.ahead, state.back); else undo(state, state.back, state.ahead);
      } else if (!e.shiftKey && (key === "b" || key === "i")) {
        e.preventDefault();
        mark(state, key === "b" ? BOLD : ITALIC);
      } else if (!e.shiftKey && key === "k") {
        e.preventDefault();
        openLink(state);
      } else if (key === "u") e.preventDefault(); // markdown has no underline
      return;
    }
    var p = state.sel.f, b = state.blocks[p.b];
    if (e.key === "Tab" && !e.altKey && !e.ctrlKey && !e.metaKey) {
      if (isCode(b) && state.sel.a.b === p.b) { e.preventDefault(); return indentCode(state, e.shiftKey); }
      if (indent(state, e.shiftKey ? -1 : 1)) e.preventDefault(); // when there is nothing to indent, Tab goes to the next field
    } else if (e.key === "ArrowRight" && !e.shiftKey && !e.altKey && !ctrl && collapsed(state.sel) && state.pending === null &&
        p.o > 0 && b.t[p.o - 1][1] & CODE && !(b.t[p.o] && b.t[p.o][1] & CODE)) {
      state.pending = 0; // the arrow leaves the code
      paint(state);
      e.preventDefault();
    } else if (isRaw(b) && collapsed(state.sel)) {
      if (e.key === "Backspace" || e.key === "Delete") { e.preventDefault(); erase(state, true); }
      else if (e.key === "Enter") { e.preventDefault(); enter(state); }
      else if (/^Arrow/.test(e.key) && !e.shiftKey) {
        var j = p.b + (/Up|Left/.test(e.key) ? -1 : 1);
        e.preventDefault();
        if (!state.blocks[j]) return;
        if (isRaw(state.blocks[j])) return pick(state, j);
        state.sel = at(j, /Up|Left/.test(e.key) ? size(state.blocks[j]) : 0);
        showSel(state);
      }
    } else if (/^Arrow/.test(e.key) && !e.shiftKey && !e.altKey && !ctrl && collapsed(state.sel)) {
      // An arrow at the edge of a block selects the neighbouring untouchable piece instead of skipping it.
      var up = /Up|Left/.test(e.key), next = state.blocks[p.b + (up ? -1 : 1)];
      if (next && isRaw(next) && (up ? p.o === 0 : p.o === b.t.length)) {
        e.preventDefault();
        pick(state, p.b + (up ? -1 : 1));
      }
    }
  }

  function setUp(el) {
    var raws = {}, boxes = el.querySelectorAll(":scope > .sf-rich-raw"), n = 0;
    var blocks = JSON.parse(el.getAttribute("data-doc")).map(fromWire);
    blocks.forEach(function (b) { if (isRaw(b)) raws[b.s] = boxes[n++].innerHTML; });
    blocks = tidy(blocks);
    var state = { el: el, blocks: blocks, raws: raws, sel: at(0, 0), back: [], ahead: [], pending: null, last: "", time: 0, unsent: false };
    var was = states[el.id];
    if (was && content(was.blocks) === content(blocks)) { // the same text redrawn: the cursor and Undo stay
      ["blocks", "sel", "back", "ahead"].forEach(function (k) { state[k] = was[k]; });
      Object.assign(state.raws, was.raws);
      state.back_to = true;
    }
    states[el.id] = state;
    el._rich = state;
    el.textContent = "";
    el.style.setProperty("--sf-rich-height", Number(el.getAttribute("data-sf-rich")) * 1.5 + 1 + "em");
    el.style.height = "var(--sf-rich-height)";
    // As long as nobody has changed anything, the page does not send the text back (data-sf-kept).
    Object.defineProperty(el, "value", { configurable: true, get: function () {
      return el.hasAttribute("data-sf-kept") ? "" : "\u0001" + JSON.stringify(state.blocks.map(toWire));
    } });
    if (!el.hasAttribute("disabled")) el.contentEditable = "true";
    else el.setAttribute("aria-disabled", "true");
    render(state);
    setUpLink(state);

    el.addEventListener("beforeinput", function (e) { beforeInput(state, e); });
    el.addEventListener("keydown", function (e) { keyDown(state, e); });
    el.addEventListener("compositionend", function () { reread(state); });
    el.addEventListener("copy", function (e) { readSel(state); toClipboard(state, e); });
    el.addEventListener("cut", function (e) {
      readSel(state);
      if (toClipboard(state, e)) erase(state, true);
    });
    el.addEventListener("paste", function (e) { e.preventDefault(); readSel(state); paste(state, e.clipboardData); });
    el.addEventListener("dragstart", function (e) { e.preventDefault(); });
    el.addEventListener("drop", function (e) { e.preventDefault(); });
    el.addEventListener("mousedown", function (e) {
      var block = e.target;
      say(state);
      while (block.parentNode && block.parentNode !== el) block = block.parentNode;
      if (!block._b || e.button) return;
      var i = state.blocks.indexOf(block._b);
      if (isRaw(block._b)) {
        e.preventDefault();
        el.focus();
        pick(state, i);
      } else if (block._b.k === "task" && e.target === block && e.clientX < block.getBoundingClientRect().left + parseFloat(getComputedStyle(block).paddingLeft) * 0.85) {
        e.preventDefault();
        var blocks = copy(state.blocks);
        blocks[i] = changed(block._b, { x: !block._b.x });
        commit(state, blocks, state.sel);
      }
    });
    el.addEventListener("focus", function () {
      if (state.back_to) { state.back_to = false; showSel(state); }
      paint(state);
    });
    el.addEventListener("blur", function () {
      paint(state);
      if (!state.unsent) return;
      state.unsent = false;
      el.dispatchEvent(new Event("change", { bubbles: true }));
    });
  }

  function scan() {
    document.querySelectorAll("[data-sf-rich]").forEach(function (el) { if (!el._rich) setUp(el); });
    return null;
  }

  function stateOf(el) {
    var frame = el.closest && el.closest("[data-sf-markdown]"), area = frame && frame.querySelector("[data-sf-rich]");
    return area && area._rich;
  }

  document.addEventListener("selectionchange", function () {
    var el = document.activeElement, state = el && el._rich;
    if (!state) return;
    readSel(state);
    paint(state);
  });
  // The link popup closes when someone clicks or moves outside it; switching the program window does not close it.
  ["mousedown", "focusin"].forEach(function (type) {
    document.addEventListener(type, function (e) {
      document.querySelectorAll(".sf-rich-link:not([hidden])").forEach(function (box) {
        var state = stateOf(box);
        if (state && e.target instanceof Node && !box.contains(e.target)) closeLink(state);
      });
    });
  });
  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("[data-sf-md],[data-sf-source]");
    if (!button || !sform.form().contains(button)) return;
    if (button.hasAttribute("data-sf-source")) {
      sform.send({ kind: "element", name: button.getAttribute("data-sf-source"), arg: button.getAttribute("aria-pressed") === "true" ? "write" : "source" });
      return;
    }
    var state = stateOf(button);
    if (state) act(state, button.getAttribute("data-sf-md"));
  });

  sform.hooks.applied.push(scan);
  scan();
})();
