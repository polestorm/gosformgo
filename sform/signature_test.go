package sform

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

const signedForm = `<form name="CardForm">
  <group name="Content">
    <edit name="Subject" caption="Temat" required="true"/>
    <edit name="Text" caption="Opis" lines="4"/>
    <number name="Amount" caption="Ilość" unit="szt." format="quantity"/>
    <date name="Day" caption="Dzień"/>
    <check name="Urgent" caption="Pilne"/>
    <choice name="Weight" caption="Waga"><item value="s" caption="Mała"/><item value="b" caption="Duża"/></choice>
    <choice name="Kinds" caption="Rodzaje" multiple="true"><item value="x" caption="Iks"/><item value="y" caption="Igrek"/></choice>
    <files name="Scans" caption="Skany"/>
    <transfer name="Team" caption="Zespół" ordered="true"><item value="a" caption="Anna"/><item value="e" caption="Ewa"/></transfer>
    <checklist name="Audit" caption="Audyt"><item value="q" caption="Czysto?"/></checklist>
    <grid name="Rows" caption="Pozycje" editable="true"><column field="Name"/><column field="Kind" type="choice"><item value="k" caption="Korekta"/></column></grid>
    <edit name="Secret" caption="Hasło" secret="true"/>
  </group>
  <edit name="Outside" caption="Poza podpisem"/>
  <signature name="Approval" caption="Zatwierdzenie" meaning="Zatwierdzam." covers="Content" required="true" onsign="ApprovalSign"/>
  <signature name="Second" caption="Drugi" onsign="SecondSign" required="true"/>
  <history name="History"/>
  <button name="Done" caption="Gotowe" default="true" onclick="DoneClick"/>
</form>`

type cardRow struct{ Name, Kind string }

type cardTarget struct {
	Content          Panel
	Subject, Text    Edit
	Secret, Outside  Edit
	Amount           Number
	Day              Date
	Urgent           Check
	Weight, Kinds    Choice
	Scans            Files
	Team             Transfer
	Audit            Checklist
	Rows             Grid[cardRow]
	Approval, Second Signature
	History          History
	Done             Button
	Window           Window
	asked, done      int
}

func (f *cardTarget) ApprovalSign() { f.asked++; f.Approval.Sign("Anna Wilk", "kierownik") }
func (f *cardTarget) SecondSign()   { f.Second.Sign("Jan Kos", "") }
func (f *cardTarget) DoneClick()    { f.done++ }

// The changes are in the user's words: field labels and item names, and of texts and grids only the lines that
// differ.
// REQ: API-006
func TestChanges(t *testing.T) {
	f := &cardTarget{}
	bindLive(t, signedForm, f)
	f.Text.Value = "pierwszy\ndrugi"
	f.Rows.Rows = []cardRow{{"Śruba", ""}, {"Nakrętka", "k"}}
	before := f.Window.Snapshot()
	if got := f.Window.Changes(before); got != nil {
		t.Fatalf("nothing has changed, yet: %v", got)
	}
	text, err := json.Marshal(before)
	if err != nil {
		t.Fatal(err)
	}
	var stored Snapshot
	if err := json.Unmarshal(text, &stored); err != nil {
		t.Fatal(err)
	}
	if _, ok := stored["Secret"]; ok {
		t.Error("a secret got into the snapshot")
	}
	f.Subject.Value, f.Text.Value, f.Secret.Value = "Mycie", "pierwszy\ntrzeci", "x"
	f.Amount.Value, f.Amount.Empty = NewDecimal(1200, 0), false
	f.Day.Value = time.Date(2026, 12, 16, 0, 0, 0, 0, time.Local)
	f.Urgent.Value, f.Weight.Value, f.Kinds.Values = true, "b", []string{"x", "y"}
	f.Scans.Items = []Attachment{{Name: "a.pdf", Size: 2048}}
	f.Team.Values = []string{"e", "a"}
	f.Audit.Answers = map[string]Answer{"q": {Value: "no", Comment: "kurz"}}
	f.Rows.Rows = []cardRow{{"Śruba", "k"}, {"Nakrętka", "k"}}
	want := []Change{{"Temat", "", "Mycie"}, {"Opis", "drugi", "trzeci"}, {"Ilość", "", "1 200 szt."}, {"Dzień", "", "16.12.2026"},
		{"Pilne", "nie", "tak"}, {"Waga", "", "Duża"}, {"Rodzaje", "", "Iks, Igrek"}, {"Skany", "", "a.pdf (2 kB)"},
		{"Zespół", "", "Ewa, Anna"}, {"Audyt", "", "Czysto? Nie (kurz)"}, {"Pozycje", "Śruba · ", "Śruba · Korekta"}}
	if got := f.Window.Changes(stored); !reflect.DeepEqual(got, want) {
		t.Errorf("changes:\n%q\nwant:\n%q", got, want)
	}
}

