package sform

import (
	_ "embed"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
)

//go:embed assets/sform.css
var stylesheet string

// Stylesheet returns the one stylesheet shared by every form rendered to HTML.
func Stylesheet() string { return stylesheet }

// Item is one position of a choice.
type Item struct {
	Value string
	Label string
}

// Values holds what the program supplies under the names a form uses in braces and as sources. A nil or
// empty Values renders a preview: everything visible and enabled, no data.
type Values struct {
	Bools   map[string]bool
	Texts   map[string]string // text, date (ISO) and number values
	Sources map[string][]Item
}

// state odpowiada rendererowi na pytanie o bieżący stan elementu. Są dwie odpowiedzi: statyczna (plik
// formularza i Values) oraz żywa (struktura programu, runtime.go).
type state interface {
	boolProp(n *Node, key string, def bool) bool
	textProp(n *Node, key string) (string, bool)
	items(n *Node) []Item
	noteText(n *Node) string
	errorText(n *Node) string

	// Tabela: wiersze i ich komórki.
	rows(table *Node) int
	selected(table *Node) int
	cellText(table *Node, row int, cell *Node) string
	cellBool(table *Node, row int, cell *Node) bool
	cellError(table *Node, row int, cell *Node) string
}

type staticState struct {
	vals *Values
	form *Form
}

func (s staticState) boolProp(n *Node, key string, def bool) bool {
	v, ok := n.attrs[key]
	if !ok {
		return def
	}
	if !v.Ref {
		return v.Raw == "true"
	}
	if b, ok := s.vals.Bools[v.Raw]; ok {
		return b
	}
	if target := s.form.byKey[v.Raw]; target != nil && target.Kind == "check" {
		return s.boolProp(target, "value", false)
	}
	return def // podgląd: nazwa bez wartości od programu
}

func (s staticState) textProp(n *Node, key string) (string, bool) {
	v, ok := n.attrs[key]
	if !ok {
		return "", false
	}
	if v.Ref {
		t, ok := s.vals.Texts[v.Raw]
		return t, ok
	}
	return v.Raw, true
}

func (s staticState) items(n *Node) []Item {
	if src, ok := n.attrs["source"]; ok {
		return s.vals.Sources[src.Raw]
	}
	return staticItems(n)
}

func (s staticState) noteText(n *Node) string  { return n.Text }
func (s staticState) errorText(n *Node) string { return "" }

// Podgląd bez programu nie ma wierszy: tabela pokazuje same nagłówki.
func (s staticState) rows(*Node) int                     { return 0 }
func (s staticState) selected(*Node) int                 { return -1 }
func (s staticState) cellText(*Node, int, *Node) string  { return "" }
func (s staticState) cellBool(*Node, int, *Node) bool    { return false }
func (s staticState) cellError(*Node, int, *Node) string { return "" }

func staticItems(n *Node) []Item {
	var items []Item
	for _, it := range n.Children {
		v := it.attrs["value"].Raw
		label := v
		if l, ok := it.attrs["label"]; ok {
			label = l.Raw
		}
		items = append(items, Item{v, label})
	}
	return items
}

// HTML writes the form as an HTML fragment.
func (f *Form) HTML(w io.Writer, v *Values) error {
	_, err := io.WriteString(w, f.static(v).html)
	return err
}

// Page writes a complete, self-contained HTML document with the form and the shared stylesheet. lang is
// the language of the form's texts, for example "pl".
func (f *Form) Page(w io.Writer, v *Values, lang string) error {
	snap := f.static(v)
	var b strings.Builder
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html lang=\"%s\">\n<head>\n<meta charset=\"utf-8\">\n", html.EscapeString(lang))
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<title>%s</title>\n<style>\n%s</style>\n</head>\n<body class=\"sf-page\">\n", html.EscapeString(snap.title), stylesheet)
	b.WriteString(snap.html)
	b.WriteString("</body>\n</html>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func (f *Form) static(v *Values) *snapshot {
	if v == nil {
		v = &Values{}
	}
	return f.render(staticState{v, f}, nil)
}

// live to dane strony połączonej z programem.
type live struct {
	token   string
	version int64
}

