package sform

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Program bez struktury Go (ADR 0047): interpreter, np. slogic, który nie ma typu na każdy formularz. Okno
// dostaje strukturę złożoną z kontraktu (jak podgląd), a procedury, które wiązanie znajduje po nazwie, prowadzą
// do jednego wejścia Program.Handle. Zdarzenie, którego program słucha, dostaje w kopii drzewa klasy własną
// nazwę procedury „~klucz~zdarzenie”, więc dalej działa ta sama droga co w Go, a wywołanie wie, skąd przyszło.

// Program is a program without a Go struct for each form, such as an interpreter (ADR 0047). sform keeps the
// state of every window, as the fields of a struct do in a Go program; the program reads and changes it with
// Window.Get and Window.Set and learns about events through one entry, Handle.
type Program interface {
	// Listens lists the events of the form the program handles, as element and event pairs, given once when
	// the form is added. The element is the name of a control or the name of the form; the event is the
	// attribute without "on", such as "click", "change", "enter" or "create". Every event the form file names a
	// procedure for must be listed; the page sends only the events listed.
	Listens(form string) []Listen
	// Handle runs one event of the window w. Standard actions (type="save" and others) always come as the event
	// "action" with the action in args["action"]. An event of the form itself has the form's name as element.
	// A *UserError is shown to the user as it is; any other error is shown with its text. The window stays
	// open in both cases. The procedure may read and change any window with Get and Set; setting a value does
	// not run "change".
	Handle(w *Window, element, event string, args Args) error
}

// Listen names one event the program handles.
type Listen struct {
	Element, Event string
}

// Args are the named values of an event: "row" for an event of a row, "action" for a standard action, "arg"
// for the argument the form was opened with.
type Args map[string]any

// UserError is a message for the user, such as "A paid invoice cannot be deleted", shown as it is, without a
// code.
type UserError struct {
	Text string
}

func (e *UserError) Error() string { return e.Text }

// called: nazwa procedury zdarzenia, którego słucha program bez struktury.
const called = "~"

// AddProgram makes forms the forms of the application, all handled by p. Every opening of a form gets an
// instance of its own, as with Register. Everything is checked at once: an event the form names but p does
// not listen to, an event p listens to that the element does not have, and what such a program cannot supply
// yet (values in braces, sources of lists, grids, lookups, trees and calendars) are reported in a *BindError.
func (a *App) AddProgram(p Program, forms ...*Form) error {
	for _, form := range forms {
		cl, err := programClass(p, form)
		if err != nil {
			return err
		}
		shape, err := cl.bind(cl.create(nil))
		if err != nil {
			return err
		}
		if err := a.addClass(cl); err != nil {
			return err
		}
		if err := a.elementDialogs(cl.form, shape); err != nil {
			return err
		}
	}
	return nil
}

// programClass sprawdza formularz wobec programu i składa klasę: kopię drzewa z procedurami słuchanych zdarzeń,
// konstruktor struktury i wiązanie, które prowadzi procedury do Handle.
func programClass(p Program, form *Form) (*formClass, error) {
	name, c := form.Contract.FormName, form.Contract
	var problems []string
	for _, v := range c.Values {
		problems = append(problems, fmt.Sprintf("{%s}: values in braces are not supported for a Program yet (ADR 0047)", v.Name))
	}
	for _, s := range c.Sources {
		problems = append(problems, fmt.Sprintf("source %s: lists from the program are not supported for a Program yet (ADR 0047)", s))
	}
	var fields []reflect.StructField
	for _, f := range c.Fields {
		spec := vocabulary[f.Element]
		if spec.bindField != nil {
			problems = append(problems, fmt.Sprintf("<%s> %s is not supported for a Program yet (ADR 0047)", f.Element, f.Name))
			continue
		}
		fields = append(fields, reflect.StructField{Name: f.Name, Type: spec.goType})
	}
	g := form.clone()
	for _, l := range p.Listens(name) {
		n := g.Root
		if l.Element != name {
			n = g.byKey[l.Element]
		}
		if n == nil {
			problems = append(problems, fmt.Sprintf("listens to %s %s: the form has no element %s", l.Element, l.Event, l.Element))
			continue
		}
		if as, ok := specsOf(n.Kind)["on"+l.Event]; !ok || as.kind != kindEvent {
			problems = append(problems, fmt.Sprintf("listens to %s %s: <%s> has no event on%s", l.Element, l.Event, n.Kind, l.Event))
			continue
		}
		n.attrs["on"+l.Event] = Value{Raw: called + n.Key + called + l.Event}
	}
	optional := map[string]bool{}
	for _, h := range c.Handlers {
		optional[h.Name] = optional[h.Name] || h.Optional
	}
	for _, n := range g.order {
		specs := specsOf(n.Kind)
		for _, key := range slices.Sorted(func(yield func(string) bool) {
			for k := range n.attrs {
				if !yield(k) {
					return
				}
			}
		}) {
			v := n.attrs[key]
			if specs[key].kind != kindEvent || strings.HasPrefix(v.Raw, called) || optional[v.Raw] {
				continue
			}
			problems = append(problems, fmt.Sprintf("line %d: the form names %s for %s of %s: the program does not listen to %s %s",
				n.Line, v.Raw, key, elementName(g, n), elementName(g, n), strings.TrimPrefix(key, "on")))
		}
	}
	if len(problems) > 0 {
		return nil, &BindError{problems}
	}
	typ := reflect.StructOf(fields)
	cl := &formClass{name: name, form: g}
	cl.create = func(*Create) (any, error) { return reflect.New(typ).Interface(), nil }
	cl.bind = func(target any, _ error) (*Runtime, error) {
		d := &programWindow{p: p, form: g}
		rt, err := bindValue(g, reflect.ValueOf(target), d.find)
		if err != nil {
			return nil, err
		}
		d.rt, d.w = rt, &Window{rt: rt}
		return rt, nil
	}
	return cl, nil
}

