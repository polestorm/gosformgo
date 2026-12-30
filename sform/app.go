package sform

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"log"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"
)

// App is a program with several forms. A form is either added as one ready object (Add: the global Form1 of
// a Delphi program) or registered as a class with a constructor (Register, RegisterSingle); every form
// opened from a registered class is an instance of its own, with its own state and its own address, like
// TForm1.Create. The first form added or registered is the main one.
type App struct {
	// Lang is the language of the windows, for example "pl". Set it before adding forms.
	Lang string
	// DateFormat is how dates are written in tables and lists, as a layout of the package time, for example
	// "02.01.2006". When empty, the language decides. A date field being edited is drawn by the browser,
	// which follows the user's own settings.
	DateFormat string
	// DatePicker replaces the browser's own window for choosing a date or a time, which looks different in every
	// browser, with one drawn by the library in the look of the program. Typing in the field stays as it is, and
	// on a touch screen the window of the system stays too.
	DatePicker bool
	// Icons replaces drawings of icons: the key is a meaning from IconNames, the value the content of an <svg>
	// with a 24 by 24 view box, drawn with lines. It goes to the page as it is.
	Icons map[string]string
	// Markdown turns the text of <note format="markdown"> and <edit format="markdown"> into HTML. sform has no
	// converter of its own; plug one in, for example markdown.Render of github.com/polestorm/gomdgo, before adding
	// forms: a form that needs it is refused without it. The result goes to the page as it is, so the function must
	// escape raw HTML and refuse links such as javascript:, as gomdgo does by default.
	Markdown func(src []byte) []byte
	// RichText lets the user write in the formatted text itself in <edit format="markdown">, with the source one
	// button away, instead of writing the source with a preview. The program gets Markdown either way. What the
	// editor cannot change, such as a table, stays in the text untouched. Experimental.
	RichText bool
	// Name and Version are shown in the <appbar> of a form, with the commit the program was built from, when the
	// build recorded it (go build does, go run does not).
	Name, Version string
	// HelpLink is shown in the footer of every <wizard>, next to Name and Version, unless the wizard names its own
	// link with link and linkcaption.
	HelpLink WebLink
	// User gives the name of the signed-in person shown by <user> in the <appbar>; owner is the value App.Owner
	// returned. Without it, or when it returns "", nothing is shown.
	User func(owner any) string
	// Quit is called when the user closes the application with <close> in the <appbar>, after all the user's
	// windows were closed; a program on the user's own machine may, for example, stop its server. It runs in
	// its own goroutine.
	Quit func(owner any)
	// QuitCloses makes <close> in the <appbar> close the browser window too, as in a program on the user's own
	// machine opened in a window of its own (for example Chrome or Edge with --app). Where the browser does not
	// let a page close its window, the page says that the application was closed and that the window may be
	// closed, with no way back. Browsers let a page close only a window with one entry in its history, so with
	// QuitCloses going from form to form adds none. Nothing more is asked of the program, so Quit may end it soon
	// after. Without it the page goes to a page saying that the application was closed, with a button that opens
	// it again.
	QuitCloses bool
	// LastPageClosed is called when the user closed the last page of the application: a program on the user's own
	// machine, opened in a browser window, may end with it, as a desktop program ends with its last window. Set,
	// every page keeps a request open to the program (one per browser, whatever the number of windows), and the
	// call comes some seconds after the last one ends, so reloading a page or going to a modal window does not
	// count. It is called once each time the last page goes, in its own goroutine; sform itself ends nothing.
	// Leave it nil in a program serving many users: then pages open nothing. Server.Shutdown waits for these
	// requests, so give it a deadline or use Server.Close.
	LastPageClosed func(owner any)
	// Themes are the looks a user may choose with <themes> in the <appbar>: names from Themes or of the program's
	// own looks in CSS. Empty means all the built-in ones. The choice holds in all the user's windows and, with
	// Settings, the next time too.
	Themes []string
	// SystemScrollbars leaves scroll bars as the system draws them. By default every scrolling area of a form keeps
	// its scroll bar in sight where the browser allows it (Chrome, Edge, Safari), even where the system hides scroll
	// bars until one scrolls (macOS), because hidden content should not go unnoticed; a shade at the edge shows more
	// content in every browser either way. A program's own CSS that sets scrollbar-color or scrollbar-width turns
	// the steady bars off in Chrome.
	SystemScrollbars bool
	// ModalOverForm shows a modal window over a still picture of the form that opened it, under a light shade,
	// instead of on a plain grey page. The picture is the form as it was when the window opened: it takes no
	// clicks, keys or focus and has no script, so closing the window, Esc and focus stay with the program as
	// without it. The variable --sf-modal-shade of a theme sets how dark the shade is. Other receivers ignore it.
	ModalOverForm bool
	// Theme names the look of the whole program. It becomes the attribute data-sf-theme of every page, so a
	// style sheet can redefine the --sf-* variables for it; no control needs a class of its own.
	Theme string
	// CSS is appended to the shared style sheet, after Styles: the place for the program's own themes and variables.
	CSS string
	// Styles are the named looks of the program, each whole with its colours, fonts and files; styles.Install from
	// the package sform/styles adds all the ones of the library. Without App.Themes a user may choose any of them.
	Styles []Style

	// Owner tells whose request this is. key tells owners apart, value (for example the signed-in user) is
	// handed to form constructors, and ok == false means that nobody is signed in. An instance answers only
	// its owner. Without Owner the program has one owner and serves the local machine only.
	Owner func(r *http.Request) (key string, value any, ok bool)
	// Login is the address a request without an owner is sent to; when empty the answer is 401.
	Login string
	// Guard tells whether owner may open form by its address. It returns "" to let the request in, or the name of
	// the form to open instead, for example a sign-in window for a guest. It is asked when an address opens a form
	// and on every request of an open window, so a window that the owner may no longer use leads to the other form.
	// Forms opened by a procedure (Open, ShowModal) are not asked about: the program decides those itself. A program
	// that signs people in with its own window lets App.Owner always answer ok, with a guest as the value, and uses
	// Guard and Window.Restart.
	Guard func(owner any, form string) (instead string)
	// SettingsOwner gives the key under which the settings of owner are kept (Settings, the chosen look, questions
	// not to ask again), when they belong to a person rather than to the key App.Owner returned, for example a
	// browser session that a guest signs in to. It is asked every time, so the answer may change while windows are
	// open. "" or nil means the key App.Owner returned.
	SettingsOwner func(owner any) string
	// IdleTimeout is how long an instance lives without requests; the default is 30 minutes. An instance
	// whose procedure is running, or that waits for a modal window, does not expire.
	IdleTimeout time.Duration
	// MaxPerOwner limits the instances one owner may have open; the default is 50.
	MaxPerOwner int
	// MaxInstances limits the instances of the whole program; 0 means no limit.
	MaxInstances int
	// Debug turns on the debugging log of a development build: forms show their <debug> element, and
	// Window.Debug adds lines to it. Off, <debug> takes no room on the page.
	Debug bool
	// Settings keeps what users set up in forms: the layout of tables and, for a pinned form, the state
	// of its view. Without it forms show neither the pin nor the button that restores the defaults.
	Settings Settings

	mu        sync.Mutex
	classes   map[string]*formClass
	main      string
	instances map[string]*Runtime
	stored    map[string]*storedApp // application settings by owner: style, questions not to ask (theme.go)
	gone      map[string]string     // closed by Close: where the closing led
	goneOrder []string
	now       func() time.Time
	presence  presence // open pages by owner, for LastPageClosed (presence.go)
}

