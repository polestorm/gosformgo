package sform

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// REQ: APP-016
// TestLastPageClosed: with App.LastPageClosed the page gets the address of the presence stream; the program calls the
// function once, when the owner's last page was closed and nobody came back within the grace period. Coming back within
// the grace period (a reload, a modal window) calls nothing, pages of another owner do not count, and without the
// function the pages open nothing.
func TestLastPageClosed(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="Main"><edit name="A" caption="A"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp("pl")
	app.Owner = func(r *http.Request) (string, any, bool) {
		u := r.Header.Get("X-User")
		return u, u, u != ""
	}
	closed := make(chan any, 4)
	app.LastPageClosed = func(owner any) { closed <- owner }
	app.presence.grace = 150 * time.Millisecond
	if err := app.AddProgram(&scripted{}, form); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)

	get := func(ctx context.Context, user, path string) *http.Response {
		req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+path, nil)
		req.Header.Set("X-User", user)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	resp := get(context.Background(), "anna", "/Main/")
	var page strings.Builder
	bufio.NewReader(resp.Body).WriteTo(&page)
	resp.Body.Close()
	if !strings.Contains(page.String(), `data-sf-presence="../../~presence"`) {
		t.Fatal("the page lacks the address of the presence stream")
	}
	// stream opens the stream like a page and returns what to close it with.
	stream := func(user string) func() {
		ctx, cancel := context.WithCancel(context.Background())
		resp := get(ctx, user, "/~presence")
		if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
			t.Fatalf("the stream answers %d %s", resp.StatusCode, ct)
		}
		bufio.NewReader(resp.Body).ReadString('\n') // the program has already counted the page
		return func() { cancel(); resp.Body.Close() }
	}
	quiet := func(d time.Duration) {
		t.Helper()
		select {
		case o := <-closed:
			t.Fatalf("LastPageClosed(%v) too early", o)
		case <-time.After(d):
		}
	}

	first, second := stream("anna"), stream("anna")
	other := stream("piotr")
	first()
	quiet(400 * time.Millisecond) // Anna's second page is open
	second()
	time.Sleep(30 * time.Millisecond)
	reload := stream("anna") // a reload within the grace period
	quiet(400 * time.Millisecond)
	reload()
	select {
	case o := <-closed:
		if o != "anna" {
			t.Errorf("LastPageClosed(%v), want anna", o)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no LastPageClosed after the last page of anna closed")
	}
	quiet(400 * time.Millisecond) // once, and Piotr's page is still open
	other()
	if o := <-closed; o != "piotr" {
		t.Errorf("LastPageClosed(%v), want piotr", o)
	}

	app.LastPageClosed = nil
	resp = get(context.Background(), "anna", "/Main/")
	page.Reset()
	bufio.NewReader(resp.Body).WriteTo(&page)
	resp.Body.Close()
	if strings.Contains(page.String(), "data-sf-presence") {
		t.Error("without LastPageClosed pages open no stream")
	}
	if resp := get(context.Background(), "anna", "/~presence"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("without LastPageClosed the stream answers %d", resp.StatusCode)
	}
}
