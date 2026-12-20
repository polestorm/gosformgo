// Narzędzia pola (ADR 0048): copy kopiuje całą wartość do schowka i niczego nie wysyła; clear opróżnia pole
// i zgłasza zmianę jak użytkownik, który skasował tekst (zdarzenia input i change), po czym zostawia kursor w polu.
(function () {
  function field(box) { return box.querySelector("input, textarea"); }
  function mark(box) {
    var f = field(box);
    if (f) box.toggleAttribute("data-sf-empty", f.value === "");
  }
  document.addEventListener("input", function (e) {
    var box = e.target.closest && e.target.closest(".sf-field-tools-box");
    if (box) mark(box);
  });
  // Przycisk nie zabiera fokusu polu: kursor zostaje tam, gdzie był.
  document.addEventListener("mousedown", function (e) {
    if (e.target.closest && e.target.closest("[data-sf-field-tool]")) e.preventDefault();
  });
  document.addEventListener("click", function (e) {
    var b = e.target.closest && e.target.closest("[data-sf-field-tool]");
    if (!b) return;
    var box = b.closest(".sf-field-tools-box"), f = box && field(box);
    if (!f || f.disabled) return;
    e.preventDefault();
    if (b.getAttribute("data-sf-field-tool") === "copy") {
      var clip = navigator.clipboard, done = function () {
        b.classList.add("sf-copied");
        setTimeout(function () { b.classList.remove("sf-copied"); }, 1500);
      };
      if (clip && clip.writeText) {
        clip.writeText(f.value).then(done, function () { f.focus(); f.select(); });
      } else {
        f.focus();
        f.select(); // bez schowka (np. http z innej maszyny) wartość stoi zaznaczona do skopiowania skrótem
      }
      return;
    }
    if (f.readOnly) return;
    f.value = "";
    f.dispatchEvent(new Event("input", { bubbles: true }));
    f.dispatchEvent(new Event("change", { bubbles: true }));
    f.focus();
  });
})();
