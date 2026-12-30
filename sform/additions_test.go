package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const additionsForm = `<form name="AddForm">
  <note name="Status" as="badge" tone="{StatusTone}">Otwarta</note>
  <note tone="warning">Termin mija jutro.</note>
  <group caption="Pomiar" collapsible="true" collapsed="true" hint="Wypełnia laboratorium.">
      <number name="Weight" caption="Masa" decimals="2" unit="kg"/>
      <date name="Taken" caption="Pobrano" as="datetime"/>
      <date name="Shift" caption="Zmiana od" as="time"/>
  </group>
  <group caption="Zakres">
    <choice name="Areas" caption="Obszary" multiple="true" onchange="AreasChange">
      <item value="prd" caption="Produkcja"/>
      <item value="lab" caption="Laboratorium"/>
      <item value="adm" caption="Administracja" enabled="false" hint="brak uprawnień"/>
    </choice>
  </group>
</form>`

type additionsTarget struct {
	Status       Note
	Weight       Number
	Taken, Shift Date
	Areas        Choice
	tone         string
	changes      int
}

func (f *additionsTarget) StatusTone() string { return f.tone }
func (f *additionsTarget) AreasChange()       { f.changes++ }

func newAdditions(t *testing.T) (*liveClient, *additionsTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(additionsForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &additionsTarget{tone: "warning"}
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

// REQ: CTL-014
func TestBadgeUnitAndCollapsibleGroup(t *testing.T) {
	c, target := newAdditions(t)
	page := c.get("/")
	for _, want := range []string{
		`<p class="sf-note sf-badge sf-tone-warning" data-sf-node="Status">Otwarta</p>`,
		`<p class="sf-note sf-tone-warning"`,
		`class="sf-group sf-collapsible" data-sf-node="_3"><summary>Pomiar</summary>`, // collapsed: without open
		`<p class="sf-hint">Wypełnia laboratorium.</p>`,
		`<span class="sf-unit" id="sf-AddForm-Weight-unit">kg</span>`,
		`aria-describedby="sf-AddForm-Weight-unit"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// A meaning outside the list adds nothing to the page.
	target.tone = `x" onclick="alert(1)`
	if page = c.get("/"); !strings.Contains(page, `<p class="sf-note sf-badge" data-sf-node="Status">`) {
		t.Error("an unknown tone should be ignored")
	}
	for name, src := range map[string]string{
		"collapsed without collapsible": `<form name="F"><group caption="A" collapsed="true"/></form>`,
		"collapsible without a caption": `<form name="F"><group collapsible="true"/></form>`,
		"unknown tone":                  `<form name="F"><note tone="red">x</note></form>`,
		"time with a precision":         `<form name="F"><date name="D" as="time" precision="month"/></form>`,
		"multiple with a look":          `<form name="F"><choice name="C" multiple="true" as="radio"><item value="a"/></choice></form>`,
	} {
		if _, err := Parse(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// REQ: CTL-014
func TestDateWithTime(t *testing.T) {
	c, target := newAdditions(t)
	target.Taken.Value = time.Date(2026, 12, 15, 9, 30, 0, 0, time.Local)
	page := c.get("/")
	if !strings.Contains(page, `type="datetime-local" class="sf-input sf-date" value="2026-12-15T09:30"`) || !strings.Contains(page, `type="time"`) {
		t.Errorf("date and time fields are drawn wrong")
	}
	c.send("change", "Taken", map[string]any{"Taken": "2026-12-16T14:05", "Shift": "06:00"})
	if got := target.Taken.Value; !got.Equal(time.Date(2026, 12, 16, 14, 5, 0, 0, time.Local)) {
		t.Errorf("Taken = %v", got)
	}
	if got := target.Shift.Value; got.Hour() != 6 || got.Minute() != 0 || got.IsZero() {
		t.Errorf("Shift = %v", got)
	}
	c.send("change", "Taken", map[string]any{"Taken": "2026-12-16T14:05:59", "Shift": "bzdura"})
	if target.Taken.Value.Minute() != 5 || target.Shift.Value.Hour() != 6 {
		t.Errorf("seconds are dropped and nonsense is refused: %v %v", target.Taken.Value, target.Shift.Value)
	}
}

// REQ: CTL-014
func TestChoiceMultiple(t *testing.T) {
	c, target := newAdditions(t)
	target.Areas.Values = []string{"adm"} // the program may set a disabled item
	page := c.get("/")
	for _, want := range []string{
		`role="group" aria-labelledby="sf-AddForm-Areas-label"`,
		`type="checkbox" id="sf-AddForm-Areas-0" data-sf-value="Areas" data-sf-multi="" value="prd">`,
		`value="adm" checked disabled> Administracja <span class="sf-item-hint">brak uprawnień</span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// Order as in the list; an item outside the list is dropped; a disabled one stays as it was.
	c.send("change", "Areas", map[string]any{"Areas": "lab\nprd\nobca"})
	if !slices.Equal(target.Areas.Values, []string{"prd", "lab", "adm"}) || target.changes != 1 {
		t.Errorf("Values = %v, changes %d", target.Areas.Values, target.changes)
	}
	c.send("change", "Areas", map[string]any{"Areas": "lab\nprd"})
	if target.changes != 1 {
		t.Error("the same choice is not a change")
	}
	c.send("change", "Areas", map[string]any{"Areas": ""})
	if !slices.Equal(target.Areas.Values, []string{"adm"}) {
		t.Errorf("after clearing: %v", target.Areas.Values)
	}
}

// REQ: CTL-014
func TestSpinner(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F">
  <number name="A" as="spinner" step="0.5" min="0" max="10" decimals="1" value="2.5"/>
  <number name="B" as="spinner" readonly="true"/><number name="C"/>
  <grid name="T" editable="true" editing="always"><column field="H" type="number" as="spinner" step="0.25"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct {
		A, B, C Number
		T       Grid[struct{ H Decimal }]
	}{}
	target.T.Rows = make([]struct{ H Decimal }, 1)
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	html := rt.render().html
	for _, want := range []string{`value="2,5"`, `data-sf-step="0.5"`, `data-sf-step="1"`, `data-sf-step="0.25"`, `data-sf-point=","`,
		`role="spinbutton" aria-valuenow="2.5" aria-valuemin="0" aria-valuemax="10"`} {
		if !strings.Contains(html, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// Field A and a cell have arrows; a read-only field and a plain number do not.
	if got := strings.Count(html, `data-sf-spin="1"`); got != 2 {
		t.Errorf("%d fields have arrows, want 2", got)
	}
	for _, bad := range []string{`step="2"`, `as="spinner" step="0"`, `as="spinner" step="-1"`, `as="spinner" step="x"`, `as="wheel"`} {
		if _, err := Parse(strings.NewReader(`<form name="F"><number name="A" ` + bad + `/></form>`)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
