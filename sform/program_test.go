package sform

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// scripted to program bez struktury Go na potrzeby testów: słucha podanych zdarzeń i zapisuje wywołania.
type scripted struct {
	listens map[string][]Listen
	calls   []string
	on      func(w *Window, element, event string, args Args) error
}

func (s *scripted) Listens(form string) []Listen { return s.listens[form] }

func (s *scripted) Handle(w *Window, element, event string, args Args) error {
	call := element + " " + event
	if len(args) > 0 {
		call += fmt.Sprint(" ", map[string]any(args))
	}
	s.calls = append(s.calls, call)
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

// startProgram dodaje formularze do aplikacji z programem p i otwiera pierwszy.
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

// Program bez struktury Go słucha zdarzeń, czyta i zmienia stan okna po nazwie, a przypisanie nie woła change.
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

// Get i Set zgłaszają błędy ze stałym kodem; zapis właściwości podlega var, a wartość ma swój typ.
// REQ: APP-011
func TestProgramStateErrors(t *testing.T) {
	var errs []error
	p := &scripted{listens: map[string][]Listen{"Order": {{"Calc", "click"}}}}
	p.on = func(w *Window, _, _ string, _ Args) error {
		_, e1 := w.Get("Nobody", "value")
		e2 := w.Set("Paid", "enabled", false)  // poza var
		e3 := w.Set("Qty", "value", "trzy")    // zły typ
		e4 := w.Set("Customer", "colour", "x") // nie ma takiego atrybutu
		_, e5 := w.Get("Calc", "value")        // przycisk nie ma wartości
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

// Błąd z Handle pokazuje się użytkownikowi, a okno zostaje; błąd przy otwarciu zatrzymuje otwarcie.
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
	wb.open("/") // okno zostaje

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

// Niezgodność programu z plikiem wychodzi przy dodaniu formularza (K3).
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
		"braces":          {`<form name="Order"><edit name="A" caption="{Title}"/></form>`, nil, "{Title}: values in braces are not supported"},
		"grid":            {`<form name="Order"><grid name="T"><column field="A"/></grid></form>`, nil, "<grid> T is not supported"},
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
	// Procedura z events="by-name", której program nie słucha, nie jest błędem: kliknięcie nic nie woła.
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

// Okno w dwóch krokach: Create wykonuje create, program ustawia pola, ShowAndWait pokazuje je i oddaje wynik w jego
// typie; show przychodzi dopiero przy pokazaniu.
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

	// Przycisk z result daje tekst.
	got = orders.send("click", "Choose", nil)
	pick, _, _ = wb.open(resolve(ordersPath, got.Go))
	pick.send("click", "No", nil)
	if o := wait(); o.v != "no" || o.err != nil {
		t.Errorf("a button with result: %#v, %v", o.v, o.err)
	}
	orders, _, _ = wb.open(ordersPath)
	orders.send("sync", "", nil)

	// Okno, które znika bez decyzji użytkownika, daje błąd, a nie pusty wynik.
	got = orders.send("click", "Choose", nil)
	wb.app.CloseOwner("")
	var e *Error
	if o := wait(); !errors.As(o.err, &e) || e.Code != CodeWindowGone {
		t.Errorf("a window that disappeared: %#v, %v", o.v, o.err)
	}

	// Show bez czekania; Validate jak przed zapisem.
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

// startPage otwiera nowy egzemplarz formularza i zwraca klienta i adres.
func startPage(t *testing.T, wb *web, path string) (*liveClient, string) {
	t.Helper()
	c, p, _ := wb.open(path)
	return c, p
}
