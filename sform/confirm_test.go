package sform

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

const askBeforeForm = `<form name="AskBeforeForm">
  <menu>
    <submenu caption="Plik">
      <menuitem name="Wipe" caption="Wyczyść" confirm="Wyczyścić wszystko?" onclick="WipeClick"/>
    </submenu>
  </menu>
  <files name="Docs" caption="Pliki" confirmdelete="Usunąć ten plik?"/>
  <grid name="Rows" editable="true" deletable="true" confirmdelete="{RowQuestion}">
    <column field="Name" caption="Nazwa"/>
  </grid>
  <buttons>
    <button name="Drop" caption="Usuń" confirm="Na pewno usunąć?" onclick="DropClick"/>
  </buttons>
</form>`

type askBeforeRow struct{ Name string }

type askBeforeTarget struct {
	Wipe    MenuItem
	Drop    Button
	Docs    Files
	Rows    Grid[askBeforeRow]
	wiped   int
	dropped int
}

func (f *askBeforeTarget) WipeClick() { f.wiped++ }
func (f *askBeforeTarget) DropClick() { f.dropped++ }
func (f *askBeforeTarget) RowQuestion() string {
	return "Usunąć wiersz „" + f.Rows.Current().Name + "”?"
}

// answer opens the question window to which the event moved the page, answers and goes back to the form. also are
// the texts the window has to show next to the question (e.g. the name of the file being deleted).
func answer(t *testing.T, wb *web, path string, got eventResponse, question, button string, also ...string) *liveClient {
	t.Helper()
	askPath := resolve(path, got.Go)
	if !strings.HasPrefix(askPath, "/SformAsk/") {
		t.Fatalf("the action should ask first, got %+v", got)
	}
	ask, _, page := wb.open(askPath)
	yes, no := ">Tak</button>", ">Nie</button>"
	if strings.Contains(page, ">Usuń</button>") { // question about deletion (Kind "delete", confirmdelete)
		yes, no = ">Usuń</button>", ">Zostaw</button>"
	}
	if !strings.Contains(page, question) || !strings.Contains(page, yes) || !strings.Contains(page, no) {
		t.Errorf("the question window lacks %q or its answers", question)
	}
	for _, want := range also {
		if !strings.Contains(page, want) {
			t.Errorf("the question window should show %q", want)
		}
	}
	// The window's content can be copied to the clipboard as text (ADR 0040 point 23).
	if m := regexp.MustCompile(`data-sf-copy="([^"]+)"`).FindStringSubmatch(page); m == nil {
		t.Error("the question window should have a copy button")
	} else if ask.arg = "80"; !strings.Contains(ask.send("copy", m[1], nil).Text, question) {
		t.Errorf("a copy of the window should hold the question %q", question)
	}
	if !strings.Contains(page, `data-default`) || strings.Index(page, yes) > strings.Index(page, no) {
		t.Error("No should be the default answer, at the end")
	}
	if !strings.Contains(page, `data-sf-focus="A1"`) {
		t.Error("the default answer should have the focus, so that Enter right away means No")
	}
	ask.send("click", button, nil)
	c, _, _ := wb.open(path)
	c.send("sync", "", nil)
	return c
}

