package sform

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Edycja w tabeli (ADR 0012, etap 4c). Kolumna wskazuje pole wiersza, a „editable” pozwala je zmieniać.
// Edytor wynika z typu pola albo jest kontrolką wpisaną w kolumnę. Dwa tryby: „row” (jeden wiersz naraz
// zamienia się w pola) i „always” (pola przez cały czas, jak pozycje dokumentu).

// editState to stan edycji jednej tabeli.
type editState struct {
	editing int                   // wiersz w edycji (tryb „row”), -1 gdy żaden
	pending int                   // wiersz zmieniony i jeszcze niezatwierdzony (tryb „always”), -1 gdy żaden
	fresh   map[int]bool          // wiersze dodane i jeszcze niezatwierdzone
	backup  reflect.Value         // wiersz sprzed edycji, do „Anuluj”
	parked  map[int]reflect.Value // wcześniej zmienione wiersze, które też czekają, i ich wartości sprzed zmian
	editors map[string]*Node
	ops     *editOps
}

// editOps to operacje, które program woła metodami Table, a które potrzebują formularza.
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

// Insert adds an empty row at the end, calls the form's onnewrow procedure and, in a table edited row by
// row, starts editing it. It returns the index of the new row.
func (t *Table[R]) Insert() int {
	if t.b.ops == nil {
		t.Rows = append(t.Rows, *new(R))
		return len(t.Rows) - 1
	}
	return t.b.ops.insert()
}

// Edit starts editing the row, after posting the row edited so far.
func (t *Table[R]) Edit(row int) {
	if t.b.ops != nil {
		t.b.ops.edit(row)
	}
}

// Post ends the editing of the current row: required cells are checked and the form's onpost procedure is
// called. It returns false, and the row stays in editing, when the row has an error.
func (t *Table[R]) Post() bool { return t.b.ops == nil || t.b.ops.post() }

// Cancel gives up the editing: the row returns to what it was, and a row that was never posted disappears.
// The form's oncancel procedure is called afterwards.
func (t *Table[R]) Cancel() {
	if t.b.ops != nil {
		t.b.ops.cancel()
	}
}

// Editing returns the index of the row being edited, or -1.
func (t *Table[R]) Editing() int { return t.b.editing }

// IsNew reports whether the row was inserted and has not been posted yet.
func (t *Table[R]) IsNew(row int) bool { return t.b.fresh[row] }

