package sform

import (
	"fmt"
	"reflect"
	"slices"
)

// Wspólne dla elementów, które pokazują zapisy programu według kolumn z pliku (drzewo, plan miesiąca).

// columnNames to pola, których kolumny elementu o tej nazwie wymagają od zapisu.
func columnNames(c Contract, name string) []string {
	var out []string
	for _, t := range c.Tables {
		if t.Name == name {
			for _, col := range t.Columns {
				out = append(out, col.Name)
			}
		}
	}
	return out
}

// showsFields mówi, czy zapis jest strukturą i ma wszystkie te pola, a każde da się pokazać.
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

// taggedField to numer eksportowanego pola ze znacznikiem `sform:"tag"` albo -1.
func taggedField(rec reflect.Type, tag string) int {
	for i := range rec.NumField() {
		if f := rec.Field(i); f.IsExported() && f.Tag.Get("sform") == tag {
			return i
		}
	}
	return -1
}

// recordFields to pola kolumn z pliku; bez kolumn pierwsze pole zapisu, które da się pokazać i nie jest
// polem służbowym (klucz, data), a gdy takiego nie ma, pierwsze służbowe.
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

// recordText to tekst zapisu w komórce: metoda String() albo pole ze znacznikiem `sform:"text"`.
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
