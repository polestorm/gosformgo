package sform

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

const toolsForm = `<form name="Tools" tools="copy clear">
  <edit name="Name" caption="Nazwa" value="Nowak"/>
  <edit name="Empty" caption="Puste"/>
  <edit name="Fixed" caption="Stałe" value="FV/1" readonly="true"/>
  <edit name="Off" caption="Wyłączone" value="x" enabled="false"/>
  <edit name="Pass" caption="Hasło" secret="true"/>
  <edit name="Notes" caption="Uwagi" lines="3" tools="copy"/>
  <group caption="Bez narzędzi" tools="">
    <edit name="Plain" caption="Zwykłe" value="y"/>
  </group>
</form>`

// REQ: CTL-051
// TestFieldTools: tools na formularzu daje narzędzia każdemu polu w środku, a kontener i pole mogą je zmienić albo
// wyłączyć pustą listą. Pole tylko do odczytu tylko kopiuje, wyłączone i hasło nie dostają niczego; pusta wartość
// ukrywa narzędzia do czasu, aż w polu coś będzie. Przyciski nie są przystankami Tab. Wyczyszczenie to zwykła
// zmiana wartości dla programu. Złe słowo albo powtórzone słowo w liście to błąd pliku.
func TestFieldTools(t *testing.T) {
	c := startPreview(t, Preview{}, toolsForm)
	page := c.get("/")
	tools := func(id string) []string {
		box := regexp.MustCompile(`(?s)<span class="sf-field-tools-box"[^>]*>\s*<(?:input|textarea)[^>]*id="sf-Tools-` + id + `".*?</span>\s*</span>`).FindString(page)
		var out []string
		for _, m := range regexp.MustCompile(`data-sf-field-tool="(\w+)"`).FindAllStringSubmatch(box, -1) {
			out = append(out, m[1])
		}
		return out
	}
	for id, want := range map[string][]string{
		"Name": {"copy", "clear"}, "Empty": {"copy", "clear"}, "Fixed": {"copy"}, "Off": nil, "Pass": nil,
		"Notes": {"copy"}, "Plain": nil,
	} {
		if got := tools(id); !slices.Equal(got, want) {
			t.Errorf("%s: tools %v, want %v", id, got, want)
		}
	}
	if !regexp.MustCompile(`data-sf-empty><input[^>]*id="sf-Tools-Empty"`).MatchString(page) || regexp.MustCompile(`data-sf-empty><input[^>]*id="sf-Tools-Name"`).MatchString(page) {
		t.Error("only the empty field should start with its tools hidden")
	}
	if strings.Count(page, `class="sf-field-tool" tabindex="-1"`) != strings.Count(page, `data-sf-field-tool=`) {
		t.Error("the tools should not be Tab stops")
	}
	if got := c.send("change", "Name", map[string]any{"Name": ""}); got.Error != "" {
		t.Errorf("clearing is a plain change: %+v", got)
	}

	for xml, bad := range map[string]bool{
		`<form name="F"><edit name="A" tools="copy copy"/></form>`:            true,
		`<form name="F"><edit name="A" tools="paste"/></form>`:                true,
		`<form name="F"><group tools="clear"><edit name="A"/></group></form>`: false,
		`<form name="F" tools=""><edit name="A"/></form>`:                     false,
		`<form name="F"><note tools="copy">x</note></form>`:                   true,
	} {
		if _, err := Parse(strings.NewReader(xml)); (err != nil) != bad {
			t.Errorf("%s: %v", xml, err)
		}
	}
	for _, e := range Vocabulary() {
		if e.Name != "edit" {
			continue
		}
		i := slices.IndexFunc(e.Attributes, func(a AttributeInfo) bool { return a.Name == "tools" })
		if i < 0 || e.Attributes[i].Type != "names" || e.Attributes[i].Inherit != "down" || !slices.Equal(e.Attributes[i].Values, []string{"copy", "clear"}) {
			t.Errorf("tools in the vocabulary: %+v", e.Attributes)
		}
	}
}
