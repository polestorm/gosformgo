package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Element <table> (ADR 0012). Ten plik trzyma część wspólną i tabelę edytowalną z kontrolką w każdej kolumnie
// (zapis tymczasowy do etapu 4c); tabela przeglądowa jest w table_browse.go.
// Wiersze należą do pola o nazwie tabeli; nazwy kontrolek w kolumnach i pola kolumn to pola wiersza.

//go:embed assets/table.css
var tableCSS string

//go:embed assets/table.js
var tableJS string

// Table is the program side of <table>. R is the row: a struct with a field for every column, named like the
// column's field (or like the control in the column of an editable table). Rows are plain data, so a new row
// is just a value.
//
// A table shows Rows, or, when Source is set, the page of rows that Source returns; Rows then holds that
// page. A field of R tagged `sform:"key"` identifies the record, so the selection survives a new fetch.
type Table[R any] struct {
	Rows     []R
	Selected int // index in Rows of the row the user is in, -1 when none
	Control

	// Source returns one page of rows in the asked order and the number of all rows. Call Refresh when
	// its rows change.
	Source func(q Query) (rows []R, total int, err error)

	errors map[string]string
	b      browseState
}

// Current returns the selected row, or nil when none is selected.
func (t *Table[R]) Current() *R {
	if t.Selected < 0 || t.Selected >= len(t.Rows) {
		return nil
	}
	return &t.Rows[t.Selected]
}

// Remove deletes row i and keeps the selection on a row that still exists.
func (t *Table[R]) Remove(i int) {
	if i < 0 || i >= len(t.Rows) {
		return
	}
	t.Rows = append(t.Rows[:i], t.Rows[i+1:]...)
	t.errors = nil
	if t.Selected >= len(t.Rows) {
		t.Selected = len(t.Rows) - 1
	}
}

