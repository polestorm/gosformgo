package sform

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// The <grid> element (ADR 0012). This file holds the common part; browsing is in grid_browse.go, the filter
// in grid_filter.go, the layout in grid_layout.go, and editing in grid_edit.go.
// The rows belong to the field named after the grid; the column fields are fields of the row.

//go:embed assets/grid.css
var gridCSS string

//go:embed assets/grid.js
var gridJS string

// Grid is the program side of <grid>. R is the row: a struct with a field for every column, named like the
// column's field (or like the control in the column of an editable grid). Rows are plain data, so a new row
// is just a value.
//
// A grid shows Rows, or, when Source is set, the page of rows that Source returns; Rows then holds that
// page. A field of R tagged `sform:"key"` identifies the record, so the selection survives a new fetch.
type Grid[R any] struct {
	Rows     []R
	Selected int // index in Rows of the row the user is in, -1 when none
	Control

	// Source returns one page of rows in the asked order and the number of all rows. Call Refresh when
	// its rows change.
	Source func(q Query) (rows []R, total int, err error)
	// Totals holds the summary row of a grid with a Source, by field: the grid sees one page only, so
	// the program supplies them. A grid without a Source computes its summaries itself.
	Totals map[string]any

	errors map[string]string
	b      browseState
}

// Current returns the selected row, or nil when none is selected.
func (t *Grid[R]) Current() *R {
	if t.Selected < 0 || t.Selected >= len(t.Rows) {
		return nil
	}
	return &t.Rows[t.Selected]
}

// Remove deletes row i and keeps the selection on a row that still exists.
func (t *Grid[R]) Remove(i int) {
	if i < 0 || i >= len(t.Rows) {
		return
	}
	t.Rows = append(t.Rows[:i], t.Rows[i+1:]...)
	t.errors = nil
	t.b.dropRow(i)
	if t.Selected >= len(t.Rows) {
		t.Selected = len(t.Rows) - 1
	}
}

// SetError shows message next to the cell of the given row and column; an empty message removes it.
func (t *Grid[R]) SetError(row int, column, message string) {
	key := fmt.Sprintf("%d.%s", row, column)
	if message == "" {
		delete(t.errors, key)
		return
	}
	if t.errors == nil {
		t.errors = map[string]string{}
	}
	t.errors[key] = message
}

// ClearErrors removes every cell error.
func (t *Grid[R]) ClearErrors() { t.errors = nil }

func (t *Grid[R]) hasErrors() bool { return len(t.errors) > 0 }

func (t *Grid[R]) rowsValue() reflect.Value { return reflect.ValueOf(&t.Rows).Elem() }
func (t *Grid[R]) selected() *int           { return &t.Selected }
func (t *Grid[R]) control() *Control        { return &t.Control }
func (t *Grid[R]) hasSource() bool          { return t.Source != nil }
func (t *Grid[R]) cellError(row int, column string) string {
	return t.errors[fmt.Sprintf("%d.%s", row, column)]
}

// gridBinding is what the binding must know about Grid[R] without knowing R.
type gridBinding interface {
	rowsValue() reflect.Value
	selected() *int
	control() *Control
	cellError(row int, column string) string
	SetError(row int, column, message string)
	state() *browseState
	load(q Query) bool
	hasSource() bool
	rowHasError(row int) bool
	clearRowErrors(row int)
	removeRow(i int)
	totals() map[string]any
}

// gridState are the questions about rows that both the preview and the live program answer.
type gridState interface {
	rows(grid *Node) int
	selected(grid *Node) int
	cellText(grid *Node, row int, cell *Node) string
	cellBool(grid *Node, row int, cell *Node) bool
	cellError(grid *Node, row int, cell *Node) string
	browse(grid *Node) browseInfo
	browseCell(grid *Node, row int, field string) string
	actionState(grid, action *Node, row int) (visible, enabled bool)
	cellLocked(grid *Node, row int, field string) bool
}