func TestDiffering(t *testing.T) {
	for _, c := range [][4]string{{"a", "b", "a", "b"}, {"a\nb\na", "a\nb", "a", ""}, {"a\nb", "b\na", "a\nb", "b\na"}, {"", "a\nb", "", "a\nb"}} {
		from, to := differing(c[0], c[1])
		if from != c[2] || to != c[3] {
			t.Errorf("%q → %q: got %q, %q", c[0], c[1], from, to)
		}
	}
}

// The signature requires a complete set of fields, covers the given part and stops being valid when that part
// changes.
// REQ: CTL-037
func TestSignature(t *testing.T) {
	f := &cardTarget{}
	c := bindLive(t, signedForm, f)
	c.send("element", "Approval", map[string]any{"Subject": ""})
	if f.asked != 0 || f.Subject.Error == "" {
		t.Error("an incomplete form was signed")
	}
	c.send("element", "Approval", map[string]any{"Subject": "Mycie"})
	if f.asked != 1 || !f.Approval.Valid() || f.Approval.Meaning != "Zatwierdzam." || f.Approval.At.IsZero() {
		t.Fatalf("not signed: %+v", f.Approval)
	}
	c.send("element", "Approval", nil)
	if f.asked != 1 {
		t.Error("a valid signature was replaced")
	}
	c.send("click", "Done", nil)
	if f.done != 0 || f.Second.Error != "Brakuje podpisu" {
		t.Errorf("done %d, error %q", f.done, f.Second.Error)
	}
	c.send("element", "Second", nil)
	c.send("change", "Outside", map[string]any{"Outside": "uwaga"})
	if !f.Approval.Valid() {
		t.Error("a change outside the covered part made the signature invalid")
	}
	resp := c.send("change", "Subject", map[string]any{"Subject": "Mycie i suszenie"})
	if f.Approval.Valid() || len(f.Approval.Changes()) != 1 {
		t.Error("the content has changed, yet the signature is valid")
	}
	if html := patchOf(resp, "Approval"); !strings.Contains(html, "Podpis jest nieważny, bo zmieniono: Temat") || !strings.Contains(html, "Podpisz ponownie") {
		t.Errorf("the page does not say so: %s", html)
	}
	c.send("click", "Done", nil)
	if f.done != 0 {
		t.Error("an invalid signature was enough")
	}
	c.send("change", "Subject", map[string]any{"Subject": "Mycie"})
	c.send("click", "Done", nil)
	if !f.Approval.Valid() || f.done != 1 {
		t.Error("the signed content is back, so the signature should be valid")
	}
}

func TestSignatureNeedsTheWholeGrid(t *testing.T) {
	f := &cardTarget{}
	bindLive(t, signedForm, f)
	f.Rows.Source = func(Query) ([]cardRow, int, error) { return nil, 0, nil }
	defer func() {
		if recover() == nil || f.Approval.Valid() && f.Approval.Content != nil {
			t.Error("a grid the form has only a page of was signed")
		}
	}()
	f.Approval.Sign("Anna Wilk", "")
}

func patchOf(resp eventResponse, key string) string {
	for _, n := range resp.Nodes {
		if n.Key == key {
			return n.HTML
		}
	}
	return ""
}

func TestSignatureInTheFile(t *testing.T) {
	for source, code := range map[string]string{
		`<signature name="A"/>`:                             CodeMissingAttribute,
		`<signature name="A" onsign="S" covers="Nothing"/>`: CodeBadReference,
		`<signature name="A" onsign="S" covers="F, "/>`:     CodeBadReference,
	} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`)); err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><signature name="A" onsign="S" covers="F"/></form>`)); err != nil {
		t.Error(err)
	}
}

// REQ: CTL-036
func TestHistory(t *testing.T) {
	f := &cardTarget{}
	c := bindLive(t, signedForm, f)
	if !strings.Contains(c.get("/"), "Brak wpisów") {
		t.Error("an empty history says nothing")
	}
	day := time.Date(2026, 12, 15, 9, 30, 0, 0, time.Local)
	for i := range 22 {
		f.History.Add(Entry{At: day.Add(time.Duration(i) * time.Minute), Who: "Anna", What: "Zmiana"})
	}
	f.History.Add(Entry{At: day.AddDate(0, 0, 1), Who: "Ewa <b>", What: "Decyzja", Note: "powód", Tone: "danger", Changes: []Change{{"Waga", "", "Duża"}}})
	page := c.get("/")
	for _, want := range []string{"16.12.2026", "15.12.2026", "Wcześniejsze: 3", "Ewa &lt;b&gt;", "sf-tone-danger", "(puste)", "<ins>Duża</ins>"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Index(page, "Decyzja") > strings.Index(page, "09:51") {
		t.Error("the newest entry should come first")
	}
	f.History.Add(Entry{What: "Teraz"})
	if at := f.History.Entries[23].At; time.Since(at) > time.Minute {
		t.Errorf("an entry without a time got %v", at)
	}
}
