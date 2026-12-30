package sform

import (
	"reflect"
	"strings"
)

// Empty number and date cells (ADR 0050): a row field may be a pointer to a number or a date, and nil means "empty". A
// plain number has no such state (an empty cell is 0), so a program for which an empty number is not zero takes
// *sform.Decimal, *int64, *time.Time etc. The grid of a program without a Go struct builds the row from such fields.

// emptiable tells whether a pointer to this type can stand in a row as a cell that can be empty.
func emptiable(t reflect.Type) bool {
	if t == decimalType || t == timeType {
		return true
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

// valueType is the type of the cell value: it turns a pointer to a number or a date into the type itself.
func valueType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer && emptiable(t.Elem()) {
		return t.Elem()
	}
	return t
}

// filled gives the cell value without the pointer; ok == false when the cell is empty (nil).
func filled(v reflect.Value) (reflect.Value, bool) {
	if v.Kind() == reflect.Pointer && emptiable(v.Type().Elem()) {
		if v.IsNil() {
			return v, false
		}
		return v.Elem(), true
	}
	return v, true
}

// showCell is the text of a cell with an editor: an empty cell has no text.
func showCell(codec *cellCodec, f reflect.Value, cell *Node, loc locale) string {
	v, ok := filled(f)
	if !ok {
		return ""
	}
	return codec.show(v, cell, loc)
}

// readCell writes into the cell what the user typed: in a cell that can be empty, empty text is nil.
func readCell(codec *cellCodec, f reflect.Value, raw string, cell *Node, loc locale) bool {
	if f.Kind() == reflect.Pointer && emptiable(f.Type().Elem()) {
		if strings.TrimSpace(raw) == "" {
			f.Set(reflect.Zero(f.Type()))
			return true
		}
		v, ok := codec.read(raw, cell, loc)
		if !ok {
			return false
		}
		p := reflect.New(f.Type().Elem())
		p.Elem().Set(v.Convert(f.Type().Elem()))
		f.Set(p)
		return true
	}
	v, ok := codec.read(raw, cell, loc)
	if ok {
		f.Set(v)
	}
	return ok
}