func init() {
	register("grid", &element{
		category: "views",
		defaults: map[string]string{"editing": "row"},
		doc:      "A table of rows from the program, for browsing or for editing.",
		docs: map[string]string{
			"caption":         "The title of the table.",
			"columns":         "Where the columns of the table come from.",
			"columns=file":    "From the column elements in the file.",
			"columns=program": "From the program while the window is open (Window.SetColumns); the table is read-only.",
			"editable":        "Whether the user may edit the cells of the columns that allow it.",
			"insertable":      "Whether the user may add rows.",
			"deletable":       "Whether the user may delete rows.",
			"confirmdelete":   "A question the user must accept before a row is deleted.",
			"editing":         "How the rows turn into fields.",
			"editing=row":     "One row at a time, entered with F2, a double click, Enter or the Edit button.",
			"editing=always":  "Every row is fields all the time.",
			"multiselect":     "Whether the user may select many rows.",
			"dragselect":      "Whether the user may select or unselect rows by dragging over them; needs multiselect.",
			"nextonenter":     "Whether Enter moves to the next cell of the row.",
			"pagesize":        "The number of rows on one page; the table has numbered pages.",
			"onselect":        "The procedure called when the user selects a row; it gets the row number.",
			"onopen":          "The procedure called when the user opens a row with Enter or a double click; it gets the row number.",
			"onnewrow":        "The procedure called when a new row starts, to give it its first values.",
			"onpost":          "The procedure called when the user saves a row whose required cells are filled.",
			"ondelete":        "The procedure called when the user deletes a row.",
			"oncancel":        "The procedure called after the user drops the changes of a row.",
			"onchange":        "The procedure called when a cell changes; it gets the row number.",
		},
		asserts: []AssertInfo{
			{Test: `not(@dragselect and not(string(@multiselect) = 'true'))`, Code: CodeConflict, Message: `dragselect needs multiselect="true"`},
			{Test: `not(@confirmdelete and not(string(@deletable) = 'true'))`, Code: CodeConflict, Message: `confirmdelete needs deletable="true"`},
			{Test: `not(string(@editing) = 'always' and (@sortable or @filterable or @pagesize))`, Code: CodeConflict, Message: `sortable, filterable and pagesize do not go with editing="always"`},
			{Test: `not(string(@columns) = 'program' and column)`, Code: CodeConflict, Message: `a grid with columns="program" has no <column>`},
			{Test: `not(string(@columns) = 'program' and (@editable or @insertable or @deletable or @confirmdelete or string(@editing) = 'always' or @onnewrow or @onpost or @ondelete or @oncancel or @onchange))`, Code: CodeConflict, Message: `a grid with columns="program" is read-only`},
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"name": required(name), "caption": textRef, "enabled": lock(boolRef), "readonly": lock(boolRef), "onchange": event,
			"sortable": boolLit, "filterable": boolLit, "resizable": boolLit, "hideable": boolLit, "movable": boolLit, "pagesize": intLit,
			"editable": boolLit, "insertable": boolLit, "deletable": boolLit, "editing": enum("row", "always"), "multiselect": boolLit, "dragselect": boolLit, "nextonenter": boolLit,
			"columns":  enum("file", "program"),
			"onnewrow": event, "onpost": event, "ondelete": event, "oncancel": event, "onselect": event, "onopen": event,
		}, confirmDeleteAttrs),
		children: []string{"column", "action"},
		flow:     true, leaf: true, rowScope: true, plainEvents: []string{"oncancel"},
		check: func(p *parser, n *Node) {
			if _, ok := n.attrs["dragselect"]; ok && n.attrs["multiselect"].Raw != "true" {
				p.fail(n.Line, CodeConflict, `dragselect needs multiselect="true"`)
			}
			if _, ok := n.attrs["confirmdelete"]; ok && n.attrs["deletable"].Raw != "true" {
				p.fail(n.Line, CodeConflict, `confirmdelete needs deletable="true"`)
			}
			if n.attrs["columns"].Raw == "program" {
				programColumns(p, n)
			}
			if editAlways(n) {
				// Fields all the time: the rows stand in the program's order and all at once.
				for _, key := range []string{"sortable", "filterable", "pagesize"} {
					if _, ok := n.attrs[key]; ok {
						p.fail(n.Line, CodeConflict, `%s does not go with editing="always"`, key)
					}
				}
			}
		},
		bindField: bindGrid,
		complete:  completeGrid,
		said:      saidGrid,
		preview:   previewGridField,
		fieldType: func(c Contract, name string) string { return "sform.Grid[" + c.FormName + name + "Row]" },
		init: func(b *binding, n *Node, s staticState) {
			tb := b.ext.(gridBinding)
			*tb.selected() = -1
			st := tb.state()
			st.at, st.page, st.sort = -1, 1, fileSort(n)
			st.editing, st.pending = -1, -1
			st.pageSize, _ = strconv.Atoi(n.attrs["pagesize"].Raw)
		},
		setAttr: func(b *binding, attr, raw string) {
			if attr == "pagesize" { // a new page size counts pages from the start
				st := b.ext.(gridBinding).state()
				st.pageSize, _ = strconv.Atoi(raw)
				st.page = 1
			}
		},
		accept: acceptGrid,
		event:  gridEvent,
		attach: attachGrid,
		after:  afterGrid,
		keep:   keepGrid, restore: restoreGrid, settable: gridSettable,
		render: renderGrid, drawText: textGrid,
		css: scrollCSS + gridCSS,
		js:  scrollJS + gridJS,
	})
	register("column", &element{
		doc: "A column of a table: the field of the row it shows and, in an editable table, its editor.",
		docs: map[string]string{
			"field":         "The field of the row the column shows.",
			"caption":       "The header of the column.",
			"type":          "The editor of the cell in an editable table; it allows the options of that editor.",
			"type=edit":     "A text field.",
			"type=number":   "A number field.",
			"type=date":     "A date field.",
			"type=check":    "A check box.",
			"type=choice":   "A choice from a list.",
			"type=lookup":   "A field that finds a record.",
			"format":        "How the value is written, as on the field of the same type; on a column without type it makes the value a number.",
			"sorted":        "The order of the rows when the table opens.",
			"sorted=asc":    "From the smallest value.",
			"sorted=desc":   "From the largest value.",
			"summary":       "What the summary row under the table shows for the column.",
			"summary=sum":   "The sum.",
			"summary=count": "The number of rows with a value.",
			"summary=min":   "The smallest value.",
			"summary=max":   "The largest value.",
			"summary=avg":   "The average.",
			"editable":      "Whether the user may edit the cells of the column in an editable table.",
			"min":           "The smallest value allowed.",
			"max":           "The largest value allowed.",
			"step":          "The step of the arrows.",
			"as":            "How the user gives the number.",
			"as=field":      "Typed in a field.",
			"as=spinner":    "Typed, or changed step by step with up and down arrows.",
			"source":        "The name of the list or the search the program supplies.",
			"placeholder":   "A sample of the expected value, shown in the empty cell.",
		},
		attrs:    columnAttrs,
		attrsFor: columnAttrsFor,
		attrHint: func(key string) string {
			// An editor option without an editor kind: hint which kind it needs.
			var kinds []string
			for _, kind := range editorKinds {
				if _, ok := editorAttrs(kind)[key]; ok {
					kinds = append(kinds, `type="`+kind+`"`)
				}
			}
			if len(kinds) == 0 {
				return ""
			}
			return "; it needs " + strings.Join(kinds, " or ")
		},
		children:   []string{"item", "column"},
		innerNames: true,
		check: func(p *parser, n *Node) {
			// Column editor: the kind from the type attribute, the options from the column's attributes. Without type
			// the editor follows from the field type in the program. The editor is a child element of the column, so
			// that drawing and binding treat it like any control.
			field := n.attrs["field"]
			kind := n.attrs["type"].Raw
			items := n.Children
			n.Children = nil
			if kind == "" {
				for _, it := range items {
					need := "choice"
					if it.Kind == "column" {
						need = "lookup"
					}
					p.fail(it.Line, CodeConflict, "<%s> in a column needs type=%q", it.Kind, need)
				}
				return
			}
			for _, it := range items {
				if !vocabulary[kind].allows(it.Kind) {
					p.fail(it.Line, CodeConflict, "<%s> does not go with type=%q", it.Kind, kind)
					return
				}
			}
			editor := &Node{Kind: kind, Line: n.Line, Children: items, attrs: map[string]Value{"name": field}}
			for key := range editorAttrs(kind) {
				if v, ok := n.attrs[key]; ok {
					editor.attrs[key] = v
				}
			}
			if v, ok := n.attrs["required"]; ok {
				editor.attrs["required"] = v
			}
			if check := vocabulary[kind].check; check != nil {
				check(p, editor)
			}
			n.Children = []*Node{editor}
			// The type of the row field follows from the editor kind.
			if p.scope != nil {
				for i := range p.scope.columns {
					if p.scope.columns[i].Name == field.Raw {
						p.scope.columns[i].Element = kind
						for _, it := range childrenOf(editor, "column") {
							p.scope.columns[i].Columns = append(p.scope.columns[i].Columns, Field{Name: it.attrs["field"].Raw, Element: "column"})
						}
					}
				}
			}
		},
	})
	// Action on a row: a button in every row of a browse grid. It has no field of its own in the row.
	register("action", &element{
		doc: "A command of a table, shown beside it or in the row; it works like a button and gets the number of the row it is for.",
		docs: map[string]string{
			"caption": "The text of the command.",
		},
		ownEventsOnly: true,
		attrs: attrs(iconAttr, map[string]attrSpec{
			"name": required(name), "caption": required(textRef), "visible": boolRef, "enabled": lock(boolRef), "onclick": event,
		}),
		aside: true,
	})
}

