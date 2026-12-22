package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Element <lookup>: wybór jednego zapisu z dużej listy, której strona nie dostaje w całości (w Delphi
// TDBLookupComboBox). Użytkownik pisze, program szuka i oddaje kilkanaście zapisów, a strona pokazuje je
// w kolumnach zdefiniowanych w pliku.

//go:embed assets/lookup.css
var lookupCSS string

//go:embed assets/lookup.js
var lookupJS string

// lookupLimit to największa liczba zapisów pokazywanych naraz; resztę zawęża dalsze pisanie.
const lookupLimit = 20

// Lookup is the program side of <lookup>: one record chosen from a list too long to send to the page. R is
// the record, a struct with a field for every column of the element. Find returns the records that match
// what the user typed, best first; the page shows the first twenty.
type Lookup[R any] struct {
	Row    R                     // the chosen record; meaningful when Chosen is true
	Chosen bool                  // false: nothing is chosen
	Find   func(text string) []R // or the procedure named by the element's source
	Control

	st lookupState
}

// lookupState to stan listy podpowiedzi; należy do okna, nie do danych programu.
type lookupState struct {
	open  bool
	text  string        // co użytkownik wpisał
	found reflect.Value // []R z ostatniego szukania, najwyżej lookupLimit
	total int           // ile zapisów program znalazł, zanim lista je przycięła
}

// Set chooses a record.
func (l *Lookup[R]) Set(row R) { l.Row, l.Chosen, l.st = row, true, lookupState{} }

// Clear leaves the field with nothing chosen.
func (l *Lookup[R]) Clear() {
	var zero R
	l.Row, l.Chosen, l.st = zero, false, lookupState{}
}

func (l *Lookup[R]) control() *Control     { return &l.Control }
func (l *Lookup[R]) state() *lookupState   { return &l.st }
func (l *Lookup[R]) rowType() reflect.Type { return reflect.TypeFor[R]() }
func (l *Lookup[R]) chosen() (reflect.Value, bool) {
	return reflect.ValueOf(&l.Row).Elem(), l.Chosen
}
func (l *Lookup[R]) find(text string) reflect.Value {
	if l.Find == nil {
		return reflect.ValueOf([]R(nil))
	}
	return reflect.ValueOf(l.Find(text))
}
func (l *Lookup[R]) pick(row reflect.Value) { l.Set(row.Interface().(R)) }
func (l *Lookup[R]) clear()                 { l.Clear() }

// lookupBinding to to, co wiązanie musi wiedzieć o Lookup[R] bez znajomości R.
type lookupBinding interface {
	control() *Control
	state() *lookupState
	rowType() reflect.Type
	chosen() (reflect.Value, bool)
	find(text string) reflect.Value
	pick(row reflect.Value)
	clear()
	// Okno przeglądania (lookup_browse.go).
	registerBrowser(a *App, form *Form) error
	browser(rows reflect.Value, caption string, required bool, loc locale) any
	browsed(d any) (reflect.Value, bool)
}

func init() {
	register("lookup", &element{
		doc: "A field that finds a record by what the user types, such as a supplier by name or tax number.",
		docs: map[string]string{
			"source":      "The name of the program's search that finds the records.",
			"display":     "The field of the chosen record the field shows; the first column when not given.",
			"placeholder": "A sample of what to type, shown in the empty field.",
		},
		attrs: attrs(valueControl, map[string]attrSpec{"display": textLit, "placeholder": textRef, "source": textLit, "browse": enum("dialog")}),
		// Kolumny listy podpowiedzi są polami zapisu, jak kolumny tabeli; procedura zmiany nie dostaje wiersza.
		children: []string{"column"},
		flow:     true, control: true, leaf: true, rowScope: true, plainEvents: []string{"onchange"}, record: true,
		check: func(p *parser, n *Node) {
			listColumns(p, n)
			src, hasSource := n.attrs["source"]
			if hasSource && !nameRe.MatchString(src.Raw) {
				p.fail(n.Line, CodeBadValue, "source=%q: expected the name of a procedure such as FindCustomers", src.Raw)
			}
			// Kolumna siatki bez source też trafia do kontraktu, z pustą nazwą: findera poda program spoza Go
			// (slogic bierze go z klucza obcego), a programowi w Go brak zgłasza start (ADR 0013 pkt 10).
			if hasSource || p.scope != nil {
				f := finder{Finder{Name: src.Raw, Field: n.attrs["name"].Raw}, n.Line}
				if p.scope != nil {
					f.Grid = p.scope.grid
				}
				n.finder = finderKey(f.Finder)
				for _, col := range n.Children {
					f.Columns = append(f.Columns, col.attrs["field"].Raw)
				}
				if d, ok := n.attrs["display"]; ok {
					f.Columns = append(f.Columns, d.Raw)
				}
				p.finders = append(p.finders, f)
			}
			if p.scope != nil {
				// Edytor kolumny tabeli: zapis leży w polu wiersza i sam mówi, jak się nazywa (String).
				return
			}
			display, ok := n.attrs["display"]
			switch {
			case !ok && len(n.Children) == 0:
				p.fail(n.Line, CodeMissingAttribute, "<lookup> needs \"display\" (the field shown when a record is chosen) or <column> elements")
			case ok && !nameRe.MatchString(display.Raw):
				p.fail(n.Line, CodeBadValue, "display=%q: expected the name of a field of the record", display.Raw)
			}
		},
		bindField: bindLookup,
		preview:   previewLookupField,
		fieldType: func(c Contract, name string) string { return "sform.Lookup[" + c.FormName + name + "Row]" },
		event:     lookupEvent,
		dialogs:   lookupDialogs,
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			row, ok := b.ext.(lookupBinding).chosen()
			if !ok {
				return SnapshotField{}, true
			}
			// Zapis rozpoznajemy po wszystkich polach, które widział użytkownik, a nie po samej nazwie.
			fields := []string{lookupDisplay(n)}
			for _, col := range n.Children {
				fields = append(fields, col.attrs["field"].Raw)
			}
			var values []string
			for _, f := range fields {
				if v := row.FieldByName(f); v.IsValid() && v.CanInterface() {
					values = append(values, plainField(v))
				}
			}
			return SnapshotField{strings.Join(values, "\n"), lookupField(row, fields[0], rt.locale())}, true
		},
		empty: func(b *binding) bool { _, ok := b.ext.(lookupBinding).chosen(); return !ok },
		input: inputLookup, drawTextInput: textLookup,
		css: lookupCSS,
		js:  lookupJS,
	})
}

