package sform

import _ "embed"

//go:embed assets/panels.css
var panelsCSS string

func init() {
	register("panels", &element{
		attrs: stateAttrs, children: []string{"group"}, flow: true, container: true,
		goType: panelType, bind: bindPanel, render: renderPanels, css: panelsCSS,
	})
}

// Grupy należące do siebie: obok siebie, gdy okno jest dość szerokie, inaczej jedna pod drugą.
func renderPanels(r *renderer, n *Node, c ctx) {
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", "sf-panels"))...)
	r.b.WriteString("\n")
	r.flow(n.Children, ctx{fallback: c.fallback, shown: c.shown && visible})
	r.end("div")
}
