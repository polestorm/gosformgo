package sform

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Formularz działający bez programu: prawdziwe okno z przykładowymi danymi. Procedury istnieją, ale tylko
// zgłaszają, że ktoś je zawołał. Służy stronie do prób formatu, a w przyszłości kreatorowi (ADR 0006).

// Preview runs a form without its program: grids, trees, calendars and lookups hold sample records, lists
// have sample items, and every procedure of the form exists but only reports that it was called. It is meant
// for designing a form, not for a finished program: types made for the sample records stay in memory.
type Preview struct {
	// Bools and Texts answer for the values in braces. Defaults lists the true/false ones; a text that is
	// not given shows its own name.
	Bools map[string]bool
	Texts map[string]string
	// Called, when set, learns about every call of a procedure: the attribute that names it, its name and
	// the number of the row, or -1.
	Called func(event, procedure string, row int)
	// Data, when set, holds the sample values instead of the ones the preview makes up: the values of the
	// controls, the values in braces (unless Bools or Texts give them), the lists and the records a lookup
	// finds. A control the data leaves out stays empty. See ADR 0061.
	Data *Data
	// Guarded says that the caller itself guards access to the preview, for example behind the session of its
	// own accounts, so the preview also answers requests to a public host name. Without it, as a local window,
	// the preview serves only requests to this machine (localhost or a loopback address). Setting it is the
	// caller's responsibility: a caller that sets it and lets anyone reach the handler shows the preview to
	// anyone. The token of the page is still required for every event. See ADR 0062.
	Guarded bool
}

// Defaults returns the true/false values the form expects from its program, as a preview starts with them:
// false for what would lock a control (readonly), true for the rest.
func (Preview) Defaults(form *Form) map[string]bool {
	out := map[string]bool{}
	for _, v := range form.Contract.Values {
		if v.Type == "bool" {
			out[v.Name] = true
		}
	}
	for _, n := range form.order {
		if v, ok := n.attrs["readonly"]; ok && v.Ref {
			if _, own := out[v.Raw]; own {
				out[v.Raw] = false
			}
		}
	}
	return out
}

// Run starts the form. It fails with a *BindError for a form that uses something a program cannot supply yet.
// A form with its own <data> (Form.Data) runs on it; Data given as well is an error (sform.conflict).
// Without Data the preview first makes up sample data (SampleData) and runs on it, so a preview always shows a
// data document: the same one SampleData gives and Runtime.Data returns before any change.
func (p Preview) Run(form *Form) (*Runtime, error) {
	if form.data != nil {
		if p.Data != nil {
			return nil, Errors{{Code: CodeConflict, Line: form.dataLine, Message: "the form has its own <data>, and data was given too; keep the values in the form or in a separate file, not both"}}
		}
		p.Data = form.data
	}
	if p.Data == nil {
		d, err := p.SampleData(form)
		if err != nil {
			return nil, err
		}
		p.Data = d
	}
	return p.run(form)
}

// SampleData makes up the values a preview shows when it has no data document: text, numbers, dates, rows and
// list items suited to each control, and the values in braces from Bools and Texts. It is a starting point for
// a form's first *.sdata.xml file (the command sform data writes it). See ADR 0061 point 17.
func (p Preview) SampleData(form *Form) (*Data, error) {
	p.Data, p.Called = nil, nil
	rt, err := p.run(form)
	if err != nil {
		return nil, err
	}
	return rt.saveData(), nil
}

