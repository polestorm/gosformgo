// Package sform reads StormForm (*.sform.xml) form descriptions and renders them to HTML.
//
// A form file declares controls, their order and nesting, and the names the program has to provide. It holds
// no appearance and no expressions. This package is a prototype: the vocabulary covers simple data forms only.
package sform

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Value is an attribute value: a literal, or a name whose value the program supplies (written {Name}).
type Value struct {
	Raw string // the literal text, or the name without braces when Ref is set
	Ref bool
}

// Node is one element of a form: a control or a container.
type Node struct {
	Kind     string
	Key      string // the declared name, or a generated key for an unnamed element
	Line     int
	Children []*Node
	Text     string

	attrs  map[string]Value
	raw    []xml.Attr
	vars   []string // var: attributes the program may change (ADR 0043)
	text   position // position of the first non-white character of the content; zero when the content is empty
	finder string   // procedure that searches for a record choice: source, or the column key without it (finderKey)
}

// Attr returns the attribute value and whether the attribute is present.
func (n *Node) Attr(name string) (Value, bool) {
	v, ok := n.attrs[name]
	return v, ok
}

// Field is a name declared by a control or container; it becomes a field of the form on the program side.
type Field struct {
	Name    string
	Element string
	Columns []Field // fields of the record, when the field of a grid row is itself a record
	// Number is set for a column without type that says how to show a number (format or decimals): the field
	// of the row has to be a number.
	Number bool
	// Parent is the nearest named element the control stands in (a group, a tab, a row of fields); empty when
	// only the form holds it.
	Parent string
}

// Finder is a procedure that finds the records matching a text. Its records are the ones the named control,
// or the named field of a grid's row, holds.
type Finder struct {
	// Name is empty for a column of a grid with type="lookup" and no source: a program outside Go supplies that
	// finder for the grid and field; a Go program gets an error when it starts (ADR 0013).
	Name    string
	Grid    string // empty for a control of the form
	Field   string
	Columns []string // fields every record has to have
}

// Handler is an event procedure the program has to provide. A grid's procedure receives the row index.
type Handler struct {
	Name  string
	Event string
	Row   bool
	// Optional is set for a procedure the form names by convention, not in an attribute (events="by-name"):
	// the program may leave it out, the click then does nothing and Runtime.Warnings lists it.
	Optional bool
	// Action is set for the method that runs the standard actions (type="…"): Action(a sform.Action).
	Action bool
}

// Variable lists the attributes of one named control that the program may change while the form is open:
// named in var on the control or on a container above it, or given in braces (ADR 0043).
type Variable struct {
	Name, Element string
	Attributes    []string
}

// GridContract lists the fields of one row of a grid.
type GridContract struct {
	Name    string
	Columns []Field
	// Program: the program gives the columns while the window is open (columns="program", ADR 0068);
	// Columns is then empty.
	Program bool
}

// Supplied is a value the program has to provide under a name used in braces.
type Supplied struct {
	Name string
	Type string // bool, text, date or number
}

// Contract lists everything a form requires from the program. It is derived from the form file alone.
type Contract struct {
	FormName string
	Fields   []Field
	Handlers []Handler
	Values   []Supplied
	Sources  []string
	Finders  []Finder
	Grids    []GridContract
	// Variables lists, for each named control, the attributes the program may change (ADR 0043).
	Variables []Variable
}

// Form is a parsed and validated form file.
type Form struct {
	Root     *Node
	Contract Contract

	byKey  map[string]*Node
	order  []*Node         // all elements in document order
	parent map[*Node]*Node // parent element; the root has none
}

// index gives the elements keys and builds the indexes. The key is the declared name or a number in document
// order; it serves to point at an element between the program and the renderer.
func (f *Form) index() {
	f.byKey, f.parent = map[string]*Node{}, map[*Node]*Node{}
	seq := 0
	var walk func(n *Node, prefix string)
	walk = func(n *Node, prefix string) {
		if v, ok := n.attrs["name"]; ok && n.Kind != "form" {
			n.Key = prefix + v.Raw
		} else {
			seq++
			n.Key = "_" + strconv.Itoa(seq)
		}
		f.byKey[n.Key] = n
		f.order = append(f.order, n)
		if vocabulary[n.Kind].rowScope {
			prefix = n.Key + "." // the names in the columns belong to the row of this grid
		}
		for _, ch := range n.Children {
			f.parent[ch] = n
			walk(ch, prefix)
		}
	}
	walk(f.Root, "")
}

