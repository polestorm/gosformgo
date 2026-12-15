package sform

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

const liveForm = `<form name="LiveForm" caption="Test" onshow="FormShow">
  <fields>
    <edit name="Name" label="Nazwa" onchange="NameChange"/>
    <choice name="Kind" label="Rodzaj" as="radio" value="company">
      <item value="company" label="Firma"/>
      <item value="person" label="Osoba"/>
    </choice>
    <edit name="NIP" label="NIP" visible="{IsCompany}"/>
    <edit name="Locked" label="Zablokowane" readonly="true" value="stałe"/>
    <check name="Extra" label="Więcej"/>
  </fields>
  <group name="More" caption="Więcej" visible="{Extra}">
    <edit name="Detail" label="Szczegół"/>
  </group>
  <note name="Status" visible="false"/>
  <buttons>
    <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
    <button name="Boom" caption="Awaria" onclick="BoomClick"/>
  </buttons>
</form>`

type liveTarget struct {
	Name   Edit
	Kind   Choice
	NIP    Edit
	Locked Edit
	Extra  Check
	More   Panel
	Detail Edit
	Status Note
	Save   Button
	Boom   Button

	shows, changes, saves int
}

func (f *liveTarget) FormShow()       { f.shows++ }
func (f *liveTarget) IsCompany() bool { return f.Kind.Value == "company" }
func (f *liveTarget) NameChange()     { f.changes++; f.Name.Value = strings.ToUpper(f.Name.Value) }
func (f *liveTarget) BoomClick()      { panic("boom") }
func (f *liveTarget) SaveClick() {
	f.saves++
	if f.Name.Value == "" {
		f.Name.Error = "Podaj nazwę"
		return
	}
	f.Name.Error = ""
	f.Status.Text, f.Status.Visible = "Zapisano", true
}

type liveClient struct {
	t       *testing.T
	srv     *httptest.Server
	target  *liveTarget
	token   string
	version int64
}

