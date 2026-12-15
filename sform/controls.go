package sform

import (
	"fmt"
	"reflect"
)

// Control is the state every named control and container has on the program side. An attribute written
// in braces in the form file is computed by the program on every refresh; the field is then ignored.
type Control struct {
	Visible  bool
	Enabled  bool
	ReadOnly bool
	Error    string // shown next to the control; empty means no error
}

// Edit is the program side of <edit>.
type Edit struct {
	Value string
	Control
}

// Number is the program side of <number>. The value is the text as entered; its numeric type is undecided.
type Number struct {
	Value string
	Control
}

// Date is the program side of <date>. The value is an ISO date such as 2026-01-31, or empty.
type Date struct {
	Value string
	Control
}

// Check is the program side of <check>.
type Check struct {
	Value bool
	Control
}

// Choice is the program side of <choice>. The value is the value of the chosen item, or empty.
type Choice struct {
	Value string
	Control
}

// Button is the program side of <button>.
type Button struct {
	Control
}

// Note is the program side of <note>.
type Note struct {
	Text string
	Control
}

// Panel is the program side of a named container: tabs, tab, fields, group, row or buttons.
type Panel struct {
	Control
}

// Table is the program side of <table>. R is the row: a struct with a string field for every column control
// (a bool field for a check), named like the controls. Rows are plain data, so a new row is just a value.
type Table[R any] struct {
	Rows     []R
	Selected int // index of the row the user is in, -1 when none
	Control

	errors map[string]string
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
func (t *Table[R]) cellError(row int, column string) string {
	return t.errors[fmt.Sprintf("%d.%s", row, column)]
}

// tableBinding to to, co wiązanie musi wiedzieć o Table[R] bez znajomości R.
type tableBinding interface {
	rowsValue() reflect.Value
	selected() *int
	control() *Control
	cellError(row int, column string) string
}

// controlTypes mówi, jakiego typu pole w strukturze programu odpowiada elementowi. Korzysta z tego
// zarówno wiązanie, jak i szkielet generowany poleceniem „sform skeleton”.
var controlTypes = map[string]reflect.Type{
	"edit":    reflect.TypeFor[Edit](),
	"number":  reflect.TypeFor[Number](),
	"date":    reflect.TypeFor[Date](),
	"check":   reflect.TypeFor[Check](),
	"choice":  reflect.TypeFor[Choice](),
	"button":  reflect.TypeFor[Button](),
	"note":    reflect.TypeFor[Note](),
	"tabs":    reflect.TypeFor[Panel](),
	"tab":     reflect.TypeFor[Panel](),
	"fields":  reflect.TypeFor[Panel](),
	"group":   reflect.TypeFor[Panel](),
	"row":     reflect.TypeFor[Panel](),
	"buttons": reflect.TypeFor[Panel](),
}

// binding to wskaźniki do stanu jednej nazwanej kontrolki w strukturze programu.
type binding struct {
	ctl   *Control
	text  *string
	check *bool
	table tableBinding
}

func bindField(field reflect.Value) *binding {
	switch p := field.Addr().Interface().(type) {
	case *Edit:
		return &binding{ctl: &p.Control, text: &p.Value}
	case *Number:
		return &binding{ctl: &p.Control, text: &p.Value}
	case *Date:
		return &binding{ctl: &p.Control, text: &p.Value}
	case *Choice:
		return &binding{ctl: &p.Control, text: &p.Value}
	case *Note:
		return &binding{ctl: &p.Control, text: &p.Text}
	case *Check:
		return &binding{ctl: &p.Control, check: &p.Value}
	case *Button:
		return &binding{ctl: &p.Control}
	case *Panel:
		return &binding{ctl: &p.Control}
	}
	return nil
}
