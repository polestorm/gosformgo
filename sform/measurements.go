package sform

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Element <measurements>: tabela pomiarów z granicami (ADR 0056 pkt 3). Cechy, wartości nominalne, granice
// i jednostki daje program; użytkownik wpisuje wynik, a biblioteka ocenia go sama: w granicach albo poza nimi,
// z tonem przy wierszu. Ocena liczy się na serwerze przy każdej zmianie, więc reguła jest w jednym miejscu.
// Wynik poza granicami nie jest błędem pola: to zapis niezgodności, który program może podjąć.

//go:embed assets/measurements.css
var measurementsCSS string

// Measurements is the program side of <measurements>: one row for each characteristic to be measured. The
// program fills in everything except Result; the user enters Result. Rows are matched by Feature, which must
// be unique within the element.
type Measurements struct {
	Rows []Measurement
	Control
	raw map[string]string // wpisany tekst, który nie jest liczbą, według cechy
}

// Measurement is one characteristic: what is measured, the nominal value and the limits, each optional, and
// the result the user entered (nil while it is not measured).
type Measurement struct {
	Feature string
	Nominal *Decimal
	Lower   *Decimal
	Upper   *Decimal
	Unit    string
	Result  *Decimal
}

// Verdict says whether the result is within the limits: "" while there is no result, "ok", "low" or "high".
func (m Measurement) Verdict() string {
	switch {
	case m.Result == nil:
		return ""
	case m.Lower != nil && m.Result.Cmp(*m.Lower) < 0:
		return "low"
	case m.Upper != nil && m.Result.Cmp(*m.Upper) > 0:
		return "high"
	}
	return "ok"
}

// Out counts the results outside the limits.
func (m *Measurements) Out() int {
	out := 0
	for _, r := range m.Rows {
		if v := r.Verdict(); v == "low" || v == "high" {
			out++
		}
	}
	return out
}

func init() {
	register("measurements", &element{
		doc: "A table of measurements with limits from the program; the library rates every result as within or out of limits.",
		docs: map[string]string{
			"decimals": "The number of digits after the decimal point of the results.",
		},
		domain: "qms",
		attrs:  attrs(valueControl, map[string]attrSpec{"decimals": intLit}),
		flow:   true, control: true, leaf: true, noCell: true,
		goType: reflect.TypeFor[Measurements](),
		bind:   func(field any) *binding { p := field.(*Measurements); return &binding{ctl: &p.Control, ext: p} },
		preview: func(*previewer, *Node) any {
			d := func(s string) *Decimal { v, _ := ParseDecimal(s); return &v }
			return &Measurements{Rows: []Measurement{
				{Feature: "Length", Nominal: d("25.00"), Lower: d("24.95"), Upper: d("25.05"), Unit: "mm", Result: d("25.02")},
				{Feature: "Width", Nominal: d("12.00"), Lower: d("11.95"), Upper: d("12.05"), Unit: "mm", Result: d("12.08")},
				{Feature: "Hole", Nominal: d("6.00"), Lower: d("6.00"), Upper: d("6.10"), Unit: "mm"},
				{Feature: "Hardness", Lower: d("58"), Unit: "HRC"},
				{Feature: "Mass", Upper: d("40"), Unit: "g", Result: d("38.5")},
			}}
		},
		accept: acceptMeasurements,
		problem: func(rt *Runtime, n *Node, _ string) string {
			b := rt.bound[n.Key]
			return measureProblem(rt, n, b.ext.(*Measurements), b.ctl.owns())
		},
		empty: func(*binding) bool { return false },
		complete: func(rt *Runtime, n *Node, b *binding) bool {
			msg := measureProblem(rt, n, b.ext.(*Measurements), true)
			b.ctl.setOwn(msg)
			return msg == ""
		},
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			var values, texts []string
			for _, m := range b.ext.(*Measurements).Rows {
				if m.Result == nil {
					continue
				}
				shown := showNumber(*m.Result, n, rt.locale())
				values = append(values, fmt.Sprintf("%q", []string{m.Feature, m.Result.String()}))
				texts = append(texts, strings.TrimSpace(m.Feature+" "+shown+" "+m.Unit))
			}
			return SnapshotField{strings.Join(values, "\n"), strings.Join(texts, "\n")}, true
		},
		input: inputMeasurements, drawTextInput: textMeasurements,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   measurementsCSS,
	})
}

func measurementsOf(st state, n *Node) *Measurements {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Measurements)
	}
	return &Measurements{}
}

