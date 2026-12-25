package sform

import (
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// REQ: CTL-055
// TestAppbar: pasek aplikacji pokazuje nazwę i wersję od programu, osobę tylko wtedy, gdy program ją podaje, style
// z App.Themes; wybór stylu obowiązuje w następnych oknach i trafia do magazynu ustawień, a zamknięcie zamyka okna
// użytkownika, woła App.Quit i prowadzi na stronę „aplikacja zamknięta”.
func TestAppbar(t *testing.T) {
	const src = `<form name="Main"><appbar><user/><themes/><close/></appbar><edit name="A" caption="A"/></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	store := FileSettings(t.TempDir())
	var quit atomic.Int32
	app := NewApp("pl")
	app.Name, app.Version, app.Themes, app.Settings = "Produkty", "0.3.1", []string{"storm", "laboratory"}, store
	// Style nazwane daje program (zwykle sform/styles); tu dwa jak z pakietu i jeden, którego nie ma na liście.
	app.Styles = []Style{{Name: "storm", Captions: map[string]string{"en": "Storm", "pl": "Burza"}}, {Name: "laboratory", Captions: map[string]string{"en": "Laboratory"}}, {Name: "coffee"}}
	app.Quit = func(any) { quit.Add(1) }
	if err := app.AddProgram(&scripted{}, form); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, _, page := wb.open("/")
	for _, want := range []string{`<span class="sf-appbar-name">Produkty</span>`, "0.3.1", `<option value="" selected>Jak w systemie</option>`,
		`<option value="storm">Burza</option>`, `data-sf-quit`} {
		if !strings.Contains(page, want) {
			t.Errorf("the bar lacks %s", want)
		}
	}
	if strings.Contains(page, "sf-appbar-user") || strings.Contains(page, `value="coffee"`) {
		t.Error("no user without App.User, and only the looks of App.Themes")
	}

	c.arg = "storm"
	c.send("theme", "", nil)
	c.arg = "coffee" // spoza listy: nic się nie zmienia
	c.send("theme", "", nil)
	if data, _ := store.Load("local", appSettings); !strings.Contains(string(data), `"storm"`) {
		t.Errorf("the store keeps %s", data)
	}
	app.stored = nil // jak po ponownym uruchomieniu: wybór wraca z magazynu
	if _, _, again := wb.open("/"); !strings.Contains(again, `data-sf-theme="storm"`) || !strings.Contains(again, `<option value="storm" selected>`) {
		t.Error("the next window should have the chosen look")
	}

	if resp := c.send("quit", "", nil); resp.Go != "../../"+closedPath {
		t.Errorf("after quit the page goes to %q", resp.Go)
	}
	if n := len(app.instances); n != 0 {
		t.Errorf("%d windows still open", n)
	}
	if _, _, body := wb.do("GET", "/"+closedPath); !strings.Contains(body, "Aplikacja została zamknięta") || !strings.Contains(body, "Produkty") {
		t.Errorf("the closed page:\n%s", body)
	}
	for i := 0; quit.Load() == 0 && i < 500; i++ {
		time.Sleep(time.Millisecond) // App.Quit biegnie we własnej gorutynie
	}
	if quit.Load() != 1 {
		t.Error("App.Quit was not called")
	}

	app.User = func(any) string { return "Anna Nowak" }
	if _, _, page := wb.open("/"); !strings.Contains(page, "Anna Nowak") {
		t.Error("the bar should show the user given by App.User")
	}
	for _, c := range [][3]string{{"1.0", "af35", "1.0 [af35]"}, {"", "af35+", "[af35+]"}, {"1.0", "", "1.0"}, {"", "", ""}} {
		if got := versionText(c[0], c[1]); got != c[2] {
			t.Errorf("versionText(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><appbar><close/><close/></appbar></form>`)); err == nil {
		t.Error("two <close> in one bar should be an error")
	}
}

