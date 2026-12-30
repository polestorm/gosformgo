package sform

import (
	"regexp"
	"strings"
	"testing"
)

const openForm = `<form name="OpenForm" focus="First">
  <group name="Notes" caption="Uwagi" collapsible="true" collapsed="true"><edit name="Remark"/></group>
  <group as="area" layout="tabbed" name="Pages">
    <group name="A" caption="Pierwsza"><edit name="First"/></group>
    <group name="B" caption="Druga" visible="{HasB}"><edit name="Second"/></group>
    <group name="C" caption="Trzecia"><edit name="Third"/></group>
  </group>
  <buttons><button name="Go" caption="Idź" onclick="GoClick"/><button name="Ask" caption="Pytaj" onclick="AskClick"/></buttons>
</form>`

type openTarget struct {
	Window                       Window
	Notes, Pages, A, B, C        Panel
	Remark, First, Second, Third Edit
	Go, Ask                      Button

	noB bool
}

func (f *openTarget) HasB() bool { return !f.noB }
func (f *openTarget) GoClick()   { f.Third.SetFocus() }
func (f *openTarget) AskClick()  { f.Window.Ask(Question{Text: "Na pewno?", Answers: "ok"}) }

type openProgram struct {
	*web
	last *openTarget
}

func newOpenProgram(t *testing.T, store Settings) *openProgram {
	t.Helper()
	p := &openProgram{web: newInstances(t, false)}
	p.app.Settings = store
	form, err := Parse(strings.NewReader(openForm))
	if err != nil {
		t.Fatal(err)
	}
	if err := Register(p.app, form, func(*Create) (*openTarget, error) { p.last = &openTarget{}; return p.last, nil }); err != nil {
		t.Fatal(err)
	}
	return p
}

func (c *liveClient) unfold(name, value string) eventResponse {
	c.arg = value
	return c.send("open", name, nil)
}

var tabRe = regexp.MustCompile(`data-sf-vis="(\w+)"[^>]* type="radio"[^>]* checked`)

// shownView returns the open tab, the group state and the cursor on the page.
func shownView(page string) string {
	tab, focus := "?", ""
	if m := tabRe.FindStringSubmatch(page); m != nil {
		tab = m[1]
	}
	if m := regexp.MustCompile(`data-sf-focus="(\w+)"`).FindStringSubmatch(page); m != nil {
		focus = m[1]
	}
	group := "closed"
	if regexp.MustCompile(`<details[^>]* open`).MatchString(page) {
		group = "open"
	}
	return tab + " " + group + " " + focus
}

// REQ: CTL-024
func TestOpenedPartsStay(t *testing.T) {
	p := newOpenProgram(t, nil)
	c, path, page := p.open("/OpenForm/")
	expect := func(what, want string) {
		t.Helper()
		_, _, page = p.open(path)
		if got := shownView(page); got != want {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	if got := shownView(page); got != "A closed First" {
		t.Fatalf("a new form: %q", got)
	}
	c.unfold("Pages", "B")
	c.unfold("Notes", "true")
	expect("after a reload", "B open ") // focus from the file does not pull away from the open tab
	c.unfold("Pages", "Nobody")
	c.unfold("Notes", "maybe")
	c.unfold("First", "true")
	c.unfold("Nothing", "true")
	expect("after values that make no sense", "B open ")

	c, _, _ = p.open(path)
	at := resolve(path, c.send("click", "Ask", nil).Go)
	q, _, _ := p.open(at)
	q.send("click", "A1", nil)
	c, _, _ = p.open(path)
	c.send("sync", "", nil)
	expect("after a question", "B open ")

	c, _, _ = p.open(path)
	c.send("click", "Go", nil)
	expect("after SetFocus", "C open ")
	c, _, _ = p.open(path)
	c.unfold("Pages", "B")
	p.last.noB = true
	expect("when the open tab is hidden", "A open ")
}

// The pin carries the view over to the next opening, the default settings forget it.
// REQ: CTL-024
func TestOpenedPartsArePinned(t *testing.T) {
	p := newOpenProgram(t, FileSettings(t.TempDir()))
	c, path, _ := p.open("/OpenForm/")
	c.unfold("Pages", "C")
	if _, _, page := p.open("/OpenForm/"); shownView(page) != "A closed First" {
		t.Errorf("without the pin: %q", shownView(page))
	}
	c, _, page := p.open(path)
	if !strings.Contains(page, "data-sf-pin") {
		t.Fatal("a form with tabs should have the pin")
	}
	c.send("view", "pin", nil)
	c.unfold("Notes", "true")
	c, _, page = p.open("/OpenForm/")
	if shownView(page) != "C open " {
		t.Errorf("with the pin: %q", shownView(page))
	}
	c.send("view", "defaults", nil)
	if _, _, page = p.open("/OpenForm/"); shownView(page) != "A closed First" {
		t.Errorf("after the defaults: %q", shownView(page))
	}
}

// Opening a tab is not a data change: it does not touch procedures, the page version or the row in editing.
// REQ: CTL-024
func TestOpeningIsNotAChange(t *testing.T) {
	p := newOpenProgram(t, nil)
	c, _, _ := p.open("/OpenForm/")
	before := c.version
	if got := c.unfold("Pages", "B"); got.Version != before || got.Form != "" || len(got.Nodes) != 0 || got.Focus != "" {
		t.Errorf("opening a tab: %+v", got)
	}
}