// Create is what a form constructor receives.
type Create struct {
	// Owner is the value App.Owner returned for the request, or nil in a program without owners.
	Owner any
	// Arg is the argument given to Open or ShowModal, or nil.
	Arg any
}

type formClass struct {
	name   string
	form   *Form
	create func(*Create) (any, error)
	single bool     // one instance per owner
	fixed  *Runtime // added by Add: one for the whole program
	dialog bool     // the caller supplies the struct; opened only from a procedure
	// bind replaces binding to a struct: a program without a Go struct (program.go); it gets the result of create.
	bind func(target any, err error) (*Runtime, error)
}

type ownerInfo struct {
	key   string
	value any
}

type ownerCtxKey struct{}

// userError is an error whose text is meant for the user.
type userError string

func (e userError) Error() string  { return string(e) }
func (e userError) String() string { return string(e) }

const maxGone = 1000

// NewApp returns an empty application with windows in the given language.
func NewApp(lang string) *App {
	a := &App{Lang: lang, classes: map[string]*formClass{}, instances: map[string]*Runtime{}, gone: map[string]string{}, now: time.Now}
	registerAsk(a)
	return a
}

func (a *App) idleTimeout() time.Duration {
	if a.IdleTimeout > 0 {
		return a.IdleTimeout
	}
	return 30 * time.Minute
}

