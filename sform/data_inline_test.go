package sform

import (
	"errors"
	"strings"
	"testing"
)

const inlineForm = `<form name="Inline">
  <edit name="Title" caption="Tytuł"/>
  <number name="Budget" caption="Budżet" decimals="2"/>
  <data xmlns="urn:polestorm:sform:data">
    <value name="Title">Przegląd</value>
    <value name="Budget">12.50</value>
  </data>
</form>`

// Dokument danych na końcu <form> czyta ten sam czytnik co osobny plik; podgląd rysuje z niego, a dane podane
// do podglądu jeszcze raz to błąd: wartości są w jednym miejscu (ADR 0061 pkt 16).
// REQ: DATA-008
func TestInlineData(t *testing.T) {
	form, err := Parse(strings.NewReader(inlineForm))
	if err != nil {
		t.Fatal(err)
	}
	if d := form.Data(); d == nil || len(d.Values) != 2 || d.Values[1].Line != 6 {
		t.Fatalf("the data of the form: %+v", d)
	}
	rt, err := Preview{}.Run(form)
	if err != nil {
		t.Fatal(err)
	}
	if html := rt.render().html; !strings.Contains(html, `value="Przegląd"`) || !strings.Contains(html, `value="12.50"`) {
		t.Errorf("the preview does not show the data of the form")
	}
	var errs Errors
	_, err = Preview{Data: form.Data()}.Run(form)
	if !errors.As(err, &errs) || errs[0].Code != CodeConflict || errs[0].Line != 4 {
		t.Errorf("data in the form and given again: %v", err)
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><edit name="A"/></form>`)); err != nil {
		t.Fatal(err)
	}

	bad := map[string]struct {
		code string
		line int
	}{
		// nie na końcu
		"<form name=\"F\">\n<data xmlns=\"urn:polestorm:sform:data\"/>\n<edit name=\"A\"/>\n</form>": {CodeMisplacedElement, 3},
		// błąd w danych ma wiersz pliku formularza
		"<form name=\"F\">\n<edit name=\"A\"/>\n<data xmlns=\"urn:polestorm:sform:data\">\n<value>x</value>\n</data>\n</form>": {CodeData, 4},
		// form ma tylko osobny plik
		"<form name=\"F\">\n<edit name=\"A\"/>\n<data xmlns=\"urn:polestorm:sform:data\" form=\"F\"/>\n</form>": {CodeConflict, 3},
		// głębiej niż w <form> to nie dane formularza
		"<form name=\"F\">\n<group><data xmlns=\"urn:polestorm:sform:data\"/></group>\n</form>": {CodeUnknownElement, 2},
	}
	for src, want := range bad {
		_, err := Parse(strings.NewReader(src))
		if !errors.As(err, &errs) {
			t.Errorf("accepted:\n%s", src)
			continue
		}
		found := false
		for _, e := range errs {
			found = found || e.Code == want.code && e.Line == want.line
		}
		if !found {
			t.Errorf("want %s in line %d, got %v\n%s", want.code, want.line, err, src)
		}
	}
	// Nazwa spoza formularza wychodzi przy uruchomieniu, z wierszem pliku formularza.
	form, err = Parse(strings.NewReader("<form name=\"F\">\n<edit name=\"A\"/>\n<data xmlns=\"urn:polestorm:sform:data\">\n<value name=\"B\">x</value>\n</data>\n</form>"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (Preview{}).Run(form); !errors.As(err, &errs) || errs[0].Code != CodeDataName || errs[0].Line != 4 {
		t.Errorf("an unknown name in the data of the form: %v", err)
	}
}
