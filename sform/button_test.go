package sform

import (
	"strings"
	"testing"
)

type buttonLinesTarget struct {
	Long, Pipe, Plain, Given Button
}

func (*buttonLinesTarget) Click()        {}
func (*buttonLinesTarget) Label() string { return "X|Y" }

// A button's text does not wrap by itself; "|" in a caption from the file breaks it at the author's wish, "||" is
// the character itself, and a caption from the program (braces) stays as it is. The text renderer joins the lines
// with a space (ADR 0041 point 10).
// REQ: CTL-079
func TestButtonCaptionBreaks(t *testing.T) {
	const src = `<form name="F"><buttons>
  <button name="Long" caption="Zapisz | i wyślij" icon="save" onclick="Click"/>
  <button name="Pipe" caption="A||B" onclick="Click"/>
  <button name="Plain" caption="Usuń" onclick="Click"/>
  <button name="Given" caption="{Label}" onclick="Click"/>
</buttons></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	target := &buttonLinesTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	html := rt.render().html
	for _, want := range []string{
		`</svg><span class="sf-lines">Zapisz<br>i wyślij</span></button>`,
		`data-sf-button="Pipe">A|B</button>`,
		`data-sf-button="Plain">Usuń</button>`,
		`data-sf-button="Given">X|Y</button>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}
	var out strings.Builder
	if err := rt.Text(&out, TextOptions{}); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{"Zapisz i wyślij", "A|B", "X|Y"} {
		if !strings.Contains(text, want) {
			t.Errorf("the text has no %q:\n%s", want, text)
		}
	}
	if !strings.Contains(Stylesheet(), ".sf-button {\n  white-space: nowrap;") {
		t.Error("a button must not break its caption on its own")
	}
}
