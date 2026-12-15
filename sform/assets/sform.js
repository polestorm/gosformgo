// StormForm: skrypt strony połączonej z programem. Nie rysuje niczego sam: zbiera wartości, wysyła
// zdarzenie i wstawia HTML, który przysłał program. Wygląd i treść kontrolek powstają tylko w Go.
(function () {
  "use strict";
  var form = document.querySelector("form[data-sform]");
  if (!form || !form.hasAttribute("data-token")) return;

  var token = form.getAttribute("data-token");
  var version = Number(form.getAttribute("data-version"));
  var status = document.querySelector(".sf-status");
  var queue = Promise.resolve(); // zdarzenia idą po kolei
  var pending = 0;
  var busyTimer = null;
  var typingTimers = {};

  function current(el) {
    return el.type === "checkbox" ? el.checked : el.value;
  }

  // Bieżące wartości wszystkich kontrolek. Idą z każdym zdarzeniem, więc procedura w programie
  // widzi to samo, co użytkownik.
  function values() {
    var out = {};
    form.querySelectorAll("[data-sf-value]").forEach(function (el) {
      var key = el.getAttribute("data-sf-value");
      if (el.type === "radio") {
        if (el.checked) out[key] = el.value;
        else if (!(key in out)) out[key] = "";
      } else {
        out[key] = current(el);
      }
    });
    form.querySelectorAll("[data-sf-table]").forEach(function (el) {
      out[el.getAttribute("data-sf-table")] = Number(el.getAttribute("data-sf-selected"));
    });
    return out;
  }

  function showStatus(text, isError) {
    status.textContent = text;
    status.classList.toggle("sf-status-error", !!isError);
    status.hidden = false;
  }

  function send(event, button) {
    queue = queue.then(function () {
      var sent = values();
      pending++;
      if (button) button.disabled = true; // tylko przycisk, który uruchomił akcję
      if (!busyTimer) {
        // Wskaźnik dopiero po chwili, żeby przy szybkich odpowiedziach nic nie migało.
        busyTimer = setTimeout(function () { showStatus(status.getAttribute("data-busy")); }, 250);
      }
      return fetch("event", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Sform-Token": token },
        body: JSON.stringify({ version: version, values: sent, event: event })
      })
        .then(function (r) {
          if (!r.ok) throw new Error("HTTP " + r.status);
          return r.json();
        })
        .then(function (resp) {
          if (button && button.isConnected) button.disabled = false;
          status.hidden = true;
          apply(resp, sent);
        })
        .catch(function (err) {
          if (button && button.isConnected) button.disabled = false;
          showStatus(status.getAttribute("data-error") + " (" + err.message + ")", true);
        })
        .finally(function () {
          pending--;
          if (pending === 0) {
            clearTimeout(busyTimer);
            busyTimer = null;
            if (!status.classList.contains("sf-status-error")) status.hidden = true;
          }
        });
    });
  }

  function apply(resp, sent) {
    version = resp.version;
    var active = document.activeElement;
    var activeId = active && active.id;
    var selection = null;
    try {
      if (active && typeof active.selectionStart === "number") selection = [active.selectionStart, active.selectionEnd];
    } catch (e) { /* pola bez zaznaczenia tekstu */ }

    if (resp.form) {
      form.outerHTML = resp.form;
      form = document.querySelector("form[data-sform]");
    }
    (resp.nodes || []).forEach(function (patch) {
      var el = form.querySelector('[data-sf-node="' + patch.key + '"]');
      if (!el) return;
      // Użytkownik zdążył coś dopisać w tym polu po wysłaniu zdarzenia: jego tekst ma pierwszeństwo,
      // a pole dostanie świeży stan przy następnym zdarzeniu.
      var a = document.activeElement;
      if (a && el.contains(a) && a.hasAttribute("data-sf-value") &&
          String(current(a)) !== String(sent[a.getAttribute("data-sf-value")])) return;
      el.outerHTML = patch.html;
    });
    (resp.hidden || []).forEach(function (patch) {
      form.querySelectorAll('[data-sf-vis="' + patch.key + '"]').forEach(function (el) { el.hidden = patch.hidden; });
    });

    // Program wskazał inny wiersz tabeli, niż miała strona (np. po „Dodaj pozycję”): kursor idzie
    // do pierwszej komórki tego wiersza, którą da się edytować.
    var moved = null;
    form.querySelectorAll("[data-sf-table]").forEach(function (table) {
      var key = table.getAttribute("data-sf-table");
      var row = table.getAttribute("data-sf-selected");
      if (key in sent && String(sent[key]) !== row && row !== "-1") {
        moved = table.querySelector('tr[data-sf-row="' + row + '"] [data-sf-value]:not([disabled]):not([readonly])') || moved;
      }
    });
    if (moved) {
      moved.focus();
      if (moved.select) moved.select();
    } else if (activeId && (!document.activeElement || document.activeElement.id !== activeId)) {
      // Podmiana elementu zabiera mu fokus; wraca tam, gdzie był.
      var again = document.getElementById(activeId);
      if (again && !again.disabled && !again.closest("[hidden]")) {
        again.focus();
        if (selection) { try { again.setSelectionRange(selection[0], selection[1]); } catch (e) { /* jak wyżej */ } }
      }
    }
    if (resp.error) showStatus(resp.error, true);
  }

  function updateMode(el) {
    return el.getAttribute("data-update") || form.getAttribute("data-update") || "commit";
  }

  // commit: wartość idzie po zatwierdzeniu (Enter, opuszczenie pola, wybór z listy, zaznaczenie).
  document.addEventListener("change", function (e) {
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-value");
    if (!key || !form.contains(e.target)) return;
    clearTimeout(typingTimers[key]);
    send({ kind: "change", name: key });
  });

  // typing: wartość idzie w trakcie pisania, z krótkim opóźnieniem.
  document.addEventListener("input", function (e) {
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-value");
    if (!key || !form.contains(e.target) || updateMode(e.target) !== "typing") return;
    clearTimeout(typingTimers[key]);
    typingTimers[key] = setTimeout(function () { send({ kind: "change", name: key }); }, 200);
  });

  // Wiersz tabeli, w którym jest użytkownik. Strona zaznacza go od razu, program dowiaduje się
  // zdarzeniem (od wskazanego wiersza może zależeć np. dostępność przycisku „Usuń”).
  function selectRow(target) {
    var tr = target.closest && target.closest("tr[data-sf-row]");
    var table = tr && tr.closest("[data-sf-table]");
    if (!table || !form.contains(table)) return;
    var row = tr.getAttribute("data-sf-row");
    if (table.getAttribute("data-sf-selected") === row) return;
    table.querySelectorAll("tr.sf-selected").forEach(function (el) { el.classList.remove("sf-selected"); });
    tr.classList.add("sf-selected");
    table.setAttribute("data-sf-selected", row);
    send({ kind: "select", name: table.getAttribute("data-sf-table") });
  }
  document.addEventListener("focusin", function (e) { selectRow(e.target); });

  document.addEventListener("click", function (e) {
    selectRow(e.target);
    var button = e.target.closest && e.target.closest("button[data-sf-button]");
    if (!button || !form.contains(button)) return;
    send({ kind: "click", name: button.getAttribute("data-sf-button") }, button);
  });

  // Enter w polu uruchamia przycisk domyślny, Esc przycisk anulowania, jak w oknie programu.
  document.addEventListener("keydown", function (e) {
    if (!form.contains(e.target)) return;
    var selector = null;
    if (e.key === "Escape") {
      selector = "button[data-cancel]";
    } else if (e.key === "Enter" && e.target.tagName === "INPUT" &&
               ["checkbox", "radio", "button"].indexOf(e.target.type) < 0) {
      selector = "button[data-default]";
    }
    if (!selector) return;
    var button = form.querySelector(selector + ":not([disabled]):not([hidden])");
    if (!button) return;
    e.preventDefault();
    send({ kind: "click", name: button.getAttribute("data-sf-button") }, button);
  });
})();
