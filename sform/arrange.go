package sform

import (
	"slices"
	"strconv"
)

// Layout of a container's children (ADR 0046). The container says only what stands next to what: layout (auto,
// vertical, horizontal, tabbed), fixed (the layout does not rearrange) and captions (titles beside controls or
// above them). The file has no coordinates or sizes. The HTML and the text renderer compute the same split into
// runs.

// Values of the layout attribute.
const (
	layoutAuto       = "auto"
	layoutVertical   = "vertical"
	layoutHorizontal = "horizontal"
	layoutTabbed     = "tabbed"
)

var layouts = []string{layoutAuto, layoutVertical, layoutHorizontal, layoutTabbed}

// Layout attributes of a container that arranges any children (form, group).
var layoutAttrs = map[string]attrSpec{
	"layout":   enum(layouts...),
	"fixed":    fixedAttr,
	"captions": captionsAttr,
}

// fixed and captions pass down (inherit.go); the same rules in every element that accepts them.
var (
	fixedAttr    = down(boolLit)
	captionsAttr = down(enum("beside", "above"))
)

// layoutOf: the layout mode of a container, also as changed by the program (var, braces).
func layoutOf(st state, n *Node) string {
	if v, _ := st.textProp(n, "layout"); slices.Contains(layouts, v) {
		return v
	}
	return layoutAuto
}

func fixedOf(n *Node) bool { return n.attrs["fixed"].Raw == "true" }

// fieldLike: the element stands in the title column like a field (a control with a value, a field made of several).
func fieldLike(n *Node) bool {
	spec := vocabulary[n.Kind]
	return spec.control || spec.compound
}

// region: a container that in auto mode stands next to other such ones if they fit.
func region(n *Node) bool { return vocabulary[n.Kind].region }

// above: the control's title stands above it. Without the captions attribute the kind decides: controls wide by
// nature (multi-line, list, matrix) have the title above them, single-line ones beside them.
func (r *renderer) above(n *Node) bool {
	switch n.attrs["captions"].Raw {
	case "above":
		return true
	case "beside":
		return false
	}
	if spec := vocabulary[n.Kind]; spec.label != nil {
		_, top := spec.label(r, n)
		return top
	}
	return false
}

// titled: the field needs a title column because its title is beside it: a fixed non-empty one or a variable one
// (var, braces), also when it is empty now, so that the layout does not jump during work. A field with its title
// above it and a control that carries its own label (a check box) do not need the column. Hiding a field does not
// matter for the same reason. A run in which no field has a title has no title column (ADR 0046 point 12); the
// text renderer leaves no room for an empty column anyway, because its width is the longest title.
func (r *renderer) titled(n *Node) bool {
	if r.above(n) {
		return false
	}
	if spec := vocabulary[n.Kind]; spec.render == nil && spec.label != nil {
		if mode, _ := spec.label(r, n); mode == labelOwn {
			return false
		}
	}
	if v, ok := n.attrs["caption"]; ok && (v.Raw != "" || v.Ref) {
		return true
	}
	return r.tree != nil && r.tree.Variable(n, "caption")
}

// run is a run of children drawn together: fields in a title column, containers in a row, or one element.
type run struct {
	kind string // "fields", "row" or "one"
	kids []*Node
}

// runs splits children by mode: in auto and vertical consecutive fields form one grid; in auto consecutive
// containers form one row that wraps.
func runs(kids []*Node, layout string) []run {
	if layout == layoutHorizontal {
		return []run{{"row", kids}}
	}
	var out []run
	for i := 0; i < len(kids); {
		j := i + 1
		switch {
		case fieldLike(kids[i]):
			for j < len(kids) && fieldLike(kids[j]) {
				j++
			}
			out = append(out, run{"fields", kids[i:j]})
		case layout == layoutAuto && region(kids[i]):
			for j < len(kids) && region(kids[j]) {
				j++
			}
			kind := "row"
			if j-i == 1 {
				kind = "one"
			}
			out = append(out, run{kind, kids[i:j]})
		default:
			out = append(out, run{"one", kids[i:j]})
		}
		i = j
	}
	return out
}

// --- HTML renderer ---