// editorKinds are the editor kinds a column can name with the type attribute.
var editorKinds = []string{"edit", "number", "date", "check", "choice", "lookup"}

// columnAttrs are the attributes of every column; "required" does not depend on the editor kind.
var columnAttrs = attrs(hints, map[string]attrSpec{
	"caption": textRef, "visible": boolRef, "field": required(name), "sortable": boolLit, "sorted": enum("asc", "desc"), "filterable": boolLit,
	"resizable": boolLit, "hideable": boolLit, "movable": boolLit, "editable": boolLit, "readonly": lock(boolRef),
	"type": enum(editorKinds...), "required": boolLit, "summary": enum(summaryOps...),
})

// editorAttrs are the options of an editor of a given kind that may be written on a column: the attributes of
// that control without those that make no sense in a cell or belong to the column.
func editorAttrs(kind string) map[string]attrSpec {
	out := map[string]attrSpec{}
	for key, as := range vocabulary[kind].attrs { // without inherited ones: a column is not a container
		if key == "as" && kind == "number" { // the arrows fit in a cell, other forms of the controls do not
			out[key] = enum("field", "spinner")
			continue
		}
		switch key {
		case "name", "value", "visible", "enabled", "readonly", "width", "caption", "onchange", "lines", "secret", "as", "required", "hint", "onclick", "onenter", "onexit", "onhover", "multiple", "unit", "display", "vertical", "ticks":
			continue
		}
		if _, own := columnAttrs[key]; !own {
			out[key] = as
		}
	}
	return out
}