// SetError shows message next to the cell of the given row and column; an empty message removes it.
func (t *Table[R]) SetError(row int, column, message string) {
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
func (t *Table[R]) ClearErrors() { t.errors = nil }

func (t *Table[R]) rowsValue() reflect.Value { return reflect.ValueOf(&t.Rows).Elem() }
func (t *Table[R]) selected() *int           { return &t.Selected }
func (t *Table[R]) control() *Control        { return &t.Control }
func (t *Table[R]) hasSource() bool          { return t.Source != nil }
func (t *Table[R]) cellError(row int, column string) string {
	return t.errors[fmt.Sprintf("%d.%s", row, column)]
}

// tableBinding to to, co wiązanie musi wiedzieć o Table[R] bez znajomości R.
type tableBinding interface {
	rowsValue() reflect.Value
	selected() *int
	control() *Control
	cellError(row int, column string) string
	SetError(row int, column, message string)
	state() *browseState
	load(q Query) bool
	hasSource() bool
}

// tableState to pytania o wiersze, na które odpowiada i podgląd, i żywy program.
type tableState interface {
	rows(table *Node) int
	selected(table *Node) int
	cellText(table *Node, row int, cell *Node) string
	cellBool(table *Node, row int, cell *Node) bool
	cellError(table *Node, row int, cell *Node) string
	browse(table *Node) browseInfo
	browseCell(table *Node, row int, field string) string
	actionState(table, action *Node, row int) (visible, enabled bool)
}

func init() {
	register("table", &element{
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"name": required(name), "caption": textRef, "enabled": boolRef, "readonly": boolRef, "onchange": event,
			"sortable": boolLit, "filterable": boolLit, "resizable": boolLit, "hideable": boolLit, "movable": boolLit, "pagesize": intLit, "onselect": event, "onopen": event,
		}),
		children: []string{"column", "action"},
		flow:     true, leaf: true, rowScope: true,
		check: func(p *parser, n *Node) {
			cols := tableColumns(n)
			browse := isBrowse(n)
			for _, col := range cols {
				if (col.attrs["field"].Raw != "") != browse {
					p.fail(col.Line, CodeConflict, "a table has either columns with a field or columns with a control, not both")
				}
			}
			if !browse {
				for _, key := range []string{"sortable", "filterable", "resizable", "hideable", "movable", "pagesize", "onopen"} {
					if _, ok := n.attrs[key]; ok {
						p.fail(n.Line, CodeConflict, "%s needs a table whose columns name a field", key)
					}
				}
				for _, action := range tableActions(n) {
					p.fail(action.Line, CodeMisplacedElement, "<action> needs a table whose columns name a field")
				}
			} else if _, ok := n.attrs["onchange"]; ok {
				p.fail(n.Line, CodeConflict, "onchange needs a table with a control in every column")
			}
		},
		bindField: bindTable,
		fieldType: func(form, name string) string { return "sform.Table[" + form + name + "Row]" },
		init: func(b *binding, n *Node, s staticState) {
			tb := b.ext.(tableBinding)
			*tb.selected() = -1
			st := tb.state()
			st.at, st.page, st.sort = -1, 1, fileSort(n)
			st.pageSize, _ = strconv.Atoi(n.attrs["pagesize"].Raw)
		},
		accept: acceptTable,
		event:  tableEvent,
		keep:   keepTable, restore: restoreTable, settable: tableSettable,
		render: renderTable,
		css:    tableCSS,
		js:     tableJS,
	})
	register("column", &element{
		attrs: attrs(hints, map[string]attrSpec{
			"label": textRef, "visible": boolRef, "field": name, "sortable": boolLit, "sorted": enum("asc", "desc"), "filterable": boolLit,
			"resizable": boolLit, "hideable": boolLit, "movable": boolLit,
		}),
		children: []string{"@control"},
		check: func(p *parser, n *Node) {
			if n.attrs["field"].Raw != "" {
				if len(n.Children) != 0 {
					p.fail(n.Line, CodeConflict, "<column> with a field cannot hold a control yet")
				}
				return
			}
			for _, key := range []string{"sortable", "sorted", "filterable", "resizable", "hideable", "movable"} {
				if _, ok := n.attrs[key]; ok {
					p.fail(n.Line, CodeConflict, "%s needs a column with a field", key)
				}
			}
			if len(n.Children) != 1 {
				p.fail(n.Line, CodeConflict, "<column> names a field or holds exactly one control")
			}
			for _, cell := range n.Children {
				if vocabulary[cell.Kind].noCell {
					p.fail(cell.Line, CodeMisplacedElement, "<%s> is not allowed in a column", cell.Kind)
				}
				if _, ok := cell.attrs["onchange"]; ok {
					p.fail(cell.Line, CodeConflict, "a control in a column cannot have its own onchange; use the table's onchange")
				}
			}
		},
	})
	// Akcja na wierszu: przycisk w każdym wierszu tabeli przeglądowej. Nie ma swojego pola w wierszu.
	register("action", &element{
		attrs: map[string]attrSpec{
			"name": required(name), "caption": required(textRef), "visible": boolRef, "enabled": boolRef, "onclick": event,
		},
		aside: true,
	})
}

// cellType to typ pola wiersza dla kontrolki w kolumnie.
func cellType(element string) string {
	switch spec := vocabulary[element]; {
	case spec.boolValue:
		return "bool"
	case spec.cell != nil:
		return spec.cell.goName
	}
	return "string"
}

// cellGoType zwraca nil dla kolumny z polem: typ wybiera program, byle tabela umiała go pokazać.
func cellGoType(element string) reflect.Type {
	switch spec := vocabulary[element]; {
	case element == "column":
		return nil
	case spec.boolValue:
		return reflect.TypeFor[bool]()
	case spec.cell != nil:
		return spec.cell.typ
	}
	return reflect.TypeFor[string]()
}

// Podgląd bez programu nie ma wierszy: tabela pokazuje same nagłówki.
func (s staticState) rows(*Node) int                     { return 0 }
func (s staticState) selected(*Node) int                 { return -1 }
func (s staticState) cellText(*Node, int, *Node) string  { return "" }
func (s staticState) cellBool(*Node, int, *Node) bool    { return false }
func (s staticState) cellError(*Node, int, *Node) string { return "" }

func (rt *Runtime) rows(table *Node) int {
	return rt.bound[table.Key].ext.(tableBinding).rowsValue().Len()
}

func (rt *Runtime) selected(table *Node) int {
	return *rt.bound[table.Key].ext.(tableBinding).selected()
}

func (rt *Runtime) cell(table *Node, row int, cell *Node) reflect.Value {
	return rt.bound[table.Key].ext.(tableBinding).rowsValue().Index(row).FieldByName(cell.attrs["name"].Raw)
}

