package sform

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Kontrolki z ADR 0056: termin na dacie, powiązania, obieg i różnice wersji.

func fixedClock(t *testing.T) {
	was := clock
	clock = func() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local) }
	t.Cleanup(func() { clock = was })
}

// REQ: CTL-060
func TestDue(t *testing.T) {
	fixedClock(t)
	form, err := Parse(strings.NewReader(`<form name="F"><date name="A" due="7"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	n := form.Root.Children[0]
	for _, c := range []struct{ value, en, pl, tone string }{
		{"", "", "", ""},
		{"2027-01-30", "due in 44 days", "za 44 dni", "neutral"},
		{"2026-12-24", "due in 7 days", "za 7 dni", "warning"},
		{"2026-12-18", "due tomorrow", "termin jutro", "warning"},
		{"2026-12-17", "due today", "termin dziś", "warning"},
		{"2026-12-16", "1 day overdue", "po terminie 1 dzień", "danger"},
		{"2026-12-05", "12 days overdue", "po terminie 12 dni", "danger"},
	} {
		en, tone := dueNote(n, c.value, locale{lang: "en"})
		pl, _ := dueNote(n, c.value, locale{lang: "pl"})
		if en != c.en || pl != c.pl || tone != c.tone {
			t.Errorf("%q: %q %q %q, want %q %q %q", c.value, en, pl, tone, c.en, c.pl, c.tone)
		}
	}
	for _, src := range []string{`<date name="A" as="time" due="7"/>`, `<date name="A" precision="month" due="7"/>`} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + src + `</form>`)); err == nil || !strings.Contains(err.Error(), CodeConflict) {
			t.Errorf("%s: want sform.conflict, got %v", src, err)
		}
	}
	html := renderOne(t, `<form name="F"><date name="A" value="2026-12-05" due="7"/></form>`)
	if !strings.Contains(html, `<span class="sf-due sf-tone-danger" id="sf-F-A-unit">12 days overdue</span>`) || !strings.Contains(html, `aria-describedby="sf-F-A-unit"`) {
		t.Errorf("the page does not show the due date: %s", html)
	}
}

// REQ: CTL-060
func TestDueColumn(t *testing.T) {
	fixedClock(t)
	form, err := Parse(strings.NewReader(`<form name="F"><grid name="G"><column field="Next" type="date" due="7"/><column field="Plain" type="date"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := Preview{}.Run(form)
	if err != nil {
		t.Fatal(err)
	}
	html := rt.render().html
	// Podgląd zaczyna kolumnę terminów 4 dni wstecz, co 3 dni: 13.12 po terminie, 19.12 za 2 dni.
	for _, want := range []string{`<span class="sf-due sf-tone-danger">4 days overdue</span>`, `<span class="sf-due sf-tone-warning">due in 2 days</span>`} {
		if !strings.Contains(html, want) {
			t.Errorf("the grid lacks %s", want)
		}
	}
	if strings.Count(html, `class="sf-due`) != strings.Count(html, "<tr")-1 {
		t.Errorf("a column without due shows a due date, or a row lacks one")
	}
}

func renderOne(t *testing.T, src string) string {
	t.Helper()
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := form.HTML(&b, &Values{}); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

type qmsTarget struct {
	Related       Links
	Flow          Lifecycle
	Changes       Diff
	opened, added []int
	moved         []string
}

func (q *qmsTarget) OpenRelated() { q.opened = append(q.opened, q.Related.Chosen) }
func (q *qmsTarget) AddRelated()  { q.added = append(q.added, 1) }
func (q *qmsTarget) Move() {
	q.moved = append(q.moved, q.Flow.Chosen)
	q.Flow.State = map[string]string{"approve": "doing", "return": "draft"}[q.Flow.Chosen]
	q.Flow.Moves = nil
}

const qmsForm = `<form name="F">
  <links name="Related" caption="Powiązane" onopen="OpenRelated" onadd="AddRelated"/>
  <lifecycle name="Flow" onmove="Move">
    <item value="draft" caption="Projekt"/><item value="review" caption="Do zatwierdzenia"/><item value="doing" caption="W realizacji"/>
  </lifecycle>
  <diff name="Changes" as="split"/>
</form>`

// REQ: CTL-061
func TestLinks(t *testing.T) {
	q := &qmsTarget{Related: Links{Items: []Link{{Kind: "Przyczyna", Number: "NC-1", Title: "Pęknięcie", State: "Zamknięta", Tone: "success"}, {Kind: "Zmiana", Number: "CHG-2"}}}}
	c := bindLive(t, qmsForm, q)
	c.arg = "open:1"
	c.send("element", "Related", nil)
	c.arg = "open:7" // poza listą: nic
	c.send("element", "Related", nil)
	c.arg = "add"
	c.send("element", "Related", nil)
	if len(q.opened) != 1 || q.opened[0] != 1 || len(q.added) != 1 {
		t.Errorf("opened %v, added %v", q.opened, q.added)
	}
	q.Related.Items = nil
	c.arg = "add"
	resp := c.send("element", "Related", nil)
	if html := patchOf(resp, "Related"); !strings.Contains(html, "Brak powiązanych zapisów") || !strings.Contains(html, "Dodaj powiązanie") {
		t.Errorf("an empty list: %s", html)
	}
}

// REQ: CTL-062
func TestLifecycle(t *testing.T) {
	q := &qmsTarget{Flow: Lifecycle{State: "review", Moves: []Move{{Value: "approve", Caption: "Zatwierdź", Tone: "success"}, {Value: "return", Caption: "Zwróć"}}}}
	c := bindLive(t, qmsForm, q)
	c.arg = "move:close" // przejścia, którego program nie dopuszcza, nie ma
	c.send("element", "Flow", nil)
	if len(q.moved) != 0 {
		t.Fatalf("a move the program did not allow: %v", q.moved)
	}
	c.arg = "move:approve"
	resp := c.send("element", "Flow", nil)
	if len(q.moved) != 1 || q.moved[0] != "approve" || q.Flow.State != "doing" {
		t.Fatalf("moved %v, state %q", q.moved, q.Flow.State)
	}
	html := patchOf(resp, "Flow")
	if !strings.Contains(html, `<li class="sf-stage sf-stage-now" aria-current="step"><span class="sf-stage-name">W realizacji</span>`) || strings.Contains(html, "sf-moves") {
		t.Errorf("the page does not follow the program: %s", html)
	}
	c.arg = "move:approve" // przejście już niedostępne
	c.send("element", "Flow", nil)
	if len(q.moved) != 1 {
		t.Error("a move that is no longer allowed was taken")
	}
}

// REQ: CTL-063
func TestDiff(t *testing.T) {
	show := func(ops []diffOp) string {
		var b strings.Builder
		for _, op := range ops {
			switch op.kind {
			case 0:
				b.WriteString(op.text)
			case -1:
				b.WriteString("[-" + op.text + "-]")
			default:
				b.WriteString("{+" + op.text + "+}")
			}
		}
		return b.String()
	}
	for _, c := range []struct{ old, new, want string }{
		{"raz na zmianę", "co dwie godziny", "[-raz na zmianę-]{+co dwie godziny+}"},
		{"Próbkę pobiera kontroler.", "Próbkę pobiera operator.", "Próbkę pobiera [-kontroler-]{+operator+}."},
		{"a b c", "a c", "a [-b -]c"},
		{"", "nowy", "{+nowy+}"},
		{"ten sam", "ten sam", "ten sam"},
	} {
		if got := show(textDiffOps(c.old, c.new)); got != c.want {
			t.Errorf("%q → %q: %s, want %s", c.old, c.new, got, c.want)
		}
	}
	// Bardzo długie teksty: wiersz po wierszu, bez zjadania pamięci.
	long := strings.Repeat("słowo ", 3000)
	if ops := textDiffOps(long+"\n", long+"\nkoniec"); show(ops) != long+"\n{+koniec+}" {
		t.Errorf("long text: %d ops", len(ops))
	}
	q := &qmsTarget{Changes: Diff{Old: "raz na zmianę", New: "co dwie godziny"}}
	c := bindLive(t, qmsForm, q)
	q.Changes.New = "raz na dobę"
	resp := c.send("element", "Related", nil)
	html := patchOf(resp, "Changes")
	if !strings.Contains(html, `<div class="sf-diff-text">raz na <del>zmianę</del></div>`) ||
		!strings.Contains(html, `<ins>dobę</ins>`) {
		t.Errorf("split view: %s", html)
	}
}

type measureTarget struct {
	Parts   Measurements
	Save    Button
	saved   int
	changed int
}

func (m *measureTarget) SaveClick() { m.saved++ }
func (m *measureTarget) Measured()  { m.changed++ }

func decp(s string) *Decimal { d, _ := ParseDecimal(s); return &d }

func measured(results map[string]string) map[string]any {
	text, _ := json.Marshal(results)
	return map[string]any{"Parts": string(text)}
}

// REQ: CTL-064
func TestMeasurements(t *testing.T) {
	pl := locale{lang: "pl"}
	for _, c := range []struct {
		m       Measurement
		req, vd string
	}{
		{Measurement{Nominal: decp("25.00"), Lower: decp("24.95"), Upper: decp("25.05"), Unit: "mm", Result: decp("25.05")}, "25,00 ± 0,05 mm", "ok"},
		{Measurement{Nominal: decp("6.00"), Lower: decp("6.00"), Upper: decp("6.10"), Result: decp("5.99")}, "6,00 (6,00 … 6,10)", "low"},
		{Measurement{Lower: decp("58"), Unit: "HRC"}, "≥ 58 HRC", ""},
		{Measurement{Upper: decp("40"), Unit: "g", Result: decp("40.01")}, "≤ 40 g", "high"},
		{Measurement{Lower: decp("1"), Upper: decp("2")}, "1 … 2", ""},
	} {
		if got := requirement(c.m, pl, &unicodeGlyphs); got != c.req || c.m.Verdict() != c.vd {
			t.Errorf("%+v: %q %q, want %q %q", c.m, got, c.m.Verdict(), c.req, c.vd)
		}
	}
	if got := requirement(Measurement{Lower: decp("58")}, pl, &asciiGlyphs); got != ">= 58" {
		t.Errorf("ASCII: %q", got)
	}

	q := &measureTarget{Parts: Measurements{Rows: []Measurement{
		{Feature: "Długość", Lower: decp("24.95"), Upper: decp("25.05"), Unit: "mm"},
		{Feature: "Masa", Upper: decp("40"), Unit: "g"},
	}}}
	c := bindLive(t, `<form name="F">
  <measurements name="Parts" caption="Pomiary" decimals="2" required="true" onchange="Measured"/>
  <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
</form>`, q)
	resp := c.send("change", "Parts", measured(map[string]string{"Długość": "25,10", "Obca": "1"}))
	if r := q.Parts.Rows[0].Result; r == nil || r.String() != "25.10" || q.changed != 1 {
		t.Fatalf("result %v, changed %d", r, q.changed)
	}
	html := patchOf(resp, "Parts")
	for _, want := range []string{`<tr class="sf-measure-out">`, `Powyżej górnej granicy`, `value="25,10"`, "Zmierzono: 1 / 2 · poza granicami: 1"} {
		if !strings.Contains(html, want) {
			t.Errorf("the page lacks %s: %s", want, html)
		}
	}
	c.send("change", "Parts", measured(map[string]string{"Długość": "25,10", "Masa": "abc"}))
	if q.Parts.Rows[1].Result != nil || q.Parts.Error != "Wyniki, które nie są liczbą: 1." {
		t.Errorf("a result that is not a number: %v, %q", q.Parts.Rows[1].Result, q.Parts.Error)
	}
	c.send("click", "Save", measured(map[string]string{"Długość": "25,10", "Masa": ""}))
	if q.saved != 0 || q.Parts.Error != "Cechy bez wyniku: 1." {
		t.Errorf("saved %d without a result, error %q", q.saved, q.Parts.Error)
	}
	c.send("click", "Save", measured(map[string]string{"Długość": "25,10", "Masa": "38,5"}))
	if q.saved != 1 || q.Parts.Out() != 1 {
		t.Errorf("a result outside the limits blocks saving: saved %d, out %d, error %q", q.saved, q.Parts.Out(), q.Parts.Error)
	}
}
