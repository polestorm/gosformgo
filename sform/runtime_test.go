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
	"strconv"
	"strings"
	"testing"
	"time"
)

const liveForm = `<form name="LiveForm" caption="Test" onshow="FormShow" var="enabled readonly visible">
    <edit name="Name" caption="Nazwa" onchange="NameChange"/>
    <choice name="Kind" caption="Rodzaj" as="radio" value="company">
      <item value="company" caption="Firma"/>
      <item value="person" caption="Osoba"/>
    </choice>
    <edit name="NIP" caption="NIP" visible="{IsCompany}"/>
    <edit name="Locked" caption="Zablokowane" readonly="true" value="stałe"/>
    <check name="Extra" caption="Więcej"/>
  <group name="More" caption="Więcej" visible="{Extra}">
    <edit name="Detail" caption="Szczegół"/>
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
	path    string // adres formularza w programie z wieloma formularzami, np. "/MainForm"
	user    string // właściciel w programie z App.Owner (nagłówek X-User)
	view    string // numer widoku strony; pusty znaczy „klient bez przeglądarki”
	arg     string // treść zdarzenia własnego elementu, dla najbliższego send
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
	body, _ := json.Marshal(map[string]any{"version": c.version, "values": values, "event": map[string]string{"kind": kind, "name": name, "arg": c.arg}})
	c.arg = ""
	req, _ := http.NewRequest("POST", c.srv.URL+c.path+"/event", bytes.NewReader(body))
	req.Header.Set("X-Sform-Token", c.token)
	if c.user != "" {
		req.Header.Set("X-User", c.user)
	}
	if c.view != "" {
		req.Header.Set("X-Sform-View", c.view)
	}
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
	if len(resp.Hidden) != 1 || resp.Hidden[0] != (hiddenPatch{"More", false, false}) {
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

const gridForm = `<form name="GridForm">
  <grid name="Lines" onchange="LineChange" editable="true" editing="always">
    <column field="Name" caption="Nazwa"/>
    <column field="Quantity" caption="Ilość" type="number"/>
    <column field="Unit" caption="J.m." type="choice" source="Units"/>
    <column field="Total" caption="Razem" type="number" readonly="true"/>
    <column field="Done" caption="Gotowe" type="check"/>
  </grid>
  <button name="Add" caption="Dodaj" onclick="AddClick"/>
  <button name="Remove" caption="Usuń" enabled="{HasLine}" onclick="RemoveClick"/>
