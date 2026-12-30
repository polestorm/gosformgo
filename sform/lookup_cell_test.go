package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const cellLookupForm = `<form name="CellForm">
  <grid name="Lines" editable="true" editing="always" onchange="LineChange" onpost="LinePost">
    <column field="Product" caption="Towar" type="lookup" source="FindProducts" required="true">
      <column field="Code" caption="Kod"/>
      <column field="Name" caption="Nazwa"/>
    </column>
    <column field="Note" caption="Uwagi"/>
  </grid>
  <grid name="Items" editable="true">
    <column field="Product" caption="Towar" type="lookup" source="FindProducts" readonly="{Locked}"/>
  </grid>
  <lookup name="Main" display="Name" source="FindProducts"/>
  <buttons><button name="Save" caption="Zapisz" onclick="SaveClick"/></buttons>
</form>`

type cellProduct struct{ Code, Name string }

func (p cellProduct) String() string { return p.Name }

type cellLine struct {
	Product cellProduct
	Note    string
}

type cellTarget struct {
	Lines, Items    Grid[cellLine]
	Main            Lookup[cellProduct]
	Save            Button
	changed, posted []int
	saved           int
	locked          bool
}

func (f *cellTarget) Locked() bool       { return f.locked }
func (f *cellTarget) LineChange(row int) { f.changed = append(f.changed, row) }
func (f *cellTarget) LinePost(row int)   { f.posted = append(f.posted, row) }
func (f *cellTarget) SaveClick()         { f.saved++ }
func (f *cellTarget) FindProducts(text string) []cellProduct {
	var out []cellProduct
	for _, p := range []cellProduct{{"A1", "Papier"}, {"A2", "Paleta"}, {"B1", "Toner"}} {
		if strings.Contains(p.Name, text) {
			out = append(out, p)
		}
	}
	return out
}

