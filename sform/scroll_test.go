package sform

import (
	"strings"
	"testing"
)

// Every control with a wide grid has a frame in which the page shows hidden columns, and the grid's tools stand
// outside it.
// REQ: CTL-026
func TestWideContentHasAFrameThatCanMarkHiddenColumns(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><number name="Total"/>
<grid name="Rows" hideable="true" pagesize="1"><column field="Net" caption="Netto" type="number"/></grid></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &moneyTarget{}
	f.Rows.Rows = make([]moneyRow, 3)
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	html := rt.render().html
	at := -1
	for _, want := range []string{`class="sf-grid-tools"`, `data-sf-scroll="Rows"`, "<table", "</table>",
		`data-sf-side="-1" hidden`, `aria-label="Wcześniejsze kolumny"`, `data-sf-side="1" hidden`, `aria-label="Dalsze kolumny"`, `class="sf-pager"`} {
		next := strings.Index(html, want)
		if next <= at {
			t.Fatalf("%s is missing or in the wrong place:\n%s", want, html)
		}
		at = next
	}
}
