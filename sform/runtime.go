package sform

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed assets/sform.js
var script string

//go:embed assets/window.js
var windowJS string

// MaxUpload is the largest file, in bytes, a <file> control accepts.
const MaxUpload = 32 << 20

// Runtime connects a form with the program's form value and serves it to a browser on the local machine.
// The program owns the state: the page sends what the user did, the program's procedures run, and the page
// receives only the elements that changed.
type Runtime struct {
	pin    bool   // pin: the view state is remembered for the owner
	stored []byte // settings as they lie in the store

	// Lang is the language of the form's texts, for example "pl".
	Lang string
	// DateFormat is how dates are written in grids and lists; see App.DateFormat.
	DateFormat string
	// DatePicker turns on the library's own window for dates and times; see App.DatePicker.
	DatePicker bool
	// Icons replaces drawings of icons; see App.Icons.
	Icons map[string]string
	// Markdown converts the text of notes and fields with format="markdown"; see App.Markdown. Without it they
	// show the source as plain text.
	Markdown func(src []byte) []byte
	// RichText lets the user write in the formatted text itself; see App.RichText.
	RichText bool
	// Styles are the named looks of the program; see App.Styles. A preview without an App gets them here.
	Styles []Style

	converted map[string][2]string // note → text and its HTML

	guarded     bool // the caller guards the access (Preview.Guarded, ADR 0062): no check of the local name
	form        *Form
	method      func(name string) reflect.Value // the program's procedure with this name
	value       reflect.Value                   // the program's struct (pointer); Window.Get and Set read values from it
	acting      string                          // key of the button whose standard action is running right now
	userChanged func(n *Node)                   // the user changed a control: a program without a struct removes its message
	debug       debugLog                        // debug log of the window (debug.go)
	today       func() time.Time                // moment of a preview window with data (ADR 0061); nil means the clock
	dropped     func()                          // the window goes away: destroy event of a program without a struct (program.go)
	failure     error                           // error of a program without a struct outside an event (oncreate at opening)
	absent      map[string]bool                 // optional procedures the program does not have: a call does nothing
	warns       []string
	bound       map[string]*binding
	late        []lateRef                    // braces on attributes read directly from the tree (var.go)
	listen      map[string]map[string]string // shared events the program listens to: key → event → procedure (events.go)
	state       map[string][3]bool           // visible, enabled, read-only after the last drawing
	token       string

	mu      sync.Mutex  // the events of one form go one after another
	inEvent bool        // an event procedure is running (not just the showing of the page)
	reshow  atomic.Bool // the form was opened again: onshow has to run once more

	// Program with many forms (app.go): this Runtime is one instance of a form.
	app      *App
	class    *formClass
	id       string // instance identifier; empty for a form added by Add
	path     string // address relative to the program's root, e.g. "InvoiceForm/7f3a/"
	base     string // path from the form's page to the program's root: "../" or "../../"
	arg      any    // the opening argument, needed for „od nowa” ("start over")
	owner    ownerInfo
	lastUsed atomic.Int64
	closed   atomic.Bool
	dirty    atomic.Bool  // the page sent some change
	view     atomic.Int64 // number of the most recently loaded page; only it is active
	handler  http.Handler
	once     sync.Once

	// The fields under st are changed by another form as well.
	st      sync.Mutex
	nav     string              // where the page is to go after this event
	bye     *closeNotice        // App.QuitCloses: instead of nav the page closes the window (appbar.go)
	opener  *Runtime            // the instance that opened this one
	modal   bool                // opened modally
	under   *backdrop           // App.ModalOverForm: image of the form that opened this window
	result  chan closing        // the result of the modal window ends up here
	waiting *Runtime            // the modal window that a procedure of this form waits for
	modalCh chan string         // signal for the event handling: the procedure opened a modal window
	deliver func()              // hands the window's result to the procedure that waits for it
	close   func(result string) // replaces closing the window in a preview
	asked   bool                // the running event opened a modal window, so its response has no recipient

	// State shown during a long procedure (progress).
	liveMu   sync.Mutex
	live     map[string]string
	liveSeq  int64
	livePage *snapshot         // the whole page in the intermediate state, for a window opened during a procedure
	force    map[string]bool   // elements the page shows differently from how the program accepted them
	leaving  bool              // a click of the cancel button is in progress
	open     map[string]string // what the user opened: element → state (open.go)
	spell    map[string]bool   // spell checking chosen by the user: "" the form, key the field (spelling.go)
	typing   string            // the control in which the user is in the middle of typing
	entered  map[string]bool   // the controls in which the user changed something in this event
	shown    bool
	version  int64
	snap     *snapshot
}

// BindError lists every mismatch between a form and the program's form value.
type BindError struct {
	Problems []string
}

func (e *BindError) Error() string {
	return "the form value does not match the form:\n  " + strings.Join(e.Problems, "\n  ")
}

var (
	itemsType   = reflect.TypeFor[[]Item]()
	decimalType = reflect.TypeFor[Decimal]()
	timeType    = reflect.TypeFor[time.Time]()
)

// Bind connects form with target, a pointer to a struct that has a field for every named control and a
// method for every event procedure, supplied value and source the form declares. The command
// "sform skeleton" prints such a struct. Every mismatch is reported at once in a *BindError.
//
// When the form names an oncreate procedure, Bind calls it once, after the controls have the values the
// form file gives them: the place to fill the form in, like OnCreate in Delphi.
func Bind(form *Form, target any) (*Runtime, error) {
	rt, err := bind(form, target)
	if err != nil {
		return nil, err
	}
	rt.created()
	return rt, nil
}

// Warnings lists what the program does not have yet but the form allows to miss, such as a procedure the form
// names by convention (events="by-name"). The form works without them; App logs them when the form is added.
func (rt *Runtime) Warnings() []string { return slices.Clone(rt.warns) }

// created calls the form's oncreate procedure.
func (rt *Runtime) created() {
	if h, ok := rt.form.Root.attrs["oncreate"]; ok {
		rt.call(h.Raw)
	}
}

