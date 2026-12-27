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
	pin    bool   // pinezka: stan widoku jest zapamiętywany dla właściciela
	stored []byte // ustawienia tak, jak leżą w magazynie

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

	converted map[string][2]string // notatka → tekst i jego HTML

	guarded     bool // dostępu pilnuje wywołujący (Preview.Guarded, ADR 0062): bez sprawdzania nazwy lokalnej
	form        *Form
	method      func(name string) reflect.Value // procedura programu o tej nazwie
	value       reflect.Value                   // struktura programu (wskaźnik); Window.Get i Set czytają z niej wartości
	acting      string                          // klucz przycisku, którego czynność standardowa właśnie trwa
	userChanged func(n *Node)                   // użytkownik zmienił kontrolkę: program bez struktury zdejmuje swój komunikat
	debug       debugLog                        // dziennik debugowania okna (debug.go)
	today       func() time.Time                // chwila okna podglądu z danymi (ADR 0061); nil to zegar
	dropped     func()                          // okno znika: zdarzenie destroy programu bez struktury (program.go)
	failure     error                           // błąd programu bez struktury poza zdarzeniem (oncreate przy otwarciu)
	absent      map[string]bool                 // procedury opcjonalne, których program nie ma: wywołanie nic nie robi
	warns       []string
	bound       map[string]*binding
	late        []lateRef                    // klamry na atrybutach czytanych wprost z drzewa (var.go)
	listen      map[string]map[string]string // zdarzenia wspólne, których słucha program: klucz → zdarzenie → procedura (events.go)
	state       map[string][3]bool           // widoczny, dostępny, tylko do odczytu po ostatnim rysowaniu
	token       string

	mu      sync.Mutex  // zdarzenia jednego formularza idą po kolei
	inEvent bool        // trwa procedura zdarzenia (a nie samo pokazanie strony)
	reshow  atomic.Bool // formularz otwarto ponownie: onshow ma się wykonać jeszcze raz

	// Program z wieloma formularzami (app.go): ten Runtime to jeden egzemplarz formularza.
	app      *App
	class    *formClass
	id       string // identyfikator egzemplarza; pusty dla formularza dodanego przez Add
	path     string // adres względem korzenia programu, np. "InvoiceForm/7f3a/"
	base     string // droga od strony formularza do korzenia programu: "../" albo "../../"
	arg      any    // argument otwarcia, potrzebny do „od nowa”
	owner    ownerInfo
	lastUsed atomic.Int64
	closed   atomic.Bool
	dirty    atomic.Bool  // strona przysłała jakąś zmianę
	view     atomic.Int64 // numer ostatnio załadowanej strony; tylko ona jest aktywna
	handler  http.Handler
	once     sync.Once

	// Pola pod st zmienia także inny formularz.
	st      sync.Mutex
	nav     string              // dokąd strona ma przejść po tym zdarzeniu
	bye     *closeNotice        // App.QuitCloses: zamiast nav strona zamyka okno (appbar.go)
	opener  *Runtime            // egzemplarz, który otworzył ten
	modal   bool                // otwarty modalnie
	under   *backdrop           // App.ModalOverForm: obraz formularza, który otworzył to okno
	result  chan closing        // tu trafia wynik okna modalnego
	waiting *Runtime            // okno modalne, na które czeka procedura tego formularza
	modalCh chan string         // sygnał dla obsługi zdarzenia: procedura otworzyła okno modalne
	deliver func()              // oddaje wynik okna procedurze, która na nie czeka
	close   func(result string) // zastępuje zamknięcie okna w podglądzie
	asked   bool                // trwające zdarzenie otworzyło okno modalne, więc jego odpowiedź nie ma odbiorcy

	// Stan pokazywany w trakcie długiej procedury (postęp).
	liveMu   sync.Mutex
	live     map[string]string
	liveSeq  int64
	livePage *snapshot         // cała strona w stanie pośrednim, dla okna otwartego w trakcie procedury
	force    map[string]bool   // elementy, które strona pokazuje inaczej, niż program je przyjął
	leaving  bool              // trwa kliknięcie przycisku anulowania
	open     map[string]string // co użytkownik otworzył: element → stan (open.go)
	spell    map[string]bool   // sprawdzanie pisowni wybrane przez użytkownika: "" formularz, klucz pole (spelling.go)
	typing   string            // kontrolka, w której użytkownik jest w trakcie pisania
	entered  map[string]bool   // kontrolki, w których użytkownik coś zmienił w tym zdarzeniu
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

