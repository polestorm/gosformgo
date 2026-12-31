package sform

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Grids of a program without a Go struct (ADR 0047, step 3). A row is a struct assembled at run time: a field for
// each column (the type from the editor or given by the program) and a hidden key field Key_, an opaque text of the
// program. The grid field is programGrid, which like the preview grid holds the rows in a reflect.Value, and takes
// the pages from the program (GridProgram.Rows).

// GridProgram is what a Program also has when its forms have grids (ADR 0047). The grid shows the page of rows
// Rows returns; the program sorts, filters and pages them itself from the Query, which carries them as data.
type GridProgram interface {
	// Columns gives the types of the columns of a grid that have no editor (type="…"); a column with an
	// editor has the type of its editor.
	Columns(form, grid string) map[string]Type
	// Rows returns one page of rows of the grid in the asked order and the number of all rows.
	Rows(w *Window, grid string, q Query) ([]Row, int, error)
}

// Type is the type of a value of a program without a Go struct, as Window.Get gives it.
type Type string

// The types of values: text is a string, int an int64, decimal a Decimal, bool a bool, date and datetime a
// time.Time (a date at midnight; a date with time as the wall clock shows it).
const (
	TypeText     Type = "text"
	TypeInt      Type = "int"
	TypeDecimal  Type = "decimal"
	TypeBool     Type = "bool"
	TypeDate     Type = "date"
	TypeDateTime Type = "datetime"
)

// Number and date are pointers: nil is an empty cell, not 0 (ADR 0050).
var programTypes = map[Type]reflect.Type{
	TypeText: reflect.TypeFor[string](), TypeInt: reflect.TypeFor[*int64](), TypeDecimal: reflect.PointerTo(decimalType),
	TypeBool: reflect.TypeFor[bool](), TypeDate: reflect.PointerTo(timeType), TypeDateTime: reflect.PointerTo(timeType),
}

// Row is one row of a grid: the key the program gives it, opaque to sform and returned unchanged in events,
// and its values by column.
type Row struct {
	Key    string
	Values map[string]any
}

// rowKey is the key field in a row; a name with an underscore will not clash with a column (nameRe).
const rowKey = "Key_"

// programGrid is a grid field in the window struct of a program without a Go struct.
type programGrid struct {
	Grid[struct{}]
	all  reflect.Value // []row
	name string
	d    *programWindow
	// program: the program gives the columns (columns="program", ADR 0068); cols are those it gave last, and the
	// row field of cols[i] is "C<i>".
	program bool
	cols    []Column
}

// Column is one column of a grid whose columns the program gives while the window is open (columns="program",
// ADR 0068).
type Column struct {
	// Name is the column in Query and Row.Values: any text, unique in the list, such as a database column.
	Name string
	// Caption is the header; empty means the name.
	Caption string
	Type    Type
	// Width is "" (as wide as the values), "narrow", "wide" or "fill", as on <column>.
	Width string
}

// The limits of grids with columns from the program (ADR 0068 point 7). Rows are structs made by reflect.StructOf,
// which Go never frees, so one type serves every list with the same column types in the same order.
const (
	maxProgramColumns = 500
	maxColumnTypes    = 4096
)

var columnTypes struct {
	sync.Mutex
	of    map[string]reflect.Type
	limit int // maxColumnTypes; a test lowers it
}

// columnRowType is the row type for a list of columns: the key, then C0, C1… in the types of the columns.
func columnRowType(cols []Column) (reflect.Type, error) {
	var sig strings.Builder
	fields := []reflect.StructField{{Name: rowKey, Type: reflect.TypeFor[string](), Tag: `sform:"key"`}}
	for i, c := range cols {
		sig.WriteString(string(c.Type) + ",")
		fields = append(fields, reflect.StructField{Name: "C" + strconv.Itoa(i), Type: programTypes[c.Type]})
	}
	columnTypes.Lock()
	defer columnTypes.Unlock()
	if t, ok := columnTypes.of[sig.String()]; ok {
		return t, nil
	}
	if columnTypes.of == nil {
		columnTypes.of, columnTypes.limit = map[string]reflect.Type{}, maxColumnTypes
	}
	if len(columnTypes.of) >= columnTypes.limit {
		return nil, &Error{Code: CodeTooLarge, Message: fmt.Sprintf("more than %d different lists of column types", columnTypes.limit)}
	}
	t := reflect.StructOf(fields)
	columnTypes.of[sig.String()] = t
	return t, nil
}

