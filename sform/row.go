package sform

func init() {
	register("row", &element{
		attrs: attrs(stateAttrs, map[string]attrSpec{"label": textRef}), container: true,
		children: []string{"button", "@control"}, flow: true,
		goType: panelType, bind: bindPanel, render: renderRow,
	})
}

func renderRow(r *renderer, n *Node, c ctx) {
	label := r.text(n, "label")
	at, visible := r.container(n)
	inner := ctx{row: true, fallback: label, shown: c.shown && visible}
	if inner.fallback == "" {
		inner.fallback = c.fallback
	}
	if c.fields {
		r.tag("div", with(at, a("class", "sf-field"))...)
		r.tag("span", a("class", "sf-label"), a("id", r.id(n)+"-label"))
		r.esc(label)
		r.end("span")
		r.tag("div", a("class", "sf-row"), a("role", "group"), when(label != "", a("aria-labelledby", r.id(n)+"-label")))
		r.b.WriteString("\n")
		r.flow(n.Children, inner)
		r.end("div")
		r.end("div")
		return
	}
	r.tag("div", with(at, a("class", "sf-row"))...)
	r.b.WriteString("\n")
	r.flow(n.Children, inner)
	r.end("div")
}
