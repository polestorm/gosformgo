package sform

import (
	"fmt"
	"reflect"
	"slices"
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
	rows, total, err := t.d.p.(GridProgram).Rows(t.d.w, t.name, q)
	t.Selected, t.errors, t.b.checked, t.b.err = -1, nil, nil, ""
	t.all.Set(reflect.MakeSlice(t.all.Type(), 0, len(rows)))
	t.b.total = 0
	if err == nil {
		for _, r := range rows {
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
			r := programRow(t.all.Index(row))
			return Args{"row": r.Key, "values": r.Values}
		}
	}
	return Args{"row": row}
}