// columnAttrsFor adds to the column attributes the options of the editor named by type.
func columnAttrsFor(raw []xml.Attr) map[string]attrSpec {
	for _, ra := range raw {
		if ra.Name.Local == "type" && ra.Name.Space == "" && slices.Contains(editorKinds, ra.Value) {
			return attrs(editorAttrs(ra.Value), columnAttrs)
		}
	}
	return attrs(columnAttrs, numberShown)
}

// numberShown are the options of a column without type that say how to show a number: the same as on <number> (ADR 0049).
var numberShown = map[string]attrSpec{"format": enum("money", "quantity"), "decimals": intUpTo(maxPlaces)}

// markNumbers marks in the contract the columns without type that say how to show a number.
func markNumbers(grid *Node, columns []Field) {
	for i, f := range columns {
		if col := columnOf(grid, f.Name); col != nil && f.Element == "column" {
			columns[i].Number = showsNumber(col)
		}
	}
}

// showsNumber: a column without type says how to show a number, so the row field must be a number.
func showsNumber(col *Node) bool {
	if col.attrs["type"].Raw != "" {
		return false
	}
	_, format := col.attrs["format"]
	_, decimals := col.attrs["decimals"]
	return format || decimals
}

// cellType is the type of the row field for the control in a column.
func cellType(element string) string {
	switch spec := vocabulary[element]; {
	case spec.boolValue:
		return "bool"
	case spec.cell != nil:
		return spec.cell.goName
	}
	return "string"
}

// cellGoType returns nil for a column with a field: the program chooses the type, as long as the grid can show it.
func cellGoType(element string) reflect.Type {
	switch spec := vocabulary[element]; {
	case element == "column" || spec.record:
		return nil
	case spec.boolValue:
		return reflect.TypeFor[bool]()
	case spec.cell != nil:
		return spec.cell.typ
	}
	return reflect.TypeFor[string]()
}