func (a *App) addClass(cl *formClass) error {
	if _, dup := a.classes[cl.name]; dup {
		return &BindError{[]string{"the application already has a form named " + cl.name}}
	}
	if a.Markdown == nil && needsMarkdown(cl.form.Root) {
		return &BindError{[]string{"the form " + cl.name + " has a text with format=\"markdown\" or \"mermaid\": set App.Markdown before adding it"}}
	}
	a.classes[cl.name] = cl
	if a.main == "" && !cl.dialog {
		a.main = cl.name
	}
	return nil
}

// Add binds form to target (see Bind) and makes it a form of the application under the form's name. There is
// one such form in the whole program, shared by everyone who can reach it.
func (a *App) Add(form *Form, target any) (*Runtime, error) {
	name := form.Contract.FormName
	rt, err := Bind(form, target)
	if err != nil {
		return nil, err
	}
	warn(name, rt)
	cl := &formClass{name: name, form: form, fixed: rt}
	if err := a.addClass(cl); err != nil {
		return nil, err
	}
	if err := a.elementDialogs(form, rt); err != nil {
		return nil, err
	}
	a.adopt(rt, cl)
	rt.path, rt.base = name+"/", "../"
	return rt, nil
}

func (a *App) adopt(rt *Runtime, cl *formClass) {
	rt.app, rt.class = a, cl
	rt.debug.on = a.Debug
	if a.Lang != "" {
		rt.Lang = a.Lang
	}
	if a.DateFormat != "" {
		rt.DateFormat = a.DateFormat
	}
	rt.DatePicker = rt.DatePicker || a.DatePicker
	rt.RichText = rt.RichText || a.RichText
	if a.Icons != nil {
		rt.Icons = a.Icons
	}
	if a.Markdown != nil {
		rt.Markdown = a.Markdown
	}
	if a.Styles != nil {
		rt.Styles = a.Styles
	}
}

func (a *App) locale() locale { return locale{lang: a.Lang, dates: a.DateFormat} }

// Register makes form a class of the application: every opening of the form calls create and gets an
// instance of its own, with its own address. T is checked against the form at once, so a mismatch between
// the program and the form is reported here and not when a user opens the form.
//
// A value create sets in a control (Value, Text, Rows…) is shown to the user; a value left at zero starts as the
// form file says. The state of controls (Visible, Enabled, ReadOnly) comes from the file; change it in oncreate.
func Register[T any](a *App, form *Form, create func(c *Create) (*T, error)) error {
	return register2(a, form, create, formClass{})
}

// RegisterSingle is Register for a form that an owner has only one of, like a main form or a settings
// window: opening it again shows the instance that exists.
func RegisterSingle[T any](a *App, form *Form, create func(c *Create) (*T, error)) error {
	return register2(a, form, create, formClass{single: true})
}

