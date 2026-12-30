package sform

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

const browseForm = `<form name="PickForm">
    <lookup name="Customer" caption="Nabywca" browse="dialog" onchange="CustomerChange">
      <column field="Name" caption="Nazwa &quot;pełna&quot;"/>
      <column field="City" caption="Miasto"/>
    </lookup>
    <lookup name="Plain" caption="Bez okna" display="Name"/>
</form>`

type browseCustomer struct{ Name, City string }

type browseTarget struct {
	Customer, Plain Lookup[browseCustomer]
	changes         int
}

func (f *browseTarget) CustomerChange() { f.changes++ }

func browseCustomers(text string) []browseCustomer {
	var out []browseCustomer
	for i := range 30 {
		c := browseCustomer{fmt.Sprintf("Firma %02d", i+1), []string{"Kraków", "Gdańsk", "Lublin"}[i%3]}
		if strings.Contains(c.Name+" "+c.City, text) {
			out = append(out, c)
		}
	}
	return out
}

// REQ: CTL-048
func TestLookupBrowsesInDialog(t *testing.T) {
	form, err := Parse(strings.NewReader(browseForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &browseTarget{}
	target.Customer.Find, target.Plain.Find = browseCustomers, browseCustomers
	app := NewApp("pl")
	if _, err := app.Add(form, target); err != nil {
		t.Fatal(err)
	}
	if app.classes["SformBrowsePickFormCustomer"] == nil || app.classes["SformBrowsePickFormPlain"] != nil {
		t.Fatal("only the field with browse should get a browse window")
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)

	c, path, page := wb.open("/PickForm/")
	if strings.Count(page, "data-sf-browse") != 1 || strings.Count(page, "data-sf-lookup-browse") != 1 {
		t.Error("only the field with browse should tell the page that its browse button opens the window")
	}
	c.arg = "find:Firma"
	c.send("element", "Customer", nil)
	c, _, page = wb.open(path)
	if !strings.Contains(page, `data-sf-pick="all"`) || !strings.Contains(page, "Pokaż wszystkie (30)…") || strings.Count(page, `role="option"`) != 21 {
		t.Fatalf("a list cut at 20 should offer all 30 records:\n%s", page)
	}
	c.arg = "pick:all"
	got := c.send("element", "Customer", nil)
	browsePath := resolve(path, got.Go)
	if !strings.HasPrefix(browsePath, "/SformBrowsePickFormCustomer/") {
		t.Fatalf("Show all should open the browse window, got %+v", got)
	}
	d, _, dpage := wb.open(browsePath)
	for _, want := range []string{`<body class="sf-page sf-modal">`, "Nabywca", `Nazwa "pełna"`, "Miasto", "Firma 15", ">Wybierz</button>", ">Anuluj</button>"} {
		if !strings.Contains(strings.ReplaceAll(dpage, "&#34;", `"`), want) {
			t.Errorf("the browse window lacks %q", want)
		}
	}
	if strings.Contains(dpage, "Firma 16") {
		t.Error("the window should show a page of 15 rows, not all of them")
	}
	d.arg = "open:4"
	if got := d.send("element", "Rows", nil); resolve(browsePath, got.Go) != path {
		t.Fatalf("opening a row should return to the form, got %+v", got)
	}
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)
	if !target.Customer.Chosen || target.Customer.Row.Name != "Firma 05" || target.changes != 1 {
		t.Errorf("the opened row should be chosen: %+v, changes %d", target.Customer.Row, target.changes)
	}

	// The chosen record: a list opened without typing points to it, and the window opens on its page with it selected.
	target.Customer.Set(browseCustomer{"Firma 20", "Gdańsk"})
	c.arg = "open:"
	c.send("element", "Customer", nil)
	c, _, page = wb.open(path)
	if !strings.Contains(page, `data-sf-pick="19" class="sf-lookup-at" aria-selected="true"`) {
		t.Error("the open list should point at the chosen record")
	}
	c.arg = "browse:"
	got = c.send("element", "Customer", nil)
	d, _, dpage = wb.open(resolve(path, got.Go))
	if !strings.Contains(dpage, "16–30") || !regexp.MustCompile(`class="sf-selected"[^>]*>\s*<td[^>]*>Firma 20<`).MatchString(dpage) ||
		!strings.Contains(dpage, `data-sf-icon="cancel"`) && !strings.Contains(dpage, "M18 6 6 18") {
		t.Errorf("the window should open on the chosen record's page with it selected:\n%s", dpage)
	}
	clearHidden := regexp.MustCompile(`id="sf-SformBrowsePickFormCustomer-Clear"[^>]* hidden[ >]`)
	if !strings.Contains(dpage, ">Wyczyść wybór</button>") || clearHidden.MatchString(dpage) {
		t.Error("an optional field with a choice should offer Clear in the window")
	}
	d.send("click", "Cancel", nil)
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)
	target.Customer.Set(browseCustomer{"Firma 05", "Lublin"})

	// The field's arrow opens the window at once; Anuluj (Cancel) leaves the choice as it was.
	c.arg = "browse:Gdańsk"
	got = c.send("element", "Customer", nil)
	d, browsePath, dpage = wb.open(resolve(path, got.Go))
	if strings.Contains(dpage, "Kraków") || !strings.Contains(dpage, "Firma 02") {
		t.Error("the window should show what the program found for the typed text")
	}
	d.send("click", "Cancel", nil)
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)
	if target.Customer.Row.Name != "Firma 05" || target.changes != 1 {
		t.Errorf("Cancel should keep the choice: %+v, changes %d", target.Customer.Row, target.changes)
	}

	// "Wyczyść wybór" (clear the choice) removes the choice and calls onchange.
	c.arg = "browse:"
	got = c.send("element", "Customer", nil)
	d, _, _ = wb.open(resolve(path, got.Go))
	d.send("click", "Clear", nil)
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)
	if target.Customer.Chosen || target.changes != 2 {
		t.Errorf("Clear should leave the field empty: chosen %v, changes %d", target.Customer.Chosen, target.changes)
	}
	// Without a choice (or in a mandatory field) there is no button.
	c.arg = "browse:"
	got = c.send("element", "Customer", nil)
	d, _, dpage = wb.open(resolve(path, got.Go))
	if !clearHidden.MatchString(dpage) {
		t.Error("with nothing chosen the window should not offer Clear")
	}
	d.send("click", "Cancel", nil)
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)

	// Without App (Bind, preview) the field works as without browse: without the "Pokaż wszystkie" (show all) row and
	// without a window.
	rt, err := Bind(form, &browseTarget{Customer: Lookup[browseCustomer]{Find: browseCustomers}, Plain: Lookup[browseCustomer]{Find: browseCustomers}})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	lc := (&web{t: t, srv: srv}).client("/", (&liveClient{t: t, srv: srv}).get("/"))
	lc.path = ""
	lc.arg = "find:Firma"
	lc.send("element", "Customer", nil)
	if page := lc.get("/"); strings.Contains(page, "data-sf-browse") || strings.Contains(page, `data-sf-pick="all"`) {
		t.Error("without an App the field should not offer the window")
	}
}

// REQ: CTL-048
func TestLookupBrowseChecked(t *testing.T) {
	if _, err := Parse(strings.NewReader(`<form name="F"><lookup name="L" caption="L" display="Name" browse="popup"/></form>`)); err == nil || !strings.Contains(err.Error(), CodeBadValue) {
		t.Errorf("browse takes only dialog: %v", err)
	}
	// A record without the field from a column: the window will not come into being, so App.Add reports the mismatch at
	// once (K3).
	form, err := Parse(strings.NewReader(`<form name="G"><lookup name="L" caption="L" browse="dialog"><column field="Missing" caption="X"/></lookup></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var target struct{ L Lookup[browseCustomer] }
	if _, err := NewApp("pl").Add(form, &target); err == nil {
		t.Error("a column the record lacks should stop App.Add")
	}
}