func (t *Table[R]) rowHasError(row int) bool {
	prefix := strconv.Itoa(row) + "."
	for key := range t.errors {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func (t *Table[R]) clearRowErrors(row int) {
	prefix := strconv.Itoa(row) + "."
	for key := range t.errors {
		if strings.HasPrefix(key, prefix) {
			delete(t.errors, key)
		}
	}
}

func (t *Table[R]) removeRow(i int) { t.Remove(i) }

func editAlways(table *Node) bool { return table.attrs["editing"].Raw == "always" }

// columnOf zwraca kolumnę pola; nil, gdy formularz nie wymienia kolumn.
func columnOf(table *Node, field string) *Node {
	for _, col := range tableColumns(table) {
		if col.attrs["field"].Raw == field {
			return col
		}
	}
	return nil
}

// editorKinds: edytor, który wynika z typu pola, gdy kolumna nie ma własnej kontrolki.
func inferEditor(t reflect.Type) string {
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

// tableEditors zwraca edytory kolumn, które formularz pozwala zmieniać: pole wiersza → kontrolka.
func tableEditors(rt *Runtime, table *Node) map[string]*Node {
	tb := rt.bound[table.Key].ext.(tableBinding)
	st := tb.state()
	if st.editors != nil {
		return st.editors
	}
	st.editors = map[string]*Node{}
	rowType := tb.rowsValue().Type().Elem()
	for _, field := range tableFields(rt, table) {
		col := columnOf(table, field)
		f, ok := rowType.FieldByName(field)
		if !ok || f.Tag.Get("sform") == "key" {
			continue // klucza rekordu użytkownik nie zmienia
		}
		if col != nil && !columnAllows(table, col, "editable") || col == nil && table.attrs["editable"].Raw != "true" {
			continue
		}
		if col != nil && len(col.Children) == 1 {
			st.editors[field] = col.Children[0]
		} else if kind := inferEditor(f.Type); kind != "" {
			ed := &Node{Kind: kind, Key: table.Key + "." + field, Line: table.Line, attrs: map[string]Value{"name": {Raw: field}}}
			if col != nil {
				if v, ok := col.attrs["required"]; ok {
					ed.attrs["required"] = v // jedyna opcja edytora, która nie zależy od jego rodzaju
				}
			}
			st.editors[field] = ed
		}
	}
	return st.editors
}

// cellLocked: tej komórki tego wiersza nie wolno teraz zmieniać (stan od programu, liczony dla wiersza).
func (rt *Runtime) cellLocked(table *Node, row int, field string) bool {
	st := rt.bound[table.Key].ext.(tableBinding).state()
	was := st.at
	st.at = row
	defer func() { st.at = was }()
	if rt.boolProp(table, "readonly", false) || !rt.boolProp(table, "enabled", true) {
		return true
	}
	if col := columnOf(table, field); col != nil && rt.boolProp(col, "readonly", false) {
		return true
	}
	ed := tableEditors(rt, table)[field]
	return ed == nil || rt.boolProp(ed, "readonly", false) || !rt.boolProp(ed, "enabled", true)
}

func (s staticState) cellLocked(*Node, int, string) bool { return true }

// tableCall woła procedurę wiersza; Row() wskazuje w niej ten wiersz.
func tableCall(rt *Runtime, st *browseState, node *Node, key string, row int) {
	h, ok := node.attrs[key]
	if !ok {
		return
	}
	was := st.at
	st.at = row
	defer func() { st.at = was }()
	rt.method(h.Raw).Call([]reflect.Value{reflect.ValueOf(row)})
}

// tableEditor wiąże operacje edycji tabeli z formularzem.
type tableEditor struct {
	rt *Runtime
	n  *Node
	tb tableBinding
	st *browseState
}

func editorOf(rt *Runtime, n *Node) tableEditor {
	tb := rt.bound[n.Key].ext.(tableBinding)
	return tableEditor{rt, n, tb, tb.state()}
}

func (e tableEditor) allowed(able string) bool {
	return e.n.attrs[able].Raw == "true" && !e.rt.boolProp(e.n, "readonly", false) && e.rt.boolProp(e.n, "enabled", true)
}

// current to wiersz, który czeka na zatwierdzenie: w edycji albo zmieniony.
func (e tableEditor) current() int {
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

// post zatwierdza wszystkie czekające wiersze; zatrzymuje się na pierwszym z błędem.
func (e tableEditor) post() bool {
	for e.postRow() {
		if e.current() < 0 {
			return true
		}
	}
	return false
}

// postRow zatwierdza jeden wiersz: pola wymagane, procedura onpost, a potem żaden błąd w wierszu.
func (e tableEditor) postRow() bool {
	row := e.current()
	if row < 0 || row >= e.tb.rowsValue().Len() {
		e.st.editing, e.st.pending = -1, -1
		return true
	}
	if !e.checkRow(row) {
		return false // procedura dostaje wiersz zgodny z plikiem formularza
	}
	tableCall(e.rt, e.st, e.n, "onpost", row)
	if row >= e.tb.rowsValue().Len() {
		return true // procedura usunęła wiersz
	}
	if e.tb.rowHasError(row) {
		return false
	}
	delete(e.st.fresh, row)
	e.st.editing, e.st.pending = -1, -1
	return true
}

// checkRow sprawdza wszystkie komórki wiersza według pliku formularza i ustawia komunikaty.
func (e tableEditor) checkRow(row int) bool {
	ok := true
	for field := range tableEditors(e.rt, e.n) {
		ok = e.checkCell(row, field, true) && ok
	}
	return ok
}

// checkCell sprawdza jedną komórkę; pole wymagane dopiero przy zatwierdzaniu wiersza. Komunikatu programu
// nie rusza.
func (e tableEditor) checkCell(row int, field string, committing bool) bool {
	was := e.st.at
	e.st.at = row
	defer func() { e.st.at = was }()
	ed, msg := tableEditors(e.rt, e.n)[field], ""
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

// completeTable: przed przyciskiem domyślnym nie może zostać wiersz w edycji, a tabela z polami otwartymi
// przez cały czas jest częścią formularza, więc sprawdza się wszystkie jej wiersze.
func completeTable(rt *Runtime, n *Node, b *binding) bool {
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

func (e tableEditor) cancel() { e.cancelRow(e.current()) }

// undoable: wiersz ma co cofnąć, czyli jest nowy albo czeka na zatwierdzenie.
func (st *browseState) undoable(row int) bool {
	return row >= 0 && (st.fresh[row] || row == st.editing || row == st.pending || st.isParked(row))
}

func (st *browseState) isParked(row int) bool {
	_, ok := st.parked[row]
	return ok
}

// cancelRow cofa wiersz: nowy znika, zmieniony wraca do wartości sprzed zmian.
func (e tableEditor) cancelRow(row int) {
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
	if e.rt.force != nil { // nil, zanim przyjdzie pierwsze zdarzenie ze strony
		e.rt.force[e.n.Key] = true // strona pokazuje jeszcze to, co wpisał użytkownik
	}
	if h, ok := e.n.attrs["oncancel"]; ok {
		e.rt.method(h.Raw).Call(nil)
	}
}

// changing zapamiętuje wiersz sprzed pierwszej zmiany, gdy pola są otwarte przez cały czas.
func (e tableEditor) changing(row int, before reflect.Value) {
	if !editAlways(e.n) || e.st.pending == row {
		return
	}
	if was, ok := e.st.parked[row]; ok {
		before = was
		delete(e.st.parked, row)
	}
	if e.st.pending >= 0 { // poprzedni wiersz dalej czeka, np. z pustym polem wymaganym
		if e.st.parked == nil {
			e.st.parked = map[int]reflect.Value{}
		}
		e.st.parked[e.st.pending] = e.st.backup
	}
	e.st.pending, e.st.backup = row, before
}

// copyRow zwraca kopię wiersza.
func (e tableEditor) copyRow(row int) reflect.Value {
	v := reflect.New(e.tb.rowsValue().Type().Elem()).Elem()
	v.Set(e.tb.rowsValue().Index(row))
	return v
}

func (e tableEditor) edit(row int) {
	if row < 0 || row >= e.tb.rowsValue().Len() || editAlways(e.n) || !e.allowed("editable") && len(tableEditors(e.rt, e.n)) == 0 {
		return
	}
	if e.rt.boolProp(e.n, "readonly", false) || !e.rt.boolProp(e.n, "enabled", true) || len(tableEditors(e.rt, e.n)) == 0 {
		return
	}
	if e.st.editing == row || !e.post() {
		return
	}
	e.st.editing = row
	e.st.backup = e.copyRow(row)
	*e.tb.selected() = row
}

func (e tableEditor) insert() int {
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
	tableCall(e.rt, e.st, e.n, "onnewrow", row)
	return row
}

// remove usuwa wiersz na prośbę użytkownika: z procedurą ondelete decyduje program (woła Remove albo nie).
func (e tableEditor) remove(row int) {
	if e.st.fresh[row] {
		e.cancelRow(row)
		return // niezatwierdzony wiersz znika bez pytania programu
	}
	// Usuwany wiersz nie musi być poprawny. Przy polach otwartych przez cały czas błąd w innym wierszu też
	// nie wstrzymuje usuwania: tamten wiersz dalej czeka na poprawkę.
	if e.st.editing == row {
		e.cancel()
	} else if row != e.current() && !e.post() && !editAlways(e.n) {
		return
	}
	if !e.rt.confirmed(e.n, "confirmdelete") {
		return
	}
	if _, ok := e.n.attrs["ondelete"]; ok {
		tableCall(e.rt, e.st, e.n, "ondelete", row)
		return
	}
	e.tb.removeRow(row)
}

// attachTable daje metodom Table dostęp do formularza.
func attachTable(rt *Runtime, n *Node, b *binding) {
	e := editorOf(rt, n)
	e.st.ops = &editOps{insert: e.insert, edit: e.edit, post: e.post, cancel: e.cancel}
}

// editEvent przyjmuje ze strony zdarzenia edycji; zwraca false, gdy to nie jest takie zdarzenie.
func editEvent(rt *Runtime, n *Node, verb, rest string) bool {
	e := editorOf(rt, n)
	row, err := strconv.Atoi(rest)
	valid := err == nil && row >= 0 && row < e.tb.rowsValue().Len()
	switch verb {
	case "edit":
		if valid && n.attrs["editable"].Raw == "true" || valid && len(tableEditors(rt, n)) > 0 {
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

// afterTable działa po procedurach zmian, przed kliknięciem przycisku formularza: wiersz, z którego
// użytkownik wyszedł, jest zatwierdzany. Zwraca false, gdy wiersz ma błąd; przycisk wtedy nie zadziała.
func afterTable(rt *Runtime, n *Node, b *binding, click bool) bool {
	e := editorOf(rt, n)
	row := e.current()
	if row < 0 || (!click && *e.tb.selected() == row) {
		return true
	}
	if e.post() {
		return true
	}
	*e.tb.selected() = e.current() // wiersz z błędem zostaje wskazany
	rt.force[n.Key] = true
	return false
}

// acceptCells przyjmuje wartości komórek ze strony; zwraca zmiany, po jednej na zmieniony wiersz.
func acceptCells(rt *Runtime, n *Node, tb tableBinding, values map[string]any, seen *snapshot) []change {
	st := tb.state()
	rows := tb.rowsValue()
	editors := tableEditors(rt, n)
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
					was := codec.show(f, cell, loc)
					if was == val {
						continue
					}
					v, ok := codec.read(val, cell, loc)
					if !ok {
						// Komórka wraca do wartości programu; komunikat mówi dlaczego.
						if codec.bad != "" {
							tb.SetError(i, name, loc.msg(codec.bad))
						}
						rt.force[n.Key] = true
						continue
					}
					if codec.bad != "" && tb.cellError(i, name) == loc.msg(codec.bad) {
						tb.SetError(i, name, "")
					}
					f.Set(v)
					now := codec.show(f, cell, loc)
					if !rt.leaving {
						editorOf(rt, n).checkCell(i, name, false)
					}
					if now != was {
						rowChanged = true
					}
					if now != val {
						rt.force[n.Key] = true // strona pokazuje zapis użytkownika, program przyjął inny
					}
					continue
				}
				if f.Kind() != reflect.String || rt.cellText(n, i, cell) == val {
					continue
				}
				if tidy := vocabulary[cell.Kind].tidy; tidy != nil {
					val = tidy(cell, val)
					rt.force[n.Key] = true // pole pokazuje zapis programu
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
			// Wcześniejsza procedura mogła usunąć wiersz, zanim przyjdzie kolej na jego zdarzenie.
			changed = append(changed, change{n: n, row: i, alive: func() bool { return i < tb.rowsValue().Len() }})
			// Strona zna nową wartość komórki, ale nie to, co z niej wynika: sumy, wygląd wiersza i jego ikony.
			rt.force[n.Key] = true
		}
	}
	return changed
}
