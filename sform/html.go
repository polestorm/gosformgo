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

// Stylesheet returns the one stylesheet shared by every form rendered to HTML: the common part followed by
// the fragments of the elements.
func Stylesheet() string { return stylesheet + themesCSS + elementCSS() }

// Item is one position of a choice.
type Item struct {
	Value   string
	Caption string
	// Disabled shows the item but does not let the user choose it; Hint says why, or adds a word of
	// explanation to any item.
	Disabled bool
	Hint     string
}

// Values holds what the program supplies under the names a form uses in braces and as sources. A nil or
// empty Values renders a preview: everything visible and enabled, no data.
type Values struct {
	Bools   map[string]bool
	Texts   map[string]string // text, date (ISO) and number values
	Sources map[string][]Item
}

// state answers the renderer's question about the current state of an element. There are two answers: static (the
// form file and Values) and live (the program's struct, runtime.go).
type state interface {
	boolProp(n *Node, key string, def bool) bool
	textProp(n *Node, key string) (string, bool)
	items(n *Node) []Item
	content(n *Node) string // the content of an element that has text
	errorText(n *Node) string
	opened(n *Node) string              // what the user opened in the element; empty: nothing yet
	spelling(key string) (on, set bool) // the user's choice: spell checking (spelling.go)
	loc() locale                        // the window's language
}

type staticState struct {
	vals *Values
	form *Form
}

func (s staticState) boolProp(n *Node, key string, def bool) bool {
	return lockedBy(s.form, n, key, s.ownBool(n, key, def), def, s.ownBool)
}