// REQ: CTL-049 CTL-071
func TestConfirmAsksBeforeTheAction(t *testing.T) {
	form, err := Parse(strings.NewReader(askBeforeForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &askBeforeTarget{}
	target.Docs.Items = []Attachment{{Name: "a.pdf", Data: []byte("a")}, {Name: "b.pdf", Data: []byte("b")}}
	target.Rows.Rows = []askBeforeRow{{"pierwszy"}, {"drugi"}}
	app := NewApp("pl")
	if _, err := app.Add(form, target); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, path, _ := wb.open("/AskBeforeForm/")

	// Button: „Nie” ("No"; A1, the default) leaves everything, „Tak” ("Yes"; A2) lets the procedure run.
	c = answer(t, wb, path, c.send("click", "Drop", nil), "Na pewno usunąć?", "A1", "sf-tone-neutral")
	if target.dropped != 0 {
		t.Error("No should stop the click")
	}
	c = answer(t, wb, path, c.send("click", "Drop", nil), "Na pewno usunąć?", "A2")
	if target.dropped != 1 {
		t.Error("Yes should run the click")
	}
	// A menu item the same way.
	c = answer(t, wb, path, c.send("click", "Wipe", nil), "Wyczyścić wszystko?", "A2")
	if target.wiped != 1 {
		t.Error("Yes should run the menu item")
	}
	// The file list asks before deleting.
	c.arg = "remove:0:a.pdf"
	c = answer(t, wb, path, c.send("element", "Docs", nil), "Usunąć ten plik?", "A1", "a.pdf", "sf-tone-warning",
		`<path d="M3 6h18"/>`, ">Zostaw</button>") // consent to deletion has a bin, answers „Usuń” ("Delete") and „Zostaw” ("Keep")
	if len(target.Docs.Items) != 2 {
		t.Error("No should keep the file")
	}
	c.arg = "remove:1:b.pdf" // the name of the file that was clicked, not the first one
	c = answer(t, wb, path, c.send("element", "Docs", nil), "Usunąć ten plik?", "A1", "b.pdf")
	c.arg = "remove:0:a.pdf"
	c = answer(t, wb, path, c.send("element", "Docs", nil), "Usunąć ten plik?", "A2", "a.pdf")
	if len(target.Docs.Items) != 1 || target.Docs.Items[0].Name != "b.pdf" {
		t.Errorf("Yes should remove the file: %v", target.Docs.Items)
	}
	// Grid: a question from the program (in braces), about the row the user is on.
	target.Rows.Selected = 1
	c.arg = "delete:1"
	answer(t, wb, path, c.send("element", "Rows", nil), "Usunąć wiersz „drugi”?", "A2")
	if len(target.Rows.Rows) != 1 || target.Rows.Rows[0].Name != "pierwszy" {
		t.Errorf("Yes should remove the row: %v", target.Rows.Rows)
	}

	// Without App (preview, Bind alone) there is no window: the action goes without a question.
	plain := &askBeforeTarget{}
	rt, err := Bind(form, plain)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	lc := (&web{t: t, srv: srv}).client("/", (&liveClient{t: t, srv: srv}).get("/"))
	lc.path = ""
	lc.send("click", "Drop", nil)
	if plain.dropped != 1 {
		t.Error("without an App the click should run without asking")
	}
}

// REQ: CTL-049
func TestConfirmChecked(t *testing.T) {
	for source, code := range map[string]string{
		`<grid name="T" confirmdelete="Usunąć?"><column field="A" caption="A"/></grid>`: CodeConflict,
		`<edit name="E" caption="E" confirm="Na pewno?"/>`:                              CodeUnknownAttribute,
		`<button name="B" caption="B" confirmskip="true"/>`:                             CodeConflict,
		`<button name="B" caption="B" confirmyes="Usuń"/>`:                              CodeConflict,
		`<button name="B" caption="B" confirm="?" confirmanswers="yes"/>`:               CodeBadValue,
		`<button name="B" caption="B" confirm="?" confirmyes="X" confirmno="X"/>`:       CodeConflict,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: want %s, got %v", source, code, err)
		}
	}
}

const skipForm = `<form name="SkipForm">
  <menu>
    <submenu caption="Plik">
      <menuitem name="Again" caption="Przywróć pytania" type="askagain"/>
    </submenu>
  </menu>
  <buttons>
    <button name="Drop" caption="Usuń" confirm="Na pewno usunąć?" confirmskip="true" onclick="DropClick"/>
    <button name="Plain" caption="Wyczyść" confirm="Wyczyścić?" onclick="PlainClick"/>
  </buttons>
</form>`

type skipTarget struct {
	Again          MenuItem
	Drop, Plain    Button
	dropped, plain int
}

func (f *skipTarget) DropClick()  { f.dropped++ }
func (f *skipTarget) PlainClick() { f.plain++ }

// The field „Nie pokazuj więcej tego komunikatu” ("Do not show this message again", ADR 0040 points 6–9): only with
// confirmskip, it remembers the consent, not the refusal, in the owner's application settings; askagain restores the
// questions.
// REQ: CTL-056
func TestConfirmSkip(t *testing.T) {
	form, err := Parse(strings.NewReader(skipForm))
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range form.Contract.Handlers {
		if h.Name == actionMethod {
			t.Error("askagain alone should not ask the program for an Action method")
		}
	}
	target := &skipTarget{}
	store := FileSettings(t.TempDir())
	app := NewApp("pl")
	app.Settings = store
	if _, err := app.Add(form, target); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, path, _ := wb.open("/SkipForm/")

	// reply opens the question window, checks the field, answers (with the field checked or not) and goes back to the
	// form.
	reply := func(got eventResponse, field bool, button string, tick bool) {
		t.Helper()
		askPath := resolve(path, got.Go)
		if !strings.HasPrefix(askPath, "/SformAsk/") {
			t.Fatalf("the action should ask first, got %+v", got)
		}
		ask, _, page := wb.open(askPath)
		shown := strings.Contains(page, "Nie pokazuj więcej tego komunikatu") && !strings.Contains(page, `data-sf-node="Skip" hidden`)
		if shown != field {
			t.Errorf("the field shown: %v, want %v", shown, field)
		}
		ask.send("click", button, map[string]any{"Skip": tick})
		c, _, _ = wb.open(path)
		c.send("sync", "", nil)
	}
	asks := func(name string) bool {
		t.Helper()
		got := c.send("click", name, nil)
		if got.Go == "" {
			return false
		}
		reply(got, name == "Drop", "A2", false)
		return true
	}

	// Without confirmskip there is no field; „Nie” ("No") with the field checked remembers nothing.
	reply(c.send("click", "Plain", nil), false, "A2", false)
	reply(c.send("click", "Drop", nil), true, "A1", true)
	if target.dropped != 0 || !asks("Drop") {
		t.Fatal("No with the field ticked should neither act nor remember")
	}
	// „Tak” ("Yes") with the field checked: the action goes and from then on without a question, also in a new window
	// and after a restart.
	reply(c.send("click", "Drop", nil), true, "A2", true)
	before := target.dropped
	if asks("Drop") || target.dropped != before+1 {
		t.Errorf("the remembered question should not be asked again (dropped %d)", target.dropped)
	}
	if data, _ := store.Load("local", appSettings); !strings.Contains(string(data), `"skipped"`) {
		t.Errorf("the store keeps %s", data)
	}
	app.stored = nil // as after a restart
	if asks("Drop") {
		t.Error("the consent should come back from the store")
	}
	// Another question (without confirmskip) still asks.
	if !asks("Plain") {
		t.Error("another question should still be asked")
	}
	// askagain restores the questions, says so with a window with "OK" and does not call the program.
	got := c.send("click", "Again", nil)
	info := resolve(path, got.Go)
	if !strings.HasPrefix(info, "/SformAsk/") {
		t.Fatalf("askagain should tell the user, got %+v", got)
	}
	ok, _, page := wb.open(info)
	if !strings.Contains(page, "Pominięte pytania znów będą zadawane.") || !strings.Contains(page, ">OK</button>") || strings.Contains(page, ">Tak</button>") {
		t.Errorf("the notice window:\n%s", page)
	}
	ok.send("click", "A1", nil)
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)
	if !asks("Drop") {
		t.Error("after askagain the question should be asked again")
	}
	// A change of the fixed text in the file is a different question.
	app.skip("local", "SkipForm\x1fDrop\x1fconfirm\x1fNa pewno usunąć?")
	changed := &Runtime{form: &Form{Root: &Node{attrs: map[string]Value{"name": {Raw: "SkipForm"}}}}}
	n := &Node{attrs: map[string]Value{"name": {Raw: "Drop"}, "confirm": {Raw: "Usunąć na pewno?"}}}
	if app.skipped("local", changed.questionKey(n, "confirm")) {
		t.Error("a changed question should be asked again")
	}
}