</form>`

type gridRow struct {
	Name     string
	Quantity Decimal
	Unit     string
	Total    Decimal
	Done     bool
}

type gridTarget struct {
	Lines  Grid[gridRow]
	Add    Button
	Remove Button

	changedRows []int
}

func (f *gridTarget) Units() []Item {
	return []Item{{Value: "szt", Caption: "szt."}, {Value: "kg", Caption: "kg"}}
}
func (f *gridTarget) HasLine() bool { return f.Lines.Current() != nil }
func (f *gridTarget) AddClick()     { f.Lines.Rows = append(f.Lines.Rows, gridRow{Unit: "szt"}) }
func (f *gridTarget) RemoveClick()  { f.Lines.Remove(f.Lines.Selected) }
func (f *gridTarget) LineChange(row int) {
	f.changedRows = append(f.changedRows, row)
	f.Lines.Rows[row].Total = f.Lines.Rows[row].Quantity.Mul(NewDecimal(2, 0))
}

func newGrid(t *testing.T) (*liveClient, *gridTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(gridForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &gridTarget{}
	target.Lines.Rows = []gridRow{{Name: "a", Unit: "szt"}, {Name: "b", Unit: "kg"}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = regexp.MustCompile(`data-token="([0-9a-f]+)"`).FindStringSubmatch(page)[1]
	if !strings.Contains(page, `id="sf-GridForm-Lines-1-Name" name="Lines.1.Name" data-sf-value="Lines.1.Name"`) {
		t.Fatalf("page lacks the cell of the second row:\n%s", page)
	}
	if target.Lines.Selected != -1 {
		t.Fatalf("no row should be selected at the start, got %d", target.Lines.Selected)
	}
	return c, target
}

// REQ: RUN-001
func TestGridBindReportsRowFields(t *testing.T) {
	form, err := Parse(strings.NewReader(gridForm))
	if err != nil {
		t.Fatal(err)
	}
	type badRow struct{ Name string }
	type bad struct {
		Lines  Grid[badRow]
		Add    Button
		Remove Button
	}
	_, err = Bind(form, &bad{})
	var be *BindError
	if !errors.As(err, &be) {
		t.Fatalf("expected *BindError, got %v", err)
	}
	all := strings.Join(be.Problems, "\n")
	for _, want := range []string{"Lines sform.Grid[R]", "Quantity sform.Decimal", "Done bool", "func LineChange(row int)", "func Units() []sform.Item"} {
		if !strings.Contains(all, want) {
			t.Errorf("problems do not mention %q:\n%s", want, all)
		}
	}
}

// REQ: RUN-009
func TestGridCellChangeCallsProcedureWithRow(t *testing.T) {
	c, target := newGrid(t)
	resp := c.send("change", "Lines.1.Quantity", map[string]any{"Lines": 1, "Lines.1.Quantity": "3"})
	if len(target.changedRows) != 1 || target.changedRows[0] != 1 {
		t.Fatalf("procedure rows = %v, want [1]", target.changedRows)
	}
	if target.Lines.Selected != 1 {
		t.Errorf("selected row = %d, want 1", target.Lines.Selected)
	}
	h, ok := patch(resp, "Lines")
	if !ok || !strings.Contains(h, `value="6"`) || !strings.Contains(h, `<tr data-sf-row="1" id="sf-GridForm-Lines-row-1" class="sf-selected sf-pending">`) {
		t.Errorf("expected the grid with the computed total and the selected row, got %+v", resp.Nodes)
	}
	if hh, ok := patch(resp, "Remove"); !ok || strings.Contains(hh, " disabled") {
		t.Errorf("Remove should become enabled once a row is selected, got %+v", resp.Nodes)
	}
}

// REQ: RUN-009
func TestGridSelectionAloneIsAnEcho(t *testing.T) {
	c, target := newGrid(t)
	resp := c.send("select", "Lines", map[string]any{"Lines": 0})
	if target.Lines.Selected != 0 {
		t.Fatalf("selected row = %d, want 0", target.Lines.Selected)
	}
	if _, ok := patch(resp, "Lines"); ok {
		t.Error("the grid came back although only the page's own selection changed")
	}
	if _, ok := patch(resp, "Remove"); !ok {
		t.Error("Remove should be patched: its availability follows the selection")
	}
}

// REQ: RUN-005
func TestGridRejectsForbiddenCells(t *testing.T) {
	c, target := newGrid(t)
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
func TestGridAddAndRemoveRows(t *testing.T) {
	c, target := newGrid(t)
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
func TestGridCellError(t *testing.T) {
	c, target := newGrid(t)
	target.Lines.SetError(1, "Name", "Podaj nazwę")
	page := c.get("/")
	if !strings.Contains(page, `id="sf-GridForm-Lines-1-Name-err" role="alert">Podaj nazwę`) {
		t.Error("the cell error is not shown")
	}
}

const typedForm = `<form name="TypedForm">
  <number name="Price" caption="Cena" decimals="2" onchange="PriceChange"/>
  <number name="Rate" caption="Kurs" value="4.25"/>
  <date name="Day" caption="Dzień" value="2026-01-31"/>
  <date name="Month" caption="Miesiąc" precision="month"/>
  <grid name="Lines" onchange="LineChange" editable="true" editing="always">
    <column field="Net" caption="Cena" type="number" decimals="2"/>
    <column field="Due" caption="Dzień" type="date"/>
  </grid>
