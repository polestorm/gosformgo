// StormForm: skrypt strony połączonej z programem. Nie rysuje niczego sam: zbiera wartości, wysyła
// zdarzenie i wstawia HTML, który przysłał program. Wygląd i treść kontrolek powstają tylko w Go.
(function () {
  "use strict";
  document.documentElement.removeAttribute("data-sf-noscript"); // skrypt działa: pasek o zablokowanym skrypcie znika
  var form = document.querySelector("form[data-sform]");
  if (!form || !form.hasAttribute("data-token")) return;

  var token = form.getAttribute("data-token");
  var version = Number(form.getAttribute("data-version"));
  var status = document.querySelector(".sf-status");
  var queue = Promise.resolve(); // zdarzenia idą po kolei
  var pending = 0;
  var busyTimer = null;
  var typingTimers = {};
  // Punkty zaczepienia dla skryptów elementów: values dokłada wartości do wysyłki, applied może wskazać
  // element, który po odpowiedzi programu ma dostać kursor.
  var hooks = { values: [], applied: [], done: [] };

  // Lista z polami wyboru: wartością jest lista zaznaczonych pozycji, po jednej w wierszu.
  function chosen(key) {
    var out = [];
    form.querySelectorAll("[data-sf-multi]").forEach(function (el) {
      if (el.getAttribute("data-sf-value") === key && el.checked) out.push(el.value);
    });
    return out.join("\n");
  }

  function current(el) {
    var holder = el.closest("[data-sf-text]"); // kontrolka pokazuje co innego, niż znaczy, albo składa wartość z kilku pól
    if (holder) return holder.getAttribute("data-sf-text");
    if (el.hasAttribute("data-sf-multi")) return chosen(el.getAttribute("data-sf-value"));
    return el.type === "checkbox" ? el.checked : el.value;
  }

  // Bieżące wartości wszystkich kontrolek. Idą z każdym zdarzeniem, więc procedura w programie
  // widzi to samo, co użytkownik.
  function values() {
    var out = {};
    form.querySelectorAll("[data-sf-value]").forEach(function (el) {
      var key = el.getAttribute("data-sf-value");
      if (el.type === "radio" && !el.closest("[data-sf-text]")) {
        if (el.checked) out[key] = el.value;
        else if (!(key in out)) out[key] = "";
      } else if (el.hasAttribute("data-sf-kept") && el.value === "") {
        // Program trzyma wartość, której strona nie pokazuje; puste pole nie znaczy „wyczyść”.
      } else {
        out[key] = current(el);
      }
    });
    hooks.values.forEach(function (fn) { fn(out, form); });
    return out;
  }

  // Ten sam formularz załadowany później w innym oknie przejmuje pracę; to okno pokazuje komunikat
  // i przycisk powrotu. Okna tej samej przeglądarki dowiadują się o tym od razu.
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

  // file: plik wybrany przez użytkownika; idzie razem ze zdarzeniem, w tym samym żądaniu.
  // post wysyła żądanie poza kolejką zdarzeń (np. prośbę o przerwanie trwającej procedury).
  function post(path) {
    return fetch(path, { method: "POST", headers: { "X-Sform-Token": token } });
  }

  // W trakcie długiego zdarzenia strona pyta program, czy procedura pokazała coś po drodze (postęp).
  var liveTimer = null;
  var liveSeq = 0;
  function pollLive() {
    fetch("live?seq=" + liveSeq, { headers: { "X-Sform-Token": token } })
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (resp) {
        if (!resp || pending === 0) return; // odpowiedź zdarzenia ma pierwszeństwo przed stanem pośrednim
        liveSeq = resp.seq;
        (resp.nodes || []).forEach(function (patch) {
          var el = form.querySelector('[data-sf-node="' + patch.key + '"]');
          if (el) el.outerHTML = patch.html;
        });
      })
      .catch(function () { /* następne pytanie spróbuje ponownie */ });
  }

  // Między naciśnięciem a puszczeniem przycisku myszy odpowiedź czeka: podmieniony albo przesunięty w tym czasie
  // element nie dostałby kliknięcia (np. wyjście z pola z błędem prosto na przycisk: komunikat znika i wszystko
  // pod nim idzie w górę). Na liście i w tabeli czeka chwilę dłużej, bo może to być początek dwukliku.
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

  // send zwraca obietnicę odpowiedzi programu (pustej, gdy zdarzenie zawiodło).
  function send(event, button, file) {
    return queue = queue.then(function () {
      var sent = values();
      pending++;
      if (button) button.disabled = true; // tylko przycisk, który uruchomił akcję
      if (!busyTimer) {
        // Wskaźnik dopiero po chwili, żeby przy szybkich odpowiedziach nic nie migało.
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

  var quitted = false; // po zamknięciu aplikacji strona nie przyjmuje już odpowiedzi programu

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
      // App.QuitCloses: aplikacja zamknięta, okno też. Gdy przeglądarka nie pozwoli go zamknąć, strona mówi to
      // zamiast formularza, bez drogi powrotu (program za chwilę może już nie działać).
      window.close();
      setTimeout(function () { closedNotice(resp.close); }, 300);
      return;
    }
    if (resp.go) {
      // Program otworzył albo zamknął formularz: strona przechodzi pod jego adres.
      // App.QuitCloses: bez nowego wpisu w historii, bo okno z jednym wpisem strona może potem zamknąć.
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
      // Pole, którego wartości strona nie wysłała (program trzyma ją u siebie), nie ma czego chronić.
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
      // Podmiana elementu zabiera mu fokus; wraca tam, gdzie był.
      var again = document.getElementById(activeId);
      if (again && !again.disabled && !again.closest("[hidden]")) {
        again.focus();
        if (selection) { try { again.setSelectionRange(selection[0], selection[1]); } catch (e) { /* jak wyżej */ } }
      }
    }
    focusOn(resp.focus);
    if (resp.error) showStatus(resp.error, true);
  }

  // Kursor w kontrolce wskazanej przez formularz albo program. Zwinięta grupa i zakładka, w których stoi,
  // otwierają się; ukryta albo wyłączona kontrolka kursora nie dostaje.
  function focusOn(key) {
    // Strona w wyłączonej ramce (podgląd obok edytora) nie zabiera kursora temu, kto pisze obok.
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
    var all = usable("[aria-invalid=true]"); // najpierw pole do poprawy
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

  // commit: wartość idzie po zatwierdzeniu (Enter, opuszczenie pola, wybór z listy, zaznaczenie).
  document.addEventListener("change", function (e) {
    var key = e.target.getAttribute && e.target.getAttribute("data-sf-value");
    if (!key || !form.contains(e.target)) return;
    clearTimeout(typingTimers[key]);
    send({ kind: "change", name: key });
  });

  // typing: wartość idzie w trakcie pisania, z krótkim opóźnieniem.
  document.addEventListener("input", function (e) {
    // Użytkownik ruszył pole z wartością trzymaną przez program: od teraz liczy się to, co wpisał.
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

  // Przycisk wewnątrz elementu, który sam obsługuje swoje zdarzenie (powiązania, przejścia obiegu): data-sf-act
  // to klucz elementu, data-sf-arg treść zdarzenia.
  document.addEventListener("click", function (e) {
    var button = e.target.closest && e.target.closest("button[data-sf-act]");
    if (!button || !form.contains(button) || button.disabled) return;
    send({ kind: "element", name: button.getAttribute("data-sf-act"), arg: button.getAttribute("data-sf-arg") || "" }, button);
  });

  // Element złożony z kilku pól (pomiary): data-sf-collect zbiera pola data-sf-part w jedną wartość JSON
  // w data-sf-text, zanim rdzeń ją odczyta (faza przechwytywania). Każdy następny taki element używa tego samego.
  ["input", "change"].forEach(function (type) {
    document.addEventListener(type, function (e) {
      var box = e.target.closest && e.target.closest("[data-sf-collect]");
      if (!box) return;
      var out = {};
      box.querySelectorAll("[data-sf-part]").forEach(function (el) { out[el.getAttribute("data-sf-part")] = el.value; });
      box.setAttribute("data-sf-text", JSON.stringify(out));
    }, true);
  });

  // Zdarzenia wspólne (ADR 0045): kliknięcie, wejście, wyjście i najechanie idą tylko do elementów, których
  // program słucha; ich listę formularz niesie w data-sf-on (klucz → zdarzenia).
  var listenText = null, listenMap = {};
  function listening(key, kind) {
    var text = form.getAttribute("data-sf-on") || "";
    if (text !== listenText) {
      listenText = text;
      try { listenMap = text ? JSON.parse(text) : {}; } catch (err) { listenMap = {}; }
    }
    return !!(listenMap[key] && listenMap[key].indexOf(kind) >= 0);
  }
  // keysOf podaje klucze elementów, w których stoi el, od najbliższego.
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

  // Wejście i wyjście liczą się względem ostatniej kontrolki z kursorem w formularzu, jak w Delphi: przejście do
  // innego okna albo kliknięcie w tło nie jest wyjściem, a podmiana elementu po odpowiedzi programu nie jest
  // ani wyjściem, ani wejściem. Najpierw wyjścia od najbliższego, potem wejścia od najdalszego.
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
    if (e.target.tagName === "LABEL" && e.target.control) return; // kliknięcie przejdzie zaraz do pola
    var key = nearest(e.target, "click");
    if (key) send({ kind: "click", name: key });
  });

  // Najechanie: mysz zatrzymana na elemencie przez pół sekundy, raz na każde wejście myszy.
  var hoverKey = null, hoverTimer = null;
  document.addEventListener("mouseover", function (e) {
    var key = form.contains(e.target) ? nearest(e.target, "hover") : null;
    if (key === hoverKey) return;
    clearTimeout(hoverTimer);
    hoverKey = key;
    if (key) hoverTimer = setTimeout(function () { send({ kind: "hover", name: key }); }, 500);
  });

  // Enter w polu uruchamia przycisk domyślny, Esc przycisk anulowania, jak w oknie programu.
  document.addEventListener("keydown", function (e) {
    // Element, który sam obsłużył klawisz (lista podpowiedzi, wiersz w edycji), zgłasza to przez preventDefault.
    // Esc działa też bez fokusu w formularzu (zaraz po otwarciu okna, po kliknięciu w tło), jak w oknie programu.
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
    // Przycisk w ukrytym kontenerze (krok kreatora, który nie jest bieżący) się nie liczy.
    var button = Array.prototype.find.call(form.querySelectorAll(selector + ":not([disabled]):not([hidden])"),
      function (b) { return !b.closest("[hidden]"); });
    if (!button) return;
    e.preventDefault();
    if (button.hasAttribute("data-sf-act")) { // przycisk elementu (kreator): zdarzenie elementu
      send({ kind: "element", name: button.getAttribute("data-sf-act"), arg: button.getAttribute("data-sf-arg") || "" }, button);
      return;
    }
    send({ kind: "click", name: button.getAttribute("data-sf-button") }, button);
  });

  // Kopiowanie kontenera jako tekst (ADR 0035 pkt 13). Tekst składa program z wartościami, które strona wysyła
  // razem z prośbą; do schowka trafia jeszcze w tym kliknięciu (obietnica w ClipboardItem), bo przeglądarka
  // pozwala pisać do schowka tylko w odpowiedzi na gest. Bez schowka (np. zwykłe http z innej maszyny) tekst
  // stoi zaznaczony w okienku do skopiowania skrótem.
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-copy]");
    if (!b) return;
    e.preventDefault(); // w nagłówku zwijanej grupy kliknięcie jej nie zwija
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
    function fallback() { text.then(showCopy, function () { /* błąd pokazał już send */ }); }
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

  // Stronę otwarto w trakcie procedury: pokazuje stan pośredni i prosi o końcowy (odpowiedź przyjdzie,
  // gdy procedura się skończy; do tego czasu postęp pokazuje pollLive).
  if (document.documentElement.hasAttribute("data-sf-sync")) send({ kind: "sync", name: "" });

  focusOn(document.documentElement.getAttribute("data-sf-focus"));

  window.sform = { form: function () { return form; }, send: send, post: post, hooks: hooks, notice: showNotice };
})();
