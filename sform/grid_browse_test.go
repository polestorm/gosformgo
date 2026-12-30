package sform

import (
	"errors"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const listForm = `<form name="ListForm">
  <grid name="Items" caption="Faktury" sortable="true" pagesize="3" enabled="{Unlocked}" onopen="ItemOpen" onselect="ItemSelect">
    <column field="Name" caption="Nazwa" width="fill"/>
    <column field="Issued" caption="Data" sorted="desc"/>
    <column field="Amount" caption="Kwota" sortable="false"/>
    <column field="Paid" caption="Zapłacona" visible="{ShowPaid}"/>
    <action name="Pay" caption="Zapłać" enabled="{CanPay}" onclick="PayClick"/>
  </grid>
  <grid name="All"/>
</form>`

type itemRow struct {
	ID     int `sform:"key"`
	Name   string
	Issued time.Time
	Amount Decimal
	Paid   bool
}

type listTarget struct {
	Items Grid[itemRow]
	All   Grid[itemRow]

	locked, hidePaid bool
	opened, selected []int
	paid             []int
}

func (f *listTarget) Unlocked() bool     { return !f.locked }
func (f *listTarget) ShowPaid() bool     { return !f.hidePaid }
func (f *listTarget) CanPay() bool       { return !f.Items.Row().Paid }
func (f *listTarget) ItemOpen(row int)   { f.opened = append(f.opened, row) }
func (f *listTarget) ItemSelect(row int) { f.selected = append(f.selected, row) }
func (f *listTarget) PayClick(row int) {
	f.paid = append(f.paid, f.Items.Rows[row].ID)
	f.Items.Rows[row].Paid = true
}

func day(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }

func items() []itemRow {
	dec := func(s string) Decimal { d, _ := ParseDecimal(s); return d }
	return []itemRow{
		{1, "Beta", day(3), dec("1500.50"), true},
		{2, "alfa", day(5), dec("20"), false},
		{3, "Gamma", day(1), dec("300"), false},
		{4, "Delta", day(4), dec("7.25"), true},
		{5, "Epsilon", day(2), dec("99.99"), false},
	}
}

func newList(t *testing.T, setup func(*listTarget)) (*liveClient, *listTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(listForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &listTarget{}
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

// tell sends the grid's own event, just as the page script does.
func (c *liveClient) tell(grid, arg string) eventResponse {
	c.t.Helper()
	c.arg = arg
	return c.send("element", grid, nil)
}

var rowRe = regexp.MustCompile(`<tr data-sf-row="(\d+)"[^>]*><td>([^<]*)</td>`)

// shown returns the first cells of the shown rows of the Items grid, in order.
func shown(html string) []string {
	html, _, _ = strings.Cut(html, `data-sf-grid="All"`)
	var out []string
	for _, m := range rowRe.FindAllStringSubmatch(html, -1) {
		out = append(out, m[2])
	}
	return out
}

// REQ: CTL-007
func TestBrowseGridShowsRowsOfTheSource(t *testing.T) {
	c, _ := newList(t, nil)
	page := c.get("/")
	items, all, _ := strings.Cut(page, `data-sf-grid="All"`)
	// Initial order from the file (Data descending), page 1 of 2; data-sf-row is the row index in Rows.
	if got := shown(page); !slices.Equal(got, []string{"alfa", "Delta", "Beta"}) {
		t.Errorf("first page in the file's order: %v", got)
	}
	for _, want := range []string{
		`<caption>Faktury</caption>`,
		`<th scope="col" class="sf-fill" aria-sort="none"><button type="button" class="sf-sort" data-sf-sort="Name">Nazwa</button></th>`,
		`<th scope="col" class="sf-date" aria-sort="descending"><button type="button" class="sf-sort" data-sf-sort="Issued">Data</button></th>`,
		`<th scope="col" class="sf-num">Kwota</th>`, // sortable="false": no button
		`<tr data-sf-row="1" id="sf-ListForm-Items-row-1" tabindex="0"><td>alfa</td><td class="sf-date">05.12.2026</td><td class="sf-num">20</td><td class="sf-mark"><span class="sf-bool"><span class="sf-hidden-text">nie</span></span></td>`,
		`<td class="sf-num">1500,50</td><td class="sf-mark"><span class="sf-bool" data-sf-on><span class="sf-hidden-text">tak</span></span></td>`,
		`<span class="sf-pager-count">1–3 z 5</span>`,
		`<span class="sf-pager-page">1 / 2</span>`,
		`data-sf-page="2" aria-label="Następna strona">›</button>`,
		`data-sf-page="0" aria-label="Poprzednia strona" disabled>‹</button>`,
	} {
		if !strings.Contains(items, want) {
			t.Errorf("the grid lacks %s", want)
		}
	}
	// The action is computed for each row separately: paid ones cannot be paid.
	if n := strings.Count(items, `data-sf-action="Pay">Zapłać</button>`); n != 1 {
		t.Errorf("%d rows of the page can be paid, want 1", n)
	}
	if n := strings.Count(items, `data-sf-action="Pay" disabled>Zapłać</button>`); n != 2 {
		t.Errorf("%d rows of the page cannot be paid, want 2", n)
	}
	// A grid without columns shows all fields of the row in their order; here there are no rows.
	for _, want := range []string{`<th scope="col" class="sf-num">ID</th><th scope="col">Name</th><th scope="col" class="sf-date">Issued</th>`, `class="sf-empty">Brak wierszy</td>`} {
		if !strings.Contains(all, want) {
			t.Errorf("the grid without columns lacks %s:\n%s", want, all)
		}
	}
}

// REQ: CTL-007
func TestBrowseGridSortsAndPages(t *testing.T) {
	c, target := newList(t, nil)
	c.tell("Items", "sort:Name")
	if got := shown(c.get("/")); !slices.Equal(got, []string{"alfa", "Beta", "Delta"}) {
		t.Errorf("sorted by name: %v", got)
	}
	if target.Items.Rows[0].Name != "Beta" {
		t.Error("sorting should not reorder the program's rows")
	}
	c.tell("Items", "sort:Name")
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Gamma", "Epsilon", "Delta"}) {
		t.Errorf("sorted by name, descending: %v", got)
	}
	c.tell("Items", "page:2")
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Beta", "alfa"}) || target.Items.Page() != 2 {
		t.Errorf("second page: %v, page %d", got, target.Items.Page())
	}
	// The page cannot ask for what the form does not allow.
	for _, arg := range []string{"sort:Amount", "sort:ID", "sort:Nobody", "page:9", "page:0", "page:x"} {
		c.tell("Items", arg)
	}
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Beta", "alfa"}) {
		t.Errorf("a request the form does not allow changed the grid: %v", got)
	}
	// The program controls the same things: order, page.
	target.Items.SetSort("Amount", false)
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Delta", "alfa", "Epsilon"}) {
		t.Errorf("sorted by the program: %v", got)
	}
	target.Items.GoTo(7) // past the last one: the last existing one
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Gamma", "Beta"}) || target.Items.Page() != 2 {
		t.Errorf("past the last page: %v, page %d", got, target.Items.Page())
	}
}