// run to podgląd właściwy: z danymi z p.Data albo, bez nich, z wartościami, które wymyślają zaczepy preview
// kontrolek (tylko dla SampleData).
func (p Preview) run(form *Form) (*Runtime, error) {
	pr := &previewer{Preview: p, form: form, stubs: map[string]reflect.Value{}, now: clock()}
	if p.Data != nil && !p.Data.At.IsZero() {
		pr.now = p.Data.At
	}
	called := pr.Called
	if called == nil {
		called = func(string, string, int) {}
	}
	// Podgląd to narzędzie autora formularza: dziennik debugowania jest włączony i zapisuje wywołania procedur.
	pr.Called = func(event, procedure string, row int) {
		called(event, procedure, row)
		if pr.rt != nil {
			line := event + ": " + procedure
			if row >= 0 {
				line += fmt.Sprintf(" (row %d)", row)
			}
			pr.rt.debug.add(line)
		}
	}
	// Struktura programu powstaje z kontraktu; pola tabel i drzew mają własne typy bez parametru.
	var fields []reflect.StructField
	var values []reflect.Value
	for _, f := range form.Contract.Fields {
		spec := vocabulary[f.Element]
		var v reflect.Value
		if spec.preview != nil {
			v = reflect.ValueOf(spec.preview(pr, form.byKey[f.Name])).Elem()
			if p.Data != nil {
				if err := pr.fromData(v, f.Name); err != nil {
					return nil, err
				}
			}
		} else {
			v = reflect.New(spec.goType).Elem()
		}
		fields = append(fields, reflect.StructField{Name: f.Name, Type: v.Type()})
		values = append(values, v)
	}
	if err := pr.checkData(); err != nil {
		return nil, err
	}
	target := reflect.New(reflect.StructOf(fields))
	for i, v := range values {
		target.Elem().Field(i).Set(v)
	}
	pr.procedures(target)
	rt, err := bindValue(form, target, func(name string) reflect.Value { return pr.stubs[name] })
	if err != nil {
		return nil, err
	}
	pr.rt = rt
	rt.today = func() time.Time { return pr.now }
	for _, b := range rt.bound {
		if c, ok := b.ext.(calendarBinding); ok {
			c.state().now = rt.today
		}
	}
	if p.Data != nil {
		if err := rt.loadData(p.Data); err != nil {
			return nil, err
		}
	}
	rt.debug.on = true
	rt.guarded = p.Guarded
	rt.close = func(result string) { pr.Called("result", result, -1) } // okna, które można by zamknąć, tu nie ma
	rt.created()
	return rt, nil
}

// previewer to jeden podgląd: zastępuje program.
type previewer struct {
	Preview
	form  *Form
	rt    *Runtime
	names map[string]string // pole zapisu → nagłówek jego kolumny
	stubs map[string]reflect.Value
	now   time.Time
}

// dataValue to wartość z danych podglądu albo nil.
func (p *previewer) dataValue(name string) *DataValue {
	if p.Data == nil {
		return nil
	}
	return p.Data.Value(name)
}

// fromData zastępuje przykładowe dane pola tymi z dokumentu: kontrolka zaczyna pusta (wartość wpisze
// loadData po związaniu), a zapisy, które znajduje wybór zapisu, pochodzą z danych. Sprawdza też listy
// i zapisy wyszukiwania, żeby błąd w nich miał wiersz.
func (p *previewer) fromData(v reflect.Value, name string) error {
	if l, ok := v.Addr().Interface().(*previewLookup); ok {
		for _, f := range p.form.Contract.Finders {
			if f.Grid == "" && f.Field == name {
				if dv := p.dataValue(finderData(f)); dv != nil {
					all := reflect.New(reflect.SliceOf(l.row.Type())).Elem()
					if err := decodeData(dv, all, "the records "+finderData(f)); err != nil {
						return Errors{err.(*Error)}
					}
					l.all = all
				}
			}
		}
		return nil
	}
	if r, ok := v.Addr().Interface().(rowsHolder); ok {
		rows := r.rowsValue()
		rows.Set(reflect.MakeSlice(rows.Type(), 0, 0))
		return nil
	}
	for i := range v.NumField() {
		if _, ok := dataName(v.Type(), v.Type().Field(i)); ok {
			v.Field(i).SetZero()
		}
	}
	return nil
}

// checkData sprawdza w danych listy i zapisy wyszukiwania, których podgląd użyje.
func (p *previewer) checkData() error {
	if p.Data == nil {
		return nil
	}
	for _, s := range p.form.Contract.Sources {
		if dv := p.dataValue(s); dv != nil {
			var items []Item
			if err := decodeData(dv, reflect.ValueOf(&items).Elem(), "the list "+s); err != nil {
				return Errors{err.(*Error)}
			}
		}
	}
	return nil
}