// listColumns: kolumna listy zapisów tylko pokazuje pole, więc nie ma możliwości kolumny tabeli.
func listColumns(p *parser, n *Node) {
	for _, col := range n.Children {
		for key := range col.attrs {
			if key != "field" && key != "caption" {
				p.fail(col.Line, CodeUnknownAttribute, "a <column> of <%s> has only \"field\" and \"label\", not %q", n.Kind, key)
			}
		}
	}
}

// lookupDisplay to pole pokazywane w polu po wyborze: z atrybutu display albo pierwsza kolumna.
func lookupDisplay(n *Node) string {
	if d, ok := n.attrs["display"]; ok {
		return d.Raw
	}
	return n.Children[0].attrs["field"].Raw
}

func bindLookup(field reflect.Value, name string, c Contract) (*binding, string) {
	var want []string
	for _, t := range c.Grids {
		if t.Name == name {
			for _, col := range t.Columns {
				want = append(want, col.Name)
			}
		}
	}
	missing := fmt.Sprintf("missing field: %s sform.Lookup[R], where the record struct R has the fields: %s (text, number, date or bool) and the field named by \"display\"",
		name, strings.Join(want, ", "))
	if !field.IsValid() || !field.CanAddr() {
		return nil, missing
	}
	lb, ok := field.Addr().Interface().(lookupBinding)
	if !ok || lb.rowType().Kind() != reflect.Struct {
		return nil, missing
	}
	for _, f := range want {
		if sf, ok := lb.rowType().FieldByName(f); !ok || !sf.IsExported() {
			return nil, missing
		} else if can, _ := showable(sf.Type); !can {
			return nil, missing
		}
	}
	return &binding{ctl: lb.control(), ext: lb}, ""
}

// lookupField oddaje pole zapisu jako tekst; pole, którego zapis nie ma, daje pusty tekst.
func lookupField(row reflect.Value, field string, loc locale) string {
	f := row.FieldByName(field)
	if !f.IsValid() || !f.CanInterface() {
		return ""
	}
	if can, _ := showable(f.Type()); !can {
		return ""
	}
	return showField(f, loc)
}

