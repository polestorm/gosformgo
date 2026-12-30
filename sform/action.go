package sform

// Standard actions (ADR 0041): type="save" on a button, menu item or toolbar button asks the program for the
// action of that name, like type="submit" in HTML. The file states the intent, and the program (in Go or in a
// scripting language) performs it in one method of the form, Action. The library adds only general rules: save
// requires a valid form, cancel does not check the fields.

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

// actionMethod is the name of the form method that performs the actions.
const actionMethod = "Action"

// actionAttr is the type attribute of the elements that are clicked.
// askagain is performed by the library itself (confirm.go), so it does not add the Action method to the contract.
var actionAttr = map[string]attrSpec{"type": enum("save", "delete", "new", "cancel", "first", "prior", "next", "last", askAgainAction)}

// checksForm: the element requires a valid form (the default button or the save action).
func checksForm(n *Node) bool {
	return n.attrs["default"].Raw == "true" || n.attrs["type"].Raw == string(ActionSave)
}

// leavesForm: the element does not check the fields (the cancel button or the cancel action).
func leavesForm(n *Node) bool {
	return n.attrs["cancel"].Raw == "true" || n.attrs["type"].Raw == string(ActionCancel)
}

// actions checks the actions in the file and adds the Action method to the contract when the form uses any.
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
