package sform

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// documented to elementy, które mają już opis swój i każdego atrybutu; lista rośnie, aż obejmie cały słownik.
var documented = []string{"button", "check", "choice", "column", "date", "edit", "form", "grid", "group", "lookup",
	"note", "number", "row", "appbar", "buttons", "close", "debug", "item", "themes", "user",
	"menu", "submenu", "menuitem", "separator", "toolbar", "tool", "status", "cell",
	"split", "wizard", "page", "tree", "node", "calendar"}

func TestVocabularyDocs(t *testing.T) { // REQ: API-008
	style := func(where, doc string) {
		if strings.ContainsAny(doc, "<>`\n") || !strings.HasSuffix(doc, ".") || doc != strings.TrimSpace(doc) {
			t.Errorf("%s: %q is not one plain sentence or two ending with a dot", where, doc)
		}
	}
	known := map[string]bool{}
	for _, e := range Vocabulary() {
		if e.Doc != "" {
			style(e.Name, e.Doc)
		} else if slices.Contains(documented, e.Name) {
			t.Errorf("<%s> has no description", e.Name)
		}
		for _, a := range e.Attributes {
			known[a.Name] = true
			for _, v := range a.Values {
				known[a.Name+"="+v] = true
			}
			if a.Doc != "" {
				style(e.Name+"@"+a.Name, a.Doc)
			} else if slices.Contains(documented, e.Name) {
				t.Errorf("<%s %s> has no description", e.Name, a.Name)
			}
			if a.Default != "" && len(a.Values) > 0 && !slices.Contains(a.Values, a.Default) {
				t.Errorf("<%s %s>: the default %q is not one of its values", e.Name, a.Name, a.Default)
			}
			for v, d := range a.ValueDocs {
				style(e.Name+"@"+a.Name+"="+v, d)
			}
		}
		// Opis własny elementu nazywa jego atrybut albo wartość, a nie literówkę.
		own := map[string]bool{}
		for _, a := range e.Attributes {
			own[a.Name] = true
			for _, v := range a.Values {
				own[a.Name+"="+v] = true
			}
		}
		for key := range vocabulary[e.Name].docs {
			if !own[key] {
				t.Errorf("<%s> describes %q, which it does not have", e.Name, key)
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(attrDocs)) {
		if !known[key] {
			t.Errorf("the common description %q names no attribute or value of any element", key)
		}
	}
}