// arrange draws the children of container n according to its layout.
func (r *renderer) arrange(n *Node, c ctx) {
	r.arrangeAs(n, n.Children, layoutOf(r.st, n), c)
}

// arrangeAs draws the children in the given mode; owner is the container that holds them (fixedness, tabs).
func (r *renderer) arrangeAs(owner *Node, kids []*Node, layout string, c ctx) {
	if layout == layoutTabbed {
		r.tabbed(owner, kids, c)
		return
	}
	fixed := fixedOf(owner)
	for _, rn := range runs(kids, layout) {
		switch rn.kind {
		case "fields":
			class := "sf-fields"
			untitled := !slices.ContainsFunc(rn.kids, r.titled)
			if untitled {
				class += " sf-untitled"
			}
			if fixed {
				class += " sf-fixed"
			}
			r.tag("div", a("class", class))
			r.b.WriteString("\n")
			r.flow(rn.kids, ctx{fields: true, untitled: untitled, fallback: c.fallback, shown: c.shown})
			r.end("div")
		case "row":
			r.side(rn.kids, fixed, c)
		default:
			r.node(rn.kids[0], c)
		}
	}
}

// side: children side by side. Without width="fill" they share the width equally and wrap below the smallest
// width; when one has width="fill", the others take as much as they need. Fields stand with their title in their
// cell.
func (r *renderer) side(kids []*Node, fixed bool, c ctx) {
	class := "sf-hz"
	if slices.ContainsFunc(kids, func(k *Node) bool { return k.attrs["width"].Raw == "fill" }) {
		class += " sf-hz-fill"
	}
	if fixed {
		class += " sf-fixed"
	}
	r.tag("div", a("class", class))
	r.b.WriteString("\n")
	for _, k := range kids {
		r.tag("div", a("class", "sf-hz-item"+r.sizing(k)))
		inner := c
		if fieldLike(k) {
			inner = ctx{row: true, fallback: c.fallback, shown: c.shown}
		}
		r.node(k, inner)
		r.end("div")
	}
	r.end("div")
}

// tabbed: each child is a tab labelled with its caption (empty when there is none). A tab without a script: a
// radio button, its label and a panel; the style sheet does the rest. A group in a tab loses its frame: its title
// is on the tab.
func (r *renderer) tabbed(owner *Node, kids []*Node, c ctx) {
	class := "sf-tabs"
	if fixedOf(owner) {
		class += " sf-fixed"
	}
	r.tag("div", a("class", class), a("data-sf-tabs", owner.Key))
	r.b.WriteString("\n")
	open := tabOpen(r.st, owner, kids)
	for i, k := range kids {
		id := r.id(owner) + "-" + strconv.Itoa(i)
		caption := r.text(k, "caption")
		at, visible := r.container(k)
		r.tag("input", with(at, a("type", "radio"), a("class", "sf-tab-radio"), a("name", r.id(owner)), a("id", id), on("checked", k == open))...)
		r.tag("label", with(at, a("class", "sf-tab-label"), a("for", id))...)
		r.icon(r.lit(k, "icon"))
		r.esc(caption)
		r.end("label")
		r.tag("div", with(at, a("class", "sf-tab-panel"))...)
		r.b.WriteString("\n")
		inner := ctx{fallback: caption, shown: c.shown && visible}
		if body := vocabulary[k.Kind].tabBody; body != nil {
			body(r, k, inner)
		} else {
			r.arrangeAs(owner, []*Node{k}, layoutVertical, inner)
		}
		r.end("div")
	}
	r.end("div")
}

// tabOpen: the tab opened by the user or by SetFocus, and when there is none or it is hidden, the first visible one.
func tabOpen(st state, owner *Node, kids []*Node) *Node {
	want := st.opened(owner)
	var first *Node
	for _, k := range kids {
		if !st.boolProp(k, "visible", true) {
			continue
		}
		if k.Key == want {
			return k
		}
		if first == nil {
			first = k
		}
	}
	return first
}

// --- text renderer ---

// arrange draws the children of a container according to its layout; fixed does not change the result, because
// a terminal does not scroll sideways (ADR 0046 point 11): what does not fit goes lower.
func (t *texter) arrange(n *Node, w int) block {
	return t.arrangeAs(n, n.Children, layoutOf(t.st, n), w)
}