func newLive(t *testing.T) *liveClient {
	t.Helper()
	form, err := Parse(strings.NewReader(liveForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &liveTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv, target: target}
	page := c.get("/")
	m := regexp.MustCompile(`data-token="([0-9a-f]+)" data-version="(\d+)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("page has no token and version:\n%s", page)
	}
	c.token = m[1]
	return c
}

func (c *liveClient) get(path string) string {
	c.t.Helper()
	resp, err := http.Get(c.srv.URL + path)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		c.t.Fatalf("GET %s: %s", path, resp.Status)
	}
	return string(body)
}

// send wysyła zdarzenie tak jak skrypt strony i zwraca odpowiedź; pilnuje numeru stanu.
func (c *liveClient) send(kind, name string, values map[string]any) eventResponse {
	c.t.Helper()
	body, _ := json.Marshal(map[string]any{"version": c.version, "values": values, "event": map[string]string{"kind": kind, "name": name}})
	req, _ := http.NewRequest("POST", c.srv.URL+"/event", bytes.NewReader(body))
	req.Header.Set("X-Sform-Token", c.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		c.t.Fatalf("POST /event: %s", resp.Status)
	}
	var out eventResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		c.t.Fatal(err)
	}
	c.version = out.Version
	return out
}

func patch(resp eventResponse, key string) (string, bool) {
	for _, p := range resp.Nodes {
		if p.Key == key {
			return p.HTML, true
		}
	}
	return "", false
}

// REQ: RUN-001
func TestBindReportsEveryMismatch(t *testing.T) {
	form, err := Parse(strings.NewReader(liveForm))
	if err != nil {
		t.Fatal(err)
	}
	type incomplete struct {
		Name Edit
		Kind Edit // zły typ
	}
	_, err = Bind(form, &incomplete{})
	var be *BindError
	if !errors.As(err, &be) {
		t.Fatalf("expected *BindError, got %v", err)
	}
	all := strings.Join(be.Problems, "\n")
	for _, want := range []string{"Kind sform.Choice", "NIP sform.Edit", "More sform.Panel", "func FormShow()", "func IsCompany() bool", "func SaveClick()"} {
		if !strings.Contains(all, want) {
			t.Errorf("problems do not mention %q:\n%s", want, all)
		}
	}
}

// REQ: RUN-002
func TestPageShowsInitialState(t *testing.T) {
	c := newLive(t)
	page := c.get("/")
	if c.target.shows != 1 {
		t.Errorf("onshow ran %d times, want once", c.target.shows)
	}
	for _, want := range []string{`<script src="sform.js" defer>`, `value="stałe"`, `<fieldset data-sf-vis="More" hidden`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if !strings.Contains(c.get("/sform.js"), "data-sf-value") || !strings.Contains(c.get("/sform.css"), ".sf-form") {
		t.Error("script or stylesheet is not served")
	}
}

// REQ: RUN-003
func TestChangeRunsProcedureAndPatches(t *testing.T) {
	c := newLive(t)
	resp := c.send("change", "Name", map[string]any{"Name": "acme"})
	if c.target.changes != 1 || c.target.Name.Value != "ACME" {
		t.Fatalf("procedure did not run: changes=%d value=%q", c.target.changes, c.target.Name.Value)
	}
	if h, ok := patch(resp, "Name"); !ok || !strings.Contains(h, `value="ACME"`) {
		t.Errorf("expected a patch for Name with the corrected value, got %+v", resp.Nodes)
	}
	// Ta sama wartość jeszcze raz (np. opuszczenie pola po Enterze): bez procedury i bez zmian.
	resp = c.send("change", "Name", map[string]any{"Name": "ACME"})
	if c.target.changes != 1 || len(resp.Nodes) != 0 {
		t.Errorf("unchanged value ran the procedure or produced patches: %+v", resp.Nodes)
	}
}

// REQ: RUN-003
func TestEchoIsNotPatched(t *testing.T) {
	c := newLive(t)
	resp := c.send("change", "Detail", map[string]any{"Detail": "abc"})
	if len(resp.Nodes) != 0 || len(resp.Hidden) != 0 {
		t.Errorf("a value the page sent itself came back as a patch: %+v", resp)
	}
	if c.target.Detail.Value != "" {
		t.Error("a control inside a hidden group accepted a value")
	}
}

// REQ: RUN-004
func TestSuppliedValueAndFollowedCheck(t *testing.T) {
	c := newLive(t)
	resp := c.send("change", "Kind", map[string]any{"Kind": "person"})
	if h, ok := patch(resp, "NIP"); !ok || !strings.Contains(h, " hidden") {
		t.Errorf("NIP should be hidden when IsCompany turns false, got %+v", resp.Nodes)
	}
	resp = c.send("change", "Extra", map[string]any{"Kind": "person", "Extra": true})
	if len(resp.Hidden) != 1 || resp.Hidden[0] != (hiddenPatch{"More", false}) {
		t.Errorf("group More should follow the check Extra, got %+v", resp.Hidden)
	}
	c.send("change", "Detail", map[string]any{"Kind": "person", "Extra": true, "Detail": "abc"})
	if c.target.Detail.Value != "abc" {
		t.Error("a control inside a shown group did not accept a value")
	}
}

// REQ: RUN-005
func TestProgramRejectsForbiddenChanges(t *testing.T) {
	c := newLive(t)
	c.send("change", "Kind", map[string]any{"Kind": "person"})
	c.send("change", "", map[string]any{"Kind": "martian", "Locked": "zmienione", "NIP": "123"})
	if c.target.Kind.Value != "person" {
		t.Error("a value outside the items was accepted")
	}
	if c.target.Locked.Value != "stałe" {
		t.Error("a read-only control was changed")
	}
	if c.target.NIP.Value != "" {
		t.Error("a hidden control was changed")
	}
}

// REQ: RUN-006
func TestClickRunsProcedureWithCurrentValues(t *testing.T) {
	c := newLive(t)
	resp := c.send("click", "Save", map[string]any{})
	if h, ok := patch(resp, "Name"); !ok || !strings.Contains(h, "Podaj nazwę") || !strings.Contains(h, `aria-invalid="true"`) {
		t.Errorf("expected an error next to Name, got %+v", resp.Nodes)
	}
	// Wartość wpisana, ale jeszcze niezatwierdzona, idzie razem z kliknięciem: najpierw procedura zmiany.
	resp = c.send("click", "Save", map[string]any{"Name": "acme"})
	if c.target.changes != 1 || c.target.saves != 2 {
		t.Errorf("changes=%d saves=%d, want 1 and 2", c.target.changes, c.target.saves)
	}
	if h, ok := patch(resp, "Status"); !ok || !strings.Contains(h, "Zapisano") || strings.Contains(h, " hidden") {
		t.Errorf("expected the status note to appear, got %+v", resp.Nodes)
	}
	if h, _ := patch(resp, "Name"); strings.Contains(h, "Podaj nazwę") {
		t.Error("the error next to Name was not cleared")
	}
}

// REQ: RUN-007
func TestStaleVersionGetsWholeForm(t *testing.T) {
	c := newLive(t)
	c.send("change", "Name", map[string]any{"Name": "a"})
	c.version = 0 // druga, nieodświeżona karta
	resp := c.send("click", "Save", map[string]any{"Name": ""})
	if resp.Form == "" || c.target.saves != 0 {
		t.Errorf("a stale event was applied or the whole form was not sent (saves=%d)", c.target.saves)
	}
	if !strings.Contains(resp.Form, `value="A"`) {
		t.Error("the whole form does not carry the current state")
	}
}

// REQ: RUN-007
func TestFailingProcedureIsReported(t *testing.T) {
	c := newLive(t)
	resp := c.send("click", "Boom", map[string]any{})
	if resp.Error != "boom" || resp.Form == "" {
		t.Errorf("expected the error and the whole form, got error=%q", resp.Error)
	}
	if again := c.send("change", "Name", map[string]any{"Name": "x"}); again.Error != "" || c.target.Name.Value != "X" {
		t.Error("the form does not work after a failing procedure")
	}
}

// REQ: SAFE-002
func TestEventNeedsToken(t *testing.T) {
	c := newLive(t)
	resp, err := http.Post(c.srv.URL+"/event", "application/json", strings.NewReader(`{"version":0}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("event without a token: %s", resp.Status)
	}
}

// REQ: SAFE-002
func TestOnlyLocalHost(t *testing.T) {
	c := newLive(t)
	req, _ := http.NewRequest("GET", c.srv.URL+"/", nil)
	req.Host = "evil.example"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("foreign host: %s", resp.Status)
	}
}