// snapshot to wynik jednego renderowania: cały HTML oraz to, co serwer zdarzeń porównuje i sprawdza.
type snapshot struct {
	html      string
	title     string
	leaf      map[string]string // HTML kontrolek, przycisków i notatek, według klucza
	hidden    map[string]bool   // ukrycie kontenerów, według klucza
	editable  map[string]bool   // kontrolki, których wartość użytkownik może teraz zmienić
	clickable map[string]bool   // przyciski, które użytkownik może teraz kliknąć
}

func (f *Form) render(st state, lv *live) *snapshot {
	r := &renderer{st: st, form: f.Contract.FormName, live: lv, snap: &snapshot{
		leaf: map[string]string{}, hidden: map[string]bool{}, editable: map[string]bool{}, clickable: map[string]bool{},
	}}
	r.formElement(f.Root)
	r.snap.html = r.b.String()
	return r.snap
}

type attr struct {
	key, val string
	flag     bool // atrybut bez wartości
	skip     bool
}

func a(key, val string) attr       { return attr{key: key, val: val} }
func opt(key, val string) attr     { return attr{key: key, val: val, skip: val == ""} }
func on(key string, set bool) attr { return attr{key: key, flag: true, skip: !set} }
func when(cond bool, at attr) attr { at.skip = at.skip || !cond; return at }

type renderer struct {
	b    strings.Builder
	st   state
	form string
	live *live
	snap *snapshot
}

// ctx mówi elementowi, gdzie stoi: od tego zależy, gdzie trafia etykieta i czy element w ogóle widać.
type ctx struct {
	fields   bool   // w siatce pól: etykieta w osobnej komórce
	row      bool   // w wierszu: kontrolki obok siebie
	fallback string // nazwa dla czytników ekranu, gdy kontrolka nie ma etykiety
	shown    bool   // wszystkie kontenery nadrzędne są widoczne
}

func (r *renderer) tag(name string, attrs ...attr) {
	r.b.WriteString("<" + name)
	for _, at := range attrs {
		if at.skip {
			continue
		}
		r.b.WriteString(" " + at.key)
		if !at.flag {
			r.b.WriteString(`="` + html.EscapeString(at.val) + `"`)
		}
	}
	r.b.WriteString(">")
}

func (r *renderer) end(name string) { r.b.WriteString("</" + name + ">\n") }

func (r *renderer) esc(s string) { r.b.WriteString(html.EscapeString(s)) }

func (r *renderer) id(n *Node) string { return "sf-" + r.form + "-" + n.Key }

func (r *renderer) lit(n *Node, key string) string { return n.attrs[key].Raw }

func (r *renderer) text(n *Node, key string) string {
	s, _ := r.st.textProp(n, key)
	return s
}

// container zwraca atrybuty kontenera sterujące widocznością i zapisuje jego stan.
func (r *renderer) container(n *Node) (attrs []attr, visible bool) {
	visible = r.st.boolProp(n, "visible", true)
	r.snap.hidden[n.Key] = !visible
	return []attr{a("data-sf-vis", n.Key), on("hidden", !visible)}, visible
}

// with dokleja atrybuty do kopii listy, żeby kolejne wywołania nie nadpisywały sobie wspólnej tablicy.
func with(base []attr, more ...attr) []attr {
	return append(append([]attr{}, base...), more...)
}

func (r *renderer) formElement(n *Node) {
	at := []attr{a("class", "sf-form"), a("data-sform", r.form), opt("data-update", r.lit(n, "update")), on("novalidate", true)}
	if r.live != nil {
		at = append(at, a("data-token", r.live.token), a("data-version", strconv.FormatInt(r.live.version, 10)))
	}
	r.tag("form", at...)
	r.b.WriteString("\n")
	r.snap.title = r.text(n, "caption")
	if r.snap.title != "" {
		r.tag("h1", a("class", "sf-title"))
		r.esc(r.snap.title)
		r.end("h1")
	}
	r.flow(n.Children, ctx{shown: true})
	r.end("form")
}

func (r *renderer) flow(children []*Node, c ctx) {
	for _, ch := range children {
		r.node(ch, c)
	}
}