// procedures tworzy funkcję dla każdej nazwy, której formularz wymaga od programu.
func (p *previewer) procedures(target reflect.Value) {
	for _, h := range p.form.Contract.Handlers {
		if h.Action {
			p.stubs[h.Name] = reflect.ValueOf(func(a Action) { p.Called(`type="`+string(a)+`"`, h.Name, -1) })
			continue
		}
		if h.Row {
			p.stubs[h.Name] = reflect.ValueOf(func(row int) {
				p.Called(h.Event, h.Name, row)
				p.deleted(h, row)
			})
		} else {
			p.stubs[h.Name] = reflect.ValueOf(func() {
				p.Called(h.Event, h.Name, -1)
				p.signed(h)
			})
		}
	}
	bools := p.Defaults(p.form)
	for _, v := range p.form.Contract.Values {
		switch v.Type {
		case "bool":
			if dv := p.dataValue(v.Name); dv != nil {
				bools[v.Name] = dv.Text == "true"
			}
			p.stubs[v.Name] = reflect.ValueOf(func() bool {
				if b, ok := p.Bools[v.Name]; ok {
					return b
				}
				return bools[v.Name]
			})
		case "text", "date", "number":
			sample := map[string]string{"text": v.Name, "date": p.now.Format("2006-01-02"), "number": "10"}[v.Type]
			if dv := p.dataValue(v.Name); dv != nil {
				sample = dv.Text
			}
			p.stubs[v.Name] = reflect.ValueOf(func() string {
				if t, ok := p.Texts[v.Name]; ok {
					return t
				}
				return sample
			})
		}
	}
	for _, s := range p.form.Contract.Sources {
		items := previewItems(s)
		if dv := p.dataValue(s); dv != nil {
			items = nil
			_ = decodeData(dv, reflect.ValueOf(&items).Elem(), "the list "+s) // sprawdzone w fromData
		}
		p.stubs[s] = reflect.ValueOf(func() []Item { return items })
	}
	for _, f := range p.form.Contract.Finders {
		rec := recordType(target.Elem(), f)
		if rec == nil {
			continue
		}
		all := p.records(rec, f.Columns, 30)
		if dv := p.dataValue(finderData(f)); dv != nil {
			all = reflect.New(reflect.SliceOf(rec)).Elem()
			_ = decodeData(dv, all, "the records "+finderData(f)) // sprawdzone w fromData
		}
		p.stubs[finderKey(f)] = reflect.MakeFunc(reflect.FuncOf([]reflect.Type{reflect.TypeFor[string]()}, []reflect.Type{reflect.SliceOf(rec)}, false),
			func(in []reflect.Value) []reflect.Value { return []reflect.Value{previewFind(all, in[0].String())} })
	}
}

// signed podpisuje przykładową osobą, bo w programie to procedura onsign o tym decyduje.
func (p *previewer) signed(h Handler) {
	for _, n := range p.form.order {
		if h.Event == "onsign" && n.attrs[h.Event].Raw == h.Name {
			p.rt.bound[n.Key].ext.(*Signature).Sign("Anna Wilk", "")
		}
	}
}

// deleted usuwa wiersz po procedurze ondelete, bo w programie to ona o tym decyduje.
func (p *previewer) deleted(h Handler, row int) {
	for _, n := range p.form.order {
		if h.Event == "ondelete" && n.attrs[h.Event].Raw == h.Name {
			p.rt.bound[n.Key].ext.(gridBinding).removeRow(row)
		}
	}
}

func previewItems(source string) []Item {
	var out []Item
	for i := 1; i <= 4; i++ {
		out = append(out, Item{Value: strconv.Itoa(i), Caption: source + " " + strconv.Itoa(i)})
	}
	return out
}

// recordStruct składa typ zapisu z pól tekstowych; pierwsze pokazuje się w komórce tabeli.
func recordStruct(names []string) reflect.Type {
	var fields []reflect.StructField
	for i, name := range names {
		f := reflect.StructField{Name: name, Type: reflect.TypeFor[string]()}
		if i == 0 {
			f.Tag = `sform:"text"`
		}
		fields = append(fields, f)
	}
	return reflect.StructOf(fields)
}

// label to nagłówek kolumny, która pokazuje pole, a gdy go nie ma, nazwa pola.
func (p *previewer) label(field string) string {
	if p.names == nil {
		p.names = map[string]string{}
		var walk func(n *Node)
		walk = func(n *Node) {
			if f, l := n.attrs["field"].Raw, n.attrs["caption"]; f != "" && l.Raw != "" && !l.Ref {
				p.names[f] = l.Raw
			}
			for _, ch := range n.Children {
				walk(ch)
			}
		}
		walk(p.form.Root)
	}
	if l := p.names[field]; l != "" {
		return l
	}
	return field
}