func newCellLookup(t *testing.T) (*liveClient, *cellTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(cellLookupForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &cellTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	target.Lines.Rows, target.Items.Rows = make([]cellLine, 2), []cellLine{{Product: cellProduct{"B1", "Toner"}}, {}}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// REQ: CTL-015
func TestLookupInAlwaysEditedCell(t *testing.T) {
	c, target := newCellLookup(t)
	if page := c.get("/"); !strings.Contains(page, `data-sf-lookup="Lines" data-sf-cell="1.Product"`) {
		t.Fatal("the cell should hold a lookup")
	}
	c.tell("Lines", "look-find:1.Product:Pa")
	page := c.get("/")
	if strings.Count(page, "sf-lookup-list") != 1 || !strings.Contains(page, `data-sf-pick="1"><td>A2</td><td>Paleta</td></tr>`) {
		t.Errorf("the list should open in one cell, in the columns of the file")
	}
	// An index from a list open in another cell, or from outside the list, chooses nothing.
	for _, arg := range []string{"look-pick:0.Product:1", "look-pick:1.Product:0", "look-pick:9.Product:0", "look-find:1.Note:x", "look-pick:x", "look-"} {
		c.tell("Lines", arg)
	}
	if target.Lines.Rows[0] != (cellLine{}) || target.Lines.Rows[1] != (cellLine{}) {
		t.Fatalf("picked without its own open list: %+v", target.Lines.Rows)
	}
	c.tell("Lines", "look-find:1.Product:Pa")
	c.tell("Lines", "look-pick:1.Product:1")
	if target.Lines.Rows[1].Product.Code != "A2" || !slices.Equal(target.changed, []int{1}) {
		t.Fatalf("rows %+v, changed %v", target.Lines.Rows, target.changed)
	}
	if page = c.get("/"); !strings.Contains(page, `value="Paleta"`) || strings.Contains(page, "sf-lookup-list") {
		t.Error("the cell shows the record and the list is gone")
	}
	// A button posts the changed row; a cleared required cell holds it back.
	c.send("click", "Save", map[string]any{"Lines": -1, "Lines.1.Product": "podrzucone"})
	if target.saved != 1 || !slices.Equal(target.posted, []int{1}) || target.Lines.Rows[1].Product.Code != "A2" {
		t.Errorf("saved %d, posted %v, row %+v", target.saved, target.posted, target.Lines.Rows[1])
	}
	c.tell("Lines", "look-clear:1.Product:")
	c.send("click", "Save", map[string]any{"Lines": -1})
	if target.saved != 1 || !strings.Contains(c.get("/"), "Wypełnij to pole") {
		t.Error("an empty required record should hold back the button")
	}
}

// REQ: CTL-015
func TestLookupInEditedRow(t *testing.T) {
	c, target := newCellLookup(t)
	if page := c.get("/"); !strings.Contains(page, "<td>Toner</td>") {
		t.Error("outside editing the cell shows the record as text")
	}
	c.tell("Items", "look-find:0.Product:P")
	if strings.Contains(c.get("/"), "sf-lookup-list") {
		t.Error("a row that is not being edited took an event")
	}
	c.tell("Items", "edit:0")
	c.tell("Items", "look-find:0.Product:P")
	c.tell("Items", "look-pick:0.Product:0")
	if target.Items.Rows[0].Product.Name != "Papier" || target.Items.Editing() != 0 {
		t.Errorf("row %+v, editing %d", target.Items.Rows[0], target.Items.Editing())
	}
	c.tell("Items", "cancel:")
	if target.Items.Rows[0].Product.Name != "Toner" {
		t.Error("cancel should bring the record back")
	}
	target.locked = true
	c.tell("Items", "edit:0")
	c.tell("Items", "look-find:0.Product:P")
	if strings.Contains(c.get("/"), "sf-lookup-list") {
		t.Error("a locked cell took an event")
	}
	// The same procedure serves a standalone field.
	c.tell("Main", "find:Ton")
	c.tell("Main", "pick:0")
	if target.Main.Row.Code != "B1" {
		t.Errorf("Main = %+v", target.Main.Row)
	}
}

// REQ: CTL-015
func TestLookupColumnContract(t *testing.T) {
	for name, src := range map[string]string{
		"column without type": `<form name="F"><grid name="T"><column field="P"><column field="A"/></column></grid></form>`,
		"item in a lookup":    `<form name="F"><grid name="T"><column field="P" type="lookup" source="Find"><item value="a"/></column></grid></form>`,
		"grid option in list": `<form name="F"><grid name="T"><column field="P" type="lookup" source="Find"><column field="A" type="number"/></column></grid></form>`,
	} {
		if _, err := Parse(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="T"><column field="Product" type="lookup" source="FindProducts"><column field="Code"/><column field="Gone"/></column><column field="Code"/></grid></form>`))
	if err != nil {
		t.Fatal(err) // a record field may be named like a row field
	}
	skeleton, err := form.Contract.Skeleton("x")
	if err != nil || !strings.Contains(skeleton, "func (f *F) FindProducts(text string) []FTProduct { return nil }") ||
		!strings.Contains(skeleton, "func (r FTProduct) String() string { return r.Code }") {
		t.Errorf("skeleton: %v\n%s", err, skeleton)
	}
	type row struct {
		Product cellProduct
		Code    string
	}
	if _, err := Bind(form, &struct{ T Grid[row] }{}); err == nil || !strings.Contains(err.Error(), "FindProducts(text string) []cellProduct") || !strings.Contains(err.Error(), "Gone") {
		t.Errorf("a missing procedure and a missing record field should fail at start: %v", err)
	}
}

// A column without source passes the file check and reaches the contract with an empty name; a Go program gets
// an error at start, and a preview without a program supplies the finder itself (ADR 0013 point 10).
// REQ: CTL-015
func TestLookupColumnWithoutSource(t *testing.T) {
	src := `<form name="F"><grid name="T" editable="true" editing="always"><column field="Product" type="lookup"><column field="Code"/></column></grid></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := form.Contract.Finders; len(got) != 1 || got[0].Name != "" || got[0].Grid != "T" || got[0].Field != "Product" || len(got[0].Columns) != 1 {
		t.Errorf("finders %+v", got)
	}
	if skeleton, err := form.Contract.Skeleton("x"); err != nil || strings.Contains(skeleton, "(text string)") {
		t.Errorf("skeleton should not name a finder: %v\n%s", err, skeleton)
	}
	type row struct {
		Product cellProduct
	}
	if _, err := Bind(form, &struct{ T Grid[row] }{}); err == nil || !strings.Contains(err.Error(), `missing source: the column Product of the grid T`) {
		t.Errorf("a Go program should fail at start: %v", err)
	}
	c := startPreview(t, Preview{}, src)
	c.tell("T", "look-find:0.Product:")
	if page := c.get("/"); !strings.Contains(page, "sf-lookup-list") {
		t.Errorf("the preview should find records for a column without source:\n%s", page)
	}
}
