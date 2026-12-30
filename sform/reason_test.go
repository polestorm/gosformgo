package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const reasonUser = `<form name="WithdrawForm">
  <buttons><button name="Withdraw" caption="Wycofaj" onclick="WithdrawClick"/></buttons>
</form>`

type reasonUserTarget struct {
	Window   Window
	Withdraw Button
	reason   string
	ok, done bool
}

func (f *reasonUserTarget) WithdrawClick() {
	r := f.Window.Ask(Question{Text: "Dlaczego wycofać dokument?", Reason: true})
	f.reason, f.ok = r.Reason, r.Reply == ReplyYes
	f.done = true
}

// REQ: APP-010
func TestAskReasonNeedsAReason(t *testing.T) {
	form, err := Parse(strings.NewReader(reasonUser))
	if err != nil {
		t.Fatal(err)
	}
	target := &reasonUserTarget{}
	app := NewApp("pl")
	if _, err := app.Add(form, target); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, srv: httptest.NewServer(app.Handler())}
	t.Cleanup(wb.srv.Close)
	c, path, _ := wb.open("/WithdrawForm/")

	ask := func() (*liveClient, string) {
		askPath := resolve(path, c.send("click", "Withdraw", nil).Go)
		if !strings.HasPrefix(askPath, "/SformReason/") {
			t.Fatalf("Ask with Reason should show the reason window, got %q", askPath)
		}
		w, _, page := wb.open(askPath)
		for _, want := range []string{"Dlaczego wycofać dokument?", ">Powód", "OK</button>", "Anuluj</button>", "sf-tone-neutral", "<svg"} {
			if !strings.Contains(page, want) {
				t.Errorf("the reason window lacks %q", want)
			}
		}
		return w, askPath
	}
	back := func() {
		c, _, _ = wb.open(path)
		c.send("sync", "", nil)
	}

	// Without a reason, OK does not close the window.
	w, askPath := ask()
	if got := w.send("click", "Ok", map[string]any{"Reason": "  "}); resolve(askPath, got.Go) == path {
		t.Fatal("OK without a reason should not close the window")
	}
	w.send("click", "Ok", map[string]any{"Reason": " Błąd w danych "})
	back()
	if !target.done || !target.ok || target.reason != "Błąd w danych" {
		t.Errorf("got %q, %v", target.reason, target.ok)
	}
	// Cancel returns an empty reason and false.
	target.done = false
	w, _ = ask()
	w.send("click", "Cancel", map[string]any{"Reason": "coś"})
	back()
	if !target.done || target.ok || target.reason != "" {
		t.Errorf("cancel: got %q, %v", target.reason, target.ok)
	}
}
