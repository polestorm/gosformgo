package sform

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// REQ: CTL-053
// TestEmptyCells: a pointer to a number or a date in a grid row is a cell that can be empty: nil has no text,
// in ascending order it stands at the end, it does not count towards the sum, and a cleared number cell gives nil, not 0.
func TestEmptyCells(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="T" sortable="true" editable="true">
  <column field="Name" caption="Nazwa"/>
  <column field="Price" caption="Cena" format="money" summary="sum" sorted="asc"/>
  <column field="Due" caption="Termin"/>
</grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		Name  string
		Price *Decimal
		Due   *time.Time
	}
	two, due := NewDecimal(2, 0), time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	target := &struct{ T Grid[row] }{}
	target.T.Rows = []row{{"pusta", nil, nil}, {"dwa", &two, &due}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	html := rt.render().html
	if strings.Index(html, ">dwa<") > strings.Index(html, ">pusta<") {
		t.Error("an empty number should sort after the filled ones")
	}
	for _, want := range []string{`<td>pusta</td><td class="sf-num"></td><td class="sf-date"></td>`, `24.12.2026`, `aria-label="Suma: Cena">2,00</td>`} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in:\n%s", want, html)
		}
	}
	if got := inferEditor(fieldTypeOf[row]("Price")); got != "number" {
		t.Errorf("the editor of *Decimal: %q", got)
	}
	f := rt.bound["T"].ext.(gridBinding).rowsValue().Index(1).FieldByName("Price")
	codec, ed := vocabulary["number"].cell, &Node{Kind: "number", attrs: map[string]Value{}}
	if !readCell(codec, f, " ", ed, rt.locale()) || !f.IsNil() {
		t.Error("clearing a number cell should give nil")
	}
	if !readCell(codec, f, "3,5", ed, rt.locale()) || f.Elem().Interface().(Decimal).String() != "3.5" {
		t.Errorf("a number in an empty cell: %v", f)
	}
}

func fieldTypeOf[R any](name string) reflect.Type {
	f, _ := reflect.TypeFor[R]().FieldByName(name)
	return f.Type
}

// REQ: CTL-053
// TestProgramEmptyCells: a program without a Go struct gets and gives nil for an empty number (ADR 0050); an empty cell
// of a required column does not pass posting, and a value written by the program removes that message at once.
func TestProgramEmptyCells(t *testing.T) {
	s := &shop{records: map[string]map[string]any{"FV/1": {"Name": "Cegła", "Qty": int64(1), "Price": nil, "Value": nil}}}
	var posted []Args
	s.listens = map[string][]Listen{"Shop": {{"Items", "post"}, {"Search", "change"}}}
	s.on = func(w *Window, _, event string, a Args) error {
		switch event {
		case "post":
			posted = append(posted, a)
		case "change":
			return w.SetCell("Items", "FV/1", "Price", NewDecimal(89, 0))
		}
		return nil
	}
	c, _ := startProgram(t, s, strings.Replace(shopForm, `<column field="Price" caption="Cena"/>`, `<column field="Price" caption="Cena" required="true"/>`, 1))
	if page := gridHTML(c.page(), "Items"); !strings.Contains(page, `<td class="sf-num"></td>`) {
		t.Errorf("an empty price should have no text:\n%s", page)
	}
	c.tell("Items", "edit:0")
	c.tell("Items", "post:")
	if len(posted) != 0 || !strings.Contains(gridHTML(c.page(), "Items"), "Wypełnij to pole") {
		t.Errorf("an empty required number should not be posted: %v", posted)
	}
	// The program writes the price: a library message that stopped being true disappears at once.
	c.send("change", "Search", map[string]any{"Search": "89"})
	if page := gridHTML(c.page(), "Items"); strings.Contains(page, "Wypełnij to pole") || !strings.Contains(page, "89") {
		t.Errorf("a price set by the program should take the message away:\n%s", page)
	}
	c.send("change", "Items.0.Price", map[string]any{"Items": 0, "Items.0.Price": "2,5"})
	c.tell("Items", "post:")
	if len(posted) != 1 {
		t.Fatalf("posts: %v", posted)
	}
	values := posted[0]["values"].(map[string]any)
	if d, ok := values["Price"].(Decimal); !ok || d.String() != "2.5" || values["Value"] != nil {
		t.Errorf("values of the row: %#v", values)
	}
}
