package sform

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/polestorm/gosformgo/internal/mdedit"
)

// The program chooses the editor; the form and the value are the same. Without App.RichText the field with the
// source stays.
// REQ: CTL-029
func TestRichText(t *testing.T) {
	rt, f, form := writingForm(t)
	f.Text.Value = "Jest __ważne__\n\n| a |\n|---|\n"
	text := func() string { return rt.render().leaf["Text"] }
	if got := text(); strings.Contains(got, "data-sf-rich") || strings.Contains(got, "data-sf-source") {
		t.Errorf("without RichText:\n%s", got)
	}
	rt.RichText = true
	got := text()
	for _, part := range []string{`data-sf-rich="5"`, `role="textbox"`, `aria-labelledby="sf-F-Text-label"`, "data-sf-kept", `data-sf-source="Text"`, `<div class="sf-rich-raw"><p>MD | a |`, `&#34;m&#34;:1`} {
		if !strings.Contains(got, part) && !strings.Contains(got, strings.ReplaceAll(part, "&#34;", "&quot;")) {
			t.Errorf("no %s in\n%s", part, got)
		}
	}
	if strings.Contains(got, "<textarea") || strings.Contains(got, "data-sf-preview") || strings.Contains(got, `data-sf-md="quote"`) {
		t.Errorf("too much:\n%s", got)
	}
	// A refusal has a reason: the texts wait on the page, in a place a screen reader reads. REQ: CTL-030
	if !strings.Contains(got, `class="sf-rich-hint" role="status"`) || strings.Count(got, "can be changed only in the source") != 2 && strings.Count(got, "zmienić tylko w źródle") != 2 {
		t.Errorf("no reasons:\n%s", got)
	}
	// The same place says what could not be pasted. REQ: CTL-031
	for _, name := range []string{"dropped", "images", "comments", "numbers"} {
		if !strings.Contains(got, " data-"+name+"=\"") {
			t.Errorf("no text for %s", name)
		}
	}
	// The link popup: fields without data-sf-value, because they do not belong to the form. REQ: CTL-032
	_, panel, _ := strings.Cut(got, `class="sf-rich-link"`)
	panel, _, _ = strings.Cut(panel, `class="sf-markdown-body"`)
	if !strings.Contains(got, `data-sf-md="link"`) || strings.Count(panel, "<input") != 2 || strings.Count(panel, "<button") != 3 || strings.Contains(panel, "data-sf-value") || !strings.Contains(panel, "hidden") {
		t.Errorf("the link panel:\n%s", panel)
	}
	rt.openEvent("Text", "source")
	if got = text(); !strings.Contains(got, "<textarea") || strings.Contains(got, "data-sf-rich") || !strings.Contains(got, `data-sf-md="quote"`) || strings.Contains(got, "data-sf-preview") {
		t.Errorf("the source:\n%s", got)
	}

	set := func(raw string) bool {
		changed, redraw := rt.bound["Text"].set(form.byKey["Text"], raw, rt.locale())
		if redraw {
			t.Error("the page would lose the cursor")
		}
		return changed
	}
	was := f.Text.Value
	same, _ := json.Marshal(mdedit.Parse(was))
	if set(richMark+string(same)) || f.Text.Value != was {
		t.Errorf("nothing changed, and the program got %q", f.Text.Value)
	}
	if set(richMark+"[{") || f.Text.Value != was {
		t.Error("a broken document was accepted")
	}
	if !set(richMark+`[{"k":"h2","t":[{"t":"1. *nowe*"}]}]`) || f.Text.Value != `## 1. \*nowe\*` && f.Text.Value != `## 1\. \*nowe\*` {
		t.Errorf("got %q", f.Text.Value)
	}
	if !set("zwykłe *źródło*") || f.Text.Value != "zwykłe *źródło*" {
		t.Errorf("the source view: %q", f.Text.Value)
	}
	app := NewApp("pl")
	app.RichText, app.Markdown = true, rt.Markdown
	if added, err := app.Add(form, &writingTarget{}); err != nil || !added.RichText {
		t.Errorf("the setting of the program does not reach the form: %v", err)
	}
}
