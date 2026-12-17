package sform

func init() {
	register("buttons", &element{
		attrs: stateAttrs, children: []string{"button"}, flow: true, container: true,
		goType: panelType, bind: bindPanel, render: renderButtons,
	})
}

func renderButtons(r *renderer, n *Node, c ctx) {
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", "sf-buttons"))...)
	r.b.WriteString("\n")
	r.flow(n.Children, ctx{shown: c.shown && visible})
	r.end("div")
}