func (s staticState) ownBool(n *Node, key string, def bool) bool {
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
	if target := s.form.byKey[v.Raw]; target != nil && vocabulary[target.Kind].boolValue {
		return s.ownBool(target, "value", false)
	}
	return def // preview: the name without a value from the program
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

func (s staticState) content(n *Node) string   { return n.Text }
func (s staticState) errorText(n *Node) string { return "" }
func (s staticState) loc() locale              { return locale{lang: "en"} }

func staticItems(n *Node) []Item {
	var items []Item
	for _, it := range n.Children {
		v := it.attrs["value"].Raw
		label := v
		if l, ok := it.attrs["caption"]; ok {
			label = l.Raw
		}
		items = append(items, Item{Value: v, Caption: label, Disabled: it.attrs["enabled"].Raw == "false", Hint: it.attrs["hint"].Raw})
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
	fmt.Fprintf(&b, "<title>%s</title>\n<style>\n%s</style>\n</head>\n<body class=\"sf-page\">\n", html.EscapeString(snap.title), Stylesheet())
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

// live is the data of a page connected to the program.
type live struct {
	token   string
	version int64
	listen  string // common events the program listens to (events.go), as JSON
}

// snapshot is the result of one rendering: the whole HTML and what the event server compares and checks.
type snapshot struct {
	html      string
	title     string
	leaf      map[string]string // HTML of controls, buttons and notes, by key
	hidden    map[string]bool   // hiding of containers, by key
	off       map[string]bool   // disabled containers (by their own enabled or through a container higher up)
	editable  map[string]bool   // controls whose value the user can change now
	clickable map[string]bool   // buttons the user can click now
	shown     map[string]bool   // visible controls, together with the groups they stand in
	parts     []string          // keys of element parts (part), replaced like leaves, in page order
}

func (f *Form) render(st state, lv *live) *snapshot {
	r := &renderer{st: st, form: f.Contract.FormName, root: f.Root, tree: f, live: lv, snap: &snapshot{
		leaf: map[string]string{}, hidden: map[string]bool{}, off: map[string]bool{}, editable: map[string]bool{}, clickable: map[string]bool{}, shown: map[string]bool{},
	}}
	r.formElement(f.Root)
	r.snap.html = r.b.String()
	return r.snap
}

type attr struct {
	key, val string
	flag     bool // attribute without a value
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
	root *Node // the <form> element: options of the whole form
	tree *Form // the form: which attributes are variable (var, braces)
	live *live
	snap *snapshot
}

// ctx tells an element where it stands: this decides where the label goes and whether the element is visible at all.
type ctx struct {
	fields   bool   // in a field grid: the label in a separate cell
	untitled bool   // a field grid without a title column: no field of the section has a title next to it (ADR 0046 point 12)
	row      bool   // in a row: controls next to each other
	fallback string // name for screen readers, when the control has no label
	shown    bool   // all parent containers are visible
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

// message returns the library text in the window's language.
func (r *renderer) message(code string) string { return r.st.loc().msg(code) }

func (r *renderer) esc(s string) { r.b.WriteString(html.EscapeString(s)) }

func (r *renderer) id(n *Node) string { return "sf-" + r.form + "-" + n.Key }

func (r *renderer) lit(n *Node, key string) string { return n.attrs[key].Raw }

func (r *renderer) text(n *Node, key string) string {
	s, _ := r.st.textProp(n, key)
	return s
}

// container returns the container attributes that control visibility and records its state.
func (r *renderer) container(n *Node) (attrs []attr, visible bool) {
	visible = r.st.boolProp(n, "visible", true)
	r.snap.hidden[n.Key] = !visible
	// A disabled container: the stylesheet dims its caption (the group caption, the tab name), as in Delphi.
	off := !r.st.boolProp(n, "enabled", true)
	r.snap.off[n.Key] = off
	return []attr{a("data-sf-vis", n.Key), on("hidden", !visible), on("data-sf-off", off)}, visible
}

// with appends attributes to a copy of the list, so that successive calls do not overwrite a shared array.
func with(base []attr, more ...attr) []attr {
	return append(append([]attr{}, base...), more...)
}

func (r *renderer) formElement(n *Node) {
	class := "sf-form"
	switch r.lit(n, "width") {
	case "wide":
		class += " sf-wide"
	case "full":
		class += " sf-full"
	}
	at := []attr{a("class", class), a("data-sform", r.form), opt("data-update", r.lit(n, "update")), on("novalidate", true),
		a("spellcheck", strconv.FormatBool(formSpelling(r.st, n)))}
	if r.live != nil {
		at = append(at, a("data-token", r.live.token), a("data-version", strconv.FormatInt(r.live.version, 10)), opt("data-sf-on", r.live.listen))
	}
	r.tag("form", at...)
	r.b.WriteString("\n")
	head, body := splitMasthead(n)
	for _, ch := range head {
		r.node(ch, ctx{shown: true})
	}
	r.snap.title = r.text(n, "caption")
	r.copyButton(n, r.snap.title)
	if r.snap.title != "" {
		r.tag("h1", a("class", "sf-title"))
		r.esc(r.snap.title)
		r.end("h1")
	}
	r.arrange(body, ctx{shown: true})
	r.end("form")
}

func (r *renderer) flow(children []*Node, c ctx) {
	for _, ch := range children {
		r.node(ch, c)
	}
}

// node draws an element the way the element itself described it; a control with a value is wrapped by the common field.
func (r *renderer) node(n *Node, c ctx) {
	spec := vocabulary[n.Kind]
	start := r.b.Len()
	if spec.render != nil {
		spec.render(r, n, c)
	} else {
		r.field(n, c)
	}
	if spec.leaf {
		// The HTML of a leaf is the unit the event server replaces.
		r.snap.leaf[n.Key] = r.b.String()[start:]
	}
}

// part draws a part of an element that the event server replaces like a leaf, although the element is not one (e.g.
// the header and footer of a wizard step, which depend on which steps the program shows). No fields stand in a part,
// so the replacement takes no typed text from anyone. The key is the element key with a suffix after '#', which does
// not occur in names.
func (r *renderer) part(n *Node, name, tag, class string, draw func()) {
	key := n.Key + "#" + name
	start := r.b.Len()
	r.tag(tag, a("class", class), a("data-sf-node", key))
	draw()
	r.end(tag)
	r.snap.leaf[key] = r.b.String()[start:]
	r.snap.parts = append(r.snap.parts, key)
}

// sizing turns layout hints into classes; there are no numbers in the form file.
func (r *renderer) sizing(n *Node) string { return widthClass(r.lit(n, "width")) }

// widthClass is the class of a width word, with a space before it; "" for none.
func widthClass(w string) string {
	switch w {
	case "":
		return ""
	case "fill":
		return " sf-fill" // takes the space left over by the others
	}
	return " sf-w-" + w
}

// control describes the current state of a control with a value, gathered once before it is drawn.
type control struct {
	grid     *Node // grid, when the control is the editor of a cell in row row
	row      int
	hint     bool // the control has a hint under the field
	unit     bool // a unit stands after the field
	n        *Node
	id       string
	key      string // value key: the control name or grid.row.field
	value    string
	checked  bool
	aria     string // name for screen readers, when there is no label
	named    bool
	enabled  bool
	readonly bool
	err      string
}

func (r *renderer) field(n *Node, c ctx) {
	spec := vocabulary[n.Kind]
	label, hasLabel := r.st.textProp(n, "caption")
	mode, top := labelFor, false
	if spec.label != nil {
		mode, top = spec.label(r, n)
	}
	visible := r.st.boolProp(n, "visible", true)
	ct := readControl(r.st, n)
	ct.id = r.id(n)
	named := ct.named
	if !hasLabel {
		ct.aria = c.fallback
	}
	r.snap.shown[n.Key] = c.shown && visible
	r.snap.editable[n.Key] = named && c.shown && visible && ct.enabled && !ct.readonly

	writeLabel := func(class string) {
		switch {
		case mode == labelOwn || !hasLabel:
			// Without a separate label the label cell stays empty.
			if c.fields && !c.untitled {
				r.tag("span", a("class", class))
				r.end("span")
			}
			return
		case mode == labelGroup:
			r.tag("span", a("class", class), a("id", ct.id+"-label"))
		default:
			r.tag("label", a("class", class), a("for", ct.id))
		}
		r.esc(label)
		if r.lit(n, "required") == "true" {
			r.b.WriteString(` <span class="sf-req" aria-hidden="true">*</span>`)
		}
		if mode == labelGroup {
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
	hint := r.text(n, "hint")
	ct.hint = hint != ""
	writeHint := func() {
		if hint != "" {
			r.tag("div", a("class", "sf-hint"), a("id", ct.id+"-hint"))
			r.esc(hint)
			r.end("div")
		}
	}
	wrapper := []attr{a("data-sf-node", n.Key), on("hidden", !visible)}
	// State of the whole field: the label fades together with the control, and "read-only" stays readable also where
	// the browser knows only disabling.
	state := ""
	switch {
	case !ct.enabled:
		state = " sf-disabled"
	case ct.readonly:
		state = " sf-readonly"
	}

	aboveClass := ""
	if r.above(n) {
		aboveClass = " sf-above"
	}
	switch {
	case c.row:
		r.tag("div", with(wrapper, a("class", "sf-cell"+r.sizing(n)+state+aboveClass))...)
		writeLabel("sf-label")
		spec.input(r, ct)
		writeHint()
		writeError()
		r.end("div")
	case c.fields:
		labelClass := "sf-label"
		if top && aboveClass == "" {
			labelClass += " sf-label-top"
		}
		r.tag("div", with(wrapper, a("class", "sf-field"+state+aboveClass))...)
		writeLabel(labelClass)
		r.tag("div", a("class", "sf-control"+r.sizing(n)))
		spec.input(r, ct)
		writeHint()
		writeError()
		r.end("div")
		r.end("div")
	default:
		r.tag("div", with(wrapper, a("class", "sf-block"+r.sizing(n)+state))...)
		writeLabel("sf-label")
		spec.input(r, ct)
		writeHint()
		writeError()
		r.end("div")
	}
}

// readControl gathers the state of a control with a value; the same for the HTML and the text renderer (ADR 0035 point 1).
func readControl(st state, n *Node) control {
	_, named := n.attrs["name"]
	value, _ := st.textProp(n, "value")
	return control{
		n: n, key: n.Key, named: named,
		value: value, checked: vocabulary[n.Kind].boolValue && st.boolProp(n, "value", false),
		enabled: st.boolProp(n, "enabled", true),
		// A control without a name only shows the value given by the program; there is nowhere to hand it back.
		readonly: st.boolProp(n, "readonly", false) || !named,
		err:      st.errorText(n),
	}
}

// describedBy are the identifiers of the control's hint and error, for the screen reader.
func (ct control) describedBy() string {
	var ids []string
	if ct.unit {
		ids = append(ids, ct.id+"-unit")
	}
	if ct.hint {
		ids = append(ids, ct.id+"-hint")
	}
	if ct.err != "" {
		ids = append(ids, ct.id+"-err")
	}
	return strings.Join(ids, " ")
}

// common are the attributes every HTML element carrying a control's value has.
func (r *renderer) common(ct control) []attr {
	return []attr{
		a("id", ct.id), a("name", ct.key), when(ct.named, a("data-sf-value", ct.key)),
		opt("aria-label", ct.aria),
		on("required", r.lit(ct.n, "required") == "true"),
		on("disabled", !ct.enabled),
		opt("data-update", r.lit(ct.n, "update")),
		when(ct.err != "", a("aria-invalid", "true")), opt("aria-describedby", ct.describedBy()),
	}
}
