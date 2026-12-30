package sform

import (
	_ "embed"
	"strings"
)

// Field tools (ADR 0048): tools="copy clear" gives the user actions on the field's value that the library performs
// itself. copy copies the whole value to the clipboard without selecting it and sends nothing; clear empties the
// field like the user deleting the text, so the program gets an ordinary change (onchange works as always).
// Containers and the form pass the attribute down (down), so it is enough to write it once on <form>. The file says
// what the user can do; the renderer decides how it looks (icons in the field, visible on hover or focus).

//go:embed assets/tools.css
var toolsCSS string

//go:embed assets/tools.js
var toolsJS string

// toolsAttr is the tools attribute; the value is inherited downwards, so it is the same for every element that
// takes it.
var toolsAttr = down(names("copy", "clear"))

// fieldTools reports which tools the field really gets: a disabled one gets none, a read-only one does not clear,
// and a password may not be copied or cleared (the page does not know its value).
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

// withTools draws the field through draw, and when the field has tools, wraps it in a box with buttons at the
// right edge; it reports whether it wrapped (the box already ends with a newline). The buttons are not stops of the
// Tab key: moving between fields stays the same, and the same action from the keyboard is selection and a shortcut
// (Ctrl+A, Ctrl+C, Delete).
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