// RegisterDialog makes form a window that a procedure fills in, shows and reads, like a dialog box in Delphi.
// It has no constructor: the procedure passes its own *T to ShowModal and finds there what the user entered.
//
//	d := &ReasonForm{}
//	d.Subject.Text = "Why?"
//	if f.Window.ShowModal("ReasonForm", d) == "ok" {
//		use(d.Reason.Value)
//	}
//
// Values set before the call are shown to the user; a value left at zero starts as the form file says. The state
// of controls (Visible, Enabled, ReadOnly) comes from the file. Pass a new *T every time. Such a window cannot
// be opened by its address.
func RegisterDialog[T any](a *App, form *Form) error {
	name := form.Contract.FormName
	if form.Root.attrs["startover"].Raw == "true" {
		return &BindError{[]string{"the form " + name + " cannot start over: its values belong to the procedure that shows it"}}
	}
	return register2(a, form, func(c *Create) (*T, error) {
		d, ok := c.Arg.(*T)
		if !ok || d == nil {
			return nil, fmt.Errorf("sform: show the form %s with ShowModal and a %T", name, d)
		}
		return d, nil
	}, formClass{dialog: true})
}

func register2[T any](a *App, form *Form, create func(c *Create) (*T, error), cl formClass) error {
	rt, err := bind(form, new(T)) // the shape only; we do not call the program's procedures here
	if err != nil {
		return err
	}
	warn(form.Contract.FormName, rt)
	cl.name, cl.form = form.Contract.FormName, form
	cl.create = func(c *Create) (any, error) { return create(c) }
	if err := a.addClass(&cl); err != nil {
		return err
	}
	return a.elementDialogs(form, rt)
}

// elementDialogs registers the windows that form elements open themselves (the dialogs hook in the registry).
func (a *App) elementDialogs(form *Form, rt *Runtime) error {
	for _, n := range form.order {
		if hook := vocabulary[n.Kind].dialogs; hook != nil {
			if err := hook(a, form, n, rt.bound[n.Key]); err != nil {
				return err
			}
		}
	}
	return nil
}

// instance returns the instance of the class for the owner: an existing one (an added or single-instance form)
// or a new one.
func (a *App) instance(cl *formClass, owner ownerInfo, arg any) (*Runtime, error) {
	if cl.fixed != nil {
		return cl.fixed, nil
	}
	a.mu.Lock()
	a.sweep()
	mine := 0
	for _, rt := range a.instances {
		if rt.owner.key != owner.key {
			continue
		}
		if cl.single && rt.class == cl {
			a.mu.Unlock()
			return rt, nil
		}
		mine++
	}
	limit := a.MaxPerOwner
	if limit <= 0 {
		limit = 50
	}
	full := mine >= limit || (a.MaxInstances > 0 && len(a.instances) >= a.MaxInstances)
	a.mu.Unlock()
	if full {
		return nil, userError(a.locale().msg("too-many"))
	}
	rt, err := a.build(cl, owner, arg, newID())
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.instances[rt.id] = rt
	a.mu.Unlock()
	return rt, nil
}

// build calls the program's constructor and binds the new instance.
func (a *App) build(cl *formClass, owner ownerInfo, arg any, id string) (*Runtime, error) {
	target, err := cl.create(&Create{Owner: owner.value, Arg: arg})
	if err != nil {
		return nil, userError(err.Error())
	}
	// Values set by the constructor (or, in a dialog window, before ShowModal) take precedence over the file.
	restore := keepValues(target)
	var rt *Runtime
	if cl.bind != nil {
		rt, err = cl.bind(target, nil)
	} else {
		rt, err = bind(cl.form, target)
	}
	if err != nil {
		return nil, err
	}
	restore()
	a.adopt(rt, cl)
	rt.id, rt.arg, rt.owner = id, arg, owner
	rt.path, rt.base = cl.name+"/"+id+"/", "../../"
	rt.lastUsed.Store(a.now().UnixNano())
	rt.created()
	if rt.failure != nil {
		return nil, userError(rt.failure.Error())
	}
	rt.loadSettings()
	return rt, nil
}

// keepValues remembers what the program put into the struct's controls and returns a function that puts it back
// after the file is loaded. It applies to non-zero public fields (Value, Text, Rows…); Control is set by the file.
func keepValues(target any) (restore func()) {
	var sets []func()
	v := reflect.ValueOf(target).Elem()
	for i := range v.NumField() {
		field := v.Field(i)
		if !v.Type().Field(i).IsExported() || field.Kind() != reflect.Struct {
			continue
		}
		if _, ok := field.Type().FieldByName("Control"); !ok {
			continue // not a control, so the file will not change it
		}
		for j := range field.NumField() {
			part, def := field.Field(j), field.Type().Field(j)
			if !def.IsExported() || def.Anonymous || part.IsZero() {
				continue
			}
			was := reflect.New(part.Type()).Elem()
			was.Set(part)
			sets = append(sets, func() { part.Set(was) })
		}
	}
	return func() {
		for _, set := range sets {
			set()
		}
	}
}