// A preview without a program has no rows: the grid shows the headers alone.
func (s staticState) rows(*Node) int                     { return 0 }
func (s staticState) selected(*Node) int                 { return -1 }
func (s staticState) cellText(*Node, int, *Node) string  { return "" }
func (s staticState) cellBool(*Node, int, *Node) bool    { return false }
func (s staticState) cellError(*Node, int, *Node) string { return "" }

func (rt *Runtime) rows(grid *Node) int {
	return rt.bound[grid.Key].ext.(gridBinding).rowsValue().Len()
}

func (rt *Runtime) selected(grid *Node) int {
	return *rt.bound[grid.Key].ext.(gridBinding).selected()
}

func (rt *Runtime) cell(grid *Node, row int, cell *Node) reflect.Value {
	return rt.bound[grid.Key].ext.(gridBinding).rowsValue().Index(row).FieldByName(cell.attrs["name"].Raw)
}

func (rt *Runtime) cellText(grid *Node, row int, cell *Node) string {
	f := rt.cell(grid, row, cell)
	if codec := vocabulary[cell.Kind].cell; codec != nil {
		return showCell(codec, f, cell, rt.locale())
	}
	if f.Kind() == reflect.String {
		if pretty := vocabulary[cell.Kind].pretty; pretty != nil {
			return pretty(cell, f.String())
		}
		return f.String()
	}
	text, _ := recordText(f) // a notation in a cell: it shows the way it describes itself
	return text
}

func (rt *Runtime) cellBool(grid *Node, row int, cell *Node) bool {
	f := rt.cell(grid, row, cell)
	return f.Kind() == reflect.Bool && f.Bool()
}

func (rt *Runtime) cellError(grid *Node, row int, cell *Node) string {
	return rt.bound[grid.Key].ext.(gridBinding).cellError(row, cell.attrs["name"].Raw)
}

// bindGrid checks the grid field: Grid[R], where R has a field for every control in the columns.
func bindGrid(field reflect.Value, name string, c Contract) (*binding, string) {
	var columns []Field
	for _, t := range c.Grids {
		if t.Name == name && t.Program && !columnsGiven(field) {
			return nil, fmt.Sprintf(`<grid> %s has columns="program": its columns come from a program without a Go struct (App.AddProgram), not from a field`, name)
		}
		if t.Name == name {
			columns = t.Columns
		}
	}
	var want []string
	for _, col := range columns {
		if col.Number {
			want = append(want, col.Name+" (number)")
			continue
		}
		if cellGoType(col.Element) == nil {
			want = append(want, col.Name+" (text, number, date or bool)")
			continue
		}
		want = append(want, col.Name+" "+cellType(col.Element))
	}
	missing := missingField(name, "Grid[R]", "the fields: "+strings.Join(want, "; "))
	tb, ok := boundField[gridBinding](field)
	if !ok {
		return nil, missing
	}
	row := tb.rowsValue().Type().Elem()
	if row.Kind() != reflect.Struct {
		return nil, missing
	}
	for _, col := range columns {
		f, ok := row.FieldByName(col.Name)
		if !ok || !f.IsExported() {
			return nil, missing
		}
		if want := cellGoType(col.Element); want != nil && valueType(f.Type) != want {
			return nil, missing
		} else if can, num := showable(f.Type); want == nil && (!can || col.Number && !num) {
			return nil, missing
		}
	}
	// A field with the `sform:"key"` tag recognises the record after the page is fetched again.
	tb.state().key = -1
	for i := range row.NumField() {
		if f := row.Field(i); f.Tag.Get("sform") == "key" && f.IsExported() && f.Type.Comparable() {
			tb.state().key = i
		}
	}
	return &binding{ctl: tb.control(), ext: tb}, ""
}

// acceptGrid accepts the selected row and the cell values; it returns the changes, one per changed row.
func acceptGrid(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	tb := b.ext.(gridBinding)
	rows := tb.rowsValue()
	var changed []change
	if sel, ok := values[n.Key].(float64); ok && seen.clickable[n.Key] {
		if i := int(sel); i >= -1 && i < rows.Len() && i != *tb.selected() {
			*tb.selected() = i
			touched[n.Key] = true
			if _, ok := n.attrs["onselect"]; ok && i >= 0 {
				changed = append(changed, change{n: n, row: i, event: "onselect", alive: func() bool { return i < tb.rowsValue().Len() }})
			}
		}
	}
	if seen.clickable[n.Key] {
		acceptChecked(n, tb, values, touched)
	}
	return append(acceptCells(rt, n, tb, values, seen), changed...)
}

