package sform

import (
	"errors"
	"fmt"
	"maps"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// scripted is a program without a Go struct for tests: it listens to the given events and records the calls.
type scripted struct {
	listens map[string][]Listen
	mu      sync.Mutex // destroy comes from a separate goroutine
	calls   []string
	on      func(w *Window, element, event string, args Args) error
}

func (s *scripted) Listens(form string) []Listen { return s.listens[form] }

func (s *scripted) Handle(w *Window, element, event string, args Args) error {
	call := element + " " + event
	if len(args) > 0 {
		call += fmt.Sprint(" ", map[string]any(args))
	}
	s.mu.Lock()
	s.calls = append(s.calls, call)
	s.mu.Unlock()
	if s.on != nil {
		return s.on(w, element, event, args)
	}
	return nil
}

const programForm = `<form name="Order">
  <edit name="Customer" caption="Klient"/>
  <number name="Qty" caption="Ilość" var="enabled"/>
  <check name="Paid" caption="Zapłacono"/>
  <date name="Due" caption="Termin"/>
  <button name="Calc" caption="Policz"/>
  <button name="Save" caption="Zapisz" type="save"/>
</form>`

// startProgram adds forms to an application with program p and opens the first one.
func startProgram(t *testing.T, p Program, sources ...string) (*liveClient, *web) {
	t.Helper()
	app := NewApp("pl")
	var forms []*Form
	for _, src := range sources {
		form, err := Parse(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		forms = append(forms, form)
	}
	if err := app.AddProgram(p, forms...); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, _, _ := wb.open("/")
	return c, wb
}

// A program without a Go struct listens to events, reads and changes the window state by name, and an assignment does
// not call change.
// REQ: APP-011
func TestProgramHandlesEventsAndState(t *testing.T) {
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	p := &scripted{listens: map[string][]Listen{"Order": {
		{"Order", "create"}, {"Customer", "change"}, {"Calc", "click"}, {"Customer", "exit"},
	}}}
	p.on = func(w *Window, element, event string, args Args) error {
		switch element + " " + event {
		case "Order create":
			for _, set := range []struct {
				name string
				v    any
			}{{"Customer", "Anna"}, {"Qty", 3}, {"Paid", true}, {"Due", due}} {
				if err := w.Set(set.name, "value", set.v); err != nil {
					return err
				}
			}
		case "Calc click":
			qty, err := w.Get("Qty", "value")
			if err != nil {
				return err
			}
			if err := w.Set("Qty", "value", qty.(Decimal).Add(NewDecimal(1, 0))); err != nil {
				return err
			}
			return w.Set("Qty", "enabled", false)
		}
		return nil
	}
	c, _ := startProgram(t, p, programForm)
	page := c.page()
	for _, want := range []string{`value="Anna"`, `value="3"`, `checked`, `value="2026-12-31"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page should show the values set at create: %s", want)
		}
	}
	if strings.Contains(page, called) {
		t.Error("the names of the program's procedures must not reach the page")
	}
	c.send("change", "Customer", map[string]any{"Customer": "Bogdan"})
	c.send("click", "Calc", nil)
	c.send("click", "Save", nil)
	want := []string{"Order create map[arg:<nil>]", "Customer change", "Calc click", "Save action map[action:save]"}
	if strings.Join(p.calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s\nwant:\n%s", strings.Join(p.calls, "\n"), strings.Join(want, "\n"))
	}
	page = c.page()
	if !strings.Contains(page, `value="4"`) || !strings.Contains(page, `value="Bogdan"`) {
		t.Error("the click should see the value the user typed and its change should show")
	}
	if !strings.Contains(page, `data-sf-on="{&#34;Customer&#34;:[&#34;exit&#34;]}"`) {
		t.Errorf("the page should send only the shared events the program listens to:\n%s", page)
	}
}

// Get and Set report errors with a stable code; writing a property is subject to var, and a value has its type.
// REQ: APP-011
// Window.Set rounds a number to the field's places at once: Get in the same event gives what the user will see.
// REQ: CTL-077
func TestProgramSetRoundsToTheFieldPlaces(t *testing.T) {
	var got any
	p := &scripted{listens: map[string][]Listen{"F": {{"Calc", "click"}}}}
	p.on = func(w *Window, element, event string, args Args) error {
		if err := w.Set("A", "value", NewDecimal(10, 0).Quo(NewDecimal(3, 0), 10, HalfAway)); err != nil {
			return err
		}
		var err error
		got, err = w.Get("A", "value")
		return err
	}
	c, _ := startProgram(t, p, `<form name="F"><number name="A" decimals="2"/><button name="Calc" caption="Licz"/></form>`)
	c.send("change", "A", map[string]any{"A": "abc"}) // text that cannot be read
	c.send("click", "Calc", nil)
	if d, ok := got.(Decimal); !ok || d.String() != "3.33" {
		t.Errorf("Get after Set = %v, want 3.33", got)
	}
	if page := c.page(); !strings.Contains(page, `value="3,33"`) || strings.Contains(page, `value="abc"`) {
		t.Errorf("the page should show 3,33 in place of the bad text")
	}
}

// A file in a program without a struct: Window.Get and Window.Set give sform.Attachment, nil means no file; a preview
// with from shows the file chosen by the user, so the program does not set it. SVG shows as an image.
// REQ: CTL-078
func TestProgramFileValues(t *testing.T) {
	var got []any
	var setErr error
	p := &scripted{listens: map[string][]Listen{"F": {{"Put", "click"}, {"Read", "click"}}}}
	p.on = func(w *Window, element, event string, args Args) error {
		switch element {
		case "Put":
			svg := Attachment{Name: `C:\rysunki\schemat.svg`, Load: func() ([]byte, error) { return []byte("<svg/>"), nil }}
			if err := w.Set("Doc", "value", svg); err != nil {
				return err
			}
			if err := w.Set("Show", "value", Attachment{Name: "schemat.svg", Data: []byte("<svg/>")}); err != nil {
				return err
			}
			setErr = w.Set("Picked", "value", svg)
			if err := w.Set("Doc", "value", 7); err == nil {
				t.Error("a number is not a file")
			}
		case "Read":
			got = got[:0]
			for _, name := range []string{"Doc", "Show", "Picked", "Empty"} {
				v, err := w.Get(name, "value")
				if err != nil {
					return err
				}
				got = append(got, v)
			}
		}
		return nil
	}
	c, _ := startProgram(t, p, `<form name="F"><file name="Doc"/><file name="Empty"/><viewer name="Show"/><viewer name="Picked" from="Doc"/>
<button name="Put" caption="Wstaw"/><button name="Read" caption="Czytaj"/></form>`)
	c.send("click", "Put", nil)
	c.send("click", "Read", nil)
	if e, ok := setErr.(*Error); !ok || e.Code != CodeConflict {
		t.Errorf("Set on a viewer with from: %v, want %s", setErr, CodeConflict)
	}
	if len(got) != 4 {
		t.Fatalf("got %v", got)
	}
	for i, name := range []string{"Doc", "Show", "Picked"} {
		f, ok := got[i].(Attachment)
		if !ok || f.Name != "schemat.svg" || string(f.Data) != "<svg/>" {
			t.Errorf("%s = %#v, want schemat.svg with its data", name, got[i])
		}
	}
	if got[3] != nil {
		t.Errorf("an empty file field gives %v, want nil", got[3])
	}
	if page := c.page(); !strings.Contains(page, `<img src="file?name=Show&amp;i=`) {
		t.Error("an svg should be shown as an image")
	}
}

func TestProgramStateErrors(t *testing.T) {
	var errs []error
	p := &scripted{listens: map[string][]Listen{"Order": {{"Calc", "click"}}}}
	p.on = func(w *Window, _, _ string, _ Args) error {
		_, e1 := w.Get("Nobody", "value")
		e2 := w.Set("Paid", "enabled", false)  // outside var
		e3 := w.Set("Qty", "value", "trzy")    // wrong type
		e4 := w.Set("Customer", "colour", "x") // there is no such attribute
		_, e5 := w.Get("Calc", "value")        // a button has no value
		errs = []error{e1, e2, e3, e4, e5}
		if err := w.Set("Qty", "value", nil); err != nil {
			return err
		}
		if v, err := w.Get("Qty", "value"); v != nil || err != nil {
			return fmt.Errorf("an empty number should be nil: %v %v", v, err)
		}
		if v, err := w.Get("Qty", "enabled"); v != true || err != nil {
			return fmt.Errorf("enabled should be a bool: %v %v", v, err)
		}
		return nil
	}
	c, _ := startProgram(t, p, programForm)
	if got := c.send("click", "Calc", nil); got.Error != "" {
		t.Fatal(got.Error)
	}
	codes := []string{CodeBadReference, CodeNotVariable, CodeBadValue, CodeUnknownAttribute, CodeUnknownAttribute}
	for i, err := range errs {
		var e *Error
		if !errors.As(err, &e) || e.Code != codes[i] {
			t.Errorf("error %d: %v, want the code %s", i+1, err, codes[i])
		}
	}
}

// An error from Handle is shown to the user, and the window stays; an error at opening stops the opening.
// REQ: APP-011
func TestProgramErrors(t *testing.T) {
	p := &scripted{listens: map[string][]Listen{"Order": {{"Calc", "click"}, {"Save", "click"}}}}
	p.on = func(_ *Window, element, _ string, _ Args) error {
		if element == "Calc" {
			return &UserError{Text: "Zapłaconej faktury nie można zmienić"}
		}
		return errors.New("database is locked [slogic.db]")
	}
	c, wb := startProgram(t, p, programForm)
	if got := c.send("click", "Calc", nil); got.Error != "Zapłaconej faktury nie można zmienić" || got.Go != "" {
		t.Errorf("a message for the user: %+v", got)
	}
	if got := c.send("click", "Save", nil); got.Error != "database is locked [slogic.db]" {
		t.Errorf("any other error: %+v", got)
	}
	wb.open("/") // the window stays

	p2 := &scripted{listens: map[string][]Listen{"Order": {{"Order", "create"}}}}
	p2.on = func(*Window, string, string, Args) error { return &UserError{Text: "Brak uprawnień"} }
	app := NewApp("pl")
	form, _ := Parse(strings.NewReader(programForm))
	if err := app.AddProgram(p2, form); err != nil {
		t.Fatal(err)
	}
	wb2 := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	defer wb2.srv.Close()
	if status, _, body := wb2.do("GET", "/Order/"); !strings.Contains(body, "Nie można otworzyć formularza") || !strings.Contains(body, "Brak uprawnień") {
		t.Errorf("a failed create should stop the opening with its message: %d\n%s", status, body)
	}
}

// A mismatch between the program and the file comes out when the form is added (K3).
// REQ: APP-011
func TestProgramMismatch(t *testing.T) {
	for name, c := range map[string]struct {
		form    string
		listens []Listen
		want    string
	}{
		"unknown element": {programForm, []Listen{{"Nobody", "click"}}, "the form has no element Nobody"},
		"unknown event":   {programForm, []Listen{{"Customer", "open"}}, "<edit> has no event onopen"},
		"not listened":    {`<form name="Order"><button name="Go" caption="Go" onclick="GoNow"/></form>`, nil, "the form names GoNow for onclick of Go: the program does not listen to Go click"},
		"braces":          {`<form name="Order"><edit name="A" caption="{Title}"/></form>`, nil, "the program needs the method Value (sform.ValueProgram)"},
		"grid":            {`<form name="Order"><grid name="T"><column field="A"/></grid></form>`, nil, "the program needs the methods Columns and Rows"},
	} {
		form, err := Parse(strings.NewReader(c.form))
		if err != nil {
			t.Fatal(name, err)
		}
		err = NewApp("pl").AddProgram(&scripted{listens: map[string][]Listen{"Order": c.listens}}, form)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	// A procedure with events="by-name" that the program does not listen to is not an error: the click calls nothing.
	form, _ := Parse(strings.NewReader(`<form name="Order" events="by-name"><button name="Go" caption="Go"/></form>`))
	if err := NewApp("pl").AddProgram(&scripted{}, form); err != nil {
		t.Errorf("by-name: %v", err)
	}
}

const (
	ordersForm = `<form name="Orders">
  <edit name="Customer" caption="Klient" required="true"/>
  <button name="Choose" caption="Wybierz"/>
  <button name="Browse" caption="Przeglądaj"/>
  <button name="Check" caption="Sprawdź"/>
</form>`
	pickForm = `<form name="Pick">
  <edit name="Filter" caption="Szukaj"/>
  <button name="Take" caption="Weź"/>
  <button name="No" caption="Nie" cancel="true" result="no"/>
</form>`
)

// A window in two steps: Create runs create, the program sets the fields, ShowAndWait shows it and gives back the
// result in its type; show comes only when it is shown.
// REQ: APP-012
func TestProgramCreatesAndWaits(t *testing.T) {
	type outcome struct {
		v   any
		err error
	}
	done := make(chan outcome, 1)
	p := &scripted{listens: map[string][]Listen{
		"Orders": {{"Choose", "click"}, {"Browse", "click"}, {"Check", "click"}},
		"Pick":   {{"Pick", "create"}, {"Pick", "show"}, {"Take", "click"}},
	}}
	p.on = func(w *Window, element, event string, args Args) error {
		switch element {
		case "Choose":
			pick, err := w.Create("Pick", []any{"FV", int64(2026)})
			if err != nil {
				return err
			}
			if err := pick.Set("Filter", "value", "Anna"); err != nil {
				return err
			}
			v, err := pick.ShowAndWait()
			if err == nil && v != nil {
				err = w.Set("Customer", "value", fmt.Sprint(v))
			}
			done <- outcome{v, err}
			return err
		case "Browse":
			pick, err := w.Create("Pick", nil)
			if err != nil {
				return err
			}
			return pick.Show()
		case "Check":
			done <- outcome{w.Validate(), nil}
		case "Take":
			w.CloseWithValue(int64(1042))
		}
		return nil
	}
	orders, wb := startProgram(t, p, ordersForm, pickForm)
	ordersPath := orders.path + "/"
	wait := func() outcome {
		t.Helper()
		select {
		case o := <-done:
			return o
		case <-time.After(5 * time.Second):
			t.Fatal("the procedure did not finish")
			return outcome{}
		}
	}

	got := orders.send("click", "Choose", nil)
	pickPath := resolve(ordersPath, got.Go)
	if !strings.HasPrefix(pickPath, "/Pick/") {
		t.Fatalf("ShowAndWait should show the window: %+v", got)
	}
	want := "Choose click\nPick create map[arg:[FV 2026]]"
	if strings.Join(p.calls, "\n") != want {
		t.Errorf("before the window is shown:\n%s", strings.Join(p.calls, "\n"))
	}
	pick, _, page := wb.open(pickPath)
	if !strings.Contains(page, `value="Anna"`) || !strings.Contains(page, `<body class="sf-page sf-modal">`) {
		t.Error("the modal window should show what the program set before showing it")
	}
	if p.calls[len(p.calls)-1] != "Pick show" {
		t.Errorf("show should come when the window is shown: %v", p.calls)
	}
	if got := pick.send("click", "Take", nil); resolve(pickPath, got.Go) != ordersPath {
		t.Fatalf("closing should return to the window that waits: %+v", got)
	}
	if o := wait(); o.v != int64(1042) || o.err != nil {
		t.Errorf("ShowAndWait returned %#v, %v; want the value in its own type", o.v, o.err)
	}
	orders, _, _ = wb.open(ordersPath)
	orders.send("sync", "", nil)
	if !strings.Contains(orders.page(), `value="1042"`) {
		t.Error("the procedure should go on after the window closed")
	}

	// A button with result gives text.
	got = orders.send("click", "Choose", nil)
	pick, _, _ = wb.open(resolve(ordersPath, got.Go))
	pick.send("click", "No", nil)
	if o := wait(); o.v != "no" || o.err != nil {
		t.Errorf("a button with result: %#v, %v", o.v, o.err)
	}
	orders, _, _ = wb.open(ordersPath)
	orders.send("sync", "", nil)

	// A window that disappears without the user's decision gives an error, not an empty result.
	got = orders.send("click", "Choose", nil)
	wb.app.CloseOwner("")
	var e *Error
	if o := wait(); !errors.As(o.err, &e) || e.Code != CodeWindowGone {
		t.Errorf("a window that disappeared: %#v, %v", o.v, o.err)
	}

	// Show without waiting; Validate as before saving.
	orders, ordersPath = startPage(t, wb, "/Orders/")
	if got := orders.send("click", "Browse", nil); !strings.HasPrefix(resolve(ordersPath, got.Go), "/Pick/") {
		t.Errorf("Show should lead to the window: %+v", got)
	}
	orders, _, _ = wb.open(ordersPath)
	orders.send("click", "Check", nil)
	if o := wait(); o.v != false {
		t.Errorf("Validate with an empty required field: %v", o.v)
	}
	if page := orders.page(); !strings.Contains(page, "sf-invalid") && !strings.Contains(page, `aria-invalid="true"`) {
		t.Errorf("Validate should mark the field:\n%s", page)
	}
}

// startPage opens a new instance of a form and returns the client and the address.
func startPage(t *testing.T, wb *web, path string) (*liveClient, string) {
	t.Helper()
	c, p, _ := wb.open(path)
	return c, p
}

// shop is a test program with a grid: it keeps the records itself and gives them back in pages, like a database query.
type shop struct {
	scripted
	records map[string]map[string]any
	queries []Query
	next    int
}

func (s *shop) Columns(form, grid string) map[string]Type {
	if grid != "Items" {
		return nil
	}
	return map[string]Type{"Name": TypeText, "Qty": TypeInt, "Price": TypeDecimal, "Value": TypeDecimal}
}

func (s *shop) Rows(_ *Window, grid string, q Query) ([]Row, int, error) {
	s.queries = append(s.queries, q)
	var keys []string
	for k := range s.records {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(q.Sort) > 0 && q.Sort[0].Field == "Name" {
		slices.SortFunc(keys, func(a, b string) int {
			c := strings.Compare(s.records[a]["Name"].(string), s.records[b]["Name"].(string))
			if q.Sort[0].Desc {
				c = -c
			}
			return c
		})
	}
	total := len(keys)
	if q.Limit > 0 {
		keys = keys[min(q.Offset, total):min(q.Offset+q.Limit, total)]
	}
	var out []Row
	for _, k := range keys {
		out = append(out, Row{Key: k, Values: maps.Clone(s.records[k])})
	}
	return out, total, nil
}

const shopForm = `<form name="Shop">
  <edit name="Search" caption="Szukaj"/>
  <grid name="Items" editable="true" insertable="true" deletable="true" sortable="true" pagesize="2">
    <column field="Name" caption="Nazwa" required="true"/>
    <column field="Qty" caption="Ilość"/>
    <column field="Price" caption="Cena"/>
    <column field="Value" caption="Wartość" editable="false"/>
  </grid>
</form>`

// A grid of a program without a struct: pages from the program, row events with the key and values, a new row
// with a key from the program, saving, a refused deletion, SetCell and Refresh.
// REQ: APP-013
func TestProgramGrid(t *testing.T) {
	price := func(s string) Decimal { d, _ := ParseDecimal(s); return d }
	s := &shop{records: map[string]map[string]any{
		"FV/1": {"Name": "Cegła", "Qty": int64(10), "Price": price("1.50"), "Value": price("15.00")},
		"FV/2": {"Name": "Atrament", "Qty": int64(1), "Price": price("20"), "Value": price("20")},
		"FV/3": {"Name": "Beton", "Qty": int64(2), "Price": price("300"), "Value": price("600")},
	}}
	s.listens = map[string][]Listen{"Shop": {{"Search", "change"}, {"Items", "change"}, {"Items", "newrow"}, {"Items", "post"}, {"Items", "delete"}}}
	s.on = func(w *Window, element, event string, args Args) error {
		switch element + " " + event {
		case "Search change":
			return w.Refresh("Items")
		case "Items newrow":
			s.next++
			return w.SetRow("Items", "", Row{Key: fmt.Sprintf("new/%d", s.next), Values: map[string]any{"Qty": 1}})
		case "Items change":
			v := args["values"].(map[string]any)
			return w.SetCell("Items", args["row"].(string), "Value", v["Price"].(Decimal).Mul(NewDecimal(v["Qty"].(int64), 0)))
		case "Items post":
			v := args["values"].(map[string]any)
			if v["Name"] == "Zła" {
				return &UserError{Text: "Takiego towaru nie ma"}
			}
			s.records[args["row"].(string)] = v
		case "Items delete":
			if args["row"] == "FV/3" {
				return &UserError{Text: "Pozycja jest na fakturze"}
			}
			delete(s.records, args["row"].(string))
		}
		return nil
	}
	c, _ := startProgram(t, s, shopForm)
	page := gridHTML(c.page(), "Items")
	if !strings.Contains(page, "<td>Cegła</td>") || !strings.Contains(page, "<td>Atrament</td>") || strings.Contains(page, "Beton") {
		t.Errorf("the first page of two rows from the program:\n%s", page)
	}
	if q := s.queries[len(s.queries)-1]; q.Offset != 0 || q.Limit != 2 {
		t.Errorf("query %+v", q)
	}
	c.tell("Items", "sort:Name")
	if q := s.queries[len(s.queries)-1]; len(q.Sort) != 1 || q.Sort[0].Field != "Name" {
		t.Errorf("the sort should come as data: %+v", q)
	}
	page = gridHTML(c.page(), "Items")
	if !strings.Contains(page, "Atrament") || !strings.Contains(page, "Beton") || strings.Contains(page, "Cegła") {
		t.Errorf("sorted by the program:\n%s", page)
	}

	// A cell change: the program gets the key and the values of the row, and SetCell computes a value.
	c.tell("Items", "edit:1")
	c.send("change", "Items.1.Price", map[string]any{"Items": 1, "Items.1.Price": "450"})
	if !slices.Contains(s.calls, "Items change map[row:FV/3 values:map[Name:Beton Price:450 Qty:2 Value:600]]") {
		t.Errorf("the change of a cell: %v", s.calls)
	}
	if page = gridHTML(c.page(), "Items"); !strings.Contains(page, "900") {
		t.Errorf("SetCell should show the value it computed:\n%s", page)
	}
	c.tell("Items", "post:")
	if v := s.records["FV/3"]; v["Qty"] != int64(2) || v["Value"].(Decimal).Cmp(price("900")) != 0 {
		t.Errorf("post should hand over the row: %v", v)
	}

	// The program refuses the deletion: the row stays, the user sees the reason.
	if got := c.tell("Items", "delete:1"); got.Error != "Pozycja jest na fakturze" {
		t.Errorf("a refused delete: %+v", got)
	}
	if !strings.Contains(gridHTML(c.page(), "Items"), "Beton") {
		t.Error("the refused row should stay")
	}
	c.tell("Items", "delete:0")
	if _, ok := s.records["FV/2"]; ok || strings.Contains(gridHTML(c.page(), "Items"), "Atrament") {
		t.Error("an accepted delete should remove the row")
	}

	// A new row gets the key and values from the program; an error at saving leaves it in editing.
	c.tell("Items", "insert:")
	row := strconv.Itoa(len(regexp.MustCompile(`data-sf-row="\d+"`).FindAllString(gridHTML(c.page(), "Items"), -1)) - 1)
	c.send("change", "Items."+row+".Name", map[string]any{"Items": row, "Items." + row + ".Name": "Zła"})
	if got := c.tell("Items", "post:"); got.Error != "Takiego towaru nie ma" || !strings.Contains(gridHTML(c.page(), "Items"), "sf-editing") {
		t.Errorf("a refused post should keep the row in editing: %+v", got)
	}
	c.send("change", "Items."+row+".Name", map[string]any{"Items": row, "Items." + row + ".Name": "Deska"})
	c.tell("Items", "post:")
	if v := s.records["new/1"]; v == nil || v["Name"] != "Deska" || v["Qty"] != int64(1) {
		t.Errorf("the new row should be posted under the program's key: %v", s.records)
	}

	// Refresh fetches the page anew.
	n := len(s.queries)
	c.send("change", "Search", map[string]any{"Search": "x"})
	if len(s.queries) == n {
		t.Error("Refresh should fetch the page again")
	}
}

// crm is a test program with a record picker, braces and a list.
type crm struct {
	shop
	finds []string
}

func (s *crm) Value(_ *Window, name string) (any, error) { return "Zamówienie nr 7", nil }
func (s *crm) Items(_ *Window, source string) ([]Item, error) {
	return []Item{{Value: "szt", Caption: "sztuka"}, {Value: "kg", Caption: "kilogram"}}, nil
}
func (s *crm) Fields(form, finder string) map[string]Type {
	return map[string]Type{"Name": TypeText, "City": TypeText, "Code": TypeText, "Price": TypeDecimal}
}
func (s *crm) Find(_ *Window, finder, text string) ([]Row, error) {
	s.finds = append(s.finds, finder+":"+text)
	all := []Row{
		{Key: "K1", Values: map[string]any{"Name": "Anna Wilk", "City": "Kraków", "Code": "A1", "Price": NewDecimal(150, 2)}},
		{Key: "K2", Values: map[string]any{"Name": "Bogdan Lis", "City": "Gdańsk", "Code": "B2", "Price": NewDecimal(20, 0)}},
	}
	var out []Row
	for _, r := range all {
		if strings.Contains(strings.ToLower(r.Values["Name"].(string)), strings.ToLower(text)) {
			out = append(out, r)
		}
	}
	return out, nil
}

const crmForm = `<form name="Crm">
  <edit name="Note" caption="{Title}"/>
  <choice name="Unit" caption="Jednostka" source="Units"/>
  <lookup name="Customer" caption="Klient" source="FindCustomers" display="Name">
    <column field="Name" caption="Nazwa"/>
    <column field="City" caption="Miasto"/>
  </lookup>
  <grid name="Lines" editable="true" editing="always">
    <column field="Product" caption="Towar" type="lookup">
      <column field="Name" caption="Nazwa"/>
      <column field="Code" caption="Kod"/>
    </column>
  </grid>
</form>`

// Record picker in a program without a struct: the finder by source, by the column name without source, the field
// value as a Row; braces and lists from the program.
// REQ: APP-014
func TestProgramLookupsValuesItems(t *testing.T) {
	s := &crm{}
	s.records = map[string]map[string]any{"L1": {"Product": Row{Key: "K2", Values: map[string]any{"Name": "Bogdan Lis", "Code": "B2"}}}}
	s.listens = map[string][]Listen{"Crm": {{"Customer", "change"}, {"Lines", "change"}}}
	var picked, cell any
	s.on = func(w *Window, element, event string, args Args) error {
		switch element {
		case "Customer":
			picked, _ = w.Get("Customer", "value")
		case "Lines":
			cell = args["values"].(map[string]any)["Product"]
		}
		return nil
	}
	c, _ := startProgram(t, s, crmForm)
	page := c.page()
	for _, want := range []string{"Zamówienie nr 7", ">kilogram</option>", `value="Bogdan Lis"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	c.tell("Customer", "find:ann")
	if page = c.page(); !strings.Contains(page, "<td>Kraków</td>") || strings.Contains(page, "Gdańsk") {
		t.Errorf("the list should show what the finder found:\n%s", page)
	}
	c.tell("Customer", "pick:0")
	if r, ok := picked.(Row); !ok || r.Key != "K1" || r.Values["City"] != "Kraków" {
		t.Errorf("the chosen record should come as a Row: %#v", picked)
	}
	c.tell("Lines", "look-find:0.Product:bog")
	c.tell("Lines", "look-pick:0.Product:0")
	if r, ok := cell.(Row); !ok || r.Key != "K2" || r.Values["Code"] != "B2" {
		t.Errorf("the record in a cell should come as a Row: %#v", cell)
	}
	if !slices.Equal(s.finds, []string{"FindCustomers:ann", "Lines.Product:bog"}) {
		t.Errorf("finders: %v", s.finds)
	}
}

// A UserError with an element stands at the field or the cell; the destroy event comes when the window disappears.
// REQ: APP-015
func TestProgramFieldMessagesAndDestroy(t *testing.T) {
	destroyed := make(chan string, 8)
	p := &scripted{listens: map[string][]Listen{"Order": {{"Calc", "click"}}}}
	p.on = func(w *Window, element, event string, _ Args) error {
		switch event {
		case "destroy":
			destroyed <- element
		case "click":
			return &UserError{Text: "Za duża ilość", Element: "Qty"}
		}
		return nil
	}
	c, wb := startProgram(t, p, programForm)
	got := c.send("click", "Calc", nil)
	if got.Error != "" || got.Focus != "Qty" {
		t.Errorf("a message about a field should not be a window message and should move the cursor: %+v", got)
	}
	if !strings.Contains(c.page(), "Za duża ilość") {
		t.Error("the message should show next to the field")
	}
	c.send("change", "Qty", map[string]any{"Qty": "2"})
	if strings.Contains(c.page(), "Za duża ilość") {
		t.Error("the message should go when the user changes the field")
	}
	wb.app.CloseOwner("")
	select {
	case got := <-destroyed:
		if got != "Order" {
			t.Errorf("destroy for %s", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no destroy event")
	}

	// A grid cell: a record with an error at the cell stays in editing, without a window message.
	s := &shop{records: map[string]map[string]any{"FV/1": {"Name": "Cegła", "Qty": int64(1), "Price": NewDecimal(1, 0), "Value": NewDecimal(1, 0)}}}
	s.listens = map[string][]Listen{"Shop": {{"Items", "post"}}}
	s.on = func(*Window, string, string, Args) error {
		return &UserError{Text: "Cena poniżej kosztu", Element: "Items.Price"}
	}
	g, _ := startProgram(t, s, shopForm)
	g.tell("Items", "edit:0")
	g.send("change", "Items.0.Price", map[string]any{"Items": 0, "Items.0.Price": "0,5"})
	if got := g.tell("Items", "post:"); got.Error != "" {
		t.Errorf("a message about a cell is not a window message: %+v", got)
	}
	if page := gridHTML(g.page(), "Items"); !strings.Contains(page, "Cena poniżej kosztu") || !strings.Contains(page, "sf-editing") {
		t.Errorf("the row should stay in editing with the message at the cell:\n%s", page)
	}
}

// The text and meaning of a status bar cell changed by Window.Set are visible in the window, and Get gives back what
// the bar shows (SLOGIC report, 2026-12-23: a non-modal message in slogic through the status bar).
// REQ: CTL-047
func TestProgramSetsStatusCell(t *testing.T) {
	const form = `<form name="Cards">
  <buttons><button name="Save" caption="Zapisz" onclick="SaveClick"/></buttons>
  <status><cell name="Info" var="text tone"/></status>
</form>`
	var got []any
	p := &scripted{listens: map[string][]Listen{"Cards": {{"Save", "click"}}}}
	p.on = func(w *Window, element, event string, args Args) error {
		if err := w.Set("Info", "text", "Zapisano"); err != nil {
			return err
		}
		if err := w.Set("Info", "tone", "success"); err != nil {
			return err
		}
		text, _ := w.Get("Info", "text")
		tone, _ := w.Get("Info", "tone")
		got = append(got, text, tone)
		return nil
	}
	c, _ := startProgram(t, p, form)
	c.send("click", "Save", nil)
	page := c.page()
	if !strings.Contains(page, `class="sf-status-cell sf-tone-success" data-sf-node="Info">Zapisano</span>`) {
		t.Errorf("the status cell should show the text and tone set by the program:\n%s", page)
	}
	if len(got) != 2 || got[0] != "Zapisano" || got[1] != "success" {
		t.Errorf("Get should give what the bar shows: %v", got)
	}
}
