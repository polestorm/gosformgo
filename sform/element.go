package sform

import (
	"encoding/json"
	"encoding/xml"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// The registry of the format's elements. Each element (control or container) describes itself in its own file and
// enters itself here through register; the core (parser, HTML renderer, binding, skeleton) knows only this
// description and names no element apart from <form> (ADR 0004 point 19a). Eventually the vocabulary also has the
// form of an XSD schema (point 22).

type kind int

const (
	kindText   kind = iota // any text
	kindBool               // true | false
	kindInt                // non-negative integer
	kindNumber             // number
	kindDate               // ISO date: 2026-01-31
	kindEnum               // one of the named values
	kindName               // a name declared by the form (field)
	kindEvent              // name of an event procedure
	kindSource             // name of an item source
	kindList               // list of named values separated by spaces, each at most once; empty too
)

// refType is the type of the value that the program supplies under a name in braces.
func (k kind) refType() string {
	switch k {
	case kindBool:
		return "bool"
	case kindDate:
		return "date"
	case kindNumber, kindInt:
		return "number"
	}
	return "text"
}

type attrSpec struct {
	kind     kind
	enum     []string
	ref      bool // whether it allows {Name}
	required bool
	inherit  inheritMode // whether a container passes the attribute down (inherit.go)
	max      int         // the largest integer (kindInt); 0 means no upper limit
}

// labelMode says how a control with a value carries its label.
type labelMode int

const (
	labelFor   labelMode = iota // <label for="…"> at the control
	labelOwn                    // the control carries the label itself
	labelGroup                  // group of fields: the group name as text with an identifier
)

// element is everything the core knows about one element of the format. The function fields are optional: absence
// means "the shared behaviour". It is the equivalent of a base class with virtual methods, only the other way
// round: the core calls the element, and the element uses the core's helpers.
type element struct {
	// Format.
	attrs     map[string]attrSpec
	container bool     // passes inherited attributes down (inherit.go) and accepts them itself
	children  []string // element names; "@flow", "@control", "@top", "@bottom" and "@window" denote groups
	// root: the file starts with this element (the form).
	root bool
	// ownsState: the library itself changes the element's visibility (progress bar), so var does not guard it.
	ownsState bool
	// top: the element stands at the very top of the form, before the rest of the content, at most once (menu,
	// toolbar).
	top bool
	// masthead: the element stands above the form title, as the first on the page (app bar).
	masthead bool
	// bottom: the element stands at the very bottom of the form, after all the content, at most once (status bar).
	bottom bool
	text   bool // the element has text content
	flow   bool // may stand directly in a form, a tab and a group
	window bool // fills the window by itself: the only child of the form (wizard, ADR 0057)
	// domain: a domain control (e.g. "qms"), not a general one (ADR 0059). The core does not know it, and it uses only
	// the set of helpers that would be the API of a domain module (TestDomainBoundary); empty means the basic
	// vocabulary.
	domain string
	// category: the element's group in the editor palette (categories, ADR 0042 point 8); empty for parts of other
	// elements (column, item, wizard page) and for the form.
	category string
	control  bool // a control with a value
	rowScope bool // names inside belong to the row, and the procedure gets the row number
	// plainEvents: procedures of an element with rowScope that do not get the row number.
	plainEvents []string
	// dialogs registers the windows that the element opens itself (browsing a choice list) when the form goes to App.
	dialogs func(a *App, form *Form, n *Node, b *binding) error
	// innerNames: names inside belong neither to the form nor to a grid row (the columns of a record list).
	innerNames bool
	// rowFields: fields that the skeleton adds to the row struct besides the columns.
	rowFields string
	// record: the value of a row field is a record (a struct), not text, a number or a date.
	record bool
	check  func(p *parser, n *Node)
	// asserts: the element's rules in XPath 2.0 for the XSD 1.1 schema (assert.go); the same ones that check checks.
	// formAsserts: form rules (e.g. at most one <debug>), placed on the root element.
	asserts, formAsserts []AssertInfo
	// doc: the element's description for editors and the schema (in English, one or two sentences, without markup);
	// docs: descriptions of the element's own attributes and refinements of shared ones (key "attribute" or
	// "attribute=value"), more important than the shared description from attrDocs (docs.go).
	doc  string
	docs map[string]string
	// defaults: the value of an attribute from the list when the file does not give it (as="field"); only for the
	// description in the vocabulary, the behaviour is set by the element's code. An inherited attribute has it only
	// on the root element: lower down absence means "as the container".
	defaults map[string]string

	// The program side.
	goType    reflect.Type             // field type in the program's struct; nil when the element has no name
	boolValue bool                     // the value is true/false, in the other controls text
	cell      *cellCodec               // the value as a row field, when it is not text
	bind      func(field any) *binding // field is a pointer to a field of type goType
	bindField func(field reflect.Value, name string, c Contract) (*binding, string)
	fieldType func(c Contract, name string) string // field type in the skeleton, when it does not follow from goType
	init      func(b *binding, n *Node, s staticState)
	// An attribute whose copy init puts in a program field (the text of a status bar cell, the pressed state of a
	// toolbar button): setAttr carries a change from Control.Set there, and getAttr gives Control.Get what the field
	// holds now, because a Go program changes the field directly.
	setAttr func(b *binding, attr, raw string)
	getAttr func(b *binding, attr string) (string, bool)
	attach  func(rt *Runtime, n *Node, b *binding)        // after binding: the element gets access to the window
	valid   func(rt *Runtime, n *Node, value string) bool // whether the program accepts such a value from the page
	// Checking values: problem gets a non-empty written value, empty is about a value that is not text, and complete
	// about a compound element (grid) before the default button.
	problem  func(rt *Runtime, n *Node, value string) string
	empty    func(b *binding) bool
	need     string // message code for a missing value; empty: „Wypełnij to pole” ("Fill in this field")
	complete func(rt *Runtime, n *Node, b *binding) bool
	// Text in a cell: tidy turns the entry into what the program gets, pretty the other way round.
	tidy   func(n *Node, raw string) string
	pretty func(n *Node, value string) string
	// title gives the name under which the user knows the value (the item label); a cell shows it outside editing.
	title func(rt *Runtime, n *Node, value string) string
	// said gives the value for the snapshot (snapshot.go) when it is not plain text; false: it is not compared.
	said func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool)
	// refs are the names of controls and form parts the element refers to; they must be in it.
	refs   func(n *Node) []string
	refTo  []string // kinds of elements that may be pointed to; empty: any
	accept func(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change
	event  func(rt *Runtime, n *Node, b *binding, arg string) // the element's own event (kind "element")
	// User settings (ADR 0011 points 15–16): keep gives the layout and view state to remember, restore restores them
	// (without a layout: back to the file), settable says whether there is anything to set in this element.
	keep     func(rt *Runtime, n *Node, b *binding) (layout, view any)
	restore  func(rt *Runtime, n *Node, b *binding, layout, view json.RawMessage)
	settable func(n *Node) bool
	// An element that shows only part of its content (tabs, collapsible group): opens says whether such a state is
	// possible, and reveal gives the state in which a given child is visible.
	opens  func(n *Node, value string) bool
	reveal func(n, child *Node) string
	// Layout (ADR 0046): region stands in auto mode next to other such ones, compound is a field made of several
	// controls (it stands in the title column), and tabBody draws the element's content as a tab, without its own
	// frame and title.
	region      bool
	compound    bool
	tabBody     func(r *renderer, n *Node, c ctx)
	tabBodyText func(t *texter, n *Node, w int) block
	// attrsFor replaces attrs when the list of attributes depends on the value of another attribute (the editor kind
	// of a column); attrHint adds what is missing when an attribute is not allowed.
	attrsFor func(raw []xml.Attr) map[string]attrSpec
	attrHint func(key string) string
	// after runs after the change procedures and before a button click; false holds the click back.
	after     func(rt *Runtime, n *Node, b *binding, click bool) bool
	aside     bool // a named element in a grid that is not a row field
	clickable bool // a click calls onclick
	// ownEventsOnly: the element has only its own events, without the shared ones of ADR 0045 (menu, toolbar and status
	// bar, row action).
	ownEventsOnly bool
	// press runs after a click on an available element, before onclick (e.g. a toggle button changes its state).
	press  func(rt *Runtime, n *Node, b *binding)
	noCell bool // the control cannot stand in a grid column
	// upload accepts a file sent together with a change event; false means the file was rejected.
	upload func(b *binding, n *Node, name string, data []byte, loc locale) bool
	// download gives the element's i-th file when the user opens it.
	download func(b *binding, i int) (Attachment, bool)
	// getValue and setValue are the value for Window.Get and Window.Set (attribute "value") when it is neither the
	// Value nor the Text field (e.g. a file as Attachment); nil means no value.
	getValue func(b *binding) any
	setValue func(b *binding, n *Node, value any) error

	// preview returns a pointer to the field with sample data when the form runs without a program (Preview).
	preview func(p *previewer, n *Node) any

	// The HTML renderer.
	leaf   bool // the element's HTML is a unit that the event server replaces
	render func(r *renderer, n *Node, c ctx)
	input  func(r *renderer, ct control) // the element with a value only; the core adds the label and the error
	label  func(r *renderer, n *Node) (mode labelMode, top bool)
	css    string
	js     string // a fragment of the page script; it uses window.sform

	// The text renderer (text.go, ADR 0035): drawText draws the whole element in width w, drawTextInput only the field
	// of a control with a value (the core adds the label, the hint and the error).
	drawText      func(t *texter, n *Node, w int, c textCtx) block
	drawTextInput func(t *texter, ct control, w int, c textCtx) block
}

var vocabulary = map[string]*element{}

func register(name string, e *element) {
	if _, dup := vocabulary[name]; dup {
		panic("sform: element registered twice: " + name)
	}
	addSharedEvents(e)
	vocabulary[name] = e
}

// allows says whether the element may contain the element child.
func (e *element) allows(child string) bool {
	ch := vocabulary[child]
	for _, c := range e.children {
		if c == child || (c == "@flow" && ch.flow) || (c == "@control" && ch.control) || (c == "@top" && ch.top) || (c == "@bottom" && ch.bottom) || (c == "@window" && ch.window) {
			return true
		}
	}
	return false
}

// fragments assembles the style sheet or script fragments of the elements in a fixed order.
func fragments(pick func(*element) string) string {
	var names []string
	for name, e := range vocabulary {
		if pick(e) != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	out := ""
	for _, name := range names {
		out += "\n" + pick(vocabulary[name])
	}
	return out
}

func elementCSS() string { return fragments(func(e *element) string { return e.css }) }
func elementJS() string  { return fragments(func(e *element) string { return e.js }) }

var (
	textLit = attrSpec{kind: kindText}
	textRef = attrSpec{kind: kindText, ref: true}
	boolLit = attrSpec{kind: kindBool}
	boolRef = attrSpec{kind: kindBool, ref: true}
	intLit  = attrSpec{kind: kindInt}
	name    = attrSpec{kind: kindName}
	event   = attrSpec{kind: kindEvent}
)

// intUpTo is an integer with an upper limit: an attribute whose value the drawing repeats (lines, decimal places)
// must not make the server work without end.
func intUpTo(max int) attrSpec { return attrSpec{kind: kindInt, max: max} }

func enum(values ...string) attrSpec { return attrSpec{kind: kindEnum, enum: values} }

// names is an attribute with a list of values from values, e.g. tools="copy clear".
func names(values ...string) attrSpec { return attrSpec{kind: kindList, enum: values} }

// badNames checks the list of values of a names attribute; an empty result means the list is good.
func badNames(as attrSpec, raw string) string {
	seen := map[string]bool{}
	for _, w := range strings.Fields(raw) {
		if !slices.Contains(as.enum, w) || seen[w] {
			return "values from: " + strings.Join(as.enum, ", ") + ", separated by spaces, each at most once"
		}
		seen[w] = true
	}
	return ""
}

func required(a attrSpec) attrSpec { a.required = true; return a }

func attrs(groups ...map[string]attrSpec) map[string]attrSpec {
	out := map[string]attrSpec{}
	for _, g := range groups {
		for k, v := range g {
			out[k] = v
		}
	}
	return out
}

// The state shared by every control and container.
var stateAttrs = map[string]attrSpec{"name": name, "visible": boolRef}

// Layout hints: opt-in, named values only (agreed decisions, point 4).
var hints = map[string]attrSpec{"width": enum("narrow", "wide", "fill")}

// Attributes shared by controls with a value.
var valueControl = attrs(stateAttrs, hints, map[string]attrSpec{
	"caption":  textRef,
	"hint":     textRef,
	"enabled":  lock(boolRef),
	"readonly": lock(boolRef),
	"required": boolLit,
	"update":   down(enum("commit", "typing")),
	"onchange": event,
	"captions": captionsAttr,
})

// The type shared by named containers on the program side.
var panelType = reflect.TypeFor[Panel]()

func bindPanel(field any) *binding { return &binding{ctl: &field.(*Panel).Control} }

func init() {
	register("form", &element{
		defaults: map[string]string{"update": "commit", "layout": "auto"},
		doc:      "The root of a form file: one window of the program with its controls.",
		docs: map[string]string{
			"caption":        "The title of the window.",
			"oncreate":       "The procedure called once, after the form is loaded, to fill it.",
			"onshow":         "The procedure called every time the window is shown.",
			"startover":      "Whether the form is made anew every time it opens, forgetting what the user typed, instead of keeping its state after closing.",
			"pin":            "Whether the window has the pin that keeps the user's column layout and similar settings; set false to leave it out.",
			"focus":          "The name of the control that has the cursor when the window opens.",
			"width":          "How wide the form is.",
			"width=wide":     "Room for a wide table.",
			"width=full":     "The whole width of the window; the fields keep their own widths.",
			"events":         "How the form finds the procedures of elements that do not name them.",
			"events=by-name": "An element without onclick calls the procedure named after it, such as SaveClick; the program decides which ones it has.",
			"spellingswitch": "Whether the user gets a switch in the window header that turns spell checking on and off.",
			"copyable":       "Whether the user can copy the whole form as text, with an icon in its header.",
		},
		attrs: map[string]attrSpec{
			"name": required(name), "caption": textRef, "oncreate": event, "onshow": event, "update": down(enum("commit", "typing")),
			"startover": boolLit, "pin": boolLit, "focus": textLit, "spelling": boolLit, "spellingswitch": boolLit,
			"width":    enum("wide", "full"), // wide: room for a wide grid; full: the whole width of the window (fields keep theirs)
			"copyable": boolLit,
			"events":   enum("by-name"), // no onclick means {Name}Click (opt-in)
			"layout":   enum(layouts...), "fixed": fixedAttr, "captions": captionsAttr,
		},
		children: []string{"@top", "@flow", "@bottom", "@window"}, container: true, root: true,
		check: func(p *parser, n *Node) {
			for _, ch := range n.Children {
				if vocabulary[ch.Kind].window && len(n.Children) > 1 {
					p.fail(n.Line, CodeConflict, "<%s> fills its window: it must be the only element of the form", ch.Kind)
				}
			}
		},
	})
}

// splitMasthead separates the elements above the title from the other children of the form; the rest is a shallow
// copy of the node.
func splitMasthead(n *Node) (head []*Node, rest *Node) {
	cp := *n
	cp.Children = nil
	for _, ch := range n.Children {
		if vocabulary[ch.Kind].masthead {
			head = append(head, ch)
		} else {
			cp.Children = append(cp.Children, ch)
		}
	}
	return head, &cp
}
