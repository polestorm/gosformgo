package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// The <tree> element: records arranged in a tree. The program gives a flat list in which every record has its key
// and the key of its parent (like KeyField and ParentField in Delphi trees), and the file describes the columns. A
// fixed tree (like a TTreeView filled in the designer) lists the nodes in the file as <node> elements; then the
// record is TreeNode, and the library builds the list from the file.

//go:embed assets/tree.css
var treeCSS string

//go:embed assets/tree.js
var treeJS string

// Tree is the program side of <tree>. R is the record: a struct with a field for every column, a field tagged
// `sform:"key"` that identifies it and a field of the same type tagged `sform:"parent"` with the key of its
// parent. A record whose parent is empty (the zero value), unknown or itself is a root. Children keep the
// order of Rows.
type Tree[R any] struct {
	Rows     []R
	Selected int // index in Rows of the selected record, -1 when none
	Control

	st treeState
}

// TreeNode is the record of a tree whose nodes the form file lists as <node> elements: such a tree is a field
// of type sform.Tree[sform.TreeNode], and its Rows come from the file, in the file's order. Value is the
// node's value attribute, Parent the value of the node it stands in (empty for a root) and Label the text the
// tree shows. The program can read the chosen node with Current, and replace Rows like in any tree.
type TreeNode struct {
	Value   string `sform:"key"`
	Parent  string `sform:"parent"`
	Caption string
}

// treeState is the view state: what is collapsed. Keys, not indexes, so it survives replacing Rows.
type treeState struct {
	key, parent int          // indexes of the record's fields
	collapsed   bool         // what a node nobody has touched starts from
	flipped     map[any]bool // nodes in the state opposite to the initial one
}

func (s *treeState) isOpen(key any) bool { return s.flipped[key] == s.collapsed }

func (s *treeState) setOpen(key any, open bool) {
	if s.isOpen(key) == open {
		return
	}
	if s.flipped == nil {
		s.flipped = map[any]bool{}
	}
	s.flipped[key] = !s.flipped[key]
}

// Current returns the selected record, or nil when none is selected.
func (t *Tree[R]) Current() *R {
	if t.Selected < 0 || t.Selected >= len(t.Rows) {
		return nil
	}
	return &t.Rows[t.Selected]
}

// Select selects the record and opens everything above it; -1 clears the selection.
func (t *Tree[R]) Select(row int) {
	if row < 0 || row >= len(t.Rows) {
		t.Selected = -1
		return
	}
	t.Selected = row
	items := treeItems(t)
	for up := items[row].parent; up >= 0; up = items[up].parent {
		t.st.setOpen(items[up].key, true)
	}
}

// Expand shows the children of the record.
func (t *Tree[R]) Expand(row int) { t.open(row, true) }

// Collapse hides the children of the record.
func (t *Tree[R]) Collapse(row int) { t.open(row, false) }

// ExpandAll opens the whole tree.
func (t *Tree[R]) ExpandAll() { t.st.collapsed, t.st.flipped = false, nil }

// CollapseAll leaves only the roots visible.
func (t *Tree[R]) CollapseAll() { t.st.collapsed, t.st.flipped = true, nil }

// Children returns the indexes in Rows of the record's children; with -1, of the roots.
func (t *Tree[R]) Children(row int) []int {
	var out []int
	for i, it := range treeItems(t) {
		if it.parent == row {
			out = append(out, i)
		}
	}
	return out
}

func (t *Tree[R]) open(row int, open bool) {
	if row >= 0 && row < len(t.Rows) {
		t.st.setOpen(treeItems(t)[row].key, open)
	}
}
func (t *Tree[R]) rowsValue() reflect.Value { return reflect.ValueOf(&t.Rows).Elem() }
func (t *Tree[R]) selected() *int           { return &t.Selected }
func (t *Tree[R]) control() *Control        { return &t.Control }
func (t *Tree[R]) state() *treeState        { return &t.st }

// treeBinding is what the binding has to know about Tree[R] without knowing R.
type treeBinding interface {
	rowsValue() reflect.Value
	selected() *int
	control() *Control
	state() *treeState
}

