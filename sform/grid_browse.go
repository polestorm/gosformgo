package sform

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Tabela przeglądowa (ADR 0012, etap 4a): wiersze ze źródła, kolumny wybrane przez formularz, wskazanie,
// akcje na wierszu, strony i sortowanie. Dzieli element <grid> i typ Grid[R] z tabelą edytowalną.

// SortKey is one key of a grid's order: a field of the row and the direction.
type SortKey struct {
	Field string
	Desc  bool
}

// Query is what a grid asks its Source for: one page of rows in the given order. Limit 0 means all rows.
type Query struct {
	Offset int
	Limit  int
	Sort   []SortKey
	// Filters are the conditions of the grid, one for a field at most; a source applies all of them.
	Filters []Filter
}

// browseState to stan przeglądania jednej tabeli, niezależny od typu wiersza.
type browseState struct {
	pageSize int
	page     int // od 1
	sort     []SortKey
	total    int
	loaded   bool   // strona ze źródła jest aktualna
	err      string // błąd źródła
	at       int    // wiersz, którego dotyczy rysowana albo wykonywana akcja; -1 poza nią
	key      int    // numer pola wiersza ze znacznikiem `sform:"key"`, -1 gdy brak

	editState
	own     map[string]string // komunikaty biblioteki w komórkach; inny tekst błędu należy do programu
	checked map[int]bool      // wiersze zaznaczone przez użytkownika (multiselect)
	look    cellLookup        // lista podpowiedzi otwarta w komórce (lookup.go)

	// Układ ustawiony przez użytkownika (grid_layout.go).
	order  []string
	hidden map[string]bool
	width  map[string]int

	filters    []Filter
	filterOp   map[string]FilterOp  // pole: rodzaj warunku wybrany przez użytkownika, także bez wartości
	filterErr  map[string]string    // pole: komunikat o wartości, której nie dało się odczytać
	filterText map[string][2]string // pole: to, co wtedy wpisał użytkownik
}

// Row returns the row an action is being drawn or carried out for; outside of that it is the selected row.
// A value such as {CanSend}, used by an <action>, reads it to answer for each row separately.
func (t *Grid[R]) Row() *R {
	if t.b.at >= 0 && t.b.at < len(t.Rows) {
		return &t.Rows[t.b.at]
	}
	return t.Current()
}

// Refresh tells the grid that the rows of its Source have changed: the page is fetched again.
func (t *Grid[R]) Refresh() { t.b.loaded = false }

// SetSort orders the grid by one field of the row and goes back to the first page.
func (t *Grid[R]) SetSort(field string, desc bool) {
	t.b.sort, t.b.page, t.b.loaded = []SortKey{{field, desc}}, 1, false
}

// Sorting returns the order of the grid.
func (t *Grid[R]) Sorting() []SortKey { return slices.Clone(t.b.sort) }

// GoTo shows the given page, counted from 1.
func (t *Grid[R]) GoTo(page int) { t.b.page, t.b.loaded = max(page, 1), false }

// Page returns the number of the page shown, counted from 1.
func (t *Grid[R]) Page() int { return max(t.b.page, 1) }

// Total returns the number of rows in all pages.
func (t *Grid[R]) Total() int {
	if t.Source == nil {
		return len(t.Rows)
	}
	return t.b.total
}

func (t *Grid[R]) state() *browseState { return &t.b }

// load pobiera stronę ze źródła; false znaczy, że tabela nie ma źródła i pokazuje Rows.
func (t *Grid[R]) load(q Query) bool {
	if t.Source == nil {
		return false
	}
	var selected any
	if cur := t.Current(); cur != nil && t.b.key >= 0 {
		selected = reflect.ValueOf(cur).Elem().Field(t.b.key).Interface()
	}
	rows, total, err := t.Source(q)
	t.Rows, t.b.total, t.b.err, t.Selected, t.errors = rows, total, "", -1, nil
	t.b.checked = nil // numery wierszy dotyczyły poprzedniej strony
	if err != nil {
		t.Rows, t.b.total, t.b.err = nil, 0, err.Error()
		return true
	}
	// Wskazanie wraca na ten sam rekord, jeśli jest na pobranej stronie.
	for i := range rows {
		if selected != nil && reflect.ValueOf(&rows[i]).Elem().Field(t.b.key).Interface() == selected {
			t.Selected = i
		}
	}
	return true
}

var stringerType = reflect.TypeFor[fmt.Stringer]()

