package sform

import (
	"html"
	"reflect"
	"strings"
)

// Button is the program side of <button>.
type Button struct {
	Control
}

func init() {
	register("button", &element{
		category: "actions",
		doc:      "A button that runs a procedure or a standard action.",
		docs: map[string]string{
			"caption": "The text on the button. It stays on one line; a | breaks it where the author wants, and || is a | itself. A caption from the program (in braces) is shown as it is.",
			"default": "Whether Enter presses this button; it checks the whole form first.",
			"cancel":  "Whether Esc presses this button.",
			"result":  "The result the window closes with when the button is pressed, as ModalResult in Delphi.",
		},
		formAsserts: []AssertInfo{
			{Test: `count(.//button[string(@default) = 'true']) le 1`, Code: CodeConflict, Message: `only one button can be the default one`},
			{Test: `count(.//button[string(@cancel) = 'true']) le 1`, Code: CodeConflict, Message: `only one button can be the cancel one`},
		},
		attrs: attrs(stateAttrs, actionIconAttr, map[string]attrSpec{
			"caption": required(textRef), "enabled": lock(boolRef), "default": boolLit, "cancel": boolLit, "onclick": event, "result": textRef,
		}, confirmAttrs, actionAttr),
		flow: true, leaf: true, clickable: true,
		check: func(p *parser, n *Node) {
			p.single(n, "default", "only one button can be the default one")
			p.single(n, "cancel", "only one button can be the cancel one")
		},
		goType: reflect.TypeFor[Button](),
		bind:   bindCtl[Button],
		render: renderButton, drawText: textButton,
	})
}

func renderButton(r *renderer, n *Node, c ctx) {
	visible, enabled := r.clickable(n, c)
	class := "sf-button"
	if r.lit(n, "default") == "true" {
		class += " sf-primary"
	}
	r.tag("button", a("type", "button"), a("class", class), a("id", r.id(n)),
		a("data-sf-node", n.Key), a("data-sf-button", n.Key),
		on("data-default", r.lit(n, "default") == "true"), on("data-cancel", r.lit(n, "cancel") == "true"),
		on("disabled", !enabled), on("hidden", !visible))
	r.icon(r.iconOf(n))
	lines := captionLines(n, r.text(n, "caption"))
	if len(lines) == 1 {
		r.esc(lines[0])
	} else {
		for i := range lines {
			lines[i] = html.EscapeString(lines[i])
		}
		r.b.WriteString(`<span class="sf-lines">` + strings.Join(lines, "<br>") + `</span>`)
	}
	r.end("button")
}

// captionLines splits a button caption into lines at "|" (ADR 0041 point 10); "||" is the character itself. A
// caption from the program (braces) stays one line, as it is: a value from data does not control the layout.
func captionLines(n *Node, s string) []string {
	if n.attrs["caption"].Ref || !strings.Contains(s, "|") {
		return []string{s}
	}
	var lines []string
	var line strings.Builder
	cut := func() {
		if l := strings.TrimSpace(line.String()); l != "" {
			lines = append(lines, l)
		}
		line.Reset()
	}
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] != '|':
			line.WriteByte(s[i])
		case i+1 < len(s) && s[i+1] == '|':
			line.WriteByte('|')
			i++
		default:
			cut()
		}
	}
	cut()
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// textButton: the caption in brackets; the default one has double brackets, a disabled one dotted ones.
func textButton(t *texter, n *Node, w int, c textCtx) block {
	open, shut := t.g.button, t.g.buttonEnd
	switch {
	case !t.st.boolProp(n, "enabled", true):
		open, shut = t.g.offButton, t.g.offButtonEnd
	case n.attrs["default"].Raw == "true":
		open, shut = t.g.primary, t.g.primaryEnd
	}
	text := t.cut(open+strings.Join(captionLines(n, t.text(n, "caption")), " ")+shut, w)
	switch {
	case !t.st.boolProp(n, "enabled", true):
		text = t.paint(styleMuted, text)
	case n.attrs["default"].Raw == "true":
		text = t.paint(styleStrong, text)
	}
	return block{text}
}
