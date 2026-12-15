package sform

// Control is the state every named control and container has on the program side. An attribute written
// in braces in the form file is computed by the program on every refresh; the field is then ignored.
type Control struct {
	Visible  bool
	Enabled  bool
	ReadOnly bool
	Error    string // shown next to the control; empty means no error
}

// Panel is the program side of a named container.
type Panel struct {
	Control
}

// binding to wskaźniki do stanu jednej nazwanej kontrolki w strukturze programu.
type binding struct {
	ctl   *Control
	text  *string
	check *bool
	ext   any // to, co element trzyma dla siebie
}

// initText i initBool ustawiają wartość początkową z pliku formularza.
func initText(b *binding, n *Node, s staticState) { *b.text, _ = s.textProp(n, "value") }
func initBool(b *binding, n *Node, s staticState) { *b.check = s.boolProp(n, "value", false) }