var (
	nameRe = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	refRe  = regexp.MustCompile(`^\{([A-Z][A-Za-z0-9]*(?:\.[A-Z][A-Za-z0-9]*)*)\}$`)
)

// Limits of a form file: many times more than the largest real form has, and small enough that a hostile file
// does not occupy the program for long.
const (
	maxFormBytes    = 1 << 20
	maxFormElements = 10000
	maxFormDepth    = 50
)

// Parse reads a form file. On failure the error is an Errors value listing every problem found. A file larger than
// 1 MiB, with more than 10,000 elements or nested deeper than 50 levels is refused (CodeTooLarge).
func Parse(r io.Reader) (*Form, error) {
	p := &parser{}
	root := p.read(r)
	if root != nil && len(p.errs) == 0 {
		if root.Kind != "form" {
			p.fail(root.Line, CodeMisplacedElement, "root element must be <form>, found <%s>", root.Kind)
		} else {
			p.element(root)
			p.finish(root)
			p.checkVars(root)
		}
		p.checkBySchema(p.src)
	}
	if len(p.errs) > 0 {
		sort.SliceStable(p.errs, func(i, j int) bool {
			if p.errs[i].Line != p.errs[j].Line {
				return p.errs[i].Line < p.errs[j].Line
			}
			if p.errs[i].Column != p.errs[j].Column {
				return p.errs[i].Column < p.errs[j].Column
			}
			return p.errs[i].Message < p.errs[j].Message
		})
		return nil, p.errs
	}
	cascade(root, nil)
	f := &Form{Root: root, Contract: p.contract}
	f.index()
	for _, n := range f.order {
		if name, ok := n.attrs["name"]; ok && n.Kind != "form" {
			if attrs := f.variableAttrs(n); len(attrs) > 0 {
				f.Contract.Variables = append(f.Contract.Variables, Variable{Name: name.Raw, Element: n.Kind, Attributes: attrs})
			}
		}
	}
	// The container of every named control: the nearest named element above it (ADR 0045, for the notation
	// [Kontener].*).
	for i, fd := range f.Contract.Fields {
		for m := f.parent[f.byKey[fd.Name]]; m != nil && m != root; m = f.parent[m] {
			if name, ok := m.attrs["name"]; ok {
				f.Contract.Fields[i].Parent = name.Raw
				break
			}
		}
	}
	return f, nil
}

type declared struct {
	name, detail string // detail: element, event or type
	line         int
	row          bool // grid procedure: receives the row number
	optional     bool // from events="by-name": the program may not have it
	action       bool // method of the standard actions: Action(a sform.Action)
}

// gridScope collects the names of the row's fields while one grid is read.
type gridScope struct {
	grid    string // name of the grid; empty when the names belong to the record in a column
	columns []Field
	seen    map[string]bool
}

// finder is a search procedure together with the line of the file in which it was named.
type finder struct {
	Finder
	line int
}

type parser struct {
	errs     Errors
	contract Contract
	src      []byte // text of the file, for an external check by the schema (UseSchemaChecker)

	fields, handlers, refs, sources []declared
	finders                         []finder
	singles                         map[string]bool // rules „najwyżej jeden w formularzu” ("at most one in the form") already taken
	scope                           *gridScope      // non-empty inside an element with its own rows
}

func (p *parser) fail(line int, code, format string, args ...any) {
	p.errs = append(p.errs, &Error{Code: code, Line: line, Message: fmt.Sprintf(format, args...)})
}

func (p *parser) failAt(at position, code, format string, args ...any) {
	p.errs = append(p.errs, &Error{Code: code, Line: at.line, Column: at.column, Message: fmt.Sprintf(format, args...)})
}

// position is the line and column in the file, counted from 1; the column in characters.
type position struct{ line, column int }

// lineCounter converts a byte offset to a line and column. Offsets grow, so it counts incrementally.
type lineCounter struct {
	data            []byte
	off, line, from int // from: start of the current line
}

