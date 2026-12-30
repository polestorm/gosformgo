package sform

import (
	"encoding/xml"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Inheritance of attributes down the tree. An attribute in an element's vocabulary says whether a container can
// pass it on; every container (element with container) then accepts that attribute itself, with the same value
// rules. Two ways:
//
//   - down: an option. The nearest declared value applies: first the control's own, then the nearest
//     container's, finally the form's. The parser writes it into elements that do not have it (cascade), so the
//     rest of the library reads the attribute as always.
//   - lock: a state (enabled, readonly). A disabled or read-only container closes everything inside, also when
//     the program changes it while running; a control will not open it by itself. Otherwise a control bound
//     to the program, which always has its own Enabled, would always win over the panel. boolProp computes
//     this (lockedBy).
type inheritMode int

const (
	inheritNone inheritMode = iota
	inheritDown
	inheritLock
)

var inheritNames = map[inheritMode]string{inheritDown: "down", inheritLock: "lock"}

func down(s attrSpec) attrSpec { s.inherit = inheritDown; return s }
func lock(s attrSpec) attrSpec { s.inherit = inheritLock; return s }

var (
	inheritOnce  sync.Once
	inheritSpecs map[string]attrSpec
)

// inheritable are the attributes every container accepts. The same attribute must have the same rules everywhere:
// a container does not know which control the value will reach.
func inheritable() map[string]attrSpec {
	inheritOnce.Do(func() {
		inheritSpecs = map[string]attrSpec{}
		for _, kind := range slices.Sorted(maps.Keys(vocabulary)) {
			for key, as := range vocabulary[kind].attrs {
				if as.inherit == inheritNone {
					continue
				}
				as.required = false
				if was, ok := inheritSpecs[key]; ok && !sameSpec(was, as) {
					panic(fmt.Sprintf("sform: inherited attribute %q has different rules in <%s>", key, kind))
				}
				inheritSpecs[key] = as
			}
		}
	})
	return inheritSpecs
}

func sameSpec(a, b attrSpec) bool {
	return a.kind == b.kind && a.ref == b.ref && a.inherit == b.inherit && slices.Equal(a.enum, b.enum)
}

// kindSpecs are the attributes of an element of a given kind; a container also has all inherited ones (its own win).
func kindSpecs(e *element, raw []xml.Attr) map[string]attrSpec {
	own := e.attrs
	if e.attrsFor != nil {
		own = e.attrsFor(raw)
	}
	if !e.container {
		return own
	}
	out := maps.Clone(inheritable())
	maps.Copy(out, own)
	return out
}

func attrSpecs(n *Node) map[string]attrSpec { return kindSpecs(vocabulary[n.Kind], n.raw) }

// cascade writes into elements the options inherited downwards that they do not have themselves. It runs after the
// file is checked, so errors concern only what someone wrote.
func cascade(n *Node, carried map[string]Value) {
	specs := attrSpecs(n)
	for key, v := range carried {
		if _, own := n.attrs[key]; !own && specs[key].inherit == inheritDown {
			n.attrs[key] = v
		}
	}
	next, copied := carried, false // a copy only when this element changes something
	for key, v := range n.attrs {
		if specs[key].inherit != inheritDown || carried[key] == v {
			continue
		}
		if !copied {
			next, copied = maps.Clone(carried), true
			if next == nil {
				next = map[string]Value{}
			}
		}
		next[key] = v
	}
	for _, ch := range n.Children {
		cascade(ch, next)
	}
}

// lockedBy joins the state of an element with the state of the containers above it. def is the open state (enabled:
// true, readonly: false); the first container in a closed state closes the element.
func lockedBy(f *Form, n *Node, key string, v, def bool, own func(*Node, string, bool) bool) bool {
	if v != def || inheritable()[key].inherit != inheritLock {
		return v
	}
	for p := f.parent[n]; p != nil; p = f.parent[p] {
		if attrSpecs(p)[key].inherit == inheritLock {
			if pv := own(p, key, def); pv != def {
				return pv
			}
		}
	}
	return v
}