// showable mówi, czy tabela umie pokazać pole tego typu, i czy to liczba (wyrównanie do prawej).
func showable(t reflect.Type) (ok, num bool) {
	t = valueType(t) // komórka, która bywa pusta, pokazuje się jak jej wartość
	switch {
	case t == decimalType:
		return true, true
	case t == timeType:
		return true, false
	case t.Implements(stringerType):
		return true, false
	case t.Kind() == reflect.Struct:
		i := taggedField(t, "text")
		return i >= 0 && t.Field(i).Type.Kind() == reflect.String, false
	}
	switch t.Kind() {
	case reflect.String, reflect.Bool:
		return true, false
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return true, true
	}
	return false, false
}

// showField zamienia wartość pola wiersza na tekst komórki.
func showField(v reflect.Value, loc locale) string {
	v, ok := filled(v)
	if !ok {
		return ""
	}
	switch x := v.Interface().(type) {
	case Decimal:
		return loc.number(x.String())
	case time.Time:
		return loc.date(x)
	}
	if text, ok := recordText(v); ok {
		return text
	}
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		if v.Bool() {
			return loc.msg("cell-yes")
		}
		return loc.msg("cell-no")
	case reflect.Float32, reflect.Float64:
		return loc.number(strconv.FormatFloat(v.Float(), 'f', -1, 64))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	}
	return ""
}