const answersForm = `<form name="AnswersForm">
  <files name="Docs" caption="Pliki" confirmdelete="Usunąć plik?" confirmanswers="okcancel"/>
  <buttons>
    <button name="Drop" caption="Usuń" confirm="Usunąć tabelę?" confirmyes="Usuń tabelę" confirmno="{KeepText}" confirmskip="true" onclick="DropClick"/>
    <button name="Half" caption="Wyślij" confirm="Wysłać?" confirmanswers="okcancel" confirmyes="Wyślij" onclick="HalfClick"/>
  </buttons>
</form>`

type answersTarget struct {
	Docs        Files
	Drop, Half  Button
	dropped, ok int
}

func (f *answersTarget) DropClick()       { f.dropped++ }
func (f *answersTarget) HalfClick()       { f.ok++ }
func (f *answersTarget) KeepText() string { return "Zostaw" }

// Chosen answers (ADR 0040 points 12–14): a pair from the program's language or own texts, also from braces; the
// default stays the refusal, and the consent is the first button from the right before it.
// REQ: CTL-057
func TestConfirmAnswers(t *testing.T) {
	form, err := Parse(strings.NewReader(answersForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &answersTarget{}
	target.Docs.Items = []Attachment{{Name: "a.pdf", Data: []byte("a")}}
	app := NewApp("pl")
	if _, err := app.Add(form, target); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, path, _ := wb.open("/AnswersForm/")

	// reply checks the texts of both buttons and that the default is the refusal (A1), then answers.
	reply := func(got eventResponse, yes, no, button string) {
		t.Helper()
		askPath := resolve(path, got.Go)
		if !strings.HasPrefix(askPath, "/SformAsk/") {
			t.Fatalf("the action should ask first, got %+v", got)
		}
		ask, _, page := wb.open(askPath)
		if !strings.Contains(page, `data-default`) {
			t.Error("the window should have a default answer")
		}
		// A1, the default, stands at the end (the same layout as in answer above).
		if i, j := strings.Index(page, ">"+yes+"</button>"), strings.Index(page, ">"+no+"</button>"); i < 0 || j < 0 || i > j {
			t.Errorf("the window should offer %q before the default %q:\n%s", yes, no, page)
		}
		ask.send("click", button, nil)
		c, _, _ = wb.open(path)
		c.send("sync", "", nil)
	}

	reply(c.send("click", "Drop", nil), "Usuń tabelę", "Zostaw", "A1")
	if target.dropped != 0 {
		t.Error("the refusal should stop the click")
	}
	reply(c.send("click", "Drop", nil), "Usuń tabelę", "Zostaw", "A2")
	if target.dropped != 1 {
		t.Error("the own consent text should run the click")
	}
	reply(c.send("click", "Half", nil), "Wyślij", "Anuluj", "A2")
	if target.ok != 1 {
		t.Error("confirmyes with okcancel should run the click")
	}
	c.arg = "remove:0:a.pdf"
	reply(c.send("element", "Docs", nil), "OK", "Anuluj", "A2")
	if len(target.Docs.Items) != 0 {
		t.Error("OK should remove the file")
	}

	// Permanent consent depends on the answers written in the file: other answers are a different question.
	rt := &Runtime{form: form}
	drop := form.byKey["Drop"]
	key := rt.questionKey(drop, "confirm")
	other := *drop
	other.attrs = maps.Clone(drop.attrs)
	other.attrs["confirmyes"] = Value{Raw: "Skasuj"}
	if key == rt.questionKey(&other, "confirm") {
		t.Error("changed answers should make another question")
	}
}

// A question asked by the program (Window.Ask, ADR 0040 point 15): the same answers, refusal by default and the
// field „Nie pokazuj więcej” ("Do not show again") with a key from the caller, restored by App.AskAgain.
// REQ: CTL-058
func TestWindowConfirm(t *testing.T) {
	var got []bool
	p := &scripted{listens: map[string][]Listen{"Tables": {{"Drop", "click"}}}}
	p.on = func(w *Window, element, event string, args Args) error {
		ok := w.Ask(Question{Text: "Usunąć tabelę?", Answers: "okcancel", Yes: "Usuń tabelę", Skip: "Tables/Usunąć tabelę?"}).Reply == ReplyYes
		p.mu.Lock()
		got = append(got, ok)
		p.mu.Unlock()
		return nil
	}
	c, wb := startProgram(t, p, `<form name="Tables"><buttons><button name="Drop" caption="Usuń"/></buttons></form>`)
	path := c.path
	reply := func(resp eventResponse, button string, tick bool) {
		t.Helper()
		askPath := resolve(path, resp.Go)
		if !strings.HasPrefix(askPath, "/SformAsk/") {
			t.Fatalf("Ask should open the question, got %+v", resp)
		}
		ask, _, page := wb.open(askPath)
		if i, j := strings.Index(page, ">Usuń tabelę</button>"), strings.Index(page, ">Anuluj</button>"); i < 0 || j < i ||
			!strings.Contains(page, "Nie pokazuj więcej tego komunikatu") {
			t.Errorf("the question window:\n%s", page)
		}
		ask.send("click", button, map[string]any{"Skip": tick})
		c, _, _ = wb.open(path)
		c.send("sync", "", nil)
	}
	last := func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		return len(got) > 0 && got[len(got)-1]
	}

	reply(c.send("click", "Drop", nil), "A1", true)
	if last() {
		t.Error("Cancel should give false")
	}
	reply(c.send("click", "Drop", nil), "A2", true)
	if !last() {
		t.Error("the consent should give true")
	}
	if resp := c.send("click", "Drop", nil); resp.Go != "" || !last() || len(got) != 3 {
		t.Errorf("a question agreed to for good should give true without a window: %+v, %v", resp, got)
	}
	wb.app.AskAgain("local")
	reply(c.send("click", "Drop", nil), "A1", false)
	if last() {
		t.Error("after AskAgain the question should be asked again")
	}
	// Without App there is no window: consent.
	if (&Window{}).Ask(Question{Text: "?"}).Reply != ReplyYes {
		t.Error("outside an App Ask should give the consent")
	}
}

// REQ: CTL-070
// REQ: CTL-074
func TestWindowAsk(t *testing.T) {
	var q Question
	var got []Reply
	var choices []string
	p := &scripted{listens: map[string][]Listen{"Tables": {{"Drop", "click"}}}}
	p.on = func(w *Window, element, event string, args Args) error {
		resp := w.Ask(q)
		r := resp.Reply
		choices = append(choices, resp.Choice)
		p.mu.Lock()
		got = append(got, r)
		p.mu.Unlock()
		return nil
	}
	c, wb := startProgram(t, p, `<form name="Tables"><buttons><button name="Drop" caption="Usuń"/></buttons></form>`)
	path := c.path
	// ask opens the window, checks its buttons from the left and clicks one; returns the window's page.
	ask := func(buttons []string, click string, tick bool) string {
		t.Helper()
		resp := c.send("click", "Drop", nil)
		askPath := resolve(path, resp.Go)
		if !strings.HasPrefix(askPath, "/SformAsk/") {
			t.Fatalf("Ask should open the window, got %+v", resp)
		}
		win, _, page := wb.open(askPath)
		at := -1
		for _, b := range buttons {
			i := strings.Index(page, ">"+b+"</button>")
			if i < at {
				t.Errorf("button %q out of order:\n%s", b, page)
			}
			at = i
		}
		if strings.Count(page, `data-sf-button="A`)-strings.Count(page, " hidden></button>") != len(buttons) {
			t.Errorf("want buttons %v:\n%s", buttons, page)
		}
		// The last button is the safe answer: the default (Enter) and the one Esc gives.
		last := buttons[len(buttons)-1]
		icon := `(?:<svg[^>]*>.*?</svg>)?` // icon of the answer's role (ADR 0040 point 22)
		if !regexp.MustCompile(`data-default[^>]*data-cancel[^>]*>`+icon+last+`</button>`).MatchString(page) &&
			!regexp.MustCompile(`data-cancel[^>]*data-default[^>]*>`+icon+last+`</button>`).MatchString(page) {
			t.Errorf("%q should be the default and the Esc answer:\n%s", last, page)
		}
		win.send("click", click, map[string]any{"Skip": tick})
		c, _, _ = wb.open(path)
		c.send("sync", "", nil)
		return page
	}
	last := func() Reply {
		p.mu.Lock()
		defer p.mu.Unlock()
		return got[len(got)-1]
	}

	q = Question{Text: "Zapisano.", Title: "Eksport", Kind: "info", Answers: "ok"}
	page := ask([]string{"OK"}, "A1", false)
	if !strings.Contains(page, `<h1 class="sf-title">Eksport</h1>`) || !strings.Contains(page, `sf-note sf-tone-info`) {
		t.Errorf("title and kind:\n%s", page)
	}
	if last() != ReplyYes {
		t.Errorf("OK of a message: %v", last())
	}

	q = Question{Text: "Zapisać zmiany?", Kind: "warning", Answers: "yesnocancel", Cancel: "Wróć", Skip: "Tables/save"}
	if page = ask([]string{"Tak", "Nie", "Wróć"}, "A1", true); !strings.Contains(page, "sf-tone-warning") || !strings.Contains(page, "Nie pokazuj więcej") {
		t.Errorf("warning with skip:\n%s", page)
	}
	if last() != ReplyCancel {
		t.Errorf("Cancel of three: %v", last())
	}
	if ask([]string{"Tak", "Nie", "Wróć"}, "A2", true); last() != ReplyNo {
		t.Errorf("No of three: %v", last())
	}
	if ask([]string{"Tak", "Nie", "Wróć"}, "A3", true); last() != ReplyYes {
		t.Errorf("Yes of three: %v", last())
	}
	if resp := c.send("click", "Drop", nil); resp.Go != "" || last() != ReplyYes || len(got) != 5 {
		t.Errorf("a question agreed to for good should give yes without a window: %+v, %v", resp, got)
	}

	q = Question{Text: "Usunąć?", Kind: "error", Title: ""}
	if page = ask([]string{"Tak", "Nie"}, "A1", false); strings.Contains(page, "sf-title") || !strings.Contains(page, "sf-tone-danger") {
		t.Errorf("error without a title:\n%s", page)
	}
	if last() != ReplyNo {
		t.Errorf("No of two: %v", last())
	}
	q = Question{Text: "Na pewno?", Kind: "zzz"}
	if page = ask([]string{"Tak", "Nie"}, "A2", false); !strings.Contains(page, "sf-tone-neutral") {
		t.Errorf("an unknown kind should still show a question:\n%s", page)
	}
	if last() != ReplyYes {
		t.Errorf("Yes of two: %v", last())
	}
	// Two identical texts: the answers cannot be told apart, so the safe one without a window.
	q = Question{Text: "?", Answers: "yesnocancel", No: "Tak"}
	if resp := c.send("click", "Drop", nil); resp.Go != "" || last() != ReplyCancel {
		t.Errorf("same texts: %+v, %v", resp, last())
	}
	// Own answers in the given order; the last one is safe, the default and under Esc.
	q = Question{Text: "W jakim formacie?", Title: "Eksport", Choices: []string{"PDF", "XML", "Anuluj"}}
	if page = ask([]string{"PDF", "XML", "Anuluj"}, "A2", false); !strings.Contains(page, "Eksport") {
		t.Errorf("own answers:\n%s", page)
	}
	if last() != ReplyYes || choices[len(choices)-1] != "XML" {
		t.Errorf("choice XML: %v %q", last(), choices[len(choices)-1])
	}
	if ask([]string{"PDF", "XML", "Anuluj"}, "A1", false); last() != ReplyNo || choices[len(choices)-1] != "Anuluj" {
		t.Errorf("the safe choice: %v %q", last(), choices[len(choices)-1])
	}
	// Deletion (CTL-074): question, texts and bin from the library, the thing in a separate line; Esc keeps it.
	q = Question{Kind: "delete", Subject: "Faktura FV/032"}
	page = ask([]string{"Usuń", "Zostaw"}, "A1", false)
	for _, want := range []string{">Czy usunąć?</p>", ">Faktura FV/032</p>", "sf-tone-warning", `<path d="M3 6h18"/>`} {
		if !strings.Contains(page, want) {
			t.Errorf("a delete question should show %q:\n%s", want, page)
		}
	}
	if last() != ReplyNo {
		t.Errorf("Keep of a delete question: %v", last())
	}
	// Own texts take precedence, a chosen set stays with its own texts.
	q = Question{Kind: "delete", Text: "Usunąć klienta?", Answers: "okcancel"}
	if page = ask([]string{"OK", "Anuluj"}, "A2", false); !strings.Contains(page, ">Usunąć klienta?</p>") || strings.Contains(page, ">Zostaw</button>") {
		t.Errorf("own text of a delete question:\n%s", page)
	}
	if last() != ReplyYes {
		t.Errorf("OK of a delete question: %v", last())
	}
	if (&Window{}).Ask(Question{Text: "?", Answers: "yesnocancel"}).Reply != ReplyYes {
		t.Error("outside an App Ask should give ReplyYes")
	}
	if r := (&Window{}).Ask(Question{Text: "?", Choices: []string{"A", "B"}}); r.Reply != ReplyYes || r.Choice != "A" {
		t.Errorf("outside an App Ask with Choices: %+v", r)
	}
	for _, bad := range []Question{
		{Text: "?", Choices: []string{"1", "2", "3", "4", "5"}},
		{Text: "?", Choices: []string{"A", "B"}, Skip: "x"},
		{Text: "?", Reason: true, Skip: "x"},
		{Text: "?", Reason: true, Choices: []string{"A"}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Ask(%+v) should panic", bad)
				}
			}()
			(&Window{}).Ask(bad)
		}()
	}
}

// The picture of the kind takes the style sheet from the window's server, because the page does not let in data:
// images (CSP).
// REQ: CTL-070
func TestChooseIcons(t *testing.T) {
	c, _ := newCalendar(t)
	css := c.get("/sform.css")
	if strings.Contains(css, "data:image") {
		t.Error("the stylesheet uses a data: image, which the page's CSP blocks")
	}
	for _, name := range []string{"info", "warning", "error", "help"} {
		if !strings.Contains(css, `url("icon/`+name+`.svg")`) {
			t.Errorf("the stylesheet lacks icon/%s.svg", name)
		}
		if svg := c.get("/icon/" + name + ".svg"); !strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg"`) || !strings.Contains(svg, "<path") {
			t.Errorf("icon/%s.svg: %s", name, svg)
		}
	}
	resp, err := http.Get(c.srv.URL + "/icon/nothing.svg")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("an unknown icon: %s", resp.Status)
	}
}