func (c *lineCounter) at(off int) position {
	if c.line == 0 {
		c.line = 1
	}
	for ; c.off < off; c.off++ {
		if c.data[c.off] == '\n' {
			c.line, c.from = c.line+1, c.off+1
		}
	}
	return position{c.line, utf8.RuneCount(c.data[c.from:off]) + 1}
}

// firstText looks for the first non-white character from off (element content in the raw file); -1 when there is
// none.
func firstText(data []byte, off int) int {
	for i := off; i < len(data) && data[i] != '<'; i++ {
		switch data[i] {
		case ' ', '\t', '\r', '\n':
		default:
			return i
		}
	}
	if bytes.HasPrefix(data[off:], []byte("<![CDATA[")) {
		return off
	}
	return -1
}

// read builds the raw tree of elements; only element checks the meaning.
func (p *parser) read(r io.Reader) *Node {
	data, err := io.ReadAll(io.LimitReader(r, maxFormBytes+1))
	if err != nil {
		p.fail(1, CodeXML, "%v", err)
		return nil
	}
	if len(data) > maxFormBytes {
		p.fail(1, CodeTooLarge, "the file is larger than %d bytes", maxFormBytes)
		return nil
	}
	p.src = data
	d := xml.NewDecoder(bytes.NewReader(data))
	var root *Node
	var stack []*Node
	var texts [][]byte // content of the open elements; assembled at the end, because it may come in many pieces
	count := 0
	lines := lineCounter{data: data}
	for {
		off := int(d.InputOffset())
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			p.failAt(lines.at(int(d.InputOffset())), CodeXML, "%v", err)
			return nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			line, _ := d.InputPos()
			if count++; count > maxFormElements || len(stack) == maxFormDepth {
				p.fail(line, CodeTooLarge, "a form holds at most %d elements, nested at most %d levels deep", maxFormElements, maxFormDepth)
				return nil
			}
			n := &Node{Kind: t.Name.Local, Line: line, raw: t.Attr}
			if t.Name.Space != "" {
				n.Kind = t.Name.Space + ":" + t.Name.Local
			}
			if len(stack) == 0 {
				root = n
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, n)
			}
			stack, texts = append(stack, n), append(texts, nil)
		case xml.EndElement:
			k := len(stack) - 1
			stack[k].Text = string(texts[k])
			stack, texts = stack[:k], texts[:k]
		case xml.CharData:
			if len(stack) > 0 {
				k := len(stack) - 1
				texts[k] = append(texts[k], t...)
				if stack[k].text.line == 0 && len(bytes.TrimSpace(t)) > 0 {
					if i := firstText(data, off); i >= 0 {
						stack[k].text = lines.at(i)
					}
				}
			}
		}
	}
	if root == nil {
		p.fail(1, CodeXML, "the file has no root element")
	}
	return root
}