// bind binds the form to the struct without calling any procedure of the program yet.
func bind(form *Form, target any) (*Runtime, error) {
	v := reflect.ValueOf(target)
	return bindValue(form, v, func(name string) reflect.Value { return v.MethodByName(name) })
}

// bindValue binds the form to a pointer to a struct; method finds the procedures (program or preview).
func bindValue(form *Form, v reflect.Value, find func(name string) reflect.Value) (*Runtime, error) {
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil, &BindError{[]string{"the form value must be a pointer to a struct"}}
	}
	if form.changes() {
		form = form.clone() // the window changes attributes: its own copy of the tree (ADR 0043)
	}
	rt := &Runtime{Lang: "en", form: form, method: find, value: v, bound: map[string]*binding{}}
	var problems []string
	c := form.Contract

	for _, f := range c.Fields {
		spec := vocabulary[f.Element]
		field := v.Elem().FieldByName(f.Name)
		if spec.bindField != nil {
			if b, problem := spec.bindField(field, f.Name, c); problem != "" {
				problems = append(problems, problem)
			} else {
				rt.bound[f.Name] = b
			}
			continue
		}
		if !field.IsValid() || field.Type() != spec.goType {
			problems = append(problems, fmt.Sprintf("missing field: %s sform.%s", f.Name, spec.goType.Name()))
			continue
		}
		rt.bound[f.Name] = spec.bind(field.Addr().Interface())
	}
	for name, b := range rt.bound {
		b.ctl.rt, b.ctl.key = rt, name
	}
	rt.findLateRefs()
	// A field of type Window gives the procedures access to the window: opening and closing forms.
	for i := range v.Elem().NumField() {
		if !v.Elem().Type().Field(i).IsExported() {
			continue
		}
		if w, ok := v.Elem().Field(i).Addr().Interface().(*Window); ok {
			w.rt = rt
		}
	}
	method := func(name, signature string, ok func(t reflect.Type) bool) {
		m := find(name)
		if !m.IsValid() || !ok(m.Type()) {
			problems = append(problems, fmt.Sprintf("missing method: func %s%s", name, signature))
		}
	}
	returns := func(types ...reflect.Kind) func(t reflect.Type) bool {
		return func(t reflect.Type) bool {
			if t.NumIn() != 0 || t.NumOut() != 1 {
				return false
			}
			for _, k := range types {
				if t.Out(0).Kind() == k {
					return true
				}
			}
			return false
		}
	}
	for _, h := range c.Handlers {
		if h.Optional && !find(h.Name).IsValid() {
			if rt.absent == nil {
				rt.absent = map[string]bool{}
			}
			rt.absent[h.Name] = true
			rt.warns = append(rt.warns, fmt.Sprintf("no method %s: until the program has it, the click does nothing (events=\"by-name\")", h.Name))
			continue
		}
		if h.Action {
			method(h.Name, "(a sform.Action)", func(t reflect.Type) bool {
				return t.NumIn() == 1 && t.In(0) == reflect.TypeFor[Action]() && t.NumOut() == 0
			})
			continue
		}
		if h.Row {
			method(h.Name, "(row int)", func(t reflect.Type) bool {
				return t.NumIn() == 1 && t.In(0).Kind() == reflect.Int && t.NumOut() == 0
			})
			continue
		}
		method(h.Name, "()", func(t reflect.Type) bool { return t.NumIn() == 0 && t.NumOut() == 0 })
	}
	for _, s := range c.Values {
		switch s.Type {
		case "bool":
			method(s.Name, "() bool", returns(reflect.Bool))
		case "text":
			method(s.Name, "() string", returns(reflect.String))
		case "date":
			method(s.Name, "() string  // ISO date, or time.Time", func(t reflect.Type) bool {
				return returns(reflect.String)(t) || (t.NumIn() == 0 && t.NumOut() == 1 && t.Out(0) == timeType)
			})
		case "number":
			method(s.Name, "() sform.Decimal  // or float64, int, string", func(t reflect.Type) bool {
				return returns(reflect.Float64, reflect.Int, reflect.String)(t) || (t.NumIn() == 0 && t.NumOut() == 1 && t.Out(0) == decimalType)
			})
		default:
			problems = append(problems, fmt.Sprintf("{%s.…}: values with a dot are not supported yet", s.Name))
		}
	}
	for _, s := range c.Sources {
		method(s, "() []sform.Item", func(t reflect.Type) bool {
			return t.NumIn() == 0 && t.NumOut() == 1 && t.Out(0) == itemsType
		})
	}
	for _, s := range c.Finders {
		if s.Name == "" && !find(finderKey(s)).IsValid() {
			// A column without source is served by the finder of a program outside Go or of a preview; a Go program has no way
			// to supply it.
			problems = append(problems, fmt.Sprintf("missing source: the column %s of the grid %s with type=\"lookup\" needs \"source\", the procedure that finds the records", s.Field, s.Grid))
			continue
		}
		rec := recordType(v.Elem(), s)
		if rec == nil {
			continue // the binding of this field has already reported the missing field
		}
		name := rec.Name()
		if name == "" {
			name = rec.String()
		}
		method(finderKey(s), "(text string) []"+name, func(t reflect.Type) bool {
			return t.NumIn() == 1 && t.In(0).Kind() == reflect.String && t.NumOut() == 1 && t.Out(0) == reflect.SliceOf(rec)
		})
		for _, col := range s.Columns {
			if rec.Kind() == reflect.Struct {
				if f, ok := rec.FieldByName(col); ok && f.IsExported() {
					if can, _ := showable(f.Type); can {
						continue
					}
				}
			}
			problems = append(problems, fmt.Sprintf("missing field: %s in the record %s found by %s (text, number, date or bool)", col, name, s.Name))
		}
	}
	problems = append(problems, rt.listens(find)...)
	if len(problems) > 0 {
		return nil, &BindError{problems}
	}

	// Initial state from the form file. An attribute in braces is computed by the program, so the field stays default.
	static := staticState{&Values{}, form}
	for _, n := range form.order {
		b := rt.bound[n.Key]
		if b == nil {
			continue
		}
		// The control's own state: a disabled container is not written into the fields that stand in it.
		b.ctl.Visible = static.ownBool(n, "visible", true)
		b.ctl.Enabled = static.ownBool(n, "enabled", true)
		b.ctl.ReadOnly = static.ownBool(n, "readonly", false)
		spec := vocabulary[n.Kind]
		if spec.init != nil {
			spec.init(b, n, static)
		}
		if spec.attach != nil {
			spec.attach(rt, n, b)
		}
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	rt.token = hex.EncodeToString(raw)
	return rt, nil
}

