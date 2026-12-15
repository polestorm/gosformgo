package sform

import (
	"bytes"
	"html"
	"net/http/httptest"
	"strings"
	"testing"
)

const markdownForm = `<form name="F">
  <note name="Help" format="markdown">
    Wybierz **datę** &lt;b&gt;.

    1. Pierwszy
       dalszy ciąg
  </note>
  <button name="Next" caption="Dalej" onclick="NextClick"/>
</form>`

type markdownTarget struct {
	Help Note
	Next Button
}

func (f *markdownTarget) NextClick() { f.Help.Text = "# Krok 2" }

// REQ: CTL-023
func TestMarkdownNote(t *testing.T) {
	form, err := Parse(strings.NewReader(markdownForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &markdownTarget{}
	app := NewApp("pl")
	if _, err := app.Add(form, target); err == nil || !strings.Contains(err.Error(), "App.Markdown") {
		t.Fatalf("a form with markdown was accepted without a converter: %v", err)
	}
	if err := Register(app, form, func(*Create) (*markdownTarget, error) { return target, nil }); err == nil {
		t.Fatal("Register accepted the form without a converter")
	}

	// Biblioteka oddaje tekst bez wcięcia pliku i wstawia wynik bez zmian; tu konwerter tylko go obudowuje.
	var seen []string
	app.Markdown = func(src []byte) []byte {
		seen = append(seen, string(src))
		return []byte("<p>" + html.EscapeString(string(src)) + "</p>")
	}
	rt, err := app.Add(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = tokenRe.FindStringSubmatch(page)[1]
	want := "Wybierz **datę** <b>.\n\n1. Pierwszy\n   dalszy ciąg"
	if !strings.Contains(page, `<div class="sf-note sf-markdown" data-sf-node="Help"><p>`+html.EscapeString(want)+`</p></div>`) {
		t.Errorf("the page lacks the converted text:\n%s", page)
	}
	c.get("/")
	if len(seen) != 1 || seen[0] != want {
		t.Errorf("the converter ran %d times, first with %q", len(seen), seen)
	}
	if h, ok := patch(c.send("click", "Next", nil), "Help"); !ok || !strings.Contains(h, "<p># Krok 2</p>") {
		t.Errorf("the text set by the program: %q", h)
	}

	// Sam plik, bez programu: źródło jako zwykły tekst.
	var b bytes.Buffer
	if err := form.HTML(&b, nil); err != nil || !strings.Contains(b.String(), "sf-plain") || !strings.Contains(b.String(), "**datę** &lt;b&gt;") {
		t.Errorf("static HTML: %v %s", err, b.String())
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><note as="badge" format="markdown">x</note></form>`)); err == nil {
		t.Error("a badge with markdown was accepted")
	}
}