// REQ: CTL-007
func TestBrowseGridRowEvents(t *testing.T) {
	c, target := newList(t, nil)
	c.get("/")
	c.send("select", "Items", map[string]any{"Items": 3})
	if target.Items.Selected != 3 || !slices.Equal(target.selected, []int{3}) || target.Items.Current().Name != "Delta" {
		t.Fatalf("selection: %d, onselect %v", target.Items.Selected, target.selected)
	}
	if page := c.get("/"); !strings.Contains(page, `<tr data-sf-row="3" id="sf-ListForm-Items-row-3" tabindex="0" class="sf-selected">`) {
		t.Error("the selected row is not marked")
	}
	c.tell("Items", "open:1")
	if !slices.Equal(target.opened, []int{1}) || target.Items.Selected != 1 {
		t.Errorf("open: %v, selected %d", target.opened, target.Items.Selected)
	}
	// Action: only on a row for which it is available; the procedure gets the row index.
	c.tell("Items", "action:Pay:0") // already paid
	c.tell("Items", "action:Pay:9")
	c.tell("Items", "action:Nobody:1")
	if len(target.paid) != 0 {
		t.Fatalf("an action that is not available ran: %v", target.paid)
	}
	resp := c.tell("Items", "action:Pay:1")
	if !slices.Equal(target.paid, []int{2}) || !target.Items.Rows[1].Paid {
		t.Fatalf("the action did not run: %v", target.paid)
	}
	if h, ok := patch(resp, "Items"); !ok || !strings.Contains(h, `<td class="sf-mark"><span class="sf-bool" data-sf-on><span class="sf-hidden-text">tak</span></span></td><td class="sf-actions"><button type="button" class="sf-button" data-sf-action="Pay" disabled>`) {
		t.Errorf("the grid should come back with the paid row: %+v", resp.Nodes)
	}
	// A grid disabled by the program does not accept events; a hidden column disappears.
	target.locked, target.hidePaid = true, true
	page := c.get("/")
	if strings.Contains(page, "Zapłacona") || !strings.Contains(page, `data-sf-sort="Name" disabled>`) {
		t.Error("a hidden column is shown, or a disabled grid can be sorted")
	}
	c.tell("Items", "open:2")
	c.tell("Items", "sort:Name")
	if len(target.opened) != 1 || target.Items.Sorting()[0].Field != "Issued" {
		t.Errorf("a disabled grid took an event: %v %v", target.opened, target.Items.Sorting())
	}
}

