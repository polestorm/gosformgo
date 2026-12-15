package sform

import "reflect"

// Note is the program side of <note>.
type Note struct {
	Text string
	Control
}

func init() {
	register("note", &element{
		attrs: stateAttrs, text: true, flow: true, leaf: true,
		goType: reflect.TypeFor[Note](),
		bind: func(field any) *binding {
			p := field.(*Note)
			return &binding{ctl: &p.Control, text: &p.Text}
		},
		init:   func(b *binding, n *Node, s staticState) { *b.text = n.Text },
		render: renderNote,
	})
}

func renderNote(r *renderer, n *Node, c ctx) {
	r.tag("p", a("class", "sf-note"), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)))
	r.esc(r.st.content(n))
	r.end("p")
}