// created woła procedurę oncreate formularza.
func (rt *Runtime) created() {
	if h, ok := rt.form.Root.attrs["oncreate"]; ok {
		rt.call(h.Raw)
	}
}

// bind wiąże formularz ze strukturą, nie wołając jeszcze żadnej procedury programu.
func bind(form *Form, target any) (*Runtime, error) {
	v := reflect.ValueOf(target)
	return bindValue(form, v, func(name string) reflect.Value { return v.MethodByName(name) })
}

// bindValue wiąże formularz ze wskaźnikiem na strukturę; procedury znajduje method (program albo podgląd).
func bindValue(form *Form, v reflect.Value, find func(name string) reflect.Value) (*Runtime, error) {
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil, &BindError{[]string{"the form value must be a pointer to a struct"}}
	}
	if form.changes() {
		form = form.clone() // okno zmienia atrybuty: własna kopia drzewa (ADR 0043)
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
	// Pole typu Window daje procedurom dostęp do okna: otwieranie i zamykanie formularzy.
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
			// Kolumnę bez source obsługuje finder programu spoza Go albo podglądu; program w Go nie ma jak go podać.
			problems = append(problems, fmt.Sprintf("missing source: the column %s of the grid %s with type=\"lookup\" needs \"source\", the procedure that finds the records", s.Field, s.Grid))
			continue
		}
		rec := recordType(v.Elem(), s)
		if rec == nil {
			continue // brak pola zgłosiło już wiązanie tego pola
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

	// Stan początkowy z pliku formularza. Atrybut w klamrach wylicza program, więc pole zostaje domyślne.
	static := staticState{&Values{}, form}
	for _, n := range form.order {
		b := rt.bound[n.Key]
		if b == nil {
			continue
		}
		// Własny stan kontrolki: wyłączony kontener nie zapisuje się w polach, które w nim stoją.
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

// --- stan dla renderera: struktura programu zamiast pliku ---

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

// ownBool to wartość samego elementu, bez kontenerów, w których stoi.
func (rt *Runtime) ownBool(n *Node, key string, def bool) bool {
	if v, ok := n.attrs[key]; ok && v.Ref {
		if b := rt.bound[v.Raw]; b != nil && b.check != nil {
			return *b.check // „idź za tym polem wyboru”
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

// --- zdarzenia ---

type eventRequest struct {
	Version int64          `json:"version"`
	Values  map[string]any `json:"values"`
	Event   struct {
		Kind string `json:"kind"` // change | click | select | element | sync
		Name string `json:"name"`
		Arg  string `json:"arg"` // treść zdarzenia własnego elementu
	} `json:"event"`

	fileName string // plik przysłany razem ze zdarzeniem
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
	Off    bool   `json:"off,omitempty"` // kontener wyłączony
}

type eventResponse struct {
	Version int64         `json:"version"`
	Form    string        `json:"form,omitempty"`  // cały formularz, gdy strona ma nieaktualny stan
	Go      string        `json:"go,omitempty"`    // adres formularza, do którego strona ma przejść
	Stale   bool          `json:"stale,omitempty"` // formularz załadowano później w innym oknie
	Nodes   []nodePatch   `json:"nodes,omitempty"`
	Hidden  []hiddenPatch `json:"hidden,omitempty"`
	Focus   string        `json:"focus,omitempty"` // kontrolka, do której program przeniósł kursor
	Error   string        `json:"error,omitempty"`
	Text    string        `json:"text,omitempty"`  // zdarzenie "copy": kontener jako tekst do schowka
	Close   *closeNotice  `json:"close,omitempty"` // App.QuitCloses: strona zamyka okno, a gdy nie może, pokazuje to
}

// closeNotice: tytuł i tekst, które strona pokazuje zamiast formularza, gdy przeglądarka nie pozwoli zamknąć okna.
type closeNotice struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// show wywołuje procedurę onshow przy pierwszym pokazaniu formularza.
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

// enter czeka na kolej tego formularza. Gdy jego procedura czeka na okno modalne, zamiast kolei zwraca
// adres tego okna: do formularza pod spodem nie da się wtedy wrócić.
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

// event przyjmuje jedno zdarzenie ze strony. Procedury biegną w osobnej gorutynie: gdy któraś otworzy okno
// modalne, strona dostaje odpowiedź „przejdź do okna” od razu, a procedura czeka na jego wynik.
func (rt *Runtime) event(ctx context.Context, req *eventRequest) eventResponse {
	redirect, ok := rt.enter(ctx)
	if !ok {
		return eventResponse{Go: redirect}
	}
	// Formularz wspólny (Add) w programie z właścicielami: procedura działa w imieniu tego, kto kliknął.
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
			// Pod blokadą, z wartościami, które strona przysłała razem z prośbą.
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

// run wykonuje zdarzenie pod blokadą formularza. Strona przysyła bieżące wartości wszystkich kontrolek,
// więc procedura zawsze widzi to, co użytkownik ma na ekranie.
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
		// Procedura programu zawiodła w połowie: stan mógł się zmienić, więc strona dostaje całość od nowa.
		if p := recover(); p != nil {
			rt.version++
			resp = rt.full()
			resp.Error = fmt.Sprint(p)
		}
		rt.inEvent = false
		if rt.asked {
			if b := rt.bound[req.Event.Name]; b != nil && !rt.focusAsked() {
				b.ctl.SetFocus() // jak w Delphi: po oknie kursor wraca tam, skąd je otwarto
			}
			return // kursor i przejście czekają na stronę, która załaduje się po oknie modalnym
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
		return eventResponse{Version: rt.version} // strona już pokazuje wybrany styl
	case "quit":
		rt.quitEvent() // odpowiedź dostaje adres albo zamknięcie okna z rt.nav i rt.bye (defer wyżej)
		return eventResponse{Version: rt.version}
	}
	// "sync": strona pokazała stan pośredni (otwarto ją w trakcie procedury) i prosi o stan końcowy.
	if rt.snap == nil || req.Version != rt.version || req.Event.Kind == "sync" {
		return rt.full()
	}
	if req.Event.Kind == "open" || req.Event.Kind == "spelling" {
		return eventResponse{Version: rt.version} // strona już pokazuje, co wybrano
	}
	prev := rt.snap

	clicked := rt.form.byKey[req.Event.Name]
	if req.Event.Kind != "click" || clicked == nil || !vocabulary[clicked.Kind].clickable {
		clicked = nil // kliknięcie pola albo notatki to zdarzenie wspólne (events.go), nie naciśnięcie przycisku
	}
	// Przycisk anulowania działa zawsze: niczego nie sprawdza i nie zatwierdza.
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
		// Plik przyjmuje element wskazany zdarzeniem, o ile strona mogła go w tej chwili zmienić.
		if n := rt.form.byKey[req.Event.Name]; n != nil && prev.editable[n.Key] {
			if up := vocabulary[n.Kind].upload; up != nil && up(rt.bound[n.Key], n, req.fileName, req.fileData, rt.locale()) {
				changed = append(changed, change{n: n, row: -1})
			}
		}
	}
	entered := func(n *Node, c *Control) bool {
		return !rt.leaving && (rt.entered[n.Key] || req.Event.Kind == "change" && n.Key == req.Event.Name || c.owns())
	}
	echo := rt.render()                   // to, co strona już pokazuje: poprzedni stan z wartościami wpisanymi przez użytkownika
	rt.validate(echo, rt.typing, entered) // procedura zmiany widzi już komunikat biblioteki w Error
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
		rt.validate(rt.render(), rt.typing, entered) // procedura mogła poprawić wartość
	}
	// Elementy domykają to, co użytkownik zostawił (np. wiersz tabeli w edycji); błąd wstrzymuje przycisk.
	settled := true
	for _, n := range rt.form.order {
		if after := vocabulary[n.Kind].after; !rt.leaving && after != nil && rt.bound[n.Key] != nil {
			settled = after(rt, n, rt.bound[n.Key], clicked != nil) && settled
		}
	}
	if n := clicked; n != nil && vocabulary[n.Kind].clickable && prev.clickable[n.Key] {
		// Przycisk musi być dostępny i w stanie, który widziała strona, i po procedurach zmian. Domyślny działa
		// tylko wtedy, gdy wartości zgadzają się z plikiem formularza.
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
		// Zdarzenie wspólne (ADR 0045) przychodzi po zmianach wartości, więc procedura wyjścia widzi już nową wartość.
		if clicked == nil {
			rt.sharedEvent(req.Event.Kind, req.Event.Name)
		}
	}

	if req.Event.Kind == "element" {
		// Zdarzenie własne elementu (np. zmiana strony tabeli); element sam sprawdza jego treść.
		n := rt.form.byKey[req.Event.Name]
		if n != nil && vocabulary[n.Kind].event != nil && prev.clickable[n.Key] && rt.render().clickable[n.Key] {
			vocabulary[n.Kind].event(rt, n, rt.bound[n.Key], req.Event.Arg)
		}
	}

	if req.Event.Kind == "view" {
		rt.viewEvent(req.Event.Name)
	}
	rt.saveSettings()
	rt.validate(rt.render(), rt.typing, ownError) // komunikat znika, gdy tylko przestaje być prawdą

	rt.version++
	cur := rt.render()
	rt.snap = cur
	resp.Version = rt.version
	for _, n := range rt.form.order {
		if h, ok := cur.leaf[n.Key]; ok && (h != prev.leaf[n.Key] || rt.force[n.Key]) {
			if touched[n.Key] && h == echo.leaf[n.Key] && !rt.force[n.Key] {
				continue // różni się tylko wartością, którą strona sama przysłała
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

// finish zamyka formularz z wynikiem przycisku (jak ModalResult). Formularz zostaje otwarty, gdy któreś pole ma
// komunikat programu, np. od procedury przycisku, a przy przycisku domyślnym także komunikat biblioteki; przycisk
// anulowania na to nie patrzy. Gdy procedura sama zamknęła formularz albo otworzyła inny, nie ma czego kończyć.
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

// closeWith zamyka okno z wynikiem: przycisk z result albo element, który sam kończy okno (kreator).
func (rt *Runtime) closeWith(result string) {
	if rt.close != nil {
		rt.close(result)
		return
	}
	(&Window{rt: rt}).CloseWith(result)
	// Okno biblioteki może zrobić coś jeszcze w zdarzeniu odpowiedzi, zanim procedura, która czeka, ruszy dalej.
	if f, ok := rt.value.Interface().(interface{ answered(*Runtime, string) }); ok {
		f.answered(rt, result)
	}
}

// change to element, którego wartość zmienił użytkownik. row to numer wiersza albo -1; alive mówi, czy
// zmiana nadal ma sens w chwili wołania procedury (nil: zawsze).
type change struct {
	n     *Node
	row   int
	event string // atrybut z nazwą procedury; pusty znaczy onchange
	alive func() bool
}

// accept zapisuje wartości ze strony do struktury programu. Zwraca zmiany, dla których trzeba wywołać
// procedury, oraz klucze elementów, których wygląd zmieniła sama strona. Blokada w oknie nie jest
// zabezpieczeniem: zmianę kontrolki ukrytej, wyłączonej albo tylko do odczytu oraz pozycję spoza listy
// odrzuca program.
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
				if redraw && n.Key != rt.typing { // w trakcie pisania pole zostaje, jak jest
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

// focusAsked mówi, czy program przeniósł kursor i strona jeszcze o tym nie wie.
func (rt *Runtime) focusAsked() bool {
	for _, b := range rt.bound {
		if b.ctl.focus != 0 {
			return true
		}
	}
	return false
}

// takeFocus zwraca kontrolkę, do której program ostatnio przeniósł kursor, i zapomina o prośbach.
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

// --- serwer lokalny ---

// Teksty samej strony (nie formularza). Zalążek katalogu komunikatów biblioteki.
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
		// Program z właścicielami sam mówi, komu wolno, a podgląd z Guarded ma strażnika u wywołującego; bez nich
		// formularz jest oknem tej maszyny.
		if !rt.guarded && !(rt.app != nil && rt.app.Owner != nil) && !localRequest(r) {
			http.Error(w, "this form is served to the local machine only", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

// inlineTypes to rodzaje plików, które przeglądarka pokazuje sama, bez wykonywania czegokolwiek z pliku.
// Każdy inny plik jest pobierany.
var inlineTypes = map[string]string{
	"pdf": "application/pdf", "png": "image/png", "jpg": "image/jpeg", "jpeg": "image/jpeg", "gif": "image/gif",
	"webp": "image/webp", "txt": "text/plain; charset=utf-8",
	// SVG może mieć skrypt: strona pokazuje go jako <img>, w którym skrypt nie działa, a otwarty wprost w karcie
	// dostaje nagłówek sandboxedTypes.
	"svg": "image/svg+xml",
}

// sandboxedTypes dostają przy oddaniu politykę, która blokuje skrypty, zasoby z zewnątrz i formularze, także
// gdy plik otwarto wprost pod jego adresem.
var sandboxedTypes = map[string]bool{"image/svg+xml": true}

// inlineType: rodzaj pliku, który przeglądarka pokazuje sama; pusty, gdy trzeba go pobrać.
func inlineType(name string) string {
	return inlineTypes[strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")]
}

// serveFile oddaje plik, który formularz teraz pokazuje. Jak strona formularza, nie wymaga żetonu: niczego
// nie zmienia, a cudza strona nie odczyta odpowiedzi.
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
		// Poza kolejką zdarzeń: wolne źródło pliku nie zatrzymuje formularza.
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

// localRequest mówi, czy żądanie jest skierowane do tej maszyny.
func localRequest(r *http.Request) bool {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

func (rt *Runtime) servePage(w http.ResponseWriter, r *http.Request) {
	// Trwa procedura, która już coś pokazała (postęp albo okno modalne): strona dostaje stan pośredni
	// od razu, a po stan końcowy zgłasza się sama.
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
	// Procedura skończyła się po oknie modalnym i otworzyła inny formularz: strona idzie prosto do niego.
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

// writePage wypisuje stronę wokół HTML formularza; interim oznacza stan pośredni z trwającej procedury.
// focus to kontrolka, która dostaje kursor.
// Każde załadowanie dostaje numer widoku: aktywna jest tylko strona załadowana jako ostatnia.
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
	// Oznaczenie zdejmuje skrypt strony jako pierwszą czynność; zostaje, gdy skrypt jest zablokowany albo się nie
	// wczytał, i wtedy arkusz pokazuje pasek data-sf-noscript zamiast formularza, który udaje, że działa.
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
		// Przeglądarka pozwala stronie zamknąć okno tylko z jednym wpisem w historii: strona przechodzi bez nowych wpisów.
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
		// Obraz formularza pod oknem: osobny dokument bez skryptu, więc jego nazwy i pola nie mieszają się z oknem.
		fmt.Fprint(w, "<iframe class=\"sf-backdrop\" src=\"backdrop\" title=\"\" tabindex=\"-1\" aria-hidden=\"true\" inert></iframe>\n")
	}
	fmt.Fprintf(w, "<div class=\"sf-noscript\" role=\"alert\">%s</div>\n", esc(loc.msg("no-script")))
	fmt.Fprintf(w, "<div class=\"sf-status\" role=\"status\" hidden data-busy=\"%s\" data-error=\"%s\"></div>\n", esc(texts[0]), esc(texts[1]))
	// Pasek komunikatów okna: przejęcie przez inne okno i zbliżające się wygaśnięcie.
	fmt.Fprintf(w, "<div class=\"sf-notice\" role=\"alert\" hidden data-other=\"%s\" data-use=\"%s\" data-expires=\"%s\" data-extend=\"%s\"></div>\n",
		esc(loc.msg("other-window")), esc(loc.msg("use-here")), esc(loc.msg("expires")), esc(loc.msg("extend")))
	// Przyciski nagłówka: „od nowa” (gdy formularz tego chce i program umie utworzyć egzemplarz ponownie),
	// pinezka i ustawienia domyślne (gdy jest magazyn ustawień i w formularzu jest co ustawić).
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

// backdrop to nieruchomy obraz formularza pod oknem modalnym (App.ModalOverForm, ADR 0010 pkt 10): stan z chwili
// otwarcia okna i to, czy formularz sam był oknem modalnym.
type backdrop struct {
	snap  *snapshot
	modal bool
}

// serveBackdrop oddaje obraz formularza, który otworzył to okno: sam HTML z arkuszem, bez skryptu i bez
// przycisków nagłówka. Niczego nie zmienia, więc jak strona formularza nie wymaga żetonu.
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

// relativeRedirect odsyła pod adres względny bez przerabiania go na bezwzględny (http.Redirect to robi),
// żeby program dało się zamontować pod dowolną ścieżką.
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

// publish udostępnia stronie bieżący wygląd elementu, zanim procedura się skończy. Woła ją procedura
// programu (przez kontrolkę postępu), więc stan formularza jest w tej chwili spójny.
func (rt *Runtime) publish(n *Node) {
	if !rt.inEvent {
		return // poza zdarzeniem strona i tak dostanie całość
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

// serveLive oddaje to, co procedura opublikowała w trakcie pracy. Nie czeka na koniec zdarzenia.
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

// serveCancel przekazuje prośbę o przerwanie elementowi, który umie ją przyjąć. Nie czeka w kolejce zdarzeń:
// właśnie trwające zdarzenie ma się o niej dowiedzieć.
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
	// Strona załadowana wcześniej niż ostatnia nie jest już aktywna (ten sam egzemplarz w dwóch oknach).
	if v := r.Header.Get("X-Sform-View"); v != "" && v != strconv.FormatInt(rt.view.Load(), 10) {
		writeJSON(w, eventResponse{Stale: true})
		return
	}
	var req eventRequest
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		// Zdarzenie z plikiem: część „event” to zwykłe zdarzenie, część „file” to treść pliku.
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
		// Sama nazwa, bez ścieżki, niezależnie od systemu, z którego przyszła.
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

// clock to zegar biblioteki (podgląd, kalendarz, historia, podpis); testy wzorców ustawiają stałą chwilę.
var clock = time.Now

// text rysuje okno tekstem z jego bieżącym stanem, jak Form.Text plik z wartościami.
func (rt *Runtime) text(o TextOptions) string { rt.settle(); return rt.form.text(rt, o) }

// Text writes the window as plain text with its current state: what the program set and what the page has
// sent with its last event. The language is the window's own (o.Lang is not used). Call it from a procedure
// of this form or when no procedure runs; the page asks for the same text at "text" (see Handler).
func (rt *Runtime) Text(w io.Writer, o TextOptions) error {
	_, err := io.WriteString(w, rt.text(o))
	return err
}

// serveText oddaje okno jako tekst: text?width=80&unicode=1. Jak strona formularza, nie wymaga żetonu,
// bo niczego nie zmienia, a cudza strona nie odczyta odpowiedzi. Kolorów ANSI tu nie ma (ADR 0035 pkt 7).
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

// busy odpowiada, że formularz obsługuje inne zdarzenie i strona ma spróbować później.
func busy(w http.ResponseWriter) {
	http.Error(w, "the form is busy", http.StatusServiceUnavailable)
}

// writeJSON wysyła odpowiedź zdarzenia jako JSON.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// serveStylesheet wysyła arkusz biblioteki, za nim style programu i arkusz aplikacji, gdy okno ma aplikację.
func serveStylesheet(w http.ResponseWriter, styles []Style, app *App) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	own := ""
	if app != nil {
		own = app.CSS
	}
	w.Write([]byte(fullStylesheet(styles, own)))
}