func newID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// sweep removes instances nobody has used for longer than IdleTimeout. Called under a.mu.
func (a *App) sweep() {
	deadline := a.now().Add(-a.idleTimeout()).UnixNano()
	for _, rt := range a.instances {
		if rt.lastUsed.Load() > deadline {
			continue
		}
		rt.st.Lock()
		waiting := rt.waiting != nil
		rt.st.Unlock()
		if waiting || !rt.mu.TryLock() {
			continue // a procedure is running or waiting for a modal window
		}
		rt.mu.Unlock()
		a.drop(rt, "", false)
	}
}

// drop removes an instance. An abandoned modal window returns an empty result, so that the waiting procedure can
// finish. remember records where the closing led (for "back" in the browser).
// Called under a.mu.
func (a *App) drop(rt *Runtime, to string, remember bool) {
	if rt.id == "" || rt.closed.Swap(true) {
		return
	}
	delete(a.instances, rt.id)
	rt.destroyed()
	rt.st.Lock()
	back, result := rt.opener, rt.result
	rt.result, rt.modal, rt.under = nil, false, nil
	rt.st.Unlock()
	if result != nil {
		back.st.Lock()
		back.waiting = nil
		back.st.Unlock()
		result <- closing{gone: true}
	}
	if remember {
		a.gone[rt.id] = to
		a.goneOrder = append(a.goneOrder, rt.id)
		if len(a.goneOrder) > maxGone {
			delete(a.gone, a.goneOrder[0])
			a.goneOrder = a.goneOrder[1:]
		}
	}
}

// destroyed tells a program without a struct that the window is gone. It goes separately, after the event that
// closed it (it waits for the window lock), because disappearing also happens under the program lock.
func (rt *Runtime) destroyed() {
	if rt.dropped == nil {
		return
	}
	go func() {
		rt.mu.Lock()
		defer rt.mu.Unlock()
		rt.dropped()
	}()
}

// CloseOwner closes every instance of the owner, for example when the user signs out.
func (a *App) CloseOwner(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, rt := range a.instances {
		if rt.owner.key == key {
			a.drop(rt, "", false)
		}
	}
}

// Handler serves the forms: an added form at /Name/, an instance of a registered form at /Name/id/, and
// sends "/" to the main form.
func (a *App) Handler() http.Handler { return http.HandlerFunc(a.serve) }

