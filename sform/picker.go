package sform

import (
	_ "embed"
	"encoding/json"
)

// Our own date and time picker popup (ADR 0026). The field stays an ordinary browser field, so one types in it as
// before; the button next to it opens this popup instead of the built-in one. The program turns it on: App.DatePicker.

//go:embed assets/picker.css
var pickerCSS string

//go:embed assets/picker.js
var pickerJS string

// pickerBox draws a date or time field, and when the program turned on its own popup, also the button that opens it.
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
	// From the keyboard Alt and the down arrow open the popup, as they open a list, so the button does not stop the Tab
	// key.
	r.tag("button", a("type", "button"), a("class", "sf-picker-open"), a("tabindex", "-1"), a("data-sf-picker", id), a("data-sf-words", string(data)),
		a("aria-label", loc.msg("choose-date")), a("title", loc.msg("choose-date")+" (Alt ↓)"), on("disabled", !usable))
	r.icon(icon)
	r.b.WriteString("</button></span>")
}
