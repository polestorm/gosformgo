package sform

import (
	"net/http/httptest"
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

// answer otwiera okno pytania, do którego zdarzenie przeniosło stronę, odpowiada i wraca do formularza.
func answer(t *testing.T, wb *web, path string, got eventResponse, question, button string) *liveClient {
	t.Helper()
	askPath := resolve(path, got.Go)
	if !strings.HasPrefix(askPath, "/SformAsk/") {
		t.Fatalf("the action should ask first, got %+v", got)
	}
	ask, _, page := wb.open(askPath)
	if !strings.Contains(page, question) || !strings.Contains(page, ">Tak</button>") || !strings.Contains(page, ">Nie</button>") {
		t.Errorf("the question window lacks %q or its answers", question)
	}
	if !strings.Contains(page, `data-default`) || strings.Index(page, ">Tak</button>") > strings.Index(page, ">Nie</button>") {
		t.Error("No should be the default answer, at the end")
	}
	ask.send("click", button, nil)
	c, _, _ := wb.open(path)
	c.send("sync", "", nil)
	return c
}

// REQ: CTL-049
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

	// Przycisk: „Nie” (A1, domyślne) zostawia wszystko, „Tak” (A2) puszcza procedurę.
	c = answer(t, wb, path, c.send("click", "Drop", nil), "Na pewno usunąć?", "A1")
	if target.dropped != 0 {
		t.Error("No should stop the click")
	}
	c = answer(t, wb, path, c.send("click", "Drop", nil), "Na pewno usunąć?", "A2")
	if target.dropped != 1 {
		t.Error("Yes should run the click")
	}
	// Pozycja menu tak samo.
	c = answer(t, wb, path, c.send("click", "Wipe", nil), "Wyczyścić wszystko?", "A2")
	if target.wiped != 1 {
		t.Error("Yes should run the menu item")
	}
	// Lista plików pyta przed usunięciem.
	c.arg = "remove:0:a.pdf"
	c = answer(t, wb, path, c.send("element", "Docs", nil), "Usunąć ten plik?", "A1")
	if len(target.Docs.Items) != 2 {
		t.Error("No should keep the file")
	}
	c.arg = "remove:0:a.pdf"
	c = answer(t, wb, path, c.send("element", "Docs", nil), "Usunąć ten plik?", "A2")
	if len(target.Docs.Items) != 1 || target.Docs.Items[0].Name != "b.pdf" {
		t.Errorf("Yes should remove the file: %v", target.Docs.Items)
	}
	// Tabela: pytanie od programu (w klamrach), o wiersz, w którym stoi użytkownik.
	target.Rows.Selected = 1
	c.arg = "delete:1"
	answer(t, wb, path, c.send("element", "Rows", nil), "Usunąć wiersz „drugi”?", "A2")
	if len(target.Rows.Rows) != 1 || target.Rows.Rows[0].Name != "pierwszy" {
		t.Errorf("Yes should remove the row: %v", target.Rows.Rows)
	}

	// Bez App (podgląd, samo Bind) okna nie ma: czynność idzie bez pytania.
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
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: want %s, got %v", source, code, err)
		}
	}
}
