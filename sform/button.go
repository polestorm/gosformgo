package sform

import "reflect"

// Button is the program side of <button>.
type Button struct {
	Control
}

func init() {
	register("button", &element{
		doc: "A button that runs a procedure or a standard action.",
		docs: map[string]string{
			"caption":       "The text on the button.",
			"type":          "A standard action the library does itself, without a procedure.",
			"type=save":     "Saves the record, after checking the form as the default button does.",
			"type=delete":   "Deletes the record.",
			"type=new":      "Starts a new record.",
			"type=cancel":   "Drops the changes of the record, without checking the fields.",
			"type=first":    "Goes to the first record.",
			"type=prior":    "Goes to the previous record.",
			"type=next":     "Goes to the next record.",
			"type=last":     "Goes to the last record.",
			"type=askagain": "Brings back every question the user chose not to see again.",
			"default":       "Whether Enter presses this button; it checks the whole form first.",
			"cancel":        "Whether Esc presses this button.",
			"result":        "The result the window closes with when the button is pressed, as ModalResult in Delphi.",
		},
		formAsserts: []AssertInfo{
			{Test: `count(.//button[string(@default) = 'true']) le 1`, Code: CodeConflict, Message: `only one button can be the default one`},
			{Test: `count(.//button[string(@cancel) = 'true']) le 1`, Code: CodeConflict, Message: `only one button can be the cancel one`},
		},
		attrs: attrs(stateAttrs, iconAttr, map[string]attrSpec{
			"caption": required(textRef), "enabled": lock(boolRef), "default": boolLit, "cancel": boolLit, "onclick": event, "result": textRef,
		}, confirmAttrs, actionAttr),
		flow: true, leaf: true, clickable: true,
		check: func(p *parser, n *Node) {
			p.single(n, "default", "only one button can be the default one")
			p.single(n, "cancel", "only one button can be the cancel one")
		},
		goType: reflect.TypeFor[Button](),
		bind:   func(field any) *binding { return &binding{ctl: &field.(*Button).Control} },
		render: renderButton, drawText: textButton,
	})
}

func renderButton(r *renderer, n *Node, c ctx) {
	visible := r.st.boolProp(n, "visible", true)
	enabled := r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	class := "sf-button"
	if r.lit(n, "default") == "true" {
		class += " sf-primary"
	}
	r.tag("button", a("type", "button"), a("class", class), a("id", r.id(n)),
		a("data-sf-node", n.Key), a("data-sf-button", n.Key),
		on("data-default", r.lit(n, "default") == "true"), on("data-cancel", r.lit(n, "cancel") == "true"),
		on("disabled", !enabled), on("hidden", !visible))
	r.icon(r.lit(n, "icon"))
	r.esc(r.text(n, "caption"))
	r.end("button")
}

// textButton: podpis w nawiasach; domyślny ma podwójne, wyłączony kropkowane.
func textButton(t *texter, n *Node, w int, c textCtx) block {
	open, shut := t.g.button, t.g.buttonEnd
	switch {
	case !t.st.boolProp(n, "enabled", true):
		open, shut = t.g.offButton, t.g.offButtonEnd
	case n.attrs["default"].Raw == "true":
		open, shut = t.g.primary, t.g.primaryEnd
	}
	text := t.cut(open+t.text(n, "caption")+shut, w)
	switch {
	case !t.st.boolProp(n, "enabled", true):
		text = t.paint(styleMuted, text)
	case n.attrs["default"].Raw == "true":
		text = t.paint(styleStrong, text)
	}
	return block{text}
}