// compareField porządkuje dwie wartości tego samego pola. Teksty porównuje bez wielkości liter, ale bez
// znajomości alfabetu języka (ADR 0012 pkt 15).
func compareField(a, b reflect.Value) int {
	a, okA := filled(a)
	b, okB := filled(b)
	switch {
	case !okA || !okB:
		return cmp.Compare(btoi(!okA), btoi(!okB)) // pusta komórka po wypełnionych
	}
	switch x := a.Interface().(type) {
	case Decimal:
		return x.Cmp(b.Interface().(Decimal))
	case time.Time:
		return x.Compare(b.Interface().(time.Time))
	}
	if x, ok := recordText(a); ok {
		y, _ := recordText(b)
		return strings.Compare(x, y)
	}
	switch a.Kind() {
	case reflect.String:
		if c := strings.Compare(strings.ToLower(a.String()), strings.ToLower(b.String())); c != 0 {
			return c
		}
		return strings.Compare(a.String(), b.String())
	case reflect.Bool:
		return cmp.Compare(btoi(a.Bool()), btoi(b.Bool()))
	case reflect.Float32, reflect.Float64:
		return cmp.Compare(a.Float(), b.Float())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return cmp.Compare(a.Int(), b.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return cmp.Compare(a.Uint(), b.Uint())
	}
	return 0
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// isBrowse: tabela przeglądowa nie ma kolumn albo ma kolumny wskazujące pola źródła.
func isBrowse(n *Node) bool {
	cols := gridColumns(n)
	return len(cols) == 0 || cols[0].attrs["field"].Raw != ""
}

func gridColumns(n *Node) []*Node { return childrenOf(n, "column") }
func gridActions(n *Node) []*Node { return childrenOf(n, "action") }

func childrenOf(n *Node, kind string) []*Node {
	var out []*Node
	for _, ch := range n.Children {
		if ch.Kind == kind {
			out = append(out, ch)
		}
	}
	return out
}

// columnSortable: możliwość z tabeli jest domyślna dla kolumn, kolumna może ją wyłączyć.
func columnSortable(grid, col *Node) bool { return columnAllows(grid, col, "sortable") }

// columnAllows: możliwość (sortable, filterable…) z tabeli jest domyślna dla kolumn, kolumna może ją wyłączyć.
func columnAllows(grid, col *Node, able string) bool {
	if v, ok := col.attrs[able]; ok {
		return v.Raw == "true"
	}
	return grid.attrs[able].Raw == "true"
}

// browseInfo to wszystko, co rysowanie musi wiedzieć o stanie tabeli przeglądowej.
type browseInfo struct {
	fields []string        // kolumny źródła, gdy formularz nie wymienia żadnej
	num    map[string]bool // pola liczbowe
	rows   []int           // numery wierszy (w Rows) do pokazania, po kolei
	first  int             // numer pierwszego pokazanego wiersza wśród wszystkich, od 1
	page   int
	pages  int
	total  int
	sort   []SortKey
	err    string
	kind   map[string]string // rodzaj pola dla filtra
	filter func(field string) filterCell
	active int // liczba warunków filtra
	order  []string
	hidden map[string]bool
	width  map[string]int

	editors map[string]*Node // pole → edytor, dla kolumn, które wolno zmieniać
	editing int
	undo    func(row int) bool // wiersz jest nowy albo zmieniony i można go cofnąć
	checked map[int]bool
	summary map[string]string // pole → tekst w wierszu podsumowania
}

// Podgląd bez programu: nagłówki z pliku, bez wierszy.
func (s staticState) browse(grid *Node) browseInfo {
	// Podgląd zna tylko edytory wpisane w kolumny; te z typu pola pojawiają się dopiero z programem.
	editors := map[string]*Node{}
	for _, col := range gridColumns(grid) {
		if len(col.Children) == 1 && columnAllows(grid, col, "editable") {
			editors[col.attrs["field"].Raw] = col.Children[0]
		}
	}
	return browseInfo{page: 1, pages: 1, sort: fileSort(grid), editing: -1, editors: editors,
		filter: func(string) filterCell { return filterCell{kind: kindOfText, op: FilterContains} }}
}
func (s staticState) browseCell(*Node, int, string) string             { return "" }
func (s staticState) actionState(*Node, *Node, int) (visible, on bool) { return true, true }

// fileSort to porządek początkowy z pliku: kolumny z sorted, w kolejności zapisu.
func fileSort(grid *Node) []SortKey {
	var keys []SortKey
	for _, col := range gridColumns(grid) {
		if dir := col.attrs["sorted"].Raw; dir != "" {
			keys = append(keys, SortKey{col.attrs["field"].Raw, dir == "desc"})
		}
	}
	return keys
}

func (rt *Runtime) browse(grid *Node) browseInfo {
	tb := rt.bound[grid.Key].ext.(gridBinding)
	st := tb.state()
	st.page = max(st.page, 1)
	info := browseInfo{num: map[string]bool{}, kind: map[string]string{}, active: len(st.filters)}
	info.order, info.hidden, info.width = st.order, st.hidden, st.width
	info.editors, info.editing, info.undo, info.checked = gridEditors(rt, grid), st.editing, st.undoable, st.checked
	info.filter = func(field string) filterCell {
		return filterCellOf(st, info.kind[field], field, columnOf(grid, field), rt.locale())
	}
	rowType := tb.rowsValue().Type().Elem()
	for i := range rowType.NumField() {
		f := rowType.Field(i)
		if ok, num := showable(f.Type); ok && f.IsExported() {
			info.fields = append(info.fields, f.Name)
			info.num[f.Name] = num
			info.kind[f.Name] = fieldKind(f.Type)
		}
	}

	if !st.loaded && st.editing < 0 { // strona nie zmienia się pod wierszem w edycji
		q := Query{Limit: st.pageSize, Offset: (st.page - 1) * st.pageSize, Sort: slices.Clone(st.sort), Filters: slices.Clone(st.filters)}
		if tb.load(q) && st.pageSize > 0 && tb.rowsValue().Len() == 0 && st.total > 0 {
			// Strona za ostatnią (wiersze ubyły): pokaż ostatnią, która istnieje.
			st.page = (st.total + st.pageSize - 1) / st.pageSize
			q.Offset = (st.page - 1) * st.pageSize
			tb.load(q)
		}
		st.loaded = true
	}
	rows := tb.rowsValue()
	for i := range rows.Len() {
		info.rows = append(info.rows, i)
	}
	if tb.hasSource() {
		info.total, info.first = st.total, (st.page-1)*st.pageSize+1
		info.summary = sourceSummary(rt, grid, tb.totals())
	} else {
		// Wiersze w pamięci: tabela sama porządkuje i dzieli na strony; Rows zostaje nietknięte.
		value := rt.shownValues(grid, rows)
		if len(st.filters) > 0 {
			info.rows = slices.DeleteFunc(info.rows, func(i int) bool {
				for _, f := range st.filters {
					if v := value(f.Field, i); v.IsValid() && !matches(v, f) {
						return true
					}
				}
				return false
			})
		}
		if len(st.sort) > 0 {
			slices.SortStableFunc(info.rows, func(a, b int) int {
				for _, k := range st.sort {
					c := compareField(value(k.Field, a), value(k.Field, b))
					if k.Desc {
						c = -c
					}
					if c != 0 {
						return c
					}
				}
				return 0
			})
		}
		info.total, info.first = len(info.rows), 1
		info.summary = summarize(rt, grid, rows, info.rows)
		if st.pageSize > 0 {
			st.page = min(st.page, max((info.total+st.pageSize-1)/st.pageSize, 1))
			from := (st.page - 1) * st.pageSize
			info.rows, info.first = info.rows[from:min(from+st.pageSize, info.total)], from+1
		}
	}
	if e := st.editing; e >= 0 && e < rows.Len() && !slices.Contains(info.rows, e) {
		info.rows = append(info.rows, e) // wiersz w edycji jest widoczny także wtedy, gdy filtr albo strona by go schowały
	}
	info.page, info.pages, info.sort, info.err = st.page, 1, st.sort, st.err
	if st.pageSize > 0 {
		info.pages = max((info.total+st.pageSize-1)/st.pageSize, 1)
	}
	return info
}

// shownValues daje wartość pola do filtra i porządku. Kolumna z listą szuka i porządkuje według etykiet, czyli
// tego, co widać; etykiety liczy się raz na wiersz, bo pozycje może podawać program.
func (rt *Runtime) shownValues(grid *Node, rows reflect.Value) func(field string, row int) reflect.Value {
	labels := map[string][]reflect.Value{}
	return func(field string, row int) reflect.Value {
		v := rows.Index(row).FieldByName(field)
		col := columnOf(grid, field)
		if !v.IsValid() || v.Kind() != reflect.String || col == nil || len(col.Children) != 1 || vocabulary[col.Children[0].Kind].title == nil {
			return v
		}
		if labels[field] == nil {
			labels[field] = make([]reflect.Value, rows.Len())
		}
		if l := labels[field][row]; l.IsValid() {
			return l
		}
		labels[field][row] = reflect.ValueOf(rt.browseCell(grid, row, field))
		return labels[field][row]
	}
}

func (rt *Runtime) browseCell(grid *Node, row int, field string) string {
	tb := rt.bound[grid.Key].ext.(gridBinding)
	rows, st := tb.rowsValue(), tb.state()
	was := st.at
	st.at = row // pozycje listy mogą zależeć od wiersza
	defer func() { st.at = was }()
	return rt.columnText(columnOf(grid, field), rows.Index(row).FieldByName(field))
}

// columnText zamienia wartość na tekst według rodzaju kolumny: liczba ma tyle miejsc po przecinku, ile mówi
// kolumna, kolumna type="date" pokazuje sam dzień, a pozycja listy swoją etykietę.
func (rt *Runtime) columnText(col *Node, v reflect.Value) string {
	v, ok := filled(v)
	if !ok {
		return ""
	}
	if col != nil && showsNumber(col) && fieldKind(v.Type()) == kindOfNumber {
		return showNumber(asDecimal(v), col, rt.locale()) // kolumna bez type z format albo decimals
	}
	if col != nil && len(col.Children) == 1 {
		ed := col.Children[0]
		if codec := vocabulary[ed.Kind].cell; codec != nil && codec.typ == decimalType && fieldKind(v.Type()) == kindOfNumber {
			return showNumber(asDecimal(v), ed, rt.locale())
		}
		if t, ok := v.Interface().(time.Time); ok && !t.IsZero() {
			return rt.locale().date(dayOf(t)) // edytor daty w kolumnie zna tylko dzień
		}
		if el := vocabulary[ed.Kind]; v.Kind() == reflect.String {
			switch {
			case el.title != nil:
				return el.title(rt, ed, v.String())
			case el.pretty != nil:
				return el.pretty(ed, v.String())
			}
		}
	}
	return showField(v, rt.locale())
}

// actionState liczy widoczność i dostępność akcji osobno dla wiersza: wartości w klamrach czytają Row().
func (rt *Runtime) actionState(grid, action *Node, row int) (visible, enabled bool) {
	st := rt.bound[grid.Key].ext.(gridBinding).state()
	st.at = row
	defer func() { st.at = -1 }()
	return rt.boolProp(action, "visible", true), rt.boolProp(action, "enabled", true)
}

// gridEvent przyjmuje zdarzenia tabeli przeglądowej: zmianę porządku i strony, otwarcie wiersza i akcję.
// Numer wiersza i nazwy przychodzą ze strony, więc każdą rzecz sprawdza się od nowa.
func gridEvent(rt *Runtime, n *Node, b *binding, arg string) {
	tb := b.ext.(gridBinding)
	st := tb.state()
	verb, rest, _ := strings.Cut(arg, ":")
	if cellLookupEvent(rt, n, tb, verb, rest) {
		return
	}
	st.look = cellLookup{}
	if editEvent(rt, n, verb, rest) {
		return
	}
	// Inne zdarzenie tabeli najpierw zatwierdza wiersz w edycji; wiersz z błędem je wstrzymuje.
	if editorOf(rt, n).current() >= 0 {
		if _, layout := map[string]bool{"width": true, "hide": true, "show": true, "move": true, "shift": true}[verb]; !layout && !editorOf(rt, n).post() {
			return
		}
	}
	rowOf := func(s string) (int, bool) {
		i, err := strconv.Atoi(s)
		return i, err == nil && i >= 0 && i < tb.rowsValue().Len()
	}
	callRow := func(attr *Node, key string, row int) { gridCall(rt, st, attr, key, row) }
	if layoutEvent(rt, n, st, verb, rest) {
		return
	}
	switch verb {
	case "filter":
		filterEvent(rt, n, tb, rest)
		if tb.hasSource() {
			*tb.selected() = -1
		}
	case "nofilter":
		st.filters, st.filterOp, st.filterErr, st.filterText, st.page, st.loaded = nil, nil, nil, nil, 1, false
	case "sort":
		for _, col := range gridColumns(n) {
			if col.attrs["field"].Raw != rest || !columnSortable(n, col) || !rt.boolProp(col, "visible", true) {
				continue
			}
			desc := len(st.sort) > 0 && st.sort[0].Field == rest && !st.sort[0].Desc
			st.sort, st.page, st.loaded = []SortKey{{rest, desc}}, 1, false
		}
		if len(gridColumns(n)) == 0 && n.attrs["sortable"].Raw == "true" && slices.Contains(rt.browse(n).fields, rest) {
			desc := len(st.sort) > 0 && st.sort[0].Field == rest && !st.sort[0].Desc
			st.sort, st.page, st.loaded = []SortKey{{rest, desc}}, 1, false
		}
	case "page":
		if p, err := strconv.Atoi(rest); err == nil && p >= 1 && p <= rt.browse(n).pages {
			st.page, st.loaded = p, false
			if tb.hasSource() {
				*tb.selected() = -1 // inna strona to inne wiersze
			}
		}
	case "open":
		if row, ok := rowOf(rest); ok {
			*tb.selected() = row
			callRow(n, "onopen", row)
		}
	case "action":
		name, at, _ := strings.Cut(rest, ":")
		row, ok := rowOf(at)
		for _, action := range gridActions(n) {
			if !ok || action.attrs["name"].Raw != name {
				continue
			}
			if visible, enabled := rt.actionState(n, action, row); visible && enabled {
				*tb.selected() = row
				callRow(action, "onclick", row)
			}
		}
	}
}

// renderBrowse rysuje tabelę przeglądową jako jedną jednostkę: nagłówki (z sortowaniem), wiersze z akcjami
// i pasek stron.
func renderBrowse(r *renderer, n *Node, c ctx) {
	st := r.st.(gridState)
	visible := r.st.boolProp(n, "visible", true)
	enabled := r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	info := st.browse(n)
	selected := st.selected(n)
	loc := r.st.loc()

	type column struct {
		field, label, class, order string
		cell                       string // klasa komórek: sf-num, sf-mark (tak/nie na środku), sf-date
		num, filter                bool
		resize, hide, move         bool
		editor                     *Node
		required                   bool
		summary                    string
	}
	var cols []column
	sortOf := func(field string) string {
		if len(info.sort) > 0 && info.sort[0].Field == field {
			if info.sort[0].Desc {
				return "descending"
			}
			return "ascending"
		}
		return ""
	}
	add := func(field, label, class string, able func(string) bool) {
		sortable := able("sortable")
		co := column{field: field, label: label, class: class, num: info.num[field], filter: able("filterable"),
			resize: able("resizable"), hide: able("hideable"), move: able("movable")}
		if able("editable") {
			co.editor = info.editors[field]
		}
		co.cell = cellClass(info.num[field], info.kind[field])
		co.class = strings.TrimSpace(class + " " + co.cell)
		if sortable {
			co.order = "none"
			if s := sortOf(field); s != "" {
				co.order = s
			}
		} else if s := sortOf(field); s != "" {
			co.order = s + " fixed" // posortowana na stałe: kierunek widać, ale nagłówek nie reaguje
		}
		cols = append(cols, co)
	}
	declared := gridColumns(n)
	for _, col := range declared {
		if !r.st.boolProp(col, "visible", true) {
			continue
		}
		field := col.attrs["field"].Raw
		label := r.text(col, "caption")
		if label == "" {
			label = field
		}
		add(field, label, strings.TrimSpace(r.sizing(col)), func(able string) bool { return columnAllows(n, col, able) })
		cols[len(cols)-1].required = r.lit(col, "required") == "true" && columnAllows(n, col, "editable")
		cols[len(cols)-1].summary = r.lit(col, "summary")
	}
	if len(declared) == 0 {
		for _, field := range info.fields {
			add(field, field, "", func(able string) bool { return n.attrs[able].Raw == "true" })
		}
	}
	actions := gridActions(n)

	// Układ użytkownika: kolejność, potem ukryte kolumny; lista kolumn pokazuje wszystkie.
	var fields []string
	byField := map[string]column{}
	labels, canHide, canMove := map[string]string{}, map[string]bool{}, map[string]bool{}
	for _, co := range cols {
		fields = append(fields, co.field)
		byField[co.field], labels[co.field], canHide[co.field], canMove[co.field] = co, co.label, co.hide, co.move
	}
	fields = arrange(info.order, fields)
	cols = cols[:0]
	for _, f := range fields {
		if co := byField[f]; !(co.hide && info.hidden[f]) {
			cols = append(cols, co)
		}
	}
	if len(cols) == 0 && len(fields) > 0 {
		cols = append(cols, byField[fields[0]])
	}
	menu := slices.ContainsFunc(fields, func(f string) bool { return canHide[f] || canMove[f] })
	// Edycja: co formularz dopuszcza i na co program teraz pozwala.
	open := enabled && !r.st.boolProp(n, "readonly", false)
	always := editAlways(n)
	editable := open && slices.ContainsFunc(cols, func(co column) bool { return co.editor != nil })
	insertable := open && n.attrs["insertable"].Raw == "true"
	deletable := open && n.attrs["deletable"].Raw == "true"
	multi := n.attrs["multiselect"].Raw == "true"
	rowTools := len(actions) > 0 || deletable || insertable || (editable && !always)
	enter := ""
	if _, ok := n.attrs["onopen"]; ok {
		enter = "open"
	} else if editable && !always {
		enter = "edit"
	}
	for _, co := range cols {
		if co.editor != nil {
			r.snap.editable[co.editor.Key] = c.shown && visible && editable
		}
	}

	wrapClass := "sf-grid-wrap sf-browse"
	if editable && !always {
		wrapClass += " sf-row-edit"
	}
	r.tag("div", a("class", wrapClass), a("data-sf-node", n.Key), a("data-sf-grid", n.Key),
		a("data-sf-selected", strconv.Itoa(selected)), opt("data-sf-enter", enter),
		on("data-sf-next", n.attrs["nextonenter"].Raw == "true"), on("data-sf-drag", enabled && n.attrs["dragselect"].Raw == "true"), on("hidden", !visible))
	if menu {
		r.tag("div", a("class", "sf-grid-tools"))
		renderColumnsMenu(r, n, fields, labels, canHide, canMove, info.hidden, enabled)
		r.b.WriteString("</div>\n")
	}
	r.scrollArea(n, func() {
		r.tag("table", a("class", "sf-grid"), a("id", r.id(n)))
		r.b.WriteString("\n")
		if caption := r.text(n, "caption"); caption != "" {
			r.tag("caption")
			r.esc(caption)
			r.end("caption")
		}
		r.b.WriteString("<thead><tr>")
		if multi {
			r.tag("th", a("scope", "col"), a("class", "sf-check-col"))
			r.tag("input", a("type", "checkbox"), a("data-sf-checkall", ""), a("aria-label", loc.msg("check-all")), on("disabled", !enabled))
			r.b.WriteString("</th>")
		}
		for _, co := range cols {
			order, fixed := strings.CutSuffix(co.order, " fixed")
			width := ""
			if w := info.width[co.field]; w > 0 && co.resize {
				width = strconv.Itoa(w)
			}
			if editable && !always && co.editor != nil {
				// Kolumna od początku ma miejsce na swój edytor.
				co.class = strings.TrimSpace(co.class + " sf-for-" + co.editor.Kind)
			}
			r.tag("th", a("scope", "col"), opt("class", co.class), opt("aria-sort", order), opt("data-sf-width", width),
				when(co.move, a("draggable", "true")), when(co.move, a("data-sf-move", co.field)))
			if co.order != "" && !fixed {
				r.tag("button", a("type", "button"), a("class", "sf-sort"), a("data-sf-sort", co.field), on("disabled", !enabled))
				r.esc(co.label)
				r.b.WriteString("</button>")
			} else {
				r.esc(co.label)
			}
			if co.required {
				r.b.WriteString(` <span class="sf-req" aria-hidden="true">*</span>`)
			}
			if co.resize {
				r.tag("span", a("class", "sf-resize"), a("data-sf-resize", co.field), a("aria-hidden", "true"))
				r.b.WriteString("</span>")
			}
			r.b.WriteString("</th>")
		}
		if rowTools {
			r.tag("th", a("scope", "col"), a("class", "sf-actions"))
			r.tag("span", a("class", "sf-hidden-text"))
			r.esc(loc.msg("actions"))
			r.b.WriteString("</span>")
			if insertable {
				rowIcon(r, r.id(n)+"-add", "insert", "add", loc.msg("add-row"), enabled) // nad ikonami wierszy
			}
			r.b.WriteString("</th>")
		}
		r.b.WriteString("</tr>")
		if slices.ContainsFunc(cols, func(co column) bool { return co.filter }) {
			// Wiersz filtrów: warunek pod nagłówkiem każdej kolumny, którą formularz pozwala filtrować.
			r.b.WriteString("\n<tr class=\"sf-filters\">")
			if multi {
				r.b.WriteString("<td></td>")
			}
			for _, co := range cols {
				r.tag("td")
				if co.filter {
					renderFilter(r, n, co.field, co.label, info.filter(co.field), enabled)
				}
				r.b.WriteString("</td>")
			}
			if rowTools {
				r.b.WriteString(`<td class="sf-actions"></td>`)
			}
			r.b.WriteString("</tr>")
		}
		r.b.WriteString("</thead>\n<tbody>\n")
		span := len(cols)
		if multi {
			span++
		}
		if rowTools {
			span++
		}
		switch {
		case info.err != "":
			r.tag("tr")
			r.tag("td", a("colspan", strconv.Itoa(span)), a("class", "sf-error"), a("role", "alert"))
			r.esc(info.err)
			r.b.WriteString("</td></tr>\n")
		case len(info.rows) == 0:
			r.tag("tr")
			r.tag("td", a("colspan", strconv.Itoa(span)), a("class", "sf-empty"))
			r.esc(loc.msg("no-rows"))
			r.b.WriteString("</td></tr>\n")
		}
		for at, i := range info.rows {
			class, tab := "", "-1"
			if i == selected {
				class = "sf-selected"
			}
			if i == selected || (at == 0 && !slices.Contains(info.rows, selected)) {
				tab = "0" // jeden wiersz na drodze klawisza Tab; po pozostałych chodzą strzałki
			}
			inEdit := editable && (always || i == info.editing)
			if inEdit {
				tab = "" // w wierszu są pola; Tab chodzi po nich
				if !always {
					class = strings.TrimSpace(class + " sf-editing")
				}
			}
			undo := inEdit && always && info.undo != nil && info.undo(i)
			if undo {
				class = strings.TrimSpace(class + " sf-pending")
			}
			r.tag("tr", a("data-sf-row", strconv.Itoa(i)), a("id", fmt.Sprintf("%s-row-%d", r.id(n), i)), opt("tabindex", tab), opt("class", class))
			if multi {
				r.tag("td", a("class", "sf-check-col"))
				r.tag("input", a("type", "checkbox"), a("data-sf-check", strconv.Itoa(i)), a("aria-label", loc.msg("check-row")),
					on("checked", info.checked[i]), on("disabled", !enabled))
				r.b.WriteString("</td>")
			}
			for _, co := range cols {
				if inEdit && co.editor != nil {
					locked := st.cellLocked(n, i, co.field)
					ct := control{
						n: co.editor, named: true, aria: co.label,
						id:      fmt.Sprintf("%s-%d-%s", r.id(n), i, co.field),
						key:     fmt.Sprintf("%s.%d.%s", n.Key, i, co.field),
						value:   st.cellText(n, i, co.editor),
						checked: st.cellBool(n, i, co.editor),
						enabled: true, readonly: locked,
						err: st.cellError(n, i, co.editor), grid: n, row: i,
					}
					edit := "sf-cell-edit"
					if co.cell == "sf-mark" {
						edit += " sf-mark" // pole zaznaczenia w edycji stoi tam, gdzie znaczek poza nią
					}
					r.tag("td", a("class", edit))
					if (!always || co.num) && co.editor.Kind != "check" {
						// Niewidoczny tekst komórki trzyma szerokość kolumny taką, jak poza edycją. Gdy pola są widoczne
						// stale, robi to tylko dla liczb: ucięta kwota wygląda jak inna kwota, a długi tekst rozpychałby tabelę.
						size := "sf-cell-size"
						if co.num {
							size += " sf-num"
						}
						r.tag("span", a("class", size), a("aria-hidden", "true"))
						r.esc(st.browseCell(n, i, co.field))
						r.b.WriteString("</span>")
					}
					vocabulary[co.editor.Kind].input(r, ct)
					if ct.err != "" {
						r.tag("div", a("class", "sf-error"), a("id", ct.id+"-err"), a("role", "alert"))
						r.esc(ct.err)
						r.end("div")
					}
					r.b.WriteString("</td>")
					continue
				}
				r.tag("td", opt("class", co.cell))
				if text := st.browseCell(n, i, co.field); info.kind[co.field] == kindOfBool {
					// Tak albo nie wygląda tak samo jak pole zaznaczenia w edycji; słowo zostaje dla czytnika ekranu.
					r.tag("span", a("class", "sf-bool"), on("data-sf-on", text == loc.msg("cell-yes")))
					r.tag("span", a("class", "sf-hidden-text"))
					r.esc(text)
					r.b.WriteString("</span></span>")
				} else {
					r.esc(text)
					if note, tone := gridDue(st, n, i, co.field); note != "" {
						r.b.WriteString(` <span class="sf-due sf-tone-` + tone + `">`)
						r.esc(note)
						r.b.WriteString("</span>")
					}
				}
				r.b.WriteString("</td>")
			}
			if rowTools {
				r.tag("td", a("class", "sf-actions"))
				button := func(attr, value, icon, text string, on2 bool) {
					r.tag("button", a("type", "button"), a("class", "sf-button"), a(attr, value), on("disabled", !enabled || !on2))
					r.icon(icon)
					r.esc(text)
					r.b.WriteString("</button>")
				}
				for _, action := range actions {
					if vis, on2 := st.actionState(n, action, i); vis {
						button("data-sf-action", action.attrs["name"].Raw, r.lit(action, "icon"), r.text(action, "caption"), on2)
					}
				}
				if editable || deletable {
					// Stałe miejsce na dwie ikony: przejście w edycję niczego nie przesuwa.
					r.tag("span", a("class", "sf-row-tools"))
					switch {
					case undo || inEdit && !always:
						rowIcon(r, fmt.Sprintf("%s-a%d", r.id(n), i), "post", "confirm", loc.msg("save-row"), enabled)
						rowIcon(r, fmt.Sprintf("%s-b%d", r.id(n), i), "undo", "cancel", loc.msg("cancel-row"), enabled)
					default:
						if editable && !always {
							rowIcon(r, fmt.Sprintf("%s-a%d", r.id(n), i), "edit", "edit", loc.msg("edit-row"), enabled)
						}
						if deletable {
							rowIcon(r, fmt.Sprintf("%s-b%d", r.id(n), i), "delete", "delete", loc.msg("delete-row"), enabled)
						}
					}
					r.end("span")
				}
				r.b.WriteString("</td>")
			}
			r.b.WriteString("</tr>\n")
		}
		r.b.WriteString("</tbody>\n")
		if slices.ContainsFunc(cols, func(co column) bool { return co.summary != "" }) {
			// Wiersz podsumowania: suma bez podpisu, pozostałe rodzaje z podpisem.
			r.b.WriteString("<tfoot><tr class=\"sf-summary\">")
			if multi {
				r.b.WriteString("<td></td>")
			}
			for _, co := range cols {
				r.tag("td", opt("class", co.cell), when(co.summary != "", a("aria-label", loc.msg("summary-"+co.summary)+": "+co.label)))
				if text := info.summary[co.field]; co.summary != "" && text != "" {
					if co.summary != "sum" {
						r.tag("span", a("class", "sf-summary-kind"))
						r.esc(loc.msg("summary-" + co.summary))
						r.b.WriteString("</span> ")
					}
					r.esc(text)
				}
				r.b.WriteString("</td>")
			}
			if rowTools {
				r.b.WriteString(`<td class="sf-actions"></td>`)
			}
			r.b.WriteString("</tr></tfoot>\n")
		}
		r.end("table")
	})
	if info.pages > 1 || info.active > 0 {
		r.tag("div", a("class", "sf-pager"))
		r.tag("span", a("class", "sf-pager-count"))
		if len(info.rows) > 0 {
			r.esc(fmt.Sprintf("%d–%d %s %d", info.first, info.first+len(info.rows)-1, loc.msg("of"), info.total))
		}
		r.b.WriteString("</span>")
		if info.active > 0 {
			r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-nofilter", ""), on("disabled", !enabled))
			r.icon("clear")
			r.esc(loc.msg("filter-clear"))
			r.b.WriteString("</button>")
		}
		if info.pages > 1 {
			r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-page", strconv.Itoa(info.page-1)),
				a("aria-label", loc.msg("prev-page")), on("disabled", !enabled || info.page <= 1))
			r.b.WriteString("‹</button>")
			r.tag("span", a("class", "sf-pager-page"))
			r.esc(fmt.Sprintf("%d / %d", info.page, info.pages))
			r.b.WriteString("</span>")
			r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-page", strconv.Itoa(info.page+1)),
				a("aria-label", loc.msg("next-page")), on("disabled", !enabled || info.page >= info.pages))
			r.b.WriteString("›</button>")
		}
		r.end("div")
	}
	r.end("div")
}

// rowIcon rysuje przycisk wiersza: samą ikonę, a nazwę niesie podpowiedź. Dwa miejsca na ikony mają stałe
// identyfikatory, dzięki czemu kursor zostaje na ikonie, gdy odpowiedź programu podmieni tabelę.
func rowIcon(r *renderer, id, verb, icon, name string, enabled bool) {
	r.tag("button", a("type", "button"), a("id", id), a("class", "sf-button sf-icon"), a("data-sf-"+verb, ""), a("title", name), a("aria-label", name), on("disabled", !enabled))
	r.icon(icon)
	r.b.WriteString("</button>")
}

// cellClass to klasa komórek kolumny według rodzaju wartości: liczby do prawej, tak/nie na środku (pod środkiem
// tytułu), daty z cyframi równej szerokości, żeby dni i miesiące stały w kolumnie jedne pod drugimi.
func cellClass(num bool, kind string) string {
	switch {
	case num:
		return "sf-num"
	case kind == kindOfBool:
		return "sf-mark"
	case kind == kindOfDate:
		return "sf-date"
	}
	return ""
}
