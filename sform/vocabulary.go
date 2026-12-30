package sform

import (
	"cmp"
	"encoding/xml"
	"maps"
	"slices"
	"strings"
)

// Public description of the vocabulary (ADR 0042): what the registry knows about the format, exposed to the
// outside. It is used by the controls page, the XSD schema (schema.go) and the compiler of the scripting language
// (slogic), which keeps no second copy of the list of elements, attributes and events.

// ElementInfo describes one element of the format, for editors, documentation and compilers of languages
// that program forms.
type ElementInfo struct {
	Name       string
	Attributes []AttributeInfo // the name first, the rest in alphabetical order
	Children   []string        // elements allowed inside
	// Text is set when the element holds text, such as <note>Read this first.</note>.
	Text bool
	// Control is set for a control with a value; Clickable for an element the user clicks (onclick, type).
	Control, Clickable bool
	// RowScope is set for an element whose names belong to a row, such as a grid: the procedures of the
	// controls inside it get the row number, and so do its own events marked Row.
	RowScope bool
	// Events lists the events the element raises, one for each attribute that names a procedure.
	Events []EventInfo
	// Root is set for the element a file starts with.
	Root bool
	// Asserts are rules about the element's attributes and children that the XSD 1.1 schema states as assertions;
	// the parser checks the same rules itself.
	Asserts []AssertInfo
	// Doc says what the element is, in English, one or two sentences without markup; empty when not yet described.
	Doc string
	// Category is the group of the element in the palette of an editor, one of Categories: "fields", "layout",
	// "actions", "views", "records" or "window". It is empty for a part of another element, such as a column, an
	// item or a page of a wizard, and for the form itself.
	Category string
}

// Categories are the groups of elements in the palette of an editor, in a fixed order: fields to enter values,
// layout that arranges them, actions the user starts, views that show many values, records of a case (QMS)
// and the parts of the window itself.
var Categories = []string{"fields", "layout", "actions", "views", "records", "window"}

// AttributeInfo describes one attribute of an element.
type AttributeInfo struct {
	Name string
	// Type is "text", "bool", "integer", "number", "date", "name", "event", "source", "enum" or "names" (values
	// from Values separated by spaces, each at most once, such as the attribute var and tools="copy clear").
	Type     string
	Values   []string // the allowed values of an "enum" or "names"
	Required bool
	// Program is set when the value may be a name in braces, {IsDraft}: the program's method gives the value
	// whenever the form is drawn, which makes the attribute variable (ADR 0043).
	Program bool
	// Inherit says how a container passes the attribute to what is inside it: "down" (the nearest one that sets it
	// wins, the control's own value first) or "lock" (a disabled or read-only container locks everything inside it).
	Inherit string
	// When lists the values of another attribute that allow this one, such as "type=number" on a grid column
	// for the options of the number editor; empty when the attribute is always allowed.
	When []string
	// Fixed is set for an attribute that never changes while the form is open (name, type, multiple): it
	// cannot be named in var nor written in braces. Any other attribute is fixed only until var names it.
	Fixed bool
	// Default is the value of an attribute the file does not give; empty means the element's built-in behaviour.
	Default string
	// Doc says what the attribute does, in English, one or two sentences without markup; empty when not yet
	// described.
	Doc string
	// ValueDocs says what some of the Values mean, by value; a value whose meaning is plain has no entry.
	ValueDocs map[string]string
	// Max is the largest value of an "integer" attribute; 0 when it has no upper bound.
	Max int
}

// EventInfo describes an event an element raises.
type EventInfo struct {
	// Attr is the attribute that names the procedure, such as onclick; Name is the event, such as click.
	Attr, Name string
	// Row is set when the procedure gets the row number.
	Row bool
}

var kindNames = map[kind]string{kindText: "text", kindBool: "bool", kindInt: "integer", kindNumber: "number", kindDate: "date",
	kindEnum: "enum", kindName: "name", kindEvent: "event", kindSource: "source", kindList: "names"}

