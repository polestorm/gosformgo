// StormForm: the script of a page connected to the program. It draws nothing itself: it collects the values, sends
// the event and inserts the HTML the program sent. The look and content of controls are made only in Go.
(function () {
  "use strict";
  document.documentElement.removeAttribute("data-sf-noscript"); // the script runs: the bar about a blocked script disappears
  var form = document.querySelector("form[data-sform]");
  if (!form || !form.hasAttribute("data-token")) return;

  var token = form.getAttribute("data-token");
  var version = Number(form.getAttribute("data-version"));
  var status = document.querySelector(".sf-status");
  var queue = Promise.resolve(); // events go one after another
  var pending = 0;
  var busyTimer = null;
  var typingTimers = {};
  // Hooks for element scripts: values adds values to what is sent, applied may point to
  // the element that should get the cursor after the program response.
  var hooks = { values: [], applied: [], done: [] };

  // A list with check boxes: the value is the list of checked items, one per line.
  function chosen(key) {
    var out = [];
    form.querySelectorAll("[data-sf-multi]").forEach(function (el) {
      if (el.getAttribute("data-sf-value") === key && el.checked) out.push(el.value);
    });
    return out.join("\n");
  }

  function current(el) {
    var holder = el.closest("[data-sf-text]"); // the control shows something other than what it means, or builds the value from several fields
    if (holder) return holder.getAttribute("data-sf-text");
    if (el.hasAttribute("data-sf-multi")) return chosen(el.getAttribute("data-sf-value"));
    return el.type === "checkbox" ? el.checked : el.value;
  }

  // The current values of all controls. They go with every event, so the procedure in the program
  // sees the same as the user.
  function values() {
    var out = {};
    form.querySelectorAll("[data-sf-value]").forEach(function (el) {
      var key = el.getAttribute("data-sf-value");
      if (el.type === "radio" && !el.closest("[data-sf-text]")) {
        if (el.checked) out[key] = el.value;
        else if (!(key in out)) out[key] = "";
      } else if (el.hasAttribute("data-sf-kept") && el.value === "") {
        // The program keeps a value the page does not show; an empty field does not mean "clear".
      } else {
        out[key] = current(el);
      }
    });
    hooks.values.forEach(function (fn) { fn(out, form); });
    return out;
  }

  // The same form loaded later in another window takes over the work; this window shows a message
  // and a button to go back. Windows of the same browser learn of it at once.
  var view = document.documentElement.getAttribute("data-sf-view") || "";
  var notice = document.querySelector(".sf-notice");
  function showNotice(text, label, action) {
    if (!notice) return;
    notice.textContent = text + " ";
    var b = document.createElement("button");
    b.type = "button";
    b.className = "sf-button";
    b.textContent = label;
    b.addEventListener("click", action);
    notice.appendChild(b);
    notice.hidden = false;
  }
  function takenOver() {
    var f = document.querySelector(".sf-form");
    if (f) f.inert = true;
    if (notice) showNotice(notice.getAttribute("data-other"), notice.getAttribute("data-use"), function () { location.reload(); });
  }
  if (window.BroadcastChannel && view) {
    var channel = new BroadcastChannel("sform");
    channel.postMessage({ path: location.pathname, view: Number(view) });
    channel.onmessage = function (e) {
      if (e.data && e.data.path === location.pathname && e.data.view > Number(view)) takenOver();
    };
  }

  function showStatus(text, isError) {
    status.textContent = text;
    status.classList.toggle("sf-status-error", !!isError);
    status.hidden = false;
  }

  // file: a file chosen by the user; it goes with the event, in the same request.
  // post sends a request outside the event queue (e.g. a request to interrupt a running procedure).
  function post(path) {
    return fetch(path, { method: "POST", headers: { "X-Sform-Token": token } });
  }

  // During a long event the page asks the program whether the procedure has shown something on the way (progress).
  var liveTimer = null;
  var liveSeq = 0;
  function pollLive() {
    fetch("live?seq=" + liveSeq, { headers: { "X-Sform-Token": token } })
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (resp) {
        if (!resp || pending === 0) return; // the event response takes precedence over the intermediate state
        liveSeq = resp.seq;
        (resp.nodes || []).forEach(function (patch) {
          var el = form.querySelector('[data-sf-node="' + patch.key + '"]');
          if (el) el.outerHTML = patch.html;
        });
      })
      .catch(function () { /* the next poll will try again */ });
  }

  // Between pressing and releasing the mouse button the response waits: an element replaced or moved in that time
  // would not get the click (e.g. leaving a field with an error straight onto a button: the message disappears and
  // everything below moves up). In a list and in a grid it waits a little longer, because it may be the start of a double click.
  var held = Promise.resolve();
  document.addEventListener("pointerdown", function (e) {
    var twice = e.target.closest && e.target.closest("[role=listbox],tr");
    held = new Promise(function (release) {
      function up() { setTimeout(release, twice ? 300 : 0); }
      document.addEventListener("pointerup", up, { once: true });
      document.addEventListener("pointercancel", up, { once: true });
      setTimeout(release, 2000);
    });
  }, true);

  // send returns a promise of the program response (empty when the event failed).
  function send(event, button, file) {
    return queue = queue.then(function () {
      var sent = values();
      pending++;
      if (button) button.disabled = true; // only the button that started the action
      if (!busyTimer) {
        // The indicator only after a moment, so that nothing flickers with quick responses.
        busyTimer = setTimeout(function () {
          showStatus(status.getAttribute("data-busy"));
          if (!liveTimer) liveTimer = setInterval(pollLive, 300);
        }, 250);
      }
      var payload = JSON.stringify({ version: version, values: sent, event: event });
      var headers = { "X-Sform-Token": token, "X-Sform-View": view };
      var body = payload;
      if (file) {
        body = new FormData();
        body.append("event", payload);
        body.append("file", file, file.name);
      } else {
        headers["Content-Type"] = "application/json";
      }
      return fetch("event", { method: "POST", headers: headers, body: body })
        .then(function (r) {
          if (!r.ok) throw new Error("HTTP " + r.status);
          return r.json();
        })
        .then(function (resp) { return held.then(function () { return resp; }); })
        .then(function (resp) {
          if (button && button.isConnected) button.disabled = false;
          status.hidden = true;
          apply(resp, sent);
          return resp;
        })
        .catch(function (err) {
          if (button && button.isConnected) button.disabled = false;
          showStatus(status.getAttribute("data-error") + " (" + err.message + ")", true);
        })
        .finally(function () {
          pending--;
          hooks.done.forEach(function (fn) { fn(); });
          if (pending === 0) {
            clearTimeout(busyTimer);
            busyTimer = null;
            clearInterval(liveTimer);
            liveTimer = null;
            if (!status.classList.contains("sf-status-error")) status.hidden = true;
          }
        });
    });
  }

  var quitted = false; // after the application is closed the page no longer accepts program responses

  function closedNotice(c) {
    document.title = c.title;
    var form = document.createElement("div"), h = document.createElement("h1"), p = document.createElement("p");
    form.className = "sf-form";
    h.className = "sf-title";
    h.textContent = c.title;
    p.className = "sf-note";
    p.textContent = c.text;
    form.append(h, p);
    document.body.className = "sf-page sf-modal";
    document.body.replaceChildren(form);
  }

  function apply(resp, sent) {
    if (quitted) return;
    if (resp.stale) {
      takenOver();
      return;
    }
    if (resp.close) {
      quitted = true;
      // App.QuitCloses: the application is closed, so is the window. When the browser does not allow closing it, the page
      // says so instead of the form, with no way back (the program may stop running in a moment).
      window.close();
      setTimeout(function () { closedNotice(resp.close); }, 300);
      return;
    }
    if (resp.go) {
      // The program opened or closed a form: the page goes to its address.
      // App.QuitCloses: no new history entry, because the page can later close a window with one entry.
      if (document.documentElement.hasAttribute("data-sf-replace")) location.replace(resp.go);
      else location.assign(resp.go);
      return;
    }
    version = resp.version;
    var active = document.activeElement;
    var activeId = active && active.id;
    var selection = null;
    try {
      if (active && typeof active.selectionStart === "number") selection = [active.selectionStart, active.selectionEnd];
    } catch (e) { /* fields without text selection */ }

    if (resp.form) {
      form.outerHTML = resp.form;
      form = document.querySelector("form[data-sform]");
    }
    (resp.nodes || []).forEach(function (patch) {
      var el = form.querySelector('[data-sf-node="' + patch.key + '"]');
      if (!el) return;
      // The user managed to type something in this field after the event was sent: their text takes precedence,
      // and the field will get a fresh state at the next event.
      var a = document.activeElement;
      // A field whose value the page did not send (the program keeps it) has nothing to protect.
      var k = a && a.getAttribute && a.getAttribute("data-sf-value");
      if (k && k in sent && el.contains(a) && String(current(a)) !== String(sent[k])) return;
      el.outerHTML = patch.html;
    });
    (resp.hidden || []).forEach(function (patch) {
      form.querySelectorAll('[data-sf-vis="' + patch.key + '"]').forEach(function (el) {
        el.hidden = patch.hidden;
        el.toggleAttribute("data-sf-off", !!patch.off);
      });
    });

    var moved = null;
    hooks.applied.forEach(function (fn) { moved = fn(form, sent) || moved; });
    if (moved) {
      moved.focus();
      if (moved.select) moved.select();
    } else if (activeId && (!document.activeElement || document.activeElement.id !== activeId)) {
      // Replacing an element takes its focus away; focus returns to where it was.
      var again = document.getElementById(activeId);
      if (again && !again.disabled && !again.closest("[hidden]")) {
        again.focus();
        if (selection) { try { again.setSelectionRange(selection[0], selection[1]); } catch (e) { /* as above */ } }
      }
    }
    focusOn(resp.focus);
    if (resp.error) showStatus(resp.error, true);
  }

  // The cursor in the control pointed to by the form or the program. A collapsed group and a tab it stands in
  // open; a hidden or disabled control does not get the cursor.
  function focusOn(key) {
    // A page in an inactive frame (the preview beside the editor) does not take the cursor from whoever is typing beside it.
    if (window.frameElement && window.frameElement.inert) return;
    var node = key && form.querySelector('[data-sf-node="' + key + '"]');
    if (!node) return;
    for (var up = node.parentElement; up && up !== form; up = up.parentElement) {
      if (up.tagName === "DETAILS") up.open = true;
      if (up.classList.contains("sf-tab-panel")) up.previousElementSibling.previousElementSibling.checked = true;
    }
    var usable = function (selector) {
      return Array.prototype.filter.call(node.querySelectorAll(selector), function (el) {
        return !el.disabled && el.getClientRects().length > 0 && getComputedStyle(el).visibility !== "hidden";
      });
    };
    var all = usable("[aria-invalid=true]"); // the field to correct first
    if (!all.length) all = usable("[data-sf-value],[role=combobox],[tabindex='0']");
    if (!all.length) all = usable("input,button");
    var to = all.filter(function (el) { return el.type === "radio" && el.checked; })[0] || all[0];
    if (node.matches("button:not([disabled])")) to = node;
    if (!to) return;
    to.focus();
    if (to.select) to.select();
  }

  function updateMode(el) {
    return el.getAttribute("data-update") || form.getAttribute("data-update") || "commit";
  }

  // commit: the value goes after it is committed (Enter, leaving the field, choosing from a list, checking).
  document.addEventListener("change", function (e) {
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-value");
    if (!key || !form.contains(e.target)) return;
    clearTimeout(typingTimers[key]);
    send({ kind: "change", name: key });
  });

  // typing: the value goes while typing, with a short delay.
  document.addEventListener("input", function (e) {
    // The user touched a field whose value the program keeps: from now on what they typed counts.
    if (e.target.removeAttribute) e.target.removeAttribute("data-sf-kept");
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-value");
    if (!key || !form.contains(e.target) || updateMode(e.target) !== "typing") return;
    clearTimeout(typingTimers[key]);
    typingTimers[key] = setTimeout(function () { send({ kind: "change", name: key, arg: "typing" }); }, 200);
  });

  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("button[data-sf-button]");
    if (!button || !form.contains(button)) return;
    send({ kind: "click", name: button.getAttribute("data-sf-button") }, button);
  });

  // A button inside an element that handles its own event (links, lifecycle transitions): data-sf-act
  // is the element key, data-sf-arg the event content.
  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("button[data-sf-act]");
    if (!button || !form.contains(button) || button.disabled) return;
    send({ kind: "element", name: button.getAttribute("data-sf-act"), arg: button.getAttribute("data-sf-arg") || "" }, button);
  });

  // An element made of several fields (measurements): data-sf-collect gathers the data-sf-part fields into one JSON value
  // in data-sf-text before the core reads it (capture phase). Every further such element uses the same.
  ["input", "change"].forEach(function (type) {
    document.addEventListener(type, function (e) {
      var box = e.target.closest && e.target.closest("[data-sf-collect]");
      if (!box) return;
      var out = {};
      box.querySelectorAll("[data-sf-part]").forEach(function (el) { out[el.getAttribute("data-sf-part")] = el.value; });
      box.setAttribute("data-sf-text", JSON.stringify(out));
    }, true);
  });

  // Common events (ADR 0045): click, enter, exit and hover go only to the elements the
  // program listens to; the form carries their list in data-sf-on (key → events).
  var listenText = null, listenMap = {};
  function listening(key, kind) {
    var text = form.getAttribute("data-sf-on") || "";
    if (text !== listenText) {
      listenText = text;
      try { listenMap = text ? JSON.parse(text) : {}; } catch (err) { listenMap = {}; }
    }
    return !!(listenMap[key] && listenMap[key].indexOf(kind) >= 0);
  }
  // keysOf gives the keys of the elements el stands in, from the nearest.
  function keysOf(el) {
    var keys = [];
    for (var up = el && el.closest && el.closest("[data-sf-node],[data-sf-vis]"); up && form.contains(up);
         up = up.parentElement && up.parentElement.closest("[data-sf-node],[data-sf-vis]")) {
      var key = up.getAttribute("data-sf-node") || up.getAttribute("data-sf-vis");
      if (keys.indexOf(key) < 0) keys.push(key);
    }
    return keys;
  }
  function nearest(el, kind) {
    return keysOf(el).filter(function (key) { return listening(key, kind); })[0] || null;
  }

  // Enter and exit count relative to the last control with the cursor in the form, as in Delphi: going to
  // another window or clicking the background is not an exit, and replacing an element after a program response is
  // neither an exit nor an enter. First the exits from the nearest, then the enters from the farthest.
  var focusKeys = [];
  document.addEventListener("focusin", function (e) {
    if (!form.contains(e.target)) return;
    var now = keysOf(e.target);
    focusKeys.filter(function (key) { return now.indexOf(key) < 0 && listening(key, "exit"); })
      .forEach(function (key) { send({ kind: "exit", name: key }); });
    now.filter(function (key) { return focusKeys.indexOf(key) < 0 && listening(key, "enter"); }).reverse()
      .forEach(function (key) { send({ kind: "enter", name: key }); });
    focusKeys = now;
  });

  document.addEventListener("click", function (e) {
    if (!form.contains(e.target) || (e.target.closest && e.target.closest("button[data-sf-button]"))) return;
    if (e.target.tagName === "LABEL" && e.target.control) return; // the click will reach the field in a moment
    var key = nearest(e.target, "click");
    if (key) send({ kind: "click", name: key });
  });

  // Hover: the mouse resting on an element for half a second, once per mouse entry.
  var hoverKey = null, hoverTimer = null;
  document.addEventListener("mouseover", function (e) {
    var key = form.contains(e.target) ? nearest(e.target, "hover") : null;
    if (key === hoverKey) return;
    clearTimeout(hoverTimer);
    hoverKey = key;
    if (key) hoverTimer = setTimeout(function () { send({ kind: "hover", name: key }); }, 500);
  });

  // Enter in a field triggers the default button, Esc the cancel button, as in a program window.
  document.addEventListener("keydown", function (e) {
    // An element that handled the key itself (suggestion list, row in editing) reports this with preventDefault.
    // Esc works also without focus in the form (right after the window opens, after a click on the background), as in a program window.
    var loose = e.target === document.body || e.target === document.documentElement;
    if (e.defaultPrevented || !(form.contains(e.target) || (loose && e.key === "Escape"))) return;
    var selector = null;
    if (e.key === "Escape") {
      selector = "button[data-cancel]";
    } else if (e.key === "Enter" && e.target.tagName === "INPUT" &&
               ["checkbox", "radio", "button"].indexOf(e.target.type) < 0) {
      selector = "button[data-default]";
    }
    if (!selector) return;
    // A button in a hidden container (a wizard step that is not current) does not count.
    var button = Array.prototype.find.call(form.querySelectorAll(selector + ":not([disabled]):not([hidden])"),
      function (b) { return !b.closest("[hidden]"); });
    if (!button) return;
    e.preventDefault();
    if (button.hasAttribute("data-sf-act")) { // an element's button (wizard): the element's event
      send({ kind: "element", name: button.getAttribute("data-sf-act"), arg: button.getAttribute("data-sf-arg") || "" }, button);
      return;
    }
    send({ kind: "click", name: button.getAttribute("data-sf-button") }, button);
  });

  // Copying a container as text (ADR 0035 point 13). The program builds the text from the values the page sends
  // with the request; it reaches the clipboard still within this click (a promise in ClipboardItem), because the browser
  // allows writing to the clipboard only in response to a gesture. Without a clipboard (e.g. plain http from another
  // machine) the text stands selected in a popup, to be copied with a shortcut.
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-copy]");
    if (!b) return;
    e.preventDefault(); // in the header of a collapsible group the click does not collapse it
    e.stopPropagation();
    var rem = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
    var width = Math.max(20, Math.min(120, Math.round(b.parentElement.getBoundingClientRect().width / (rem / 2))));
    var text = send({ kind: "copy", name: b.getAttribute("data-sf-copy"), arg: String(width) }).then(function (resp) {
      if (!resp || typeof resp.text !== "string" || !resp.text) throw new Error("no text");
      return resp.text;
    });
    function done() {
      b.classList.add("sf-copied");
      b.title = b.getAttribute("data-done");
      showStatus(b.getAttribute("data-done"));
      setTimeout(function () {
        b.classList.remove("sf-copied");
        status.hidden = true;
      }, 1500);
    }
    function fallback() { text.then(showCopy, function () { /* send has already shown the error */ }); }
    function showCopy(t) {
      var dialog = document.createElement("dialog"), area = document.createElement("textarea"), close = document.createElement("button");
      dialog.className = "sf-copy-dialog";
      area.readOnly = true;
      area.value = t;
      area.rows = Math.min(t.split("\n").length, 30);
      area.setAttribute("aria-label", b.getAttribute("data-select"));
      close.type = "button";
      close.className = "sf-button";
      close.textContent = b.getAttribute("data-close");
      close.addEventListener("click", function () { dialog.close(); });
      dialog.addEventListener("close", function () { dialog.remove(); b.focus(); });
      dialog.append(document.createTextNode(b.getAttribute("data-select")), area, close);
      document.body.appendChild(dialog);
      dialog.showModal();
      area.focus();
      area.select();
    }
    var clip = navigator.clipboard;
    if (clip && clip.write && window.ClipboardItem) {
      var item = new ClipboardItem({ "text/plain": text.then(function (t) { return new Blob([t], { type: "text/plain" }); }) });
      clip.write([item]).then(done, fallback);
    } else if (clip && clip.writeText) {
      text.then(function (t) { return clip.writeText(t); }).then(done, fallback);
    } else {
      fallback();
    }
  }, true);

  // The page was opened during a procedure: it shows the intermediate state and asks for the final one (the response
  // comes when the procedure ends; until then pollLive shows the progress).
  if (document.documentElement.hasAttribute("data-sf-sync")) send({ kind: "sync", name: "" });

  focusOn(document.documentElement.getAttribute("data-sf-focus"));

  window.sform = { form: function () { return form; }, send: send, post: post, hooks: hooks, notice: showNotice };
})();