// SetColumns gives the columns of a grid with columns="program" and starts it again: sorting, filters, the page,
// the selection and the user's layout go back to the start, and the grid asks Rows for its first page. No columns
// is an empty grid, for which Rows is not called. The error has a stable code; the grid then keeps its columns.
func (w *Window) SetColumns(grid string, cols []Column) error {
	t, _, err := w.grid(grid, "\x00") // the row does not matter
	if t == nil {
		return err
	}
	if !t.program {
		return &Error{Code: CodeBadReference, Message: fmt.Sprintf(`the grid %s has its columns in the file, not columns="program"`, grid)}
	}
	if len(cols) > maxProgramColumns {
		return &Error{Code: CodeTooLarge, Message: fmt.Sprintf("the grid %s: %d columns, at most %d", grid, len(cols), maxProgramColumns)}
	}
	seen := map[string]bool{}
	for _, c := range cols {
		switch {
		case c.Name == "":
			return &Error{Code: CodeBadValue, Message: fmt.Sprintf("the grid %s: a column without a name", grid)}
		case seen[c.Name]:
			return &Error{Code: CodeBadValue, Message: fmt.Sprintf("the grid %s: the column %q is given twice", grid, c.Name)}
		case programTypes[c.Type] == nil:
			return &Error{Code: CodeBadValue, Message: fmt.Sprintf("the grid %s: the column %q has the type %q (text, int, decimal, bool, date or datetime)", grid, c.Name, c.Type)}
		case !slices.Contains([]string{"", "narrow", "wide", "fill"}, c.Width):
			return &Error{Code: CodeBadValue, Message: fmt.Sprintf("the grid %s: the column %q has the width %q (narrow, wide or fill)", grid, c.Name, c.Width)}
		}
		seen[c.Name] = true
	}
	typ, err := columnRowType(cols)
	if err != nil {
		return err
	}
	t.cols = slices.Clone(cols)
	t.all = reflect.New(reflect.SliceOf(typ)).Elem()
	st := &t.b
	st.sort, st.filters, st.filterOp, st.filterErr, st.filterText = nil, nil, nil, nil, nil
	st.order, st.hidden, st.width, st.checked = nil, nil, nil, nil
	st.page, st.total, st.err, st.loaded = 1, 0, "", false
	t.Selected, t.errors = -1, nil
	return nil
}

// field is the row field of a column the program names; "" when there is no such column.
func (t *programGrid) field(name string) string {
	if !t.program {
		return name
	}
	for i, c := range t.cols {
		if c.Name == name {
			return "C" + strconv.Itoa(i)
		}
	}
	return ""
}

// column is the program's name of a row field.
func (t *programGrid) column(field string) string {
	if !t.program {
		return field
	}
	if i, err := strconv.Atoi(strings.TrimPrefix(field, "C")); err == nil && strings.HasPrefix(field, "C") && i >= 0 && i < len(t.cols) {
		return t.cols[i].Name
	}
	return field
}

// columnInfo gives the header and the width of a row field for drawing; false for a grid with columns in the file.
func (t *programGrid) columnInfo(field string) (caption, width string, ok bool) {
	if !t.program {
		return "", "", false
	}
	for i, c := range t.cols {
		if "C"+strconv.Itoa(i) == field {
			if c.Caption == "" {
				return c.Name, c.Width, true
			}
			return c.Caption, c.Width, true
		}
	}
	return "", "", false
}