// elementName to nazwa elementu dla programu: atrybut name, a dla korzenia nazwa formularza.
func elementName(f *Form, n *Node) string {
	if n == f.Root {
		return f.Contract.FormName
	}
	if v, ok := n.attrs["name"]; ok {
		return v.Raw
	}
	return fmt.Sprintf("<%s> in line %d (give it a name)", n.Kind, n.Line)
}

// programWindow to jedno okno programu bez struktury.
type programWindow struct {
	p    Program
	form *Form
	rt   *Runtime
	w    *Window
}

// find podaje wiązaniu procedurę o danej nazwie: zdarzenie, którego program słucha, albo czynności standardowe.
// Inne nazwy z pliku program musiał wymienić w Listens, więc ich procedury nikt nie woła.
func (d *programWindow) find(name string) reflect.Value {
	if rest, ok := strings.CutPrefix(name, called); ok {
		key, event, _ := strings.Cut(rest, called)
		n := d.form.byKey[key]
		if n == nil {
			return reflect.Value{}
		}
		element := elementName(d.form, n)
		spec := vocabulary[n.Kind]
		if spec.rowScope && !slices.Contains(spec.plainEvents, "on"+event) {
			return reflect.ValueOf(func(row int) { d.handle(element, event, Args{"row": row}) })
		}
		return reflect.ValueOf(func() {
			args := Args{}
			if n == d.form.Root && event == "create" {
				args["arg"] = d.rt.arg
			}
			d.handle(element, event, args)
		})
	}
	if name == actionMethod {
		return reflect.ValueOf(func(a Action) {
			element := ""
			if n := d.rt.form.byKey[d.rt.acting]; n != nil {
				element = elementName(d.rt.form, n)
			}
			d.handle(element, "action", Args{"action": string(a)})
		})
	}
	for _, h := range d.form.Contract.Handlers {
		if h.Name == name && !h.Optional {
			if h.Row {
				return reflect.ValueOf(func(int) {})
			}
			return reflect.ValueOf(func() {})
		}
	}
	return reflect.Value{}
}

// handle woła program. Błąd w trakcie zdarzenia przerywa je jak błąd procedury w Go: strona dostaje komunikat,
// okno zostaje. Poza zdarzeniem (oncreate przy otwarciu) błąd zapamiętuje okno, a otwarcie go zgłasza.
func (d *programWindow) handle(element, event string, args Args) {
	err := d.p.Handle(d.w, element, event, args)
	if err == nil {
		return
	}
	if !d.rt.inEvent {
		d.rt.failure = err
		return
	}
	panic(userError(err.Error()))
}

// Get returns an attribute of the named control as it is now. The attribute "value" is the control's value:
// a string, a Decimal (nil when a number is empty), a bool, a time.Time, an int64 or the []string of a list
// with several choices. Attributes that are true or false come as a bool, the rest as text in the notation
// of the form file. The error has a stable code.
func (w *Window) Get(element, attr string) (any, error) {
	ctl, n, err := w.control(element)
	if err != nil {
		return nil, err
	}
	if attr == "value" {
		f, err := valueField(ctl, n)
		if err != nil {
			return nil, err
		}
		if empty := ctl.FieldByName("Empty"); empty.IsValid() && empty.Bool() {
			return nil, nil
		}
		if f.Kind() == reflect.Int {
			return f.Int(), nil
		}
		return f.Interface(), nil
	}
	raw, ok := w.rt.bound[n.Key].ctl.Get(attr)
	if !ok {
		return nil, &Error{Code: CodeUnknownAttribute, Message: fmt.Sprintf("<%s> has no attribute %q", n.Kind, attr)}
	}
	if as := specsOf(n.Kind)[attr]; as.kind == kindBool || raw == "true" && (attr == "visible" || attr == "enabled" || attr == "readonly") {
		return raw == "true", nil
	}
	return raw, nil
}

