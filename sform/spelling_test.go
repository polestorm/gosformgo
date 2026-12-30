package sform

import (
	"html"
	"strings"
	"testing"
)

const spellingForm = `<form name="SpellForm" spellingswitch="true">
  <edit name="Title"/>
  <edit name="Code" spelling="false"/>
  <edit name="Mail" format="email"/>
  <edit name="Notes" lines="6" format="markdown"/>
</form>`

type spellTarget struct {
	Title, Code, Mail, Notes Edit
}

func newSpellProgram(t *testing.T, xml string, store Settings) *web {
	t.Helper()
	p := newInstances(t, false)
	p.app.Settings = store
	p.app.Markdown = func(src []byte) []byte { return []byte("<p>" + html.EscapeString(string(src)) + "</p>") }
	form, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if err := Register(p.app, form, func(*Create) (*spellTarget, error) { return &spellTarget{}, nil }); err != nil {
		t.Fatal(err)
	}
	return p
}

// spellcheckOf returns the spellcheck attribute of the tag in which the given piece of text stands.
func spellcheckOf(page, inside string) string {
	i := strings.Index(page, inside)
	if i < 0 {
		return "?"
	}
	start := strings.LastIndex(page[:i], "<")
	tag := page[start : start+strings.Index(page[start:], ">")]
	if j := strings.Index(tag, ` spellcheck="`); j >= 0 {
		return tag[j+13 : j+13+strings.Index(tag[j+13:], `"`)]
	}
	return ""
}

// REQ: CTL-041
func TestSpellingIsOptIn(t *testing.T) {
	for name, c := range map[string]struct{ xml, want string }{
		"default": {`<form name="F"><edit name="A"/></form>`, "false"},
		"on":      {`<form name="F" spelling="true"><edit name="A"/></form>`, "true"},
	} {
		form, err := Parse(strings.NewReader(c.xml))
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		form.HTML(&b, nil)
		if got := spellcheckOf(b.String(), `class="sf-form"`); got != c.want {
			t.Errorf("%s: the form says %q", name, got)
		}
	}
}

// REQ: CTL-041
func TestSpellingSwitch(t *testing.T) {
	p := newSpellProgram(t, spellingForm, FileSettings(t.TempDir()))
	c, path, page := p.open("/SpellForm/")
	for inside, want := range map[string]string{`class="sf-form"`: "false", `id="sf-SpellForm-Title"`: "", `id="sf-SpellForm-Code"`: "false",
		`id="sf-SpellForm-Mail"`: "false", `data-sf-markdown="sf-SpellForm-Notes"`: ""} {
		if got := spellcheckOf(page, inside); got != want {
			t.Errorf("%s: %q, want %q", inside, got, want)
		}
	}
	if !strings.Contains(page, `data-sf-spelling aria-pressed="false"`) || !strings.Contains(page, `data-sf-spelling="Notes" aria-pressed="false"`) {
		t.Fatal("the page should have both switches")
	}
	version := c.version
	c.arg = "true"
	if resp := c.send("spelling", "", nil); resp.Version != version || len(resp.Nodes) > 0 {
		t.Errorf("the switch should not redraw anything: %+v", resp)
	}
	c.arg = "false"
	c.send("spelling", "Notes", nil)
	c.arg = "true"
	c.send("spelling", "Title", nil) // a field without a toolbar has no switch of its own
	_, _, page = p.open(path)
	if spellcheckOf(page, `class="sf-form"`) != "true" || spellcheckOf(page, `data-sf-markdown="sf-SpellForm-Notes"`) != "false" ||
		spellcheckOf(page, `id="sf-SpellForm-Title"`) != "" || !strings.Contains(page, "data-sf-own") {
		t.Errorf("the instance forgot the choice:\n%s", page)
	}
	// Next opening: the settings store remembers the choice, without the pin.
	if _, _, page = p.open("/SpellForm/"); spellcheckOf(page, `class="sf-form"`) != "true" || spellcheckOf(page, `data-sf-markdown="sf-SpellForm-Notes"`) != "false" {
		t.Errorf("the next opening forgot the choice")
	}
}

// Without the switch the page does not change the setting from the file.
// REQ: CTL-041
func TestSpellingWithoutSwitch(t *testing.T) {
	p := newSpellProgram(t, strings.Replace(spellingForm, `spellingswitch="true"`, `spelling="true"`, 1), FileSettings(t.TempDir()))
	c, path, page := p.open("/SpellForm/")
	if strings.Contains(page, "data-sf-spelling") {
		t.Error("no switch was asked for")
	}
	c.arg = "false"
	c.send("spelling", "", nil)
	if _, _, page = p.open(path); spellcheckOf(page, `class="sf-form"`) != "true" {
		t.Error("the page changed what the form file says")
	}
}