// theOne wskazuje zapis, o który jednoznacznie chodzi we wpisanym tekście: jedyny znaleziony albo jedyny,
// którego nazwa jest dokładnie taka; -1, gdy nie wiadomo który.
func theOne(text string, found reflect.Value, label func(row reflect.Value) string) int {
	text = strings.TrimSpace(text)
	if text == "" || found.Len() == 0 {
		return -1
	}
	if found.Len() == 1 {
		return 0
	}
	at := -1
	for i := range found.Len() {
		if strings.EqualFold(strings.TrimSpace(label(found.Index(i))), text) {
			if at >= 0 {
				return -1
			}
			at = i
		}
	}
	return at
}

// lookupEvent: find:<tekst> szuka, open: pokazuje listę bez zawężania, pick:<numer> wybiera, leave:<tekst>
// kończy pisanie (jednoznaczny tekst wybiera zapis), close: zamyka listę, clear: zostawia pole puste.
func lookupEvent(rt *Runtime, n *Node, b *binding, arg string) {
	lb := b.ext.(lookupBinding)
	st := lb.state()
	verb, rest, _ := strings.Cut(arg, ":")
	changed := func() {
		if h, ok := n.attrs["onchange"]; ok {
			rt.method(h.Raw).Call(nil)
		}
	}
	switch verb {
	case "find":
		if len(rest) > 200 {
			return
		}
		all := findRecords(rt, n, rest, lb.find)
		st.open, st.text, st.found, st.total = true, rest, limited(all), all.Len()
	case "open":
		text := ""
		if row, ok := lb.chosen(); ok {
			text = lookupField(row, lookupDisplay(n), rt.locale())
		}
		all := findRecords(rt, n, "", lb.find)
		st.open, st.text, st.found, st.total = true, text, limited(all), all.Len()
	case "leave":
		label := func(row reflect.Value) string { return lookupField(row, lookupDisplay(n), rt.locale()) }
		row, was := lb.chosen()
		*st = lookupState{}
		if len(rest) > 200 || was && label(row) == rest {
			break
		}
		found := limited(findRecords(rt, n, rest, lb.find))
		if i := theOne(rest, found, label); i >= 0 {
			lb.pick(found.Index(i))
			changed()
		}
	case "browse":
		browseRecords(rt, n, lb, rest, changed)
	case "pick":
		if rest == "all" && st.open && st.total > st.found.Len() {
			browseRecords(rt, n, lb, st.text, changed)
			break
		}
		i, err := strconv.Atoi(rest)
		if err != nil || !st.open || !st.found.IsValid() || i < 0 || i >= st.found.Len() {
			return // strona wybiera tylko spośród zapisów, które program jej pokazał
		}
		lb.pick(st.found.Index(i))
		changed()
	case "close":
		*st = lookupState{}
	case "clear":
		if _, was := lb.chosen(); was {
			lb.clear()
			changed()
		}
		*st = lookupState{}
	}
	rt.force[n.Key] = true
}

// findRecords szuka procedurą nazwaną w pliku, bez niej tym, co program podał w Find, a w kolumnie siatki bez
// source finderem podanym pod kluczem kolumny (program spoza Go, podgląd).
func findRecords(rt *Runtime, n *Node, text string, find func(string) reflect.Value) reflect.Value {
	if _, ok := n.attrs["source"]; !ok && find != nil {
		return find(text)
	}
	return rt.method(n.finder).Call([]reflect.Value{reflect.ValueOf(text)})[0]
}

// finderKey: nazwa procedury szukającej, a gdy plik jej nie podaje, klucz grid.pole.
func finderKey(f Finder) string {
	if f.Name != "" {
		return f.Name
	}
	return f.Grid + "." + f.Field
}

// limited przycina listę do tylu zapisów, ile strona pokazuje naraz.
func limited(rows reflect.Value) reflect.Value {
	if rows.Len() > lookupLimit {
		return rows.Slice(0, lookupLimit)
	}
	return rows
}

// recordType zwraca typ zapisu, który trzyma pole wymienione w kontrakcie; nil, gdy program takiego nie ma.
func recordType(target reflect.Value, f Finder) reflect.Type {
	name := f.Field
	if f.Grid != "" {
		name = f.Grid
	}
	field := target.FieldByName(name)
	if !field.IsValid() || !field.CanAddr() {
		return nil
	}
	switch b := field.Addr().Interface().(type) {
	case lookupBinding:
		return b.rowType()
	case gridBinding:
		row := b.rowsValue().Type().Elem()
		if row.Kind() != reflect.Struct {
			return nil
		}
		if sf, ok := row.FieldByName(f.Field); ok && sf.Type.Kind() == reflect.Struct {
			return sf.Type
		}
	}
	return nil
}