// REQ: CTL-007
func TestBrowseGridWithASource(t *testing.T) {
	var asked []Query
	all := items()
	var fail error
	c, target := newList(t, func(f *listTarget) {
		f.Items.Rows = nil
		f.Items.Source = func(q Query) ([]itemRow, int, error) {
			asked = append(asked, q)
			if fail != nil {
				return nil, 0, fail
			}
			rows := slices.Clone(all)
			slices.SortFunc(rows, func(a, b itemRow) int { return b.Issued.Compare(a.Issued) })
			return rows[min(q.Offset, len(rows)):min(q.Offset+q.Limit, len(rows))], len(rows), nil
		}
	})
	if got := shown(c.get("/")); !slices.Equal(got, []string{"alfa", "Delta", "Beta"}) {
		t.Fatalf("first page from the source: %v", got)
	}
	want := Query{Offset: 0, Limit: 3, Sort: []SortKey{{"Issued", true}}}
	if len(asked) != 1 || asked[0].Offset != want.Offset || asked[0].Limit != want.Limit || !slices.Equal(asked[0].Sort, want.Sort) {
		t.Fatalf("the source should be asked once, for the first page in the file's order: %+v", asked)
	}
	c.get("/")
	if len(asked) != 1 {
		t.Errorf("showing the page again asked the source again: %d", len(asked))
	}
	if target.Items.Total() != 5 || len(target.Items.Rows) != 3 {
		t.Errorf("total %d, rows held %d", target.Items.Total(), len(target.Items.Rows))
	}
	// The selection returns to the same record after a new fetch, although it changed its place.
	c.send("select", "Items", map[string]any{"Items": 2}) // Beta, ID 1
	all = append(all, itemRow{6, "Nowa", day(9), Decimal{}, false})
	target.Items.Refresh()
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Nowa", "alfa", "Delta"}) || target.Items.Selected != -1 {
		t.Errorf("after a refresh: %v, selected %d (Beta left the page)", got, target.Items.Selected)
	}
	c.send("select", "Items", map[string]any{"Items": 2}) // Delta, ID 4
	all = all[:5]
	target.Items.Refresh()
	if c.get("/"); target.Items.Selected != 1 || target.Items.Current().Name != "Delta" {
		t.Errorf("the selection should follow the record: %d", target.Items.Selected)
	}
	c.tell("Items", "page:2")
	if got := shown(c.get("/")); !slices.Equal(got, []string{"Epsilon", "Gamma"}) || asked[len(asked)-1].Offset != 3 || target.Items.Selected != -1 {
		t.Errorf("second page: %v, asked %+v", got, asked[len(asked)-1])
	}
	// Rows went away: a page past the last one goes back to the last one. A source error shows in the grid.
	all = all[:2]
	target.Items.Refresh()
	if got := shown(c.get("/")); !slices.Equal(got, []string{"alfa", "Beta"}) || target.Items.Page() != 1 {
		t.Errorf("after rows went away: %v, page %d", got, target.Items.Page())
	}
	fail = errors.New("baza nie odpowiada")
	target.Items.Refresh()
	if page := c.get("/"); !strings.Contains(page, `class="sf-error" role="alert">baza nie odpowiada</td>`) {
		t.Error("the source's error is not shown")
	}
}

// REQ: CTL-007
func TestBrowseGridContract(t *testing.T) {
	form, err := Parse(strings.NewReader(listForm))
	if err != nil {
		t.Fatal(err)
	}
	var cols []string
	for _, col := range form.Contract.Grids[0].Columns {
		cols = append(cols, col.Name)
	}
	if !slices.Equal(cols, []string{"Name", "Issued", "Amount", "Paid"}) {
		t.Errorf("the contract should list the columns' fields and not the actions: %v", cols)
	}
	rowArg := map[string]bool{}
	for _, h := range form.Contract.Handlers {
		rowArg[h.Name] = h.Row
	}
	if !rowArg["ItemOpen"] || !rowArg["ItemSelect"] || !rowArg["PayClick"] {
		t.Errorf("grid and action procedures take the row: %v", rowArg)
	}
	// A column that is not in the row, or a type the grid cannot show: a binding error.
	type shortRow struct{ Name string }
	type oddRow struct {
		Name   string
		Issued []byte
		Amount Decimal
		Paid   bool
	}
	type short struct {
		Items Grid[shortRow]
		All   Grid[shortRow]
		listTarget
	}
	type odd struct {
		Items Grid[oddRow]
		All   Grid[oddRow]
		listTarget
	}
	var bind *BindError
	if _, err := Bind(form, &short{}); !errors.As(err, &bind) || !strings.Contains(err.Error(), "Issued") {
		t.Errorf("a row without a column's field should be refused: %v", err)
	}
	if _, err := Bind(form, &odd{}); !errors.As(err, &bind) {
		t.Errorf("a field the grid cannot show should be refused: %v", err)
	}
}
