package sform

import "reflect"

// Button is the program side of <button>.
type Button struct {
	Control
}

func init() {
	register("button", &element{
		attrs: attrs(stateAttrs, iconAttr, map[string]attrSpec{
			"caption": required(textRef), "enabled": lock(boolRef), "default": boolLit, "cancel": boolLit, "onclick": event, "result": textRef,
		}),
		flow: true, leaf: true, clickable: true,
		check: func(p *parser, n *Node) {
			p.single(n, "default", "only one button can be the default one")
			p.single(n, "cancel", "only one button can be the cancel one")
		},
		goType: reflect.TypeFor[Button](),
		bind:   func(field any) *binding { return &binding{ctl: &field.(*Button).Control} },
		render: renderButton,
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