// rowFor is the program's row of a grid row: the key and the values under the program's names.
func (t *programGrid) rowFor(v reflect.Value) Row {
	r := programRow(v)
	if t.program {
		named := make(map[string]any, len(r.Values))
		for k, x := range r.Values {
			named[t.column(k)] = x
		}
		r.Values = named
	}
	return r
}

// fromProgram turns the program's names of a row into row fields; an unknown name is an error.
func (t *programGrid) fromProgram(r Row) (Row, error) {
	if !t.program {
		return r, nil
	}
	out := Row{Key: r.Key, Values: make(map[string]any, len(r.Values))}
	for k, x := range r.Values {
		f := t.field(k)
		if f == "" {
			return r, &Error{Code: CodeBadReference, Message: fmt.Sprintf("the grid %s has no column %s", t.name, k)}
		}
		out.Values[f] = x
	}
	return out, nil
}

func (t *programGrid) rowsValue() reflect.Value { return t.all }
func (t *programGrid) hasSource() bool          { return true }

func (t *programGrid) removeRow(i int) {
	if i < 0 || i >= t.all.Len() {
		return
	}
	t.all.Set(reflect.AppendSlice(t.all.Slice3(0, i, i), t.all.Slice(i+1, t.all.Len())))
	t.Rows = make([]struct{}, t.all.Len()+1) // Remove shifts the selection and the state of the rows
	t.Remove(i)
}

// load fetches a page from the program; the selection returns to the same key if it is on the page.
func (t *programGrid) load(q Query) bool {
	selected := ""
	if t.Selected >= 0 && t.Selected < t.all.Len() {
		selected = t.all.Index(t.Selected).FieldByName(rowKey).String()
	}
	if t.program && len(t.cols) == 0 { // no columns yet: an empty grid, without asking the program
		t.Selected, t.errors, t.b.checked, t.b.err, t.b.total = -1, nil, nil, "", 0
		t.all.Set(reflect.MakeSlice(t.all.Type(), 0, 0))
		return true
	}
	if t.program {
		for i := range q.Sort {
			q.Sort[i].Field = t.column(q.Sort[i].Field)
		}
		for i := range q.Filters {
			q.Filters[i].Field = t.column(q.Filters[i].Field)
		}
	}
	rows, total, err := t.d.p.(GridProgram).Rows(t.d.w, t.name, q)
	t.Selected, t.errors, t.b.checked, t.b.err = -1, nil, nil, ""
	t.all.Set(reflect.MakeSlice(t.all.Type(), 0, len(rows)))
	t.b.total = 0
	if err == nil && t.program {
		err = rowKeys(t.name, rows)
	}
	if err == nil {
		for _, r := range rows {
			r, e := t.fromProgram(r)
			if e != nil {
				err = e
				break
			}
			v, e := newGridRow(t.all.Type().Elem(), r, t.name)
			if e != nil {
				err = e
				break
			}
			t.all.Set(reflect.Append(t.all, v))
		}
	}
	if err != nil {
		t.all.Set(reflect.MakeSlice(t.all.Type(), 0, 0))
		t.b.err = err.Error()
		return true
	}
	t.b.total = total
	for i := range t.all.Len() {
		if selected != "" && t.all.Index(i).FieldByName(rowKey).String() == selected {
			t.Selected = i
		}
	}
	return true
}

// rowKeys checks the keys of a page of a grid with columns from the program (ADR 0068 point 6): every row has a
// key or none has, and keys are unique, because the selection comes back to its row by the key.
func rowKeys(grid string, rows []Row) error {
	keyed := 0
	seen := map[string]bool{}
	for _, r := range rows {
		if r.Key == "" {
			continue
		}
		if seen[r.Key] {
			return &Error{Code: CodeBadValue, Message: fmt.Sprintf("the grid %s: the key %q is given to two rows", grid, r.Key)}
		}
		seen[r.Key] = true
		keyed++
	}
	if keyed > 0 && keyed < len(rows) {
		return &Error{Code: CodeBadValue, Message: fmt.Sprintf("the grid %s: %d of %d rows have a key; give every row a key or none", grid, keyed, len(rows))}
	}
	return nil
}