// measureProblem: wpisy, które nie są liczbą, zawsze; brakujące wyniki przy required, gdy wytknął je przycisk
// domyślny (missing), jak w liście kontrolnej.
func measureProblem(rt *Runtime, n *Node, m *Measurements, missing bool) string {
	bad, open := 0, 0
	for _, r := range m.Rows {
		switch {
		case m.raw[r.Feature] != "":
			bad++
		case r.Result == nil:
			open++
		}
	}
	var out []string
	if bad > 0 {
		out = append(out, fmt.Sprintf(rt.locale().msg("measure-bad"), bad))
	}
	if missing && open > 0 && n.attrs["required"].Raw == "true" {
		out = append(out, fmt.Sprintf(rt.locale().msg("measure-missing"), open))
	}
	return strings.Join(out, " ")
}

// acceptMeasurements przyjmuje wyniki ze strony: {"cecha": "wpisany tekst"}. Cechy spoza listy nie przechodzą;
// pusty tekst kasuje wynik, tekst, który nie jest liczbą, zostaje do poprawienia.
func acceptMeasurements(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	raw, ok := values[n.Key].(string)
	var sent map[string]string
	if !ok || !seen.editable[n.Key] || json.Unmarshal([]byte(raw), &sent) != nil {
		return nil
	}
	m, loc, changed := b.ext.(*Measurements), rt.locale(), false
	for i := range m.Rows {
		r := &m.Rows[i]
		text, ok := sent[r.Feature]
		if !ok || text == measureText(m, *r, n, loc) {
			continue
		}
		changed = true
		if m.raw == nil {
			m.raw = map[string]string{}
		}
		delete(m.raw, r.Feature)
		switch d, ok := readNumber(text, n, loc); {
		case strings.TrimSpace(text) == "":
			r.Result = nil
		case ok:
			r.Result = &d
		default:
			r.Result, m.raw[r.Feature] = nil, text
		}
	}
	if !changed {
		return nil
	}
	touched[n.Key] = true
	if n.Key != rt.typing {
		rt.force[n.Key] = true // ocena i licznik zależą od wyniku, a strona ich sama nie liczy
	}
	return []change{{n: n, row: -1}}
}

// measureText to tekst w polu wyniku: wpis do poprawienia albo wynik w zapisie języka okna.
func measureText(m *Measurements, r Measurement, n *Node, loc locale) string {
	if text := m.raw[r.Feature]; text != "" {
		return text
	}
	if r.Result == nil {
		return ""
	}
	return showNumber(*r.Result, n, loc)
}

// requirement opisuje wymaganie: „25,00 ± 0,05 mm”, „6,00 (6,00 … 6,10) mm”, „≥ 58 HRC”, „≤ 40 g”; w tekście ASCII
// znaki z zestawu odbiorcy (+/-, >=, <=, ..).
func requirement(r Measurement, loc locale, g *glyphs) string {
	num := func(d *Decimal) string { return writeNumber(d.String(), nil, loc) }
	var s string
	switch {
	case r.Lower != nil && r.Upper != nil && r.Nominal != nil &&
		r.Upper.Sub(*r.Nominal).Cmp(r.Nominal.Sub(*r.Lower)) == 0 && r.Upper.Cmp(*r.Nominal) > 0:
		s = num(r.Nominal) + " " + g.pm + " " + num(new(r.Upper.Sub(*r.Nominal)))
	case r.Lower != nil && r.Upper != nil && r.Nominal != nil:
		s = num(r.Nominal) + " (" + num(r.Lower) + " " + g.upTo + " " + num(r.Upper) + ")"
	case r.Lower != nil && r.Upper != nil:
		s = num(r.Lower) + " " + g.upTo + " " + num(r.Upper)
	case r.Lower != nil:
		s = g.ge + " " + num(r.Lower)
	case r.Upper != nil:
		s = g.le + " " + num(r.Upper)
	case r.Nominal != nil:
		s = num(r.Nominal)
	}
	if s != "" && r.Unit != "" {
		s += " " + r.Unit
	}
	return s
}

// verdictOf daje napis i ton oceny wiersza.
func verdictOf(m *Measurements, r Measurement, loc locale) (string, string) {
	if m.raw[r.Feature] != "" {
		return loc.msg("bad-number"), "danger"
	}
	switch r.Verdict() {
	case "ok":
		return loc.msg("measure-ok"), "success"
	case "low":
		return loc.msg("measure-low"), "danger"
	case "high":
		return loc.msg("measure-high"), "danger"
	}
	return "", ""
}

