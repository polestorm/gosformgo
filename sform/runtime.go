package sform

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed assets/sform.js
var script string

// Runtime connects a form with the program's form value and serves it to a browser on the local machine.
// The program owns the state: the page sends what the user did, the program's procedures run, and the page
// receives only the elements that changed.
type Runtime struct {
	// Lang is the language of the form's texts, for example "pl".
	Lang string

	form   *Form
	target reflect.Value // wskaźnik na strukturę formularza w programie
	bound  map[string]*binding
	token  string

	mu      sync.Mutex // zdarzenia jednego formularza idą po kolei
	shown   bool
	version int64
	snap    *snapshot
}

// BindError lists every mismatch between a form and the program's form value.
type BindError struct {
	Problems []string
}

func (e *BindError) Error() string {
	return "the form value does not match the form:\n  " + strings.Join(e.Problems, "\n  ")
}

var (
	itemsType = reflect.TypeFor[[]Item]()
	timeType  = reflect.TypeFor[time.Time]()
)

// Bind connects form with target, a pointer to a struct that has a field for every named control and a
// method for every event procedure, supplied value and source the form declares. The command
// "sform skeleton" prints such a struct. Every mismatch is reported at once in a *BindError.
func Bind(form *Form, target any) (*Runtime, error) {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil, &BindError{[]string{"the form value must be a pointer to a struct"}}
	}
	rt := &Runtime{Lang: "en", form: form, target: v, bound: map[string]*binding{}}
	var problems []string
	c := form.Contract

	for _, f := range c.Fields {
		field := v.Elem().FieldByName(f.Name)
		if f.Element == "table" {
			if b, problem := bindTable(field, f.Name, c); problem != "" {
				problems = append(problems, problem)
			} else {
				rt.bound[f.Name] = b
			}
			continue
		}
		want := controlTypes[f.Element]
		if !field.IsValid() || field.Type() != want {
			problems = append(problems, fmt.Sprintf("missing field: %s sform.%s", f.Name, want.Name()))
			continue
		}
		rt.bound[f.Name] = bindField(field)
	}
	method := func(name, signature string, ok func(t reflect.Type) bool) {
		m := v.MethodByName(name)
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
			method(s.Name, "() float64  // or int, or string", returns(reflect.Float64, reflect.Int, reflect.String))
		default:
			problems = append(problems, fmt.Sprintf("{%s.…}: values with a dot are not supported yet", s.Name))
		}
	}
	for _, s := range c.Sources {
		method(s, "() []sform.Item", func(t reflect.Type) bool {
			return t.NumIn() == 0 && t.NumOut() == 1 && t.Out(0) == itemsType
		})
	}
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
		b.ctl.Visible = static.boolProp(n, "visible", true)
		b.ctl.Enabled = static.boolProp(n, "enabled", true)
		b.ctl.ReadOnly = static.boolProp(n, "readonly", false)
		switch {
		case b.table != nil:
			*b.table.selected() = -1
		case n.Kind == "note":
			*b.text = n.Text
		case b.text != nil:
			*b.text, _ = static.textProp(n, "value")
		case b.check != nil:
			*b.check = static.boolProp(n, "value", false)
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

func (rt *Runtime) call(name string) reflect.Value {
	out := rt.target.MethodByName(name).Call(nil)
	if len(out) == 0 {
		return reflect.Value{}
	}
	return out[0]
}

func (rt *Runtime) boolProp(n *Node, key string, def bool) bool {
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
		case float64:
			return strconv.FormatFloat(out, 'f', -1, 64), true
		case int:
			return strconv.Itoa(out), true
		}
		return "", true
	}
	if b := rt.bound[n.Key]; b != nil && key == "value" && b.text != nil {
		return *b.text, true
	}
	return v.Raw, ok
}

func (rt *Runtime) items(n *Node) []Item {
	if src, ok := n.attrs["source"]; ok {
		return rt.call(src.Raw).Interface().([]Item)
	}
	return staticItems(n)
}

