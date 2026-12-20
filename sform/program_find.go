package sform

import (
	"fmt"
	"reflect"
	"slices"
	"time"
)

// Wybór zapisu, wartości w klamrach i listy programu bez struktury Go (ADR 0047, krok 4). Zapis to struktura
// złożona w czasie działania jak wiersz siatki: ukryty klucz Key_, pole pokazywane po wyborze (znacznik
// sform:"text") i kolumny listy. Pole wyboru to programLookup, jak pole wyboru podglądu; kolumna siatki
// type="lookup" ma taki zapis w polu wiersza.

// FinderProgram is what a Program also has when its forms have lookups (ADR 0047). The finder is the source
// the file names, or, without it, the name of the lookup field or "Grid.Field" for a column of a grid.
type FinderProgram interface {
	// Fields gives the types of the fields of the records the finder returns: the field shown after a choice
	// ("display", or the first column) and the columns of the list.
	Fields(form, finder string) map[string]Type
	// Find returns the records whose text matches what the user typed; the empty text asks for the first
	// records. A record is a Row, its key opaque to sform.
	Find(w *Window, finder, text string) ([]Row, error)
}

// ValueProgram is what a Program also has when its forms have names in braces, such as caption="{Title}".
// The value has the type the braces need: a bool, a string, a time.Time or a Decimal.
type ValueProgram interface {
	Value(w *Window, name string) (any, error)
}

// ItemProgram is what a Program also has when its forms have lists from the program (source="…").
type ItemProgram interface {
	Items(w *Window, source string) ([]Item, error)
}

// programLookup to pole wyboru zapisu w strukturze okna programu bez struktury Go.
type programLookup struct {
	Lookup[struct{}]
	row reflect.Value // wybrany zapis
	key string        // finder
	d   *programWindow
}

func (l *programLookup) rowType() reflect.Type         { return l.row.Type() }
func (l *programLookup) chosen() (reflect.Value, bool) { return l.row, l.Chosen }
func (l *programLookup) find(text string) reflect.Value {
	return l.d.findRecords(l.key, l.row.Type(), text)
}
func (l *programLookup) pick(row reflect.Value) {
	l.row.Set(row)
	l.Set(struct{}{})
}
func (l *programLookup) clear() {
	l.row.SetZero()
	l.Clear()
}

// findRecords pyta program o zapisy i składa z nich []zapis.
func (d *programWindow) findRecords(key string, typ reflect.Type, text string) reflect.Value {
	out := reflect.MakeSlice(reflect.SliceOf(typ), 0, 0)
	rows, err := d.p.(FinderProgram).Find(d.w, key, text)
	if err == nil {
		for _, r := range rows {
			v, e := fillRow(typ, r, "the records of "+key, false)
			if e != nil {
				err = e
				break
			}
			out = reflect.Append(out, v)
		}
	}
	if err != nil {
		panic(userError(err.Error()))
	}
	return out
}

// recordTypeOf składa typ zapisu findera: klucz, pole pokazywane po wyborze i kolumny listy.
func recordTypeOf(p Program, form, finder, display string, columns []string) (reflect.Type, []string) {
	fp, ok := p.(FinderProgram)
	if !ok {
		return nil, []string{fmt.Sprintf("the finder %s: the program needs the methods Fields and Find (sform.FinderProgram)", finder)}
	}
	types := fp.Fields(form, finder)
	fields := []reflect.StructField{{Name: rowKey, Type: reflect.TypeFor[string]()}}
	var problems []string
	for i, name := range append([]string{display}, columns...) {
		if i > 0 && name == display || name == "" {
			continue
		}
		t, ok := programTypes[types[name]]
		if !ok {
			problems = append(problems, fmt.Sprintf("the finder %s: Fields gives no type for %s (text, int, decimal, bool, date or datetime)", finder, name))
			continue
		}
		f := reflect.StructField{Name: name, Type: t}
		if i == 0 {
			if t.Kind() != reflect.String {
				problems = append(problems, fmt.Sprintf("the finder %s: the field %s shown after a choice must be text", finder, name))
			}
			f.Tag = `sform:"text"`
		}
		fields = append(fields, f)
	}
	if len(problems) > 0 {
		return nil, problems
	}
	return reflect.StructOf(fields), nil
}

