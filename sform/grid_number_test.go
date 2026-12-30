package sform

import (
	"strings"
	"testing"
)

// REQ: CTL-052
// TestColumnShowsNumber: a column without type takes format and decimals like <number>: an amount always has two
// decimal places and a thousands separator, decimals gives the number of places, also in the sum. Such a column
// needs a number in a Go program and in a program without a struct; another value of format is a file error.
func TestColumnShowsNumber(t *testing.T) {
	const src = `<form name="F"><grid name="T">
  <column field="Name" caption="Nazwa"/>
  <column field="Net" caption="Netto" format="money" summary="sum"/>
  <column field="Stock" caption="Stan" decimals="1"/>
</grid></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		Name  string
		Net   Decimal
		Stock int
	}
	target := &struct{ T Grid[row] }{}
	net, _ := ParseDecimal("1234.5")
	target.T.Rows = []row{{"Cegła", net, 7}, {"Piasek", NewDecimal(3, 0), 2}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	html := strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(rt.render().html) // the thousands separator is a no-break space
	for _, want := range []string{`<td class="sf-num">1 234,50</td>`, `<td class="sf-num">3,00</td>`, `<td class="sf-num">7,0</td>`, `1 237,50</td>`} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in:\n%s", want, html)
		}
	}

	if _, err := Bind(form, &struct {
		T Grid[struct {
			Name, Net string
			Stock     int
		}]
	}{}); err == nil || !strings.Contains(err.Error(), "Net (number)") {
		t.Errorf("a text field in a number column: %v", err)
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><grid name="T"><column field="A" format="nip"/></grid></form>`)); err == nil {
		t.Error(`format="nip" on a column without type should be an error`)
	}
	if !form.Contract.Grids[0].Columns[1].Number || form.Contract.Grids[0].Columns[0].Number {
		t.Errorf("contract: %+v", form.Contract.Grids[0].Columns)
	}

	p := &textColumns{}
	if err := NewApp("pl").AddProgram(p, form); err == nil || !strings.Contains(err.Error(), "shows a number") {
		t.Errorf("a program with text in a number column: %v", err)
	}
}

// textColumns is a program that gives text in a number column.
type textColumns struct{ scripted }

func (*textColumns) Columns(string, string) map[string]Type {
	return map[string]Type{"Name": TypeText, "Net": TypeText, "Stock": TypeInt}
}

func (*textColumns) Rows(*Window, string, Query) ([]Row, int, error) { return nil, 0, nil }
