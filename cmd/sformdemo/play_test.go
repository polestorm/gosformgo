package main

import (
	"strings"
	"testing"
)

func TestPlayRendersWithoutAProgram(t *testing.T) {
	// Każdy przykład demonstracji daje się narysować z samego pliku.
	for _, s := range playSamples {
		if resp := playRender(playRequest{XML: string(s.text)}); len(resp.Problems) != 0 || !strings.Contains(resp.HTML, `class="sf-form"`) {
			t.Errorf("%s: %+v", s.name, resp.Problems)
		}
	}
	src := `<form name="F"><edit name="A" label="a" onchange="AChange" visible="{Show}"/><choice name="C" label="c" source="Kinds"/></form>`
	resp := playRender(playRequest{XML: src, Bools: map[string]bool{"Show": false}})
	if !strings.Contains(resp.HTML, `data-sf-node="A" hidden`) || !strings.Contains(resp.HTML, "Kinds 3") {
		t.Errorf("values and sample items should reach the form:\n%s", resp.HTML)
	}
	if resp.Handlers["A"]["onchange"] != "AChange" || len(resp.Values) != 1 || resp.Values[0].Name != "Show" {
		t.Errorf("handlers %v, values %v", resp.Handlers, resp.Values)
	}
	// Błąd pliku wraca z wierszem i kodem, bez HTML.
	resp = playRender(playRequest{XML: "<form name=\"F\">\n<bogus/>\n</form>"})
	if len(resp.Problems) != 1 || resp.Problems[0].Line != 2 || resp.Problems[0].Code == "" || resp.HTML != "" {
		t.Errorf("problems: %+v", resp.Problems)
	}
	if resp = playRender(playRequest{XML: "<form"}); len(resp.Problems) == 0 {
		t.Error("broken XML should be reported")
	}
}