// newGridRow assembles a grid row from a program row.
func newGridRow(typ reflect.Type, r Row, grid string) (reflect.Value, error) {
	return fillRow(typ, r, grid, true)
}

// fillRow assembles a row or a record; strict reports a value without a field (a grid row), and without it such a
// value is skipped (a finder may give back more fields than this list shows).
func fillRow(typ reflect.Type, r Row, grid string, strict bool) (reflect.Value, error) {
	v := reflect.New(typ).Elem()
	v.FieldByName(rowKey).SetString(r.Key)
	for _, column := range slices.Sorted(func(yield func(string) bool) {
		for k := range r.Values {
			if !yield(k) {
				return
			}
		}
	}) {
		f := v.FieldByName(column)
		if !strict && !f.IsValid() {
			continue
		}
		if column == rowKey || !f.IsValid() {
			return v, &Error{Code: CodeBadReference, Message: fmt.Sprintf("the grid %s has no column %s", grid, column)}
		}
		if err := assign(f, r.Values[column], "column "+column+" of the grid "+grid); err != nil {
			return v, err
		}
	}
	return v, nil
}

// programRow is the row for the program: the key and the column values.
func programRow(v reflect.Value) Row {
	out := Row{Key: v.FieldByName(rowKey).String(), Values: map[string]any{}}
	for i := range v.NumField() {
		if name := v.Type().Field(i).Name; name != rowKey {
			switch f, ok := filled(v.Field(i)); {
			case !ok:
				out.Values[name] = nil // empty number or date
			case isRecord(f.Type()):
				out.Values[name] = recordValue(f)
			default:
				out.Values[name] = f.Interface()
			}
		}
	}
	return out
}

// gridRowType assembles the row type of a grid from its columns; problems says what is missing.
func gridRowType(p Program, form, grid string, columns []Field, record func(field string) (reflect.Type, []string)) (reflect.Type, []string) {
	var problems []string
	var declared map[string]Type
	if gp, ok := p.(GridProgram); ok {
		declared = gp.Columns(form, grid)
	} else {
		return nil, []string{fmt.Sprintf("<grid> %s: the program needs the methods Columns and Rows (sform.GridProgram)", grid)}
	}
	fields := []reflect.StructField{{Name: rowKey, Type: reflect.TypeFor[string](), Tag: `sform:"key"`}}
	for _, col := range columns {
		typ := cellGoType(col.Element)
		switch {
		case vocabulary[col.Element].record:
			t, more := record(col.Name)
			if len(more) > 0 {
				problems = append(problems, more...)
				continue
			}
			typ = t
		case typ == nil:
			t, ok := programTypes[declared[col.Name]]
			if !ok {
				problems = append(problems, fmt.Sprintf("<grid> %s: Columns gives no type for the column %s (text, int, decimal, bool, date or datetime)", grid, col.Name))
				continue
			}
			if col.Number && declared[col.Name] != TypeInt && declared[col.Name] != TypeDecimal {
				problems = append(problems, fmt.Sprintf("<grid> %s: the column %s shows a number (format or decimals), so Columns has to give int or decimal", grid, col.Name))
				continue
			}
			typ = t
		case emptiable(typ):
			typ = reflect.PointerTo(typ) // number or date editor: the cell may be empty
		}
		fields = append(fields, reflect.StructField{Name: col.Name, Type: typ})
	}
	for name := range declared {
		if !slices.ContainsFunc(columns, func(f Field) bool { return f.Name == name }) {
			problems = append(problems, fmt.Sprintf("<grid> %s: Columns gives a type for %s, which is not a column", grid, name))
		}
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		return nil, problems
	}
	return reflect.StructOf(fields), nil
}