func renderGrid(r *renderer, n *Node, c ctx) { renderBrowse(r, n, c) }

// textGrid: columns in the user's order, without hidden ones; the visible page of rows, numbers to the right, yes
// or no as the mark of a check box. A value that does not fit has a footnote with the row number.
func textGrid(t *texter, n *Node, w int, c textCtx) block {
	st := t.st.(gridState)
	info := st.browse(n)
	loc := t.st.loc()
	var fields []string
	labels := map[string]string{}
	hideable := map[string]bool{}
	for _, col := range gridColumns(n) {
		if !t.st.boolProp(col, "visible", true) {
			continue
		}
		f := col.attrs["field"].Raw
		label := t.text(col, "caption")
		if label == "" {
			label = f
		}
		fields, labels[f], hideable[f] = append(fields, f), label, columnAllows(n, col, "hideable")
	}
	if len(gridColumns(n)) == 0 {
		for _, f := range info.fields {
			fields, labels[f], hideable[f] = append(fields, f), info.label(f), n.attrs["hideable"].Raw == "true"
		}
	}
	all := arrange(info.order, fields)
	fields = fields[:0]
	for _, f := range all {
		if !(hideable[f] && info.hidden[f]) {
			fields = append(fields, f)
		}
	}
	if len(fields) == 0 && len(all) > 0 {
		fields = all[:1]
	}
	head := make([]string, len(fields))
	align := make([]cellAlign, len(fields))
	for j, f := range fields {
		head[j] = labels[f]
		switch cellClass(info.num[f], info.kind[f]) {
		case "sf-num":
			align[j] = alignRight
		case "sf-mark":
			align[j] = alignCenter
		}
	}
	rows := make([][]string, len(info.rows))
	for at, i := range info.rows {
		for _, f := range fields {
			text := st.browseCell(n, i, f)
			if info.kind[f] == kindOfBool {
				text = t.mark(false, text == loc.msg("cell-yes"), true)
			}
			if note, _ := gridDue(t.st, n, i, f); note != "" {
				text += " " + note
			}
			rows[at] = append(rows[at], text)
		}
	}
	out := t.tabulate(head, rows, align, t.msg("no-rows"), w, func(i, j, width int) string {
		return t.fitAt(n, strconv.Itoa(info.first+i)+t.g.path+labels[fields[j]], rows[i][j], width)
	})
	if info.pages > 1 {
		out = append(out, t.cut(fmt.Sprintf("%d%s%d %s %d", info.first, t.g.span, info.first+len(info.rows)-1, loc.msg("of"), info.total), w))
	}
	return t.partLabel(n, "caption", w, out)
}

// columnsGiven: the field is a grid whose row type sform makes, a program's or the preview's, not a Go Grid[R].
func columnsGiven(field reflect.Value) bool {
	switch field.Addr().Interface().(type) {
	case *programGrid, *previewGrid:
		return true
	}
	return false
}

// gridEditing are the attributes of editing rows, which a grid with columns="program" cannot have (ADR 0068).
var gridEditing = []string{"editable", "insertable", "deletable", "confirmdelete", "onnewrow", "onpost", "ondelete", "oncancel", "onchange"}

// programColumns checks a grid whose columns the program gives (ADR 0068): no <column>, nothing of editing; the
// contract says the program gives the columns.
func programColumns(p *parser, n *Node) {
	if len(gridColumns(n)) > 0 {
		p.fail(gridColumns(n)[0].Line, CodeConflict, `a grid with columns="program" has no <column>`)
	}
	for _, key := range gridEditing {
		if _, ok := n.attrs[key]; ok {
			p.fail(n.Line, CodeConflict, `a grid with columns="program" is read-only: %s does not go with it`, key)
		}
	}
	if editAlways(n) {
		p.fail(n.Line, CodeConflict, `a grid with columns="program" is read-only: editing="always" does not go with it`)
	}
	for i := range p.contract.Grids {
		if p.contract.Grids[i].Name == n.attrs["name"].Raw {
			p.contract.Grids[i].Program = true
		}
	}
}
