package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const undoForm = `<form name="UndoForm">
  <grid name="Lines" editable="true" insertable="true" deletable="true" editing="always" oncancel="LinesCancel">
    <column field="Product" required="true" type="lookup" source="FindProducts"><column field="Code"/></column>
    <column field="Note"/>
  </grid>
  <grid name="Plain" editable="true" insertable="true" editing="always"><column field="Note" required="true"/></grid>
  <button name="Save" caption="Zapisz" onclick="SaveClick"/>
</form>`

type undoProduct struct{ Code string }

func (p undoProduct) String() string { return p.Code }

type undoLine struct {
	Product undoProduct
	Note    string
}

type undoTarget struct {
	Lines          Grid[undoLine]
	Plain          Grid[struct{ Note string }]
	Save           Button
	cancels, saved int
}

func (f *undoTarget) LinesCancel() { f.cancels++ }
func (f *undoTarget) SaveClick()   { f.saved++ }
func (f *undoTarget) FindProducts(text string) []undoProduct {
	var out []undoProduct
	for _, code := range []string{"Kod 1", "Kod 2", "Kod 10"} {
		if strings.Contains(strings.ToLower(code), strings.ToLower(text)) {
			out = append(out, undoProduct{code})
		}
	}
	return out
}

func newUndo(t *testing.T) (*liveClient, *undoTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(undoForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &undoTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	target.Lines.Rows = []undoLine{{undoProduct{"Kod 1"}, "a"}, {undoProduct{"Kod 2"}, "b"}}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// A new row with an empty required field can be undone; the "Anuluj" (Cancel) button then stands in place of "Usuń"
// (Delete).
// REQ: CTL-009
func TestUndoNewRowInAlwaysEditedGrid(t *testing.T) {
	for _, undo := range []string{"cancel:2", "delete:2", "cancel:"} {
		c, target := newUndo(t)
		c.tell("Lines", "insert:")
		c.send("click", "Save", map[string]any{"Lines": 2})
		page := gridHTML(c.get("/"), "Lines")
		if target.saved != 0 || !strings.Contains(page, "Wypełnij to pole") {
			t.Fatal("the empty required cell should hold the button back")
		}
		if strings.Count(page, "data-sf-undo") != 1 || strings.Count(page, "data-sf-post") != 1 || strings.Count(page, "data-sf-delete") != 2 {
			t.Errorf("the new row should offer undo in place of delete:\n%s", page)
		}
		c.tell("Lines", undo)
		if len(target.Lines.Rows) != 2 || target.cancels != 1 || strings.Contains(c.get("/"), "Wypełnij to pole") {
			t.Errorf("%s: %d rows, %d cancels", undo, len(target.Lines.Rows), target.cancels)
		}
		c.send("click", "Save", map[string]any{"Lines": 1})
		if target.saved != 1 {
			t.Errorf("%s: the button should work again", undo)
		}
	}
	// Without deletable a new row also has a way to be undone.
	c, target := newUndo(t)
	c.tell("Plain", "insert:")
	if page := gridHTML(c.get("/"), "Plain"); !strings.Contains(page, "data-sf-undo") {
		t.Errorf("no way back from a new row:\n%s", page)
	}
	c.tell("Plain", "cancel:0")
	if len(target.Plain.Rows) != 0 {
		t.Error("the new row is still there")
	}
}

// REQ: CTL-009
func TestUndoChangedRowInAlwaysEditedGrid(t *testing.T) {
	c, target := newUndo(t)
	c.send("change", "Lines.0.Note", map[string]any{"Lines": 0, "Lines.0.Note": "x"})
	c.send("change", "Lines.0.Note", map[string]any{"Lines": 0, "Lines.0.Note": "xy"})
	c.tell("Lines", "look-clear:0.Product:")
	c.tell("Lines", "cancel:1") // this row has nothing to undo
	if target.cancels != 0 || target.Lines.Rows[0].Note != "xy" {
		t.Fatalf("cancelled the wrong row: %+v", target.Lines.Rows)
	}
	c.tell("Lines", "cancel:0")
	if target.Lines.Rows[0] != (undoLine{undoProduct{"Kod 1"}, "a"}) || target.cancels != 1 {
		t.Errorf("the row should be what it was before the first change: %+v", target.Lines.Rows[0])
	}
	// An error in one row does not hold back the deletion of another, and the row with the error keeps waiting for a fix.
	c.tell("Lines", "look-clear:1.Product:")
	c.tell("Lines", "delete:0")
	if len(target.Lines.Rows) != 1 || target.Lines.Rows[0].Note != "b" {
		t.Fatalf("rows %+v", target.Lines.Rows)
	}
	c.send("click", "Save", map[string]any{"Lines": 0})
	if target.saved != 0 {
		t.Error("the other row still lacks its product")
	}
	c.tell("Lines", "cancel:0")
	if target.Lines.Rows[0].Product.Code != "Kod 2" {
		t.Errorf("row %+v", target.Lines.Rows[0])
	}
}

// Leaving the field chooses a record when the typed text points to only one.
// REQ: CTL-015
func TestLeavingLookupKeepsUnambiguousText(t *testing.T) {
	c, target := newUndo(t)
	c.tell("Lines", "insert:")
	for _, step := range []struct{ text, want string }{
		{"Kod", ""}, {"brak", ""}, {"", ""}, // several records, none, nothing typed
		{"kod 1", "Kod 1"}, // "Kod 10" matches too, but the name is exactly this one
		{"2", "Kod 2"},     // the only matching one
		{"Kod", "Kod 2"},   // ambiguous: the previous choice stays
	} {
		c.tell("Lines", "look-find:2.Product:"+step.text)
		c.tell("Lines", "look-leave:2.Product:"+step.text)
		if got := target.Lines.Rows[2].Product.Code; got != step.want {
			t.Errorf("leaving %q chose %q, want %q", step.text, got, step.want)
		}
	}
	// Fast Tab: the program did not manage to show the list.
	c.tell("Lines", "look-leave:2.Product:Kod 10")
	if got := target.Lines.Rows[2].Product.Code; got != "Kod 10" {
		t.Errorf("chose %q", got)
	}
	// A list opened with the arrow shows everything, not only the chosen record.
	c.tell("Lines", "look-open:2.Product:")
	if page := gridHTML(c.get("/"), "Lines"); strings.Count(page, "data-sf-pick=") != 3 || !strings.Contains(page, `value="Kod 10"`) {
		t.Errorf("the opened list:\n%s", page)
	}

	c2, target2 := newLookup(t)
	c2.tell("Supplier", "open:")
	if page := c2.get("/"); strings.Count(page, "data-sf-pick=") != 3 {
		t.Error("the list of a form field should show every record")
	}
	c2.tell("Supplier", "leave:alfabet")
	c2.tell("Supplier", "leave:Alfabet") // no change
	c2.tell("Supplier", "leave:alf")
	if target2.Supplier.Row.ID != 3 || target2.changes != 1 || slices.Contains(target2.asked, "Alfabet") {
		t.Errorf("row %+v, %d changes, asked %q", target2.Supplier.Row, target2.changes, target2.asked)
	}
	if strings.Contains(c2.get("/"), "sf-lookup-list") {
		t.Error("leaving should close the list")
	}
}

// A change in another row must not lose the row with an error.
// REQ: CTL-009
func TestSecondChangedRowKeepsTheFirstWaiting(t *testing.T) {
	c, target := newUndo(t)
	c.tell("Lines", "look-clear:0.Product:")
	c.send("change", "Lines.1.Note", map[string]any{"Lines": 1, "Lines.1.Note": "z"})
	c.send("select", "Lines", map[string]any{"Lines": 0})
	c.send("click", "Save", map[string]any{"Lines": 0})
	if target.saved != 0 {
		t.Errorf("saved with an empty required cell: %+v", target.Lines.Rows)
	}
}
