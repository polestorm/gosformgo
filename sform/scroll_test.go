package sform

import (
	"strings"
	"testing"
)

// Każda kontrolka z szeroką tabelą ma ramkę, w której strona pokaże schowane kolumny, a narzędzia tabeli stoją poza nią.
// REQ: CTL-026
func TestWideContentHasAFrameThatCanMarkHiddenColumns(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><number name="Total"/>
<table name="Rows" hideable="true" pagesize="1"><column field="Net" label="Netto" type="number"/></table></form>`))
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
	for _, want := range []string{`class="sf-table-tools"`, `data-sf-scroll="Rows"`, "<table", "</table>",
		`data-sf-side="-1" hidden`, `aria-label="Wcześniejsze kolumny"`, `data-sf-side="1" hidden`, `aria-label="Dalsze kolumny"`, `class="sf-pager"`} {
		next := strings.Index(html, want)
		if next <= at {
			t.Fatalf("%s is missing or in the wrong place:\n%s", want, html)
		}
		at = next
	}
}