// grid finds the grid of a window of a program without a struct and the index of the row with the key. An empty key
// in a row event means the row of that event (a new row has no key yet).
func (w *Window) grid(grid, key string) (*programGrid, int, error) {
	if w.rt == nil {
		return nil, -1, &Error{Code: CodeBadReference, Message: "the window is not open"}
	}
	b := w.rt.bound[grid]
	t, ok := (*programGrid)(nil), false
	if b != nil {
		t, ok = b.ext.(*programGrid)
	}
	if !ok {
		return nil, -1, &Error{Code: CodeBadReference, Message: fmt.Sprintf("the form %s has no grid %s", w.rt.form.Contract.FormName, grid)}
	}
	for i := range t.all.Len() {
		if t.all.Index(i).FieldByName(rowKey).String() == key {
			return t, i, nil
		}
	}
	if key == "" && t.b.at >= 0 && t.b.at < t.all.Len() {
		return t, t.b.at, nil
	}
	return t, -1, &Error{Code: CodeBadReference, Message: fmt.Sprintf("the grid %s has no row %q on its page", grid, key)}
}

// SetCell changes one cell of the row with the given key, such as the price after a product was chosen. The
// value has the type of the column. An empty key in an event of a row means the row of the event.
func (w *Window) SetCell(grid, key, column string, value any) error {
	t, i, err := w.grid(grid, key)
	if err != nil {
		return err
	}
	if t.program {
		return readOnlyGrid(grid)
	}
	f := t.all.Index(i).FieldByName(column)
	if column == rowKey || !f.IsValid() {
		return &Error{Code: CodeBadReference, Message: fmt.Sprintf("the grid %s has no column %s", grid, column)}
	}
	if err := assign(f, value, "column "+column+" of the grid "+grid); err != nil {
		return err
	}
	w.recheck(grid, i, column)
	return nil
}

// recheck checks anew the cells the program changed: a library message that stopped being true (e.g.
// „Wypełnij to pole” (fill in this field) after the program wrote the price) disappears at once, as with a change by
// the user. A required field is checked only by the next posting of the row; it does not touch the program's messages.
func (w *Window) recheck(grid string, row int, columns ...string) {
	n := w.rt.form.byKey[grid]
	if n == nil {
		return
	}
	editors := gridEditors(w.rt, n)
	for _, c := range columns {
		if _, ok := editors[c]; ok {
			editorOf(w.rt, n).checkCell(row, c, false)
		}
	}
}

// SetRow replaces the row with the given key, its key included: a new row gets its key and default values in
// the event "newrow" (with the key ""), and a posted row may get the key the database gave it.
func (w *Window) SetRow(grid, key string, row Row) error {
	t, i, err := w.grid(grid, key)
	if err != nil {
		return err
	}
	if t.program {
		return readOnlyGrid(grid)
	}
	v, err := newGridRow(t.all.Type().Elem(), row, grid)
	if err != nil {
		return err
	}
	t.all.Index(i).Set(v)
	var columns []string
	for j := range v.NumField() {
		columns = append(columns, v.Type().Field(j).Name)
	}
	w.recheck(grid, i, columns...)
	return nil
}

func readOnlyGrid(grid string) error {
	return &Error{Code: CodeBadReference, Message: fmt.Sprintf(`the grid %s has columns="program" and is read-only`, grid)}
}

// Refresh fetches the page of the grid from the program again, for example when a value its query uses has
// changed.
func (w *Window) Refresh(grid string) error {
	t, _, err := w.grid(grid, "\x00") // the row does not matter
	if t == nil {
		return err
	}
	t.b.loaded = false
	return nil
}

// rowArgs are the arguments of a row event: the key and the values of the grid row in which the element stands.
func (d *programWindow) rowArgs(n *Node, row int) Args {
	for m := n; m != nil; m = d.rt.form.parent[m] {
		b := d.rt.bound[m.Key]
		if b == nil {
			continue
		}
		if t, ok := b.ext.(*programGrid); ok {
			if row < 0 || row >= t.all.Len() {
				return Args{"row": ""}
			}
			r := t.rowFor(t.all.Index(row))
			return Args{"row": r.Key, "values": r.Values}
		}
	}
	return Args{"row": row}
}