// treeItem is the place of a record in the tree; parent is the index in Rows or -1 for a root.
type treeItem struct {
	key    any
	parent int
	kids   []int
}

// treeItems arranges a flat list into a tree. A record with a parent that does not exist stays a root, and a loop
// (A under B, B under A) is cut at the first record that belongs to it: no record is lost.
func treeItems(t treeBinding) []treeItem {
	rows, st := t.rowsValue(), t.state()
	items := make([]treeItem, rows.Len())
	at := make(map[any]int, len(items))
	for i := range items {
		items[i] = treeItem{key: rows.Index(i).Field(st.key).Interface(), parent: -1}
		if _, taken := at[items[i].key]; !taken {
			at[items[i].key] = i
		}
	}
	for i := range items {
		up := rows.Index(i).Field(st.parent)
		if p, ok := at[up.Interface()]; ok && !up.IsZero() && p != i {
			items[i].parent = p
		}
	}
	const onPath, done = 1, 2
	mark := make([]int8, len(items))
	for i := range items {
		var path []int
		j := i
		for j >= 0 && mark[j] == 0 {
			mark[j] = onPath
			path = append(path, j)
			j = items[j].parent
		}
		if j >= 0 && mark[j] == onPath {
			items[j].parent = -1
		}
		for _, p := range path {
			mark[p] = done
		}
	}
	for i := range items {
		if p := items[i].parent; p >= 0 {
			items[p].kids = append(items[p].kids, i)
		}
	}
	return items
}

func init() {
	register("tree", &element{
		category: "views",
		doc:      "Records arranged in a tree, from the program or from node elements written in the file.",
		docs: map[string]string{
			"collapsed": "Whether only the roots are shown when the form opens.",
		},
		asserts: []AssertInfo{
			{Test: `not(column and node)`, Code: CodeConflict, Message: `<tree> lists either <column> elements (records from the program) or <node> elements (nodes from the file), not both`},
			{Test: `count(.//node) = count(distinct-values(.//node/string(@value)))`, Code: CodeConflict, Message: `<node> value is repeated in the tree`},
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"name": required(name), "caption": textRef, "enabled": lock(boolRef), "collapsed": boolLit, "onselect": event, "onopen": event,
		}),
		children: []string{"column", "node"},
		flow:     true, leaf: true, rowScope: true,
		check:     checkTree,
		rowFields: "Key string `sform:\"key\"`\n\tParent string `sform:\"parent\"`\n",
		bindField: bindTree,
		preview:   previewTreeField,
		fieldType: func(c Contract, name string) string {
			if !hasGrid(c, name) {
				return "sform.Tree[sform.TreeNode]"
			}
			return "sform.Tree[" + c.FormName + name + "Row]"
		},
		init: func(b *binding, n *Node, s staticState) {
			t := b.ext.(treeBinding)
			*t.selected() = -1
			t.state().collapsed = n.attrs["collapsed"].Raw == "true"
			if nodes := treeNodes(n); len(nodes) > 0 {
				fillTree(t, nodes)
			}
		},
		event:  treeEvent,
		render: renderTree, drawText: textTree,
		css: treeCSS, js: treeJS,
	})
}

// node: a node of a fixed tree. Nodes nest in one another; value is the key, label the text.
func init() {
	register("node", &element{attrs: map[string]attrSpec{"value": required(textLit), "caption": textLit, "collapsed": boolLit}, children: []string{"node"},
		doc: "A node of a tree written in the file; nodes inside it are its children.",
		docs: map[string]string{
			"value":     "The value the program gets when the user chooses the node.",
			"caption":   "The text the tree shows; the value when not given.",
			"collapsed": "Whether the node starts folded.",
		}})
}