// cellLookup to lista podpowiedzi otwarta w komórce tabeli; naraz jest najwyżej jedna.
type cellLookup struct {
	row   int
	field string
	lookupState
}

// cellLookupEvent przyjmuje zdarzenia pola wyboru zapisu w komórce: look-<co>:<wiersz>.<pole>:<reszta>.
// Zwraca false, gdy to nie jest takie zdarzenie.
func cellLookupEvent(rt *Runtime, n *Node, tb gridBinding, verb, rest string) bool {
	verb, ok := strings.CutPrefix(verb, "look-")
	if !ok {
		return false
	}
	st := tb.state()
	cell, rest, _ := strings.Cut(rest, ":")
	number, field, _ := strings.Cut(cell, ".")
	row, err := strconv.Atoi(number)
	ed := gridEditors(rt, n)[field]
	if err != nil || row < 0 || row >= tb.rowsValue().Len() || ed == nil || !vocabulary[ed.Kind].record ||
		(!editAlways(n) && row != st.editing) || rt.cellLocked(n, row, field) {
		return true
	}
	rt.force[n.Key] = true
	was := st.look
	st.look = cellLookup{}
	f := tb.rowsValue().Index(row).FieldByName(field)
	set := func(v reflect.Value) {
		editorOf(rt, n).changing(row, editorOf(rt, n).copyRow(row))
		f.Set(v)
		tb.SetError(row, field, "")
		gridCall(rt, st, n, "onchange", row)
	}
	switch verb {
	case "find":
		if len(rest) <= 200 {
			st.look = cellLookup{row: row, field: field, lookupState: lookupState{
				open: true, text: rest, found: limited(findRecords(rt, ed, rest, nil))}}
		}
	case "open":
		st.look = cellLookup{row: row, field: field, lookupState: lookupState{
			open: true, text: rt.cellText(n, row, ed), found: limited(findRecords(rt, ed, "", nil))}}
	case "leave":
		if len(rest) > 200 || rest == rt.cellText(n, row, ed) {
			break
		}
		found := limited(findRecords(rt, ed, rest, nil))
		if i := theOne(rest, found, func(row reflect.Value) string { return showField(row, rt.locale()) }); i >= 0 {
			set(found.Index(i))
		}
	case "pick":
		i, err := strconv.Atoi(rest)
		if err == nil && was.open && was.row == row && was.field == field && i >= 0 && i < was.found.Len() {
			set(was.found.Index(i))
		}
	case "clear":
		if !f.IsZero() {
			set(reflect.Zero(f.Type()))
		}
	}
	return true
}

func inputLookup(r *renderer, ct control) {
	n := ct.n
	text, st := lookupShown(r.st, ct)
	at := []attr{a("class", "sf-lookup")}
	if ct.grid != nil {
		at = append(at, a("data-sf-lookup", ct.grid.Key), a("data-sf-cell", strconv.Itoa(ct.row)+"."+n.attrs["name"].Raw))
	} else {
		at = append(at, a("data-sf-lookup", n.Key), on("data-sf-browse", canBrowse(r.st, n)))
		r.snap.clickable[n.Key] = ct.enabled && !ct.readonly
	}
	r.tag("div", at...)
	r.tag("input", a("type", "text"), a("id", ct.id), a("class", "sf-input"), a("role", "combobox"), a("autocomplete", "off"), a("spellcheck", "false"),
		a("aria-autocomplete", "list"), a("aria-expanded", strconv.FormatBool(st.open)), a("aria-controls", ct.id+"-list"),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), when(ct.err != "", a("aria-invalid", "true")),
		opt("value", text), opt("placeholder", r.text(n, "placeholder")),
		on("required", r.lit(n, "required") == "true"), on("disabled", !ct.enabled), on("readonly", ct.readonly),
		on("data-sf-open", st.open))
	if ct.enabled && !ct.readonly {
		r.tag("span", a("class", "sf-lookup-arrow"), a("data-sf-lookup-arrow", ""), a("aria-hidden", "true"))
		r.end("span")
		// browse="dialog": obok strzałki przycisk „…”, jak w Delphi; z klawiatury Ctrl+Enter (ADR 0013 pkt 9).
		if ct.grid == nil && canBrowse(r.st, n) {
			r.tag("span", a("class", "sf-lookup-browse"), a("data-sf-lookup-browse", ""), a("title", r.st.loc().msg("browse-open")), a("aria-hidden", "true"))
			r.end("span")
		}
	}
	if st.open {
		lookupList(r, ct, st)
	}
	r.end("div")
}