// element checks an element known from the vocabulary: attributes, content and child elements.
func (p *parser) element(n *Node) {
	spec := vocabulary[n.Kind]
	specAttrs := kindSpecs(spec, n.raw)
	n.attrs = map[string]Value{}
	for _, ra := range n.raw {
		key := ra.Name.Local
		if schemaAttr(n, ra) {
			continue
		}
		if key == "var" && ra.Name.Space == "" {
			p.readVar(n, ra.Value)
			continue
		}
		if ra.Name.Space != "" {
			key = ra.Name.Space + ":" + key
		}
		as, ok := specAttrs[key]
		if !ok {
			hint := ""
			if spec.attrHint != nil {
				hint = spec.attrHint(key)
			}
			p.fail(n.Line, CodeUnknownAttribute, "<%s> has no attribute %q%s", n.Kind, key, hint)
			continue
		}
		if _, dup := n.attrs[key]; dup {
			p.fail(n.Line, CodeConflict, "<%s> repeats attribute %q", n.Kind, key)
			continue
		}
		if v, ok := p.value(n, key, as, ra.Value); ok {
			n.attrs[key] = v
		}
	}
	n.raw = nil
	for key, as := range specAttrs {
		if _, ok := n.attrs[key]; as.required && !ok {
			p.fail(n.Line, CodeMissingAttribute, "<%s> requires attribute %q", n.Kind, key)
		}
	}

	n.Text = strings.TrimSpace(n.Text)
	if !spec.text && n.Text != "" {
		at := n.text
		if at.line == 0 {
			at = position{n.Line, 0}
		}
		p.failAt(at, CodeUnexpectedText, "<%s> cannot contain text", n.Kind)
	}

	outer := p.scope
	if spec.rowScope || spec.innerNames {
		p.scope = &gridScope{grid: n.attrs["name"].Raw, seen: map[string]bool{}}
	}
	var kept []*Node
	for _, ch := range n.Children {
		if _, known := vocabulary[ch.Kind]; !known {
			p.fail(ch.Line, CodeUnknownElement, "unknown element <%s>", ch.Kind)
			continue
		}
		if !spec.allows(ch.Kind) {
			p.fail(ch.Line, CodeMisplacedElement, "<%s> is not allowed inside <%s>", ch.Kind, n.Kind)
			continue
		}
		// The element at the very bottom (status bar) is last: nothing stands after it.
		if last := slices.IndexFunc(kept, func(k *Node) bool { return vocabulary[k.Kind].bottom }); last >= 0 {
			p.fail(ch.Line, CodeMisplacedElement, "<%s> cannot come after <%s>, which closes <%s>", ch.Kind, kept[last].Kind, n.Kind)
			continue
		}
		if vocabulary[ch.Kind].top {
			// The elements at the very top (menu, toolbar) stand before the rest of the content, each at most once.
			if slices.ContainsFunc(kept, func(k *Node) bool { return !vocabulary[k.Kind].top }) {
				p.fail(ch.Line, CodeMisplacedElement, "<%s> must come first in <%s>, before anything else", ch.Kind, n.Kind)
				continue
			}
			if slices.ContainsFunc(kept, func(k *Node) bool { return k.Kind == ch.Kind }) {
				p.fail(ch.Line, CodeMisplacedElement, "<%s> can appear only once in <%s>", ch.Kind, n.Kind)
				continue
			}
		}
		p.element(ch)
		kept = append(kept, ch)
	}
	n.Children = kept
	if spec.rowScope {
		markNumbers(n, p.scope.columns)
		p.contract.Grids = append(p.contract.Grids, GridContract{Name: n.attrs["name"].Raw, Columns: p.scope.columns})
	}
	p.scope = outer
	p.check(n)
}

// value checks the value of an attribute and records what the form declares with it.
func (p *parser) value(n *Node, key string, as attrSpec, raw string) (Value, bool) {
	if strings.HasPrefix(raw, "{") {
		m := refRe.FindStringSubmatch(raw)
		if !braceable(key, as) || m == nil {
			if braceable(key, as) {
				p.fail(n.Line, CodeBadReference, "%s=%q: braces may hold only a name such as {IsActive} or {Selected.Name}", key, raw)
			} else {
				p.fail(n.Line, CodeBadReference, "%s=%q: this attribute does not accept a name in braces", key, raw)
			}
			return Value{}, false
		}
		p.refs = append(p.refs, declared{name: m[1], detail: as.kind.refType(), line: n.Line})
		return Value{Raw: m[1], Ref: true}, true
	}

	bad := func(want string) (Value, bool) {
		p.fail(n.Line, CodeBadValue, "%s=%q: expected %s", key, raw, want)
		return Value{}, false
	}
	if want := checkRaw(as, raw); want != "" {
		return bad(want)
	}
	switch as.kind {
	case kindName, kindEvent, kindSource:
		switch {
		case as.kind == kindEvent:
			p.handlers = append(p.handlers, declared{name: raw, detail: key, line: n.Line, row: (vocabulary[n.Kind].rowScope && !slices.Contains(vocabulary[n.Kind].plainEvents, key)) || p.scope != nil})
		case as.kind == kindSource:
			p.sources = append(p.sources, declared{name: raw, line: n.Line})
		case n.Kind == "form":
			p.contract.FormName = raw
		case p.scope != nil:
			if p.scope.seen[raw] {
				p.fail(n.Line, CodeDuplicateName, "name %q is declared more than once in this grid", raw)
			}
			p.scope.seen[raw] = true
			if !vocabulary[n.Kind].aside {
				p.scope.columns = append(p.scope.columns, Field{Name: raw, Element: n.Kind})
			}
		default:
			p.fields = append(p.fields, declared{name: raw, detail: n.Kind, line: n.Line})
		}
	}
	return Value{Raw: raw}, true
}

