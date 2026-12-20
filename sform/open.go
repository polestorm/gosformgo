package sform

import (
	"encoding/json"
	"slices"
)

// Co jest otwarte: wybrana zakładka i rozwinięte grupy (ADR 0023). Przełącza strona, od razu i bez czekania na
// program, a egzemplarz to pamięta, więc widok wraca po oknie modalnym i po odświeżeniu strony. Pinezka
// przenosi go do następnego otwarcia formularza. Program niczego tu nie ustawia, poza SetFocus.

// openEvent zapisuje, co użytkownik otworzył. Nie jest to zmiana danych, więc nie woła żadnej procedury.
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

// opening wylicza elementy, które trzeba otworzyć, żeby było widać kontrolkę, i stan każdego z nich.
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

// reveal otwiera wszystko, w czym stoi kontrolka. Strona robi to sama, gdy stawia w niej kursor.
func (rt *Runtime) reveal(key string) {
	nodes, values := rt.form.opening(key)
	for i, n := range nodes {
		rt.setOpened(n, values[i])
	}
}

// firstFocus to kontrolka z atrybutu focus. Nie zmienia widoku, który użytkownik już sobie ustawił.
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
