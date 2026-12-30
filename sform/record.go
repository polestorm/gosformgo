package sform

import (
	"fmt"
	"reflect"
	"slices"
)

// Shared by elements that show the program's records by the columns from the file (tree, month plan).

// columnNames are the fields that the columns of the element with this name require from a record.
func columnNames(c Contract, name string) []string {
	var out []string
	for _, t := range c.Grids {
		if t.Name == name {
			for _, col := range t.Columns {
				out = append(out, col.Name)
			}
		}
	}
	return out
}

// showsFields reports whether the record is a struct and has all these fields, and each of them can be shown.
func showsFields(rec reflect.Type, want []string) bool {
	if rec.Kind() != reflect.Struct {
		return false
	}
	for _, f := range want {
		sf, ok := rec.FieldByName(f)
		if !ok || !sf.IsExported() {
			return false
		}
		if can, _ := showable(sf.Type); !can {
			return false
		}
	}
	return true
}

// taggedField is the index of the exported field with the tag `sform:"tag"`, or -1.
func taggedField(rec reflect.Type, tag string) int {
	for i := range rec.NumField() {
		if f := rec.Field(i); f.IsExported() && f.Tag.Get("sform") == tag {
			return i
		}
	}
	return -1
}

// recordFields are the fields of the columns from the file; without columns, the first field of the record that can
// be shown and is not a service field (key, date), and when there is none, the first service field.
func recordFields(n *Node, rec reflect.Type, service ...int) []string {
	var out []string
	for _, col := range n.Children {
		out = append(out, col.attrs["field"].Raw)
	}
	if len(out) > 0 || rec == nil {
		return out
	}
	for i := range rec.NumField() {
		if can, _ := showable(rec.Field(i).Type); can && rec.Field(i).IsExported() && !slices.Contains(service, i) {
			return []string{rec.Field(i).Name}
		}
	}
	return []string{rec.Field(service[0]).Name}
}

// recordText is the text of a record in a cell: the String() method or the field with the tag `sform:"text"`.
func recordText(v reflect.Value) (string, bool) {
	if s, ok := v.Interface().(fmt.Stringer); ok {
		return s.String(), true
	}
	if v.Kind() == reflect.Struct {
		if i := taggedField(v.Type(), "text"); i >= 0 {
			return v.Field(i).String(), true
		}
	}
	return "", false
}