func (r *renderer) node(n *Node, c ctx) {
	switch n.Kind {
	case "tabs":
		r.tabs(n, c)
	case "fields":
		class := "sf-fields"
		if cols := r.lit(n, "columns"); cols != "" && cols != "1" {
			class += " sf-cols-" + cols
		}
		at, visible := r.container(n)
		r.tag("div", with(at, a("class", class))...)
		r.b.WriteString("\n")
		r.flow(n.Children, ctx{fields: true, fallback: c.fallback, shown: c.shown && visible})
		r.end("div")
	case "group":
		caption := r.text(n, "caption")
		at, visible := r.container(n)
		r.tag("fieldset", with(at, a("class", "sf-group"))...)
		if caption != "" {
			r.tag("legend")
			r.esc(caption)
			r.end("legend")
		}
		r.flow(n.Children, ctx{fallback: caption, shown: c.shown && visible})
		r.end("fieldset")
	case "panels":
		// Grupy należące do siebie: obok siebie, gdy okno jest dość szerokie, inaczej jedna pod drugą.
		at, visible := r.container(n)
		r.tag("div", with(at, a("class", "sf-panels"))...)
		r.b.WriteString("\n")
		r.flow(n.Children, ctx{fallback: c.fallback, shown: c.shown && visible})
		r.end("div")
	case "row":
		r.row(n, c)
	case "buttons":
		at, visible := r.container(n)
		r.tag("div", with(at, a("class", "sf-buttons"))...)
		r.b.WriteString("\n")
		r.flow(n.Children, ctx{shown: c.shown && visible})
		r.end("div")
	default:
		// Liść: kontrolka, przycisk albo notatka. Jego HTML jest jednostką, którą serwer zdarzeń podmienia.
		start := r.b.Len()
		switch n.Kind {
		case "note":
			r.tag("p", a("class", "sf-note"), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)))
			r.esc(r.st.noteText(n))
			r.end("p")
		case "button":
			r.button(n, c)
		case "table":
			r.table(n, c)
		default:
			r.field(n, c)
		}
		r.snap.leaf[n.Key] = r.b.String()[start:]
	}
}

func (r *renderer) tabs(n *Node, c ctx) {
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", "sf-tabs"))...)
	r.b.WriteString("\n")
	chosen := false
	for i, tab := range n.Children {
		id := r.id(n) + "-" + strconv.Itoa(i)
		caption := r.text(tab, "caption")
		tabAt, tabVisible := r.container(tab)
		checked := tabVisible && !chosen
		chosen = chosen || checked
		// Zakładki bez skryptu: pole radiowe, jego etykieta i panel; resztę robi arkusz.
		r.tag("input", with(tabAt, a("type", "radio"), a("class", "sf-tab-radio"), a("name", r.id(n)), a("id", id), on("checked", checked))...)
		r.tag("label", with(tabAt, a("class", "sf-tab-label"), a("for", id))...)
		r.esc(caption)
		r.end("label")
		r.tag("div", with(tabAt, a("class", "sf-tab-panel"))...)
		r.b.WriteString("\n")
		r.flow(tab.Children, ctx{fallback: caption, shown: c.shown && visible && tabVisible})
		r.end("div")
	}
	r.end("div")
}

func (r *renderer) row(n *Node, c ctx) {
	label := r.text(n, "label")
	at, visible := r.container(n)
	inner := ctx{row: true, fallback: label, shown: c.shown && visible}
	if inner.fallback == "" {
		inner.fallback = c.fallback
	}
	if c.fields {
		r.tag("div", with(at, a("class", "sf-field"))...)
		r.tag("span", a("class", "sf-label"), a("id", r.id(n)+"-label"))
		r.esc(label)
		r.end("span")
		r.tag("div", a("class", "sf-row"), a("role", "group"), when(label != "", a("aria-labelledby", r.id(n)+"-label")))
		r.b.WriteString("\n")
		r.flow(n.Children, inner)
		r.end("div")
		r.end("div")
		return
	}
	r.tag("div", with(at, a("class", "sf-row"))...)
	r.b.WriteString("\n")
	r.flow(n.Children, inner)
	r.end("div")
}

