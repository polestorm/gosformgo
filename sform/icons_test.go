package sform

import (
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Each drawing is only lines and shapes, without scripts, links and its own colours.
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
	const src = `<form name="F"><group as="area" layout="tabbed"><group caption="Dane" icon="data"><button name="B" caption="Zapisz" icon="save"/></group></group>
  <group caption="G" icon="note"/><group caption="H" collapsible="true" icon="help"/>
  <grid name="T"><column field="A"/><action name="Go" caption="Druk" icon="print"/></grid></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct {
		B Button
		T Grid[struct{ A string }]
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
	// The program replaces the drawing, not the form.
	rt.Icons = map[string]string{"data": `<circle cx="12" cy="12" r="9"/>`}
	if html = rt.render().html; !strings.Contains(html, open+rt.Icons["data"]+"</svg>Dane") || !strings.Contains(html, icons["save"]) {
		t.Error("the program's drawing should replace one icon and leave the others")
	}
	for _, bad := range []string{
		`<form name="F"><button name="B" caption="b" icon="dta"/></form>`,
		`<form name="F"><group icon="data"/></form>`,
	} {
		if _, err := Parse(strings.NewReader(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

type actionIconsTarget struct {
	Save, First, Plain, Own Button
	Next                    MenuItem
}

func (*actionIconsTarget) Action(Action) {}

// A button and a menu item with a standard action have an icon without the icon attribute; an own icon wins,
// icon="none" removes it.
// REQ: CTL-071
func TestActionIcons(t *testing.T) {
	const src = `<form name="F"><menu><submenu caption="Idź"><menuitem name="Next" caption="Dalej" type="next"/></submenu></menu>
  <buttons><button name="Save" caption="Zapisz" type="save"/><button name="First" caption="Pierwszy" type="first"/>
  <button name="Plain" caption="Usuń" type="delete" icon="none"/><button name="Own" caption="Nowy" type="new" icon="print"/></buttons></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := Bind(form, &actionIconsTarget{})
	if err != nil {
		t.Fatal(err)
	}
	const open = `<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">`
	html := rt.render().html
	for name, caption := range map[string]string{"save": "Zapisz", "first": "Pierwszy", "print": "Nowy", "right": "<span class=\"sf-menu-caption\">Dalej"} {
		if !strings.Contains(html, open+icons[name]+"</svg>"+caption) {
			t.Errorf("no icon %s next to %s", name, caption)
		}
	}
	if !regexp.MustCompile(`data-sf-button="Plain"[^>]*>Usuń</button>`).MatchString(html) {
		t.Error(`icon="none" should leave the button without an icon`)
	}
	if strings.Contains(html, icons["add"]) {
		t.Error("an own icon should replace the one of the action")
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><group caption="G" icon="none"/></form>`)); err == nil {
		t.Error(`icon="none" is only for what is clicked`)
	}
}

// The button under Esc (cancel="true") has a cross without the icon attribute and without an action; icon="none"
// removes it (ADR 0041 point 9).
// REQ: CTL-076
func TestCancelButtonIcon(t *testing.T) {
	const open = `<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">`
	for src, want := range map[string]bool{
		`<button name="Back" caption="Anuluj" cancel="true" result="cancelled"/>`: true,
		`<button name="Back" caption="Anuluj" cancel="true" icon="none"/>`:        false,
		`<button name="Back" caption="Anuluj"/>`:                                  false,
	} {
		form, err := Parse(strings.NewReader(`<form name="F"><buttons>` + src + `</buttons></form>`))
		if err != nil {
			t.Fatal(err)
		}
		rt, err := Bind(form, &struct{ Back Button }{})
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(rt.render().html, open+icons["cancel"]+"</svg>Anuluj"); got != want {
			t.Errorf("%s: cancel icon %v, want %v", src, got, want)
		}
	}
}

// Buttons the control draws itself have the icon of their action (ADR 0041 point 8).
// REQ: CTL-071
func TestControlButtonIcons(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><files name="Docs" caption="Pliki"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct{ Docs Files }{}
	target.Docs.Items = []Attachment{{Name: "a.pdf", Data: []byte("a")}}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	const open = `<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">`
	html := rt.render().html
	for _, name := range []string{"delete", "upload"} {
		if !strings.Contains(html, open+icons[name]+"</svg>") {
			t.Errorf("the list of files should show the icon %s", name)
		}
	}
}
