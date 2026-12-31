package sform

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
)

// Window data (ADR 0061): the values of the controls to a data document and back. The kind of value follows from
// the control's field: a record choice gives the record's fields, a grid, a tree and a calendar rows, a field with
// one value text or a list, and every other control its own fields, written in lower case like attributes.

// Data returns the values of the window's controls, and the values in braces and the lists its program
// supplies, as a data document. Empty values are left out. See ADR 0061.
func (w *Window) Data() *Data { return w.bound().saveData() }

// LoadData puts the values of a data document into the window's controls. A value the document leaves out
// keeps what the control has; a value given empty empties it. Values in braces and lists in the document are
// for a preview: a running program supplies its own, so they are skipped here. A name the form does not have,
// or a value that does not fit, gives an Errors with stable codes and the lines of the document; the values
// before the first problem are already set.
func (w *Window) LoadData(d *Data) error { return w.bound().loadData(d) }

// Data returns the values of the form as a data document, like Window.Data; for a form run without an App,
// such as a Preview.
func (rt *Runtime) Data() *Data { return rt.saveData() }

// rowsHolder is a grid, a tree or a calendar: rows in a slice.
type rowsHolder interface{ rowsValue() reflect.Value }

// plainNames are the fields from which a control's single value is taken (valueField); Empty is about an empty
// number.
var plainNames = map[string]bool{"Value": true, "Values": true, "Text": true, "Empty": true}

// plainControl: the control has only value fields, so its writing is text or a list, not fields.
func plainControl(ctl reflect.Value) bool {
	t := ctl.Type()
	any := false
	for i := range t.NumField() {
		f := t.Field(i)
		if _, ok := dataName(t, f); !ok {
			continue
		}
		if !plainNames[f.Name] {
			return false
		}
		any = true
	}
	return any
}

// dataValueField is the field of a single value: the same as for Window.Get, and when there is none (a choice list
// without multiple keeps the choice in Values), the first of the value fields.
func dataValueField(ctl reflect.Value, n *Node) (reflect.Value, bool) {
	if f, err := valueField(ctl, n); err == nil {
		return f, true
	}
	for _, name := range []string{"Values", "Value", "Text"} {
		if f := ctl.FieldByName(name); f.IsValid() {
			return f, true
		}
	}
	return reflect.Value{}, false
}

func (rt *Runtime) saveData() *Data {
	d := &Data{Form: rt.form.Contract.FormName, At: rt.locale().today()}
	if !rt.value.IsValid() {
		return d
	}
	for _, f := range rt.form.Contract.Fields {
		ctl := rt.value.Elem().FieldByName(f.Name)
		if !ctl.IsValid() || !ctl.CanAddr() {
			continue
		}
		if v, ok := controlData(ctl, rt.form.byKey[f.Name]); ok {
			v.Name = f.Name
			d.Values = append(d.Values, v)
		}
	}
	// Values in braces and lists: what the program supplies now.
	call := func(name string) (reflect.Value, bool) {
		if rt.method == nil {
			return reflect.Value{}, false
		}
		m := rt.method(name)
		if !m.IsValid() || m.Kind() != reflect.Func || m.Type().NumIn() != 0 || m.Type().NumOut() != 1 {
			return reflect.Value{}, false
		}
		return m.Call(nil)[0], true
	}
	for _, s := range rt.form.Contract.Values {
		if r, ok := call(s.Name); ok {
			text, _ := dataText(r)
			if r.Kind() == reflect.Bool && !r.Bool() {
				text = "false" // with braces false is a value, not an absence
			}
			d.Values = append(d.Values, DataValue{Name: s.Name, Text: text})
		}
	}
	for _, s := range rt.form.Contract.Sources {
		if r, ok := call(s); ok {
			if v, ok := encodeData(r); ok {
				v.Name = s
				d.Values = append(d.Values, v)
			}
		}
	}
	return d
}