// sizing zamienia wskazówki układu na klasy; liczb w pliku formularza nie ma.
func (r *renderer) sizing(n *Node) string {
	class := ""
	if w := r.lit(n, "width"); w != "" {
		class += " sf-w-" + w
	}
	if r.lit(n, "grow") == "true" {
		class += " sf-grow"
	}
	return class
}

// control opisuje bieżący stan kontrolki z wartością, zebrany raz przed jej narysowaniem.
type control struct {
	n        *Node
	id       string
	key      string // klucz wartości: nazwa kontrolki albo tabela.wiersz.pole
	value    string
	checked  bool
	aria     string // nazwa dla czytników ekranu, gdy brak etykiety
	named    bool
	enabled  bool
	readonly bool
	err      string
}

func (r *renderer) field(n *Node, c ctx) {
	label, hasLabel := r.st.textProp(n, "label")
	radio := n.Kind == "choice" && r.lit(n, "as") == "radio"
	_, named := n.attrs["name"]
	visible := r.st.boolProp(n, "visible", true)
	ct := control{
		n: n, id: r.id(n), key: n.Key, named: named,
		value: r.text(n, "value"), checked: r.st.boolProp(n, "value", false),
		enabled: r.st.boolProp(n, "enabled", true),
		// Kontrolka bez nazwy tylko pokazuje wartość podaną przez program; nie ma dokąd jej oddać.
		readonly: r.st.boolProp(n, "readonly", false) || !named,
		err:      r.st.errorText(n),
	}
	if !hasLabel {
		ct.aria = c.fallback
	}
	r.snap.editable[n.Key] = named && c.shown && visible && ct.enabled && !ct.readonly

	writeLabel := func(class string) {
		switch {
		case n.Kind == "check" || !hasLabel:
			// Pole wyboru niesie etykietę przy sobie; komórka etykiety zostaje pusta.
			if c.fields {
				r.tag("span", a("class", class))
				r.end("span")
			}
			return
		case radio:
			r.tag("span", a("class", class), a("id", ct.id+"-label"))
		default:
			r.tag("label", a("class", class), a("for", ct.id))
		}
		r.esc(label)
		if r.lit(n, "required") == "true" {
			r.b.WriteString(` <span class="sf-req" aria-hidden="true">*</span>`)
		}
		if radio {
			r.end("span")
		} else {
			r.end("label")
		}
	}
	writeError := func() {
		if ct.err != "" {
			r.tag("div", a("class", "sf-error"), a("id", ct.id+"-err"), a("role", "alert"))
			r.esc(ct.err)
			r.end("div")
		}
	}
	wrapper := []attr{a("data-sf-node", n.Key), on("hidden", !visible)}

	switch {
	case c.row:
		r.tag("div", with(wrapper, a("class", "sf-cell"+r.sizing(n)))...)
		writeLabel("sf-label")
		r.control(ct)
		writeError()
		r.end("div")
	case c.fields:
		labelClass := "sf-label"
		if lines := r.lit(n, "lines"); n.Kind == "edit" && lines != "" && lines != "1" {
			labelClass += " sf-label-top"
		}
		r.tag("div", with(wrapper, a("class", "sf-field"))...)
		writeLabel(labelClass)
		r.tag("div", a("class", "sf-control"+r.sizing(n)))
		r.control(ct)
		writeError()
		r.end("div")
		r.end("div")
	default:
		r.tag("div", with(wrapper, a("class", "sf-block"+r.sizing(n)))...)
		writeLabel("sf-label")
		r.control(ct)
		writeError()
		r.end("div")
	}
}

// common to atrybuty, które ma każdy element HTML niosący wartość kontrolki.
func (r *renderer) common(ct control) []attr {
	return []attr{
		a("id", ct.id), a("name", ct.key), when(ct.named, a("data-sf-value", ct.key)),
		opt("aria-label", ct.aria),
		on("required", r.lit(ct.n, "required") == "true"),
		on("disabled", !ct.enabled),
		opt("data-update", r.lit(ct.n, "update")),
		when(ct.err != "", a("aria-invalid", "true")), when(ct.err != "", a("aria-describedby", ct.id+"-err")),
	}
}

