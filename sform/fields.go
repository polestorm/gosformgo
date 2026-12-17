package sform

func init() {
	register("fields", &element{
		attrs: attrs(stateAttrs, map[string]attrSpec{"columns": intLit}), container: true,
		children: []string{"row", "@control"}, flow: true,
		check:  func(p *parser, n *Node) { p.positive(n, "columns", 4) },
		goType: panelType, bind: bindPanel, render: renderFields,
	})
}

func renderFields(r *renderer, n *Node, c ctx) {
	class := "sf-fields"
	if cols := r.lit(n, "columns"); cols != "" && cols != "1" {
		class += " sf-cols-" + cols
	}
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", class))...)
	r.b.WriteString("\n")
	r.flow(n.Children, ctx{fields: true, fallback: c.fallback, shown: c.shown && visible})
	r.end("div")
}