// lookupList rysuje znalezione zapisy w kolumnach z pliku; bez kolumn pokazuje nazwę zapisu.
func lookupList(r *renderer, ct control, st lookupState) {
	found := st.found
	loc, cols := r.st.loc(), ct.n.Children
	// Długa lista przewija się; tabindex -1, żeby Tab szedł do następnego pola, a nie w przewijany obszar.
	r.tag("div", a("class", "sf-lookup-list"), a("tabindex", "-1"))
	r.tag("table", a("id", ct.id+"-list"), a("role", "listbox"))
	if len(cols) > 1 {
		r.b.WriteString("<thead><tr>")
		for _, col := range cols {
			r.tag("th", a("scope", "col"))
			r.esc(r.text(col, "caption"))
			r.b.WriteString("</th>")
		}
		r.b.WriteString("</tr></thead>")
	}
	r.b.WriteString("<tbody>\n")
	cell := func(text string) {
		r.b.WriteString("<td>")
		r.esc(text)
		r.b.WriteString("</td>")
	}
	// Lista otwarta bez pisania wskazuje zapis, który już stoi w polu (strona przewija do niego).
	at := -1
	if rt, ok := r.st.(*Runtime); ok && ct.grid == nil && st.open {
		if b, ok := rt.bound[ct.n.Key].ext.(lookupBinding); ok {
			if row, chosen := b.chosen(); chosen && st.text == lookupField(row, lookupDisplay(ct.n), loc) {
				at = chosenIndex(found, row, true)
			}
		}
	}
	for i := range found.Len() {
		r.tag("tr", a("role", "option"), a("id", ct.id+"-opt-"+strconv.Itoa(i)), a("data-sf-pick", strconv.Itoa(i)),
			when(i == at, a("class", "sf-lookup-at")), when(i == at, a("aria-selected", "true")))
		switch {
		case len(cols) > 0:
			for _, col := range cols {
				cell(lookupField(found.Index(i), col.attrs["field"].Raw, loc))
			}
		case ct.grid != nil:
			cell(showField(found.Index(i), loc))
		default:
			cell(lookupField(found.Index(i), lookupDisplay(ct.n), loc))
		}
		r.b.WriteString("</tr>\n")
	}
	if found.Len() == 0 {
		r.tag("tr", a("class", "sf-lookup-none"))
		r.tag("td", a("colspan", strconv.Itoa(max(len(cols), 1))))
		r.esc(loc.msg("lookup-none"))
		r.b.WriteString("</td></tr>\n")
	}
	moreRow(r, ct, st, len(cols))
	r.b.WriteString("</tbody></table>")
	r.end("div")
}

// lookupShown to tekst w polu wyszukiwania i stan jego listy: wpisany tekst, gdy lista jest otwarta, inaczej
// nazwa wybranego zapisu. Wspólne dla odbiorcy HTML i tekstowego.
func lookupShown(s state, ct control) (string, lookupState) {
	n, loc := ct.n, s.loc()
	var st lookupState
	text := ct.value
	if rt, ok := s.(*Runtime); ok {
		if ct.grid != nil {
			if look := rt.bound[ct.grid.Key].ext.(gridBinding).state().look; look.row == ct.row && look.field == n.attrs["name"].Raw {
				st = look.lookupState
			}
		} else if lb, ok := rt.bound[n.Key].ext.(lookupBinding); ok {
			st = *lb.state()
			if row, chosen := lb.chosen(); chosen {
				text = lookupField(row, lookupDisplay(n), loc)
			}
		}
	}
	if st.open {
		text = st.text
	}
	return text, st
}

// textLookup: pole ze znacznikiem listy; pokazuje wybrany zapis.
func textLookup(t *texter, ct control, w int, c textCtx) block {
	text, _ := lookupShown(t.st, ct)
	return block{t.box(ct, text, t.fieldWidth(ct.n, w, c), false, t.g.drop)}
}