func (rt *Runtime) cellText(table *Node, row int, cell *Node) string {
	f := rt.cell(table, row, cell)
	if codec := vocabulary[cell.Kind].cell; codec != nil {
		return codec.show(f, cell, rt.locale())
	}
	if f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}

func (rt *Runtime) cellBool(table *Node, row int, cell *Node) bool {
	f := rt.cell(table, row, cell)
	return f.Kind() == reflect.Bool && f.Bool()
}

func (rt *Runtime) cellError(table *Node, row int, cell *Node) string {
	return rt.bound[table.Key].ext.(tableBinding).cellError(row, cell.attrs["name"].Raw)
}

// bindTable sprawdza pole tabeli: Table[R], gdzie R ma pole dla każdej kontrolki w kolumnach.
func bindTable(field reflect.Value, name string, c Contract) (*binding, string) {
	var columns []Field
	for _, t := range c.Tables {
		if t.Name == name {
			columns = t.Columns
		}
	}
	var want []string
	for _, col := range columns {
		if cellGoType(col.Element) == nil {
			want = append(want, col.Name+" (text, number, date or bool)")
			continue
		}
		want = append(want, col.Name+" "+cellType(col.Element))
	}
	missing := fmt.Sprintf("missing field: %s sform.Table[R], where the row struct R has: %s", name, strings.Join(want, "; "))
	if !field.IsValid() || !field.CanAddr() {
		return nil, missing
	}
	tb, ok := field.Addr().Interface().(tableBinding)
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
		if want := cellGoType(col.Element); want != nil && f.Type != want {
			return nil, missing
		} else if can, _ := showable(f.Type); want == nil && !can {
			return nil, missing
		}
	}
	// Pole ze znacznikiem `sform:"key"` rozpoznaje rekord po ponownym pobraniu strony.
	tb.state().key = -1
	for i := range row.NumField() {
		if f := row.Field(i); f.Tag.Get("sform") == "key" && f.IsExported() && f.Type.Comparable() {
			tb.state().key = i
		}
	}
	return &binding{ctl: tb.control(), ext: tb}, ""
}

// acceptTable przyjmuje wskazany wiersz i wartości komórek; zwraca zmiany, po jednej na zmieniony wiersz.
func acceptTable(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	tb := b.ext.(tableBinding)
	rows := tb.rowsValue()
	if sel, ok := values[n.Key].(float64); ok && seen.clickable[n.Key] {
		if i := int(sel); i >= -1 && i < rows.Len() && i != *tb.selected() {
			*tb.selected() = i
			touched[n.Key] = true
			if _, ok := n.attrs["onselect"]; ok && i >= 0 {
				return []change{{n: n, row: i, event: "onselect", alive: func() bool { return i < tb.rowsValue().Len() }}}
			}
		}
	}
	if isBrowse(n) {
		return nil // nie ma komórek do przyjęcia
	}
	var changed []change
	for i := range rows.Len() {
		rowChanged := false
		for _, col := range tableColumns(n) {
			cell := col.Children[0]
			name := cell.attrs["name"].Raw
			raw, sent := values[fmt.Sprintf("%s.%d.%s", n.Key, i, name)]
			if !sent || !seen.editable[cell.Key] {
				continue
			}
			f := rows.Index(i).FieldByName(name)
			switch val := raw.(type) {
			case bool:
				if f.Kind() == reflect.Bool && f.Bool() != val {
					f.SetBool(val)
					rowChanged = true
				}
			case string:
				if codec := vocabulary[cell.Kind].cell; codec != nil {
					loc := rt.locale()
					was := codec.show(f, cell, loc)
					if was == val {
						continue
					}
					v, ok := codec.read(val, cell)
					if !ok {
						// Komórka wraca do wartości programu; komunikat mówi dlaczego.
						if codec.bad != "" {
							tb.SetError(i, name, loc.msg(codec.bad))
						}
						rt.force[n.Key] = true
						continue
					}
					if codec.bad != "" && tb.cellError(i, name) == loc.msg(codec.bad) {
						tb.SetError(i, name, "")
					}
					f.Set(v)
					now := codec.show(f, cell, loc)
					if now != was {
						rowChanged = true
					}
					if now != val {
						rt.force[n.Key] = true // strona pokazuje zapis użytkownika, program przyjął inny
					}
					continue
				}
				if f.Kind() != reflect.String || f.String() == val {
					continue
				}
				if valid := vocabulary[cell.Kind].valid; valid != nil && !valid(rt, cell, val) {
					continue
				}
				f.SetString(val)
				rowChanged = true
			}
		}
		if rowChanged {
			// Wcześniejsza procedura mogła usunąć wiersz, zanim przyjdzie kolej na jego zdarzenie.
			changed = append(changed, change{n: n, row: i, alive: func() bool { return i < tb.rowsValue().Len() }})
			touched[n.Key] = true
		}
	}
	return changed
}

