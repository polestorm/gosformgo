package sform

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Editing in a grid (ADR 0012, stage 4c). A column points to a field of the row, and "editable" allows changing it.
// The editor follows from the field type or is a control written in the column. Two modes: "row" (one row at a time
// turns into fields) and "always" (fields all the time, like the items of a document).

// editState is the editing state of one grid.
type editState struct {
	editing int                   // row in editing ("row" mode), -1 when none
	pending int                   // row changed and not posted yet ("always" mode), -1 when none
	fresh   map[int]bool          // rows added and not posted yet
	backup  reflect.Value         // the row from before editing, for "Cancel"
	parked  map[int]reflect.Value // rows changed earlier that are also waiting, and their values from before the changes
	editors map[string]*Node
	ops     *editOps
}

// editOps are the operations the program calls through Grid methods and that need the form.
type editOps struct {
	insert func() int
	edit   func(row int)
	post   func() bool
	cancel func()
}

func (st *browseState) dropRow(i int) {
	st.look = cellLookup{}
	shift := func(v int) int {
		switch {
		case v == i:
			return -1
		case v > i:
			return v - 1
		}
		return v
	}
	st.editing, st.pending = shift(st.editing), shift(st.pending)
	parked := map[int]reflect.Value{}
	for row, was := range st.parked {
		if row != i {
			parked[shift(row)] = was
		}
	}
	st.parked = parked
	fresh := map[int]bool{}
	for row := range st.fresh {
		if row != i {
			fresh[shift(row)] = true
		}
	}
	st.fresh = fresh
	checked := map[int]bool{}
	for row := range st.checked {
		if row != i {
			checked[shift(row)] = true
		}
	}
	st.checked = checked
}

// Insert adds an empty row at the end, calls the form's onnewrow procedure and, in a grid edited row by
// row, starts editing it. It returns the index of the new row.
func (t *Grid[R]) Insert() int {
	if t.b.ops == nil {
		t.Rows = append(t.Rows, *new(R))
		return len(t.Rows) - 1
	}
	return t.b.ops.insert()
}

// Edit starts editing the row, after posting the row edited so far.
func (t *Grid[R]) Edit(row int) {
	if t.b.ops != nil {
		t.b.ops.edit(row)
	}
}

// Post ends the editing of the current row: required cells are checked and the form's onpost procedure is
// called. It returns false, and the row stays in editing, when the row has an error.
func (t *Grid[R]) Post() bool { return t.b.ops == nil || t.b.ops.post() }

// Cancel gives up the editing: the row returns to what it was, and a row that was never posted disappears.
// The form's oncancel procedure is called afterwards.
func (t *Grid[R]) Cancel() {
	if t.b.ops != nil {
		t.b.ops.cancel()
	}
}

// Editing returns the index of the row being edited, or -1.
func (t *Grid[R]) Editing() int { return t.b.editing }

// IsNew reports whether the row was inserted and has not been posted yet.
func (t *Grid[R]) IsNew(row int) bool { return t.b.fresh[row] }

