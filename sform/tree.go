package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Element <tree>: zapisy ułożone w drzewo. Program daje płaską listę, w której każdy zapis ma swój klucz
// i klucz rodzica (jak KeyField i ParentField w drzewach Delphi), a kolumny opisuje plik. Drzewo stałe
// (jak TTreeView wypełniony w projektancie) wymienia węzły w pliku elementami <node>; wtedy zapisem jest
// TreeNode, a listę układa biblioteka z pliku.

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

// treeState to stan widoku: co jest zwinięte. Klucze, nie numery, więc przetrwa podmianę Rows.
type treeState struct {
	key, parent int          // numery pól zapisu
	collapsed   bool         // od czego zaczyna węzeł, którego nikt nie ruszał
	flipped     map[any]bool // węzły w stanie odwrotnym niż początkowy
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

// treeBinding to to, co wiązanie musi wiedzieć o Tree[R] bez znajomości R.
type treeBinding interface {
	rowsValue() reflect.Value
	selected() *int
	control() *Control
	state() *treeState
}

// treeItem to miejsce zapisu w drzewie; parent to numer w Rows albo -1 dla korzenia.
type treeItem struct {
	key    any
	parent int
	kids   []int
}

// treeItems układa płaską listę w drzewo. Zapis z rodzicem, którego nie ma, zostaje korzeniem, a pętla
// (A pod B, B pod A) jest rozcinana na pierwszym zapisie, który do niej należy: żaden zapis nie ginie.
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
		doc: "Records arranged in a tree, from the program or from node elements written in the file.",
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

// node: węzeł drzewa stałego. Węzły zagnieżdżają się w sobie; value jest kluczem, label tekstem.
func init() {
	register("node", &element{attrs: map[string]attrSpec{"value": required(textLit), "caption": textLit, "collapsed": boolLit}, children: []string{"node"},
		doc: "A node of a tree written in the file; nodes inside it are its children.",
		docs: map[string]string{
			"value":     "The value the program gets when the user chooses the node.",
			"caption":   "The text the tree shows; the value when not given.",
			"collapsed": "Whether the node starts folded.",
		}})
}

// checkTree: kolumny opisują zapisy programu, węzły są zapisami z pliku; jedno albo drugie. Wartości węzłów
// są kluczami, więc nie mogą się powtarzać w całym drzewie. Drzewo z węzłami nie ma struktury wiersza.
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

// hasGrid mówi, czy kontrakt ma strukturę wiersza elementu; drzewo z węzłami w pliku jej nie ma.
func hasGrid(c Contract, name string) bool {
	return slices.ContainsFunc(c.Grids, func(t GridContract) bool { return t.Name == name })
}

// fillTree wpisuje węzły z pliku jako zapisy, w kolejności pliku, i zwija albo rozwija te, które to mówią.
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
	if !hasGrid(c, name) { // węzły w pliku: zapisem jest TreeNode
		missing := "missing field: " + name + " sform.Tree[sform.TreeNode], for the nodes the form file lists"
		if !field.IsValid() || !field.CanAddr() {
			return nil, missing
		}
		t, ok := field.Addr().Interface().(*Tree[TreeNode])
		if !ok {
			return nil, missing
		}
		t.st.key, t.st.parent = 0, 1
		return &binding{ctl: &t.Control, ext: t}, ""
	}
	want := columnNames(c, name)
	missing := fmt.Sprintf("missing field: %s sform.Tree[R], where the record struct R has a field tagged `sform:\"key\"`, a field of the same type tagged `sform:\"parent\"` and the fields: %s",
		name, strings.Join(want, ", "))
	if !field.IsValid() || !field.CanAddr() {
		return nil, missing
	}
	t, ok := field.Addr().Interface().(treeBinding)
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

// plainKey: kluczem jest tekst albo liczba całkowita.
func plainKey(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	}
	return false
}

// treeEvent: toggle:<numer> zwija albo rozwija, select:<numer> wskazuje, open:<numer> otwiera.
func treeEvent(rt *Runtime, n *Node, b *binding, arg string) {
	t := b.ext.(treeBinding)
	verb, rest, _ := strings.Cut(arg, ":")
	i, err := strconv.Atoi(rest)
	if err != nil || i < 0 || i >= t.rowsValue().Len() {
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
		if i < t.rowsValue().Len() { // onselect mogło podmienić listę
			call("onopen")
		}
	}
}

func renderTree(r *renderer, n *Node, c ctx) {
	loc := r.st.loc()
	visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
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
			r.tag("tr")
			r.tag("td", a("class", "sf-empty"), a("colspan", strconv.Itoa(max(len(fields), 1))))
			r.esc(loc.msg("no-rows"))
			r.b.WriteString("</td></tr>\n")
		} else {
			drawTree(r, n, t, fields, num)
		}
		r.b.WriteString("</tbody>\n")
		r.end("table")
	})
	r.end("div")
}

// drawTree wypisuje widoczne węzły: korzenie i dzieci rozwiniętych węzłów. Stos zamiast rekurencji, bo
// głębokość drzewa zależy od danych.
func drawTree(r *renderer, n *Node, t treeBinding, fields []string, num map[string]bool) {
	type step struct{ row, level int }
	loc, rows, items, st := r.st.loc(), t.rowsValue(), treeItems(t), t.state()
	var stack []step
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].parent < 0 {
			stack = append(stack, step{i, 1})
		}
	}
	// Klawiaturą wchodzi się na wskazany węzeł, a gdy go nie widać, na pierwszy.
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
			// Treść w bloku: przy zwijaniu i rozwijaniu skrypt animuje jego wysokość, a wiersz idzie za nią.
			r.b.WriteString(`<div class="sf-tree-cell">`)
			if c == 0 {
				// Wcięcie to puste elementy, bo strona nie ma stylów w atrybutach; głębsze niż 12 już nie rośnie.
				r.b.WriteString(strings.Repeat(`<span class="sf-indent"></span>`, min(at.level-1, 12)))
				r.b.WriteString(`<span class="sf-twist" aria-hidden="true"></span>`)
			}
			r.esc(lookupField(rows.Index(at.row), f, loc))
			r.b.WriteString("</div></td>")
		}
		r.b.WriteString("</tr>\n")
	}
}

// treeFields to pola kolumn; bez kolumn w pliku pierwsze pole zapisu, które nie jest kluczem ani rodzicem.
func treeFields(n *Node, t treeBinding) []string {
	cols := &Node{Kind: n.Kind, Children: treeColumns(n)}
	if t == nil {
		return recordFields(cols, nil)
	}
	return recordFields(cols, t.rowsValue().Type().Elem(), t.state().key, t.state().parent)
}

// boundTree to drzewo programu; bez programu (plik z wartościami) drzewo z węzłami w pliku i tak je pokazuje.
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

// textTree: tabela, której pierwsza kolumna ma gałęzie drzewa; zwinięty węzeł ma znacznik i nie pokazuje dzieci.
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
