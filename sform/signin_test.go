package sform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const signInForm = `<form name="SignIn" caption="Logowanie">
  <edit name="Who" caption="Kto"/>
  <buttons><button name="Enter" caption="Zaloguj" onclick="EnterClick"/></buttons>
</form>`

const startForm = `<form name="Start" caption="Start">
  <buttons><button name="Leave" caption="Wyloguj" onclick="LeaveClick"/></buttons>
</form>`

// browserSession is the program's browser session: a guest or a signed-in person.
type browserSession struct {
	mu     sync.Mutex
	person string
}

func (s *browserSession) who() string  { s.mu.Lock(); defer s.mu.Unlock(); return s.person }
func (s *browserSession) set(p string) { s.mu.Lock(); s.person = p; s.mu.Unlock() }

type signInTarget struct {
	Window Window
	Who    Edit
	Enter  Button
	s      *browserSession
}

func (f *signInTarget) EnterClick() {
	f.Window.Owner().(*browserSession).set(f.Who.Value) // the same session the constructor got
	f.Window.Restart()
}

type startTarget struct {
	Window Window
	Leave  Button
	s      *browserSession
}

func (f *startTarget) LeaveClick() { f.s.set(""); f.Window.Restart() }

// REQ: APP-018
func TestSignInWithOwnWindow(t *testing.T) {
	sessions := map[string]*browserSession{}
	var mu sync.Mutex
	app := NewApp("pl")
	app.Owner = func(r *http.Request) (string, any, bool) {
		key := r.Header.Get("X-User") // here: the key of the browser session
		mu.Lock()
		defer mu.Unlock()
		if sessions[key] == nil {
			sessions[key] = &browserSession{}
		}
		return key, sessions[key], true
	}
	app.Guard = func(owner any, form string) string {
		signed := owner.(*browserSession).who() != ""
		switch {
		case !signed && form != "SignIn":
			return "SignIn"
		case signed && form == "SignIn":
			return "Start"
		}
		return ""
	}
	app.SettingsOwner = func(owner any) string {
		if p := owner.(*browserSession).who(); p != "" {
			return "person:" + p
		}
		return ""
	}
	start, _ := Parse(strings.NewReader(startForm))
	signIn, _ := Parse(strings.NewReader(signInForm))
	if err := Register(app, start, func(c *Create) (*startTarget, error) { return &startTarget{s: c.Owner.(*browserSession)}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := RegisterSingle(app, signIn, func(c *Create) (*signInTarget, error) { return &signInTarget{s: c.Owner.(*browserSession)}, nil }); err != nil {
		t.Fatal(err)
	}
	wb := &web{t: t, app: app, user: "browser-1"}
	wb.srv = httptest.NewServer(app.Handler())
	t.Cleanup(wb.srv.Close)

	// Guest: the start of the application and the address of the start window lead to the sign-in.
	_, at, page := wb.open("/")
	if !strings.HasPrefix(at, "/SignIn/") || !strings.Contains(page, "Logowanie") {
		t.Fatalf("a guest should get the sign-in window: %s", at)
	}
	if _, at2, _ := wb.open("/Start/"); !strings.HasPrefix(at2, "/SignIn/") {
		t.Fatalf("the start window by its address: %s", at2)
	}
	c, _, _ := wb.open(at)
	c.send("change", "Who", map[string]any{"Who": "anna"})
	resp := c.send("click", "Enter", nil)
	if resp.Go != "../../" {
		t.Fatalf("signing in should lead to the start: %+v", resp)
	}
	if code, _, _ := wb.do("GET", at); code == http.StatusOK {
		t.Error("the sign-in window should be closed")
	}
	// Person: the start is the start window, and the sign-in leads to it.
	home, homeAt, _ := wb.open(resolve(at, resp.Go))
	if !strings.HasPrefix(homeAt, "/Start/") {
		t.Fatalf("a person should get the start window: %s", homeAt)
	}
	if _, at3, _ := wb.open("/SignIn/"); !strings.HasPrefix(at3, "/Start/") {
		t.Errorf("the sign-in window for a person: %s", at3)
	}
	rt := app.instances[strings.Split(homeAt, "/")[2]]
	if rt.settingsOwner() != "person:anna" {
		t.Errorf("settings belong to %q", rt.settingsOwner())
	}
	// Signing out closes the session's windows; the old page of the start window leads to the sign-in.
	if resp := home.send("click", "Leave", nil); resp.Go != "../../" {
		t.Fatalf("signing out: %+v", resp)
	}
	if rt.settingsOwner() != "browser-1" {
		t.Errorf("a guest's settings belong to %q", rt.settingsOwner())
	}
	if _, at4, _ := wb.open("/"); !strings.HasPrefix(at4, "/SignIn/") {
		t.Errorf("after signing out: %s", at4)
	}
	// A window its owner may no longer use passes the event on.
	sessions["browser-1"].set("")
	_, other, _ := wb.open("/SignIn/")
	sessions["browser-1"].set("piotr")
	if code, loc, _ := wb.do("GET", other); code != http.StatusSeeOther || loc != "../../Start/" {
		t.Errorf("an open window the owner may not use: %d %q", code, loc)
	}
	if code, _, body := wb.do("POST", other+"event"); code != http.StatusOK || !strings.Contains(body, `"go":"../../Start/"`) {
		t.Errorf("an event of such a window: %d %s", code, body)
	}
}
