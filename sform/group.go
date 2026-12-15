package sform

func init() {
	register("group", &element{
		attrs:    attrs(stateAttrs, map[string]attrSpec{"caption": textRef, "hint": textRef}),
		children: []string{"@flow"}, flow: true,
		goType: panelType, bind: bindPanel, render: renderGroup,
	})
}

func renderGroup(r *renderer, n *Node, c ctx) {
	caption := r.text(n, "caption")
	at, visible := r.container(n)
	r.tag("fieldset", with(at, a("class", "sf-group"))...)
	if caption != "" {
		r.tag("legend")
		r.esc(caption)
		r.end("legend")
	}
	if hint := r.text(n, "hint"); hint != "" {
		r.tag("p", a("class", "sf-hint"))
		r.esc(hint)
		r.end("p")
	}
	r.flow(n.Children, ctx{fallback: caption, shown: c.shown && visible})
	r.end("fieldset")
}