func (t *Grid[R]) rowHasError(row int) bool {
	prefix := strconv.Itoa(row) + "."
	for key := range t.errors {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func (t *Grid[R]) clearRowErrors(row int) {
	prefix := strconv.Itoa(row) + "."
	for key := range t.errors {
		if strings.HasPrefix(key, prefix) {
			delete(t.errors, key)
		}
	}
}

func (t *Grid[R]) removeRow(i int) { t.Remove(i) }

func editAlways(grid *Node) bool { return grid.attrs["editing"].Raw == "always" }

// columnOf returns the field's column; nil when the form names no columns.
func columnOf(grid *Node, field string) *Node {
	for _, col := range gridColumns(grid) {
		if col.attrs["field"].Raw == field {
			return col
		}
	}
	return nil
}

// editorKinds: the editor that follows from the field type, when the column has no control of its own.
func inferEditor(t reflect.Type) string {
	t = valueType(t)
	switch {
	case t == decimalType:
		return "number"
	case t == timeType:
		return "date"
	case t.Kind() == reflect.String:
		return "edit"
	case t.Kind() == reflect.Bool:
		return "check"
	}
	return ""
}

// gridEditors returns the editors of the columns the form allows to change: row field → control.
func gridEditors(rt *Runtime, grid *Node) map[string]*Node {
	tb := rt.bound[grid.Key].ext.(gridBinding)
	st := tb.state()
	if st.editors != nil {
		return st.editors
	}
	st.editors = map[string]*Node{}
	rowType := tb.rowsValue().Type().Elem()
	for _, field := range gridFields(rt, grid) {
		col := columnOf(grid, field)
		f, ok := rowType.FieldByName(field)
		if !ok || f.Tag.Get("sform") == "key" {
			continue // the user does not change the record key
		}
		if col != nil && !columnAllows(grid, col, "editable") || col == nil && grid.attrs["editable"].Raw != "true" {
			continue
		}
		if col != nil && len(col.Children) == 1 {
			st.editors[field] = col.Children[0]
		} else if kind := inferEditor(f.Type); kind != "" {
			ed := &Node{Kind: kind, Key: grid.Key + "." + field, Line: grid.Line, attrs: map[string]Value{"name": {Raw: field}}}
			if col != nil {
				if v, ok := col.attrs["required"]; ok {
					ed.attrs["required"] = v // the only editor option that does not depend on its kind
				}
			}
			st.editors[field] = ed
		}
	}
	return st.editors
}

// cellLocked: this cell of this row may not be changed now (state from the program, computed for the row).
func (rt *Runtime) cellLocked(grid *Node, row int, field string) bool {
	st := rt.bound[grid.Key].ext.(gridBinding).state()
	was := st.at
	st.at = row
	defer func() { st.at = was }()
	if rt.boolProp(grid, "readonly", false) || !rt.boolProp(grid, "enabled", true) {
		return true
	}
	if col := columnOf(grid, field); col != nil && rt.boolProp(col, "readonly", false) {
		return true
	}
	ed := gridEditors(rt, grid)[field]
	return ed == nil || rt.boolProp(ed, "readonly", false) || !rt.boolProp(ed, "enabled", true)
}

func (s staticState) cellLocked(*Node, int, string) bool { return true }

// gridCall calls a row procedure; Row() points to that row inside it.
func gridCall(rt *Runtime, st *browseState, node *Node, key string, row int) {
	h, ok := node.attrs[key]
	if !ok {
		return
	}
	was := st.at
	st.at = row
	defer func() { st.at = was }()
	rt.method(h.Raw).Call([]reflect.Value{reflect.ValueOf(row)})
}

// gridEditor binds the editing operations of a grid to the form.
type gridEditor struct {
	rt *Runtime
	n  *Node
	tb gridBinding
	st *browseState
}

func editorOf(rt *Runtime, n *Node) gridEditor {
	tb := rt.bound[n.Key].ext.(gridBinding)
	return gridEditor{rt, n, tb, tb.state()}
}

func (e gridEditor) allowed(able string) bool {
	return e.n.attrs[able].Raw == "true" && !e.rt.boolProp(e.n, "readonly", false) && e.rt.boolProp(e.n, "enabled", true)
}

// current is the row waiting to be posted: in editing or changed.
func (e gridEditor) current() int {
	if e.st.editing >= 0 {
		return e.st.editing
	}
	if e.st.pending < 0 && len(e.st.parked) > 0 {
		row := slices.Min(slices.Collect(maps.Keys(e.st.parked)))
		e.st.pending, e.st.backup = row, e.st.parked[row]
		delete(e.st.parked, row)
	}
	return e.st.pending
}

// post posts all waiting rows; it stops at the first one with an error.
func (e gridEditor) post() bool {
	for e.postRow() {
		if e.current() < 0 {
			return true
		}
	}
	return false
}

// postRow posts one row: required fields, the onpost procedure, and then no error in the row.
func (e gridEditor) postRow() bool {
	row := e.current()
	if row < 0 || row >= e.tb.rowsValue().Len() {
		e.st.editing, e.st.pending = -1, -1
		return true
	}
	if !e.checkRow(row) {
		return false // the procedure gets a row that agrees with the form file
	}
	gridCall(e.rt, e.st, e.n, "onpost", row)
	if row >= e.tb.rowsValue().Len() {
		return true // the procedure removed the row
	}
	if e.tb.rowHasError(row) {
		return false
	}
	delete(e.st.fresh, row)
	e.st.editing, e.st.pending = -1, -1
	return true
}

// checkRow checks all cells of the row against the form file and sets the messages.
func (e gridEditor) checkRow(row int) bool {
	ok := true
	for field := range gridEditors(e.rt, e.n) {
		ok = e.checkCell(row, field, true) && ok
	}
	return ok
}

// checkCell checks one cell; a required field only when the row is posted. It does not touch the program's
// message.
func (e gridEditor) checkCell(row int, field string, committing bool) bool {
	was := e.st.at
	e.st.at = row
	defer func() { e.st.at = was }()
	ed, msg := gridEditors(e.rt, e.n)[field], ""
	if spec := vocabulary[ed.Kind]; !spec.boolValue && !e.rt.cellLocked(e.n, row, field) {
		switch value := e.rt.cellText(e.n, row, ed); {
		case strings.TrimSpace(value) != "":
			if spec.problem != nil {
				msg = spec.problem(e.rt, ed, value)
			}
		case committing && ed.attrs["required"].Raw == "true":
			msg = e.rt.locale().msg("required-cell")
		}
	}
	key := fmt.Sprintf("%d.%s", row, field)
	old := e.tb.cellError(row, field)
	if old == "" || old == e.st.own[key] {
		if e.st.own == nil {
			e.st.own = map[string]string{}
		}
		e.st.own[key] = msg
		e.tb.SetError(row, field, msg)
	}
	return msg == ""
}

// completeGrid: no row may stay in editing before the default button, and a grid with fields open
// all the time is part of the form, so all its rows are checked.
func completeGrid(rt *Runtime, n *Node, b *binding) bool {
	e := editorOf(rt, n)
	ok := e.current() < 0
	if editAlways(n) && e.allowed("editable") {
		for row := range e.tb.rowsValue().Len() {
			if !e.checkRow(row) {
				if ok {
					*e.tb.selected() = row
				}
				ok = false
			}
		}
	}
	return ok
}

func (e gridEditor) cancel() { e.cancelRow(e.current()) }

// undoable: the row has something to undo, that is it is new or waiting to be posted.
func (st *browseState) undoable(row int) bool {
	return row >= 0 && (st.fresh[row] || row == st.editing || row == st.pending || st.isParked(row))
}

func (st *browseState) isParked(row int) bool {
	_, ok := st.parked[row]
	return ok
}

// cancelRow undoes a row: a new one disappears, a changed one returns to its values from before the changes.
func (e gridEditor) cancelRow(row int) {
	if !e.st.undoable(row) || row >= e.tb.rowsValue().Len() {
		return
	}
	if was, ok := e.st.parked[row]; ok {
		delete(e.st.parked, row)
		if was.IsValid() && !e.st.fresh[row] {
			e.tb.rowsValue().Index(row).Set(was)
		}
	} else if row == e.current() {
		e.st.editing, e.st.pending = -1, -1
		if e.st.backup.IsValid() && !e.st.fresh[row] {
			e.tb.rowsValue().Index(row).Set(e.st.backup)
		}
		e.st.backup = reflect.Value{}
	}
	e.tb.clearRowErrors(row)
	if e.st.fresh[row] {
		e.tb.removeRow(row)
	}
	if e.rt.force != nil { // nil until the first event comes from the page
		e.rt.force[e.n.Key] = true // the page still shows what the user typed
	}
	callOn(e.rt, e.n, "oncancel")
}

// changing remembers the row from before the first change, when the fields are open all the time.
func (e gridEditor) changing(row int, before reflect.Value) {
	if !editAlways(e.n) || e.st.pending == row {
		return
	}
	if was, ok := e.st.parked[row]; ok {
		before = was
		delete(e.st.parked, row)
	}
	if e.st.pending >= 0 { // the previous row is still waiting, e.g. with an empty required field
		if e.st.parked == nil {
			e.st.parked = map[int]reflect.Value{}
		}
		e.st.parked[e.st.pending] = e.st.backup
	}
	e.st.pending, e.st.backup = row, before
}

// copyRow returns a copy of the row.
func (e gridEditor) copyRow(row int) reflect.Value {
	v := reflect.New(e.tb.rowsValue().Type().Elem()).Elem()
	v.Set(e.tb.rowsValue().Index(row))
	return v
}

func (e gridEditor) edit(row int) {
	if row < 0 || row >= e.tb.rowsValue().Len() || editAlways(e.n) ||
		e.rt.boolProp(e.n, "readonly", false) || !e.rt.boolProp(e.n, "enabled", true) || len(gridEditors(e.rt, e.n)) == 0 {
		return
	}
	if e.st.editing == row || !e.post() {
		return
	}
	e.st.editing = row
	e.st.backup = e.copyRow(row)
	*e.tb.selected() = row
}

func (e gridEditor) insert() int {
	if !e.post() {
		return -1
	}
	rows := e.tb.rowsValue()
	rows.Set(reflect.Append(rows, reflect.Zero(rows.Type().Elem())))
	row := rows.Len() - 1
	if e.st.fresh == nil {
		e.st.fresh = map[int]bool{}
	}
	e.st.fresh[row] = true
	*e.tb.selected() = row
	e.st.backup = reflect.Value{}
	if editAlways(e.n) {
		e.st.pending = row
	} else {
		e.st.editing = row
	}
	gridCall(e.rt, e.st, e.n, "onnewrow", row)
	return row
}

// remove deletes a row at the user's request: with an ondelete procedure the program decides (it calls Remove or not).
func (e gridEditor) remove(row int) {
	if e.st.fresh[row] {
		e.cancelRow(row)
		return // a row that was never posted disappears without asking the program
	}
	// The deleted row does not have to be valid. With fields open all the time an error in another row does not
	// hold back the deletion either: that row keeps waiting for a fix.
	if e.st.editing == row {
		e.cancel()
	} else if row != e.current() && !e.post() && !editAlways(e.n) {
		return
	}
	if !e.rt.confirmed(e.n, "confirmdelete") {
		return
	}
	if _, ok := e.n.attrs["ondelete"]; ok {
		gridCall(e.rt, e.st, e.n, "ondelete", row)
		return
	}
	e.tb.removeRow(row)
}

// attachGrid gives Grid methods access to the form.
func attachGrid(rt *Runtime, n *Node, b *binding) {
	e := editorOf(rt, n)
	e.st.ops = &editOps{insert: e.insert, edit: e.edit, post: e.post, cancel: e.cancel}
}

// editEvent accepts editing events from the page; it returns false when this is not such an event.
func editEvent(rt *Runtime, n *Node, verb, rest string) bool {
	e := editorOf(rt, n)
	row, valid := eventIndex(rest, e.tb.rowsValue().Len())
	switch verb {
	case "edit":
		if valid && n.attrs["editable"].Raw == "true" || valid && len(gridEditors(rt, n)) > 0 {
			e.edit(row)
		}
	case "post":
		e.post()
	case "cancel":
		if valid && editAlways(n) {
			e.cancelRow(row)
		} else {
			e.cancel()
		}
	case "insert":
		if e.allowed("insertable") {
			e.insert()
		}
	case "delete":
		if valid && e.allowed("deletable") {
			e.remove(row)
		}
	default:
		return false
	}
	return true
}

// afterGrid runs after the change procedures, before a click on a form button: the row the
// user left is posted. It returns false when the row has an error; the button then does not work.
func afterGrid(rt *Runtime, n *Node, b *binding, click bool) bool {
	e := editorOf(rt, n)
	row := e.current()
	if row < 0 || (!click && *e.tb.selected() == row) {
		return true
	}
	if e.post() {
		return true
	}
	*e.tb.selected() = e.current() // the row with an error stays selected
	rt.force[n.Key] = true
	return false
}

// acceptCells accepts cell values from the page; it returns the changes, one per changed row.
func acceptCells(rt *Runtime, n *Node, tb gridBinding, values map[string]any, seen *snapshot) []change {
	st := tb.state()
	rows := tb.rowsValue()
	editors := gridEditors(rt, n)
	always := editAlways(n)
	var changed []change
	for i := range rows.Len() {
		if !always && i != st.editing {
			continue
		}
		rowChanged := false
		before := editorOf(rt, n).copyRow(i)
		for name, cell := range editors {
			raw, sent := values[fmt.Sprintf("%s.%d.%s", n.Key, i, name)]
			if !sent || !seen.editable[cell.Key] || rt.cellLocked(n, i, name) {
				continue
			}
			f := rows.Index(i).FieldByName(name)
			switch val := raw.(type) {
			case bool:
				if f.Kind() == reflect.Bool && f.Bool() != val {
					f.SetBool(val)
					rowChanged = true
				}
			case string:
				if codec := vocabulary[cell.Kind].cell; codec != nil {
					loc := rt.locale()
					was := showCell(codec, f, cell, loc)
					if was == val {
						continue
					}
					if !readCell(codec, reflect.New(f.Type()).Elem(), val, cell, loc) {
						// The cell returns to the program's value; the message says why.
						if codec.bad != "" {
							tb.SetError(i, name, loc.msg(codec.bad))
						}
						rt.force[n.Key] = true
						continue
					}
					if codec.bad != "" && tb.cellError(i, name) == loc.msg(codec.bad) {
						tb.SetError(i, name, "")
					}
					readCell(codec, f, val, cell, loc)
					now := showCell(codec, f, cell, loc)
					if !rt.leaving {
						editorOf(rt, n).checkCell(i, name, false)
					}
					if now != was {
						rowChanged = true
					}
					if now != val {
						rt.force[n.Key] = true // the page shows the user's notation, the program accepted another one
					}
					continue
				}
				if f.Kind() != reflect.String || rt.cellText(n, i, cell) == val {
					continue
				}
				if tidy := vocabulary[cell.Kind].tidy; tidy != nil {
					val = tidy(cell, val)
					rt.force[n.Key] = true // the field shows the program's notation
				}
				if valid := vocabulary[cell.Kind].valid; valid != nil && !valid(rt, cell, val) {
					continue
				}
				rowChanged = rowChanged || f.String() != val
				f.SetString(val)
				if !rt.leaving {
					editorOf(rt, n).checkCell(i, name, false)
				}
			}
		}
		if rowChanged {
			editorOf(rt, n).changing(i, before)
			// An earlier procedure may have removed the row before its event's turn comes.
			changed = append(changed, change{n: n, row: i, alive: func() bool { return i < tb.rowsValue().Len() }})
			// The page knows the new value of the cell, but not what follows from it: sums, the look of the row and its
			// icons.
			rt.force[n.Key] = true
		}
	}
	return changed
}
