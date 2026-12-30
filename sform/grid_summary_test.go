package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const summaryForm = `<form name="SumForm">
  <grid name="Items" multiselect="true" filterable="true" deletable="true">
    <column field="Name" caption="Nazwa" summary="count"/>
    <column field="Issued" caption="Data" summary="max"/>
    <column field="Amount" caption="Kwota" summary="sum"/>
    <column field="Paid" caption="Zapłacona"/>
  </grid>
  <grid name="Paged" pagesize="2">
    <column field="Name" caption="Nazwa"/>
    <column field="Amount" caption="Kwota" type="number" decimals="1" summary="avg"/>
  </grid>
  <grid name="Plain"><column field="Name" caption="Nazwa"/></grid>
  <buttons><button name="Go" caption="Dalej" enabled="{HasChecked}" onclick="GoClick"/></buttons>
</form>`

type summaryTarget struct {
	Items, Paged, Plain Grid[itemRow]
	Go                  Button
	seen                []int
}

func (f *summaryTarget) HasChecked() bool { return len(f.Items.Checked()) > 0 }
func (f *summaryTarget) GoClick()         { f.seen = f.Items.Checked() }

func newSummary(t *testing.T, prepare func(*summaryTarget)) (*liveClient, *summaryTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(summaryForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &summaryTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	target.Items.Rows, target.Paged.Rows, target.Plain.Rows = items(), items(), items()
	if prepare != nil {
		prepare(target)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

func summaryRow(page, grid string) string {
	_, rest, ok := strings.Cut(gridHTML(page, grid), `<tfoot>`)
	if !ok {
		return ""
	}
	return rest
}

// REQ: CTL-011
func TestGridSummaryRow(t *testing.T) {
	c, _ := newSummary(t, nil)
	page := c.get("/")
	foot := summaryRow(page, "Items")
	for _, want := range []string{
		`<tr class="sf-summary"><td></td>`, // selection column
		`<span class="sf-summary-kind">Liczba</span> 5</td>`,
		`<span class="sf-summary-kind">Maks</span> 05.12.2026</td>`,
		`<td class="sf-num" aria-label="Suma: Kwota">1927,74</td>`, // sum without a caption
	} {
		if !strings.Contains(foot, want) {
			t.Errorf("the summary lacks %s:\n%s", want, foot)
		}
	}
	// The summary covers all pages, not only the shown one.
	if foot = summaryRow(page, "Paged"); !strings.Contains(foot, `<span class="sf-summary-kind">Średnia</span> 385,5</td>`) {
		t.Errorf("average over all pages:\n%s", foot)
	}
	if summaryRow(page, "Plain") != "" {
		t.Error("a grid without summary columns has no summary row")
	}
	// The filter narrows the summary down to the shown rows.
	c.filter("Paid", "eq", "true", "")
	if foot = summaryRow(c.get("/"), "Items"); !strings.Contains(foot, `</span> 2</td>`) || !strings.Contains(foot, `>1507,75</td>`) {
		t.Errorf("summary after a filter:\n%s", foot)
	}
}

// REQ: CTL-011
func TestGridSummaryFromSource(t *testing.T) {
	c, _ := newSummary(t, func(f *summaryTarget) {
		f.Paged.Source = func(q Query) ([]itemRow, int, error) {
			f.Paged.Totals = map[string]any{"Amount": NewDecimal(12345, 1), "Name": "pominięte"}
			return items()[:2], 5, nil
		}
	})
	if foot := summaryRow(c.get("/"), "Paged"); !strings.Contains(foot, `</span> 1234,5</td>`) || strings.Contains(foot, "pominięte") {
		t.Errorf("a grid with a source shows the totals the program gave:\n%s", foot)
	}
}

// REQ: CTL-012
func TestGridMultiselect(t *testing.T) {
	c, target := newSummary(t, nil)
	page := c.get("/")
	if !strings.Contains(page, `data-sf-checkall="" aria-label="Zaznacz wszystkie wiersze"`) || strings.Count(gridHTML(page, "Items"), `data-sf-check="`) != 5 ||
		strings.Contains(gridHTML(page, "Plain"), "data-sf-check") {
		t.Fatal("multiselect adds a tick column, and only where asked")
	}
	// The selection goes with every event; indexes outside the grid are skipped.
	resp := c.send("select", "Items", map[string]any{"Items": -1, "Items#checked": []any{3, 1, 99, -2}})
	if got := target.Items.Checked(); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("checked = %v", got)
	}
	if len(resp.Nodes) == 0 {
		t.Error("ticking should let the program react (the button depends on it)")
	}
	if page = gridHTML(c.get("/"), "Items"); !strings.Contains(page, `data-sf-check="1" aria-label="Zaznacz ten wiersz" checked`) || strings.Count(page, " checked") != 2 {
		t.Errorf("ticks are drawn from the program's state:\n%s", page)
	}
	// A grid without multiselect does not accept selections.
	c.send("select", "Plain", map[string]any{"Plain": -1, "Plain#checked": []any{0}})
	if len(target.Plain.Checked()) != 0 {
		t.Error("a grid without multiselect took ticks")
	}
	// Deleting a row shifts the selections.
	c.send("click", "Go", map[string]any{"Items": -1, "Items#checked": []any{1, 3}})
	if !slices.Equal(target.seen, []int{1, 3}) {
		t.Errorf("the procedure saw %v", target.seen)
	}
	target.Items.Remove(1)
	if got := target.Items.Checked(); !slices.Equal(got, []int{2}) {
		t.Errorf("after removing row 1: %v", got)
	}
	target.Items.SetChecked()
	if len(target.Items.Checked()) != 0 {
		t.Error("SetChecked with no rows clears the ticks")
	}
}

// The program chooses the date notation in cells, and when it says nothing, the language does.
// REQ: CTL-014
func TestDateFormatInCells(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="T"><column field="Day"/><column field="Start"/><column field="None"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type row struct{ Day, Start, None time.Time }
	target := &struct{ T Grid[row] }{}
	day := time.Date(2026, 12, 5, 0, 0, 0, 0, time.Local)
	target.T.Rows = []row{{Day: day, Start: day.Add(9 * time.Hour)}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ lang, format, want string }{
		{"en", "", "2026-12-05"}, {"pl", "", "05.12.2026"}, {"fr", "", "05/12/2026"}, {"pl", "2 Jan 2006", "5 Dec 2026"},
	} {
		rt.Lang, rt.DateFormat = c.lang, c.format
		if html := rt.render().html; !strings.Contains(html, `<td class="sf-date">`+c.want+`</td><td class="sf-date">`+c.want+` 09:00</td><td class="sf-date"></td>`) {
			t.Errorf("%s %q: want %s in\n%s", c.lang, c.format, c.want, html)
		}
	}
	app := NewApp("pl")
	app.DateFormat = "2006/01/02"
	added, err := app.Add(form, target)
	if err != nil || added.DateFormat != "2006/01/02" {
		t.Errorf("the program's format does not reach its forms: %v", err)
	}
}

// Dragging over check boxes and Enter to the next cell are there only when the form asks for them.
// REQ: CTL-009 CTL-012
func TestDragSelectAndNextOnEnterAreOptIn(t *testing.T) {
	page := func(attrs string) (string, error) {
		form, err := Parse(strings.NewReader(`<form name="F"><grid name="T" ` + attrs + `><column field="A"/></grid></form>`))
		if err != nil {
			return "", err
		}
		rt, err := Bind(form, &struct{ T Grid[struct{ A string }] }{})
		if err != nil {
			t.Fatal(err)
		}
		return rt.render().html, nil
	}
	if html, _ := page(`multiselect="true" editable="true"`); strings.Contains(html, "data-sf-drag") || strings.Contains(html, "data-sf-next") {
		t.Error("nobody asked for dragging or for Enter moving to the next cell")
	}
	if html, _ := page(`multiselect="true" dragselect="true" editable="true" nextonenter="true"`); !strings.Contains(html, "data-sf-drag") || !strings.Contains(html, "data-sf-next") {
		t.Error("the page was not told about the options")
	}
	if _, err := page(`dragselect="true"`); err == nil {
		t.Error("dragselect without multiselect has nothing to tick")
	}
}

// A value typed right away in the target notation also refreshes what follows from it: the sum and the undo icon.
// REQ: CTL-009 CTL-011
func TestChangedCellRefreshesGrid(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="T" editable="true" deletable="true" editing="always">
  <column field="Amount" type="number" decimals="1" summary="sum"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct {
		T Grid[struct{ Amount Decimal }]
	}{}
	target.T.Rows = append(make([]struct{ Amount Decimal }, 1), struct{ Amount Decimal }{NewDecimal(2, 0)})
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	defer srv.Close()
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	resp := c.send("change", "T.0.Amount", map[string]any{"T": 0, "T.0.Amount": "1.5", "T.1.Amount": "2.0"})
	if len(resp.Nodes) != 1 || !strings.Contains(resp.Nodes[0].HTML, ">3.5</td>") || !strings.Contains(resp.Nodes[0].HTML, "data-sf-undo") {
		t.Errorf("the new total and the undo icon did not reach the page: %+v", resp.Nodes)
	}
}