// Set changes an attribute of the named control. The attribute "value" takes the types Get returns (an int
// for an int64 and a Decimal too); nil empties the control. Setting a value does not run the procedure of
// "change". Any other attribute must be one the form names in var, as for Control.Set. The error has a stable
// code.
func (w *Window) Set(element, attr string, value any) error {
	ctl, n, err := w.control(element)
	if err != nil {
		return err
	}
	if attr != "value" {
		return w.rt.bound[n.Key].ctl.Set(attr, value)
	}
	f, err := valueField(ctl, n)
	if err != nil {
		return err
	}
	empty := ctl.FieldByName("Empty")
	if value == nil {
		f.SetZero()
		if empty.IsValid() {
			empty.SetBool(true)
		}
		return nil
	}
	v := reflect.ValueOf(value)
	switch {
	case f.Type() == decimalType && (v.Kind() == reflect.Int || v.Kind() == reflect.Int64):
		v = reflect.ValueOf(NewDecimal(v.Int(), 0))
	case f.Kind() == reflect.Int && v.Kind() == reflect.Int64:
		v = v.Convert(f.Type())
	}
	if v.Type() != f.Type() {
		return &Error{Code: CodeBadValue, Message: fmt.Sprintf("value of %s: a %s cannot hold %T", element, f.Type(), value)}
	}
	f.Set(v)
	if empty.IsValid() {
		empty.SetBool(false)
	}
	return nil
}

// control znajduje kontrolkę okna po nazwie: pole struktury i element drzewa.
func (w *Window) control(element string) (reflect.Value, *Node, error) {
	if w.rt == nil {
		return reflect.Value{}, nil, &Error{Code: CodeNotVariable, Message: "the window is not open"}
	}
	n, b := w.rt.form.byKey[element], w.rt.bound[element]
	if n == nil || b == nil || !w.rt.value.IsValid() {
		return reflect.Value{}, nil, &Error{Code: CodeBadReference, Message: fmt.Sprintf("the form %s has no control %s", w.rt.form.Contract.FormName, element)}
	}
	return w.rt.value.Elem().FieldByName(element), n, nil
}

// valueField to pole z wartością kontrolki: Values listy z wieloma wyborami, Value albo tekst notatki.
func valueField(ctl reflect.Value, n *Node) (reflect.Value, error) {
	for _, name := range []string{"Values", "Value", "Text"} {
		if name == "Values" && n.attrs["multiple"].Raw != "true" {
			continue
		}
		if f := ctl.FieldByName(name); f.IsValid() {
			switch f.Interface().(type) {
			case string, bool, int, Decimal, time.Time, []string:
				return f, nil
			}
		}
	}
	return reflect.Value{}, &Error{Code: CodeUnknownAttribute, Message: fmt.Sprintf("<%s> %s has no value a program can read or set", n.Kind, n.Key)}
}

// Create makes a new window of the form named form without showing it, like TForm.Create in Delphi: the
// window gets its "create" event (with arg in args["arg"]) at once, the program may then set its values, and
// Show or ShowAndWait puts it on the screen, when its "show" event comes. arg reaches the program as it is.
func (w *Window) Create(form string, arg any) (*Window, error) {
	if w.rt == nil || w.rt.app == nil {
		return nil, &Error{Code: CodeBadReference, Message: "the window is not part of an App"}
	}
	cl := w.rt.app.classes[form]
	if cl == nil {
		return nil, &Error{Code: CodeBadReference, Message: "the application has no form " + form}
	}
	target, err := w.rt.app.instance(cl, w.rt.owner, arg)
	if err != nil {
		return nil, &UserError{Text: messageOf(err)}
	}
	return &Window{rt: target, from: w.rt}, nil
}

// Show puts a window made by Create on the screen in place of the window that made it, like Open; the
// procedure continues at once.
func (w *Window) Show() error {
	if w.from == nil {
		return &Error{Code: CodeBadReference, Message: "only a window made by Create can be shown"}
	}
	w.from.showInstead(w.rt)
	return nil
}

// ShowAndWait shows a window made by Create as a modal window and waits until it closes, like ShowModal. It
// returns the value given to CloseWithValue, the text of the result of the button that closed it, or nil for
// Close. When the window disappears without the user's decision (it expired or the program closed it), the
// error has the code CodeWindowGone. Call it only from an event of the window that made it.
func (w *Window) ShowAndWait() (any, error) {
	switch {
	case w.from == nil:
		return nil, &Error{Code: CodeBadReference, Message: "only a window made by Create can be shown"}
	case !w.from.inEvent:
		return nil, &Error{Code: CodeBadReference, Message: "ShowAndWait can be called only from an event of the window that made it"}
	case w.from == w.rt:
		return nil, &Error{Code: CodeBadReference, Message: "a window cannot wait for itself"}
	}
	r := w.from.wait(w.rt)
	if r.gone {
		return nil, &Error{Code: CodeWindowGone, Message: "the window " + w.rt.form.Contract.FormName + " closed without the user's decision"}
	}
	return r.value, nil
}

// CloseWithValue closes the window like Close; when it was shown with ShowAndWait, value is what ShowAndWait
// returns, of any type.
func (w *Window) CloseWithValue(value any) { w.closeWith(value) }

// Validate checks the fields of the window as before a button with type="save" (required fields, formats,
// limits): it marks what is wrong, moves the cursor to the first such field and reports whether all is well.
// Use it when the program saves from its code rather than a button.
func (w *Window) Validate() bool {
	if w.rt == nil {
		return false
	}
	return w.rt.complete(w.rt.render(), func(*Node) bool { return true })
}
