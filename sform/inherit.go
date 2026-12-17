package sform

import (
	"encoding/xml"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Dziedziczenie atrybutów w dół drzewa. Atrybut w słowniku elementu mówi, czy kontener może go przekazać; każdy
// kontener (element z container) przyjmuje wtedy ten atrybut sam, z tymi samymi regułami wartości. Dwa sposoby:
//
//   - down: opcja. Obowiązuje najbliższa zadeklarowana wartość: najpierw własna kontrolki, potem najbliższego
//     kontenera, na końcu formularza. Parser wpisuje ją elementom, które jej nie mają (cascade), więc reszta
//     biblioteki czyta atrybut jak zawsze.
//   - lock: stan (enabled, readonly). Wyłączony albo tylko do odczytu kontener zamyka wszystko w środku, także gdy
//     program zmieni go w czasie pracy; kontrolka sama z siebie go nie otworzy. Inaczej kontrolka związana
//     z programem, która zawsze ma własne Enabled, zawsze wygrywałaby z panelem. Liczy to boolProp (lockedBy).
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

// inheritable to atrybuty, które przyjmuje każdy kontener. Ten sam atrybut musi mieć wszędzie te same reguły:
// kontener nie wie, do jakiej kontrolki trafi wartość.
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

// kindSpecs to atrybuty elementu danego rodzaju; kontener ma także wszystkie dziedziczone (własne wygrywają).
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

// cascade wpisuje elementom opcje dziedziczone w dół, których same nie mają. Działa po sprawdzeniu pliku, więc
// błędy dotyczą tylko tego, co ktoś napisał.
func cascade(n *Node, carried map[string]Value) {
	specs := attrSpecs(n)
	for key, v := range carried {
		if _, own := n.attrs[key]; !own && specs[key].inherit == inheritDown {
			n.attrs[key] = v
		}
	}
	next, copied := carried, false // kopia dopiero wtedy, gdy ten element coś zmienia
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

// lockedBy łączy stan elementu ze stanem kontenerów nad nim. def to stan otwarty (enabled: true, readonly:
// false); pierwszy kontener w stanie zamkniętym zamyka element.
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
