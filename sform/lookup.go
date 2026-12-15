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
	Row    R    // the chosen record; meaningful when Chosen is true
	Chosen bool // false: nothing is chosen
	Find   func(text string) []R
	Control

	st lookupState
}

// lookupState to stan listy podpowiedzi; należy do okna, nie do danych programu.
type lookupState struct {
	open  bool
	text  string        // co użytkownik wpisał
	found reflect.Value // []R z ostatniego szukania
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
	rows := l.Find(text)
	if len(rows) > lookupLimit {
		rows = rows[:lookupLimit]
	}
	return reflect.ValueOf(rows)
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
}

func init() {
	register("lookup", &element{
		attrs: attrs(valueControl, map[string]attrSpec{"display": textLit, "placeholder": textRef}),
		// Kolumny listy podpowiedzi są polami zapisu, jak kolumny tabeli; procedura zmiany nie dostaje wiersza.
		children: []string{"column"},
		flow:     true, control: true, leaf: true, rowScope: true, plainEvents: true,
		check: func(p *parser, n *Node) {
			for _, col := range n.Children {
				for key := range col.attrs {
					if key != "field" && key != "label" {
						p.fail(col.Line, CodeUnknownAttribute, "a <column> of <lookup> has only \"field\" and \"label\", not %q", key)
					}
				}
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
		fieldType: func(form, name string) string { return "sform.Lookup[" + form + name + "Row]" },
		event:     lookupEvent,
		input:     inputLookup,
		css:       lookupCSS,
		js:        lookupJS,
	})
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
	for _, t := range c.Tables {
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

// lookupEvent: find:<tekst> szuka, pick:<numer> wybiera, close: zamyka listę, clear: zostawia pole puste.
func lookupEvent(rt *Runtime, n *Node, b *binding, arg string) {
	lb := b.ext.(lookupBinding)
	st := lb.state()
	verb, rest, _ := strings.Cut(arg, ":")
	changed := func() {
		if h, ok := n.attrs["onchange"]; ok {
			rt.target.MethodByName(h.Raw).Call(nil)
		}
	}
	switch verb {
	case "find":
		if len(rest) > 200 {
			return
		}
		st.open, st.text, st.found = true, rest, lb.find(rest)
	case "pick":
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

func inputLookup(r *renderer, ct control) {
	n := ct.n
	loc := r.st.loc()
	var lb lookupBinding
	if rt, ok := r.st.(*Runtime); ok {
		lb, _ = rt.bound[n.Key].ext.(lookupBinding)
	}
	text, open := "", false
	var found reflect.Value
	if lb != nil {
		st := lb.state()
		open, found = st.open, st.found
		if row, chosen := lb.chosen(); open {
			text = st.text
		} else if chosen {
			text = lookupField(row, lookupDisplay(n), loc)
		}
	}
	usable := ct.enabled && !ct.readonly
	r.snap.clickable[n.Key] = usable
	r.tag("div", a("class", "sf-lookup"), a("data-sf-lookup", n.Key))
	r.tag("input", a("type", "text"), a("id", ct.id), a("class", "sf-input"), a("role", "combobox"), a("autocomplete", "off"),
		a("aria-autocomplete", "list"), a("aria-expanded", strconv.FormatBool(open)), a("aria-controls", ct.id+"-list"),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), when(ct.err != "", a("aria-invalid", "true")),
		opt("value", text), opt("placeholder", r.text(n, "placeholder")),
		on("required", r.lit(n, "required") == "true"), on("disabled", !ct.enabled), on("readonly", ct.readonly),
		on("data-sf-open", open))
	if open {
		cols := n.Children
		r.tag("table", a("class", "sf-lookup-list"), a("id", ct.id+"-list"), a("role", "listbox"))
		if len(cols) > 1 {
			r.b.WriteString("<thead><tr>")
			for _, col := range cols {
				r.tag("th", a("scope", "col"))
				r.esc(r.text(col, "label"))
				r.b.WriteString("</th>")
			}
			r.b.WriteString("</tr></thead>")
		}
		r.b.WriteString("<tbody>\n")
		count := 0
		if found.IsValid() {
			count = found.Len()
		}
		for i := range count {
			r.tag("tr", a("role", "option"), a("id", ct.id+"-opt-"+strconv.Itoa(i)), a("data-sf-pick", strconv.Itoa(i)))
			if len(cols) == 0 {
				r.b.WriteString("<td>")
				r.esc(lookupField(found.Index(i), lookupDisplay(n), loc))
				r.b.WriteString("</td>")
			}
			for _, col := range cols {
				r.b.WriteString("<td>")
				r.esc(lookupField(found.Index(i), col.attrs["field"].Raw, loc))
				r.b.WriteString("</td>")
			}
			r.b.WriteString("</tr>\n")
		}
		if count == 0 {
			r.tag("tr", a("class", "sf-lookup-none"))
			r.tag("td", a("colspan", strconv.Itoa(max(len(cols), 1))))
			r.esc(loc.msg("lookup-none"))
			r.b.WriteString("</td></tr>\n")
		}
		r.b.WriteString("</tbody></table>")
	}
	r.end("div")
}
