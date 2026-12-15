// Package sform reads StormForm (*.sform.xml) form descriptions and renders them to HTML.
//
// A form file declares controls, their order and nesting, and the names the program has to provide. It holds
// no appearance and no expressions. This package is a prototype: the vocabulary covers simple data forms only.
package sform

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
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

	attrs map[string]Value
	raw   []xml.Attr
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
}

// Handler is an event procedure the program has to provide. A table's procedure receives the row index.
type Handler struct {
	Name  string
	Event string
	Row   bool
}

// TableContract lists the fields of one row of a table.
type TableContract struct {
	Name    string
	Columns []Field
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
	Tables   []TableContract
}

// Form is a parsed and validated form file.
type Form struct {
	Root     *Node
	Contract Contract

	byKey map[string]*Node
	order []*Node // wszystkie elementy w kolejności dokumentu
}

// index nadaje elementom klucze i buduje indeksy. Klucz to zadeklarowana nazwa albo numer w kolejności
// dokumentu; służy do wskazywania elementu między programem a odbiorcą.
func (f *Form) index() {
	f.byKey = map[string]*Node{}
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
		if n.Kind == "table" {
			prefix = n.Key + "." // nazwy w kolumnach należą do wiersza tej tabeli
		}
		for _, ch := range n.Children {
			walk(ch, prefix)
		}
	}
	walk(f.Root, "")
}

var (
	nameRe = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	refRe  = regexp.MustCompile(`^\{([A-Z][A-Za-z0-9]*(?:\.[A-Z][A-Za-z0-9]*)*)\}$`)
)

// Parse reads a form file. On failure the error is an Errors value listing every problem found.
func Parse(r io.Reader) (*Form, error) {
	p := &parser{}
	root := p.read(r)
	if root != nil && len(p.errs) == 0 {
		if root.Kind != "form" {
			p.fail(root.Line, CodeMisplacedElement, "root element must be <form>, found <%s>", root.Kind)
		} else {
			p.element(root)
			p.finish()
		}
	}
	if len(p.errs) > 0 {
		sort.SliceStable(p.errs, func(i, j int) bool {
			if p.errs[i].Line != p.errs[j].Line {
				return p.errs[i].Line < p.errs[j].Line
			}
			return p.errs[i].Message < p.errs[j].Message
		})
		return nil, p.errs
	}
	f := &Form{Root: root, Contract: p.contract}
	f.index()
	return f, nil
}

type declared struct {
	name, detail string // detail: element, zdarzenie albo typ
	line         int
	row          bool // procedura tabeli: dostaje numer wiersza
}

// tableScope zbiera nazwy pól wiersza w czasie czytania jednej tabeli.
type tableScope struct {
	columns []Field
	seen    map[string]bool
}

type parser struct {
	errs     Errors
	contract Contract

	fields, handlers, refs, sources []declared
	defaults, cancels               int
	scope                           *tableScope // niepuste wewnątrz tabeli
}

func (p *parser) fail(line int, code, format string, args ...any) {
	p.errs = append(p.errs, &Error{Code: code, Line: line, Message: fmt.Sprintf(format, args...)})
}

// read buduje surowe drzewo elementów; znaczenie sprawdza dopiero element.
func (p *parser) read(r io.Reader) *Node {
	d := xml.NewDecoder(r)
	var root *Node
	var stack []*Node
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			line, _ := d.InputPos()
			p.fail(line, CodeXML, "%v", err)
			return nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			line, _ := d.InputPos()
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
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text += string(t)
			}
		}
	}
	if root == nil {
		p.fail(1, CodeXML, "the file has no root element")
	}
	return root
}

