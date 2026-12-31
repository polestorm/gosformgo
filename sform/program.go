package sform

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// A program without a Go struct (ADR 0047): an interpreter, e.g. slogic, which has no type for each form. The window
// gets a struct assembled from the contract (like the preview), and the procedures the binding finds by name lead to
// one entry, Program.Handle. An event the program listens to gets, in a copy of the class tree, its own procedure
// name "~key~event", so the same path as in Go keeps working, and the call knows where it came from.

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
	// Element names the control the message is about, such as "Amount", or a cell of a grid, such as
	// "Lines.Price" (the row of the event, or the selected row): the message shows next to it and the cursor
	// goes there. Empty means a message for the window.
	Element string
}

func (e *UserError) Error() string { return e.Text }

// called: the name of the event procedure that a program without a struct listens to.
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

// programClass checks the form against the program and assembles the class: a copy of the tree with procedures of the
// listened events, the struct constructor and the binding that leads the procedures to Handle.
func programClass(p Program, form *Form) (*formClass, error) {
	name, c := form.Contract.FormName, form.Contract
	var problems []string
	problems = append(problems, needs(p, c)...)
	var fields []reflect.StructField
	rowTypes, records, finders := map[string]reflect.Type{}, map[string]reflect.Type{}, map[string]string{}
	given := map[string]bool{} // grids whose columns the program gives (ADR 0068)
	for _, f := range c.Fields {
		spec := vocabulary[f.Element]
		if f.Element == "lookup" {
			n := form.byKey[f.Name]
			finder := f.Name
			if src, ok := n.attrs["source"]; ok {
				finder = src.Raw
			}
			typ, more := lookupRecord(p, name, n, finder)
			problems = append(problems, more...)
			records[f.Name], finders[f.Name] = typ, finder
			fields = append(fields, reflect.StructField{Name: f.Name, Type: reflect.TypeFor[programLookup]()})
			continue
		}
		if f.Element == "grid" {
			for _, gc := range c.Grids {
				if gc.Name == f.Name && gc.Program {
					if _, ok := p.(GridProgram); !ok {
						problems = append(problems, fmt.Sprintf("<grid> %s: the program needs the methods Columns and Rows (sform.GridProgram)", f.Name))
					}
					typ, _ := columnRowType(nil)
					rowTypes[f.Name], given[f.Name] = typ, true
					continue
				}
				if gc.Name == f.Name && len(gc.Columns) == 0 {
					problems = append(problems, fmt.Sprintf(`<grid> %s: a grid of a program needs <column> elements, or columns="program" when the program gives them`, f.Name))
					continue
				}
				if gc.Name == f.Name {
					typ, more := gridRowType(p, name, f.Name, gc.Columns, func(field string) (reflect.Type, []string) {
						for _, col := range gridColumns(form.byKey[f.Name]) {
							if col.attrs["field"].Raw == field && len(col.Children) == 1 {
								ed := col.Children[0]
								return lookupRecord(p, name, ed, ed.finder)
							}
						}
						return nil, []string{"<grid> " + f.Name + ": no editor for the column " + field}
					})
					problems = append(problems, more...)
					rowTypes[f.Name] = typ
				}
			}
			fields = append(fields, reflect.StructField{Name: f.Name, Type: reflect.TypeFor[programGrid]()})
			continue
		}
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
	cl.create = func(*Create) (any, error) {
		v := reflect.New(typ)
		for grid, row := range rowTypes {
			t := v.Elem().FieldByName(grid).Addr().Interface().(*programGrid)
			t.all, t.name, t.program = reflect.New(reflect.SliceOf(row)).Elem(), grid, given[grid]
		}
		for field, rec := range records {
			l := v.Elem().FieldByName(field).Addr().Interface().(*programLookup)
			l.row, l.key = reflect.New(rec).Elem(), finders[field]
		}
		return v.Interface(), nil
	}
	cl.bind = func(target any, _ error) (*Runtime, error) {
		d := &programWindow{p: p, form: g, target: reflect.ValueOf(target)}
		rt, err := bindValue(g, reflect.ValueOf(target), d.find)
		if err != nil {
			return nil, err
		}
		d.rt, d.w = rt, &Window{rt: rt}
		rt.userChanged = d.changed
		rt.dropped = func() { d.handle(g.Contract.FormName, "destroy", nil, -1) }
		for grid := range rowTypes {
			reflect.ValueOf(target).Elem().FieldByName(grid).Addr().Interface().(*programGrid).d = d
		}
		for field := range records {
			reflect.ValueOf(target).Elem().FieldByName(field).Addr().Interface().(*programLookup).d = d
		}
		return rt, nil
	}
	return cl, nil
}

// elementName is the element name for the program: the name attribute, and for the root the form name.
func elementName(f *Form, n *Node) string {
	if n == f.Root {
		return f.Contract.FormName
	}
	if inRow(f, n) {
		return n.Key // a control in a column: the name belongs to the grid row, e.g. Lines.Product
	}
	if v, ok := n.attrs["name"]; ok {
		return v.Raw
	}
	return fmt.Sprintf("<%s> in line %d (give it a name)", n.Kind, n.Line)
}

// programWindow is one window of a program without a struct.
type programWindow struct {
	p        Program
	form     *Form
	rt       *Runtime
	w        *Window
	target   reflect.Value     // window struct (pointer)
	attached map[string]string // UserError messages at fields: they disappear when the user changes the field
}

// changed removes the UserError message from the field the user has just changed.
func (d *programWindow) changed(n *Node) {
	if text, ok := d.attached[n.Key]; ok {
		if b := d.rt.bound[n.Key]; b != nil && b.ctl.Error == text {
			b.ctl.Error = ""
		}
		delete(d.attached, n.Key)
	}
}

// find gives the binding the procedure with the given name: an event the program listens to, or standard actions.
// Other names from the file the program had to list in Listens, so nobody calls their procedures.
func (d *programWindow) find(name string) reflect.Value {
	if rest, ok := strings.CutPrefix(name, called); ok {
		key, event, _ := strings.Cut(rest, called)
		n := d.form.byKey[key]
		if n == nil {
			return reflect.Value{}
		}
		element := elementName(d.form, n)
		spec := vocabulary[n.Kind]
		if spec.rowScope && !slices.Contains(spec.plainEvents, "on"+event) || inRow(d.form, n) {
			return reflect.ValueOf(func(row int) {
				err := d.handle(element, event, d.rowArgs(n, row), row)
				if b := d.rt.bound[n.Key]; b != nil && event == "delete" && err == nil {
					t, _ := b.ext.(*programGrid)
					if t != nil {
						t.removeRow(row) // the program accepted the deletion; a refusal is an error from Handle
					}
				}
			})
		}
		return reflect.ValueOf(func() {
			args := Args{}
			if n == d.form.Root && event == "create" {
				args["arg"] = d.rt.arg
			}
			d.handle(element, event, args, -1)
		})
	}
	if name == actionMethod {
		return reflect.ValueOf(func(a Action) {
			element := ""
			if n := d.rt.form.byKey[d.rt.acting]; n != nil {
				element = elementName(d.rt.form, n)
			}
			d.handle(element, "action", Args{"action": string(a)}, -1)
		})
	}
	if v := d.supplied(name); v.IsValid() {
		return v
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

// handle calls the program. An error during an event breaks it off like a procedure error in Go: the page gets a
// message, the window stays. A UserError with an element stands at the control or the cell and breaks off nothing
// (saving a row with an error stays in editing). Outside an event (oncreate at opening) the window remembers the
// error, and the opening reports it. It returns the program's error or nil.
func (d *programWindow) handle(element, event string, args Args, row int) error {
	err := d.p.Handle(d.w, element, event, args)
	if err == nil {
		return nil
	}
	if u, ok := err.(*UserError); ok && u.Element != "" && d.attach(u, row) {
		return err
	}
	if !d.rt.inEvent {
		d.rt.failure = err
		return err
	}
	panic(userError(err.Error()))
}

// attach puts a message at a control or a grid cell; false when there is no such one.
func (d *programWindow) attach(u *UserError, row int) bool {
	if b := d.rt.bound[u.Element]; b != nil {
		// A program message (the library's checking will not remove it) until the user changes the field.
		b.ctl.Error = u.Text
		if d.attached == nil {
			d.attached = map[string]string{}
		}
		d.attached[u.Element] = u.Text
		b.ctl.SetFocus()
		return true
	}
	grid, column, ok := strings.Cut(u.Element, ".")
	b := d.rt.bound[grid]
	if !ok || b == nil {
		return false
	}
	t, ok := b.ext.(*programGrid)
	if !ok {
		return false
	}
	if column = t.field(column); column == "" {
		return false
	}
	if _, has := t.all.Type().Elem().FieldByName(column); !has {
		return false
	}
	if row < 0 {
		row = t.Selected
	}
	if row < 0 || row >= t.all.Len() {
		return false
	}
	// Like a library message: the next check of the cell removes it.
	key := fmt.Sprintf("%d.%s", row, column)
	if t.b.own == nil {
		t.b.own = map[string]string{}
	}
	t.b.own[key] = u.Text
	t.SetError(row, column, u.Text)
	b.ctl.SetFocus()
	return true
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
	if l, ok := ctl.Addr().Interface().(*programLookup); ok && attr == "value" {
		if !l.Chosen {
			return nil, nil
		}
		return programRow(l.row), nil
	}
	if el := vocabulary[n.Kind]; attr == "value" && el.getValue != nil {
		return el.getValue(w.rt.bound[n.Key]), nil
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
	if l, ok := ctl.Addr().Interface().(*programLookup); ok {
		if value == nil {
			l.clear()
			return nil
		}
		v := reflect.New(l.row.Type()).Elem()
		if err := assign(v, value, "value of "+element); err != nil {
			return err
		}
		l.pick(v)
		return nil
	}
	if el := vocabulary[n.Kind]; el.setValue != nil {
		return el.setValue(w.rt.bound[n.Key], n, value)
	}
	f, err := valueField(ctl, n)
	if err != nil {
		return err
	}
	empty := ctl.FieldByName("Empty")
	if err := assign(f, value, "value of "+element); err != nil {
		return err
	}
	if empty.IsValid() {
		empty.SetBool(value == nil)
	}
	// The value enters the field at once in the field's form (a number in its places): Get, rules and saving in the same
	// event see what the user will see (ADR 0067 point 6).
	if b := w.rt.bound[n.Key]; b != nil && b.fit != nil {
		b.fit(n)
	}
	return nil
}

// assign writes a value from the program into a Go field: nil zeroes the field, int and int64 fit an integer
// and Decimal; other types must agree.
func assign(f reflect.Value, value any, what string) error {
	if value == nil {
		f.SetZero()
		return nil
	}
	if f.Kind() == reflect.Pointer && emptiable(f.Type().Elem()) {
		p := reflect.New(f.Type().Elem())
		if err := assign(p.Elem(), value, what); err != nil {
			return err
		}
		f.Set(p)
		return nil
	}
	if r, ok := value.(Row); ok && isRecord(f.Type()) {
		v, err := fillRow(f.Type(), r, what, false)
		if err == nil {
			f.Set(v)
		}
		return err
	}
	v := reflect.ValueOf(value)
	switch {
	case f.Type() == decimalType && (v.Kind() == reflect.Int || v.Kind() == reflect.Int64):
		v = reflect.ValueOf(NewDecimal(v.Int(), 0))
	case (f.Kind() == reflect.Int || f.Kind() == reflect.Int64) && (v.Kind() == reflect.Int || v.Kind() == reflect.Int64):
		v = v.Convert(f.Type())
	}
	if v.Type() != f.Type() {
		return &Error{Code: CodeBadValue, Message: fmt.Sprintf("%s: a %s cannot hold %T", what, f.Type(), value)}
	}
	f.Set(v)
	return nil
}

// control finds a window control by name: the struct field and the tree element.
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

// valueField is the field with the control's value: Values of a list with several choices, Value or the note text.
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
