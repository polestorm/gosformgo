package sform

import (
	"reflect"
	"strings"
)

// Control is the state every named control and container has on the program side. An attribute written
// in braces in the form file is computed by the program on every refresh; the field is then ignored.
type Control struct {
	Visible  bool
	Enabled  bool
	ReadOnly bool
	Error    string // shown next to the control; empty means no error
}

// Panel is the program side of a named container.
type Panel struct {
	Control
}

// binding to wskaźniki do stanu jednej nazwanej kontrolki w strukturze programu.
type binding struct {
	ctl   *Control
	text  *string
	check *bool
	ext   any // to, co element trzyma dla siebie

	// Kontrolka, której wartość nie jest zwykłym tekstem, sama zamienia ją na tekst i z powrotem.
	// set zwraca, czy wartość się zmieniła i czy strona pokazuje co innego, niż program teraz przyjął.
	get func(n *Node, loc locale) string
	set func(n *Node, raw string, loc locale) (changed, redraw bool)
}

// locale to język okna: od niego zależy zapis liczb i komunikaty biblioteki.
type locale struct {
	lang string
}

// Języki z przecinkiem dziesiętnym. Lista robocza; docelowo ustawienie programu (ADR 0004 pkt 20).
var commaLangs = map[string]bool{"pl": true, "de": true, "fr": true, "es": true, "it": true, "cs": true, "sk": true}

func (l locale) number(s string) string {
	if commaLangs[l.lang] {
		return strings.Replace(s, ".", ",", 1)
	}
	return s
}

// Zalążek katalogu komunikatów biblioteki (ADR 0005 pkt 26).
var messages = map[string]map[string]string{
	"en": {"bad-number": "Enter a number", "bad-file-type": "Choose a file of type: ", "stop": "Stop"},
	"pl": {"bad-number": "Wpisz liczbę", "bad-file-type": "Wybierz plik typu: ", "stop": "Przerwij"},
}

func (l locale) msg(code string) string {
	if m, ok := messages[l.lang][code]; ok {
		return m
	}
	return messages["en"][code]
}

// cellCodec opisuje wartość kontrolki jako pole wiersza: typ pola oraz zamianę na tekst i z powrotem.
// Bez niego pole wiersza jest tekstem (albo prawdą/fałszem przy boolValue).
type cellCodec struct {
	typ    reflect.Type
	goName string // nazwa typu w szkielecie
	show   func(v reflect.Value, n *Node, loc locale) string
	read   func(raw string, n *Node) (reflect.Value, bool)
	bad    string // kod komunikatu dla tekstu, którego nie da się odczytać; pusty: zmiana jest pomijana
}

// initText i initBool ustawiają wartość początkową z pliku formularza.
func initText(b *binding, n *Node, s staticState) { *b.text, _ = s.textProp(n, "value") }
func initBool(b *binding, n *Node, s staticState) { *b.check = s.boolProp(n, "value", false) }