// REQ: RUN-008
func TestSkeletonBinds(t *testing.T) {
	form, err := Parse(strings.NewReader(liveForm))
	if err != nil {
		t.Fatal(err)
	}
	src, err := form.Contract.Skeleton("main")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"type LiveForm struct", "More   sform.Panel", "func (f *LiveForm) IsCompany() bool", "func (f *LiveForm) SaveClick() {}"} {
		if !strings.Contains(src, want) {
			t.Errorf("skeleton lacks %q:\n%s", want, src)
		}
	}
}

const tableForm = `<form name="TableForm">
  <table name="Lines" onchange="LineChange">
    <column label="Nazwa"><edit name="Name"/></column>
    <column label="Ilość"><number name="Quantity"/></column>
    <column label="J.m."><choice name="Unit" source="Units"/></column>
    <column label="Razem"><number name="Total" readonly="true"/></column>
    <column label="Gotowe"><check name="Done"/></column>
  </table>
  <button name="Add" caption="Dodaj" onclick="AddClick"/>
  <button name="Remove" caption="Usuń" enabled="{HasLine}" onclick="RemoveClick"/>
</form>`

type tableRow struct {
	Name     string
	Quantity Decimal
	Unit     string
	Total    Decimal
	Done     bool
}

type tableTarget struct {
	Lines  Table[tableRow]
	Add    Button
	Remove Button

	changedRows []int
}

