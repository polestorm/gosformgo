package sform

import (
	"reflect"
	"strings"
)

// Puste komórki liczby i daty (ADR 0050): pole wiersza może być wskaźnikiem na liczbę albo datę, a nil znaczy
// „pusto”. Zwykła liczba nie ma takiego stanu (pusta komórka to 0), więc program, dla którego pusta liczba nie jest
// zerem, bierze *sform.Decimal, *int64, *time.Time itd. Siatka programu bez struktury Go buduje wiersz z takich pól.

// emptiable mówi, czy wskaźnik na ten typ może stać w wierszu jako komórka, która bywa pusta.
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

// valueType to typ wartości komórki: wskaźnik na liczbę albo datę zamienia na sam typ.
func valueType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer && emptiable(t.Elem()) {
		return t.Elem()
	}
	return t
}

// filled daje wartość komórki bez wskaźnika; ok == false, gdy komórka jest pusta (nil).
func filled(v reflect.Value) (reflect.Value, bool) {
	if v.Kind() == reflect.Pointer && emptiable(v.Type().Elem()) {
		if v.IsNil() {
			return v, false
		}
		return v.Elem(), true
	}
	return v, true
}

// showCell to tekst komórki z edytorem: pusta komórka nie ma tekstu.
func showCell(codec *cellCodec, f reflect.Value, cell *Node, loc locale) string {
	v, ok := filled(f)
	if !ok {
		return ""
	}
	return codec.show(v, cell, loc)
}

// readCell wpisuje do komórki to, co wpisał użytkownik: w komórce, która bywa pusta, pusty tekst to nil.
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