func (a *App) serve(w http.ResponseWriter, r *http.Request) {
	var owner ownerInfo
	if a.Owner == nil {
		// Without owners the program is a local window of one person; on a network it would be open to everyone.
		if !localRequest(r) {
			http.Error(w, "this program has no App.Owner, so it serves the local machine only", http.StatusForbidden)
			return
		}
	} else {
		key, value, ok := a.Owner(r)
		if !ok {
			if a.Login != "" {
				http.Redirect(w, r, a.Login, http.StatusSeeOther)
			} else {
				http.Error(w, a.locale().msg("sign-in"), http.StatusUnauthorized)
			}
			return
		}
		owner = ownerInfo{key, value}
	}
	r = r.WithContext(context.WithValue(r.Context(), ownerCtxKey{}, owner))

	if r.URL.Path == "/" {
		relativeRedirect(w, a.main+"/")
		return
	}
	if r.URL.Path == "/"+presencePath && a.LastPageClosed != nil {
		a.servePresence(w, r, owner)
		return
	}
	if rest, ok := strings.CutPrefix(r.URL.Path, "/"+closedPath); ok {
		a.serveClosed(w, rest)
		return
	}
	name, rest, slash := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	cl := a.classes[name]
	if cl != nil && slash && a.guarded(w, r, owner, name, rest) {
		return
	}
	switch {
	case cl == nil:
		http.NotFound(w, r)
	case !slash:
		relativeRedirect(w, name+"/")
	case cl.fixed != nil:
		http.StripPrefix("/"+name, cl.fixed.Handler()).ServeHTTP(w, r)
	case rest == "":
		// Address of a class: its instance for this owner, a new one or (single-instance) the existing one.
		if cl.dialog {
			relativeRedirect(w, "../")
			return
		}
		rt, err := a.instance(cl, owner, nil)
		if err != nil {
			a.messagePage(w, "../", http.StatusOK, a.locale().msg("cannot-open"), messageOf(err))
			return
		}
		rt.reshow.Store(true)
		relativeRedirect(w, rt.id+"/")
	default:
		id, rest, slash := strings.Cut(rest, "/")
		if !slash {
			relativeRedirect(w, id+"/")
			return
		}
		a.mu.Lock()
		rt := a.instances[id]
		to, closed := a.gone[id]
		a.mu.Unlock()
		if rt == nil || rt.class != cl || rt.owner.key != owner.key {
			a.serveGone(w, r, rest, to, closed)
			return
		}
		rt.lastUsed.Store(a.now().UnixNano())
		switch {
		case rest == "touch" && r.Method == http.MethodPost:
			if rt.authorized(w, r) {
				w.WriteHeader(http.StatusNoContent)
			}
		case rest == "startover" && r.Method == http.MethodPost:
			a.startOver(w, r, rt)
		default:
			http.StripPrefix("/"+name+"/"+id, rt.Handler()).ServeHTTP(w, r)
		}
	}
}

// guarded asks App.Guard whether the owner may enter form name; rest is the rest of the address after the name.
// A refusal leads the page to the form named by the program, an event gets the same as a navigation; the page's
// resources (style sheet, script) always go, because they reveal nothing, and the refusal page needs them too.
func (a *App) guarded(w http.ResponseWriter, r *http.Request, owner ownerInfo, name, rest string) bool {
	if a.Guard == nil {
		return false
	}
	instead := a.Guard(owner.value, name)
	if instead == "" || instead == name || a.classes[instead] == nil {
		return false
	}
	up := "../" // from the address of a class or an added form
	page := rest == ""
	if _, after, ok := strings.Cut(rest, "/"); ok && a.classes[name].fixed == nil {
		up, page = "../../", after == "" // instance: /Nazwa/id/
	}
	switch {
	case r.Method != http.MethodGet:
		writeJSON(w, eventResponse{Go: up + instead + "/"})
	case page:
		relativeRedirect(w, up+instead+"/")
	default:
		return false
	}
	return true
}

func messageOf(err error) string {
	if u, ok := err.(userError); ok {
		return string(u)
	}
	return err.Error()
}

// serveGone answers at the address of an instance that does not exist. After Close the page goes where the
// closing led; after expiry or a restart of the program it gets a message, never a bare error.
func (a *App) serveGone(w http.ResponseWriter, r *http.Request, rest, to string, closed bool) {
	switch {
	case rest == "sform.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		fmt.Fprint(w, fullStylesheet(a.Styles, a.CSS))
	case rest != "" || r.Method != http.MethodGet:
		// An event or a question from an old page: let it reload and see what comes next.
		writeJSON(w, eventResponse{Go: "./"})
	case closed:
		relativeRedirect(w, "../../"+to)
	default:
		loc := a.locale()
		a.messagePage(w, "../../", http.StatusGone, "", loc.msg("gone"))
	}
}