// checkTree: columns describe the program's records, nodes are records from the file; one or the other. The node
// values are keys, so they may not repeat in the whole tree. A tree with nodes has no row struct.
func checkTree(p *parser, n *Node) {
	cols, nodes := treeColumns(n), treeNodes(n)
	if len(cols) > 0 && len(nodes) > 0 {
		p.fail(nodes[0].Line, CodeConflict, "<tree> lists either <column> elements (records from the program) or <node> elements (nodes from the file), not both")
	}
	listColumns(p, &Node{Kind: n.Kind, Children: cols})
	if len(nodes) == 0 {
		return
	}
	seen := map[string]bool{}
	var walk func(list []*Node)
	walk = func(list []*Node) {
		for _, nd := range list {
			if v := nd.attrs["value"].Raw; seen[v] {
				p.fail(nd.Line, CodeConflict, "<node> value %q is repeated in the tree", v)
			} else {
				seen[v] = true
			}
			walk(nd.Children)
		}
	}
	walk(nodes)
	name := n.attrs["name"].Raw
	p.contract.Grids = slices.DeleteFunc(p.contract.Grids, func(t GridContract) bool { return t.Name == name })
}

func treeColumns(n *Node) []*Node { return childrenOf(n, "column") }
func treeNodes(n *Node) []*Node   { return childrenOf(n, "node") }

// hasGrid reports whether the contract has a row struct for the element; a tree with nodes in the file has none.
func hasGrid(c Contract, name string) bool {
	return slices.ContainsFunc(c.Grids, func(t GridContract) bool { return t.Name == name })
}

// fillTree writes the nodes from the file as records, in the file's order, and collapses or expands those that
// say so.
func fillTree(t treeBinding, nodes []*Node) {
	rows, st := t.rowsValue(), t.state()
	var walk func(list []*Node, parent string)
	walk = func(list []*Node, parent string) {
		for _, nd := range list {
			v := nd.attrs["value"].Raw
			label := v
			if l, ok := nd.attrs["caption"]; ok {
				label = l.Raw
			}
			rows.Set(reflect.Append(rows, reflect.ValueOf(TreeNode{Value: v, Parent: parent, Caption: label})))
			if c, ok := nd.attrs["collapsed"]; ok {
				st.setOpen(v, c.Raw != "true")
			}
			walk(nd.Children, v)
		}
	}
	rows.Set(rows.Slice(0, 0))
	walk(nodes, "")
}

func bindTree(field reflect.Value, name string, c Contract) (*binding, string) {
	if !hasGrid(c, name) { // nodes in the file: the record is TreeNode
		missing := "missing field: " + name + " sform.Tree[sform.TreeNode], for the nodes the form file lists"
		t, ok := boundField[*Tree[TreeNode]](field)
		if !ok {
			return nil, missing
		}
		t.st.key, t.st.parent = 0, 1
		return &binding{ctl: &t.Control, ext: t}, ""
	}
	want := columnNames(c, name)
	missing := missingField(name, "Tree[R]", "a field tagged `sform:\"key\"`, a field of the same type tagged `sform:\"parent\"` and the fields: "+strings.Join(want, ", "))
	t, ok := boundField[treeBinding](field)
	if !ok {
		return nil, missing
	}
	rec := t.rowsValue().Type().Elem()
	if !showsFields(rec, want) {
		return nil, missing
	}
	st := t.state()
	st.key, st.parent = taggedField(rec, "key"), taggedField(rec, "parent")
	if st.key < 0 || st.parent < 0 || rec.Field(st.key).Type != rec.Field(st.parent).Type || !plainKey(rec.Field(st.key).Type) {
		return nil, missing
	}
	return &binding{ctl: t.control(), ext: t}, ""
}

// plainKey: the key is a text or an integer.
func plainKey(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	}
	return false
}

