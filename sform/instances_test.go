package sform

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const hubForm = `<form name="HubForm" caption="Start">
  <buttons><button name="New" caption="Nowy" onclick="NewClick"/></buttons>
</form>`

const docForm = `<form name="DocForm" caption="Dokument" startover="true" oncreate="FormCreate">
  <edit name="Title" caption="Tytuł"/>
  <buttons>
    <button name="Ask" caption="Zapytaj" onclick="AskClick"/>
    <button name="Done" caption="Zamknij" onclick="DoneClick"/>
  </buttons>
</form>`

type hubTarget struct {
	Window Window
	New    Button
}

func (f *hubTarget) NewClick() { f.Window.Open("DocForm", "arg-7") }

type docTarget struct {
	Window     Window
	Title      Edit
	Ask, Done  Button
	owner, arg any
	answer     string
	answered   bool
}

// FormCreate fills the form after the file is loaded; the constructor only remembered the argument.
func (f *docTarget) FormCreate() {
	if f.arg != nil {
		f.Title.Value = fmt.Sprint(f.arg)
	}
}
func (f *docTarget) DoneClick() { f.Window.Close() }
func (f *docTarget) AskClick() {
	f.answer, f.answered = f.Window.Ask(Question{Text: "Usunąć dokument?", Choices: []string{"Tak", "Nie"}}).Choice, true
}

// web is the test's browser: it sends requests on behalf of the user and does not follow redirects by itself.
type web struct {
	t    *testing.T
	srv  *httptest.Server
	app  *App
	user string

	mu   sync.Mutex
	docs []*docTarget
	now  time.Time
}