// checkRaw checks the notation of a value by the kind of attribute and says what was expected; an empty result
// means agreement. The same rules for the file (parser.value) and for the program (Control.Set through checkValue).
func checkRaw(as attrSpec, raw string) (want string) {
	switch as.kind {
	case kindBool:
		if raw != "true" && raw != "false" {
			return `"true" or "false"`
		}
	case kindInt:
		if i, err := strconv.Atoi(raw); err != nil || i < 0 {
			return "a non-negative whole number"
		} else if as.max > 0 && i > as.max {
			return fmt.Sprintf("a whole number from 0 to %d", as.max)
		}
	case kindNumber:
		if _, err := strconv.ParseFloat(raw, 64); err != nil {
			return "a number"
		}
	case kindDate:
		if _, err := time.Parse("2006-01-02", raw); err != nil {
			return "a date such as 2026-01-31"
		}
	case kindEnum:
		if !slices.Contains(as.enum, raw) {
			return "one of: " + strings.Join(as.enum, ", ")
		}
	case kindList:
		return badNames(as, raw)
	case kindName, kindEvent, kindSource:
		if !nameRe.MatchString(raw) {
			return "a name such as IssueDate (letters and digits, starting with a capital letter)"
		}
	}
	return ""
}

// check is the shared rules and those the element gave about itself.
func (p *parser) check(n *Node) {
	spec := vocabulary[n.Kind]
	if spec.control && p.scope == nil {
		_, named := n.attrs["name"]
		v, ok := n.attrs["value"]
		switch {
		case !named && !(ok && v.Ref):
			p.fail(n.Line, CodeMissingAttribute, "<%s> requires attribute \"name\" unless its value is supplied in braces", n.Kind)
		case named && ok && v.Ref: // two sources of truth: the user's entry would be lost at every drawing
			p.fail(n.Line, CodeConflict, "<%s>: a control with a name takes its value from the field %s; a value in braces is for a control without a name", n.Kind, n.attrs["name"].Raw)
		}
	}
	p.checkConfirm(n)
	if spec.check != nil {
		spec.check(p, n)
	}
}

// positive requires a numeric attribute to be at least 1 and, when max > 0, at most max.
func (p *parser) positive(n *Node, key string, max int) {
	v, ok := n.attrs[key]
	if !ok {
		return
	}
	if i, _ := strconv.Atoi(v.Raw); i < 1 || (max > 0 && i > max) {
		if max > 0 {
			p.fail(n.Line, CodeBadValue, "%s=%q: expected a number from 1 to %d", key, v.Raw, max)
		} else {
			p.fail(n.Line, CodeBadValue, "%s=%q: expected a number of at least 1", key, v.Raw)
		}
	}
}

// single reports a second element of a given kind in the form with the attribute key="true".
func (p *parser) single(n *Node, key, message string) {
	if n.attrs[key].Raw != "true" {
		return
	}
	rule := n.Kind + "/" + key
	if p.singles[rule] {
		p.fail(n.Line, CodeConflict, "%s", message)
	}
	if p.singles == nil {
		p.singles = map[string]bool{}
	}
	p.singles[rule] = true
}

