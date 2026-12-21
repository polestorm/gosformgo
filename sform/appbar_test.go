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