// treeEvent: toggle:<number> collapses or expands, select:<number> selects, open:<number> opens.
func treeEvent(rt *Runtime, n *Node, b *binding, arg string) {
	t := b.ext.(treeBinding)
	verb, rest, _ := strings.Cut(arg, ":")
	i, ok := eventIndex(rest, t.rowsValue().Len())
	if !ok {
		return
	}
	call := func(key string) {
		if h, ok := n.attrs[key]; ok {
			rt.method(h.Raw).Call([]reflect.Value{reflect.ValueOf(i)})
		}
	}
	choose := func() {
		if *t.selected() != i {
			*t.selected() = i
			call("onselect")
		}
	}
	rt.force[n.Key] = true
	switch verb {
	case "toggle":
		if it := treeItems(t)[i]; len(it.kids) > 0 {
			t.state().setOpen(it.key, !t.state().isOpen(it.key))
		}
	case "select":
		choose()
	case "open":
		choose()
		if i < t.rowsValue().Len() { // onselect may have replaced the list
			call("onopen")
		}
	}
}

func renderTree(r *renderer, n *Node, c ctx) {
	loc := r.st.loc()
	visible, enabled := r.clickable(n, c)
	_, opens := n.attrs["onopen"]
	r.tag("div", a("class", "sf-grid-wrap sf-browse sf-tree"), a("data-sf-node", n.Key), a("data-sf-tree", n.Key),
		on("data-sf-opens", opens), on("inert", !enabled), on("hidden", !visible))
	r.scrollArea(n, func() {
		caption := r.text(n, "caption")
		r.tag("table", a("class", "sf-grid"), a("role", "treegrid"), when(caption == "", a("aria-label", c.fallback)))
		if caption != "" {
			r.tag("caption")
			r.esc(caption)
			r.end("caption")
		}
		t := boundTree(r.st, n)
		fields := treeFields(n, t)
		var num map[string]bool
		if t != nil {
			num = map[string]bool{}
			for _, f := range fields {
				sf, _ := t.rowsValue().Type().Elem().FieldByName(f)
				_, num[f] = showable(sf.Type)
			}
		}
		if cols := treeColumns(n); len(cols) > 1 {
			r.b.WriteString("<thead><tr>")
			for _, col := range cols {
				r.tag("th", a("scope", "col"), when(num[col.attrs["field"].Raw], a("class", "sf-num")))
				r.esc(r.text(col, "caption"))
				r.b.WriteString("</th>")
			}
			r.b.WriteString("</tr></thead>\n")
		}
		r.b.WriteString("<tbody>\n")
		if t == nil || t.rowsValue().Len() == 0 {
			r.messageRow("sf-empty", max(len(fields), 1), loc.msg("no-rows"))
		} else {
			drawTree(r, n, t, fields, num)
		}
		r.b.WriteString("</tbody>\n")
		r.end("table")
	})
	r.end("div")
}

// drawTree writes the visible nodes: the roots and the children of expanded nodes. A stack instead of recursion,
// because the depth of the tree depends on the data.
func drawTree(r *renderer, n *Node, t treeBinding, fields []string, num map[string]bool) {
	type step struct{ row, level int }
	loc, rows, items, st := r.st.loc(), t.rowsValue(), treeItems(t), t.state()
	var stack []step
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].parent < 0 {
			stack = append(stack, step{i, 1})
		}
	}
	// The keyboard enters at the selected node, and when it is not visible, at the first one.
	focus, seen := *t.selected(), false
	for up := focus; up >= 0 && up < len(items); up = items[up].parent {
		if p := items[up].parent; p >= 0 && !st.isOpen(items[p].key) {
			focus = -1
			break
		}
	}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		it := items[at.row]
		open := len(it.kids) > 0 && st.isOpen(it.key)
		if open {
			for k := len(it.kids) - 1; k >= 0; k-- {
				stack = append(stack, step{it.kids[k], at.level + 1})
			}
		}
		tab := "-1"
		if at.row == focus || (!seen && (focus < 0 || focus >= len(items))) {
			tab = "0"
		}
		seen = true
		chosen := at.row == *t.selected()
		r.tag("tr", a("data-sf-item", strconv.Itoa(at.row)), a("id", fmt.Sprintf("%s-item-%d", r.id(n), at.row)), a("tabindex", tab),
			a("aria-level", strconv.Itoa(at.level)), a("aria-selected", strconv.FormatBool(chosen)),
			when(len(it.kids) > 0, a("aria-expanded", strconv.FormatBool(open))), when(chosen, a("class", "sf-selected")))
		for c, f := range fields {
			r.tag("td", when(c > 0 && num[f], a("class", "sf-num")))
			// The content in a block: when collapsing and expanding, the script animates its height, and the row follows it.
			r.b.WriteString(`<div class="sf-tree-cell">`)
			if c == 0 {
				// The indentation is empty elements, because the page has no styles in attributes; deeper than 12 it no longer
				// grows.
				r.b.WriteString(strings.Repeat(`<span class="sf-indent"></span>`, min(at.level-1, 12)))
				r.b.WriteString(`<span class="sf-twist" aria-hidden="true"></span>`)
			}
			r.esc(lookupField(rows.Index(at.row), f, loc))
			r.b.WriteString("</div></td>")
		}
		r.b.WriteString("</tr>\n")
	}
}