</form>`

type typedRow struct {
	Net Decimal
	Due time.Time
}

type typedTarget struct {
	Price, Rate Number
	Day, Month  Date
	Lines       Grid[typedRow]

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
		t.Errorf("the grid should come back with the normalised number: %+v", resp.Nodes)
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
    <file name="Cert" caption="Certyfikat" accept="crt,pem" onchange="CertChange"/>
    <file name="Any" caption="Dowolny"/>
    <file name="Off" caption="Wyłączony" enabled="false"/>
    <edit name="Password" caption="Hasło" secret="true"/>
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

const mainForm = `<form name="MainForm">
  <edit name="Note" caption="Notatka"/>
  <progress name="Work" caption="Praca" visible="false"/>
  <buttons>
    <button name="Details" caption="Szczegóły" onclick="DetailsClick"/>
    <button name="Delete" caption="Usuń" onclick="DeleteClick"/>
    <button name="Run" caption="Start" onclick="RunClick"/>
  </buttons>
</form>`

const detailsForm = `<form name="DetailsForm" onshow="FormShow">
  <buttons><button name="Back" caption="Wróć" onclick="BackClick"/></buttons>
</form>`

const confirmForm = `<form name="ConfirmForm">
  <note name="Question"/>
  <buttons>
    <button name="Yes" caption="Tak" onclick="YesClick"/>
    <button name="No" caption="Nie" cancel="true" onclick="NoClick"/>
  </buttons>