func (r *renderer) control(ct control) {
	n := ct.n
	value := ct.value
	switch n.Kind {
	case "edit":
		at := with(r.common(ct), on("readonly", ct.readonly),
			opt("maxlength", r.lit(n, "maxlength")), opt("data-format", r.lit(n, "format")),
			opt("data-mask", r.lit(n, "mask")), opt("placeholder", r.text(n, "placeholder")))
		if lines := r.lit(n, "lines"); lines != "" && lines != "1" {
			r.tag("textarea", with(at, a("class", "sf-input sf-text"), a("rows", lines))...)
			r.esc(value)
			r.end("textarea")
			return
		}
		typ, mode, pattern := "text", "", ""
		switch r.lit(n, "format") {
		case "email":
			typ = "email"
		case "nip":
			mode, pattern = "numeric", "[0-9]{10}"
		case "pesel":
			mode, pattern = "numeric", "[0-9]{11}"
		case "regon":
			mode, pattern = "numeric", "[0-9]{9}([0-9]{5})?"
		case "postal-code-pl":
			mode, pattern = "numeric", "[0-9]{2}-[0-9]{3}"
		}
		if r.lit(n, "secret") == "true" {
			typ = "password"
		}
		r.tag("input", with(at, a("type", typ), a("class", "sf-input"), opt("value", value),
			opt("inputmode", mode), opt("pattern", pattern))...)
		r.b.WriteString("\n")
	case "number":
		r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", "text"),
			a("inputmode", "decimal"), a("class", "sf-input sf-number"), opt("value", value),
			opt("data-min", r.text(n, "min")), opt("data-max", r.text(n, "max")), opt("data-decimals", r.lit(n, "decimals")))...)
		r.b.WriteString("\n")
	case "date":
		typ := "date"
		if r.lit(n, "precision") == "month" {
			typ = "month"
		}
		r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", typ),
			a("class", "sf-input sf-date"), opt("value", value), opt("min", r.text(n, "min")), opt("max", r.text(n, "max")))...)
		r.b.WriteString("\n")
	case "check":
		// Pole wyboru i lista nie znają „tylko do odczytu”, więc taki stan oddaje wyłączenie.
		r.tag("label", a("class", "sf-check"))
		r.tag("input", with(r.common(ct), a("type", "checkbox"), on("checked", ct.checked),
			on("disabled", ct.enabled && ct.readonly))...)
		r.b.WriteString(" ")
		r.esc(r.text(n, "label"))
		r.end("label")
	case "choice":
		r.choice(ct, value)
	}
}

func (r *renderer) choice(ct control, value string) {
	n := ct.n
	items := r.st.items(n)
	as := r.lit(n, "as")
	if as == "radio" {
		_, hasLabel := r.st.textProp(n, "label")
		r.tag("div", a("class", "sf-radios"), a("id", ct.id), a("role", "radiogroup"),
			when(hasLabel, a("aria-labelledby", ct.id+"-label")), opt("aria-label", ct.aria),
			when(ct.err != "", a("aria-describedby", ct.id+"-err")))
		r.b.WriteString("\n")
		for i, it := range items {
			r.tag("label", a("class", "sf-check"))
			r.tag("input", a("type", "radio"), a("id", ct.id+"-"+strconv.Itoa(i)), a("name", ct.key),
				when(ct.named, a("data-sf-value", ct.key)), a("value", it.Value),
				on("checked", it.Value == value), on("required", r.lit(n, "required") == "true"),
				on("disabled", ct.readonly || !ct.enabled), opt("data-update", r.lit(n, "update")))
			r.b.WriteString(" ")
			r.esc(it.Label)
			r.end("label")
		}
		r.end("div")
		return
	}
	at := with(r.common(ct), a("class", "sf-input sf-select"), on("disabled", ct.enabled && ct.readonly))
	if as == "list" {
		at = append(at, a("size", strconv.Itoa(min(max(len(items), 2), 6))))
	}
	r.tag("select", at...)
	r.b.WriteString("\n")
	if as != "list" && value == "" {
		// Bez wybranej wartości lista rozwijana zaczyna od pustej pozycji, a nie od pierwszej z listy.
		r.tag("option", a("value", ""))
		r.end("option")
	}
	for _, it := range items {
		r.tag("option", a("value", it.Value), on("selected", it.Value == value))
		r.esc(it.Label)
		r.end("option")
	}
	r.end("select")
}