func (rt *Runtime) noteText(n *Node) string {
	if b := rt.bound[n.Key]; b != nil {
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

func (rt *Runtime) rows(table *Node) int { return rt.bound[table.Key].table.rowsValue().Len() }

func (rt *Runtime) selected(table *Node) int { return *rt.bound[table.Key].table.selected() }

func (rt *Runtime) cell(table *Node, row int, cell *Node) reflect.Value {
	return rt.bound[table.Key].table.rowsValue().Index(row).FieldByName(cell.attrs["name"].Raw)
}

func (rt *Runtime) cellText(table *Node, row int, cell *Node) string {
	if f := rt.cell(table, row, cell); f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}

func (rt *Runtime) cellBool(table *Node, row int, cell *Node) bool {
	f := rt.cell(table, row, cell)
	return f.Kind() == reflect.Bool && f.Bool()
}

func (rt *Runtime) cellError(table *Node, row int, cell *Node) string {
	return rt.bound[table.Key].table.cellError(row, cell.attrs["name"].Raw)
}

// bindTable sprawdza pole tabeli: Table[R], gdzie R ma pole dla każdej kontrolki w kolumnach.
func bindTable(field reflect.Value, name string, c Contract) (*binding, string) {
	var columns []Field
	for _, t := range c.Tables {
		if t.Name == name {
			columns = t.Columns
		}
	}
	var want []string
	for _, col := range columns {
		typ := "string"
		if col.Element == "check" {
			typ = "bool"
		}
		want = append(want, col.Name+" "+typ)
	}
	missing := fmt.Sprintf("missing field: %s sform.Table[R], where the row struct R has: %s", name, strings.Join(want, "; "))
	if !field.IsValid() || !field.CanAddr() {
		return nil, missing
	}
	tb, ok := field.Addr().Interface().(tableBinding)
	if !ok {
		return nil, missing
	}
	row := tb.rowsValue().Type().Elem()
	if row.Kind() != reflect.Struct {
		return nil, missing
	}
	for _, col := range columns {
		kind := reflect.String
		if col.Element == "check" {
			kind = reflect.Bool
		}
		if f, ok := row.FieldByName(col.Name); !ok || f.Type.Kind() != kind || !f.IsExported() {
			return nil, missing
		}
	}
	return &binding{ctl: tb.control(), table: tb}, ""
}

func (rt *Runtime) render() *snapshot {
	return rt.form.render(rt, &live{rt.token, rt.version})
}

// --- zdarzenia ---

type eventRequest struct {
	Version int64          `json:"version"`
	Values  map[string]any `json:"values"`
	Event   struct {
		Kind string `json:"kind"` // change | click
		Name string `json:"name"`
	} `json:"event"`
}

type nodePatch struct {
	Key  string `json:"key"`
	HTML string `json:"html"`
}

type hiddenPatch struct {
	Key    string `json:"key"`
	Hidden bool   `json:"hidden"`
}

type eventResponse struct {
	Version int64         `json:"version"`
	Form    string        `json:"form,omitempty"` // cały formularz, gdy strona ma nieaktualny stan
	Nodes   []nodePatch   `json:"nodes,omitempty"`
	Hidden  []hiddenPatch `json:"hidden,omitempty"`
	Error   string        `json:"error,omitempty"`
}

// show wywołuje procedurę onshow przy pierwszym pokazaniu formularza.
func (rt *Runtime) show() {
	if rt.shown {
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

// event przyjmuje jedno zdarzenie ze strony. Strona przysyła bieżące wartości wszystkich kontrolek, więc
// procedura zawsze widzi to, co użytkownik ma na ekranie.
func (rt *Runtime) event(req *eventRequest) (resp eventResponse) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	defer func() {
		// Procedura programu zawiodła w połowie: stan mógł się zmienić, więc strona dostaje całość od nowa.
		if p := recover(); p != nil {
			rt.version++
			resp = rt.full()
			resp.Error = fmt.Sprint(p)
		}
	}()

	rt.show()
	if rt.snap == nil || req.Version != rt.version {
		return rt.full()
	}
	prev := rt.snap

	changed, touched := rt.accept(req.Values, prev)
	echo := rt.render() // to, co strona już pokazuje: poprzedni stan z wartościami wpisanymi przez użytkownika
	for _, c := range changed {
		h, ok := c.n.attrs["onchange"]
		switch {
		case !ok:
		case c.row < 0:
			rt.call(h.Raw)
		case c.row < rt.rows(c.n): // wcześniejsza procedura mogła usunąć wiersz
			rt.target.MethodByName(h.Raw).Call([]reflect.Value{reflect.ValueOf(c.row)})
		}
	}
	if req.Event.Kind == "click" {
		// Przycisk musi być dostępny i w stanie, który widziała strona, i po procedurach zmian.
		n := rt.form.byKey[req.Event.Name]
		if n != nil && n.Kind == "button" && prev.clickable[n.Key] && rt.render().clickable[n.Key] {
			if h, ok := n.attrs["onclick"]; ok {
				rt.call(h.Raw)
			}
		}
	}

	rt.version++
	cur := rt.render()
	rt.snap = cur
	resp.Version = rt.version
	for _, n := range rt.form.order {
		if h, ok := cur.leaf[n.Key]; ok && h != prev.leaf[n.Key] {
			if touched[n.Key] && h == echo.leaf[n.Key] {
				continue // różni się tylko wartością, którą strona sama przysłała
			}
			resp.Nodes = append(resp.Nodes, nodePatch{n.Key, h})
		}
		if hid, ok := cur.hidden[n.Key]; ok && hid != prev.hidden[n.Key] {
			resp.Hidden = append(resp.Hidden, hiddenPatch{n.Key, hid})
		}
	}
	return resp
}

// change to kontrolka, której wartość zmienił użytkownik; row to wiersz tabeli albo -1.
type change struct {
	n   *Node
	row int
}

// accept zapisuje wartości ze strony do struktury programu. Zwraca zmiany, dla których trzeba wywołać
// procedury, oraz klucze elementów, których wygląd zmieniła sama strona. Blokada w oknie nie jest
// zabezpieczeniem: zmianę kontrolki ukrytej, wyłączonej albo tylko do odczytu oraz pozycję spoza listy
// odrzuca program.
func (rt *Runtime) accept(values map[string]any, seen *snapshot) (changes []change, touched map[string]bool) {
	touched = map[string]bool{}
	for _, n := range rt.form.order {
		b := rt.bound[n.Key]
		if b == nil {
			continue
		}
		if b.table != nil {
			for _, row := range rt.acceptTable(n, b.table, values, seen, touched) {
				changes = append(changes, change{n, row})
			}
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
				changes = append(changes, change{n, -1})
				touched[n.Key] = true
			}
		case string:
			if b.text == nil || *b.text == val {
				continue
			}
			if n.Kind == "choice" && val != "" && !hasItem(rt.items(n), val) {
				continue
			}
			*b.text = val
			changes = append(changes, change{n, -1})
			touched[n.Key] = true
		}
	}
	return changes, touched
}

// acceptTable przyjmuje wskazany wiersz i wartości komórek; zwraca numery zmienionych wierszy.
func (rt *Runtime) acceptTable(n *Node, tb tableBinding, values map[string]any, seen *snapshot, touched map[string]bool) []int {
	rows := tb.rowsValue()
	if sel, ok := values[n.Key].(float64); ok && seen.clickable[n.Key] {
		if i := int(sel); i >= -1 && i < rows.Len() && i != *tb.selected() {
			*tb.selected() = i
			touched[n.Key] = true
		}
	}
	var changed []int
	for i := range rows.Len() {
		rowChanged := false
		for _, col := range n.Children {
			cell := col.Children[0]
			name := cell.attrs["name"].Raw
			raw, sent := values[fmt.Sprintf("%s.%d.%s", n.Key, i, name)]
			if !sent || !seen.editable[cell.Key] {
				continue
			}
			f := rows.Index(i).FieldByName(name)
			switch val := raw.(type) {
			case bool:
				if f.Kind() == reflect.Bool && f.Bool() != val {
					f.SetBool(val)
					rowChanged = true
				}
			case string:
				if f.Kind() != reflect.String || f.String() == val {
					continue
				}
				if cell.Kind == "choice" && val != "" && !hasItem(rt.items(cell), val) {
					continue
				}
				f.SetString(val)
				rowChanged = true
			}
		}
		if rowChanged {
			changed = append(changed, i)
			touched[n.Key] = true
		}
	}
	return changed
}

func hasItem(items []Item, value string) bool {
	for _, it := range items {
		if it.Value == value {
			return true
		}
	}
	return false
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
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", rt.servePage)
	mux.HandleFunc("GET /sform.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		fmt.Fprint(w, stylesheet)
	})
	mux.HandleFunc("GET /sform.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		fmt.Fprint(w, script)
	})
	mux.HandleFunc("POST /event", rt.serveEvent)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			http.Error(w, "this form is served to the local machine only", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func (rt *Runtime) servePage(w http.ResponseWriter, r *http.Request) {
	rt.mu.Lock()
	rt.show()
	rt.snap = rt.render()
	snap := rt.snap
	rt.mu.Unlock()

	texts, ok := pageTexts[rt.Lang]
	if !ok {
		texts = pageTexts["en"]
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	fmt.Fprintf(w, "<!DOCTYPE html>\n<html lang=\"%s\">\n<head>\n<meta charset=\"utf-8\">\n", html.EscapeString(rt.Lang))
	fmt.Fprint(w, "<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(w, "<title>%s</title>\n<link rel=\"stylesheet\" href=\"sform.css\">\n<script src=\"sform.js\" defer></script>\n</head>\n<body class=\"sf-page\">\n", html.EscapeString(snap.title))
	fmt.Fprintf(w, "<div class=\"sf-status\" role=\"status\" hidden data-busy=\"%s\" data-error=\"%s\"></div>\n",
		html.EscapeString(texts[0]), html.EscapeString(texts[1]))
	fmt.Fprint(w, snap.html)
	fmt.Fprint(w, "</body>\n</html>\n")
}

func (rt *Runtime) serveEvent(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Sform-Token")), []byte(rt.token)) != 1 {
		http.Error(w, "missing or wrong token", http.StatusForbidden)
		return
	}
	var req eventRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	resp := rt.event(&req)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
