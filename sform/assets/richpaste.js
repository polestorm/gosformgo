// Pasting from Word, spreadsheets and web pages (ADR 0027 point 11). Turns HTML from the clipboard into editor blocks. The HTML is only read:
// a document from DOMParser runs no scripts and fetches nothing, and only what the editor draws itself reaches the page.
// What turns into what is agreed with godocxgo: headings deeper than 6 become 6, merged cells leave empty ones.
(function () {
  "use strict";
  var sform = window.sform;
  if (!sform) return;
  var BOLD = 1, ITALIC = 2, STRIKE = 4, CODE = 8, MAX_CELLS = 20000;
  var skipped = /^(?:SCRIPT|STYLE|TITLE|HEAD|META|LINK|XML|NOSCRIPT|TEMPLATE|TEXTAREA|SELECT|BUTTON|IFRAME|OBJECT|SVG|VIDEO|AUDIO|CANVAS)$/;
  var blockTags = /^(?:P|DIV|H[1-6]|UL|OL|LI|DL|DT|DD|BLOCKQUOTE|PRE|SECTION|ARTICLE|HEADER|FOOTER|MAIN|NAV|ASIDE|FIGURE|FIGCAPTION|ADDRESS|DETAILS|SUMMARY|FORM|FIELDSET|HR|CENTER|TR|TD|TH|CAPTION)$/;
  var markTags = { B: BOLD, STRONG: BOLD, I: ITALIC, EM: ITALIC, S: STRIKE, STRIKE: STRIKE, DEL: STRIKE, CODE: CODE, TT: CODE, KBD: CODE, SAMP: CODE };

  // We read the style from the notation, because the browser drops Word properties (mso-…).
  function css(el) {
    var out = {};
    (el.getAttribute("style") || "").split(";").forEach(function (part) {
      var i = part.indexOf(":");
      if (i > 0) out[part.slice(0, i).trim().toLowerCase()] = part.slice(i + 1).trim().toLowerCase();
    });
    return out;
  }

  // An address in a notation that closes neither the link bracket nor a table cell; other protocols stay plain text.
  function address(href) {
    if (!/^\s*(?:https?|mailto):/i.test(href || "") || href.length > 8192) return "";
    try { href = new URL(href.trim()).href; } catch (err) { return ""; }
    return href.replace(/[\s()<>\\|]/g, function (c) { return "%" + c.charCodeAt(0).toString(16).toUpperCase(); }).replace(/&(?=#?\w+;)/g, "&amp;");
  }

  // An address typed by hand: we add a missing https:// and mailto:, and what we do not understand we return as empty.
  sform.linkAddress = function (typed) {
    typed = typed.trim();
    if (/^[^\s@\/:]+@[^\s@\/:]+\.[^\s@\/:]+$/.test(typed)) typed = "mailto:" + typed;
    else {
      var host = /^(?:(localhost|\d+(?:\.\d+){3})|(?:[\p{L}\p{N}_-]+\.)+\p{L}[\p{L}\p{N}-]*)(?::\d+)?(?:[\/?#]|$)/u.exec(typed);
      if (host) typed = (host[1] ? "http://" : "https://") + typed;
    }
    if (/^https?:(?!\/\/[^\s\/]+(?:[\/?#]|$))/i.test(typed) || /^mailto:$/i.test(typed)) return "";
    return address(typed);
  };

  // Spaces as in the browser: several in a row are one. A non-breaking space between letters stays.
  function neat(t) {
    var out = [];
    function blank(c) { return c && (c[0] === " " || c[0] === "\u00a0"); }
    t.forEach(function (c) {
      var last = out[out.length - 1];
      if (blank(c)) {
        if (!last || last[0] === "\n") return;
        if (blank(last)) { last[0] = " "; return; }
      } else if (c[0] === "\n") while (blank(out[out.length - 1])) out.pop();
      out.push(c.slice());
    });
    while (out.length && /\s/.test(out[out.length - 1][0])) out.pop();
    while (out.length && out[0][0] === "\n") out.shift();
    return out;
  }

  // Code lines: each block inside is a separate line (this is how code editors copy).
  function codeText(el) {
    var out = "", due = false;
    function put(s) { if (due) { out += "\n"; due = false; } out += s; }
    (function walk(x) {
      if (x.nodeType === 3) { if (x.data) put(x.data.replace(/\u00a0/g, " ")); return; }
      if (x.nodeType !== 1 || skipped.test(x.tagName)) return;
      if (x.tagName === "BR") return put("\n");
      var own = x !== el && blockTags.test(x.tagName);
      if (own && out && !/\n$/.test(out)) due = true;
      Array.prototype.forEach.call(x.childNodes, walk);
      if (own && !/\n$/.test(out)) due = true;
    })(el);
    return out.replace(/\r\n?/g, "\n").replace(/[\x00-\x08\x0b-\x1f]/g, "").replace(/\n$/, "");
  }

  // The item label in a Word paragraph ("·", "1.", "a)"); the item text itself does not contain it.
  function labelOf(el) {
    var all = el.querySelectorAll("[style]");
    for (var i = 0; i < all.length; i++) if (css(all[i])["mso-list"] === "ignore") return all[i].textContent.replace(/\s+/g, " ").trim();
    return "";
  }

  // Returns the blocks and what could not be carried over: the number of images and comments, and whether list numbers changed.
  sform.readClip = function (html) {
    var lost = { images: 0, comments: 0, numbers: false };
    var doc = new DOMParser().parseFromString(html, "text/html");
    return { blocks: read(doc.body.childNodes, lost), lost: lost };
  };

  function read(nodes, lost) {
    var out = [], cur = null;

    function flush() { cur = null; }
    function start(k) { cur = { k: k, d: 0, t: [] }; out.push(cur); return cur; }
    function into(c) {
      if (!c.item) return cur || start(c.head || "p");
      if (cur !== c.item) { // the next paragraph of the same item
        if (c.item.t.length) c.item.t.push(["\n", 0, ""]);
        cur = c.item;
      }
      return cur;
    }
    function add(c, text, m) {
      var t = into(c).t;
      text.split("").forEach(function (x) { t.push(x === "\n" ? [x, 0, ""] : [x, m, c.a]); });
    }
    function kids(el, c) { Array.prototype.forEach.call(el.childNodes, function (x) { walk(x, c); }); }
    function with_(c, by) { return Object.assign({}, c, by); }

    function walk(x, c) {
      if (x.nodeType === 3) {
        var text = x.data.replace(/[ \t\r\n\f]+/g, " ").replace(/[\x00-\x1f]/g, "");
        if (text && (cur || text.trim())) add(c, text, c.m);
        return;
      }
      if (x.nodeType !== 1 || skipped.test(x.tagName.toUpperCase())) return;
      var tag = x.tagName.toUpperCase(), st = css(x), kind = st["mso-element"] || "";
      if (st.display === "none" || /\ball\b/.test(st["mso-hide"] || "")) return;
      if (kind === "comment-list") {
        x.querySelectorAll("[style]").forEach(function (y) { if (css(y)["mso-element"] === "comment") lost.comments++; });
        return;
      }
      if (/\bMsoCommentReference\b/.test(x.className) || st["mso-special-character"] === "comment" || st["mso-list"] === "ignore") return;
      if (tag === "DEL" && x.hasAttribute("datetime")) return; // tracked change: text deleted by the author
      if (tag === "BR") {
        if (!/Apple-interchange-newline/.test(x.className) && !/always|page/.test(st["page-break-before"] || "") && cur) add(c, "\n", 0);
        return;
      }
      if (tag === "IMG") return image(x, c);
      if (tag === "INPUT") {
        if (/^checkbox$/i.test(x.type) && c.item && !neat(c.item.t).length) { c.item.k = "task"; c.item.x = x.hasAttribute("checked"); }
        return;
      }
      if (tag === "TABLE") return table(x, c);
      var block = blockTags.test(tag);
      if (tag === "PRE" || block && st["white-space"] === "pre") return code(x, c);

      c = with_(c, { m: c.m | (markTags[tag] || 0) });
      var weight = st["font-weight"], slant = st["font-style"];
      if (weight) c.m = /^(?:bold|bolder|[6-9]\d\d)$/.test(weight) ? c.m | BOLD : c.m & ~BOLD;
      if (slant) c.m = /^(?:italic|oblique)/.test(slant) ? c.m | ITALIC : c.m & ~ITALIC;
      if (/line-through/.test((st["text-decoration"] || "") + (st["text-decoration-line"] || ""))) c.m |= STRIKE;
      if (tag === "A" && x.hasAttribute("href")) c.a = address(x.getAttribute("href"));
      if (/Apple-converted-space/.test(x.className)) return cur ? add(c, " ", c.m) : undefined;
      if (!block) return kids(x, c);

      flush();
      var head = /^H([1-6])$/.exec(tag) || /\bMsoHeading([7-9])\b/.exec(x.className);
      if (head && !c.item) c.head = "h" + Math.min(6, head[1]);
      if (tag === "UL" || tag === "OL") c = list(x, c, st);
      else if (tag === "LI") c = item(x, c, st);
      else if (/level\d/.test(st["mso-list"] || "")) c = wordItem(x, c, st);
      kids(x, c);
      flush();
    }

    function list(x, c, st) {
      var first = parseInt(x.getAttribute("start"), 10);
      return with_(c, { item: null, d: c.d + 1, list: { k: x.tagName === "OL" ? "ol" : "ul", n: isNaN(first) ? 1 : first, look: st["list-style-type"] || x.getAttribute("type") || "" } });
    }

    function item(x, c, st) {
      var l = c.list || { k: "ul", n: 1, look: "" }, look = st["list-style-type"] || l.look;
      var level = parseInt(x.getAttribute("data-aria-level") || x.getAttribute("aria-level"), 10);
      var b = { k: l.k, d: level > 0 ? level - 1 : Math.max(0, c.d - 1), t: [] };
      if (l.k === "ol") {
        var value = parseInt(x.getAttribute("value"), 10);
        if (!isNaN(value)) l.n = value;
        b.no = l.n++;
        if (look && !/^(?:decimal|1|inherit|initial)$/.test(look)) lost.numbers = true;
      }
      if (x.getAttribute("role") === "checkbox") { b.k = "task"; b.x = x.getAttribute("aria-checked") === "true"; }
      out.push(b);
      cur = b;
      return with_(c, { item: b, head: "" });
    }

    // Word writes a list item as a paragraph: the level is in the style, and the number or bullet in the text.
    function wordItem(x, c, st) {
      var label = labelOf(x), level = Number(/level(\d+)/.exec(st["mso-list"])[1]);
      if (c.head) { // a heading number belongs to its content
        if (label) start(c.head).label = label + " ";
        return c;
      }
      var exact = /^(\d{1,9})([.)])$/.exec(label), b = { k: "ul", d: Math.max(0, level - 1), t: [] };
      if (exact) { b.k = "ol"; b.no = Number(exact[1]); if (exact[2] === ")") b.c = ")"; }
      else if (/\d/.test(label) || /^\(?[a-z]{1,7}[.)]$/i.test(label)) { b.k = "ol"; lost.numbers = true; }
      out.push(b);
      cur = b;
      return with_(c, { item: b });
    }

    function image(x, c) {
      var alt = (x.getAttribute("alt") || "").trim();
      if (alt && alt.length <= 8 && /^\P{ASCII}+$/u.test(alt) && !/\p{L}/u.test(alt)) return add(c, alt, 0); // a smiley
      if (Number(x.getAttribute("width") || 9) > 1 && Number(x.getAttribute("height") || 9) > 1) lost.images++;
    }

    function code(x, c) {
      var text = codeText(x);
      if (!text.trim()) return;
      if (c.item || text.indexOf("\n") < 0 && x.tagName !== "PRE") { add(c, text, CODE); return; }
      var lang = /\b(?:language|lang)-([\w+#-]+)/.exec(x.className + " " + (x.firstElementChild ? x.firstElementChild.className : ""));
      flush();
      var b = start("code");
      b.f = lang ? lang[1] : "";
      b.t = text.split("").map(function (s) { return [s, 0, ""]; });
      flush();
    }

    function cellText(cell) {
      var t = [];
      read(cell.childNodes, lost).forEach(function (b) {
        if (!b.t) return;
        if (t.length) t.push([" ", 0, ""]);
        if (b.k === "ul" || b.k === "ol") t = t.concat((b.k === "ul" ? "• " : (b.no || 1) + ". ").split("").map(function (s) { return [s, 0, ""]; }));
        t = t.concat(b.t.map(function (s) { return s[0] === "\n" ? [" ", s[1], s[2]] : s; }));
      });
      return t;
    }

    // A merged cell has its content in the first cell, and the others are empty. A table with one cell or with a table inside
    // serves the page for layout, so only its content remains.
    function table(x, c) {
      var rows = Array.prototype.filter.call(x.rows, function (r) { return css(r).display !== "none"; });
      var cells = rows.reduce(function (n, r) { return n + r.cells.length; }, 0);
      if (x.caption) walk(x.caption, c);
      flush();
      if (cells < 2 || x.querySelector("table")) {
        rows.forEach(function (r) { Array.prototype.forEach.call(r.cells, function (cell) { kids(cell, c); flush(); }); });
        return;
      }
      var grid = rows.map(function () { return []; }), width = 0;
      rows.forEach(function (r, i) {
        var j = 0;
        Array.prototype.forEach.call(r.cells, function (cell) {
          while (grid[i][j]) j++;
          var t = cellText(cell);
          for (var down = 0; down < Math.max(1, cell.rowSpan) && i + down < rows.length; down++) {
            for (var right = 0; right < Math.max(1, cell.colSpan); right++) grid[i + down][j + right] = down || right ? [] : t;
          }
        });
      });
      grid = grid.map(function (row) {
        for (var j = 0; j < row.length; j++) row[j] = row[j] || [];
        row.forEach(function (t, j) { if (t.length) width = Math.max(width, j + 1); });
        return row;
      }).filter(function (row) { return row.some(function (t) { return t.length; }); });
      if (!grid.length) return;
      if (grid.length * width > MAX_CELLS) { // a table this large stays text
        grid.forEach(function (row) { out.push({ k: "p", d: 0, t: [].concat.apply([], row.map(function (t) { return t.concat([[" ", 0, ""]]); })) }); });
        return;
      }
      grid = grid.map(function (row) { return row.slice(0, width); });
      grid[0] = grid[0].map(light); // a table header is bold anyway
      out.push({ k: "table", d: 0, t: [], r: grid });
    }

    // Bold over the whole is the look of a heading, not a mark.
    function light(t) {
      return t.every(function (s) { return s[1] & BOLD || /\s/.test(s[0]); }) ? t.map(function (s) { return [s[0], s[1] & ~BOLD, s[2]]; }) : t;
    }

    Array.prototype.forEach.call(nodes, function (x) { walk(x, { m: 0, a: "", d: 0, item: null, head: "", list: null }); });

    var done = [];
    out.forEach(function (b) {
      if (b.k === "table" || b.k === "code") return done.push(b);
      b.t = neat(b.t);
      if (!b.t.length) return;
      if (b.k[0] === "h") b.t = (b.label || "").split("").map(function (s) { return [s, 0, ""]; }).concat(light(b.t));
      if (b.k !== "p") { // in a list item an empty line would end it
        b.t = b.t.filter(function (s, i) { return s[0] !== "\n" || b.t[i - 1][0] !== "\n"; });
        return done.push(b);
      }
      var part = [];
      b.t.concat([["\n"], ["\n"]]).forEach(function (s, i, all) { // two line breaks make a new paragraph
        if (s[0] !== "\n") return part.push(s);
        if (all[i + 1] && all[i + 1][0] === "\n" || i === all.length - 1) {
          if (part.length) done.push({ k: "p", d: 0, t: neat(part) });
          part = [];
        } else if (part.length) part.push(s);
      });
    });

    // The editor numbers items itself: it remembers the first number, and other differences must be reported.
    var counts = [], kinds = [];
    done.forEach(function (b) {
      if (b.k !== "ul" && b.k !== "ol" && b.k !== "task") { counts = []; kinds = []; return; }
      var k = b.k === "ol" ? "ol" : "ul";
      counts.length = kinds.length = Math.min(counts.length, b.d + 1);
      if (kinds[b.d] === k) counts[b.d]++;
      else { counts[b.d] = b.no > 0 ? b.no : 1; if (counts[b.d] > 1) b.n = counts[b.d]; }
      kinds[b.d] = k;
      if (k === "ol" && b.no !== undefined && b.no !== counts[b.d]) lost.numbers = true;
    });
    return done;
  }
})();
