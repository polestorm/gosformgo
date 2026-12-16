package sform

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Migawka wartości formularza i różnica między dwiema (ADR 0030). Biblioteka zna etykiety pól i nazwy pozycji,
// więc „Waga: Mała → Duża” liczy sama, a program nie porównuje pól po kolei.

// Snapshot holds the values of the controls of a form at one moment, by the name of the control. It can be
// stored as JSON and compared later; see Window.Snapshot and Window.Changes.
type Snapshot map[string]SnapshotField

// SnapshotField is one value: as the program has it, and as the user saw it.
type SnapshotField struct {
	Value string
	Text  string
}

// Change is one difference between two states of a form, in the words the user knows: the label of the control
// and its value before and after. For a text of many lines, a table or a list of files, From and To hold only
// the lines that differ.
type Change struct {
	Field    string
	From, To string
}

// Snapshot returns the current values of the form's controls, also of those that are hidden now. It leaves out
// secret fields, tables with a Source (the form has only one page of them), trees and calendars. Of a file it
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

// said to wartość kontrolki: zapis do porównania i tekst dla człowieka. false: tej kontrolki się nie porównuje.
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

// compared zwraca kontrolki do porównania, po kolei: wszystkie albo tylko te wewnątrz nazwanych części formularza.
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
		for _, key := range []string{"label", "caption"} {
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

// differing zostawia z tekstów wielowierszowych tylko wiersze, którymi się różnią. Gdy różni je sama kolejność
// wierszy, zostają całe.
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
	// Z powtórzonych wierszy znikają ostatnie.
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

// saidLabels to wartość złożona z pozycji, w tej kolejności.
func saidLabels(values []string, items []Item) SnapshotField {
	var labels []string
	for _, v := range values {
		label := v
		for _, it := range items {
			if it.Value == v && it.Label != "" {
				label = it.Label
			}
		}
		labels = append(labels, label)
	}
	return SnapshotField{strings.Join(values, "\n"), strings.Join(labels, ", ")}
}

// plainField to zapis pola wiersza do porównania: nie zależy od języka okna.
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

// saidTable: wiersz tabeli to jeden wiersz tekstu, z komórkami po kolei.
func saidTable(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
	tb := b.ext.(tableBinding)
	if tb.hasSource() {
		return SnapshotField{}, false
	}
	var fields []string
	for _, col := range tableColumns(n) {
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