// finish checks the names across the whole form and builds the contract. Fields, procedures, sources and values
// supplied by the program go into one namespace on the program side, so they must not overlap.
func (p *parser) finish(root *Node) {
	role := map[string]string{}
	claim := func(d declared, as string) bool {
		prev, taken := role[d.name]
		if taken && prev != as {
			p.fail(d.line, CodeNameConflict, "%q is used both as a %s and as a %s", d.name, prev, as)
			return false
		}
		role[d.name] = as
		return !taken
	}

	element := map[string]string{}
	for _, d := range p.fields {
		element[d.name] = d.detail
		if _, taken := role[d.name]; taken {
			p.fail(d.line, CodeDuplicateName, "name %q is declared more than once", d.name)
			continue
		}
		role[d.name] = "control name"
		p.contract.Fields = append(p.contract.Fields, Field{Name: d.name, Element: d.detail})
	}
	// The cursor after opening: a control of this form that can get it.
	if v, ok := root.attrs["focus"]; ok {
		kind, named := element[v.Raw]
		if spec := vocabulary[kind]; !named || !spec.focusable() {
			p.fail(root.Line, CodeBadReference, "focus=%q: expected the name of a control of this form that can have the cursor", v.Raw)
		}
	}
	var walk func(n *Node)
	walk = func(n *Node) {
		if refs := vocabulary[n.Kind].refs; refs != nil {
			for _, name := range refs(n) {
				kind, ok := element[name]
				allowed := vocabulary[n.Kind].refTo
				switch {
				case !ok && name != root.attrs["name"].Raw:
					p.fail(n.Line, CodeBadReference, "<%s>: this form has no control or part named %q", n.Kind, name)
				case len(allowed) > 0 && !slices.Contains(allowed, kind):
					p.fail(n.Line, CodeBadReference, "<%s>: %q is not a <%s>", n.Kind, name, strings.Join(allowed, "> or a <"))
				}
			}
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(root)
	p.eventsByName(root)
	p.actions(root)
	withRow := map[string]bool{}
	for _, d := range p.handlers {
		if claim(d, "event procedure") {
			withRow[d.name] = d.row
			p.contract.Handlers = append(p.contract.Handlers, Handler{d.name, d.detail, d.row, d.optional, d.action})
		} else if prev, ok := withRow[d.name]; ok && prev != d.row {
			p.fail(d.line, CodeNameConflict, "%q is used both as a grid's procedure and as another control's", d.name)
		}
	}
	for _, d := range p.sources {
		if claim(d, "source of items") {
			p.contract.Sources = append(p.contract.Sources, d.name)
		}
	}
	for _, f := range p.finders {
		// The same procedure may serve several fields; the binding checks type compatibility, for each separately.
		if f.Name != "" {
			claim(declared{name: f.Name, line: f.line}, "finder of records")
		}
		p.contract.Finders = append(p.contract.Finders, f.Finder)
	}
	typ := map[string]string{}
	for _, d := range p.refs {
		rootName, _, dotted := strings.Cut(d.name, ".")
		if role[rootName] == "control name" {
			// A reference to a field of the same form: the program supplies nothing. Only "follow this checkbox" is
			// allowed; negation and comparisons are already logic, that is a method in the program.
			if dotted || d.detail != "bool" || !vocabulary[element[rootName]].boolValue {
				p.fail(d.line, CodeBadReference, "{%s} names a control of this form; only a <check> can be followed, and only by a true/false attribute", d.name)
			}
			continue
		}
		d.name = rootName
		if dotted {
			d.detail = "record"
		}
		if !claim(d, "value supplied by the program") {
			if prev, ok := typ[d.name]; ok && prev != d.detail {
				p.fail(d.line, CodeNameConflict, "{%s} is used both as %s and as %s", d.name, prev, d.detail)
			}
			continue
		}
		typ[d.name] = d.detail
		p.contract.Values = append(p.contract.Values, Supplied{d.name, d.detail})
	}
}

// eventsByName: in a form with events="by-name", a named clickable element without onclick calls the procedure
// {Name}Click, if the program has it (ADR 0004 point 18, opt-in). The parser adds it like onclick, but as an
// optional procedure: its absence is a warning (Runtime.Warnings), not an error, and the click calls nothing. It
// skips a button with only result (it closes the window without a procedure) and elements in a grid row, because
// there the procedure gets the row number.
func (p *parser) eventsByName(root *Node) {
	if root.attrs["events"].Raw != "by-name" {
		return
	}
	var walk func(n *Node, inRow bool)
	walk = func(n *Node, inRow bool) {
		spec := vocabulary[n.Kind]
		name, named := n.attrs["name"]
		_, click := n.attrs["onclick"]
		_, result := n.attrs["result"]
		_, typed := n.attrs["type"]
		if named && !inRow && spec.clickable && !click && !result && !typed {
			if _, allowed := spec.attrs["onclick"]; allowed {
				n.attrs["onclick"] = Value{Raw: name.Raw + "Click"}
				p.handlers = append(p.handlers, declared{name: name.Raw + "Click", detail: "onclick", line: n.Line, optional: true})
			}
		}
		for _, ch := range n.Children {
			walk(ch, inRow || spec.rowScope)
		}
	}
	walk(root, false)
}
