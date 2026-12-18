package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const splitForm = `<form name="SplitForm">
  <split name="Main" first="narrow">
    <group caption="Lista"><fields><edit name="A" label="A"/></fields></group>
    <group name="Detail" caption="Szczegóły"><fields><edit name="B" label="B"/></fields></group>
  </split>
  <status>
    <cell name="State" text="Gotowy"/>
    <cell text="Stałe"/>
  </status>
</form>`

type splitTarget struct {
	Main   Panel
	Detail Panel
	A, B   Edit
	State  StatusCell
}

// Granica podziału: plik daje miejsce startowe, strona zgłasza przesunięcie zdarzeniem open, okno je pamięta;
// wartość spoza kroku albo zakresu jest pomijana.
// REQ: CTL-046
func TestSplitKeepsDivider(t *testing.T) {
	form, err := Parse(strings.NewReader(splitForm))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := Bind(form, &splitTarget{})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = tokenRe.FindStringSubmatch(page)[1]
	for _, want := range []string{`data-sf-size="30"`, `role="separator"`, `aria-valuenow="30"`, `aria-valuemin="20"`, `aria-valuemax="80"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	key := form.Root.Children[0].Key
	for _, step := range []struct{ arg, want string }{{"45", "45"}, {"47", "45"}, {"85", "45"}, {"x", "45"}, {"80", "80"}} {
		c.arg = step.arg
		c.send("open", key, nil)
		if page := c.get("/"); !strings.Contains(page, `data-sf-size="`+step.want+`"`) {
			t.Errorf("after %s the divider should stand at %s", step.arg, step.want)
		}
	}
	if !strings.Contains(Stylesheet(), `.sf-split[data-sf-size="45"]`) {
		t.Error("the stylesheet lacks the widths for every place of the divider")
	}
}

// Pasek stanu: ostatni w formularzu, tekst i znaczenie pola od programu, pole stałe z pliku.
// REQ: CTL-047
func TestStatusBar(t *testing.T) {
	form, err := Parse(strings.NewReader(splitForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &splitTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	if target.State.Text != "Gotowy" {
		t.Errorf("the cell should start with the file's text, got %q", target.State.Text)
	}
	target.State.Text, target.State.Tone = "Błąd zapisu", "danger"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	for _, want := range []string{`role="status"`, `class="sf-cell sf-tone-danger"`, `Błąd zapisu`, `Stałe`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Index(page, `class="sf-status-bar"`) < strings.Index(page, `data-sf-value="B"`) {
		t.Error("the status bar should stand at the end")
	}
	if strings.Contains(page, "data-sf-anchor") {
		t.Error("without anchor the status bar should follow the content")
	}
	anchored, err := Parse(strings.NewReader(strings.Replace(splitForm, "<status>", `<status anchor="window">`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	var html strings.Builder
	if err := anchored.HTML(&html, nil); err != nil || !strings.Contains(html.String(), `data-sf-anchor="window"`) {
		t.Errorf("anchor=\"window\" should reach the page: %v", err)
	}
	if !strings.Contains(Stylesheet(), `.sf-status-bar[data-sf-anchor="window"]`) {
		t.Error("the stylesheet lacks the window anchor")
	}
	var text strings.Builder
	if err := rt.Text(&text, TextOptions{Width: 60}); err != nil || !strings.Contains(text.String(), "Błąd zapisu | Stałe") {
		t.Errorf("text: %v\n%s", err, text.String())
	}
}

// REQ: CTL-046
// REQ: CTL-047
func TestSplitAndStatusChecked(t *testing.T) {
	g := `<group caption="G"><fields><edit name="%s"/></fields></group>`
	two := strings.ReplaceAll(g, "%s", "A") + strings.ReplaceAll(g, "%s", "B")
	for source, code := range map[string]string{
		`<split>` + strings.ReplaceAll(g, "%s", "A") + `</split>`:       CodeMisplacedElement,
		`<split>` + two + strings.ReplaceAll(g, "%s", "C") + `</split>`: CodeMisplacedElement,
		`<split first="third">` + two + `</split>`:                      CodeBadValue,
		`<status anchor="page"><cell text="x"/></status>`:               CodeBadValue,
		`<status/>`:                CodeMissingAttribute,
		`<status><cell/></status>`: CodeMissingAttribute,
		`<status><cell text="A" tone="red"/></status>`:                       CodeBadValue,
		`<status><cell text="A"/></status><fields><edit name="A"/></fields>`: CodeMisplacedElement,
		`<status><cell text="A"/></status><status><cell text="B"/></status>`: CodeMisplacedElement,
		`<group caption="G"><status><cell text="A"/></status></group>`:       CodeMisplacedElement,
		`<fields><cell text="A"/></fields>`:                                  CodeMisplacedElement,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
	// Pasek stanu po menu, pasku narzędzi i treści.
	ok := `<menu><menuitem caption="A"/></menu><toolbar><tool icon="save" caption="S"/></toolbar><split>` + two + `</split><status><cell text="A"/></status>`
	if _, err := Parse(strings.NewReader(`<form name="F">` + ok + `</form>`)); err != nil {
		t.Errorf("menu, toolbar, split and status together: %v", err)
	}
}