// --- state for the renderer: the program's struct instead of the file ---

func (rt *Runtime) locale() locale { return locale{lang: rt.Lang, dates: rt.DateFormat, now: rt.today} }
func (rt *Runtime) loc() locale    { return rt.locale() }

func (rt *Runtime) call(name string) reflect.Value {
	if rt.absent[name] {
		return reflect.Value{}
	}
	out := rt.method(name).Call(nil)
	if len(out) == 0 {
		return reflect.Value{}
	}
	return out[0]
}

func (rt *Runtime) boolProp(n *Node, key string, def bool) bool {
	return lockedBy(rt.form, n, key, rt.ownBool(n, key, def), def, rt.ownBool)
}

// ownBool is the value of the element itself, without the containers it stands in.
func (rt *Runtime) ownBool(n *Node, key string, def bool) bool {
	if v, ok := n.attrs[key]; ok && v.Ref {
		if b := rt.bound[v.Raw]; b != nil && b.check != nil {
			return *b.check // „idź za tym polem wyboru” ("follow this checkbox")
		}
		return rt.call(v.Raw).Bool()
	}
	if b := rt.bound[n.Key]; b != nil {
		switch key {
		case "visible":
			return b.ctl.Visible
		case "enabled":
			return b.ctl.Enabled
		case "readonly":
			return b.ctl.ReadOnly
		case "value":
			if b.check != nil {
				return *b.check
			}
		}
	}
	if v, ok := n.attrs[key]; ok {
		return v.Raw == "true"
	}
	return def
}

func (rt *Runtime) textProp(n *Node, key string) (string, bool) {
	v, ok := n.attrs[key]
	if ok && v.Ref {
		switch out := rt.call(v.Raw).Interface().(type) {
		case string:
			return out, true
		case time.Time:
			if out.IsZero() {
				return "", true
			}
			return out.Format("2006-01-02"), true
		case Decimal:
			return rt.locale().number(out.String()), true
		case float64:
			return strconv.FormatFloat(out, 'f', -1, 64), true
		case int:
			return strconv.Itoa(out), true
		}
		return "", true
	}
	if b := rt.bound[n.Key]; b != nil && key == "value" {
		switch {
		case b.get != nil:
			return b.get(n, rt.locale()), true
		case b.text != nil:
			return *b.text, true
		}
	}
	return v.Raw, ok
}

func (rt *Runtime) items(n *Node) []Item {
	if src, ok := n.attrs["source"]; ok {
		return rt.call(src.Raw).Interface().([]Item)
	}
	return staticItems(n)
}

func (rt *Runtime) content(n *Node) string {
	if b := rt.bound[n.Key]; b != nil && b.text != nil {
		return *b.text
	}
	return n.Text
}

func (rt *Runtime) errorText(n *Node) string {
	if b := rt.bound[n.Key]; b != nil {
		return b.ctl.Error
	}
	return ""
}

func (rt *Runtime) render() *snapshot {
	rt.settle()
	return rt.form.render(rt, &live{rt.token, rt.version, rt.listenJSON()})
}

// --- events ---

type eventRequest struct {
	Version int64          `json:"version"`
	Values  map[string]any `json:"values"`
	Event   struct {
		Kind string `json:"kind"` // change | click | select | element | sync
		Name string `json:"name"`
		Arg  string `json:"arg"` // body of the element's own event
	} `json:"event"`

	fileName string // file sent together with the event
	fileData []byte
	hasFile  bool
}

type nodePatch struct {
	Key  string `json:"key"`
	HTML string `json:"html"`
}

type hiddenPatch struct {
	Key    string `json:"key"`
	Hidden bool   `json:"hidden"`
	Off    bool   `json:"off,omitempty"` // container disabled
}

type eventResponse struct {
	Version int64         `json:"version"`
	Form    string        `json:"form,omitempty"`  // the whole form, when the page has an outdated state
	Go      string        `json:"go,omitempty"`    // address of the form the page is to go to
	Stale   bool          `json:"stale,omitempty"` // the form was loaded later in another window
	Nodes   []nodePatch   `json:"nodes,omitempty"`
	Hidden  []hiddenPatch `json:"hidden,omitempty"`
	Focus   string        `json:"focus,omitempty"` // the control to which the program moved the cursor
	Error   string        `json:"error,omitempty"`
	Text    string        `json:"text,omitempty"`  // "copy" event: the container as text for the clipboard
	Close   *closeNotice  `json:"close,omitempty"` // App.QuitCloses: the page closes the window, and when it cannot, shows this
}

// closeNotice: title and text the page shows instead of the form when the browser does not let it close the window.
type closeNotice struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// show calls the onshow procedure when the form is first shown.
func (rt *Runtime) show() {
	again := rt.reshow.Swap(false)
	if rt.shown && !again {
		return
	}
	rt.shown = true
	if h, ok := rt.form.Root.attrs["onshow"]; ok {
		rt.call(h.Raw)
	}
}

func (rt *Runtime) full() eventResponse {
	rt.snap = rt.render()
	return eventResponse{Version: rt.version, Form: rt.snap.html}
}