// element sprawdza element znany ze słownika: atrybuty, treść i elementy potomne.
func (p *parser) element(n *Node) {
	spec := vocabulary[n.Kind]
	n.attrs = map[string]Value{}
	for _, ra := range n.raw {
		key := ra.Name.Local
		if ra.Name.Space != "" {
			key = ra.Name.Space + ":" + key
		}
		as, ok := spec.attrs[key]
		if !ok {
			p.fail(n.Line, CodeUnknownAttribute, "<%s> has no attribute %q", n.Kind, key)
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
	for key, as := range spec.attrs {
		if _, ok := n.attrs[key]; as.required && !ok {
			p.fail(n.Line, CodeMissingAttribute, "<%s> requires attribute %q", n.Kind, key)
		}
	}

	n.Text = strings.TrimSpace(n.Text)
	if !spec.text && n.Text != "" {
		p.fail(n.Line, CodeUnexpectedText, "<%s> cannot contain text", n.Kind)
	}

	outer := p.scope
	if n.Kind == "table" {
		p.scope = &tableScope{seen: map[string]bool{}}
	}
	var kept []*Node
	for _, ch := range n.Children {
		if _, known := vocabulary[ch.Kind]; !known {
			p.fail(ch.Line, CodeUnknownElement, "unknown element <%s>", ch.Kind)
			continue
		}
		if !slices.Contains(spec.children, ch.Kind) {
			p.fail(ch.Line, CodeMisplacedElement, "<%s> is not allowed inside <%s>", ch.Kind, n.Kind)
			continue
		}
		p.element(ch)
		kept = append(kept, ch)
	}
	n.Children = kept
	if n.Kind == "table" {
		p.contract.Tables = append(p.contract.Tables, TableContract{Name: n.attrs["name"].Raw, Columns: p.scope.columns})
		p.scope = outer
	}
	p.check(n)
}

// value sprawdza wartość atrybutu i zapisuje to, co formularz nią deklaruje.
func (p *parser) value(n *Node, key string, as attrSpec, raw string) (Value, bool) {
	if strings.HasPrefix(raw, "{") {
		m := refRe.FindStringSubmatch(raw)
		if !as.ref || m == nil {
			if as.ref {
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
	switch as.kind {
	case kindBool:
		if raw != "true" && raw != "false" {
			return bad(`"true" or "false"`)
		}
	case kindInt:
		if i, err := strconv.Atoi(raw); err != nil || i < 0 {
			return bad("a non-negative whole number")
		}
	case kindNumber:
		if _, err := strconv.ParseFloat(raw, 64); err != nil {
			return bad("a number")
		}
	case kindDate:
		if _, err := time.Parse("2006-01-02", raw); err != nil {
			return bad("a date such as 2026-01-31")
		}
	case kindEnum:
		if !slices.Contains(as.enum, raw) {
			return bad("one of: " + strings.Join(as.enum, ", "))
		}
	case kindName, kindEvent, kindSource:
		if !nameRe.MatchString(raw) {
			return bad("a name such as IssueDate (letters and digits, starting with a capital letter)")
		}
		switch {
		case as.kind == kindEvent:
			p.handlers = append(p.handlers, declared{name: raw, detail: key, line: n.Line, row: n.Kind == "table"})
		case as.kind == kindSource:
			p.sources = append(p.sources, declared{name: raw, line: n.Line})
		case n.Kind == "form":
			p.contract.FormName = raw
		case p.scope != nil:
			if p.scope.seen[raw] {
				p.fail(n.Line, CodeDuplicateName, "name %q is declared more than once in this table", raw)
			}
			p.scope.seen[raw] = true
			p.scope.columns = append(p.scope.columns, Field{raw, n.Kind})
		default:
			p.fields = append(p.fields, declared{name: raw, detail: n.Kind, line: n.Line})
		}
	}
	return Value{Raw: raw}, true
}

// check to reguły poszczególnych elementów, których nie wyraża sama lista atrybutów.
func (p *parser) check(n *Node) {
	positive := func(key string, max int) {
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

	if slices.Contains(controls, n.Kind) {
		_, named := n.attrs["name"]
		if v, ok := n.attrs["value"]; !named && !(ok && v.Ref) {
			p.fail(n.Line, CodeMissingAttribute, "<%s> requires attribute \"name\" unless its value is supplied in braces", n.Kind)
		}
	}

	switch n.Kind {
	case "edit":
		positive("lines", 0)
		positive("maxlength", 0)
	case "fields":
		positive("columns", 4)
	case "table":
		if len(n.Children) == 0 {
			p.fail(n.Line, CodeMissingAttribute, "<table> needs at least one <column>")
		}
	case "column":
		if len(n.Children) != 1 {
			p.fail(n.Line, CodeConflict, "<column> holds exactly one control")
		}
		for _, cell := range n.Children {
			if _, ok := cell.attrs["onchange"]; ok {
				p.fail(cell.Line, CodeConflict, "a control in a column cannot have its own onchange; use the table's onchange")
			}
		}
	case "button":
		if v := n.attrs["default"]; v.Raw == "true" {
			if p.defaults++; p.defaults == 2 {
				p.fail(n.Line, CodeConflict, "only one button can be the default one")
			}
		}
		if v := n.attrs["cancel"]; v.Raw == "true" {
			if p.cancels++; p.cancels == 2 {
				p.fail(n.Line, CodeConflict, "only one button can be the cancel one")
			}
		}
	case "choice":
		_, fromProgram := n.attrs["source"]
		switch {
		case fromProgram && len(n.Children) > 0:
			p.fail(n.Line, CodeConflict, "<choice> takes its items either from \"source\" or from <item> elements, not both")
		case !fromProgram && len(n.Children) == 0:
			p.fail(n.Line, CodeMissingAttribute, "<choice> needs <item> elements or a \"source\"")
		}
		seen := map[string]bool{}
		for _, it := range n.Children {
			v := it.attrs["value"].Raw
			if seen[v] {
				p.fail(it.Line, CodeConflict, "<item> value %q is repeated", v)
			}
			seen[v] = true
		}
		if v, ok := n.attrs["value"]; ok && !v.Ref && len(seen) > 0 && !seen[v.Raw] {
			p.fail(n.Line, CodeBadValue, "value=%q: not among the items", v.Raw)
		}
	}
}

// finish sprawdza nazwy w skali całego formularza i układa kontrakt. Pola, procedury, źródła i wartości
// podawane przez program trafiają po stronie programu do jednej przestrzeni nazw, więc nie mogą się pokrywać.
func (p *parser) finish() {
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
		p.contract.Fields = append(p.contract.Fields, Field{d.name, d.detail})
	}
	withRow := map[string]bool{}
	for _, d := range p.handlers {
		if claim(d, "event procedure") {
			withRow[d.name] = d.row
			p.contract.Handlers = append(p.contract.Handlers, Handler{d.name, d.detail, d.row})
		} else if prev, ok := withRow[d.name]; ok && prev != d.row {
			p.fail(d.line, CodeNameConflict, "%q is used both as a table's procedure and as another control's", d.name)
		}
	}
	for _, d := range p.sources {
		if claim(d, "source of items") {
			p.contract.Sources = append(p.contract.Sources, d.name)
		}
	}
	typ := map[string]string{}
	for _, d := range p.refs {
		rootName, _, dotted := strings.Cut(d.name, ".")
		if role[rootName] == "control name" {
			// Odwołanie do pola tego samego formularza: program niczego nie dostarcza. Dopuszczone tylko
			// „idź za tym polem wyboru”; negacja i porównania to już logika, czyli metoda w programie.
			if dotted || d.detail != "bool" || element[rootName] != "check" {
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