// lookupRecord to typ zapisu elementu <lookup> (pole albo edytor kolumny) i jego finder.
func lookupRecord(p Program, form string, n *Node, finder string) (reflect.Type, []string) {
	var columns []string
	for _, col := range n.Children {
		columns = append(columns, col.attrs["field"].Raw)
	}
	if _, ok := n.attrs["browse"]; ok {
		return nil, []string{fmt.Sprintf("<lookup> %s: browse=\"dialog\" is not supported for a Program yet (ADR 0047)", n.attrs["name"].Raw)}
	}
	return recordTypeOf(p, form, finder, lookupDisplay(n), columns)
}

// isRecord: pole to zapis programu bez struktury (ma ukryty klucz).
func isRecord(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	_, ok := t.FieldByName(rowKey)
	return ok
}

// recordValue to zapis dla programu: Row albo nil, gdy nic nie wybrano.
func recordValue(v reflect.Value) any {
	if v.IsZero() {
		return nil
	}
	return programRow(v)
}

// supplied podaje wiązaniu procedury wartości w klamrach, list i finderów; zero, gdy nazwa nie jest żadną z nich.
func (d *programWindow) supplied(name string) reflect.Value {
	for _, v := range d.form.Contract.Values {
		if v.Name != name {
			continue
		}
		value := func() any {
			got, err := d.p.(ValueProgram).Value(d.w, name)
			if err != nil {
				panic(userError(err.Error()))
			}
			return got
		}
		switch v.Type {
		case "bool":
			return reflect.ValueOf(func() bool { b, _ := value().(bool); return b })
		case "text":
			return reflect.ValueOf(func() string { s, _ := value().(string); return s })
		case "date":
			return reflect.ValueOf(func() time.Time { t, _ := value().(time.Time); return t })
		case "number":
			return reflect.ValueOf(func() Decimal {
				switch x := value().(type) {
				case Decimal:
					return x
				case int64:
					return NewDecimal(x, 0)
				case int:
					return NewDecimal(int64(x), 0)
				}
				return Decimal{}
			})
		}
	}
	if slices.Contains(d.form.Contract.Sources, name) {
		return reflect.ValueOf(func() []Item {
			items, err := d.p.(ItemProgram).Items(d.w, name)
			if err != nil {
				panic(userError(err.Error()))
			}
			return items
		})
	}
	for _, f := range d.form.Contract.Finders {
		if finderKey(f) != name {
			continue
		}
		typ := recordType(d.target.Elem(), f)
		if typ == nil {
			return reflect.Value{}
		}
		return reflect.MakeFunc(reflect.FuncOf([]reflect.Type{reflect.TypeFor[string]()}, []reflect.Type{reflect.SliceOf(typ)}, false),
			func(in []reflect.Value) []reflect.Value {
				return []reflect.Value{d.findRecords(name, typ, in[0].String())}
			})
	}
	return reflect.Value{}
}

// needs sprawdza, czy program ma interfejsy, których formularz potrzebuje.
func needs(p Program, c Contract) []string {
	var problems []string
	if _, ok := p.(ValueProgram); !ok && len(c.Values) > 0 {
		var names []string
		for _, v := range c.Values {
			names = append(names, "{"+v.Name+"}")
		}
		problems = append(problems, fmt.Sprintf("the form has %v: the program needs the method Value (sform.ValueProgram)", names))
	}
	if _, ok := p.(ItemProgram); !ok && len(c.Sources) > 0 {
		problems = append(problems, fmt.Sprintf("the form has the lists %v: the program needs the method Items (sform.ItemProgram)", c.Sources))
	}
	return problems
}