// treeFields are the fields of the columns; without columns in the file, the first field of the record that is
// neither the key nor the parent.
func treeFields(n *Node, t treeBinding) []string {
	cols := &Node{Kind: n.Kind, Children: treeColumns(n)}
	if t == nil {
		return recordFields(cols, nil)
	}
	return recordFields(cols, t.rowsValue().Type().Elem(), t.state().key, t.state().parent)
}

// boundTree is the program's tree; without a program (a file with values) a tree with nodes in the file shows them
// anyway.
func boundTree(st state, n *Node) treeBinding {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(treeBinding)
	}
	if nodes := treeNodes(n); len(nodes) > 0 {
		t := &Tree[TreeNode]{}
		t.st.key, t.st.parent = 0, 1
		t.st.collapsed = n.attrs["collapsed"].Raw == "true"
		fillTree(t, nodes)
		return t
	}
	return nil
}

// textTree: a table whose first column has the tree branches; a collapsed node has a mark and does not show its
// children.
func textTree(t *texter, n *Node, w int, c textCtx) block {
	tb := boundTree(t.st, n)
	fields := treeFields(n, tb)
	var head []string
	if cols := treeColumns(n); len(cols) > 1 {
		for _, col := range cols {
			head = append(head, t.text(col, "caption"))
		}
	}
	var rows [][]string
	var align []cellAlign
	if tb != nil && tb.rowsValue().Len() > 0 {
		loc, values, items, st := t.st.loc(), tb.rowsValue(), treeItems(tb), tb.state()
		align = make([]cellAlign, len(fields))
		for i, f := range fields {
			sf, _ := values.Type().Elem().FieldByName(f)
			if _, num := showable(sf.Type); num && i > 0 {
				align[i] = alignRight
			}
		}
		var walk func(row int, lead string, last, root bool)
		walk = func(row int, lead string, last, root bool) {
			it := items[row]
			open := len(it.kids) > 0 && st.isOpen(it.key)
			twig, next := "", lead
			if !root {
				twig, next = t.g.twigMid, lead+t.g.twigPass
				if last {
					twig, next = t.g.twigEnd, lead+"   "
				}
			}
			knob := ""
			if len(it.kids) > 0 {
				knob = map[bool]string{true: t.g.expanded, false: t.g.collapsed}[open] + " "
			}
			cellsOf := []string{}
			for i, f := range fields {
				v := lookupField(values.Index(row), f, loc)
				if i == 0 {
					v = lead + twig + knob + v
				}
				cellsOf = append(cellsOf, v)
			}
			rows = append(rows, cellsOf)
			if open {
				for k, kid := range it.kids {
					walk(kid, next, k == len(it.kids)-1, false)
				}
			}
		}
		for i := range items {
			if items[i].parent < 0 {
				walk(i, "", false, true)
			}
		}
	}
	if len(head) == 0 && len(rows) == 0 {
		head = []string{t.text(n, "caption")}
	}
	out := t.tabulate(head, rows, align, t.msg("no-rows"), w, func(i, j, width int) string { return t.cut(rows[i][j], width) })
	return t.partLabel(n, "caption", w, out)
}