// enter waits for this form's turn. When its procedure waits for a modal window, it returns the address of that
// window instead of the turn: the form underneath cannot be returned to then.
func (rt *Runtime) enter(ctx context.Context) (redirect string, ok bool) {
	for {
		rt.st.Lock()
		waiting := rt.waiting
		rt.st.Unlock()
		if waiting != nil {
			return rt.base + waiting.path, false
		}
		if rt.mu.TryLock() {
			return "", true
		}
		select {
		case <-ctx.Done():
			return "", false
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// event accepts one event from the page. Procedures run in a separate goroutine: when one of them opens a modal
// window, the page gets the answer „przejdź do okna” ("go to the window") at once, and the procedure waits for its
// result.
func (rt *Runtime) event(ctx context.Context, req *eventRequest) eventResponse {
	redirect, ok := rt.enter(ctx)
	if !ok {
		return eventResponse{Go: redirect}
	}
	// A shared form (Add) in a program with owners: the procedure acts on behalf of whoever clicked.
	if o, ok := ctx.Value(ownerCtxKey{}).(ownerInfo); ok && rt.id == "" {
		rt.owner = o
	}
	done := make(chan eventResponse, 1)
	modal := make(chan string, 1)
	rt.modalCh = modal
	go func() {
		defer rt.mu.Unlock()
		resp := rt.run(req)
		if req.Event.Kind == "copy" && resp.Go == "" && !resp.Stale {
			// Under the lock, with the values the page sent together with the request.
			resp.Text = rt.copyText(req.Event.Name, req.Event.Arg)
		}
		done <- resp
	}()
	select {
	case resp := <-done:
		return resp
	case to := <-modal:
		return eventResponse{Go: to}
	}
}

// run executes the event under the form's lock. The page sends the current values of all controls, so the
// procedure always sees what the user has on the screen.
func (rt *Runtime) run(req *eventRequest) (resp eventResponse) {
	rt.inEvent, rt.asked, rt.deliver = true, false, nil
	defer func() {
		if rt.deliver != nil {
			rt.deliver()
		}
	}()
	rt.liveMu.Lock()
	rt.live, rt.livePage = nil, nil
	rt.liveMu.Unlock()
	defer func() {
		rt.liveMu.Lock()
		rt.livePage = nil
		rt.liveMu.Unlock()
		// The program's procedure failed halfway: the state may have changed, so the page gets everything anew.
		if p := recover(); p != nil {
			rt.version++
			resp = rt.full()
			resp.Error = fmt.Sprint(p)
		}
		rt.inEvent = false
		if rt.asked {
			if b := rt.bound[req.Event.Name]; b != nil && !rt.focusAsked() {
				b.ctl.SetFocus() // as in Delphi: after a window the cursor returns to where it was opened from
			}
			return // the cursor and the navigation wait for the page that loads after the modal window
		}
		resp.Focus = rt.takeFocus()
		rt.st.Lock()
		resp.Go, rt.nav = rt.nav, ""
		if rt.bye != nil {
			resp.Close, resp.Go, rt.bye = rt.bye, "", nil
		}
		rt.st.Unlock()
	}()

	rt.show()
	switch req.Event.Kind {
	case "open":
		rt.openEvent(req.Event.Name, req.Event.Arg)
		rt.saveSettings()
	case "spelling":
		rt.spellingEvent(req.Event.Name, req.Event.Arg)
		rt.saveSettings()
	case "theme":
		if rt.app != nil {
			rt.app.chooseTheme(rt.settingsOwner(), req.Event.Arg)
		}
		return eventResponse{Version: rt.version} // the page already shows the chosen style
	case "quit":
		rt.quitEvent() // the response gets the address or the closing of the window from rt.nav and rt.bye (defer above)
		return eventResponse{Version: rt.version}
	}
	// "sync": the page showed an intermediate state (it was opened during a procedure) and asks for the final state.
	if rt.snap == nil || req.Version != rt.version || req.Event.Kind == "sync" {
		return rt.full()
	}
	if req.Event.Kind == "open" || req.Event.Kind == "spelling" {
		return eventResponse{Version: rt.version} // the page already shows what was chosen
	}
	prev := rt.snap

	clicked := rt.form.byKey[req.Event.Name]
	if req.Event.Kind != "click" || clicked == nil || !vocabulary[clicked.Kind].clickable {
		clicked = nil // a click on a field or a note is a shared event (events.go), not a button press
	}
	// The cancel button always works: it checks nothing and commits nothing.
	rt.leaving = clicked != nil && leavesForm(clicked)
	rt.typing = ""
	if req.Event.Kind == "change" && req.Event.Arg == "typing" {
		rt.typing = req.Event.Name
	}
	changed, touched := rt.accept(req.Values, prev)
	if len(changed) > 0 || req.hasFile {
		rt.dirty.Store(true)
	}
	if req.hasFile {
		// The file is accepted by the element the event points to, provided the page could change it at this moment.
		if n := rt.form.byKey[req.Event.Name]; n != nil && prev.editable[n.Key] {
			if up := vocabulary[n.Kind].upload; up != nil && up(rt.bound[n.Key], n, req.fileName, req.fileData, rt.locale()) {
				changed = append(changed, change{n: n, row: -1})
			}
		}
	}
	entered := func(n *Node, c *Control) bool {
		return !rt.leaving && (rt.entered[n.Key] || req.Event.Kind == "change" && n.Key == req.Event.Name || c.owns())
	}
	echo := rt.render()                   // what the page already shows: the previous state with the values typed in by the user
	rt.validate(echo, rt.typing, entered) // the change procedure already sees the library's message in Error
	for _, c := range changed {
		if rt.userChanged != nil {
			rt.userChanged(c.n)
		}
		event := "onchange"
		if c.event != "" {
			event = c.event
		}
		h, ok := c.n.attrs[event]
		switch {
		case !ok || (c.alive != nil && !c.alive()):
		case c.row < 0:
			rt.call(h.Raw)
		default:
			rt.method(h.Raw).Call([]reflect.Value{reflect.ValueOf(c.row)})
		}
	}
	if len(changed) > 0 {
		rt.validate(rt.render(), rt.typing, entered) // the procedure may have corrected the value
	}
	// The elements finish what the user left (e.g. a grid row being edited); an error stops the button.
	settled := true
	for _, n := range rt.form.order {
		if after := vocabulary[n.Kind].after; !rt.leaving && after != nil && rt.bound[n.Key] != nil {
			settled = after(rt, n, rt.bound[n.Key], clicked != nil) && settled
		}
	}
	if n := clicked; n != nil && vocabulary[n.Kind].clickable && prev.clickable[n.Key] {
		// The button must be enabled and in the state the page saw, and also after the change procedures. The default
		// button works only when the values agree with the form file.
		if now := rt.render(); now.clickable[n.Key] && (!checksForm(n) || rt.complete(now, func(*Node) bool { return true })) && settled &&
			rt.confirmed(n, "confirm") {
			if press := vocabulary[n.Kind].press; press != nil && rt.bound[n.Key] != nil {
				press(rt, n, rt.bound[n.Key])
			}
			if h, ok := n.attrs["onclick"]; ok {
				rt.call(h.Raw)
			}
			if a, ok := n.attrs["type"]; ok && a.Raw == askAgainAction {
				rt.askedAgain()
			} else if ok {
				rt.acting = n.Key
				rt.method(actionMethod).Call([]reflect.Value{reflect.ValueOf(Action(a.Raw))})
			}
			if _, ok := n.attrs["result"]; ok {
				rt.finish(n)
			}
		}
	}

	switch req.Event.Kind {
	case "enter", "exit", "hover", "click":
		// A shared event (ADR 0045) comes after the value changes, so the exit procedure already sees the new value.
		if clicked == nil {
			rt.sharedEvent(req.Event.Kind, req.Event.Name)
		}
	}

	if req.Event.Kind == "element" {
		// The element's own event (e.g. a change of the grid page); the element checks its body itself.
		n := rt.form.byKey[req.Event.Name]
		if n != nil && vocabulary[n.Kind].event != nil && prev.clickable[n.Key] && rt.render().clickable[n.Key] {
			vocabulary[n.Kind].event(rt, n, rt.bound[n.Key], req.Event.Arg)
		}
	}

	if req.Event.Kind == "view" {
		rt.viewEvent(req.Event.Name)
	}
	rt.saveSettings()
	rt.validate(rt.render(), rt.typing, ownError) // the message disappears as soon as it stops being true

	rt.version++
	cur := rt.render()
	rt.snap = cur
	resp.Version = rt.version
	for _, n := range rt.form.order {
		if h, ok := cur.leaf[n.Key]; ok && (h != prev.leaf[n.Key] || rt.force[n.Key]) {
			if touched[n.Key] && h == echo.leaf[n.Key] && !rt.force[n.Key] {
				continue // differs only in the value the page sent itself
			}
			resp.Nodes = append(resp.Nodes, nodePatch{n.Key, h})
		}
		if hid, ok := cur.hidden[n.Key]; ok && (hid != prev.hidden[n.Key] || cur.off[n.Key] != prev.off[n.Key]) {
			resp.Hidden = append(resp.Hidden, hiddenPatch{n.Key, hid, cur.off[n.Key]})
		}
	}
	for _, key := range cur.parts {
		if h := cur.leaf[key]; h != prev.leaf[key] {
			resp.Nodes = append(resp.Nodes, nodePatch{key, h})
		}
	}
	return resp
}

// finish closes the form with the button's result (like ModalResult). The form stays open when some field has a
// message of the program, e.g. from the button's procedure, and with the default button also a message of the
// library; the cancel button does not look at this. When the procedure closed the form itself or opened another
// one, there is nothing to finish.
func (rt *Runtime) finish(button *Node) {
	rt.st.Lock()
	left := rt.nav != ""
	rt.st.Unlock()
	if left {
		return
	}
	if !rt.leaving {
		now, checks := rt.render(), checksForm(button)
		var first *Control
		for _, n := range rt.form.order {
			b := rt.bound[n.Key]
			if b == nil {
				continue
			}
			bad := b.ctl.Error != "" && now.editable[n.Key] && (checks || !b.ctl.owns())
			if cells, ok := b.ext.(interface{ hasErrors() bool }); ok && now.clickable[n.Key] {
				bad = bad || cells.hasErrors()
			}
			if first == nil && bad {
				first = b.ctl
			}
		}
		if first != nil {
			if !rt.focusAsked() {
				first.SetFocus()
			}
			return
		}
	}
	result, _ := rt.textProp(button, "result")
	rt.closeWith(result)
}

// closeWith closes the window with a result: a button with result or an element that ends the window itself
// (wizard).
func (rt *Runtime) closeWith(result string) {
	if rt.close != nil {
		rt.close(result)
		return
	}
	(&Window{rt: rt}).CloseWith(result)
	// A library window may do something more in the response event before the waiting procedure moves on.
	if f, ok := rt.value.Interface().(interface{ answered(*Runtime, string) }); ok {
		f.answered(rt, result)
	}
}

// change is an element whose value the user changed. row is the row number or -1; alive reports whether the
// change still makes sense at the moment the procedure is called (nil: always).
type change struct {
	n     *Node
	row   int
	event string // attribute with the procedure's name; empty means onchange
	alive func() bool
}

// accept writes the values from the page into the program's struct. It returns the changes for which procedures
// have to be called, and the keys of the elements whose look the page itself changed. The lock in the window is
// not a safeguard: the program rejects a change of a hidden, disabled or read-only control and an item outside the
// list.
func (rt *Runtime) accept(values map[string]any, seen *snapshot) (changes []change, touched map[string]bool) {
	touched = map[string]bool{}
	rt.force, rt.entered = map[string]bool{}, map[string]bool{}
	for _, n := range rt.form.order {
		b := rt.bound[n.Key]
		if b == nil {
			continue
		}
		spec := vocabulary[n.Kind]
		if spec.accept != nil {
			changes = append(changes, spec.accept(rt, n, b, values, seen, touched)...)
			continue
		}
		raw, sent := values[n.Key]
		if !sent || !seen.editable[n.Key] {
			continue
		}
		switch val := raw.(type) {
		case bool:
			if b.check != nil && *b.check != val {
				*b.check = val
				changes = append(changes, change{n: n, row: -1})
				touched[n.Key] = true
			}
		case string:
			if b.set != nil {
				rt.entered[n.Key] = b.get(n, rt.locale()) != val
				changed, redraw := b.set(n, val, rt.locale())
				if changed {
					changes = append(changes, change{n: n, row: -1})
					touched[n.Key] = true
				}
				if redraw && n.Key != rt.typing { // while the user is typing, the field stays as it is
					rt.force[n.Key] = true
				}
				continue
			}
			if b.text == nil || *b.text == val {
				continue
			}
			if spec.valid != nil && !spec.valid(rt, n, val) {
				continue
			}
			*b.text = val
			changes = append(changes, change{n: n, row: -1})
			touched[n.Key] = true
		}
	}
	return changes, touched
}

// focusAsked reports whether the program moved the cursor and the page does not know it yet.
func (rt *Runtime) focusAsked() bool {
	for _, b := range rt.bound {
		if b.ctl.focus != 0 {
			return true
		}
	}
	return false
}

// takeFocus returns the control to which the program last moved the cursor, and forgets the requests.
func (rt *Runtime) takeFocus() string {
	key, last := "", int64(0)
	for _, n := range rt.form.order {
		if b := rt.bound[n.Key]; b != nil {
			if b.ctl.focus > last {
				key, last = n.Key, b.ctl.focus
			}
			b.ctl.focus = 0
		}
	}
	if key != "" {
		rt.reveal(key)
	}
	return key
}

// --- local server ---

// Texts of the page itself (not of the form). The seed of the library's message catalogue.
var pageTexts = map[string][2]string{
	"pl": {"Pracuję…", "Brak odpowiedzi programu"},
	"en": {"Working…", "No response from the program"},
}

// Handler serves the form: the page at "/", its stylesheet and script, and the event endpoint.
// It answers only requests addressed to this machine.
func (rt *Runtime) Handler() http.Handler {
	rt.once.Do(func() { rt.handler = rt.newHandler() })
	return rt.handler
}

func (rt *Runtime) newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", rt.servePage)
	mux.HandleFunc("GET /sform.css", func(w http.ResponseWriter, r *http.Request) {
		serveStylesheet(w, rt.Styles, rt.app)
	})
	mux.HandleFunc("GET /icon/{file}", rt.serveIcon)
	mux.HandleFunc("GET /style/{file...}", func(w http.ResponseWriter, r *http.Request) { serveStyleFile(w, r, rt.Styles) })
	mux.HandleFunc("GET /live", rt.serveLive)
	mux.HandleFunc("GET /file", rt.serveFile)
	mux.HandleFunc("GET /text", rt.serveText)
	mux.HandleFunc("POST /cancel", rt.serveCancel)
	mux.HandleFunc("GET /sform.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		fmt.Fprint(w, script+elementJS()+windowJS)
	})
	mux.HandleFunc("POST /event", rt.serveEvent)
	mux.HandleFunc("GET /backdrop", rt.serveBackdrop)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A program with owners says itself who is allowed, and a preview with Guarded has a guard at the caller; without
		// them the form is a window of this machine.
		if !rt.guarded && !(rt.app != nil && rt.app.Owner != nil) && !localRequest(r) {
			http.Error(w, "this form is served to the local machine only", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

// inlineTypes are the kinds of files the browser shows by itself, without executing anything from the file.
// Every other file is downloaded.
var inlineTypes = map[string]string{
	"pdf": "application/pdf", "png": "image/png", "jpg": "image/jpeg", "jpeg": "image/jpeg", "gif": "image/gif",
	"webp": "image/webp", "txt": "text/plain; charset=utf-8",
	// SVG may have a script: the page shows it as an <img>, in which the script does not run, and opened directly in a
	// tab it gets the sandboxedTypes header.
	"svg": "image/svg+xml",
}

// sandboxedTypes get, when served, a policy that blocks scripts, outside resources and forms, also when the file
// was opened directly at its address.
var sandboxedTypes = map[string]bool{"image/svg+xml": true}

// inlineType: the kind of file the browser shows by itself; empty when it has to be downloaded.
func inlineType(name string) string {
	return inlineTypes[strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")]
}

// serveFile serves the file the form shows now. Like the form's page, it does not require a token: it changes
// nothing, and a foreign page cannot read the response.
func (rt *Runtime) serveFile(w http.ResponseWriter, r *http.Request) {
	if _, ok := rt.enter(r.Context()); !ok {
		busy(w)
		return
	}
	var f Attachment
	found := false
	i, err := strconv.Atoi(r.URL.Query().Get("i"))
	if n := rt.form.byKey[r.URL.Query().Get("name")]; n != nil && err == nil && rt.snap != nil && rt.snap.shown[n.Key] {
		if get := vocabulary[n.Kind].download; get != nil {
			f, found = get(rt.bound[n.Key], i)
		}
	}
	rt.mu.Unlock()
	if !found {
		http.NotFound(w, r)
		return
	}
	data := f.Data
	if data == nil && f.Load != nil {
		// Outside the event queue: a slow source of the file does not stop the form.
		if data, err = f.Load(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	typ := inlineType(f.Name)
	disposition := "inline"
	if typ == "" {
		typ, disposition = "application/octet-stream", "attachment"
	}
	h := w.Header()
	h.Set("Content-Type", typ)
	h.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": f.Name}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	if sandboxedTypes[typ] {
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	h.Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data)
}

// localRequest reports whether the request is addressed to this machine.
func localRequest(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

func (rt *Runtime) servePage(w http.ResponseWriter, r *http.Request) {
	// A procedure is running that has already shown something (progress or a modal window): the page gets the
	// intermediate state at once, and asks for the final state by itself.
	rt.st.Lock()
	waiting := rt.waiting
	rt.st.Unlock()
	rt.liveMu.Lock()
	interim := rt.livePage
	rt.liveMu.Unlock()
	if waiting == nil && interim != nil && !rt.mu.TryLock() {
		rt.writePage(w, interim, true, "")
		return
	} else if waiting == nil && interim != nil {
		rt.mu.Unlock()
	}
	redirect, ok := rt.enter(r.Context())
	if !ok {
		if redirect == "" {
			busy(w)
			return
		}
		relativeRedirect(w, redirect)
		return
	}
	// The procedure ended after a modal window and opened another form: the page goes straight to it.
	rt.st.Lock()
	redirect, rt.nav = rt.nav, ""
	rt.st.Unlock()
	if redirect != "" {
		rt.mu.Unlock()
		relativeRedirect(w, redirect)
		return
	}
	rt.show()
	focus := rt.takeFocus()
	if focus == "" {
		focus = rt.firstFocus()
	}
	rt.snap = rt.render()
	snap := rt.snap
	rt.mu.Unlock()

	rt.writePage(w, snap, false, focus)
}

// writePage writes the page around the form's HTML; interim marks an intermediate state of a running procedure.
// focus is the control that gets the cursor.
// Every load gets a view number: only the page loaded last is active.
func (rt *Runtime) writePage(w http.ResponseWriter, snap *snapshot, interim bool, focus string) {
	loc := rt.locale()
	esc := html.EscapeString
	texts, ok := pageTexts[rt.Lang]
	if !ok {
		texts = pageTexts["en"]
	}
	rt.st.Lock()
	class := "sf-page"
	if rt.modal {
		class += " sf-modal"
	}
	over := rt.modal && rt.under != nil
	if over {
		class += " sf-over"
	}
	rt.st.Unlock()
	// The page script removes the marker as its first action; it stays when the script is blocked or did not load,
	// and then the style sheet shows the data-sf-noscript bar instead of a form that pretends to work.
	attrs := fmt.Sprintf(` data-sf-noscript data-sf-view="%d"`, rt.view.Add(1))
	if rt.app != nil {
		if theme := rt.app.themeOf(rt.settingsOwner()); theme != "" {
			attrs += ` data-sf-theme="` + esc(theme) + `"`
		}
	}
	if rt.app != nil && rt.app.SystemScrollbars {
		attrs += ` data-sf-scrollbars="system"`
	}
	if rt.app != nil && rt.app.LastPageClosed != nil {
		attrs += ` data-sf-presence="` + esc(rt.base+presencePath) + `"`
	}
	if rt.app != nil && rt.app.QuitCloses {
		// The browser lets a page close the window only with one entry in the history: the page navigates without new
		// entries.
		attrs += " data-sf-replace"
	}
	if rt.id != "" {
		attrs += fmt.Sprintf(` data-sf-idle="%d"`, int(rt.app.idleTimeout().Seconds()))
	}
	if interim {
		attrs += " data-sf-sync"
	}
	if focus != "" {
		attrs += ` data-sf-focus="` + esc(focus) + `"`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, "<!DOCTYPE html>\n<html lang=\"%s\"%s>\n<head>\n<meta charset=\"utf-8\">\n", esc(rt.Lang), attrs)
	fmt.Fprint(w, "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(w, "<title>%s</title>\n<link rel=\"stylesheet\" href=\"sform.css\">\n<script src=\"sform.js\" defer></script>\n</head>\n<body class=\"%s\">\n", esc(snap.title), class)
	if over {
		// Image of the form under the window: a separate document without a script, so its names and fields do not mix
		// with the window.
		fmt.Fprint(w, "<iframe class=\"sf-backdrop\" src=\"backdrop\" title=\"\" tabindex=\"-1\" aria-hidden=\"true\" inert></iframe>\n")
	}
	fmt.Fprintf(w, "<div class=\"sf-noscript\" role=\"alert\">%s</div>\n", esc(loc.msg("no-script")))
	fmt.Fprintf(w, "<div class=\"sf-status\" role=\"status\" hidden data-busy=\"%s\" data-error=\"%s\"></div>\n", esc(texts[0]), esc(texts[1]))
	// The window's message bar: takeover by another window and approaching expiry.
	fmt.Fprintf(w, "<div class=\"sf-notice\" role=\"alert\" hidden data-other=\"%s\" data-use=\"%s\" data-expires=\"%s\" data-extend=\"%s\"></div>\n",
		esc(loc.msg("other-window")), esc(loc.msg("use-here")), esc(loc.msg("expires")), esc(loc.msg("extend")))
	// Header buttons: „od nowa” ("start over", when the form wants it and the program can create the instance again),
	// the pin and the default settings (when there is a settings store and the form has something to set).
	tools := ""
	if spellingSwitch(rt.form) {
		tools += fmt.Sprintf("<button type=\"button\" class=\"sf-button\" data-sf-spelling aria-pressed=\"%t\">%s</button>", formSpelling(rt, rt.form.Root), esc(loc.msg("spelling")))
	}
	if rt.settable() {
		tools += fmt.Sprintf("<button type=\"button\" class=\"sf-button sf-pin\" data-sf-pin aria-pressed=\"%t\">%s</button>", rt.pin, esc(loc.msg("pin")))
		tools += fmt.Sprintf("<button type=\"button\" class=\"sf-button\" data-sf-defaults>%s</button>", esc(loc.msg("defaults")))
	}
	if rt.id != "" && rt.form.Root.attrs["startover"].Raw == "true" {
		tools += fmt.Sprintf("<button type=\"button\" class=\"sf-button\" data-sf-startover>%s</button>", esc(loc.msg("start-over")))
	}
	if tools != "" {
		fmt.Fprintf(w, "<div class=\"sf-window-tools\" data-confirm=\"%s\" data-yes=\"%s\" data-no=\"%s\">%s</div>\n",
			esc(loc.msg("discard")), esc(loc.msg("yes")), esc(loc.msg("no")), tools)
	}
	fmt.Fprint(w, snap.html)
	fmt.Fprint(w, "</body>\n</html>\n")
}

// backdrop is the still image of the form under a modal window (App.ModalOverForm, ADR 0010 point 10): the state at
// the moment the window opened and whether the form was itself a modal window.
type backdrop struct {
	snap  *snapshot
	modal bool
}

// serveBackdrop serves the image of the form that opened this window: plain HTML with the style sheet, without a
// script and without header buttons. It changes nothing, so like the form's page it does not require a token.
func (rt *Runtime) serveBackdrop(w http.ResponseWriter, r *http.Request) {
	rt.st.Lock()
	under, modal := rt.under, rt.modal
	rt.st.Unlock()
	if under == nil || !modal {
		http.NotFound(w, r)
		return
	}
	esc := html.EscapeString
	attrs := ""
	if rt.app != nil {
		if theme := rt.app.themeOf(rt.settingsOwner()); theme != "" {
			attrs += ` data-sf-theme="` + esc(theme) + `"`
		}
	}
	class := "sf-page sf-still"
	if under.modal {
		class += " sf-modal"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'none'")
	fmt.Fprintf(w, "<!DOCTYPE html>\n<html lang=\"%s\"%s>\n<head>\n<meta charset=\"utf-8\">\n", esc(rt.Lang), attrs)
	fmt.Fprintf(w, "<title>%s</title>\n<link rel=\"stylesheet\" href=\"sform.css\">\n</head>\n<body class=\"%s\">\n", esc(under.snap.title), class)
	fmt.Fprint(w, under.snap.html)
	fmt.Fprint(w, "</body>\n</html>\n")
}

// relativeRedirect redirects to a relative address without turning it into an absolute one (http.Redirect does
// that), so that the program can be mounted under any path.
func relativeRedirect(w http.ResponseWriter, to string) {
	w.Header().Set("Location", to)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusSeeOther)
}

func (rt *Runtime) authorized(w http.ResponseWriter, r *http.Request) bool {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Sform-Token")), []byte(rt.token)) != 1 {
		http.Error(w, "missing or wrong token", http.StatusForbidden)
		return false
	}
	return true
}

// publish makes the current look of the element available to the page before the procedure ends. It is called by
// the program's procedure (through the progress control), so the form's state is consistent at this moment.
func (rt *Runtime) publish(n *Node) {
	if !rt.inEvent {
		return // outside an event the page gets everything anyway
	}
	snap := rt.render()
	rt.liveMu.Lock()
	if rt.live == nil {
		rt.live = map[string]string{}
	}
	rt.live[n.Key] = snap.leaf[n.Key]
	rt.livePage = snap
	rt.liveSeq++
	rt.liveMu.Unlock()
}

// serveLive serves what the procedure published while working. It does not wait for the end of the event.
func (rt *Runtime) serveLive(w http.ResponseWriter, r *http.Request) {
	if !rt.authorized(w, r) {
		return
	}
	since, _ := strconv.ParseInt(r.URL.Query().Get("seq"), 10, 64)
	var resp struct {
		Seq   int64       `json:"seq"`
		Nodes []nodePatch `json:"nodes,omitempty"`
	}
	rt.liveMu.Lock()
	resp.Seq = rt.liveSeq
	if rt.liveSeq != since {
		for key, h := range rt.live {
			resp.Nodes = append(resp.Nodes, nodePatch{key, h})
		}
	}
	rt.liveMu.Unlock()
	writeJSON(w, resp)
}

// serveCancel passes a cancel request to the element that can accept it. It does not wait in the event queue: the
// event running right now has to learn about it.
func (rt *Runtime) serveCancel(w http.ResponseWriter, r *http.Request) {
	if !rt.authorized(w, r) {
		return
	}
	if b := rt.bound[r.URL.Query().Get("name")]; b != nil {
		if c, ok := b.ext.(interface{ requestCancel() }); ok {
			c.requestCancel()
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *Runtime) serveEvent(w http.ResponseWriter, r *http.Request) {
	if !rt.authorized(w, r) {
		return
	}
	// A page loaded earlier than the last one is no longer active (the same instance in two windows).
	if v := r.Header.Get("X-Sform-View"); v != "" && v != strconv.FormatInt(rt.view.Load(), 10) {
		writeJSON(w, eventResponse{Stale: true})
		return
	}
	var req eventRequest
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		// An event with a file: the „event” part is an ordinary event, the „file” part is the content of the file.
		r.Body = http.MaxBytesReader(w, r.Body, MaxUpload+1<<20)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, "the file is too large or the request is malformed", http.StatusRequestEntityTooLarge)
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, header, err := r.FormFile("file")
		if err != nil || json.Unmarshal([]byte(r.FormValue("event")), &req) != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, MaxUpload+1))
		if err != nil || len(data) > MaxUpload {
			http.Error(w, "the file is too large", http.StatusRequestEntityTooLarge)
			return
		}
		// The name alone, without a path, whatever system it came from.
		name := header.Filename
		if i := strings.LastIndexAny(name, `/\`); i >= 0 {
			name = name[i+1:]
		}
		req.fileName, req.fileData, req.hasFile = name, data, true
	} else if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	resp := rt.event(r.Context(), &req)
	writeJSON(w, resp)
}

// clock is the library's clock (preview, calendar, history, signature); golden-file tests set a fixed moment.
var clock = time.Now

// text draws the window as text with its current state, like Form.Text draws a file with values.
func (rt *Runtime) text(o TextOptions) string { rt.settle(); return rt.form.text(rt, o) }

// Text writes the window as plain text with its current state: what the program set and what the page has
// sent with its last event. The language is the window's own (o.Lang is not used). Call it from a procedure
// of this form or when no procedure runs; the page asks for the same text at "text" (see Handler).
func (rt *Runtime) Text(w io.Writer, o TextOptions) error {
	_, err := io.WriteString(w, rt.text(o))
	return err
}

// serveText serves the window as text: text?width=80&unicode=1. Like the form's page, it does not require a token,
// because it changes nothing, and a foreign page cannot read the response. There are no ANSI colours here (ADR 0035
// point 7).
func (rt *Runtime) serveText(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	width, _ := strconv.Atoi(q.Get("width"))
	o := TextOptions{Width: min(width, maxTextWidth), Unicode: q.Get("unicode") == "1"}
	if _, ok := rt.enter(r.Context()); !ok {
		busy(w)
		return
	}
	text := rt.text(o)
	rt.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	io.WriteString(w, text)
}

// busy answers that the form is handling another event and the page should try later.
func busy(w http.ResponseWriter) {
	http.Error(w, "the form is busy", http.StatusServiceUnavailable)
}

// writeJSON sends the event's response as JSON.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// serveStylesheet sends the library's style sheet, after it the program's styles and the application's style
// sheet, when the window has an application.
func serveStylesheet(w http.ResponseWriter, styles []Style, app *App) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	own := ""
	if app != nil {
		own = app.CSS
	}
	w.Write([]byte(fullStylesheet(styles, own)))
}
