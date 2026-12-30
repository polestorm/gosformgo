package sform

import (
	"encoding/json"
	"strings"
	"testing"
)

// The notation of a number follows from its meaning and from the window's language.
// REQ: CTL-025
func TestNumberMeaning(t *testing.T) {
	for _, tc := range []struct{ attrs, lang, value, want string }{
		{`format="money"`, "pl", "156786.5", "156 786,50"}, {`format="money"`, "pl", "-1234567", "-1 234 567,00"},
		{`format="money"`, "pl", "999", "999,00"}, {`format="money"`, "en", "1234.5", "1,234.50"}, {`format="money"`, "de", "1234.5", "1.234,50"},
		{`format="money" decimals="4"`, "pl", "1234.5", "1 234,5000"}, {`format="money" decimals="0"`, "pl", "1234.5", "1 235"},
		{`format="quantity"`, "pl", "12000", "12 000"}, {`format="quantity" decimals="3"`, "pl", "12.500", "12,5"}, {`format="quantity" decimals="3"`, "pl", "100", "100"},
		{``, "pl", "10452", "10452"}, {`decimals="2"`, "pl", "10452", "10452,00"},
	} {
		form, err := Parse(strings.NewReader(`<form name="F"><number name="N" ` + tc.attrs + `/></form>`))
		if err != nil {
			t.Fatal(err)
		}
		d, _ := ParseDecimal(tc.value)
		n, loc := form.byKey["N"], locale{lang: tc.lang}
		got := showNumber(d, n, loc)
		if strings.ReplaceAll(got, "\u00a0", " ") != tc.want || strings.Contains(got, " ") {
			t.Errorf("%s %s %s: %q, want %q", tc.attrs, tc.lang, tc.value, got, tc.want)
		}
		back, err := loc.decimal(got)
		if want, _ := ParseDecimal(d.String()); err != nil || (tc.attrs != `format="money" decimals="0"` && back.Cmp(want) != 0) {
			t.Errorf("%q does not read back: %v, %v", got, back, err)
		}
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><number name="N" format="grouped"/></form>`)); err == nil {
		t.Error("format takes a meaning, not a look")
	}
}

// REQ: CTL-025
func TestNumbersAreReadInTheLanguageOfTheWindow(t *testing.T) {
	for _, tc := range []struct{ lang, text, want string }{
		{"pl", "1 234,50", "1234.50"}, {"pl", "1234.50", "1234.50"}, {"pl", "1,234", "1.234"}, {"pl", "1\u00a0234", "1234"}, {"pl", "1.234,50", ""},
		{"en", "1,234.50", "1234.50"}, {"en", "1,234", "1234"}, {"en", "-12,345,678", "-12345678"}, {"en", "1,5", "1.5"}, {"en", "1234.5", "1234.5"}, {"en", "1,23.4", ""}, {"en", "1,234.5.6", ""},
		{"de", "1.234,50", "1234.50"}, {"de", "1.234", "1234"}, {"de", "12.5", "12.5"}, {"de", "1.234.567", "1234567"},
		{"fr", "1\u202f234,5", "1234.5"}, {"", "1.234", "1.234"}, {"en", "", ""}, {"en", ",", ""},
	} {
		d, err := locale{lang: tc.lang}.decimal(tc.text)
		if (err != nil) != (tc.want == "") || (err == nil && d.String() != tc.want) {
			t.Errorf("%s %q: %v %v, want %q", tc.lang, tc.text, d, err, tc.want)
		}
	}
}

type moneyRow struct {
	Net, Count Decimal
}

type moneyTarget struct {
	Total Number
	Rows  Grid[moneyRow]
}

// The same notation in a field, a cell, a sum, an average, a filter and a message.
// REQ: CTL-025
func TestMoneyLooksTheSameEverywhere(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><number name="Total" format="money" max="5000"/>
<grid name="Rows" filterable="true">
  <column field="Net" type="number" format="money" summary="sum"/>
  <column field="Count" type="number" format="quantity" summary="avg"/>
</grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &moneyTarget{}
	f.Rows.Rows = []moneyRow{{NewDecimal(120, 0), NewDecimal(12000, 0)}, {NewDecimal(1234567, 2), NewDecimal(2000, 0)}}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	f.Total.Value = NewDecimal(1234, 0)
	filterEvent(rt, form.byKey["Rows"], &f.Rows, `{"field":"Net","op":"ge","value":"1 00"}`)
	html := strings.ReplaceAll(rt.render().html, "\u00a0", " ")
	for _, want := range []string{`value="1 234,00"`, ">120,00<", ">12 345,67<", ">12 465,67<", ">12 000<", "</span> 7 000<"} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in:\n%s", want, html)
		}
	}
	f.Rows.SetFilter("Net", FilterGreaterEq, NewDecimal(1000, 0))
	if html = strings.ReplaceAll(rt.render().html, "\u00a0", " "); !strings.Contains(html, `value="1 000"`) || strings.Contains(html, ">120,00<") {
		t.Errorf("the filter:\n%s", html)
	}
	f.Total.Value = NewDecimal(6000, 0)
	if got := strings.ReplaceAll(rt.problem(form.byKey["Total"], rt.bound["Total"]), "\u00a0", " "); got != "Najwyżej 5 000" {
		t.Errorf("the limit: %q", got)
	}
}

// A remembered filter does not depend on the language it was typed in.
// REQ: CTL-025
func TestStoredFilterSurvivesALanguageChange(t *testing.T) {
	form, _ := Parse(strings.NewReader(`<form name="F"><number name="Total"/><grid name="Rows" filterable="true"><column field="Net" type="number" format="money"/></grid></form>`))
	f := &moneyTarget{}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	n, b := form.byKey["Rows"], rt.bound["Rows"]
	for _, lang := range []string{"pl", "en", "de"} {
		rt.Lang = "de"
		f.Rows.SetFilter("Net", FilterGreaterEq, NewDecimal(1234, 3))
		_, view := keepGrid(rt, n, b)
		data, _ := json.Marshal(view)
		f.Rows.ClearFilter("Net")
		rt.Lang = lang
		restoreGrid(rt, n, b, nil, data)
		if got := f.Rows.Filters(); len(got) != 1 || got[0].Value.(Decimal).String() != "1.234" {
			t.Errorf("%s: %+v", lang, got)
		}
	}
}

// A numeric column holds the whole amount also when the fields are visible all the time.
// REQ: CTL-025
func TestAmountIsNotCutInAnAlwaysEditedGrid(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><number name="Total"/><grid name="Rows" editable="true" editing="always"><column field="Net" type="number" format="money"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &moneyTarget{}
	f.Rows.Rows = []moneyRow{{Net: NewDecimal(1543200000, 2)}}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	want := "<span class=\"sf-cell-size sf-num\" aria-hidden=\"true\">15 432 000,00</span>"
	if html := rt.render().html; !strings.Contains(html, want) {
		t.Errorf("no %s in:\n%s", want, html)
	}
}

// A program result longer than the field's places is rounded in the field itself before drawing; a field without
// places keeps all digits.
// REQ: CTL-077
func TestProgramResultIsRoundedToTheFieldPlaces(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><number name="Amount" format="money"/><number name="Rate" decimals="4"/><number name="Exact"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &struct{ Amount, Rate, Exact Number }{}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	quo := NewDecimal(10000000000, 0).Quo(NewDecimal(7, 0), 10, HalfAway)
	f.Amount.Value, f.Rate.Value, f.Exact.Value = quo, quo, quo
	rt.render()
	for name, got := range map[string]Decimal{"Amount": f.Amount.Value, "Rate": f.Rate.Value} {
		want := map[string]string{"Amount": "1428571428.57", "Rate": "1428571428.5714"}[name]
		if got.String() != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	if f.Exact.Value.String() != "1428571428.5714285714" {
		t.Errorf("Exact = %s", f.Exact.Value)
	}
}
