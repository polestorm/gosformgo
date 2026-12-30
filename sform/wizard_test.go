package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const wizardForm = `<form name="W">
  <wizard name="Import" onstep="Stepping" onfinish="Done" oncancel="Gone">
    <page name="Source" caption="Źródło" hint="Skąd wziąć opis bazy">
      <edit name="Script" caption="Skrypt" required="true"/>
    </page>
    <page name="Details" caption="Powiązania" visible="{HasDetails}">
      <edit name="Master" caption="Nadrzędna"/>
    </page>
    <page name="Summary" caption="Podsumowanie">
      <check name="OpenAfter" caption="Otwórz"/>
    </page>
  </wizard>
</form>`

type wizardTarget struct {
	Import             Wizard
	Source, Details    Panel
	Summary            Panel
	Script, Master     Edit
	OpenAfter          Check
	details, stay      bool
	reveal             bool // onstep shows the Details step and moves to it
	steps              []string
	finished, canceled int
}

func (w *wizardTarget) HasDetails() bool { return w.details }
func (w *wizardTarget) Stepping() {
	w.steps = append(w.steps, w.Import.Step+">"+w.Import.To)
	if w.stay {
		w.Import.To = ""
	}
	if w.reveal {
		w.details, w.Import.To = true, "Details"
	}
}
func (w *wizardTarget) Done() { w.finished++ }
func (w *wizardTarget) Gone() { w.canceled++ }

func bindWizard(t *testing.T, target *wizardTarget, app *App) (*liveClient, *string) {
	t.Helper()
	form, err := Parse(strings.NewReader(wizardForm))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang, rt.app = "pl", app
	closed := new(string)
	rt.close = func(result string) { *closed = result }
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, closed
}