func (f *tableTarget) Units() []Item { return []Item{{"szt", "szt."}, {"kg", "kg"}} }
func (f *tableTarget) HasLine() bool { return f.Lines.Current() != nil }
func (f *tableTarget) AddClick()     { f.Lines.Rows = append(f.Lines.Rows, tableRow{Unit: "szt"}) }
func (f *tableTarget) RemoveClick()  { f.Lines.Remove(f.Lines.Selected) }
func (f *tableTarget) LineChange(row int) {
	f.changedRows = append(f.changedRows, row)
	f.Lines.Rows[row].Total = f.Lines.Rows[row].Quantity.Mul(NewDecimal(2, 0))
}

func newTable(t *testing.T) (*liveClient, *tableTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(tableForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &tableTarget{}
	target.Lines.Rows = []tableRow{{Name: "a", Unit: "szt"}, {Name: "b", Unit: "kg"}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = regexp.MustCompile(`data-token="([0-9a-f]+)"`).FindStringSubmatch(page)[1]
	if !strings.Contains(page, `id="sf-TableForm-Lines-1-Name" name="Lines.1.Name" data-sf-value="Lines.1.Name"`) {
		t.Fatalf("page lacks the cell of the second row:\n%s", page)
	}
	if target.Lines.Selected != -1 {
		t.Fatalf("no row should be selected at the start, got %d", target.Lines.Selected)
	}
	return c, target
}

// REQ: RUN-001
func TestTableBindReportsRowFields(t *testing.T) {
	form, err := Parse(strings.NewReader(tableForm))
	if err != nil {
		t.Fatal(err)
	}
	type badRow struct{ Name string }
	type bad struct {
		Lines  Table[badRow]
		Add    Button
		Remove Button
	}
	_, err = Bind(form, &bad{})
	var be *BindError
	if !errors.As(err, &be) {
		t.Fatalf("expected *BindError, got %v", err)
	}
	all := strings.Join(be.Problems, "\n")
	for _, want := range []string{"Lines sform.Table[R]", "Quantity sform.Decimal", "Done bool", "func LineChange(row int)", "func Units() []sform.Item"} {
		if !strings.Contains(all, want) {
			t.Errorf("problems do not mention %q:\n%s", want, all)
		}
	}
}

// REQ: RUN-009
func TestTableCellChangeCallsProcedureWithRow(t *testing.T) {
	c, target := newTable(t)
	resp := c.send("change", "Lines.1.Quantity", map[string]any{"Lines": 1, "Lines.1.Quantity": "3"})
	if len(target.changedRows) != 1 || target.changedRows[0] != 1 {
		t.Fatalf("procedure rows = %v, want [1]", target.changedRows)
	}
	if target.Lines.Selected != 1 {
		t.Errorf("selected row = %d, want 1", target.Lines.Selected)
	}
	h, ok := patch(resp, "Lines")
	if !ok || !strings.Contains(h, `value="6"`) || !strings.Contains(h, `<tr data-sf-row="1" class="sf-selected">`) {
		t.Errorf("expected the table with the computed total and the selected row, got %+v", resp.Nodes)
	}
	if hh, ok := patch(resp, "Remove"); !ok || strings.Contains(hh, " disabled") {
		t.Errorf("Remove should become enabled once a row is selected, got %+v", resp.Nodes)
	}
}

// REQ: RUN-009
func TestTableSelectionAloneIsAnEcho(t *testing.T) {
	c, target := newTable(t)
	resp := c.send("select", "Lines", map[string]any{"Lines": 0})
	if target.Lines.Selected != 0 {
		t.Fatalf("selected row = %d, want 0", target.Lines.Selected)
	}
	if _, ok := patch(resp, "Lines"); ok {
		t.Error("the table came back although only the page's own selection changed")
	}
	if _, ok := patch(resp, "Remove"); !ok {
		t.Error("Remove should be patched: its availability follows the selection")
	}
}

// REQ: RUN-005
func TestTableRejectsForbiddenCells(t *testing.T) {
	c, target := newTable(t)
	c.send("change", "", map[string]any{"Lines": 7, "Lines.0.Total": "999", "Lines.0.Unit": "tona", "Lines.5.Name": "x", "Lines.0.Done": true})
	row := target.Lines.Rows[0]
	// Total ustawia procedura LineChange (wywołana przez dozwoloną zmianę Done), nie wartość ze strony.
	if row.Total.Cmp(NewDecimal(999, 0)) == 0 || row.Unit != "szt" || target.Lines.Selected != -1 || len(target.Lines.Rows) != 2 {
		t.Errorf("forbidden changes were accepted: %+v selected=%d", row, target.Lines.Selected)
	}
	if !row.Done {
		t.Error("the allowed change in the same request was not accepted")
	}
}

// REQ: RUN-009
func TestTableAddAndRemoveRows(t *testing.T) {
	c, target := newTable(t)
	resp := c.send("click", "Add", map[string]any{"Lines": -1})
	if h, ok := patch(resp, "Lines"); !ok || !strings.Contains(h, `data-sf-row="2"`) || len(target.Lines.Rows) != 3 {
		t.Fatalf("a row was not added: %d rows", len(target.Lines.Rows))
	}
	if again := c.send("click", "Remove", map[string]any{"Lines": -1}); len(target.Lines.Rows) != 3 || len(again.Nodes) != 0 {
		t.Error("Remove ran although it is disabled without a selected row")
	}
	// Jak w przeglądarce: wejście w wiersz wysyła zdarzenie wskazania, dopiero potem da się kliknąć „Usuń”.
	c.send("select", "Lines", map[string]any{"Lines": 2})
	c.send("click", "Remove", map[string]any{"Lines": 2})
	if len(target.Lines.Rows) != 2 || target.Lines.Selected != 1 {
		t.Errorf("after removing the last row: %d rows, selected %d", len(target.Lines.Rows), target.Lines.Selected)
	}
}

// REQ: RUN-009
func TestTableCellError(t *testing.T) {
	c, target := newTable(t)
	target.Lines.SetError(1, "Name", "Podaj nazwę")
	page := c.get("/")
	if !strings.Contains(page, `id="sf-TableForm-Lines-1-Name-err" role="alert">Podaj nazwę`) {
		t.Error("the cell error is not shown")
	}
}

const typedForm = `<form name="TypedForm">
  <number name="Price" label="Cena" decimals="2" onchange="PriceChange"/>
  <number name="Rate" label="Kurs" value="4.25"/>
  <date name="Day" label="Dzień" value="2026-01-31"/>
  <date name="Month" label="Miesiąc" precision="month"/>
  <table name="Lines" onchange="LineChange">
    <column label="Cena"><number name="Net" decimals="2"/></column>
    <column label="Dzień"><date name="Due"/></column>
  </table>
</form>`

type typedRow struct {
	Net Decimal
	Due time.Time
}

type typedTarget struct {
	Price, Rate Number
	Day, Month  Date
	Lines       Table[typedRow]

	prices, lines int
}

func (f *typedTarget) PriceChange()   { f.prices++ }
func (f *typedTarget) LineChange(int) { f.lines++ }

func newTyped(t *testing.T) (*liveClient, *typedTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(typedForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &typedTarget{}
	target.Lines.Rows = []typedRow{{}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = regexp.MustCompile(`data-token="([0-9a-f]+)"`).FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// REQ: CTL-001
func TestNumberAndDateStartFromTheFile(t *testing.T) {
	c, target := newTyped(t)
	if !target.Price.Empty || !target.Price.Value.IsZero() {
		t.Errorf("Price should start empty: %+v", target.Price)
	}
	if target.Rate.Empty || target.Rate.Value.String() != "4.25" {
		t.Errorf("Rate = %s, empty=%v", target.Rate.Value, target.Rate.Empty)
	}
	if got := target.Day.Value.Format("2006-01-02"); got != "2026-01-31" || !target.Month.Value.IsZero() {
		t.Errorf("Day = %s, Month zero = %v", got, target.Month.Value.IsZero())
	}
	page := c.get("/")
	for _, want := range []string{`name="Price" data-sf-value="Price"`, `name="Rate" data-sf-value="Rate"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("page lacks %s", want)
		}
	}
	// Język okna to polski: przecinek dziesiętny; pole puste nie pokazuje zera.
	if !strings.Contains(page, `value="4,25"`) || !strings.Contains(page, `value="2026-01-31"`) || strings.Contains(page, `id="sf-TypedForm-Price" name="Price" data-sf-value="Price" class="sf-input sf-number" value=`) {
		t.Errorf("initial values are shown wrongly:\n%s", page)
	}
}

// REQ: CTL-001
func TestNumberIsReadRoundedAndShownBack(t *testing.T) {
	c, target := newTyped(t)
	resp := c.send("change", "Price", map[string]any{"Price": "1 500,5"})
	if target.prices != 1 || target.Price.Value.String() != "1500.50" || target.Price.Empty {
		t.Fatalf("Price = %s (empty %v), procedure ran %d times", target.Price.Value, target.Price.Empty, target.prices)
	}
	// Strona pokazuje zapis użytkownika, więc dostaje zapis programu, choć zmieniła tylko to pole.
	if h, ok := patch(resp, "Price"); !ok || !strings.Contains(h, `value="1500,50"`) {
		t.Errorf("the normalised value was not sent back: %+v", resp.Nodes)
	}
	// Ta sama wartość w innym zapisie nie jest zmianą.
	c.send("change", "Price", map[string]any{"Price": "1500.500"})
	if target.prices != 1 {
		t.Errorf("an equal value counted as a change")
	}
	// Program ustawia wartość; pole puste wraca przez Clear.
	c.send("change", "Price", map[string]any{"Price": ""})
	if target.prices != 2 || !target.Price.Empty {
		t.Errorf("clearing the field: procedure ran %d times, empty %v", target.prices, target.Price.Empty)
	}
}

// REQ: CTL-001
func TestUnreadableNumberKeepsTheTextAndTheValue(t *testing.T) {
	c, target := newTyped(t)
	c.send("change", "Price", map[string]any{"Price": "12"})
	resp := c.send("change", "Price", map[string]any{"Price": "tuzin"})
	if target.prices != 1 || target.Price.Value.String() != "12.00" || target.Price.Error != "Wpisz liczbę" {
		t.Fatalf("value %s, error %q, procedure ran %d times", target.Price.Value, target.Price.Error, target.prices)
	}
	if h, ok := patch(resp, "Price"); !ok || !strings.Contains(h, `value="tuzin"`) || !strings.Contains(h, "Wpisz liczbę") {
		t.Errorf("the field should keep the text and show the message: %+v", resp.Nodes)
	}
	resp = c.send("change", "Price", map[string]any{"Price": "13"})
	if target.Price.Error != "" || target.Price.Value.String() != "13.00" || target.prices != 2 {
		t.Errorf("after a readable value: error %q, value %s", target.Price.Error, target.Price.Value)
	}
	// Komunikat programu nie znika sam.
	target.Price.Error = "Za drogo"
	c.send("change", "Price", map[string]any{"Price": "14"})
	if target.Price.Error != "Za drogo" {
		t.Errorf("the program's own message was removed")
	}
}

// REQ: CTL-001
func TestDateIsTimeOnTheProgramSide(t *testing.T) {
	c, target := newTyped(t)
	c.send("change", "Day", map[string]any{"Day": "2026-02-28", "Month": "2026-03"})
	if got := target.Day.Value; got.Year() != 2026 || got.Month() != time.February || got.Day() != 28 {
		t.Errorf("Day = %v", got)
	}
	if got := target.Month.Value.Format("2006-01-02"); got != "2026-03-01" {
		t.Errorf("Month = %s", got)
	}
	c.send("change", "Day", map[string]any{"Day": "wczoraj"})
	if target.Day.Value.Day() != 28 {
		t.Error("an unreadable date changed the value")
	}
	c.send("change", "Day", map[string]any{"Day": ""})
	if !target.Day.Value.IsZero() {
		t.Error("an empty field should give the zero time")
	}
}

// REQ: CTL-001
func TestTypedCells(t *testing.T) {
	c, target := newTyped(t)
	resp := c.send("change", "Lines.0.Net", map[string]any{"Lines": 0, "Lines.0.Net": "20000", "Lines.0.Due": "2026-05-01"})
	row := target.Lines.Rows[0]
	if row.Net.String() != "20000.00" || row.Due.Format("2006-01-02") != "2026-05-01" || target.lines != 1 {
		t.Fatalf("row = %+v, procedure ran %d times", row, target.lines)
	}
	if h, ok := patch(resp, "Lines"); !ok || !strings.Contains(h, `value="20000,00"`) {
		t.Errorf("the table should come back with the normalised number: %+v", resp.Nodes)
	}
	resp = c.send("change", "Lines.0.Net", map[string]any{"Lines": 0, "Lines.0.Net": "dużo"})
	if h, ok := patch(resp, "Lines"); !ok || !strings.Contains(h, "Wpisz liczbę") || !strings.Contains(h, `value="20000,00"`) || target.lines != 1 {
		t.Errorf("an unreadable cell should keep the value and show the message: %+v", resp.Nodes)
	}
	c.send("change", "Lines.0.Net", map[string]any{"Lines": 0, "Lines.0.Net": "5"})
	if target.Lines.cellError(0, "Net") != "" || target.Lines.Rows[0].Net.String() != "5.00" {
		t.Errorf("after a readable value the message should go: %q", target.Lines.cellError(0, "Net"))
	}
}

const certForm = `<form name="CertForm">
  <note name="Guide" as="document">
    Krok 1: wybierz certyfikat.
      Wcięcie zostaje.

    Krok 2: podaj hasło.
  </note>
  <fields>
    <file name="Cert" label="Certyfikat" accept="crt,pem" onchange="CertChange"/>
    <file name="Any" label="Dowolny"/>
    <file name="Off" label="Wyłączony" enabled="false"/>
    <edit name="Password" label="Hasło" secret="true"/>
  </fields>
</form>`

type certTarget struct {
	Guide    Note
	Cert     File
	Any, Off File
	Password Edit

	certs int
}

func (f *certTarget) CertChange() { f.certs++ }

func newCert(t *testing.T) (*liveClient, *certTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(certForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &certTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = regexp.MustCompile(`data-token="([0-9a-f]+)"`).FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// upload wysyła zdarzenie zmiany z plikiem, tak jak skrypt strony; zwraca odpowiedź i kod HTTP.
func (c *liveClient) upload(name, fileName string, data []byte) (eventResponse, int) {
	c.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	event, _ := json.Marshal(map[string]any{"version": c.version, "values": map[string]any{}, "event": map[string]string{"kind": "change", "name": name}})
	w.WriteField("event", string(event))
	part, _ := w.CreateFormFile("file", fileName)
	part.Write(data)
	w.Close()
	req, _ := http.NewRequest("POST", c.srv.URL+"/event", &body)
	req.Header.Set("X-Sform-Token", c.token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out eventResponse
	if resp.StatusCode == 200 {
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			c.t.Fatal(err)
		}
		c.version = out.Version
	}
	return out, resp.StatusCode
}

// REQ: CTL-003
func TestFileReachesTheProgram(t *testing.T) {
	c, target := newCert(t)
	page := c.get("/")
	if !strings.Contains(page, `<input type="file" id="sf-CertForm-Cert" data-sf-file="Cert" accept=".crt,.pem">`) {
		t.Fatalf("the file input is not as expected:\n%s", page)
	}
	resp, status := c.upload("Cert", `C:\dir\klucz.PEM`, []byte("-----BEGIN-----"))
	if status != 200 || target.certs != 1 || target.Cert.Name != "klucz.PEM" || string(target.Cert.Data) != "-----BEGIN-----" {
		t.Fatalf("status %d, procedure ran %d times, file %q %q", status, target.certs, target.Cert.Name, target.Cert.Data)
	}
	if h, ok := patch(resp, "Cert"); !ok || !strings.Contains(h, `<span class="sf-file-name">klucz.PEM (15 B)</span>`) {
		t.Errorf("the control should show the file the program has: %+v", resp.Nodes)
	}
	target.Cert.Clear()
	if !target.Cert.Empty() {
		t.Error("Clear did not forget the file")
	}
}

// REQ: CTL-003
func TestFileOfAnotherTypeIsRefused(t *testing.T) {
	c, target := newCert(t)
	resp, _ := c.upload("Cert", "faktura.pdf", []byte("%PDF"))
	if target.certs != 0 || !target.Cert.Empty() || target.Cert.Error != "Wybierz plik typu: crt, pem" {
		t.Fatalf("file %q accepted, error %q", target.Cert.Name, target.Cert.Error)
	}
	if h, ok := patch(resp, "Cert"); !ok || !strings.Contains(h, "Wybierz plik typu: crt, pem") {
		t.Errorf("the message is not shown: %+v", resp.Nodes)
	}
	// Poprawny plik zdejmuje komunikat biblioteki; kontrolka bez listy przyjmuje każdy plik.
	c.upload("Cert", "a.crt", []byte("x"))
	c.upload("Any", "cokolwiek.bin", []byte{0, 1, 2})
	if target.Cert.Error != "" || target.Cert.Name != "a.crt" || len(target.Any.Data) != 3 {
		t.Errorf("after a good file: error %q, name %q, any %d bytes", target.Cert.Error, target.Cert.Name, len(target.Any.Data))
	}
}

// REQ: CTL-003
func TestFileIsNotAcceptedWhereItCannotBeChosen(t *testing.T) {
	c, target := newCert(t)
	c.upload("Off", "a.txt", []byte("x"))      // kontrolka wyłączona
	c.upload("Password", "a.txt", []byte("x")) // to nie jest pole pliku
	c.upload("Nobody", "a.txt", []byte("x"))
	if !target.Off.Empty() || target.Password.Value != "" {
		t.Error("a file was accepted by a control that cannot take it")
	}
	if _, status := c.upload("Any", "big.bin", make([]byte, MaxUpload+1)); status != http.StatusRequestEntityTooLarge {
		t.Errorf("too large a file: status %d", status)
	}
	if !target.Any.Empty() {
		t.Error("too large a file was stored")
	}
}

// REQ: CTL-002
func TestSecretNeverComesBackToThePage(t *testing.T) {
	c, target := newCert(t)
	if page := c.get("/"); strings.Contains(page, "data-sf-kept") || !strings.Contains(page, `type="password"`) {
		t.Fatalf("an empty secret should be a plain password field:\n%s", page)
	}
	c.send("change", "Password", map[string]any{"Password": "tajne-123"})
	if target.Password.Value != "tajne-123" {
		t.Fatalf("the program did not get the secret: %q", target.Password.Value)
	}
	page := c.get("/")
	if strings.Contains(page, "tajne-123") {
		t.Error("the secret is in the page")
	}
	if !strings.Contains(page, `autocomplete="off" data-sf-kept placeholder="••••••••"`) {
		t.Errorf("the field does not say that the program holds a value:\n%s", page)
	}
	// Strona nie przysyła pustego pola ze znacznikiem, więc kolejne zdarzenie niczego nie kasuje.
	c.send("change", "Other", map[string]any{})
	if target.Password.Value != "tajne-123" {
		t.Error("the secret was lost")
	}
	// Użytkownik wyczyścił pole świadomie: wartość znika.
	c.send("change", "Password", map[string]any{"Password": ""})
	if target.Password.Value != "" {
		t.Error("the secret was not cleared")
	}
}

// REQ: CTL-004
func TestLongTextKeepsItsLines(t *testing.T) {
	c, target := newCert(t)
	want := "Krok 1: wybierz certyfikat.\n  Wcięcie zostaje.\n\nKrok 2: podaj hasło."
	if page := c.get("/"); !strings.Contains(page, `<div class="sf-note sf-document" data-sf-node="Guide" tabindex="0">`+want+"</div>") {
		t.Errorf("the document is not rendered with its lines:\n%s", page)
	}
	target.Guide.Text = "Nowa treść\n<b>bez znaczników</b>"
	if page := c.get("/"); !strings.Contains(page, "Nowa treść\n&lt;b&gt;bez znaczników&lt;/b&gt;</div>") {
		t.Error("the program's text is not shown, or not escaped")
	}
}