// table rysuje tabelę jako jedną jednostkę: po zmianie w dowolnej komórce program odsyła ją całą, a strona
// przywraca fokus po identyfikatorze komórki. Kontrolka w kolumnie to zwykła kontrolka; jej wartość i błąd
// pochodzą z wiersza.
func renderTable(r *renderer, n *Node, c ctx) {
	if isBrowse(n) {
		renderBrowse(r, n, c)
		return
	}
	st := r.st.(tableState)
	visible := r.st.boolProp(n, "visible", true)
	enabled := r.st.boolProp(n, "enabled", true)
	readonly := r.st.boolProp(n, "readonly", false)
	reachable := c.shown && visible
	r.snap.clickable[n.Key] = reachable // wolno wskazać wiersz
	selected := st.selected(n)

	type column struct {
		cell     *Node
		name     string
		label    string
		class    string
		enabled  bool
		readonly bool
	}
	var cols []column
	for _, col := range tableColumns(n) {
		cell := col.Children[0]
		if !r.st.boolProp(col, "visible", true) || !r.st.boolProp(cell, "visible", true) {
			r.snap.editable[cell.Key] = false
			continue
		}
		co := column{
			cell: cell, name: cell.attrs["name"].Raw, label: r.text(col, "label"), class: strings.TrimSpace(r.sizing(col)),
			enabled:  enabled && r.st.boolProp(cell, "enabled", true),
			readonly: readonly || r.st.boolProp(cell, "readonly", false),
		}
		r.snap.editable[cell.Key] = reachable && co.enabled && !co.readonly
		cols = append(cols, co)
	}

	r.tag("div", a("class", "sf-table-wrap"), a("data-sf-node", n.Key), a("data-sf-table", n.Key),
		a("data-sf-selected", strconv.Itoa(selected)), on("hidden", !visible))
	r.tag("table", a("class", "sf-table"), a("id", r.id(n)))
	r.b.WriteString("\n")
	if caption := r.text(n, "caption"); caption != "" {
		r.tag("caption")
		r.esc(caption)
		r.end("caption")
	}
	r.b.WriteString("<thead><tr>")
	for _, co := range cols {
		r.tag("th", a("scope", "col"), opt("class", co.class))
		r.esc(co.label)
		if r.lit(co.cell, "required") == "true" {
			r.b.WriteString(` <span class="sf-req" aria-hidden="true">*</span>`)
		}
		r.b.WriteString("</th>")
	}
	r.b.WriteString("</tr></thead>\n<tbody>\n")
	for i := range st.rows(n) {
		r.tag("tr", a("data-sf-row", strconv.Itoa(i)), when(i == selected, a("class", "sf-selected")))
		r.b.WriteString("\n")
		for _, co := range cols {
			ct := control{
				n: co.cell, named: true, aria: co.label,
				id:      fmt.Sprintf("%s-%d-%s", r.id(n), i, co.name),
				key:     fmt.Sprintf("%s.%d.%s", n.Key, i, co.name),
				value:   st.cellText(n, i, co.cell),
				checked: st.cellBool(n, i, co.cell),
				enabled: co.enabled, readonly: co.readonly,
				err: st.cellError(n, i, co.cell),
			}
			r.tag("td")
			vocabulary[co.cell.Kind].input(r, ct)
			if ct.err != "" {
				r.tag("div", a("class", "sf-error"), a("id", ct.id+"-err"), a("role", "alert"))
				r.esc(ct.err)
				r.end("div")
			}
			r.end("td")
		}
		r.end("tr")
	}
	r.b.WriteString("</tbody>\n")
	r.end("table")
	r.end("div")
}