// controlData writes the value of one control; false when it is empty.
func controlData(ctl reflect.Value, n *Node) (DataValue, bool) {
	switch b := ctl.Addr().Interface().(type) {
	case lookupBinding:
		row, ok := b.chosen()
		if !ok {
			return DataValue{}, false
		}
		v, _ := encodeData(row)
		return v, true
	case treeBinding:
		return treeData(b)
	case rowsHolder:
		v, ok := encodeData(b.rowsValue())
		if t, given := b.(*programGrid); given && t.program {
			renameFields(v.Rows, t.column)
		}
		return v, ok
	}
	if plainControl(ctl) {
		if empty := ctl.FieldByName("Empty"); empty.IsValid() && empty.Bool() {
			return DataValue{}, false
		}
		f, ok := dataValueField(ctl, n)
		if !ok {
			return DataValue{}, false
		}
		return encodeData(f)
	}
	return encodeData(ctl)
}

// treeData writes a tree: children inside the parent's row, without the parent field.
func treeData(t treeBinding) (DataValue, bool) {
	rows, st := t.rowsValue(), t.state()
	if rows.Len() == 0 {
		return DataValue{}, false
	}
	items := treeItems(t)
	parentName, _ := dataName(rows.Type().Elem(), rows.Type().Elem().Field(st.parent))
	var build func(i int) DataValue
	build = func(i int) DataValue {
		v, _ := encodeData(rows.Index(i))
		kept := v.Fields[:0]
		for _, f := range v.Fields {
			if f.Name != parentName {
				kept = append(kept, f)
			}
		}
		v.Fields = kept
		for _, k := range items[i].kids {
			v.Rows = append(v.Rows, build(k))
		}
		return v
	}
	out := DataValue{}
	for i, it := range items {
		if it.parent < 0 {
			out.Rows = append(out.Rows, build(i))
		}
	}
	return out, true
}

