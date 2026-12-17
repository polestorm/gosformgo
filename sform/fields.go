package sform

import "strconv"

func init() {
	register("fields", &element{
		attrs: attrs(stateAttrs, map[string]attrSpec{"columns": intLit}), container: true,
		children: []string{"row", "@control"}, flow: true,
		check:  func(p *parser, n *Node) { p.positive(n, "columns", 4) },
		goType: panelType, bind: bindPanel, render: renderFields, drawText: textFields,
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

// textFields: siatka etykieta–pole w columns kolumnach; przy wąskim wyniku jedna kolumna i etykiety nad polami
// (jak @media w arkuszu).
func textFields(t *texter, n *Node, w int, c textCtx) block {
	var kids []*Node
	for _, ch := range n.Children {
		if t.st.boolProp(ch, "visible", true) {
			kids = append(kids, ch)
		}
	}
	cols, _ := strconv.Atoi(n.attrs["columns"].Raw)
	narrow := t.page < chars(narrowPageRem)
	if cols < 1 || narrow {
		cols = 1
	}
	gap := chars(1)
	colW := max((w-gap*(cols-1))/cols, 1)
	labels := make([]string, len(kids))
	lw := make([]int, cols) // szerokość kolumny etykiet: najdłuższa etykieta w tej kolumnie
	for i, ch := range kids {
		labels[i] = t.label(ch)
		lw[i%cols] = max(lw[i%cols], cells(labels[i]))
	}
	var out block
	for start := 0; start < len(kids); start += cols {
		var cellsRow []block
		var widths []int
		for i := start; i < min(start+cols, len(kids)); i++ {
			cellsRow = append(cellsRow, t.fieldCell(kids[i], labels[i], lw[i%cols], colW, narrow))
			widths = append(widths, colW)
		}
		out = append(out, t.side(cellsRow, widths, gap)...)
	}
	return out
}

// fieldCell to jedna komórka siatki: etykieta w swojej kolumnie i pole obok, albo etykieta nad polem.
func (t *texter) fieldCell(n *Node, label string, lw, w int, top bool) block {
	if lw == 0 {
		return t.body(n, w, textCtx{fields: true})
	}
	if top || lw > w/2 {
		b := t.body(n, w, textCtx{fields: true})
		if label == "" {
			return b
		}
		return append(block(wrap(label, w)), b...)
	}
	b := t.body(n, w-lw-2, textCtx{fields: true})
	return t.side([]block{wrap(label, lw), b}, []int{lw, w - lw - 2}, 2)
}
