package sform

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// REQ: CTL-054
// TestDebugLog: <debug> istnieje na stronie tylko przy włączonym debugowaniu; Window.Debug dopisuje wiersze, okno
// trzyma 500 ostatnich i zwija się do jednego wiersza; drugi <debug> w formularzu to błąd pliku.
func TestDebugLog(t *testing.T) {
	const src = `<form name="F"><edit name="A" caption="A"/><debug lines="3"/></form>`
	off, _ := startProgram(t, &scripted{}, src)
	if strings.Contains(off.page(), "sf-debug") {
		t.Error("without App.Debug the log takes no room")
	}

	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var win *Window
	p := &scripted{listens: map[string][]Listen{"F": {{"F", "create"}}}}
	p.on = func(w *Window, _, event string, _ Args) error {
		win = w
		for i := range debugKept + 5 {
			w.Debug(fmt.Sprintf("wiersz %d", i))
		}
		w.Debug("ostatni\ni jeszcze jeden")
		return nil
	}
	app := NewApp("pl")
	app.Debug = true
	if err := app.AddProgram(p, form); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, _, _ := wb.open("/")
	html := c.page()
	if !strings.Contains(html, `class="sf-debug-log" role="log"`) || !strings.Contains(html, `data-sf-lines="3"`) ||
		!strings.Contains(html, "ostatni\ni jeszcze jeden</pre>") || strings.Contains(html, "wiersz 6\n") {
		t.Errorf("the log of the window:\n%s", html)
	}
	if lines, _ := win.rt.debug.shown(); len(lines) != debugKept {
		t.Errorf("the window keeps %d lines", len(lines))
	}
	// Zwinięty: jeden wiersz z ostatnim wpisem, a okno pamięta to przy następnym rysowaniu.
	if !strings.Contains(html, `<details class="sf-debug" data-sf-node="`) || !strings.Contains(html, " open>") {
		t.Errorf("the log starts unfolded:\n%s", html)
	}
	key := regexp.MustCompile(`<details class="sf-debug" data-sf-node="([^"]+)"`).FindStringSubmatch(html)[1]
	c.arg = "false"
	c.send("open", key, nil)
	if page := c.page(); strings.Contains(page, `class="sf-debug" data-sf-node="`+key+`" open`) ||
		!strings.Contains(page, `<span class="sf-debug-last">i jeszcze jeden</span>`) {
		t.Errorf("the folded log:\n%s", page)
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><debug/><debug/></form>`)); err == nil {
		t.Error("two <debug> in one form should be an error")
	}
}