</form>`

type mainTarget struct {
	Window               Window
	Note                 Edit
	Work                 Progress
	Details, Delete, Run Button

	confirm *confirmTarget
	answers []string
	step    chan struct{} // test przepuszcza kolejne kroki długiej procedury
	steps   int
}

func (f *mainTarget) DetailsClick() { f.Window.Open("DetailsForm") }
func (f *mainTarget) DeleteClick() {
	f.confirm.Question.Text = "Usunąć „" + f.Note.Value + "”?"
	answer := f.Window.ShowModal("ConfirmForm")
	f.answers = append(f.answers, answer)
	if answer == "yes" {
		f.Note.Value = ""
	}
}
func (f *mainTarget) RunClick() {
	f.Work.Start(3, "zaczynam")
	for i := 1; i <= 3; i++ {
		<-f.step
		if f.Work.Cancelled() {
			break
		}
		f.steps = i
		f.Work.Report(i, "krok "+strconv.Itoa(i))
	}
	f.Work.Done()
}

type detailsTarget struct {
	Window Window
	Back   Button
	shows  int
}

func (f *detailsTarget) FormShow()  { f.shows++ }
func (f *detailsTarget) BackClick() { f.Window.Close() }

type confirmTarget struct {
	Window   Window
	Question Note
	Yes, No  Button
}

func (f *confirmTarget) YesClick() { f.Window.CloseWith("yes") }
func (f *confirmTarget) NoClick()  { f.Window.Close() }

type appFixture struct {
	t       *testing.T
	srv     *httptest.Server
	main    *mainTarget
	details *detailsTarget
	confirm *confirmTarget
}

func newApp(t *testing.T, setup ...func(*App)) *appFixture {
	t.Helper()
	fx := &appFixture{t: t, main: &mainTarget{step: make(chan struct{}, 8)}, details: &detailsTarget{}, confirm: &confirmTarget{}}
	fx.main.confirm = fx.confirm
	app := NewApp("pl")
	for _, f := range setup {
		f(app)
	}
	for _, f := range []struct {
		src    string
		target any
	}{{mainForm, fx.main}, {detailsForm, fx.details}, {confirmForm, fx.confirm}} {
		form, err := Parse(strings.NewReader(f.src))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.Add(form, f.target); err != nil {
			t.Fatal(err)
		}
	}
	fx.srv = httptest.NewServer(app.Handler())
	t.Cleanup(fx.srv.Close)
	return fx
}

// get pobiera adres programu bez przekierowań i zwraca kod i treść odpowiedzi.
func (fx *appFixture) get(path string) (int, string) {
	fx.t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(fx.srv.URL + path)
	if err != nil {
		fx.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// open ładuje stronę formularza tak jak przeglądarka i zwraca klienta jego zdarzeń.
func (fx *appFixture) open(form string) (*liveClient, string) {
	fx.t.Helper()
	c := &liveClient{t: fx.t, srv: fx.srv, path: "/" + form}
	page := c.get("/" + form + "/")
	m := regexp.MustCompile(`data-token="([0-9a-f]+)" data-version="(\d+)"`).FindStringSubmatch(page)
	if m == nil {
		fx.t.Fatalf("%s: page has no token:\n%s", form, page)
	}
	c.token = m[1]
	c.version, _ = strconv.ParseInt(m[2], 10, 64)
	return c, page
}

// REQ: CTL-005
func TestAppOpensAndClosesForms(t *testing.T) {
	fx := newApp(t)
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := noRedirect.Get(fx.srv.URL + "/")
	if err != nil || resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "MainForm/" {
		t.Fatalf("the root should lead to the main form: %v %v", resp, err)
	}
	main, _ := fx.open("MainForm")
	if got := main.send("click", "Details", map[string]any{"Note": "x"}); got.Go != "../DetailsForm/" {
		t.Fatalf("Open should send the page to the other form, got %+v", got)
	}
	details, page := fx.open("DetailsForm")
	if fx.details.shows != 1 || strings.Contains(page, "sf-modal") {
		t.Errorf("the form shown with Open: onshow ran %d times, modal look %v", fx.details.shows, strings.Contains(page, "sf-modal"))
	}
	if got := details.send("click", "Back", nil); got.Go != "../MainForm/" {
		t.Errorf("Close should return to the opener, got %+v", got)
	}
	// Formularz trzyma stan, a onshow biegnie przy każdym otwarciu.
	main, page = fx.open("MainForm")
	if !strings.Contains(page, `value="x"`) {
		t.Error("the main form lost its state")
	}
	main.send("click", "Details", map[string]any{"Note": "x"})
	fx.open("DetailsForm")
	if fx.details.shows != 2 {
		t.Errorf("onshow ran %d times after the second Open, want 2", fx.details.shows)
	}
}

// REQ: CTL-073
func TestNoScriptNotice(t *testing.T) {
	fx := newApp(t)
	_, page := fx.open("MainForm")
	for _, want := range []string{` data-sf-noscript `, `<div class="sf-noscript" role="alert">Ta strona potrzebuje JavaScriptu.`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if head, _, _ := strings.Cut(script, "var form"); !strings.Contains(head, `removeAttribute("data-sf-noscript")`) {
		t.Error("the script should take the no-script mark off before anything else")
	}
	css := Stylesheet()
	for _, want := range []string{".sf-noscript { display: none; }", "[data-sf-noscript] .sf-noscript {", "[data-sf-noscript] .sf-form"} {
		if !strings.Contains(css, want) {
			t.Errorf("the style sheet lacks %q", want)
		}
	}
}

// REQ: CTL-072
func TestModalOverForm(t *testing.T) {
	// Domyślnie okno modalne stoi na szarej stronie i nie ma obrazu formularza pod spodem.
	fx := newApp(t)
	main, _ := fx.open("MainForm")
	main.send("click", "Delete", map[string]any{"Note": "wpis"})
	confirm, page := fx.open("ConfirmForm")
	if strings.Contains(page, "sf-over") || strings.Contains(page, "sf-backdrop") {
		t.Errorf("without ModalOverForm the modal page has a picture under it:\n%s", page)
	}
	if code, _ := fx.get("/ConfirmForm/backdrop"); code != http.StatusNotFound {
		t.Errorf("without ModalOverForm the picture answers %d, want 404", code)
	}
	confirm.send("click", "No", nil)

	fx = newApp(t, func(a *App) { a.ModalOverForm = true })
	main, _ = fx.open("MainForm")
	main.send("click", "Delete", map[string]any{"Note": "wpis"})
	confirm, page = fx.open("ConfirmForm")
	for _, want := range []string{`<body class="sf-page sf-modal sf-over">`, `<iframe class="sf-backdrop" src="backdrop"`, " inert>"} {
		if !strings.Contains(page, want) {
			t.Errorf("the modal page lacks %q:\n%s", want, page)
		}
	}
	// Obraz to formularz z chwili otwarcia okna, z tym, co użytkownik wpisał, bez skryptu.
	code, still := fx.get("/ConfirmForm/backdrop")
	if code != http.StatusOK || !strings.Contains(still, `value="wpis"`) || !strings.Contains(still, `class="sf-page sf-still"`) || strings.Contains(still, "<script") {
		t.Errorf("the picture under the window (%d):\n%s", code, still)
	}
	confirm.send("click", "Yes", nil)
	fx.open("MainForm")
	if code, _ := fx.get("/ConfirmForm/backdrop"); code != http.StatusNotFound {
		t.Errorf("after the window closed the picture answers %d, want 404", code)
	}
}

// REQ: CTL-005
func TestModalWindowBlocksTheProcedureUntilItCloses(t *testing.T) {
	fx := newApp(t)
	main, _ := fx.open("MainForm")
	if got := main.send("click", "Delete", map[string]any{"Note": "wpis"}); got.Go != "../ConfirmForm/" {
		t.Fatalf("ShowModal should send the page to the modal form, got %+v", got)
	}
	if len(fx.main.answers) != 0 {
		t.Fatal("the procedure went on without waiting for the modal window")
	}
	// Do formularza pod spodem nie da się wrócić: jego adres prowadzi do okna modalnego.
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if resp, err := noRedirect.Get(fx.srv.URL + "/MainForm/"); err != nil || resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "../ConfirmForm/" {
		t.Errorf("the opener should redirect to the modal form: %v %v", resp, err)
	}
	if got := main.send("change", "Note", map[string]any{"Note": "inny"}); got.Go != "../ConfirmForm/" || fx.main.Note.Value != "wpis" {
		t.Errorf("an event for the opener should be refused: %+v, value %q", got, fx.main.Note.Value)
	}
	confirm, page := fx.open("ConfirmForm")
	if !strings.Contains(page, `<body class="sf-page sf-modal">`) || !strings.Contains(page, "Usunąć „wpis”?") {
		t.Errorf("the modal page is not as expected:\n%s", page)
	}
	if got := confirm.send("click", "Yes", nil); got.Go != "../MainForm/" {
		t.Fatalf("CloseWith should return to the opener, got %+v", got)
	}
	// Strona otwarta, zanim procedura dokończy pracę z wynikiem okna, dostaje stan pośredni z prośbą
	// o uzgodnienie; odpowiedź na "sync" przychodzi po zakończeniu procedury i niesie cały formularz.
	main, _ = fx.open("MainForm")
	if got := main.send("sync", "", nil); !strings.Contains(got.Form, "sf-MainForm-Note") || strings.Contains(got.Form, `value="wpis"`) {
		t.Fatalf("sync should bring the whole form in its final state: %+v", got)
	}
	_, page = fx.open("MainForm")
	if len(fx.main.answers) != 1 || fx.main.answers[0] != "yes" || fx.main.Note.Value != "" {
		t.Fatalf("answers %v, note %q", fx.main.answers, fx.main.Note.Value)
	}
	if strings.Contains(page, `value="wpis"`) {
		t.Error("the page shows the state from before the procedure finished")
	}
	// Drugi raz, z odpowiedzią „nie”; okno otwarte zwyczajnie nie wygląda już jak modalne.
	main, _ = fx.open("MainForm")
	main.send("click", "Delete", map[string]any{"Note": "drugi"})
	confirm, _ = fx.open("ConfirmForm")
	confirm.send("click", "No", nil)
	fx.open("MainForm")
	if len(fx.main.answers) != 2 || fx.main.answers[1] != "" || fx.main.Note.Value != "drugi" {
		t.Errorf("answers %v, note %q", fx.main.answers, fx.main.Note.Value)
	}
}

// REQ: CTL-005
func TestWindowOutsideAnAppExplainsItself(t *testing.T) {
	form, err := Parse(strings.NewReader(mainForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &mainTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	defer srv.Close()
	c := &liveClient{t: t, srv: srv}
	c.token = regexp.MustCompile(`data-token="([0-9a-f]+)"`).FindStringSubmatch(c.get("/"))[1]
	if got := c.send("click", "Details", nil); !strings.Contains(got.Error, "not part of an App") {
		t.Errorf("expected an explanation, got %+v", got)
	}
}

func (c *liveClient) live(seq int64) (int64, map[string]string) {
	c.t.Helper()
	req, _ := http.NewRequest("GET", c.srv.URL+c.path+"/live?seq="+strconv.FormatInt(seq, 10), nil)
	req.Header.Set("X-Sform-Token", c.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		c.t.Fatalf("GET live: %v %v", resp, err)
	}
	defer resp.Body.Close()
	var out struct {
		Seq   int64
		Nodes []nodePatch
	}
	json.NewDecoder(resp.Body).Decode(&out)
	nodes := map[string]string{}
	for _, n := range out.Nodes {
		nodes[n.Key] = n.HTML
	}
	return out.Seq, nodes
}

// waitLive czeka, aż procedura opublikuje stan zawierający want.
func (c *liveClient) waitLive(want string) string {
	c.t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if _, nodes := c.live(-1); strings.Contains(nodes["Work"], want) {
			return nodes["Work"]
		}
	}
	c.t.Fatalf("the procedure never showed %q", want)
	return ""
}

// REQ: CTL-006
func TestProgressIsVisibleWhileTheProcedureRuns(t *testing.T) {
	fx := newApp(t)
	main, page := fx.open("MainForm")
	if !strings.Contains(page, `<div class="sf-progress" data-sf-node="Work" hidden>`) {
		t.Fatalf("the progress should start hidden:\n%s", page)
	}
	done := make(chan eventResponse, 1)
	go func() { done <- main.send("click", "Run", nil) }()
	h := main.waitLive("Praca: zaczynam")
	if !strings.Contains(h, `<progress id="sf-MainForm-Work" aria-labelledby="sf-MainForm-Work-text" value="0" max="3">`) || !strings.Contains(h, `data-sf-cancel="Work"><svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">`+icons["cancel"]+`</svg>Przerwij</button>`) || strings.Contains(h, " hidden") {
		t.Errorf("the running bar is not as expected: %s", h)
	}
	fx.main.step <- struct{}{}
	main.waitLive("Praca: krok 1")
	// Strona otwarta w trakcie procedury nie czeka na jej koniec: pokazuje stan pośredni.
	if page := main.get("/MainForm/"); !strings.Contains(page, " data-sf-sync>") || !strings.Contains(page, "Praca: krok 1") {
		t.Errorf("a page opened during the procedure should show the interim state:\n%s", page)
	}
	fx.main.step <- struct{}{}
	fx.main.step <- struct{}{}
	resp := <-done
	if page := main.get("/MainForm/"); strings.Contains(page, "data-sf-sync") {
		t.Error("after the procedure the page is final again")
	}
	h, ok := patch(resp, "Work")
	if !ok || !strings.Contains(h, `value="3" max="3"`) || strings.Contains(h, "data-sf-cancel") || fx.main.steps != 3 {
		t.Errorf("after the procedure the bar should be full and without the stop button: %+v", resp.Nodes)
	}
}

