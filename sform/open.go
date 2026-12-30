package sform

import (
	"encoding/json"
	"slices"
)

// What is open: the chosen tab and the expanded groups (ADR 0023). The page switches them, at once and without
// waiting for the program, and the instance remembers it, so the view comes back after a modal window and after a
// page refresh. The pin carries it over to the next opening of the form. The program sets nothing here, except SetFocus.

// openEvent records what the user opened. This is not a data change, so it calls no procedure.
func (rt *Runtime) openEvent(key, value string) {
	if n := rt.form.byKey[key]; n != nil {
		rt.setOpened(n, value)
	}
}

func (rt *Runtime) setOpened(n *Node, value string) {
	if opens := vocabulary[n.Kind].opens; opens == nil || !opens(n, value) {
		return
	}
	if rt.open == nil {
		rt.open = map[string]string{}
	}
	rt.open[n.Key] = value
}

func (rt *Runtime) opened(n *Node) string { return rt.open[n.Key] }
func (staticState) opened(*Node) string   { return "" }

// opening lists the elements that must be opened for the control to be visible, and the state of each of them.
func (f *Form) opening(key string) (nodes []*Node, values []string) {
	var walk func(n *Node) bool
	walk = func(n *Node) bool {
		if n.Key == key {
			return true
		}
		for _, ch := range n.Children {
			if walk(ch) {
				if reveal := vocabulary[n.Kind].reveal; reveal != nil {
					nodes, values = append(nodes, n), append(values, reveal(n, ch))
				}
				return true
			}
		}
		return false
	}
	walk(f.Root)
	return nodes, values
}

// reveal opens everything the control stands in. The page does this itself when it puts the cursor in it.
func (rt *Runtime) reveal(key string) {
	nodes, values := rt.form.opening(key)
	for i, n := range nodes {
		rt.setOpened(n, values[i])
	}
}

// firstFocus is the control from the focus attribute. It does not change the view the user has already set.
func (rt *Runtime) firstFocus() string {
	key := rt.form.Root.attrs["focus"].Raw
	nodes, values := rt.form.opening(key)
	for i, n := range nodes {
		if was := rt.open[n.Key]; was != "" && was != values[i] {
			return ""
		}
	}
	rt.reveal(key)
	return key
}

func keepOpened(rt *Runtime, n *Node, _ *binding) (layout, view any) {
	if v := rt.open[n.Key]; v != "" {
		return nil, v
	}
	return nil, nil
}

func restoreOpened(rt *Runtime, n *Node, _ *binding, _, view json.RawMessage) {
	delete(rt.open, n.Key)
	var v string
	if json.Unmarshal(view, &v) == nil {
		rt.setOpened(n, v)
	}
}

func hasChild(n *Node, key string) bool {
	return slices.ContainsFunc(n.Children, func(ch *Node) bool { return ch.Key == key })
}
