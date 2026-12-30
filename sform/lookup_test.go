package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const lookupForm = `<form name="LookForm">
    <lookup name="Supplier" caption="Dostawca" hint="Zacznij pisać." onchange="SupplierChange">
      <column field="Name" caption="Nazwa"/>
      <column field="NIP" caption="NIP"/>
    </lookup>
    <lookup name="Owner" caption="Właściciel" display="Name" readonly="{Locked}"/>
</form>`

type supplierRow struct {
	ID        int
	Name, NIP string
}

type lookupTarget struct {
	Supplier, Owner Lookup[supplierRow]
	changes         int
	asked           []string
	locked          bool
}

func (f *lookupTarget) Locked() bool    { return f.locked }
func (f *lookupTarget) SupplierChange() { f.changes++ }

var suppliers = []supplierRow{{1, "Alfa <sp>", "111"}, {2, "Beta", "222"}, {3, "Alfabet", "333"}}

func newLookup(t *testing.T) (*liveClient, *lookupTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(lookupForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &lookupTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	find := func(text string) []supplierRow {
		target.asked = append(target.asked, text)
		var out []supplierRow
		for _, s := range suppliers {
			if strings.Contains(strings.ToLower(s.Name), strings.ToLower(text)) {
				out = append(out, s)
			}
		}
		return out
	}
	target.Supplier.Find, target.Owner.Find = find, find
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// REQ: CTL-015
func TestLookupFindsAndPicks(t *testing.T) {
	c, target := newLookup(t)
	page := c.get("/")
	if !strings.Contains(page, `data-sf-lookup="Supplier"`) || !strings.Contains(page, `role="combobox"`) || strings.Contains(page, "sf-lookup-list") {
		t.Fatal("a lookup starts as a field without a list")
	}
	c.tell("Supplier", "find:alf")
	page = c.get("/")
	for _, want := range []string{
		`aria-expanded="true"`, `value="alf"`,
		`<thead><tr><th scope="col">Nazwa</th><th scope="col">NIP</th></tr></thead>`,
		`data-sf-pick="0"><td>Alfa &lt;sp&gt;</td><td>111</td></tr>`,
		`data-sf-pick="1"><td>Alfabet</td><td>333</td></tr>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the list lacks %s", want)
		}
	}
	if strings.Contains(page, "Beta") {
		t.Error("the list shows a record the program did not return")
	}
	// A choice from outside the shown list is skipped.
	c.tell("Supplier", "pick:7")
	c.tell("Supplier", "pick:-1")
	if target.Supplier.Chosen || target.changes != 0 {
		t.Fatal("the page picked a record that was not shown")
	}
	c.tell("Supplier", "pick:1")
	if !target.Supplier.Chosen || target.Supplier.Row.ID != 3 || target.changes != 1 {
		t.Fatalf("picked %+v, changes %d", target.Supplier.Row, target.changes)
	}
	if page = c.get("/"); !strings.Contains(page, `value="Alfabet"`) || strings.Contains(page, "sf-lookup-list") {
		t.Error("after a pick the field shows the display field and the list is gone")
	}
	// After a choice the old list no longer applies.
	c.tell("Supplier", "pick:0")
	if target.Supplier.Row.ID != 3 {
		t.Error("a pick without an open list changed the record")
	}
	// Closing leaves the choice, clearing removes it and calls the change procedure once.
	c.tell("Supplier", "find:zzz")
	if page = c.get("/"); !strings.Contains(page, "Nic nie znaleziono") {
		t.Error("an empty result should say so")
	}
	c.tell("Supplier", "close:")
	if !target.Supplier.Chosen || !strings.Contains(c.get("/"), `value="Alfabet"`) {
		t.Error("closing the list keeps the chosen record")
	}
	c.tell("Supplier", "clear:")
	c.tell("Supplier", "clear:")
	if target.Supplier.Chosen || target.changes != 2 {
		t.Errorf("after clearing: chosen %v, changes %d", target.Supplier.Chosen, target.changes)
	}
}

// REQ: CTL-015
func TestLookupWithoutColumnsAndLocked(t *testing.T) {
	c, target := newLookup(t)
	c.tell("Owner", "find:")
	page := c.get("/")
	if strings.Contains(page, "<thead>") || !strings.Contains(page, `data-sf-pick="1"><td>Beta</td></tr>`) {
		t.Errorf("without columns the list shows the display field only")
	}
	target.locked = true
	c.get("/")
	asked := len(target.asked)
	c.tell("Owner", "find:a")
	c.tell("Owner", "pick:0")
	if len(target.asked) != asked || target.Owner.Chosen {
		t.Error("a read-only lookup took an event from the page")
	}
	target.Owner.Set(suppliers[1])
	if !strings.Contains(c.get("/"), `value="Beta"`) {
		t.Error("the program can set the record")
	}
}

// REQ: CTL-015
func TestLookupContract(t *testing.T) {
	for name, src := range map[string]string{
		"no display and no columns": `<form name="F"><lookup name="L"/></form>`,
		"grid attribute":            `<form name="F"><lookup name="L"><column field="A" sortable="true"/></lookup></form>`,
		"bad display":               `<form name="F"><lookup name="L" display="first name"/></form>`,
	} {
		if _, err := Parse(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	form, err := Parse(strings.NewReader(`<form name="F"><lookup name="L" onchange="LChange"><column field="Missing"/></lookup></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type target struct{ L Lookup[supplierRow] }
	if _, err := Bind(form, &target{}); err == nil || !strings.Contains(err.Error(), "Missing") {
		t.Errorf("a record without the column's field should fail at start: %v", err)
	}
	skeleton, _ := form.Contract.Skeleton("x")
	if !strings.Contains(skeleton, "L sform.Lookup[FLRow]") || !strings.Contains(skeleton, "func (f *F) LChange() {") {
		t.Errorf("skeleton:\n%s", skeleton)
	}
}
