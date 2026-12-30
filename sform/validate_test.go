package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// REQ: CTL-020
func TestFormats(t *testing.T) {
	for _, c := range []struct{ format, typed, value, shown string }{
		{"nip", "526-025-02-74", "5260250274", "5260250274"},
		{"nip", " PL 526 025 02 74 ", "5260250274", "5260250274"},
		{"nip", "526–025 02‑74", "5260250274", "5260250274"}, // en dash, non-breaking space, non-breaking hyphen
		{"pesel", "440514 01359", "44051401359", "44051401359"},
		{"pesel", "02270803624", "02270803624", "02270803624"}, // born in 2002
		{"regon", "123-456-785", "123456785", "123456785"},
		{"regon", "12345678512347", "12345678512347", "12345678512347"},
		{"iban", "pl61 1090 1014 0000 0712 1981 2874", "PL61109010140000071219812874", "PL61 1090 1014 0000 0712 1981 2874"},
		{"iban", "DE89370400440532013000", "DE89370400440532013000", "DE89 3704 0044 0532 0130 00"},
		{"phone", "+48 (601) 234-567", "+48601234567", "+48 601 234 567"},
		{"phone", "601234567", "601234567", "601 234 567"},
		{"phone", "+1 212 555 0100", "+12125550100", "+12125550100"},
		{"postal-code-pl", "00 950", "00-950", "00-950"},
		{"email", " jan.kowalski+test@example.com ", "jan.kowalski+test@example.com", "jan.kowalski+test@example.com"},
	} {
		got := tidyFormat(c.format, c.typed)
		if got != c.value || !formats[c.format].valid(got) || showFormat(c.format, got) != c.shown {
			t.Errorf("%s %q: value %q, shown %q", c.format, c.typed, got, showFormat(c.format, got))
		}
		if again := tidyFormat(c.format, c.shown); again != c.value {
			t.Errorf("%s: the shown form %q reads back as %q", c.format, c.shown, again)
		}
	}
	for name, bad := range map[string][]string{
		"nip":            {"5260250275", "526025027", "0000000000", "52602502741", "abc 12", "526025027４"},
		"pesel":          {"44051401358", "44053201356", "00000000000", "4405140135"},
		"regon":          {"123456786", "12345678512348", "000000000", "1234567851234"},
		"iban":           {"PL61109010140000071219812875", "61109010140000071219812874", "PL6110901014", "P161109010140000071219812874", "", "PL"},
		"phone":          {"123456", "1234567890123456", "601 234 56a", "48+601234567", "++48601234567"},
		"postal-code-pl": {"0095", "00-95a", "000950"},
		"email":          {"jan", "jan@", "@x.pl", "jan@x", "jan kowalski@x.pl", "a@b@c.pl", "jan@x..pl", ".jan@x.pl", "Jan <jan@x.pl>"},
	} {
		for _, raw := range bad {
			if got := tidyFormat(name, raw); formats[name].valid(got) || got != raw && raw != "" {
				t.Errorf("%s accepted %q as %q", name, raw, got)
			}
		}
	}
}

const checkedForm = `<form name="F">
  <edit name="Name" caption="Nazwa" required="true" maxlength="5"/>
  <edit name="NIP" caption="NIP" format="nip" visible="{Company}" required="true" onchange="NIPChange"/>
  <edit name="Phone" caption="Telefon" format="phone" update="typing"/>
  <number name="Count" caption="Ile" decimals="1" min="0" max="{Most}"/>
  <date name="Day" caption="Dzień" min="2026-12-10"/>
  <check name="Agree" caption="Zgoda" required="true"/>
  <grid name="Lines" editable="true" insertable="true" deletable="true" editing="always">
    <column field="Title" caption="Nazwa" required="true"/><column field="Share" caption="Udział" type="number" min="1" max="100"/>
    <column field="Tel" caption="Telefon" type="edit" format="phone"/></grid>
  <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
  <button name="Cancel" caption="Anuluj" cancel="true" onclick="CancelClick"/>
</form>`

type checkedLine struct {
	Title string
	Share Decimal
	Tel   string
}

type checkedTarget struct {
	Name, NIP, Phone Edit
	Count            Number
	Day              Date
	Agree            Check
	Lines            Grid[checkedLine]
	Save, Cancel     Button

	person         bool
	saves, cancels int
	seen           string // the message the change procedure saw
}

func (f *checkedTarget) Company() bool { return !f.person }
func (f *checkedTarget) Most() Decimal { return NewDecimal(105, 1) }
func (f *checkedTarget) NIPChange()    { f.seen = f.NIP.Error }
func (f *checkedTarget) SaveClick()    { f.saves++ }
func (f *checkedTarget) CancelClick()  { f.cancels++ }

