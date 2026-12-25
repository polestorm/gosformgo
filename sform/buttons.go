package sform

func init() {
	register("buttons", &element{
		category: "actions",
		doc:      "A row of buttons at the end of a form or a group, such as OK and Cancel.",
		attrs:    stateAttrs, children: []string{"button"}, flow: true, container: true,
		goType: panelType, bind: bindPanel, render: renderButtons, drawText: textButtons,
	})
}

func renderButtons(r *renderer, n *Node, c ctx) {
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", "sf-buttons"), a("data-sf-node", n.Key))...)
	r.b.WriteString("\n")
	r.flow(n.Children, ctx{shown: c.shown && visible})
	r.end("div")
}

// textButtons: przyciski w wierszu przy prawej krawędzi, jak na stronie; co się nie mieści, idzie niżej.
func textButtons(t *texter, n *Node, w int, c textCtx) block {
	var pieces []string
	for _, ch := range n.Children {
		if b := t.node(ch, w, c); len(b) > 0 {
			pieces = append(pieces, b[0])
		}
	}
	out := t.inline(pieces, w, chars(1))
	for i, l := range out {
		out[i] = spaces(w-cells(l)) + l
	}
	return out
}