func (r *renderer) button(n *Node, c ctx) {
	visible := r.st.boolProp(n, "visible", true)
	enabled := r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	class := "sf-button"
	if r.lit(n, "default") == "true" {
		class += " sf-primary"
	}
	r.tag("button", a("type", "button"), a("class", class), a("id", r.id(n)),
		a("data-sf-node", n.Key), a("data-sf-button", n.Key),
		on("data-default", r.lit(n, "default") == "true"), on("data-cancel", r.lit(n, "cancel") == "true"),
		on("disabled", !enabled), on("hidden", !visible))
	r.esc(r.text(n, "caption"))
	r.end("button")
}

// table rysuje tabelę jako jedną jednostkę: po zmianie w dowolnej komórce program odsyła ją całą, a strona
// przywraca fokus po identyfikatorze komórki. Kontrolka w kolumnie to zwykła kontrolka; jej wartość i błąd
// pochodzą z wiersza.
func (r *renderer) table(n *Node, c ctx) {
	visible := r.st.boolProp(n, "visible", true)
	enabled := r.st.boolProp(n, "enabled", true)
	readonly := r.st.boolProp(n, "readonly", false)
	reachable := c.shown && visible
	r.snap.clickable[n.Key] = reachable // wolno wskazać wiersz
	selected := r.st.selected(n)

	type column struct {
		cell     *Node
		name     string
		label    string
		class    string
		enabled  bool
		readonly bool
	}
	var cols []column
	for _, col := range n.Children {
		cell := col.Children[0]
		if !r.st.boolProp(col, "visible", true) || !r.st.boolProp(cell, "visible", true) {
			r.snap.editable[cell.Key] = false
			continue
		}
		co := column{
			cell: cell, name: cell.attrs["name"].Raw, label: r.text(col, "label"), class: strings.TrimSpace(r.sizing(col)),
			enabled:  enabled && r.st.boolProp(cell, "enabled", true),
			readonly: readonly || r.st.boolProp(cell, "readonly", false),
		}
		r.snap.editable[cell.Key] = reachable && co.enabled && !co.readonly
		cols = append(cols, co)
	}

	r.tag("div", a("class", "sf-table-wrap"), a("data-sf-node", n.Key), a("data-sf-table", n.Key),
		a("data-sf-selected", strconv.Itoa(selected)), on("hidden", !visible))
	r.tag("table", a("class", "sf-table"), a("id", r.id(n)))
	r.b.WriteString("\n")
	if caption := r.text(n, "caption"); caption != "" {
		r.tag("caption")
		r.esc(caption)
		r.end("caption")
	}
	r.b.WriteString("<thead><tr>")
	for _, co := range cols {
		r.tag("th", a("scope", "col"), opt("class", co.class))
		r.esc(co.label)
		if r.lit(co.cell, "required") == "true" {
			r.b.WriteString(` <span class="sf-req" aria-hidden="true">*</span>`)
		}
		r.b.WriteString("</th>")
	}
	r.b.WriteString("</tr></thead>\n<tbody>\n")
	for i := range r.st.rows(n) {
		r.tag("tr", a("data-sf-row", strconv.Itoa(i)), when(i == selected, a("class", "sf-selected")))
		r.b.WriteString("\n")
		for _, co := range cols {
			ct := control{
				n: co.cell, named: true, aria: co.label,
				id:      fmt.Sprintf("%s-%d-%s", r.id(n), i, co.name),
				key:     fmt.Sprintf("%s.%d.%s", n.Key, i, co.name),
				value:   r.st.cellText(n, i, co.cell),
				checked: r.st.cellBool(n, i, co.cell),
				enabled: co.enabled, readonly: co.readonly,
				err: r.st.cellError(n, i, co.cell),
			}
			r.tag("td")
			r.control(ct)
			if ct.err != "" {
				r.tag("div", a("class", "sf-error"), a("id", ct.id+"-err"), a("role", "alert"))
				r.esc(ct.err)
				r.end("div")
			}
			r.end("td")
		}
		r.end("tr")
	}
	r.b.WriteString("</tbody>\n")
	r.end("table")
	r.end("div")
}