func newChecked(t *testing.T) (*liveClient, *checkedTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(checkedForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &checkedTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// REQ: CTL-020
func TestValueIsCheckedOnLeavingTheField(t *testing.T) {
	c, f := newChecked(t)
	if page := c.get("/"); strings.Contains(page, "aria-invalid") {
		t.Error("a fresh form should show no errors")
	}
	resp := c.send("change", "NIP", map[string]any{"NIP": "abc 12"})
	if h, ok := patch(resp, "NIP"); !ok || !strings.Contains(h, `value="abc 12"`) || !strings.Contains(h, "Nieprawidłowy NIP") {
		t.Errorf("the field should keep the text and show the message: %+v", resp.Nodes)
	}
	if f.seen != "Nieprawidłowy NIP" || f.NIP.Value != "abc 12" || f.Name.Error != "" {
		t.Errorf("the procedure saw %q, the value is %q, the untouched field says %q", f.seen, f.NIP.Value, f.Name.Error)
	}
	resp = c.send("change", "NIP", map[string]any{"NIP": "526-025-02-74"})
	if h, ok := patch(resp, "NIP"); !ok || !strings.Contains(h, `value="5260250274"`) || f.NIP.Error != "" || f.NIP.Value != "5260250274" || f.seen != "" {
		t.Errorf("a correct number: %q %q %+v", f.NIP.Value, f.NIP.Error, resp.Nodes)
	}
	for _, v := range []struct{ key, typed, want string }{
		{"Count", "10,6", "Najwyżej 10,5"}, {"Count", "-1", "Co najmniej 0"}, {"Count", "x", "Wpisz liczbę"}, {"Count", "10,5", ""},
		{"Day", "2026-12-09", "Nie wcześniej niż 10.12.2026"}, {"Day", "2026-12-10", ""},
		{"Name", "sześć6", "Najwięcej znaków: 5"}, {"Name", "pięć5", ""}, {"Name", "  ", "Wypełnij to pole"},
	} {
		resp = c.send("change", v.key, map[string]any{v.key: v.typed})
		got := map[string]string{"Count": f.Count.Error, "Day": f.Day.Error, "Name": f.Name.Error}[v.key]
		if h, ok := patch(resp, v.key); got != v.want || v.want != "" && (!ok || !strings.Contains(h, v.want)) || v.want == "" && !ok {
			t.Errorf("%s=%q: error %q, want %q; patched %v", v.key, v.typed, got, v.want, ok)
		}
	}
	// The program's message stays; a hidden control has no error.
	f.Count.Error = "Za mało na magazynie"
	if c.send("change", "Count", map[string]any{"Count": "99"}); f.Count.Error != "Za mało na magazynie" {
		t.Errorf("the program's message became %q", f.Count.Error)
	}
	c.send("change", "NIP", map[string]any{"NIP": "1"})
	f.person = true
	if c.send("change", "Name", map[string]any{"Name": "a"}); f.NIP.Error != "" {
		t.Error("a hidden field keeps its error")
	}
}

// While the user types, the field does not shout and does not change the text; only leaving it checks it.
// REQ: CTL-020
func TestTypingIsNotInterrupted(t *testing.T) {
	c, f := newChecked(t)
	typing := func(kind, text string) eventResponse {
		c.arg = kind
		return c.send("change", "Phone", map[string]any{"Phone": text})
	}
	if resp := typing("typing", "601"); f.Phone.Error != "" || len(resp.Nodes) != 0 {
		t.Errorf("three digits: %q %+v", f.Phone.Error, resp.Nodes)
	}
	if resp := typing("typing", "6012345"); len(resp.Nodes) != 0 || f.Phone.Value != "6012345" {
		t.Errorf("the field was redrawn while typing: %+v", resp.Nodes)
	}
	if resp := typing("", "6012345"); len(resp.Nodes) != 1 || !strings.Contains(resp.Nodes[0].HTML, `value="601 234 5"`) {
		t.Errorf("leaving the field: %+v", resp.Nodes)
	}
	if typing("", "601"); f.Phone.Error == "" {
		t.Error("leaving with three digits should say so")
	}
	if typing("typing", "601234567"); f.Phone.Error != "" {
		t.Error("the message should go as soon as the number is right")
	}
}

// REQ: CTL-020
func TestDefaultButtonWaitsForCorrectValues(t *testing.T) {
	c, f := newChecked(t)
	f.Lines.Rows = []checkedLine{{Title: "a", Share: NewDecimal(5, 0)}, {Share: NewDecimal(500, 0), Tel: "601234567"}}
	if page := c.get("/"); !strings.Contains(page, `value="601 234 567"`) {
		t.Error("a cell should show the number in groups")
	}
	resp := c.send("click", "Save", nil)
	if f.saves != 0 || f.Name.Error != "Wypełnij to pole" || f.NIP.Error != "Wypełnij to pole" || f.Agree.Error != "Zaznacz to pole" || resp.Focus != "Name" {
		t.Fatalf("saves %d, name %q, NIP %q, agree %q, focus %q", f.saves, f.Name.Error, f.NIP.Error, f.Agree.Error, resp.Focus)
	}
	if f.Phone.Error != "" || f.Day.Error != "" || f.Count.Error != "" {
		t.Error("empty optional fields are correct")
	}
	if f.Lines.cellError(0, "Title") != "" || f.Lines.cellError(1, "Title") != "Wypełnij to pole" || f.Lines.cellError(1, "Share") != "Najwyżej 100" || f.Lines.Selected != 1 {
		t.Errorf("cells: %v, selected %d", f.Lines.errors, f.Lines.Selected)
	}
	good := map[string]any{"Name": "Ala", "NIP": "5260250274", "Agree": true}
	if resp = c.send("click", "Save", good); f.saves != 0 || resp.Focus != "Lines" || f.Agree.Error != "" {
		t.Errorf("the grid still has errors: saves %d, focus %q, agree %q", f.saves, resp.Focus, f.Agree.Error)
	}
	if c.send("change", "Lines.1.Tel", map[string]any{"Lines.1.Tel": "12"}); f.Lines.cellError(1, "Tel") != "To nie jest numer telefonu" {
		t.Errorf("cell format: %v", f.Lines.errors)
	}
	good["Lines.1.Title"], good["Lines.1.Share"], good["Lines.1.Tel"] = "b", "100", "+48 601-234-567"
	if c.send("click", "Save", good); f.saves != 1 || len(f.Lines.errors) != 0 || f.Lines.Rows[1].Tel != "+48601234567" {
		t.Errorf("saves %d, cells %v, row %+v", f.saves, f.Lines.errors, f.Lines.Rows[1])
	}
}

// Cancelling always works, also with an invalid row and field, and checks nothing.
// REQ: CTL-020
func TestCancelIsNeverBlocked(t *testing.T) {
	c, f := newChecked(t)
	f.Lines.Rows = []checkedLine{{Title: "a", Share: NewDecimal(5, 0)}}
	f.Lines.Selected = 0 // the cursor stays in the row, so nothing commits it yet
	c.send("change", "Lines.0.Title", map[string]any{"Lines.0.Title": ""})
	c.send("click", "Cancel", map[string]any{"NIP": "zły", "Lines.0.Title": "", "Lines.0.Tel": "1"})
	if f.cancels != 1 || f.NIP.Error != "" || len(f.Lines.errors) != 0 {
		t.Errorf("cancels %d, NIP %q, cells %v", f.cancels, f.NIP.Error, f.Lines.errors)
	}
}

// A bound with month precision covers the whole month.
// REQ: CTL-020
func TestMonthLimits(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><date name="M" precision="month" min="2026-03-15" max="2026-05-02"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &struct{ M Date }{}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	for month, ok := range map[time.Month]bool{2: false, 3: true, 5: true, 6: false} {
		f.M.Value = time.Date(2026, month, 1, 0, 0, 0, 0, time.Local)
		n := form.byKey["M"]
		if msg := rt.problem(n, rt.bound["M"]); (msg == "") != ok {
			t.Errorf("month %d: %q", month, msg)
		}
	}
}

// Any entry: no panic, and the clean notation and the notation in the field read back the same.
// REQ: CTL-020
func FuzzFormats(f *testing.F) {
	for _, s := range []string{"", "PL", "526-025-02-74", "44051401359", "PL61109010140000071219812874", "+48 (601) 234-567", "00 950", "a@b.pl", "\xff\u2212"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		for name, kind := range formats {
			value := tidyFormat(name, raw)
			if !kind.valid(value) {
				continue
			}
			if again := tidyFormat(name, showFormat(name, value)); again != value {
				t.Errorf("%s %q: %q reads back as %q", name, raw, value, again)
			}
		}
	})
}

// A date with time has bounds counted in whole days; a time alone has no bounds.
// REQ: CTL-020
func TestDateTimeLimits(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F" width="wide"><date name="At" as="datetime" min="2026-12-10" max="2026-12-15"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &struct{ At Date }{}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	html := rt.render().html
	if !strings.Contains(html, `min="2026-12-10T00:00" max="2026-12-15T23:59"`) || !strings.Contains(html, `class="sf-form sf-wide"`) {
		t.Errorf("the page: %s", html)
	}
	for at, ok := range map[string]bool{"2026-12-09T23:59": false, "2026-12-10T00:00": true, "2026-12-15T23:59": true, "2026-12-16T00:00": false} {
		f.At.Value, _ = time.ParseInLocation("2006-01-02T15:04", at, time.Local)
		if msg := rt.problem(form.byKey["At"], rt.bound["At"]); (msg == "") != ok {
			t.Errorf("%s: %q", at, msg)
		}
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><date name="At" as="time" max="2026-12-15"/></form>`)); err == nil {
		t.Error("a time of day cannot have a day as its limit")
	}
}
