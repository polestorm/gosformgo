package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const filterForm = `<form name="FilterForm">
  <grid name="Items" filterable="true" pagesize="3">
    <column field="Name" caption="Nazwa"/>
    <column field="Issued" caption="Data"/>
    <column field="Amount" caption="Kwota"/>
    <column field="Paid" caption="Zapłacona"/>
    <column field="ID" caption="Nr" filterable="false"/>
  </grid>
</form>`

type filterTarget struct{ Items Grid[itemRow] }

func newFilter(t *testing.T, setup func(*filterTarget)) (*liveClient, *filterTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(filterForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &filterTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	target.Items.Rows = items()
	if setup != nil {
		setup(target)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

func (c *liveClient) filter(field, op, value, to string) {
	c.t.Helper()
	c.tell("Items", `filter:{"field":"`+field+`","op":"`+op+`","value":"`+value+`","to":"`+to+`"}`)
}

// REQ: CTL-008
func TestGridFilterByFieldType(t *testing.T) {
	c, target := newFilter(t, nil)
	page := c.get("/")
	for _, want := range []string{
		`<tr class="sf-filters">`,
		// text: kinds of text conditions, the first is "contains"
		`data-sf-filter-op="Name" aria-label="Warunek: Nazwa"><option value="contains" selected>zawiera</option>`,
		`<input type="search" class="sf-input" id="sf-FilterForm-Items-filter-Name" data-sf-filter="Name" value=""`,
		// number and date: comparisons and range
		`data-sf-filter-op="Amount" aria-label="Warunek: Kwota"><option value="eq" selected>równe</option>`,
		`<option value="ge">≥</option><option value="between">od–do</option></select><input type="text" inputmode="decimal"`,
		`<input type="date" class="sf-input" id="sf-FilterForm-Items-filter-Issued"`,
		// yes/no field: a list instead of a condition
		`data-sf-filter="Paid" data-sf-op="eq" aria-label="Filtr: Zapłacona"><option value="" selected>wszystkie</option><option value="true">tak</option>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the filter row lacks %s", want)
		}
	}
	if strings.Contains(page, `data-sf-filter="ID"`) || strings.Contains(page, "data-sf-nofilter") {
		t.Error("a column that is not filterable has a filter, or there is something to clear")
	}
	check := func(what string, want ...string) {
		t.Helper()
		if got := shown(c.get("/")); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	c.filter("Name", "contains", "TA", "")
	check("contains, any case", "Beta", "Delta")
	c.filter("Name", "starts", "d", "")
	check("a new condition replaces the field's old one", "Delta")
	c.filter("Name", "contains", "", "")
	check("an empty value removes the condition", "Beta", "alfa", "Gamma")
	c.filter("Amount", "ge", "99,99", "")
	check("number at least", "Beta", "Gamma", "Epsilon")
	c.filter("Paid", "eq", "false", "")
	check("conditions on two fields", "Gamma", "Epsilon")
	c.filter("Amount", "between", "", "100")
	check("range without a lower end", "alfa", "Epsilon")
	if page := c.get("/"); !strings.Contains(page, `data-sf-filter-to="Amount" value="100"`) || !strings.Contains(page, `<option value="false" selected>nie</option>`) ||
		!strings.Contains(page, `</svg>Wyczyść filtry</button>`) || !strings.Contains(page, `<span class="sf-pager-count">1–2 z 2</span>`) {
		t.Errorf("the conditions should be shown back in the filter row:\n%s", page)
	}
	if got := target.Items.Filters(); len(got) != 2 || got[1].Field != "Amount" || got[1].Op != FilterBetween || got[1].Value != nil {
		t.Errorf("the program should see the conditions: %+v", got)
	}
	c.tell("Items", "nofilter:")
	c.filter("Issued", "between", "2026-12-02", "2026-12-04")
	check("days from–to, both ends in", "Beta", "Delta", "Epsilon")
	c.filter("Issued", "lt", "2026-12-02", "")
	check("before a day", "Gamma")
	// A value that cannot be read: a message at the field, the typed text stays, the old condition too.
	c.filter("Issued", "lt", "wczoraj", "")
	if page := c.get("/"); !strings.Contains(page, `value="wczoraj"`) || !strings.Contains(page, `role="alert">Wpisz datę</div>`) {
		t.Error("a value that cannot be read should be reported at the field")
	}
	check("the last good condition still holds", "Gamma")
	c.tell("Items", "nofilter:")
	// The chosen kind of condition stays before a value appears.
	c.filter("Amount", "between", "", "")
	if page := c.get("/"); !strings.Contains(page, `<option value="between" selected>`) || !strings.Contains(page, `data-sf-filter-to="Amount"`) || len(target.Items.Filters()) != 0 {
		t.Error("the chosen kind of condition should stay, with no condition set")
	}
	// The page cannot filter a column the form does not allow, nor with a condition outside the field type.
	c.filter("ID", "eq", "1", "")
	c.filter("Amount", "contains", "5", "")
	c.filter("Nobody", "eq", "1", "")
	if got := target.Items.Filters(); len(got) != 0 {
		t.Errorf("a condition the form does not allow was taken: %+v", got)
	}
	// The program sets the same; empty and not empty need no value.
	target.Items.SetFilter("Name", FilterNotContains, "a")
	check("set by the program", "Epsilon")
	target.Items.ClearFilter("Name")
	target.Items.Rows[2].Name = " "
	target.Items.SetFilter("Name", FilterEmpty, nil)
	if got := shown(c.get("/")); len(got) != 1 {
		t.Errorf("empty: %v", got)
	}
}

// REQ: CTL-008
func TestGridFilterGoesToTheSource(t *testing.T) {
	var asked []Query
	c, target := newFilter(t, func(f *filterTarget) {
		f.Items.Rows = nil
		f.Items.Source = func(q Query) ([]itemRow, int, error) {
			asked = append(asked, q)
			return items()[:1], 1, nil
		}
	})
	c.get("/")
	c.tell("Items", "page:1")
	c.filter("Amount", "gt", "1 000,5", "")
	c.get("/")
	last := asked[len(asked)-1]
	want, _ := ParseDecimal("1000.5")
	if len(last.Filters) != 1 || last.Filters[0].Field != "Amount" || last.Filters[0].Op != FilterGreater || last.Filters[0].Value.(Decimal).Cmp(want) != 0 || last.Offset != 0 {
		t.Errorf("the source should get the condition with a typed value: %+v", last)
	}
	if len(target.Items.Rows) != 1 {
		t.Error("the grid should not filter what the source returned")
	}
}

func TestGridFilterErrors(t *testing.T) {
	for _, src := range []string{
		`<grid name="T" filterable="true"><column><edit name="B"/></column></grid>`,
		`<grid name="T"><column filterable="true"><edit name="B"/></column></grid>`,
	} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + src + `</form>`)); err == nil {
			t.Errorf("a filter on a column of controls should be refused: %s", src)
		}
	}
}
