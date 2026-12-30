package sform

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type chartRow struct {
	Month    string
	Received int
	Closed   Decimal
}

type sampleRow struct {
	Sample string
	Value  Decimal
}

type chartTarget struct {
	Complaints Chart[chartRow]
	Diameter   Chart[sampleRow]
	upper      Decimal
}

func (f *chartTarget) Upper() Decimal { return f.upper }

const chartXML = `<form name="ChartForm">
  <chart name="Complaints" caption="Reklamacje">
    <column field="Month" caption="Miesiąc"/><column field="Received" caption="Przyjęte"/><column field="Closed"/>
  </chart>
  <chart name="Diameter" kind="control" center="25.00" lower="24.95" upper="{Upper}">
    <column field="Sample"/><column field="Value" decimals="3"/>
  </chart>
</form>`

func chartDec(s string) Decimal {
	d, err := ParseDecimal(s)
	if err != nil {
		panic(err)
	}
	return d
}

// REQ: CTL-069
func TestChartShowsTable(t *testing.T) {
	form, err := Parse(strings.NewReader(chartXML))
	if err != nil {
		t.Fatal(err)
	}
	target := &chartTarget{upper: chartDec("25.05")}
	target.Complaints.Rows = []chartRow{{"2026-11", 8, chartDec("10")}, {"2026-12", 6, chartDec("7")}}
	target.Diameter.Rows = []sampleRow{{"1", chartDec("25.012")}, {"2", chartDec("25.063")}, {"3", chartDec("24.941")}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	page := rt.render().html
	for _, want := range []string{
		`<div class="sf-chart sf-chart-bars"`, `<div class="sf-chart sf-chart-control"`, `>Reklamacje</div>`,
		"<th scope=\"col\">Miesiąc</th>\n<th scope=\"col\" class=\"sf-chart-value\">Przyjęte</th>\n<th scope=\"col\" class=\"sf-chart-value\">Closed</th>",
		"<th scope=\"row\">2026-12</th>\n<td class=\"sf-chart-value\">6</td>\n<td class=\"sf-chart-value\">7</td>",
		`<td class="sf-chart-value">25,012</td>`,
		`<td class="sf-chart-value sf-chart-out">25,063<span class="sf-hidden-text"> (poza granicami)</span></td>`,
		`<td class="sf-chart-value sf-chart-out">24,941`,
		`Granica dolna: 24,950, Linia środkowa: 25,000, Granica górna: 25,050`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// A limit from the program changes the assessment of the points.
	target.upper = chartDec("25.10")
	if page = rt.render().html; strings.Contains(page, "25,063<span") {
		t.Error("a point inside the new limit is still marked")
	}
	text := rt.text(TextOptions{Width: 60})
	for _, want := range []string{"| 2026-12 |        6 |      7 |", "24,941*", "górna: 25,100"} {
		if !strings.Contains(text, want) {
			t.Errorf("the text lacks %q:\n%s", want, text)
		}
	}
}

// REQ: CTL-069
func TestChartData(t *testing.T) {
	form, err := Parse(strings.NewReader(chartXML))
	if err != nil {
		t.Fatal(err)
	}
	target := &chartTarget{}
	target.Complaints.Rows = []chartRow{{"2026-11", 8, chartDec("10")}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := rt.Data().WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	want := `<value name="Complaints">
    <row><field name="Month">2026-11</field><field name="Received">8</field><field name="Closed">10</field></row>
  </value>`
	if !strings.Contains(b.String(), want) {
		t.Fatalf("data:\n%s", b.String())
	}
	d, err := ReadData(strings.NewReader(`<data xmlns="urn:polestorm:sform:data" form="ChartForm">
  <value name="Diameter"><row><field name="Sample">7</field><field name="Value">24.941</field></row></value>
</data>`))
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.loadData(d); err != nil {
		t.Fatal(err)
	}
	if len(target.Diameter.Rows) != 1 || target.Diameter.Rows[0].Value.String() != "24.941" {
		t.Errorf("rows from the data: %+v", target.Diameter.Rows)
	}
	bad, err := ReadData(strings.NewReader(`<data xmlns="urn:polestorm:sform:data" form="ChartForm">
  <value name="Diameter"><row><field name="Sample">7</field><field name="Value">dużo</field></row></value>
</data>`))
	if err != nil {
		t.Fatal(err)
	}
	var errs Errors
	if err := rt.loadData(bad); !errors.As(err, &errs) || errs[0].Code != CodeDataValue {
		t.Errorf("a series value that is not a number: %v", err)
	}
}

// REQ: CTL-069
func TestChartChecks(t *testing.T) {
	for _, c := range []struct{ xml, code string }{
		{`<chart name="C"><column field="A"/></chart>`, CodeMissingAttribute},
		{`<chart name="C" center="1"><column field="A"/><column field="B"/></chart>`, CodeConflict},
		{`<chart name="C" kind="control"><column field="A"/><column field="B"/><column field="D"/></chart>`, CodeConflict},
		{`<chart name="C"><column field="A"/><column field="B" summary="sum"/></chart>`, CodeUnknownAttribute},
		{`<chart name="C" kind="pie"><column field="A"/><column field="B"/></chart>`, CodeBadValue},
		{`<chart name="C" kind="control" lower="low"><column field="A"/><column field="B"/></chart>`, CodeBadValue},
		{`<chart name="C"><column field="A"/><column field="B" type="edit"/></chart>`, CodeUnknownAttribute},
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + c.xml + `</form>`))
		var errs Errors
		if !errors.As(err, &errs) || !hasCode(errs, c.code) {
			t.Errorf("%s: want %s, got %v", c.xml, c.code, err)
		}
	}
	// A series that is not a number does not bind to the program.
	form, err := Parse(strings.NewReader(`<form name="F"><chart name="C"><column field="A"/><column field="B"/></chart></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type textRow struct{ A, B string }
	if _, err := Bind(form, &struct{ C Chart[textRow] }{}); err == nil || !strings.Contains(err.Error(), "B (number)") {
		t.Errorf("a text series: %v", err)
	}
	if got, _ := form.Contract.Skeleton("app"); !strings.Contains(got, "C sform.Chart[FCRow]") || !strings.Contains(got, "\tB sform.Decimal\n") {
		t.Errorf("skeleton:\n%s", got)
	}
}

func hasCode(errs Errors, code string) bool {
	for _, e := range errs {
		if e.Code == code {
			return true
		}
	}
	return false
}