// REQ: APP-017
// TestQuitCloses: z App.QuitCloses zamknięcie z paska zamyka okna użytkownika i woła App.Quit jak zwykle, ale
// odpowiedź każe stronie zamknąć okno (z tekstem na wypadek, gdy przeglądarka nie pozwoli) zamiast przejść na
// stronę zamknięcia; strony przechodzą bez nowych wpisów w historii. Bez opcji nic z tego.
func TestQuitCloses(t *testing.T) {
	const src = `<form name="Main"><appbar><close/></appbar><edit name="A" caption="A"/></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var quit atomic.Int32
	app := NewApp("pl")
	app.Name, app.QuitCloses = "Produkty", true
	app.Quit = func(any) { quit.Add(1) }
	if err := app.AddProgram(&scripted{}, form); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, _, page := wb.open("/")
	if !strings.Contains(page, " data-sf-replace") {
		t.Error("with QuitCloses the page should go on without new history entries")
	}
	resp := c.send("quit", "", nil)
	if resp.Go != "" || resp.Close == nil || resp.Close.Title != "Produkty" || resp.Close.Text != "Aplikacja została zamknięta. Możesz zamknąć to okno." {
		t.Errorf("after quit: go %q, close %+v", resp.Go, resp.Close)
	}
	if n := len(app.instances); n != 0 {
		t.Errorf("%d windows still open", n)
	}
	for i := 0; quit.Load() == 0 && i < 500; i++ {
		time.Sleep(time.Millisecond)
	}
	if quit.Load() != 1 {
		t.Error("App.Quit was not called")
	}

	app.QuitCloses = false
	c, _, page = wb.open("/")
	if strings.Contains(page, "data-sf-replace") {
		t.Error("without QuitCloses the page keeps its history")
	}
	if resp := c.send("quit", "", nil); resp.Close != nil || resp.Go == "" {
		t.Errorf("without QuitCloses: go %q, close %+v", resp.Go, resp.Close)
	}
}

// REQ: CTL-059
// TestQuitConfirm: <close confirm> pyta przed zamknięciem jak przycisk. Odmowa zostawia aplikację; zgoda zamyka ją
// w zdarzeniu odpowiedzi, więc stronę zamknięcia albo zamknięcie okna dostaje okno pytania. Zgoda z „Nie pokazuj
// więcej” obowiązuje dla całej aplikacji, a askagain ją przywraca.
func TestQuitConfirm(t *testing.T) {
	const src = `<form name="Main"><appbar><close confirm="Czy na pewno zamknąć program?" confirmskip="true"/></appbar><edit name="A" caption="A"/></form>`
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var quit atomic.Int32
	app := NewApp("pl")
	app.Quit = func(any) { quit.Add(1) }
	if err := app.AddProgram(&scripted{}, form); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	waitQuit := func(want int32) {
		t.Helper()
		for i := 0; quit.Load() < want && i < 500; i++ {
			time.Sleep(time.Millisecond)
		}
		if quit.Load() != want {
			t.Fatalf("App.Quit called %d times, want %d", quit.Load(), want)
		}
	}
	// asks: zamknięcie z paska otwiera okno pytania i odpowiada w nim; zwraca odpowiedź okna pytania.
	asks := func(button string, tick bool) eventResponse {
		t.Helper()
		c, path, _ := wb.open("/")
		got := c.send("quit", "", nil)
		askPath := resolve(path, got.Go)
		if !strings.HasPrefix(askPath, "/SformAsk/") {
			t.Fatalf("quit should ask first, got %+v", got)
		}
		ask, _, page := wb.open(askPath)
		if !strings.Contains(page, "Czy na pewno zamknąć program?") || !strings.Contains(page, "Nie pokazuj więcej tego komunikatu") {
			t.Errorf("the question window:\n%s", page)
		}
		return ask.send("click", button, map[string]any{"Skip": tick})
	}

	if resp := asks("A1", true); resp.Close != nil || strings.Contains(resp.Go, closedPath) {
		t.Errorf("No should leave the application open: %+v", resp)
	}
	time.Sleep(20 * time.Millisecond)
	if quit.Load() != 0 || len(app.instances) == 0 {
		t.Fatal("No should neither close the windows nor call App.Quit")
	}
	if resp := asks("A2", true); resp.Go != "../../"+closedPath {
		t.Errorf("Yes should send the question window to the closed page: %+v", resp)
	}
	waitQuit(1)
	for _, rt := range app.instances {
		t.Errorf("window %s still open", rt.path)
	}
	// Zgoda na stałe: następne zamknięcie bez pytania.
	c, _, _ := wb.open("/")
	if resp := c.send("quit", "", nil); resp.Go != "../../"+closedPath {
		t.Errorf("the remembered question should not be asked again: %+v", resp)
	}
	waitQuit(2)
	// askagain przywraca pytanie; z QuitCloses zgoda zamyka okno pytania.
	app.AskAgain("local")
	app.QuitCloses = true
	if resp := asks("A2", false); resp.Go != "" || resp.Close == nil {
		t.Errorf("with QuitCloses Yes should close the window: %+v", resp)
	}
	waitQuit(3)

	if _, err := Parse(strings.NewReader(`<form name="F"><appbar><close confirmskip="true"/></appbar></form>`)); err == nil {
		t.Error("confirmskip without confirm on <close> should be an error")
	}
}