// REQ: CTL-068
func TestWizard(t *testing.T) {
	w := &wizardTarget{}
	c, closed := bindWizard(t, w, &App{Name: "Studio", HelpLink: WebLink{URL: "https://example.com/help", Caption: "Pomoc"}})
	page := c.get("/")
	for _, want := range []string{"Krok 1 z 2", `<a class="sf-wizard-link" href="https://example.com/help"`, ">Pomoc</a>", "Studio",
		`data-sf-arg="next" disabled`, `data-sf-arg="back" disabled`} {
		if want == `data-sf-arg="next" disabled` {
			if strings.Contains(page, want) {
				t.Errorf("next is disabled on the first page")
			}
			continue
		}
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Contains(page, "Powiązania") {
		t.Error("a hidden page is shown in the path")
	}
	// Next with an empty required field stays on the step and does not ask the program.
	c.arg = "next"
	c.send("element", "Import", map[string]any{"Script": ""})
	if w.Import.Step != "" || len(w.steps) != 0 || w.Script.Error == "" {
		t.Fatalf("next with an empty required field: step %q, asked %v, error %q", w.Import.Step, w.steps, w.Script.Error)
	}
	// The program may stop the move.
	w.stay = true
	c.arg = "next"
	c.send("element", "Import", map[string]any{"Script": "baza.sql"})
	if w.Import.Step != "" || len(w.steps) != 1 {
		t.Fatalf("the program kept the page: step %q, asked %v", w.Import.Step, w.steps)
	}
	// A hidden step is skipped: from the first one straight to the summary.
	w.stay = false
	c.arg = "next"
	resp := c.send("element", "Import", nil)
	if w.Import.Step != "Summary" || w.steps[1] != ">Summary" {
		t.Fatalf("next: step %q, asked %v", w.Import.Step, w.steps)
	}
	var shown []string
	for _, h := range resp.Hidden {
		if !h.Hidden {
			shown = append(shown, h.Key)
		}
	}
	if len(shown) != 1 || shown[0] != "Summary" {
		t.Errorf("the page is switched by visibility: %+v", resp.Hidden)
	}
	// A step appears when the program shows it; Back returns to it without checking.
	w.details = true
	c.arg = "back"
	c.send("element", "Import", nil)
	if w.Import.Step != "Details" {
		t.Fatalf("back: step %q", w.Import.Step)
	}
	c.arg = "finish" // Finish only on the last step
	c.send("element", "Import", nil)
	if w.finished != 0 || *closed != "" {
		t.Fatal("finish before the last page")
	}
	c.arg = "next"
	c.send("element", "Import", nil)
	c.arg = "finish"
	c.send("element", "Import", nil)
	if w.finished != 1 || *closed != "finish" {
		t.Fatalf("finish: %d, closed %q", w.finished, *closed)
	}
	c.arg = "cancel"
	c.send("element", "Import", nil)
	if w.canceled != 1 || *closed != "cancel" {
		t.Errorf("cancel: %d, closed %q", w.canceled, *closed)
	}
}

// A step hidden at the first drawing, which the program shows later, already has its section on the page; the
// headers and footers of the steps (counter, path, buttons) come anew, because there are more steps now.
// REQ: CTL-068
func TestWizardShowsAPageLater(t *testing.T) {
	w := &wizardTarget{reveal: true}
	c, _ := bindWizard(t, w, &App{Name: "Studio"})
	page := c.get("/")
	if !strings.Contains(page, `data-sf-vis="Details" hidden`) || !strings.Contains(page, `data-sf-node="Details#foot"`) {
		t.Fatal("the hidden page is not on the page")
	}
	c.arg = "next"
	resp := c.send("element", "Import", map[string]any{"Script": "baza.sql"})
	if w.Import.Step != "Details" {
		t.Fatalf("step %q", w.Import.Step)
	}
	patched := map[string]string{}
	for _, p := range resp.Nodes {
		patched[p.Key] = p.HTML
	}
	for key, want := range map[string]string{"Details#head": "Krok 2 z 3", "Details#foot": `data-sf-arg="next"`,
		"Source#head": "Krok 1 z 3", "Summary#head": "Krok 3 z 3"} {
		if !strings.Contains(patched[key], want) {
			t.Errorf("%s lacks %q: %q", key, want, patched[key])
		}
	}
	shown := false
	for _, h := range resp.Hidden {
		shown = shown || (h.Key == "Details" && !h.Hidden)
	}
	if !shown {
		t.Errorf("Details is not shown: %+v", resp.Hidden)
	}
}

// REQ: CTL-068
func TestWizardInTheFile(t *testing.T) {
	for src, code := range map[string]string{
		`<form name="F"><edit name="A"/><wizard name="W"><page name="P1" caption="1"/><page name="P2" caption="2"/></wizard></form>`: CodeConflict,
		`<form name="F"><wizard name="W"><page name="P1" caption="1"/></wizard></form>`:                                              CodeMissingAttribute,
		`<form name="F"><group><wizard name="W"><page name="P1" caption="1"/><page name="P2" caption="2"/></wizard></group></form>`:  "",
	} {
		_, err := Parse(strings.NewReader(src))
		if err == nil || (code != "" && !strings.Contains(err.Error(), code)) {
			t.Errorf("%s: want %s, got %v", src, code, err)
		}
	}
	// A link from the attribute replaces the program's link; the text alone changes only the text.
	form, _ := Parse(strings.NewReader(`<form name="F"><wizard name="W" linkcaption="Instrukcja"><page name="P1" caption="1"/><page name="P2" caption="2"/></wizard></form>`))
	rt, err := Preview{}.Run(form)
	if err != nil {
		t.Fatal(err)
	}
	rt.app = &App{HelpLink: WebLink{URL: "https://example.com/h", Caption: "Pomoc"}}
	if l := wizardLink(rt, form.Root.Children[0]); l.URL != "https://example.com/h" || l.Caption != "Instrukcja" {
		t.Errorf("link %+v", l)
	}
}

// Cancel after data was entered asks first; „Nie” ("No", the default) keeps the wizard, „Tak” ("Yes") calls
// oncancel and closes. Without entered data, Cancel does not ask.
// REQ: CTL-068
func TestWizardCancelAsks(t *testing.T) {
	form, err := Parse(strings.NewReader(wizardForm))
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp("pl")
	w := &wizardTarget{}
	if _, err := app.Add(form, w); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, path, _ := wb.open("/W/")
	if got := c.send("element", "Import", nil); got.Go != "" || w.canceled != 0 {
		t.Fatalf("without an argument nothing happens: %+v", got)
	}
	c.arg = "cancel"
	c = answer(t, wb, path, c.send("element", "Import", map[string]any{"Script": "baza.sql"}), "Odrzucić wpisane dane?", "A1")
	if w.canceled != 0 || w.Script.Value != "baza.sql" {
		t.Fatalf("No should keep the wizard: canceled %d, script %q", w.canceled, w.Script.Value)
	}
	c.arg = "cancel"
	answer(t, wb, path, c.send("element", "Import", nil), "Odrzucić wpisane dane?", "A2")
	if w.canceled != 1 {
		t.Fatalf("Yes should cancel: %d", w.canceled)
	}

	// A wizard in which nothing was entered closes without asking.
	clean := &wizardTarget{}
	c2, _ := bindWizard(t, clean, NewApp("pl"))
	c2.arg = "cancel"
	if got := c2.send("element", "Import", nil); strings.Contains(got.Go, "SformAsk") || clean.canceled != 1 {
		t.Errorf("cancel without changes asked or did not cancel: %+v, %d", got, clean.canceled)
	}
}
