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

	// The library gives the text without the file's indentation and inserts the result unchanged; here the converter
	// only wraps it.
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

	// The file alone, without a program: the source as plain text.
	var b bytes.Buffer
	if err := form.HTML(&b, nil); err != nil || !strings.Contains(b.String(), "sf-plain") || !strings.Contains(b.String(), "**datę** &lt;b&gt;") {
		t.Errorf("static HTML: %v %s", err, b.String())
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><note as="badge" format="markdown">x</note></form>`)); err == nil {
		t.Error("a badge with markdown was accepted")
	}
}

// REQ: CTL-075
func TestMermaidNote(t *testing.T) {
	src := "<form name=\"F\">\n  <note name=\"Flow\" format=\"mermaid\">\n    flowchart LR\n      A --&gt; B\n      %% ``` w komentarzu\n  </note>\n</form>"
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp("pl")
	if _, err := app.Add(form, &struct{ Flow Note }{}); err == nil || !strings.Contains(err.Error(), "App.Markdown") {
		t.Fatalf("a form with a diagram was accepted without a converter: %v", err)
	}
	// The diagram reaches the markdown converter as a mermaid block, without the file's indentation; the fence is
	// longer than ``` in the text.
	var seen string
	app.Markdown = func(b []byte) []byte { seen = string(b); return []byte("<svg></svg>") }
	rt, err := app.Add(form, &struct{ Flow Note }{})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	page := (&liveClient{t: t, srv: srv}).get("/")
	want := "````mermaid\nflowchart LR\nA --> B\n%% ``` w komentarzu\n````\n"
	if seen != want {
		t.Errorf("the converter got %q, want %q", seen, want)
	}
	if !strings.Contains(page, `<div class="sf-note sf-markdown" data-sf-node="Flow"><svg></svg></div>`) {
		t.Errorf("the page lacks the diagram:\n%s", page)
	}
	// The file alone, without a program: the diagram source as plain text.
	var b bytes.Buffer
	if err := form.HTML(&b, nil); err != nil || !strings.Contains(b.String(), "sf-plain") || !strings.Contains(b.String(), "A --&gt; B") {
		t.Errorf("static HTML: %v %s", err, b.String())
	}
	if got := fenced("mermaid", "a"); got != "```mermaid\na\n```\n" {
		t.Errorf("fenced: %q", got)
	}
}
