package sform

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// A snapshot of the form's values and the difference between two of them (ADR 0030). The library knows the field
// labels and item names, so it computes „Waga: Mała → Duża” ("Weight: Small → Large") itself, and the program does
// not compare the fields one by one.

// Snapshot holds the values of the controls of a form at one moment, by the name of the control. It can be
// stored as JSON and compared later; see Window.Snapshot and Window.Changes.
type Snapshot map[string]SnapshotField

// SnapshotField is one value: as the program has it, and as the user saw it.
type SnapshotField struct {
	Value string
	Text  string
}

// Change is one difference between two states of a form, in the words the user knows: the label of the control
// and its value before and after. For a text of many lines, a grid or a list of files, From and To hold only
// the lines that differ.
type Change struct {
	Field    string
	From, To string
}

// Snapshot returns the current values of the form's controls, also of those that are hidden now. It leaves out
// secret fields, grids with a Source (the form has only one page of them), trees and calendars. Of a file it
// keeps the name and the size, not the content.
func (w *Window) Snapshot() Snapshot { return w.bound().take(nil) }

// Changes returns what has changed in the form since the snapshot, in the order of the form file.
func (w *Window) Changes(since Snapshot) []Change { return w.bound().changes(since, nil) }

func (w *Window) bound() *Runtime {
	if w.rt == nil {
		panic("sform: this Window does not belong to a form yet")
	}
	return w.rt
}

// said is the value of a control: a notation for comparison and a text for a human. false: this control is not
// compared.
func (rt *Runtime) said(n *Node) (SnapshotField, bool) {
	b, spec := rt.bound[n.Key], vocabulary[n.Kind]
	switch {
	case b == nil:
		return SnapshotField{}, false
	case spec.said != nil:
		return spec.said(rt, n, b)
	case !spec.control:
		return SnapshotField{}, false
	case b.check != nil:
		if *b.check {
			return SnapshotField{"true", rt.locale().msg("cell-yes")}, true
		}
		return SnapshotField{"", rt.locale().msg("cell-no")}, true
	}
	text, _ := rt.textProp(n, "value")
	value := text
	if b.text != nil {
		value = *b.text
	}
	if spec.title != nil && value != "" {
		text = spec.title(rt, n, value)
	}
	return SnapshotField{value, text}, true
}

// compared returns the controls to compare, in order: all of them or only those inside named parts of the form.
func (rt *Runtime) compared(parts []string) []*Node {
	if parts == nil {
		return rt.form.order
	}
	inside := map[string]bool{}
	var walk func(n *Node, in bool)
	walk = func(n *Node, in bool) {
		in = in || slices.Contains(parts, n.attrs["name"].Raw)
		if in {
			inside[n.Key] = true
		}
		for _, ch := range n.Children {
			walk(ch, in)
		}
	}
	walk(rt.form.Root, false)
	return slices.DeleteFunc(slices.Clone(rt.form.order), func(n *Node) bool { return !inside[n.Key] })
}

func (rt *Runtime) take(parts []string) Snapshot {
	out := Snapshot{}
	for _, n := range rt.compared(parts) {
		if v, ok := rt.said(n); ok {
			out[n.Key] = v
		}
	}
	return out
}

func (rt *Runtime) changes(since Snapshot, parts []string) []Change {
	var out []Change
	for _, n := range rt.compared(parts) {
		now, ok := rt.said(n)
		was := since[n.Key]
		if !ok || now.Value == was.Value {
			continue
		}
		field := n.attrs["name"].Raw
		for _, key := range []string{"caption"} {
			if text, ok := rt.textProp(n, key); ok && text != "" {
				field = text
				break
			}
		}
		from, to := differing(was.Text, now.Text)
		out = append(out, Change{field, from, to})
	}
	return out
}

// differing keeps of multi-line texts only the lines in which they differ. When only the order of the lines
// differs, they stay whole.
func differing(from, to string) (string, string) {
	if !strings.Contains(from+to, "\n") {
		return from, to
	}
	left := map[string]int{}
	for _, line := range strings.Split(from, "\n") {
		left[line]++
	}
	var gone, came []string
	for _, line := range strings.Split(to, "\n") {
		if left[line] > 0 {
			left[line]--
		} else {
			came = append(came, line)
		}
	}
	// Of repeated lines, the last ones disappear.
	lines := strings.Split(from, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if left[lines[i]] > 0 {
			left[lines[i]]--
			gone = append(gone, lines[i])
		}
	}
	slices.Reverse(gone)
	if gone == nil && came == nil {
		return from, to
	}
	return strings.Join(gone, "\n"), strings.Join(came, "\n")
}

// saidLabels is a value made of items, in this order.
func saidLabels(values []string, items []Item) SnapshotField {
	var labels []string
	for _, v := range values {
		label := v
		for _, it := range items {
			if it.Value == v && it.Caption != "" {
				label = it.Caption
			}
		}
		labels = append(labels, label)
	}
	return SnapshotField{strings.Join(values, "\n"), strings.Join(labels, ", ")}
}

// plainField is the notation of a row field for comparison: it does not depend on the window's language.
func plainField(v reflect.Value) string {
	switch x := v.Interface().(type) {
	case Decimal:
		return x.String()
	case time.Time:
		if x.IsZero() {
			return ""
		}
		return x.Format("2006-01-02T15:04:05")
	}
	if text, ok := recordText(v); ok {
		return text
	}
	return fmt.Sprint(v.Interface())
}

// saidGrid: a grid row is one line of text, with the cells in order.
func saidGrid(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
	tb := b.ext.(gridBinding)
	if tb.hasSource() {
		return SnapshotField{}, false
	}
	var fields []string
	for _, col := range gridColumns(n) {
		fields = append(fields, col.attrs["field"].Raw)
	}
	if fields == nil {
		fields = rt.browse(n).fields
	}
	var values, texts []string
	rows := tb.rowsValue()
	for i := range rows.Len() {
		var value, text []string
		for _, f := range fields {
			value = append(value, plainField(rows.Index(i).FieldByName(f)))
			text = append(text, strings.Join(strings.Fields(rt.browseCell(n, i, f)), " "))
		}
		values, texts = append(values, fmt.Sprintf("%q", value)), append(texts, strings.Join(text, " · "))
	}
	return SnapshotField{strings.Join(values, "\n"), strings.Join(texts, "\n")}, true
}
