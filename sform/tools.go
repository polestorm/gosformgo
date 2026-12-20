package sform

import (
	_ "embed"
	"strings"
)

// Narzędzia pola (ADR 0048): tools="copy clear" daje użytkownikowi czynności na wartości pola, które wykonuje
// sama biblioteka. copy kopiuje całą wartość do schowka bez zaznaczania i niczego nie wysyła; clear opróżnia pole
// jak skasowanie tekstu przez użytkownika, więc program dostaje zwykłą zmianę (onchange działa jak zawsze).
// Atrybut dziedziczą kontenery i formularz (down), więc wystarczy go napisać raz na <form>. Plik mówi, co
// użytkownik może zrobić; jak to wygląda (ikony w polu, widoczne przy wskazaniu albo fokusie), decyduje odbiorca.

//go:embed assets/tools.css
var toolsCSS string

//go:embed assets/tools.js
var toolsJS string

// toolsAttr to atrybut tools; wartość dziedziczona w dół, więc ta sama dla każdego elementu, który go przyjmuje.
var toolsAttr = down(names("copy", "clear"))

// fieldTools mówi, które narzędzia pole naprawdę dostaje: wyłączone nie dostaje żadnego, tylko do odczytu nie
// czyści, a hasła nie wolno skopiować ani wyczyścić (strona nie zna jego wartości).
func (r *renderer) fieldTools(ct control) (canCopy, canClear bool) {
	if r.live == nil || !ct.enabled || r.lit(ct.n, "secret") == "true" {
		return false, false
	}
	words := strings.Fields(r.lit(ct.n, "tools"))
	has := func(w string) bool {
		for _, x := range words {
			if x == w {
				return true
			}
		}
		return false
	}
	return has("copy"), has("clear") && !ct.readonly
}

// withTools rysuje pole przez draw, a gdy pole ma narzędzia, otacza je pudełkiem z przyciskami przy prawej
// krawędzi; mówi, czy otoczyło (pudełko kończy się już nowym wierszem). Przyciski nie są przystankami klawisza Tab: przechodzenie między polami zostaje takie samo, a ta sama
// czynność z klawiatury to zaznaczenie i skrót (Ctrl+A, Ctrl+C, Delete).
func (r *renderer) withTools(ct control, draw func()) bool {
	canCopy, canClear := r.fieldTools(ct)
	if !canCopy && !canClear {
		draw()
		return false
	}
	r.tag("span", a("class", "sf-field-tools-box"), on("data-sf-empty", ct.value == ""))
	draw()
	r.tag("span", a("class", "sf-field-tools"))
	tool := func(name, label, icon string) {
		r.tag("button", a("type", "button"), a("class", "sf-field-tool"), a("tabindex", "-1"), a("data-sf-field-tool", name),
			a("title", label), a("aria-label", label), when(name == "copy", a("data-done", r.message("copied"))))
		r.icon(icon)
		r.end("button")
	}
	if canCopy {
		tool("copy", r.message("copy-value"), "copy")
	}
	if canClear {
		tool("clear", r.message("clear"), "delete")
	}
	r.end("span")
	r.end("span")
	return true
}
