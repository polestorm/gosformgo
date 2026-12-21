package sform

// Czynności standardowe (ADR 0041): type="save" na przycisku, pozycji menu albo przycisku paska prosi program
// o czynność o tej nazwie, jak type="submit" w HTML. Plik mówi zamiar, a program (w Go albo w języku skryptowym)
// wykonuje ją w jednej metodzie formularza, Action. Biblioteka dokłada tylko reguły ogólne: save wymaga
// poprawnego formularza, cancel nie sprawdza pól.

// Action is a standard action that a button, menu item or toolbar button asks the program for with type="…",
// like type="submit" in HTML. A form that uses one has a method Action(a sform.Action), which runs it; the
// method can set errors on fields as any event procedure can. ActionSave runs only when the form is valid
// (required fields filled, values within their limits); ActionCancel does not check the fields; the others
// leave unsaved changes to the program.
type Action string

// The standard actions.
const (
	ActionSave   Action = "save"
	ActionDelete Action = "delete"
	ActionNew    Action = "new"
	ActionCancel Action = "cancel"
	ActionFirst  Action = "first"
	ActionPrior  Action = "prior"
	ActionNext   Action = "next"
	ActionLast   Action = "last"
)

// actionMethod to nazwa metody formularza, która wykonuje czynności.
const actionMethod = "Action"

// actionAttr to atrybut type elementów, które się klika.
// askagain wykonuje sama biblioteka (confirm.go), więc nie dopisuje metody Action do kontraktu.
var actionAttr = map[string]attrSpec{"type": enum("save", "delete", "new", "cancel", "first", "prior", "next", "last", askAgainAction)}

// checksForm: element wymaga poprawnego formularza (przycisk domyślny albo czynność save).
func checksForm(n *Node) bool {
	return n.attrs["default"].Raw == "true" || n.attrs["type"].Raw == string(ActionSave)
}

// leavesForm: element nie sprawdza pól (przycisk anulowania albo czynność cancel).
func leavesForm(n *Node) bool {
	return n.attrs["cancel"].Raw == "true" || n.attrs["type"].Raw == string(ActionCancel)
}

// actions sprawdza czynności w pliku i dopisuje do kontraktu metodę Action, gdy formularz jakiejś używa.
func (p *parser) actions(root *Node) {
	var first *Node
	var walk func(n *Node)
	walk = func(n *Node) {
		if a, ok := n.attrs["type"]; ok && vocabulary[n.Kind].clickable {
			if _, click := n.attrs["onclick"]; click {
				p.fail(n.Line, CodeConflict, "<%s> has both type and onclick: a standard action or a procedure, not both", n.Kind)
			}
			if first == nil && a.Raw != askAgainAction {
				first = n
			}
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	walk(root)
	if first != nil {
		p.handlers = append(p.handlers, declared{name: actionMethod, detail: "type", line: first.Line, action: true})
	}
}