// newInstances builds a program with a single-instance form (Hub) and a multi-instance form (Doc).
// owners turns on App.Owner: the owner is the value of the X-User header.
func newInstances(t *testing.T, owners bool) *web {
	t.Helper()
	wb := &web{t: t, now: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	app := NewApp("pl")
	app.now = func() time.Time { wb.mu.Lock(); defer wb.mu.Unlock(); return wb.now }
	if owners {
		wb.user = "anna"
		app.Owner = func(r *http.Request) (string, any, bool) {
			u := r.Header.Get("X-User")
			return u, "user:" + u, u != ""
		}
	}
	hub, err := Parse(strings.NewReader(hubForm))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Parse(strings.NewReader(docForm))
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterSingle(app, hub, func(c *Create) (*hubTarget, error) { return &hubTarget{}, nil }); err != nil {
		t.Fatal(err)
	}
	err = Register(app, doc, func(c *Create) (*docTarget, error) {
		if c.Owner == "user:nobody" {
			return nil, errors.New("Brak uprawnień do dokumentów")
		}
		f := &docTarget{owner: c.Owner, arg: c.Arg}
		wb.mu.Lock()
		wb.docs = append(wb.docs, f)
		wb.mu.Unlock()
		return f, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	wb.app = app
	wb.srv = httptest.NewServer(app.Handler())
	t.Cleanup(wb.srv.Close)
	return wb
}

func (wb *web) advance(d time.Duration) {
	wb.mu.Lock()
	wb.now = wb.now.Add(d)
	wb.mu.Unlock()
}

func (wb *web) doc(i int) *docTarget {
	wb.mu.Lock()
	defer wb.mu.Unlock()
	return wb.docs[i]
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// do sends one request; it returns the status code, the Location header and the body.
func (wb *web) do(method, path string, headers ...string) (int, string, string) {
	wb.t.Helper()
	req, _ := http.NewRequest(method, wb.srv.URL+path, nil)
	if wb.user != "" {
		req.Header.Set("X-User", wb.user)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		if headers[i] == "Host" {
			req.Host = headers[i+1]
		} else {
			req.Header.Set(headers[i], headers[i+1])
		}
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		wb.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Location"), string(body)
}

// resolve computes the address the browser would go to from from after getting the relative address to.
func resolve(from, to string) string {
	base, _ := url.Parse(from)
	ref, _ := url.Parse(to)
	return base.ResolveReference(ref).Path
}

var tokenRe = regexp.MustCompile(`data-token="([0-9a-f]+)" data-version="(\d+)"`)
var viewRe = regexp.MustCompile(`data-sf-view="(\d+)"`)

// open loads the page like a browser (follows redirects) and returns the form's event client,
// its final address and the page body.
func (wb *web) open(path string) (*liveClient, string, string) {
	wb.t.Helper()
	for range 5 {
		status, loc, body := wb.do("GET", path)
		if status == http.StatusSeeOther {
			path = resolve(path, loc)
			continue
		}
		if status != 200 {
			wb.t.Fatalf("GET %s: status %d, not a form page:\n%s", path, status, body)
		}
		return wb.client(path, body), path, body
	}
	wb.t.Fatalf("too many redirects from %s", path)
	return nil, "", ""
}

// client is a page already fetched from path, ready to send events, like the browser that shows it.
func (wb *web) client(path, body string) *liveClient {
	wb.t.Helper()
	m := tokenRe.FindStringSubmatch(body)
	if m == nil {
		wb.t.Fatalf("GET %s: not a form page:\n%s", path, body)
	}
	c := &liveClient{t: wb.t, srv: wb.srv, path: strings.TrimSuffix(path, "/"), token: m[1], user: wb.user}
	c.version, _ = strconv.ParseInt(m[2], 10, 64)
	return c
}

// REQ: APP-001
func TestRegisteredFormOpensAsInstances(t *testing.T) {
	wb := newInstances(t, false)
	a, pathA, _ := wb.open("/DocForm/")
	b, pathB, _ := wb.open("/DocForm/")
	if pathA == pathB || !regexp.MustCompile(`^/DocForm/[0-9a-f]{24}/$`).MatchString(pathA) {
		t.Fatalf("every opening should get an address of its own: %s, %s", pathA, pathB)
	}
	a.send("change", "Title", map[string]any{"Title": "pierwszy"})
	b.send("change", "Title", map[string]any{"Title": "drugi"})
	if wb.doc(0).Title.Value != "pierwszy" || wb.doc(1).Title.Value != "drugi" {
		t.Errorf("instances share state: %q, %q", wb.doc(0).Title.Value, wb.doc(1).Title.Value)
	}
	if _, _, page := wb.open(pathA); !strings.Contains(page, `value="pierwszy"`) || strings.Contains(page, "drugi") {
		t.Error("the page of an instance should show that instance")
	}
	// A mismatch between the program and the form shows at registration, not only at opening.
	type wrong struct{ Title Edit }
	form, _ := Parse(strings.NewReader(strings.Replace(docForm, "DocForm", "OtherForm", 1)))
	var bind *BindError
	if err := Register(wb.app, form, func(*Create) (*wrong, error) { return &wrong{}, nil }); !errors.As(err, &bind) {
		t.Errorf("a struct that does not fit the form should be refused at registration, got %v", err)
	}
}

// REQ: APP-002
func TestSingleFormHasOneInstancePerOwner(t *testing.T) {
	wb := newInstances(t, true)
	if status, loc, _ := wb.do("GET", "/"); status != http.StatusSeeOther || loc != "HubForm/" {
		t.Fatalf("the root should lead to the main form: %d %q", status, loc)
	}
	_, first, _ := wb.open("/")
	_, again, _ := wb.open("/HubForm/")
	wb.user = "piotr"
	_, other, _ := wb.open("/HubForm/")
	if first != again || first == other {
		t.Errorf("one instance for an owner, another for another owner: %s %s %s", first, again, other)
	}
}

// REQ: APP-003
func TestInstanceAnswersOnlyItsOwner(t *testing.T) {
	wb := newInstances(t, true)
	anna, path, _ := wb.open("/DocForm/")
	anna.send("change", "Title", map[string]any{"Title": "tajne Anny"})
	if wb.doc(0).owner != "user:anna" {
		t.Errorf("the constructor should get the owner's value, got %v", wb.doc(0).owner)
	}

	wb.user = "piotr"
	if status, _, body := wb.do("GET", path); status != http.StatusGone || strings.Contains(body, "tajne Anny") {
		t.Errorf("another owner got the instance: %d\n%s", status, body)
	}
	piotr := *anna
	piotr.user = "piotr"
	if got := piotr.send("change", "Title", map[string]any{"Title": "zmiana Piotra"}); got.Go != "./" || wb.doc(0).Title.Value != "tajne Anny" {
		t.Errorf("another owner changed the instance: %+v, %q", got, wb.doc(0).Title.Value)
	}

	// Nobody logged in: 401 or the login address given by the program.
	wb.user = ""
	if status, _, _ := wb.do("GET", path); status != http.StatusUnauthorized {
		t.Errorf("no owner: status %d", status)
	}
	wb.app.Login = "/login"
	if status, loc, _ := wb.do("GET", path); status != http.StatusSeeOther || loc != "/login" {
		t.Errorf("no owner with a login address: %d %q", status, loc)
	}

	// The constructor refuses (permissions): a message instead of the form.
	wb.user = "nobody"
	if status, _, body := wb.do("GET", "/DocForm/"); status != 200 || !strings.Contains(body, "Brak uprawnień do dokumentów") || !strings.Contains(body, `href="../"`) {
		t.Errorf("a refusing constructor should give a message page: %d\n%s", status, body)
	}

	// Logging out closes the owner's instances.
	wb.app.CloseOwner("anna")
	wb.user = "anna"
	if status, _, _ := wb.do("GET", path); status != http.StatusGone {
		t.Errorf("after CloseOwner the instance should be gone: %d", status)
	}
}

// REQ: APP-003
func TestProgramWithoutOwnersIsLocalOnly(t *testing.T) {
	wb := newInstances(t, false)
	if status, _, _ := wb.do("GET", "/", "Host", "qms.example.com"); status != http.StatusForbidden {
		t.Errorf("a program without App.Owner answered a request from the network: %d", status)
	}
	wb = newInstances(t, true)
	if status, _, _ := wb.do("GET", "/", "Host", "qms.example.com"); status != http.StatusSeeOther {
		t.Errorf("a program with App.Owner should serve the network: %d", status)
	}
	if _, path, _ := wb.open("/DocForm/"); path == "" {
		t.Error("no instance")
	} else if status, _, _ := wb.do("GET", path, "Host", "qms.example.com"); status != 200 {
		t.Errorf("an instance of a program with owners should serve the network: %d", status)
	}
}

// REQ: APP-004
func TestOpenCreatesAnInstanceAndCloseRemovesIt(t *testing.T) {
	wb := newInstances(t, false)
	hub, hubPath, _ := wb.open("/")
	got := hub.send("click", "New", nil)
	docPath := resolve(hubPath, got.Go)
	if !strings.HasPrefix(docPath, "/DocForm/") {
		t.Fatalf("Open should send the page to a new instance, got %+v", got)
	}
	doc, _, page := wb.open(docPath)
	if !strings.Contains(page, `value="arg-7"`) {
		t.Errorf("the constructor should get the argument of Open:\n%s", page)
	}
	if got := hub.send("click", "New", nil); resolve(hubPath, got.Go) == docPath {
		t.Error("the second Open should create another instance")
	}
	// Close returns to the instance that opened it, and removes its own.
	if got := doc.send("click", "Done", nil); resolve(docPath, got.Go) != hubPath {
		t.Fatalf("Close should return to the opener %s, got %+v", hubPath, got)
	}
	if status, loc, _ := wb.do("GET", docPath); status != http.StatusSeeOther || resolve(docPath, loc) != hubPath {
		t.Errorf("the address of a closed instance should lead where Close led: %d %q", status, loc)
	}
	if got := doc.send("change", "Title", map[string]any{"Title": "x"}); got.Go != "./" {
		t.Errorf("an event for a closed instance should make the page reload: %+v", got)
	}
}

// REQ: APP-005
func TestIdleInstanceExpiresAndLimitsHold(t *testing.T) {
	wb := newInstances(t, false)
	wb.app.MaxPerOwner = 3
	doc, path, page := wb.open("/DocForm/")
	if !strings.Contains(page, `data-sf-idle="1800"`) {
		t.Errorf("the page should know when the instance expires:\n%s", page[:300])
	}
	// "Przedłuż" (extend) needs a token and moves the expiry later.
	wb.advance(29 * time.Minute)
	if status, _, _ := wb.do("POST", path+"touch"); status != http.StatusForbidden {
		t.Errorf("touch without the token: %d", status)
	}
	if status, _, _ := wb.do("POST", path+"touch", "X-Sform-Token", doc.token); status != http.StatusNoContent {
		t.Errorf("touch: %d", status)
	}
	wb.advance(29 * time.Minute)
	if _, _, page := wb.open(path); !strings.Contains(page, "sf-DocForm-Title") {
		t.Fatal("the instance expired although it was extended")
	}
	wb.advance(31 * time.Minute)
	wb.open("/HubForm/") // every creation of an instance cleans up the expired ones
	status, _, body := wb.do("GET", path)
	if status != http.StatusGone || !strings.Contains(body, "po dłuższej bezczynności") || !strings.Contains(body, `href="../../">Wróć do początku</a>`) {
		t.Errorf("an expired instance should give a message and a way back: %d\n%s", status, body)
	}
	if status, _, body := wb.do("GET", path+"sform.css"); status != 200 || !strings.Contains(body, ".sf-button") {
		t.Errorf("the message page needs its style sheet: %d", status)
	}
	if got := doc.send("change", "Title", map[string]any{"Title": "x"}); got.Go != "./" {
		t.Errorf("an event for an expired instance should make the page reload: %+v", got)
	}

	// The owner's instance limit: a message, not silent removal.
	hub, _, _ := wb.open("/HubForm/")
	wb.open("/DocForm/")
	wb.open("/DocForm/")
	if status, _, body := wb.do("GET", "/DocForm/"); status != 200 || !strings.Contains(body, "Za dużo otwartych formularzy") {
		t.Errorf("over the limit: %d\n%s", status, body)
	}
	if got := hub.send("click", "New", nil); got.Go != "" || !strings.Contains(got.Error, "Za dużo otwartych formularzy") {
		t.Errorf("Open over the limit should report it to the user: %+v", got)
	}
}

// REQ: APP-006
func TestLaterViewTakesOver(t *testing.T) {
	wb := newInstances(t, false)
	first, path, page := wb.open("/DocForm/")
	first.view = viewRe.FindStringSubmatch(page)[1]
	second, _, page := wb.open(path)
	second.view = viewRe.FindStringSubmatch(page)[1]
	if first.view == second.view {
		t.Fatalf("every load of the page should get a view number: %s", first.view)
	}
	if got := first.send("change", "Title", map[string]any{"Title": "stare okno"}); !got.Stale || wb.doc(0).Title.Value != "" {
		t.Errorf("the earlier view should be refused: %+v, %q", got, wb.doc(0).Title.Value)
	}
	if got := second.send("change", "Title", map[string]any{"Title": "nowe okno"}); got.Stale || wb.doc(0).Title.Value != "nowe okno" {
		t.Errorf("the later view should work: %+v", got)
	}
	// "Użyj tutaj" (use here) is a reload of the page: the old window is the last one again.
	first, _, page = wb.open(path)
	first.view = viewRe.FindStringSubmatch(page)[1]
	if got := first.send("change", "Title", map[string]any{"Title": "wróciłem"}); got.Stale {
		t.Error("after a reload the window should be the active one")
	}
	if got := second.send("change", "Title", map[string]any{"Title": "x"}); !got.Stale {
		t.Error("and the other one should not")
	}
}

// REQ: APP-007
func TestAskReturnsTheChosenAnswer(t *testing.T) {
	wb := newInstances(t, false)
	doc, docPath, _ := wb.open("/DocForm/")
	got := doc.send("click", "Ask", nil)
	askPath := resolve(docPath, got.Go)
	if !strings.HasPrefix(askPath, "/SformAsk/") {
		t.Fatalf("Ask should show the question window, got %+v", got)
	}
	ask, _, page := wb.open(askPath)
	for _, want := range []string{`<body class="sf-page sf-modal">`, "Usunąć dokument?", ">Tak</button>", ">Nie</button>"} {
		if !strings.Contains(page, want) {
			t.Errorf("the question page lacks %q:\n%s", want, page)
		}
	}
	if got := ask.send("click", "A1", nil); resolve(askPath, got.Go) != docPath {
		t.Fatalf("an answer should return to the asking form, got %+v", got)
	}
	doc, _, _ = wb.open(docPath)
	doc.send("sync", "", nil) // the answer comes when the procedure finishes its work
	if f := wb.doc(0); !f.answered || f.answer != "Nie" {
		t.Errorf("Ask returned %q (answered: %v)", f.answer, f.answered)
	}
	// A question window cannot be opened from an address, and a closed one does not stay in the program.
	if status, loc, _ := wb.do("GET", "/SformAsk/"); status != http.StatusSeeOther || loc != "../" {
		t.Errorf("the question form should not open by its address: %d %q", status, loc)
	}
	if status, _, _ := wb.do("GET", askPath); status != http.StatusSeeOther {
		t.Errorf("the closed question should lead back: %d", status)
	}
}

// REQ: APP-008
func TestStartOverRecreatesTheInstance(t *testing.T) {
	wb := newInstances(t, false)
	hub, hubPath, hubPage := wb.open("/")
	path := resolve(hubPath, hub.send("click", "New", nil).Go)
	doc, _, page := wb.open(path)
	if !strings.Contains(page, `data-sf-startover>Od nowa</button>`) || strings.Contains(hubPage, "data-sf-startover") {
		t.Fatal("only a form that asks for it should have the start-over button")
	}
	// Nothing changed: at once. After a change: only with a confirmation.
	if status, _, _ := wb.do("POST", path+"startover", "X-Sform-Token", doc.token); status != http.StatusNoContent {
		t.Fatalf("start over on an untouched form: %d", status)
	}
	doc, _, _ = wb.open(path)
	doc.send("change", "Title", map[string]any{"Title": "wpisane"})
	if status, _, _ := wb.do("POST", path+"startover", "X-Sform-Token", doc.token); status != http.StatusConflict {
		t.Errorf("start over on a changed form should ask first: %d", status)
	}
	if status, _, _ := wb.do("POST", path+"startover?confirm=1", "X-Sform-Token", "zły"); status != http.StatusForbidden {
		t.Errorf("start over without the token: %d", status)
	}
	if status, _, _ := wb.do("POST", path+"startover?confirm=1", "X-Sform-Token", doc.token); status != http.StatusNoContent {
		t.Fatalf("confirmed start over: %d", status)
	}
	// The same address, a new instance with the same argument; Close still returns to the opener.
	fresh, _, page := wb.open(path)
	if !strings.Contains(page, `value="arg-7"`) || fresh.token == doc.token {
		t.Errorf("the form should be as freshly opened:\n%s", page)
	}
	if got := fresh.send("click", "Done", nil); resolve(path, got.Go) != hubPath {
		t.Errorf("the recreated instance forgot who opened it: %+v", got)
	}
	if status, _, _ := wb.do("POST", hubPath+"startover", "X-Sform-Token", hub.token); status != http.StatusNotFound {
		t.Errorf("a form without the attribute should not start over: %d", status)
	}
}

const afterAskForm = `<form name="AfterAsk" focus="First">
  <edit name="First"/><edit name="Second"/>
  <buttons><button name="Many" caption="Pytania" onclick="ManyClick"/><button name="Leave" caption="Dalej" onclick="LeaveClick"/></buttons>
</form>`

type afterAskTarget struct {
	Window        Window
	First, Second Edit
	Many, Leave   Button
	answers       []string
}

func (f *afterAskTarget) ManyClick() {
	for _, q := range []string{"a", "b", "c", "d"} {
		f.answers = append(f.answers, f.Window.Ask(Question{Text: q, Choices: []string{"Tak", "Nie"}}).Choice)
	}
	f.Second.SetFocus()
}

func (f *afterAskTarget) LeaveClick() {
	f.Window.Ask(Question{Text: "Wyjść?", Answers: "ok", Yes: "Tak"})
	f.Window.Open("HubForm")
}

// After a modal window the event's answer no longer has a receiver: the cursor and the move to another form
// go to the page that loads afterwards. There can be any number of questions in one procedure.
// REQ: APP-001
func TestProcedureContinuesAfterQuestions(t *testing.T) {
	wb := newInstances(t, false)
	form, err := Parse(strings.NewReader(afterAskForm))
	if err != nil {
		t.Fatal(err)
	}
	f := &afterAskTarget{}
	if err := RegisterSingle(wb.app, form, func(*Create) (*afterAskTarget, error) { return f, nil }); err != nil {
		t.Fatal(err)
	}
	c, path, _ := wb.open("/AfterAsk/")
	// The n-th question and the following ones stand under the address of the form that waits for them.
	answer := func() {
		t.Helper()
		for range 400 {
			status, loc, _ := wb.do("GET", path)
			if status == http.StatusSeeOther && strings.Contains(loc, "Ask") {
				q, _, _ := wb.open(resolve(path, loc))
				q.send("click", "A1", nil)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("no question is waiting")
	}
	c.send("click", "Many", nil)
	for range 4 {
		answer()
	}
	focus := ""
	p, _, page := wb.open(path)
	if strings.Contains(page, "data-sf-sync") {
		focus = p.send("sync", "", nil).Focus
	} else if m := regexp.MustCompile(`data-sf-focus="([^"]+)"`).FindStringSubmatch(page); m != nil {
		focus = m[1]
	}
	if len(f.answers) != 4 || focus != "Second" {
		t.Errorf("answers %q, focus on %q", f.answers, focus)
	}
	c, _, _ = wb.open(path)
	c.send("click", "Leave", nil)
	answer()
	// An intermediate state asks for the final one from its page, like a browser. Opening the address again would be
	// a race: when the procedure manages to finish, it moves to HubForm by itself, and a sync from HubForm has nowhere
	// to lead any more.
	status, loc, page := wb.do("GET", path)
	if status == 200 && strings.Contains(page, "data-sf-sync") {
		loc = wb.client(path, page).send("sync", "", nil).Go
	}
	if !strings.Contains(loc, "HubForm") {
		t.Errorf("after the answer the program opened HubForm, the page got %q (%d)", loc, status)
	}
}

type presetTarget struct {
	Name, Other Edit
}

// A value written by the Register constructor takes precedence over the file, as in a dialog window; a zero value
// starts from the one in the file.
func TestRegisterKeepsConstructorValues(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="P"><edit name="Name" value="file"/><edit name="Other" value="file"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp("pl")
	p := &presetTarget{}
	if err := Register(app, form, func(*Create) (*presetTarget, error) {
		p.Name.Value = "program"
		return p, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.instance(app.classes["P"], ownerInfo{}, nil); err != nil {
		t.Fatal(err)
	}
	if p.Name.Value != "program" || p.Other.Value != "file" {
		t.Errorf("Name %q, Other %q", p.Name.Value, p.Other.Value)
	}
}