// Vocabulary returns every element of the format in alphabetical order. A <column> also lists the options
// of the editors it can hold, each with When naming the type that allows it.
func Vocabulary() []ElementInfo {
	var out []ElementInfo
	for _, elementName := range slices.Sorted(maps.Keys(vocabulary)) {
		e := vocabulary[elementName]
		info := ElementInfo{Name: elementName, Text: e.text, Control: e.control, Clickable: e.clickable, RowScope: e.rowScope,
			Root: e.root, Doc: e.doc, Category: e.category}
		specs, when := variants(e)
		for key, as := range specs {
			info.Attributes = append(info.Attributes, AttributeInfo{key, kindNames[as.kind], slices.Clone(as.enum), as.required,
				braceable(key, as), inheritNames[as.inherit], when[key], fixedAttrs[key], cmp.Or(attrDefault(key, as), e.defaults[key]), "", nil, as.max})
			if as.kind == kindEvent {
				info.Events = append(info.Events, EventInfo{Attr: key, Name: strings.TrimPrefix(key, "on"),
					Row: e.rowScope && !slices.Contains(e.plainEvents, key)})
			}
		}
		info.Attributes = append(info.Attributes, AttributeInfo{Name: "var", Type: "names", Values: varNames(elementName), Fixed: true})
		for i := range info.Attributes {
			describe(e, &info.Attributes[i])
		}
		slices.SortFunc(info.Attributes, func(a, b AttributeInfo) int {
			return cmp.Or(cmp.Compare(btoi(a.Name != "name"), btoi(b.Name != "name")), strings.Compare(a.Name, b.Name))
		})
		slices.SortFunc(info.Events, func(a, b EventInfo) int { return strings.Compare(a.Attr, b.Attr) })
		for child := range vocabulary {
			if e.allows(child) {
				info.Children = append(info.Children, child)
			}
		}
		slices.Sort(info.Children)
		info.Asserts = assertsOf(e)
		out = append(out, info)
	}
	return out
}

// describe adds the description of the attribute and its values: first the element's own, then the shared one.
func describe(e *element, a *AttributeInfo) {
	doc := func(key string) string { return cmp.Or(e.docs[key], attrDocs[key]) }
	a.Doc = doc(a.Name)
	for _, v := range a.Values {
		if d := doc(a.Name + "=" + v); d != "" {
			if a.ValueDocs == nil {
				a.ValueDocs = map[string]string{}
			}
			a.ValueDocs[v] = d
		}
	}
}

// variants are the attributes of the element together with those that only the value of another attribute allows
// (attrsFor, e.g. the editor options on a column): for every value from the list it checks what is added, and
// records the condition. The same attribute with different rules in two variants becomes text; the parser knows
// the exact rules.
func variants(e *element) (map[string]attrSpec, map[string][]string) {
	base := kindSpecs(e, nil)
	if e.attrsFor == nil {
		return base, nil
	}
	out, when := maps.Clone(base), map[string][]string{}
	for _, key := range slices.Sorted(maps.Keys(base)) {
		if base[key].kind != kindEnum {
			continue
		}
		for _, v := range base[key].enum {
			for extra, as := range kindSpecs(e, []xml.Attr{{Name: xml.Name{Local: key}, Value: v}}) {
				if own, ok := base[extra]; ok {
					// The same attribute with other rules depending on type (e.g. format of a column without type and with
					// type="edit") becomes text; the parser knows the exact rules.
					if !sameSpec(own, as) {
						out[extra] = attrSpec{kind: kindText, ref: own.ref || as.ref}
					}
					continue
				}
				if was, ok := out[extra]; ok && !sameSpec(was, as) {
					as = attrSpec{kind: kindText, ref: was.ref || as.ref}
				}
				out[extra] = as
				when[extra] = append(when[extra], key+"="+v)
			}
		}
	}
	return out, when
}

// varNames are the values var of the element may have: all, and the variable attributes of the element itself and
// of everything that may stand inside it (a container covers what stands in it).
func varNames(kind string) []string {
	names, seen := map[string]bool{}, map[string]bool{}
	var walk func(k string)
	walk = func(k string) {
		if seen[k] {
			return
		}
		seen[k] = true
		specs, _ := variants(vocabulary[k])
		for key := range specs {
			if !fixedAttrs[key] {
				names[key] = true
			}
		}
		for child := range vocabulary {
			if vocabulary[k].allows(child) {
				walk(child)
			}
		}
	}
	walk(kind)
	return append([]string{"all"}, slices.Sorted(maps.Keys(names))...)
}
