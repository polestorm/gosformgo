package sform

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const layoutForm = `<form name="LayoutForm"%s>
  <grid name="Items" sortable="true" filterable="true" resizable="true" hideable="true" movable="true">
    <column field="Name" caption="Nazwa" hideable="false"/>
    <column field="Issued" caption="Data"/>
    <column field="Amount" caption="Kwota" resizable="false" movable="false"/>
    <column field="Paid" caption="Zapłacona"/>
  </grid>
</form>`

type layoutTarget struct{ Items Grid[itemRow] }

// newLayout builds a program with one form; each open is a new instance of the same owner.
func newLayout(t *testing.T, formAttrs string, store Settings) (open func() (*liveClient, *layoutTarget)) {
	t.Helper()
	form, err := Parse(strings.NewReader(strings.Replace(layoutForm, "%s", formAttrs, 1)))
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp("pl")
	app.Settings = store
	var made []*layoutTarget
	if err := Register(app, form, func(*Create) (*layoutTarget, error) {
		f := &layoutTarget{}
		f.Items.Rows = items()
		made = append(made, f)
		return f, nil
	}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return func() (*liveClient, *layoutTarget) {
		t.Helper()
		resp, err := http.Get(srv.URL + "/LayoutForm/")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		page, _ := io.ReadAll(resp.Body)
		c := &liveClient{t: t, srv: srv, path: strings.TrimSuffix(resp.Request.URL.Path, "/")}
		c.token = tokenRe.FindStringSubmatch(string(page))[1]
		return c, made[len(made)-1]
	}
}

func (c *liveClient) page() string { return c.get(c.path + "/") }

var headRe = regexp.MustCompile(`<th scope="col"[^>]*>(?:<button[^>]*>)?([^<]+)`)

// heads returns the headers of the shown columns, in order.
func heads(page string) []string {
	var out []string
	for _, m := range headRe.FindAllStringSubmatch(page, -1) {
		out = append(out, m[1])
	}
	return out
}

// REQ: CTL-010
func TestGridLayoutIsTheUsers(t *testing.T) {
	dir := t.TempDir()
	open := newLayout(t, "", FileSettings(dir))
	c, _ := open()
	page := c.page()
	for _, want := range []string{
		`<button type="button" class="sf-button sf-pin" data-sf-pin aria-pressed="false">Zapamiętuj widok</button>`,
		`data-sf-defaults>Ustawienia domyślne</button>`,
		`<details class="sf-columns" data-sf-columns=""><summary class="sf-button">Kolumny</summary>`,
		`<input type="checkbox" data-sf-colshow="Name" checked disabled> Nazwa</label>`, // hideable="false"
		`<input type="checkbox" data-sf-colshow="Issued" checked> Data</label><button type="button" class="sf-button" data-sf-shift="Issued:-1" aria-label="Przesuń wyżej: Data">`,
		`draggable="true" data-sf-move="Issued"`,
		`<span class="sf-resize" data-sf-resize="Name" aria-hidden="true"></span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Contains(page, `data-sf-resize="Amount"`) || strings.Contains(page, `data-sf-move="Amount"`) || strings.Contains(page, `data-sf-shift="Amount`) {
		t.Error("a column the form keeps fixed can be resized or moved")
	}
	c.tell("Items", "width:Name:200")
	c.tell("Items", "width:Issued:5")     // too narrow: the smallest allowed
	c.tell("Items", "width:Amount:300")   // resizable="false"
	c.tell("Items", "hide:Amount")        //
	c.tell("Items", "hide:Name")          // hideable="false"
	c.tell("Items", "move:Paid:Name")     // before Nazwa
	c.tell("Items", "shift:Issued:1")     // after Kwota (hidden)
	c.tell("Items", "move:Amount:Name")   // movable="false"
	c.tell("Items", "width:Nobody:100")   //
	c.tell("Items", `sort:Name`)          // view state: without the pin it is not remembered
	c.filter("Name", "contains", "a", "") //
	page = c.page()
	if got := heads(page); !slices.Equal(got, []string{"Zapłacona", "Nazwa", "Data"}) {
		t.Errorf("columns after the user's changes: %v", got)
	}
	if !strings.Contains(page, `data-sf-width="200"`) || !strings.Contains(page, `data-sf-width="40"`) || strings.Contains(page, `data-sf-width="300"`) ||
		!strings.Contains(page, `data-sf-colshow="Amount"> Kwota`) {
		t.Errorf("widths or the column list are wrong:\n%s", page)
	}
	// The next instance of the same owner gets the layout, but not the order or the filter.
	c2, target2 := open()
	page = c2.page()
	if got := heads(page); !slices.Equal(got, []string{"Zapłacona", "Nazwa", "Data"}) || !strings.Contains(page, `data-sf-width="200"`) {
		t.Errorf("the layout should be the user's in a new instance: %v", got)
	}
	if len(target2.Items.Filters()) != 0 || len(target2.Items.Sorting()) != 0 {
		t.Error("without the pin the state of the view should not be remembered")
	}
	// Pin: the view state is remembered too. The page is drawn anew after it.
	if resp := c2.send("view", "pin", nil); resp.Go == "" {
		t.Error("the page should be drawn again after the pin")
	}
	c2.tell("Items", "sort:Issued")
	c2.filter("Issued", "ge", "2026-12-03", "")
	c2.tell("Items", "show:Amount")
	c3, target3 := open()
	page = c3.page()
	if !strings.Contains(page, `data-sf-pin aria-pressed="true"`) || !slices.Equal(heads(page), []string{"Zapłacona", "Nazwa", "Kwota", "Data"}) {
		t.Errorf("the pin or the layout was not kept: %v", heads(page))
	}
	if f := target3.Items.Filters(); len(f) != 1 || f[0].Op != FilterGreaterEq || !f[0].Value.(time.Time).Equal(day(3)) {
		t.Errorf("the filter should come back: %+v", f)
	}
	if s := target3.Items.Sorting(); len(s) != 1 || s[0].Field != "Issued" {
		t.Errorf("the order should come back: %+v", s)
	}
	if got := strings.Count(page, `<tr data-sf-row=`); got != 3 {
		t.Errorf("the restored filter should be applied: %d rows", got)
	}
	// Default settings: everything remembered disappears, the pin included.
	if resp := c3.send("view", "defaults", nil); resp.Go == "" {
		t.Error("the page should be drawn again after the defaults")
	}
	if page = c3.page(); !slices.Equal(heads(page), []string{"Nazwa", "Data", "Kwota", "Zapłacona"}) || strings.Contains(page, "data-sf-width") {
		t.Errorf("the layout should be the file's again: %v", heads(page))
	}
	c4, target4 := open()
	if page = c4.page(); !strings.Contains(page, `aria-pressed="false"`) || len(target4.Items.Filters()) != 0 || !slices.Equal(heads(page), []string{"Nazwa", "Data", "Kwota", "Zapłacona"}) {
		t.Error("after the defaults a new instance should start from the file")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*", "*")); len(left) != 0 {
		t.Errorf("the store should hold nothing: %v", left)
	}
}

// REQ: CTL-010
func TestGridLayoutWithoutAStore(t *testing.T) {
	// Without a store the layout lives in the instance, and there is no pin and no default settings.
	open := newLayout(t, "", nil)
	c, _ := open()
	c.tell("Items", "hide:Paid")
	if page := c.page(); strings.Contains(page, "data-sf-pin") || strings.Contains(page, "data-sf-defaults") || !slices.Equal(heads(page), []string{"Nazwa", "Data", "Kwota"}) {
		t.Errorf("without a store: %v", heads(page))
	}
	if resp := c.send("view", "pin", nil); resp.Go != "" {
		t.Error("the pin should do nothing without a store")
	}
	c2, _ := open()
	if got := heads(c2.page()); len(got) != 4 {
		t.Errorf("another instance should not see the layout: %v", got)
	}
	// A form can do without the pin.
	open = newLayout(t, ` pin="false"`, FileSettings(t.TempDir()))
	c, _ = open()
	if page := c.page(); strings.Contains(page, "data-sf-pin") || strings.Contains(page, "data-sf-defaults") {
		t.Error(`pin="false" should leave the form without the pin`)
	}
}

// REQ: CTL-010
func TestFileSettings(t *testing.T) {
	dir := t.TempDir()
	s := FileSettings(dir)
	if data, err := s.Load("anna@example.com", "F"); data != nil || err != nil {
		t.Fatalf("nothing stored: %q %v", data, err)
	}
	if err := s.Save("anna@example.com", "F", []byte(`{"pin":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("../../jan", "F", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if data, _ := s.Load("anna@example.com", "F"); string(data) != `{"pin":true}` {
		t.Errorf("loaded %q", data)
	}
	// The owner key does not choose the place on disk: everything lies under the given directory.
	files, _ := filepath.Glob(filepath.Join(dir, "*", "F.json"))
	if len(files) != 2 {
		t.Errorf("files: %v", files)
	}
	// Windows has no Unix permission bits (Go reports -rw-rw-rw-), so there only the place on disk is checked.
	if info, _ := os.Stat(files[0]); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("settings should be readable by the program only: %v", info.Mode())
	}
	if err := s.Save("anna@example.com", "F", nil); err != nil {
		t.Fatal(err)
	}
	if data, _ := s.Load("anna@example.com", "F"); data != nil {
		t.Errorf("forgotten settings came back: %q", data)
	}
	if err := s.Save("nobody", "F", nil); err != nil {
		t.Errorf("forgetting what was never stored: %v", err)
	}
}