// messagePage is a substitute page with a message and a button back to the main form.
func (a *App) messagePage(w http.ResponseWriter, home string, status int, title, text string) {
	loc := a.locale()
	esc := html.EscapeString
	theme := ""
	if a.Theme != "" {
		theme = ` data-sf-theme="` + esc(a.Theme) + `"`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	fmt.Fprintf(w, "<!DOCTYPE html>\n<html lang=\"%s\"%s>\n<head>\n<meta charset=\"utf-8\">\n", esc(a.Lang), theme)
	fmt.Fprint(w, "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(w, "<title>%s</title>\n<link rel=\"stylesheet\" href=\"sform.css\">\n</head>\n<body class=\"sf-page sf-modal\">\n<div class=\"sf-form\">\n", esc(title))
	if title != "" {
		fmt.Fprintf(w, "<h1 class=\"sf-title\">%s</h1>\n", esc(title))
	}
	fmt.Fprintf(w, "<p class=\"sf-note\">%s</p>\n<div class=\"sf-buttons\"><a class=\"sf-button sf-primary\" href=\"%s\">%s</a></div>\n</div>\n</body>\n</html>\n",
		esc(text), esc(home), esc(loc.msg("home")))
}

// startOver creates the instance again with the same constructor and the same argument ("start over").
// When the page has already sent some changes, it requires confirmation.
func (a *App) startOver(w http.ResponseWriter, r *http.Request, old *Runtime) {
	if !old.authorized(w, r) {
		return
	}
	if old.form.Root.attrs["startover"].Raw != "true" {
		http.NotFound(w, r)
		return
	}
	if old.dirty.Load() && r.URL.Query().Get("confirm") != "1" {
		http.Error(w, "confirm", http.StatusConflict)
		return
	}
	if !old.mu.TryLock() {
		busy(w)
		return
	}
	defer old.mu.Unlock()
	fresh, err := a.build(old.class, old.owner, old.arg, old.id)
	if err != nil {
		http.Error(w, messageOf(err), http.StatusInternalServerError)
		return
	}
	old.st.Lock()
	fresh.opener, fresh.modal, fresh.result, fresh.under = old.opener, old.modal, old.result, old.under
	old.st.Unlock()
	a.mu.Lock()
	if old.closed.Load() {
		a.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	old.closed.Store(true)
	a.instances[old.id] = fresh
	a.mu.Unlock()
	old.destroyed()
	w.WriteHeader(http.StatusNoContent)
}

// Window gives a form's event procedures access to the program's windows. Declare a field of this type in
// the form struct (by convention named Window); Bind fills it in.
type Window struct {
	rt   *Runtime
	from *Runtime // the window that created this through Create (program without a struct, ADR 0047)
}

func (w *Window) app() *Runtime {
	if w.rt == nil || w.rt.app == nil {
		panic("sform: this form is not part of an App, so it cannot open or close forms")
	}
	return w.rt
}

// target returns the form instance that the procedure wants to show.
func (w *Window) target(form string, arg []any) (*Runtime, *Runtime) {
	return w.app().target(form, arg)
}

func (rt *Runtime) target(form string, arg []any) (*Runtime, *Runtime) {
	cl := rt.app.classes[form]
	if cl == nil {
		panic("sform: the application has no form named " + form)
	}
	var one any
	if len(arg) > 0 {
		one = arg[0]
	}
	target, err := rt.app.instance(cl, rt.owner, one)
	if err != nil {
		panic(userError(messageOf(err)))
	}
	return rt, target
}

// Open shows another form of the application in place of this one, like Show in Delphi. For a registered
// form it creates a new instance and hands the optional argument to its constructor; for an added or
// single form it shows the one that exists, with the state it has, and runs its onshow procedure again.
// The procedure that called Open continues at once.
func (w *Window) Open(form string, arg ...any) {
	rt, target := w.target(form, arg)
	rt.showInstead(target)
}

// showInstead shows a ready instance in place of this form; the procedure continues.
func (rt *Runtime) showInstead(target *Runtime) {
	target.st.Lock()
	target.opener, target.modal, target.result = rt, false, nil
	target.st.Unlock()
	target.reshow.Store(true)
	rt.st.Lock()
	rt.nav = rt.base + target.path
	rt.st.Unlock()
}

// Owner returns the value App.Owner gave for the owner of this window, as the form constructor got it in
// Create.Owner; nil in a program without owners. A program without a Go struct (App.AddProgram) reaches its
// session through it.
func (w *Window) Owner() any { return w.bound().owner.value }

// Restart closes every window of the owner of this form, this one too, and sends the browser to the start of the
// application, where App.Guard decides which form opens: the main form for a person who has just signed in, the
// sign-in window for one who has just signed out. Call it from an event procedure, after the program changed who
// the owner is.
func (w *Window) Restart() {
	rt := w.app()
	rt.app.CloseOwner(rt.owner.key)
	rt.st.Lock()
	rt.nav = rt.base
	rt.st.Unlock()
}

// ShowModal shows another form as a modal window and waits until that form closes; it returns the result the
// form gave to CloseWith or the result of the button that closed it, or "" for Close. While the modal window is open this form cannot be used. Call it
// only from an event procedure.
func (w *Window) ShowModal(form string, arg ...any) string {
	return w.app().showModal(form, arg)
}

// showModal: ShowModal for the program's procedure and for windows the library opens itself (browsing a list).
func (rt *Runtime) showModal(form string, arg []any) string {
	if !rt.inEvent {
		panic("sform: ShowModal can be called only from an event procedure")
	}
	rt, target := rt.target(form, arg)
	if target == rt {
		panic("sform: a form cannot show itself as a modal window")
	}
	r := rt.wait(target)
	if s, ok := r.value.(string); ok {
		return s
	}
	return ""
}

// closing is what a closed modal window gives the waiting procedure: a value or the news that the window
// disappeared without the user's decision (it expired, the program removed it).
type closing struct {
	value any
	gone  bool
}

// wait shows an instance as a modal window and waits until it closes.
func (rt *Runtime) wait(target *Runtime) closing {
	result := make(chan closing, 1)
	target.st.Lock()
	target.opener, target.modal, target.result = rt, true, result
	target.st.Unlock()
	target.reshow.Store(true)
	// After the window closes, the page of this form opens before the procedure finishes:
	// it gets the state of that moment and asks for the final one itself.
	page := rt.render()
	if rt.app != nil && rt.app.ModalOverForm {
		// The same state serves as the still picture under the window (ADR 0010 point 10).
		rt.st.Lock()
		under := &backdrop{snap: page, modal: rt.modal}
		rt.st.Unlock()
		target.st.Lock()
		target.under = under
		target.st.Unlock()
	}
	rt.liveMu.Lock()
	rt.livePage = page
	rt.liveMu.Unlock()
	rt.st.Lock()
	rt.waiting = target
	rt.st.Unlock()
	rt.asked = true
	select {
	case rt.modalCh <- rt.base + target.path: // the page goes to the window; the procedure waits below
	default: // another window of the same procedure: nobody waits for the answer, enter directs the page here
	}
	return <-result
}

// Close closes this form and returns to the form that opened it (or to the main form). An instance of a
// registered form ceases to exist; an added form keeps its state.
func (w *Window) Close() { w.closeWith(nil) }

// CloseWith closes this form like Close; when the form was shown with ShowModal, result is what ShowModal
// returns to the procedure that is waiting.
func (w *Window) CloseWith(result string) { w.closeWith(result) }

// closeWith closes the window with a result of any type: text from a Go program, a value from a program without
// a struct, nil on a plain close.
func (w *Window) closeWith(result any) {
	rt := w.app()
	rt.st.Lock()
	back, waiting := rt.opener, rt.result
	rt.modal, rt.result, rt.opener, rt.under = false, nil, nil, nil
	to := "" // the program root leads to the main form
	if back != nil && !back.closed.Load() {
		to = back.path
	}
	rt.nav = rt.base + to
	rt.st.Unlock()
	if waiting != nil {
		back.st.Lock()
		back.waiting = nil
		back.st.Unlock()
		// The waiting procedure starts only after the end of the event that closes the window: it can read its fields.
		if rt.inEvent {
			rt.deliver = func() { waiting <- closing{value: result} }
		} else {
			waiting <- closing{value: result}
		}
	}
	rt.app.mu.Lock()
	rt.app.drop(rt, to, true)
	rt.app.mu.Unlock()
}

// warn prints the form's warnings once, when it is added to the application (e.g. procedures with events="by-name"
// that the program does not have yet), so that the programmer sees what is left to write.
func warn(form string, rt *Runtime) {
	for _, w := range rt.warns {
		log.Printf("sform: %s: %s", form, w)
	}
}
