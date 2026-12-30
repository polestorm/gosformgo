package sform

import (
	"html"
	"strings"
	"testing"
)

type writingTarget struct{ Text, Done Edit }

func writingForm(t *testing.T) (*Runtime, *writingTarget, *Form) {
	t.Helper()
	form, err := Parse(strings.NewReader(`<form name="F"><edit name="Text" caption="Opis" lines="5" format="markdown" maxlength="40"/>
<edit name="Done" caption="Gotowe" lines="3" format="markdown" readonly="true"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	f := &writingTarget{}
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	rt.Markdown = func(src []byte) []byte { return []byte("<p>MD " + html.EscapeString(string(src)) + "</p>") }
	return rt, f, form
}

// The field gives back the source, the user switches the preview, and a read-only field shows the finished text.
// REQ: CTL-027
func TestMarkdownField(t *testing.T) {
	rt, f, form := writingForm(t)
	f.Text.Value, f.Done.Value = "**a** <b>", "**z**"
	text := func() string { return rt.render().leaf["Text"] }
	if got := text(); !strings.Contains(got, `role="toolbar"`) || !strings.Contains(got, "**a** &lt;b&gt;</textarea>") || strings.Contains(got, "<p>MD") {
		t.Errorf("writing:\n%s", got)
	}
	rt.openEvent("Text", "nonsense")
	if rt.opened(form.byKey["Text"]) != "" {
		t.Error("an unknown view was accepted")
	}
	rt.openEvent("Text", "preview")
	if got := text(); !strings.Contains(got, "<p>MD **a** &lt;b&gt;</p>") || !strings.Contains(got, `aria-pressed="true"`) || !strings.Contains(got, " inert>") {
		t.Errorf("the preview:\n%s", got)
	}
	rt.openEvent("Text", "write")
	if got := text(); strings.Contains(got, "<p>MD") {
		t.Errorf("the preview stayed:\n%s", got)
	}
	done := rt.render().leaf["Done"]
	if !strings.Contains(done, "<p>MD **z**</p>") || strings.Contains(done, "textarea") || strings.Contains(done, "toolbar") || !strings.Contains(done, `aria-labelledby="sf-F-Done-label"`) || !strings.Contains(done, `<span class="sf-label`) {
		t.Errorf("a read-only field:\n%s", done)
	}
	if got := rt.problem(form.byKey["Text"], rt.bound["Text"]); got != "" {
		t.Errorf("a correct text: %q", got)
	}
	f.Text.Value = strings.Repeat("a", 41)
	if rt.problem(form.byKey["Text"], rt.bound["Text"]) == "" {
		t.Error("maxlength does not count the source")
	}
	rt.Markdown = nil // without a converter the field with the source stays, without a preview
	if got := rt.render().leaf["Text"] + rt.render().leaf["Done"]; strings.Contains(got, "data-sf-preview") || strings.Count(got, "</textarea>") != 2 {
		t.Errorf("without a converter:\n%s", got)
	}
}

// REQ: CTL-027
func TestMarkdownFieldNeedsRoom(t *testing.T) {
	for _, bad := range []string{`<edit name="A" format="markdown"/>`, `<edit name="A" lines="1" format="markdown"/>`, `<edit name="A" lines="4" secret="true" format="markdown"/>`,
		`<grid name="T"><column field="X" type="edit" format="markdown"/></grid>`} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + bad + `</form>`)); err == nil || !strings.Contains(err.Error(), "markdown") {
			t.Errorf("%s: %v", bad, err)
		}
	}
	form, _ := Parse(strings.NewReader(`<form name="F"><edit name="Text" lines="5" format="markdown"/></form>`))
	if _, err := NewApp("pl").Add(form, &struct{ Text Edit }{}); err == nil || !strings.Contains(err.Error(), "App.Markdown") {
		t.Errorf("a form without a converter: %v", err)
	}
}

// The preview comes in the answer to a click and shows what was just typed.
// REQ: CTL-027
func TestMarkdownPreviewAnswersThePage(t *testing.T) {
	rt, f, _ := writingForm(t)
	rt.run(&eventRequest{}) // the first answer gives the whole page
	send := func(arg, text string) string {
		req := &eventRequest{Version: rt.version, Values: map[string]any{"Text": text}}
		req.Event.Kind, req.Event.Name, req.Event.Arg = "element", "Text", arg
		resp := rt.run(req)
		out := ""
		for _, n := range resp.Nodes {
			out += n.HTML
		}
		return out
	}
	if got := send("preview", "nowy"); !strings.Contains(got, "<p>MD nowy</p>") || f.Text.Value != "nowy" {
		t.Errorf("the preview did not come: %q", got)
	}
	if got := send("write", "nowy"); !strings.Contains(got, "<textarea") || strings.Contains(got, "<p>MD") {
		t.Errorf("the field did not come back: %q", got)
	}
}
