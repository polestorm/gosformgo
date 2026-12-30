package sform

func init() {
	register("row", &element{
		category: "layout",
		doc:      "A container whose children stand side by side in one row.",
		attrs:    attrs(stateAttrs, map[string]attrSpec{"caption": textRef}), container: true, compound: true,
		children: []string{"button", "@control"}, flow: true,
		goType: panelType, bind: bindPanel, render: renderRow, drawText: textRow,
	})
}

func renderRow(r *renderer, n *Node, c ctx) {
	label := r.text(n, "caption")
	at, visible := r.container(n)
	inner := ctx{row: true, fallback: label, shown: c.shown && visible}
	if inner.fallback == "" {
		inner.fallback = c.fallback
	}
	if c.fields || c.row {
		class := "sf-field"
		if c.row {
			class = "sf-cell"
		}
		if r.above(n) {
			class += " sf-above"
		}
		r.tag("div", with(at, a("class", class))...)
		if !c.untitled {
			r.tag("span", a("class", "sf-label"), a("id", r.id(n)+"-label"))
			r.esc(label)
			r.end("span")
		}
		r.tag("div", a("class", "sf-row"), a("data-sf-node", n.Key), a("role", "group"), when(label != "", a("aria-labelledby", r.id(n)+"-label")))
		r.b.WriteString("\n")
		r.flow(n.Children, inner)
		r.end("div")
		r.end("div")
		return
	}
	r.tag("div", with(at, a("class", "sf-row"), a("data-sf-node", n.Key))...)
	r.b.WriteString("\n")
	r.flow(n.Children, inner)
	r.end("div")
}

// textRow: cells side by side, like flex on a page: a row that is too wide first narrows the fields without a fixed
// width, and only what does not fit even then goes to the next line; a field with width="fill" takes the free space.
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
	shrinkRow(t, kids, parts, w, gap)
	var out block
	for len(parts) > 0 {
		used, k := width(parts[0]), 1
		for k < len(parts) && used+gap+width(parts[k]) <= w {
			used += gap + width(parts[k])
			k++
		}
		for i := range k { // the field with width="fill" gets the free space in this row
			if kids[i].attrs["width"].Raw == "fill" && used < w {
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

// shrinkRow narrows the fields of a row by the excess width, each in proportion to its own width (flex-shrink), at
// most down to a field of two characters (on a page a field narrows to zero); a width="narrow" field and a button
// stay, as on a page.
func shrinkRow(t *texter, kids []*Node, parts []block, w, gap int) {
	total, sum := gap*(len(parts)-1), 0
	for i, k := range kids {
		total += width(parts[i])
		if shrinks(k) {
			sum += width(parts[i])
		}
	}
	if total <= w || sum == 0 {
		return
	}
	excess := total - w
	for i, k := range kids {
		if !shrinks(k) {
			continue
		}
		natural := width(parts[i])
		target := max(natural-(excess*natural+sum-1)/sum, cells(t.label(k))+1+chars(2))
		parts[i] = t.node(k, target, textCtx{row: true, fill: true})
	}
}

func shrinks(n *Node) bool {
	return vocabulary[n.Kind].render == nil && n.attrs["width"].Raw != "narrow"
}
