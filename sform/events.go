package sform

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Shared events (ADR 0045): click, mouse hover, cursor enter and exit, like OnClick, OnEnter and OnExit in Delphi.
// The element does not list them: register adds them by the kind of element, so the vocabulary, the schema and the
// description for slogic take them from one place. The page sends such an event only when the program listens to
// it, because every cursor move and every mouse hover is an exchange with the program.

// sharedEvents are the shared events in a fixed order: the attribute and the procedure suffix with events="by-name".
var sharedEvents = []struct{ attr, suffix string }{
	{"onclick", "Click"}, {"onenter", "Enter"}, {"onexit", "Exit"}, {"onhover", "Hover"},
}

// focusable: the element can get the cursor (field, button, grid, tree, calendar).
func (e *element) focusable() bool { return e.control || e.clickable || e.event != nil }

// passive: the element shows something but does not get the cursor (note, progress, history); it has click and
// hover.
func (e *element) passive() bool { return !e.container && !e.focusable() }

// sharedFor gives the element's shared events: a container has enter and exit, an element that gets the cursor all
// four, and an element without the cursor click and hover. Nothing goes to an element without a name, the form,
// the bars at the top and the bottom, or elements with only their own events (menu, toolbar, row action).
func sharedFor(e *element) []string {
	if _, named := e.attrs["name"]; !named || e.root || e.top || e.bottom || e.ownEventsOnly {
		return nil
	}
	switch {
	case e.container:
		return []string{"onenter", "onexit"}
	case e.passive():
		return []string{"onclick", "onhover"}
	}
	return []string{"onclick", "onenter", "onexit", "onhover"}
}

// addSharedEvents adds the shared events to the element's attributes. The attribute map is sometimes shared by
// several elements (stateAttrs), so the element gets its own copy. The events of an element with rows do not get
// the row number.
func addSharedEvents(e *element) {
	events := sharedFor(e)
	if len(events) == 0 {
		return
	}
	e.attrs = maps.Clone(e.attrs)
	for _, key := range events {
		if _, own := e.attrs[key]; !own {
			e.attrs[key] = event
		}
		if e.rowScope && !slices.Contains(e.plainEvents, key) {
			e.plainEvents = append(e.plainEvents, key)
		}
	}
}

// isShared: the attribute is a shared event.
func isShared(key string) bool {
	return slices.ContainsFunc(sharedEvents, func(s struct{ attr, suffix string }) bool { return s.attr == key })
}

// listens collects the shared events the program listens to: procedures from the attributes and, with
// events="by-name", the methods {Name}Click, {Name}Enter, {Name}Exit and {Name}Hover, if the program has them. A
// method of such a name with a different signature is an error, as with a button click (ADR 0004 point 18). The
// click of an element that reports it anyway (a button) stays on its existing path.
func (rt *Runtime) listens(find func(string) reflect.Value) (problems []string) {
	byName := rt.form.Root.attrs["events"].Raw == "by-name"
	for _, n := range rt.form.order {
		spec := vocabulary[n.Kind]
		name, named := n.attrs["name"]
		for _, s := range sharedEvents {
			if !slices.Contains(sharedFor(spec), s.attr) || (s.attr == "onclick" && spec.clickable) {
				continue
			}
			method := ""
			if h, ok := n.attrs[s.attr]; ok {
				method = h.Raw
			} else if byName && named && !inRow(rt.form, n) {
				if m := find(name.Raw + s.suffix); m.IsValid() {
					if m.Type().NumIn() != 0 || m.Type().NumOut() != 0 {
						problems = append(problems, "missing method: func "+name.Raw+s.suffix+"() (events=\"by-name\")")
						continue
					}
					method = name.Raw + s.suffix
				}
			}
			if method == "" {
				continue
			}
			if rt.listen == nil {
				rt.listen = map[string]map[string]string{}
			}
			if rt.listen[n.Key] == nil {
				rt.listen[n.Key] = map[string]string{}
			}
			rt.listen[n.Key][strings.TrimPrefix(s.attr, "on")] = method
		}
	}
	return problems
}

// inRow: the element stands in a row (a grid column), where the names belong to the row.
func inRow(f *Form, n *Node) bool {
	for m := f.parent[n]; m != nil; m = f.parent[m] {
		if vocabulary[m.Kind].rowScope {
			return true
		}
	}
	return false
}

// listenJSON is the map for the page: element key → the events the program listens to, in a fixed order.
func (rt *Runtime) listenJSON() string {
	if len(rt.listen) == 0 {
		return ""
	}
	out := map[string][]string{}
	for key, evs := range rt.listen {
		out[key] = slices.Sorted(maps.Keys(evs))
	}
	b, _ := json.Marshal(out) // JSON map keys are sorted, so the result is stable
	return string(b)
}

// sharedEvent performs a shared event sent by the page. Enter, click and hover require a visible and available
// element; exit always comes through, because the user has already left.
func (rt *Runtime) sharedEvent(kind, key string) {
	method := rt.listen[key][kind]
	n := rt.form.byKey[key]
	if method == "" || n == nil {
		return
	}
	if kind != "exit" && !(rt.onScreen(n) && rt.boolProp(n, "enabled", true)) {
		return
	}
	rt.call(method)
}

// onScreen: the element and all the containers above it are visible.
func (rt *Runtime) onScreen(n *Node) bool {
	for m := n; m != nil; m = rt.form.parent[m] {
		if !rt.boolProp(m, "visible", true) {
			return false
		}
	}
	return true
}
