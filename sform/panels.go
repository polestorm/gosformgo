package sform

import _ "embed"

//go:embed assets/panels.css
var panelsCSS string

func init() {
	register("panels", &element{
		attrs: stateAttrs, children: []string{"group"}, flow: true, container: true,
		goType: panelType, bind: bindPanel, render: renderPanels, css: panelsCSS, drawText: textPanels,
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

// textPanels: tyle kolumn, ile zmieści się przy najmniejszej szerokości kolumny z arkusza; reszta niżej.
func textPanels(t *texter, n *Node, w int, c textCtx) block {
	count := 0
	for _, ch := range n.Children {
		if t.st.boolProp(ch, "visible", true) {
			count++
		}
	}
	gap := chars(1)
	per := min(max((w+gap)/(chars(panelMinRem)+gap), 1), max(count, 1))
	colW := (w - gap*(per-1)) / per
	var rows []block
	var row []block
	var widths []int
	for _, ch := range n.Children {
		if !t.st.boolProp(ch, "visible", true) {
			continue
		}
		row, widths = append(row, t.node(ch, colW, textCtx{})), append(widths, colW)
		if len(row) == per {
			rows, row, widths = append(rows, t.side(row, widths, gap)), nil, nil
		}
	}
	if row != nil {
		rows = append(rows, t.side(row, widths, gap))
	}
	return stack(rows...)
}