// measureCount: „Zmierzono 3 / 5”, a gdy coś jest poza granicami, także ile.
func measureCount(m *Measurements, loc locale, g *glyphs) string {
	done := 0
	for _, r := range m.Rows {
		if r.Result != nil {
			done++
		}
	}
	s := loc.msg("measured") + ": " + strconv.Itoa(done) + " / " + strconv.Itoa(len(m.Rows))
	if out := m.Out(); out > 0 {
		s += g.sep + loc.msg("measure-out") + ": " + strconv.Itoa(out)
	}
	return s
}

func inputMeasurements(r *renderer, ct control) {
	n, loc := ct.n, r.st.loc()
	m := measurementsOf(r.st, n)
	usable := ct.enabled && !ct.readonly
	r.snap.clickable[n.Key] = usable
	sent := map[string]string{}
	for _, row := range m.Rows {
		sent[row.Feature] = measureText(m, row, n, loc)
	}
	text, _ := json.Marshal(sent)
	r.tag("div", a("class", "sf-measurements"), a("id", ct.id), a("role", "group"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), a("data-sf-text", string(text)), a("data-sf-collect", ""))
	r.b.WriteString("\n")
	r.tag("table")
	r.tag("thead")
	r.b.WriteString("<tr>")
	for _, h := range []string{"measure-feature", "measure-required", "measure-result", "measure-verdict"} {
		r.b.WriteString("<th>")
		r.esc(loc.msg(h))
		r.b.WriteString("</th>")
	}
	r.b.WriteString("</tr>")
	r.end("thead")
	r.tag("tbody")
	for i, row := range m.Rows {
		id := ct.id + "-" + strconv.Itoa(i)
		note, tone := verdictOf(m, row, loc)
		class := ""
		if tone == "danger" {
			class = "sf-measure-out"
		}
		r.tag("tr", opt("class", class))
		r.tag("th", a("scope", "row"), a("id", id+"-f"))
		r.esc(row.Feature)
		r.b.WriteString("</th><td>")
		r.esc(requirement(row, loc, &unicodeGlyphs))
		r.b.WriteString("</td><td class=\"sf-measure-value\">")
		r.tag("input", a("class", "sf-input sf-num"), a("id", id), a("inputmode", "decimal"), a("autocomplete", "off"),
			a("value", measureText(m, row, n, loc)), a("data-sf-part", row.Feature), when(ct.named, a("data-sf-value", ct.key)),
			a("aria-labelledby", id+"-f"), when(note != "", a("aria-describedby", id+"-v")), on("disabled", !ct.enabled), on("readonly", ct.readonly),
			when(m.raw[row.Feature] != "", a("aria-invalid", "true")), opt("data-update", r.lit(n, "update")))
		if row.Unit != "" {
			r.b.WriteString(`<span class="sf-unit">`)
			r.esc(row.Unit)
			r.b.WriteString("</span>")
		}
		r.b.WriteString("</td><td>")
		if note != "" {
			r.b.WriteString(`<span class="sf-verdict sf-tone-` + tone + `" id="` + id + `-v">`)
			r.esc(note)
			r.b.WriteString("</span>")
		}
		r.b.WriteString("</td></tr>\n")
	}
	r.end("tbody")
	r.end("table")
	r.tag("div", a("class", "sf-measure-count"))
	r.esc(measureCount(m, loc, &unicodeGlyphs))
	r.end("div")
	r.end("div")
}

// textMeasurements: tabela jak na stronie, wynik z jednostką, pod nią licznik.
func textMeasurements(t *texter, ct control, w int, _ textCtx) block {
	n, loc := ct.n, t.st.loc()
	m := measurementsOf(t.st, n)
	head := []string{t.msg("measure-feature"), t.msg("measure-required"), t.msg("measure-result"), t.msg("measure-verdict")}
	rows := make([][]string, len(m.Rows))
	for i, row := range m.Rows {
		value := measureText(m, row, n, loc)
		if value != "" && row.Unit != "" {
			value += " " + row.Unit
		}
		note, _ := verdictOf(m, row, loc)
		rows[i] = []string{row.Feature, requirement(row, loc, t.g), value, note}
	}
	out := t.tabulate(head, rows, []cellAlign{alignLeft, alignLeft, alignRight, alignLeft}, "", w, func(i, j, width int) string {
		return t.fitAt(n, m.Rows[i].Feature, rows[i][j], width)
	})
	return append(out, t.cut(measureCount(m, loc, t.g), w))
}
