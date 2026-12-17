package sform

func init() {
	register("row", &element{
		attrs: attrs(stateAttrs, map[string]attrSpec{"label": textRef}), container: true,
		children: []string{"button", "@control"}, flow: true,
		goType: panelType, bind: bindPanel, render: renderRow, drawText: textRow,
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

// textRow: komórki obok siebie, a co się nie mieści, w następnym wierszu; pole grow bierze wolne miejsce.
func textRow(t *texter, n *Node, w int, c textCtx) block {
	inner := textCtx{row: true}
	var kids []*Node
	var parts []block
	for _, ch := range n.Children {
		if b := t.node(ch, w, inner); len(b) > 0 {
			kids, parts = append(kids, ch), append(parts, b)
		}
	}
	gap := chars(1)
	var out block
	for len(parts) > 0 {
		used, k := width(parts[0]), 1
		for k < len(parts) && used+gap+width(parts[k]) <= w {
			used += gap + width(parts[k])
			k++
		}
		for i := range k { // wolne miejsce w tym wierszu dostaje pole grow
			if kids[i].attrs["grow"].Raw == "true" && used < w {
				parts[i] = t.node(kids[i], width(parts[i])+w-used, textCtx{row: true, fill: true})
				break
			}
		}
		widths := make([]int, k)
		for i := range k {
			widths[i] = width(parts[i])
		}
		out = append(out, t.side(parts[:k], widths, gap)...)
		kids, parts = kids[k:], parts[k:]
	}
	return out
}