// REQ: CTL-006
func TestProgressCanBeCancelled(t *testing.T) {
	fx := newApp(t)
	main, _ := fx.open("MainForm")
	done := make(chan eventResponse, 1)
	go func() { done <- main.send("click", "Run", nil) }()
	main.waitLive("zaczynam")
	fx.main.step <- struct{}{}
	main.waitLive("krok 1")

	// Prośba o przerwanie nie czeka na koniec zdarzenia i wymaga żetonu.
	post := func(token string) int {
		req, _ := http.NewRequest("POST", fx.srv.URL+"/MainForm/cancel?name=Work", nil)
		req.Header.Set("X-Sform-Token", token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if post("zły") != http.StatusForbidden || fx.main.Work.Cancelled() {
		t.Fatal("a cancel request without the token was accepted")
	}
	if post(main.token) != http.StatusNoContent {
		t.Fatal("the cancel request was refused")
	}
	fx.main.step <- struct{}{}
	<-done
	if fx.main.steps != 1 || !fx.main.Work.Cancelled() {
		t.Errorf("the procedure did %d steps after the cancel request", fx.main.steps)
	}
	// Następny Start zaczyna od nowa.
	fx.main.Work.Start(0, "")
	if fx.main.Work.Cancelled() {
		t.Error("Start did not clear the cancel request")
	}
}

// REQ: HTML-005
func TestThemeIsOneAttributeAndVariables(t *testing.T) {
	app := NewApp("pl")
	app.Theme, app.CSS = "coffee", `[data-sf-theme="coffee"] { --sf-accent: #8a4b1f; }`
	form, err := Parse(strings.NewReader(detailsForm))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Add(form, &detailsTarget{}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	defer srv.Close()
	c := &liveClient{t: t, srv: srv}
	page := c.get("/DetailsForm/")
	if !strings.Contains(page, `<html lang="pl" data-sf-noscript data-sf-view="1" data-sf-theme="coffee">`) || strings.Contains(page, `class="sf-button coffee`) {
		t.Errorf("the theme should be one attribute of the page:\n%s", page)
	}
	css := c.get("/DetailsForm/sform.css")
	if !strings.HasSuffix(strings.TrimSpace(css), app.CSS) || !strings.Contains(css, "var(--sf-accent)") {
		t.Error("the program's style sheet should follow the library's, which draws with the variables")
	}
	// Każda reguła biblioteki zaczyna się od klasy sf- albo od zmiennych: motyw nie musi znać kontrolek.
	for _, m := range regexp.MustCompile(`(?m)^[.#]?[A-Za-z][^{@/]*\{`).FindAllString(Stylesheet(), -1) {
		if !strings.Contains(m, ".sf-") && !strings.HasPrefix(m, ":root") && !strings.HasPrefix(m, "html") && !strings.HasPrefix(m, "body") {
			t.Errorf("a rule outside the sf- namespace: %s", m)
		}
	}
}

// Podgląd z Preview.Guarded odpowiada także pod nazwą publiczną, bo dostępu pilnuje wywołujący; żeton strony
// nadal jest wymagany. Bez Guarded nazwa publiczna dostaje odmowę.
// REQ: SAFE-004
func TestPreviewGuarded(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><edit name="Name" caption="Nazwa"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	do := func(srv *httptest.Server, method, path, token, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Host = "studio.example.com"
		if token != "" {
			req.Header.Set("X-Sform-Token", token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	for _, guarded := range []bool{false, true} {
		rt, err := Preview{Guarded: guarded}.Run(form)
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(rt.Handler())
		t.Cleanup(srv.Close)
		status, page := do(srv, "GET", "/", "", "")
		if !guarded {
			if status != http.StatusForbidden {
				t.Errorf("a preview without Guarded under a public name: %d", status)
			}
			continue
		}
		if status != 200 {
			t.Fatalf("a guarded preview under a public name: %d", status)
		}
		if status, _ := do(srv, "POST", "/event", "", `{"version":0}`); status != http.StatusForbidden {
			t.Errorf("an event without a token: %d", status)
		}
		token := tokenRe.FindStringSubmatch(page)[1]
		body := `{"version":0,"values":{"Name":"x"},"event":{"kind":"change","name":"Name"}}`
		if status, out := do(srv, "POST", "/event", token, body); status != 200 {
			t.Errorf("an event with the token: %d %s", status, out)
		}
	}
}
