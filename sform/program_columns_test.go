package sform

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// browser is a test program that browses tables it does not know: a change of Table gives the grid the columns and
// the rows of that table.
type browser struct {
	scripted
	tables  map[string]table
	shown   table
	queries []Query
}

type table struct {
	cols []Column
	rows []Row
}

func (b *browser) Columns(form, grid string) map[string]Type { return nil }

func (b *browser) Rows(_ *Window, grid string, q Query) ([]Row, int, error) {
	b.queries = append(b.queries, q)
	return b.shown.rows, len(b.shown.rows), nil
}

const unknownTableForm = `<form name="Browse">
  <edit name="Table" caption="Tabela"/>
  <grid name="Rows" columns="program" sortable="true" filterable="true" hideable="true" pagesize="10" onopen="RowOpen"/>
</form>`

// A grid whose columns the program gives: no columns at first, then a table with the program's names in the query,
// the rows and the row events, another table that starts again, rows without keys, and the rules of keys.
// REQ: APP-020
func TestProgramGivesColumns(t *testing.T) {
	b := &browser{tables: map[string]table{
		"towary": {
			cols: []Column{{Name: "nazwa towaru", Caption: "Nazwa", Type: TypeText, Width: "wide"}, {Name: "ilość", Type: TypeInt}},
			rows: []Row{{Key: "k1", Values: map[string]any{"nazwa towaru": "Cegła", "ilość": int64(10)}}, {Key: "k2", Values: map[string]any{"nazwa towaru": "Beton", "ilość": nil}}},
		},
		"dziennik": {
			cols: []Column{{Name: "kiedy", Type: TypeText}, {Name: "ok", Type: TypeBool}},
			rows: []Row{{Values: map[string]any{"kiedy": "wczoraj", "ok": true}}, {Values: map[string]any{"kiedy": "dziś"}}},
		},
		"zepsuta": {
			cols: []Column{{Name: "a", Type: TypeText}},
			rows: []Row{{Key: "x", Values: map[string]any{"a": "1"}}, {Values: map[string]any{"a": "2"}}},
		},
	}}
	b.listens = map[string][]Listen{"Browse": {{"Table", "change"}, {"Rows", "open"}}}
	var setErr error
	b.on = func(w *Window, element, event string, args Args) error {
		if element+" "+event == "Table change" {
			name, _ := w.Get("Table", "value")
			b.shown = b.tables[name.(string)]
			setErr = w.SetColumns("Rows", b.shown.cols)
		}
		return nil
	}
	c, _ := startProgram(t, b, unknownTableForm)
	if len(b.queries) > 0 {
		t.Errorf("without columns the grid should not ask for rows: %+v", b.queries)
	}
	show := func(name string) string {
		t.Helper()
		c.send("change", "Table", map[string]any{"Table": name})
		if setErr != nil {
			t.Fatal(setErr)
		}
		return gridHTML(c.page(), "Rows")
	}

	page := show("towary")
	for _, want := range []string{">Nazwa<", ">ilość<", "<td>Cegła</td>", ">10<", "sf-w-wide"} {
		if !strings.Contains(page, want) {
			t.Errorf("the table should show %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "Key_") || strings.Contains(page, ">C0<") {
		t.Errorf("the grid should show the program's captions, not the row fields:\n%s", page)
	}
	c.tell("Rows", "sort:C0")
	c.tell("Rows", `filter:{"field":"C1","op":"eq","value":"10"}`)
	q := b.queries[len(b.queries)-1]
	if len(q.Sort) != 1 || q.Sort[0].Field != "nazwa towaru" || len(q.Filters) != 1 || q.Filters[0].Field != "ilość" {
		t.Errorf("the query should use the program's names: %+v", q)
	}
	c.tell("Rows", "open:0")
	if want := "Rows open map[row:k1 values:map[ilość:10 nazwa towaru:Cegła]]"; !slices.Contains(b.calls, want) {
		t.Errorf("the row event should have the key and the program's names, want %q in %v", want, b.calls)
	}

	// Another table: new columns, and sorting and filters start again; rows without keys report an empty key.
	page = show("dziennik")
	if q := b.queries[len(b.queries)-1]; len(q.Sort) > 0 || len(q.Filters) > 0 || q.Offset != 0 {
		t.Errorf("SetColumns should start the query again: %+v", q)
	}
	if !strings.Contains(page, ">kiedy<") || strings.Contains(page, "Nazwa") || !strings.Contains(page, "<td>wczoraj</td>") {
		t.Errorf("the second table:\n%s", page)
	}
	c.tell("Rows", "open:1")
	if want := "Rows open map[row: values:map[kiedy:dziś ok:false]]"; !slices.Contains(b.calls, want) {
		t.Errorf("a row without a key, want %q in %v", want, b.calls)
	}

	// Some rows with a key and some without: an error, not a page.
	if page = show("zepsuta"); !strings.Contains(c.page(), "1 of 2 rows have a key") {
		t.Errorf("mixed keys should be reported:\n%s", page)
	}
}

// SetColumns checks what the program gives, and a grid with columns from the program is read-only.
// REQ: APP-020
func TestSetColumnsErrors(t *testing.T) {
	var w *Window
	b := &browser{}
	b.listens = map[string][]Listen{"Browse": {{"Browse", "create"}, {"Rows", "open"}}}
	b.on = func(win *Window, element, event string, args Args) error {
		w = win
		return nil
	}
	startProgram(t, b, unknownTableForm)
	many := make([]Column, maxProgramColumns+1)
	for i := range many {
		many[i] = Column{Name: fmt.Sprint(i), Type: TypeText}
	}
	for _, tc := range []struct {
		name string
		cols []Column
		code string
	}{
		{"no name", []Column{{Type: TypeText}}, CodeBadValue},
		{"twice", []Column{{Name: "a", Type: TypeText}, {Name: "a", Type: TypeInt}}, CodeBadValue},
		{"type", []Column{{Name: "a", Type: "blob"}}, CodeBadValue},
		{"width", []Column{{Name: "a", Type: TypeText, Width: "huge"}}, CodeBadValue},
		{"too many", many, CodeTooLarge},
	} {
		var e *Error
		if err := w.SetColumns("Rows", tc.cols); !errors.As(err, &e) || e.Code != tc.code {
			t.Errorf("%s: %v, want %s", tc.name, err, tc.code)
		}
	}
	if err := w.SetColumns("Rows", []Column{{Name: "a", Type: TypeText}}); err != nil {
		t.Fatal(err)
	}
	if err := w.SetCell("Rows", "", "a", "x"); err == nil {
		t.Error("SetCell should refuse a read-only grid")
	}
	if err := w.SetColumns("Table", nil); err == nil {
		t.Error("SetColumns should refuse a control that is no grid")
	}
	if err := w.SetColumns("Rows", nil); err != nil {
		t.Errorf("no columns is an empty grid: %v", err)
	}
}

// Lists of columns with the same types share one row type, and the number of lists is limited.
// REQ: APP-020
func TestColumnTypesAreShared(t *testing.T) {
	a, _ := columnRowType([]Column{{Name: "x", Type: TypeText}, {Name: "y", Type: TypeDate}})
	b, _ := columnRowType([]Column{{Name: "inna", Type: TypeText}, {Name: "data", Type: TypeDate}})
	if a != b {
		t.Error("the same column types should give the same row type")
	}
	columnTypes.Lock()
	was := columnTypes.limit
	columnTypes.limit = len(columnTypes.of)
	columnTypes.Unlock()
	defer func() { columnTypes.Lock(); columnTypes.limit = was; columnTypes.Unlock() }()
	var e *Error
	if _, err := columnRowType([]Column{{Type: TypeBool}, {Type: TypeBool}, {Type: TypeDecimal}, {Type: TypeBool}}); !errors.As(err, &e) || e.Code != CodeTooLarge {
		t.Errorf("past the limit: %v", err)
	}
	if _, err := columnRowType([]Column{{Type: TypeText}, {Type: TypeDate}}); err != nil {
		t.Errorf("a known list is not new: %v", err)
	}
}

// A program grid needs columns or columns="program", and columns="program" is not for a Go struct.
// REQ: APP-020
func TestProgramColumnsBinding(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="Plain"><grid name="Rows"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	if err := NewApp("pl").AddProgram(&browser{}, form); err == nil || !strings.Contains(err.Error(), `columns="program"`) {
		t.Errorf("a program grid without columns: %v", err)
	}
	form, err = Parse(strings.NewReader(unknownTableForm))
	if err != nil {
		t.Fatal(err)
	}
	var target struct {
		Table Edit
		Rows  Grid[struct{ A string }]
	}
	if _, err := Bind(form, &target); err == nil || !strings.Contains(err.Error(), "App.AddProgram") {
		t.Errorf("columns=\"program\" in a Go struct: %v", err)
	}
}

// The data document of the window has the program's names of the columns.
// REQ: APP-020
func TestProgramColumnsData(t *testing.T) {
	var w *Window
	b := &browser{shown: table{
		cols: []Column{{Name: "nazwa towaru", Type: TypeText}},
		rows: []Row{{Key: "k", Values: map[string]any{"nazwa towaru": "Cegła"}}},
	}}
	b.listens = map[string][]Listen{"Browse": {{"Browse", "create"}, {"Rows", "open"}}}
	b.on = func(win *Window, element, event string, args Args) error {
		w = win
		return win.SetColumns("Rows", b.shown.cols)
	}
	c, _ := startProgram(t, b, unknownTableForm)
	c.page()
	var out strings.Builder
	w.Data().WriteTo(&out)
	if !strings.Contains(out.String(), `<field name="nazwa towaru">Cegła</field>`) {
		t.Errorf("the data should name the program's columns:\n%s", out.String())
	}
}