func (t *texter) arrangeAs(owner *Node, kids []*Node, layout string, w int) block {
	if layout == layoutTabbed {
		return t.tabbed(owner, kids, w)
	}
	var parts []block
	for _, rn := range runs(kids, layout) {
		switch rn.kind {
		case "fields":
			parts = append(parts, t.fields(rn.kids, w))
		case "row":
			parts = append(parts, t.sideBySide(rn.kids, w))
		default:
			parts = append(parts, t.node(rn.kids[0], w, textCtx{}))
		}
	}
	return stack(parts...)
}

// fields: titles beside fields in one column; in a narrow result and with captions="above" the title above the
// field.
func (t *texter) fields(kids []*Node, w int) block {
	var shown []*Node
	for _, k := range kids {
		if t.st.boolProp(k, "visible", true) {
			shown = append(shown, k)
		}
	}
	narrow := t.page < chars(narrowPageRem)
	labels := make([]string, len(shown))
	lw := 0 // title column: the longest title of a field that stands beside it
	for i, k := range shown {
		labels[i] = t.label(k)
		if !t.html().above(k) {
			lw = max(lw, cells(labels[i]))
		}
	}
	var out block
	for i, k := range shown {
		out = append(out, t.fieldCell(k, labels[i], lw, w, narrow || t.html().above(k))...)
	}
	return out
}

// sideBySide: as many columns as fit at the smallest column width from the style sheet; the rest lower.
func (t *texter) sideBySide(kids []*Node, w int) block {
	var shown []*Node
	for _, k := range kids {
		if t.st.boolProp(k, "visible", true) {
			shown = append(shown, k)
		}
	}
	gap := chars(1)
	per := min(max((w+gap)/(chars(panelMinRem)+gap), 1), max(len(shown), 1))
	colW := (w - gap*(per-1)) / per
	var rows []block
	for start := 0; start < len(shown); start += per {
		var row []block
		var widths []int
		for _, k := range shown[start:min(start+per, len(shown))] {
			b := t.node(k, colW, textCtx{})
			if fieldLike(k) { // a field with its title in its cell: beside it or above it
				label := t.label(k)
				b = t.fieldCell(k, label, cells(label), colW, t.html().above(k))
			}
			row, widths = append(row, b), append(widths, colW)
		}
		rows = append(rows, t.side(row, widths, gap))
	}
	return stack(rows...)
}

// tabbed: a bar of tab labels (the open one in brackets), below it a frame with the content of the open tab.
func (t *texter) tabbed(owner *Node, kids []*Node, w int) block {
	var shown []*Node
	for _, k := range kids {
		if t.st.boolProp(k, "visible", true) {
			shown = append(shown, k)
		}
	}
	if len(shown) == 0 {
		return nil
	}
	open := tabOpen(t.st, owner, kids)
	var pieces []string
	for _, k := range shown {
		caption := t.text(k, "caption")
		if tag, _ := groupState(t, k); tag != "" {
			caption += " " + t.paint(styleMuted, tag)
		}
		if k == open {
			caption = t.g.tabOpen + caption + t.g.tabShut
		} else {
			caption = "  " + caption + "  "
		}
		pieces = append(pieces, caption)
	}
	strip := t.inline(pieces, w, 0)
	panel := func(k *Node, caption string) block {
		tag, dashed := groupState(t, k)
		var body block
		if draw := vocabulary[k.Kind].tabBodyText; draw != nil {
			body = draw(t, k, w-4)
		} else {
			body = t.arrangeAs(owner, []*Node{k}, layoutVertical, w-4)
		}
		return t.framed(body, w, caption, tag, dashed)
	}
	if !t.allTabs {
		return stack(strip, panel(open, ""))
	}
	// Copy of the whole form: the bar says which tab was open, and below it each tab in its own frame with a label.
	all := []block{strip}
	for _, k := range shown {
		all = append(all, panel(k, t.text(k, "caption")))
	}
	return stack(all...)
}

// fieldCell is one field in a title column: the title in its column and the field beside it, or the title above
// the field.
func (t *texter) fieldCell(n *Node, label string, lw, w int, top bool) block {
	if lw == 0 && !top {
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
