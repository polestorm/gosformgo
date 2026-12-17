package sform

import (
	"cmp"
	"slices"
	"strings"
)

// ElementInfo describes one element of the format, for editors and documentation.
type ElementInfo struct {
	Name       string
	Attributes []AttributeInfo // the name first, the rest in alphabetical order
	Children   []string        // elements allowed inside
}

// AttributeInfo describes one attribute of an element.
type AttributeInfo struct {
	Name     string
	Type     string   // "text", "bool", "integer", "number", "date", "name", "event", "source" or "enum"
	Values   []string // the allowed values of an "enum"
	Required bool
	Program  bool // may also be written as {Name}: the value then comes from the program
	// Inherit says how a container passes the attribute to what is inside it: "down" (the nearest one that sets it
	// wins, the control's own value first) or "lock" (a disabled or read-only container locks everything inside it).
	Inherit string
}

var kindNames = map[kind]string{kindText: "text", kindBool: "bool", kindInt: "integer", kindNumber: "number", kindDate: "date",
	kindEnum: "enum", kindName: "name", kindEvent: "event", kindSource: "source"}

// Vocabulary returns every element of the format in alphabetical order. A <column> with a type also takes
// the attributes of that control.
func Vocabulary() []ElementInfo {
	var out []ElementInfo
	for elementName, e := range vocabulary {
		info := ElementInfo{Name: elementName}
		for key, as := range kindSpecs(e, nil) {
			info.Attributes = append(info.Attributes, AttributeInfo{key, kindNames[as.kind], slices.Clone(as.enum), as.required, as.ref, inheritNames[as.inherit]})
		}
		slices.SortFunc(info.Attributes, func(a, b AttributeInfo) int {
			return cmp.Or(cmp.Compare(btoi(a.Name != "name"), btoi(b.Name != "name")), strings.Compare(a.Name, b.Name))
		})
		for child := range vocabulary {
			if e.allows(child) {
				info.Children = append(info.Children, child)
			}
		}
		slices.Sort(info.Children)
		out = append(out, info)
	}
	slices.SortFunc(out, func(a, b ElementInfo) int { return strings.Compare(a.Name, b.Name) })
	return out
}
