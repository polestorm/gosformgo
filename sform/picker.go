package sform

import (
	_ "embed"
	"encoding/json"
)

// Własne okienko wyboru daty i godziny (ADR 0026). Pole zostaje zwykłym polem przeglądarki, więc pisze się w nim
// jak dotąd; przycisk obok otwiera to okienko zamiast wbudowanego. Włącza je program: App.DatePicker.

//go:embed assets/picker.css
var pickerCSS string

//go:embed assets/picker.js
var pickerJS string

// pickerBox rysuje pole daty albo godziny, a gdy program włączył własne okienko, także przycisk, który je otwiera.
func (r *renderer) pickerBox(id, icon string, usable bool, input func()) {
	if rt, ok := r.st.(*Runtime); !ok || !rt.DatePicker {
		input()
		return
	}
	loc, words := r.st.loc(), map[string]string{}
	for _, w := range []string{"now", "today", "clear", "hour", "minute", "prev-month", "next-month", "prev-year", "next-year", "earlier", "later"} {
		words[w] = loc.msg(w)
	}
	data, _ := json.Marshal(words)
	r.tag("span", a("class", "sf-picker-box"))
	input()
	// Z klawiatury okienko otwiera Alt i strzałka w dół, jak listę, więc przycisk nie zatrzymuje klawisza Tab.
	r.tag("button", a("type", "button"), a("class", "sf-picker-open"), a("tabindex", "-1"), a("data-sf-picker", id), a("data-sf-words", string(data)),
		a("aria-label", loc.msg("choose-date")), a("title", loc.msg("choose-date")+" (Alt ↓)"), on("disabled", !usable))
	r.icon(icon)
	r.b.WriteString("</button></span>")
}