func (rt *Runtime) loadData(d *Data) error {
	var errs Errors
	c := rt.form.Contract
	if d.Form != "" && d.Form != c.FormName {
		errs = append(errs, &Error{Code: CodeDataName, Line: 1, Message: fmt.Sprintf("the data is for the form %s, not %s", d.Form, c.FormName)})
		return errs
	}
	program := map[string]bool{}
	for _, s := range c.Values {
		program[s.Name] = true
	}
	for _, s := range c.Sources {
		program[s] = true
	}
	for _, f := range c.Finders {
		if name := finderData(f); name != "" {
			program[name] = true
		}
	}
	fields := map[string]bool{}
	for _, f := range c.Fields {
		fields[f.Name] = true
	}
	for i := range d.Values {
		dv := &d.Values[i]
		switch {
		case fields[dv.Name]:
			ctl := rt.value.Elem().FieldByName(dv.Name)
			if !ctl.IsValid() || !ctl.CanAddr() {
				continue
			}
			if err := setControlData(dv, ctl, rt.form.byKey[dv.Name]); err != nil {
				errs = append(errs, err.(*Error))
			}
		case program[dv.Name]:
		default:
			errs = append(errs, &Error{Code: CodeDataName, Line: dv.Line, Message: fmt.Sprintf("the form %s has no value %q", c.FormName, dv.Name)})
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

// setControlData puts a value into a control.
func setControlData(dv *DataValue, ctl reflect.Value, n *Node) error {
	what := "the value " + dv.Name
	empty := dv.Text == "" && len(dv.Items) == 0 && len(dv.Fields) == 0 && len(dv.Rows) == 0 && dv.Bytes == nil
	switch b := ctl.Addr().Interface().(type) {
	case lookupBinding:
		if empty {
			b.clear()
			return nil
		}
		row := reflect.New(b.rowType()).Elem()
		if err := decodeData(dv, row, what); err != nil {
			return err
		}
		b.pick(row)
		return nil
	case treeBinding:
		return setTreeData(dv, b, what)
	case rowsHolder:
		if t, given := b.(*programGrid); given && t.program {
			named := *dv
			named.Rows = slices.Clone(dv.Rows)
			for i := range named.Rows {
				named.Rows[i].Fields = slices.Clone(named.Rows[i].Fields)
			}
			renameFields(named.Rows, func(name string) string {
				if f := t.field(name); f != "" {
					return f
				}
				return name // decodeData reports the unknown field
			})
			dv = &named
		}
		if err := decodeData(dv, b.rowsValue(), what); err != nil {
			return err
		}
		if s, ok := b.(interface{ selected() *int }); ok && *s.selected() >= b.rowsValue().Len() {
			*s.selected() = -1
		}
		return nil
	}
	if plainControl(ctl) {
		f, ok := dataValueField(ctl, n)
		if !ok {
			return &Error{Code: CodeDataValue, Line: dv.Line, Message: what + ": the control has no value"}
		}
		if err := decodeData(dv, f, what); err != nil {
			return err
		}
		if err := itemData(dv, n, what); err != nil {
			return err
		}
		if e := ctl.FieldByName("Empty"); e.IsValid() {
			e.SetBool(empty)
		}
		return nil
	}
	if empty {
		for i := range ctl.NumField() {
			if _, ok := dataName(ctl.Type(), ctl.Type().Field(i)); ok {
				ctl.Field(i).SetZero()
			}
		}
		return nil
	}
	return decodeData(dv, ctl, what)
}

// itemData checks the value of a control with items written in the form file: a value outside them is an error, as
// in the data schema (enumeration in DataSchema), and not the first item silently chosen by the browser.
// A list from a source (source) has no items in the file, so its values are checked by the program.
func itemData(dv *DataValue, n *Node, what string) error {
	items := staticItems(n)
	if len(items) == 0 {
		return nil
	}
	values := dv.Items
	if dv.Text != "" {
		values = append(values, dv.Text)
	}
	for _, v := range values {
		if !slices.ContainsFunc(items, func(it Item) bool { return it.Value == v }) {
			return &Error{Code: CodeDataValue, Line: dv.Line, Message: fmt.Sprintf("%s: %q is not an item of the form", what, v)}
		}
	}
	return nil
}

// setTreeData puts in a tree: rows in turn from the root, the parent from the nesting; a record without a key gets
// a number.
func setTreeData(dv *DataValue, t treeBinding, what string) error {
	rows, st := t.rowsValue(), t.state()
	rec := rows.Type().Elem()
	out := reflect.MakeSlice(rows.Type(), 0, len(dv.Rows))
	seq := 0
	var add func(r *DataValue, parent reflect.Value) error
	add = func(r *DataValue, parent reflect.Value) error {
		seq++
		row := reflect.New(rec).Elem()
		flat := *r
		flat.Rows = nil
		if err := decodeData(&flat, row, fmt.Sprintf("%s, row %d", what, seq)); err != nil {
			return err
		}
		key := row.Field(st.key)
		if key.IsZero() {
			if key.Kind() == reflect.String {
				key.SetString(strconv.Itoa(seq))
			} else {
				key.SetInt(int64(seq))
			}
		}
		if parent.IsValid() {
			row.Field(st.parent).Set(parent)
		}
		out = reflect.Append(out, row)
		for i := range r.Rows {
			if err := add(&r.Rows[i], key); err != nil {
				return err
			}
		}
		return nil
	}
	if len(dv.Items) > 0 || len(dv.Fields) > 0 {
		return &Error{Code: CodeDataValue, Line: dv.Line, Message: what + ": expected a list of <row>"}
	}
	for i := range dv.Rows {
		if err := add(&dv.Rows[i], reflect.Value{}); err != nil {
			return err
		}
	}
	rows.Set(out)
	if *t.selected() >= out.Len() {
		*t.selected() = -1
	}
	return nil
}

// finderData is the name of the lookup records in the data: the source, and without it Table.Column; a record
// choice without a source has no name, because its name is carried by the chosen record.
func finderData(f Finder) string {
	switch {
	case f.Name != "":
		return f.Name
	case f.Grid != "":
		return f.Grid + "." + f.Field
	}
	return ""
}

// renameFields gives the fields of rows other names: those of the program in a grid whose columns it gives (ADR 0068).
func renameFields(rows []DataValue, name func(string) string) {
	for i := range rows {
		for j := range rows[i].Fields {
			rows[i].Fields[j].Name = name(rows[i].Fields[j].Name)
		}
	}
}