// records zwraca wycinek n zapisów z tekstami „<nagłówek> <numer>”.
func (p *previewer) records(rec reflect.Type, names []string, n int) reflect.Value {
	out := reflect.MakeSlice(reflect.SliceOf(rec), n, n)
	for i := range n {
		for _, name := range names {
			out.Index(i).FieldByName(name).SetString(fmt.Sprintf("%s %d", p.label(name), i+1))
		}
	}
	return out
}

func previewFind(all reflect.Value, text string) reflect.Value {
	out := reflect.MakeSlice(all.Type(), 0, all.Len())
	text = strings.ToLower(strings.TrimSpace(text))
	for i := range all.Len() {
		for f := range all.Index(i).NumField() {
			if strings.Contains(strings.ToLower(all.Index(i).Field(f).String()), text) {
				out = reflect.Append(out, all.Index(i))
				break
			}
		}
	}
	return out
}

// rowColumn to kolumna przykładowego wiersza.
type rowColumn struct {
	name   string
	typ    reflect.Type
	editor *Node
}

// rowColumns zbiera kolumny elementu; bez kolumn w pliku daje kilka pól różnych typów.
func (p *previewer) rowColumns(n *Node) []rowColumn {
	var out []rowColumn
	for _, t := range p.form.Contract.Grids {
		if t.Name != n.Key {
			continue
		}
		for i, f := range t.Columns {
			c := rowColumn{name: f.Name, typ: cellGoType(f.Element)}
			if col := columnOf(n, f.Name); col != nil {
				if len(col.Children) == 1 {
					c.editor = col.Children[0]
				}
				// Kolumna bez rodzaju edytora: typ pola zna tylko program; suma wymaga liczby.
				if op := col.attrs["summary"].Raw; c.typ == nil && (op != "" && op != "count" || f.Number) {
					c.typ = decimalType
				}
			}
			if c.typ == nil && len(t.Columns[i].Columns) > 0 {
				var names []string
				for _, sub := range t.Columns[i].Columns {
					names = append(names, sub.Name)
				}
				c.typ = recordStruct(names)
			}
			if c.typ == nil {
				c.typ = reflect.TypeFor[string]()
			}
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		out = []rowColumn{{name: "Name", typ: reflect.TypeFor[string]()}}
		if vocabulary[n.Kind].accept != nil { // element, który bez kolumn pokazuje wszystkie pola
			out = append(out, rowColumn{name: "Quantity", typ: decimalType}, rowColumn{name: "Date", typ: timeType})
		}
	}
	return out
}

// rows buduje przykładowe wiersze: pola kolumn i pola służbowe (klucz, data), których nazwy nie mogą
// powtórzyć nazwy z pliku, bo mają podkreślenie.
func (p *previewer) rows(cols []rowColumn, n int, service ...reflect.StructField) reflect.Value {
	var fields []reflect.StructField
	for _, c := range cols {
		fields = append(fields, reflect.StructField{Name: c.name, Type: c.typ})
	}
	row := reflect.StructOf(append(fields, service...))
	// Wycinek musi dać się podmieniać, więc stoi za wskaźnikiem.
	out := reflect.New(reflect.SliceOf(row)).Elem()
	out.Set(reflect.MakeSlice(out.Type(), n, n))
	for i := range n {
		for c, col := range cols {
			p.fill(out.Index(i).Field(c), col, i)
		}
	}
	return out
}

func (p *previewer) fill(v reflect.Value, c rowColumn, i int) {
	var items []Item
	if c.editor != nil {
		if items = staticItems(c.editor); len(items) == 0 {
			if src, ok := c.editor.attrs["source"]; ok && !vocabulary[c.editor.Kind].record {
				items = previewItems(src.Raw)
			}
		}
	}
	switch {
	case v.Type() == decimalType:
		v.Set(reflect.ValueOf(NewDecimal(int64(i*7%10+1), 0)))
	case v.Type() == timeType:
		y, m, d := p.now.Date()
		if c.editor != nil && c.editor.attrs["duedays"].Raw != "" {
			d -= 4 // kolumna terminów: pierwsze wiersze po terminie, żeby podgląd pokazał wszystkie tony
		}
		v.Set(reflect.ValueOf(time.Date(y, m, d+i*3, 0, 0, 0, 0, time.Local)))
	case v.Kind() == reflect.Bool:
		v.SetBool(i%2 == 0)
	case v.Kind() == reflect.Struct:
		for f := range v.NumField() {
			v.Field(f).SetString(fmt.Sprintf("%s %d", p.label(v.Type().Field(f).Name), i+1))
		}
	case len(items) > 0:
		v.SetString(items[i%len(items)].Value)
	default:
		v.SetString(fmt.Sprintf("%s %d", p.label(c.name), i+1))
	}
}

// Pola podglądu to zwykłe Grid, Tree, Calendar i Lookup, którym podstawiono wiersze innego typu: typ
// wiersza powstaje z pliku, a parametru typu nie da się podać w czasie działania.

type previewGrid struct {
	Grid[struct{}]
	all reflect.Value
}

func (t *previewGrid) rowsValue() reflect.Value { return t.all }
func (t *previewGrid) removeRow(i int) {
	if i < 0 || i >= t.all.Len() {
		return
	}
	t.all.Set(reflect.AppendSlice(t.all.Slice3(0, i, i), t.all.Slice(i+1, t.all.Len())))
	t.Rows = make([]struct{}, t.all.Len()+1) // Remove przesuwa wskazanie i stan wierszy
	t.Remove(i)
}

func previewGridField(p *previewer, n *Node) any {
	count := 5
	if size, _ := strconv.Atoi(n.attrs["pagesize"].Raw); size > 0 {
		count = min(2*size+size/2+1, 60)
	}
	return &previewGrid{all: p.rows(p.rowColumns(n), count)}
}

type previewTree struct {
	Tree[struct{}]
	all reflect.Value
}

func (t *previewTree) rowsValue() reflect.Value { return t.all }

func previewTreeField(p *previewer, n *Node) any {
	if len(treeNodes(n)) > 0 {
		return &Tree[TreeNode]{} // węzły wpisuje init, jak w programie
	}
	parents := []int{0, 1, 2, 2, 1, 5, 0, 7}
	number := reflect.TypeFor[int]()
	rows := p.rows(p.rowColumns(n), len(parents),
		reflect.StructField{Name: "Key_", Type: number, Tag: `sform:"key"`}, reflect.StructField{Name: "Parent_", Type: number, Tag: `sform:"parent"`})
	for i, up := range parents {
		rows.Index(i).FieldByName("Key_").SetInt(int64(i + 1))
		rows.Index(i).FieldByName("Parent_").SetInt(int64(up))
	}
	return &previewTree{all: rows}
}

type previewCalendar struct {
	Calendar[struct{}]
	all reflect.Value
}

func (c *previewCalendar) rowsValue() reflect.Value { return c.all }

func previewCalendarField(p *previewer, n *Node) any {
	day := func(d, hour int) time.Time {
		return time.Date(p.now.Year(), p.now.Month(), d, hour, 30*min(hour, 1), 0, 0, time.Local)
	}
	days := [][2]time.Time{{day(4, 9)}, {day(10, 0), day(12, 0)}, {day(12, 13)}, {day(25, 0)}}
	rows := p.rows(p.rowColumns(n), len(days),
		reflect.StructField{Name: "Date_", Type: timeType, Tag: `sform:"date"`}, reflect.StructField{Name: "Until_", Type: timeType, Tag: `sform:"until"`})
	for i, d := range days {
		rows.Index(i).FieldByName("Date_").Set(reflect.ValueOf(d[0]))
		rows.Index(i).FieldByName("Until_").Set(reflect.ValueOf(d[1]))
	}
	return &previewCalendar{all: rows}
}

type previewLookup struct {
	Lookup[struct{}]
	row reflect.Value
	all reflect.Value
}

func (l *previewLookup) rowType() reflect.Type          { return l.row.Type() }
func (l *previewLookup) chosen() (reflect.Value, bool)  { return l.row, l.Chosen }
func (l *previewLookup) find(text string) reflect.Value { return previewFind(l.all, text) }
func (l *previewLookup) pick(row reflect.Value) {
	l.row.Set(row)
	l.Set(struct{}{})
}

func previewLookupField(p *previewer, n *Node) any {
	names := []string{lookupDisplay(n)}
	for _, col := range n.Children {
		if f := col.attrs["field"].Raw; f != names[0] {
			names = append(names, f)
		}
	}
	rec := recordStruct(names)
	return &previewLookup{row: reflect.New(rec).Elem(), all: p.records(rec, names, 30)}
}
