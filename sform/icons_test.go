package sform

import (
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Każdy rysunek to same linie i kształty, bez skryptów, odnośników i własnych kolorów.
// REQ: CTL-019
func TestIconDrawings(t *testing.T) {
	names := IconNames()
	if len(names) < 50 || !slices.Contains(names, "data") || !slices.Contains(names, "contact") {
		t.Fatalf("icons: %v", names)
	}
	shapes := []string{"path", "circle", "rect", "line", "polyline", "polygon", "ellipse"}
	for _, name := range names {
		if !regexp.MustCompile(`^[a-z]+$`).MatchString(name) {
			t.Errorf("%q is not one plain word", name)
		}
		count := 0
		for d := xml.NewDecoder(strings.NewReader(icons[name])); ; {
			tok, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if e, ok := tok.(xml.StartElement); ok {
				count++
				if !slices.Contains(shapes, e.Name.Local) {
					t.Errorf("%s: <%s> is not a shape", name, e.Name.Local)
				}
				for _, at := range e.Attr {
					if slices.Contains([]string{"style", "class", "stroke", "href"}, at.Name.Local) ||
						at.Name.Local == "fill" && at.Value != "currentColor" || strings.HasPrefix(at.Name.Local, "on") {
						t.Errorf("%s: attribute %s", name, at.Name.Local)
					}
				}
			}
		}
		if count == 0 {
			t.Errorf("%s has no drawing", name)
		}
	}
}

// REQ: CTL-019
func TestIconsInForm(t *testing.T) {
	const src = `<form name="F"><tabs><tab caption="Dane" icon="data"><button name="B" caption="Zapisz" icon="save"/></tab></tabs>
  <group caption="G" icon="note"/><group caption="H" collapsible="true" icon="help"/>
  <table name="T"><column field="A"/><action name="Go" caption="Druk" icon="print"/></table></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct {
		B Button
		T Table[struct{ A string }]
	}{}
	target.T.Rows = make([]struct{ A string }, 1)
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	const open = `<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">`
	html := rt.render().html
	for name, caption := range map[string]string{"data": "Dane", "save": "Zapisz", "note": "G", "help": "H", "print": "Druk"} {
		if !strings.Contains(html, open+icons[name]+"</svg>"+caption) {
			t.Errorf("no icon %s next to its caption", name)
		}
	}
	// Program podmienia rysunek, a nie formularz.
	rt.Icons = map[string]string{"data": `<circle cx="12" cy="12" r="9"/>`}
	if html = rt.render().html; !strings.Contains(html, open+rt.Icons["data"]+"</svg>Dane") || !strings.Contains(html, icons["save"]) {
		t.Error("the program's drawing should replace one icon and leave the others")
	}
	for _, bad := range []string{
		`<form name="F"><button name="B" caption="b" icon="dta"/></form>`,
		`<form name="F"><button name="B" caption="b" icon="{Icon}"/></form>`,
		`<form name="F"><group icon="data"/></form>`,
	} {
		if _, err := Parse(strings.NewReader(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
