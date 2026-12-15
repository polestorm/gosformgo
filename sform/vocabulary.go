package sform

// Słownik formatu: jedyne miejsce, które mówi, jakie elementy i atrybuty istnieją. Docelowo ma go zastąpić
// schemat XSD (ustalenia, pkt 22); w prototypie tabela w Go wystarcza parserowi i rendererowi.

type kind int

const (
	kindText   kind = iota // dowolny tekst
	kindBool               // true | false
	kindInt                // liczba całkowita nieujemna
	kindNumber             // liczba
	kindDate               // data ISO: 2026-01-31
	kindEnum               // jedna z nazwanych wartości
	kindName               // nazwa deklarowana przez formularz (pole)
	kindEvent              // nazwa procedury zdarzenia
	kindSource             // nazwa źródła pozycji
)

// refType to typ wartości, którą program podaje pod nazwą w klamrach.
func (k kind) refType() string {
	switch k {
	case kindBool:
		return "bool"
	case kindDate:
		return "date"
	case kindNumber, kindInt:
		return "number"
	}
	return "text"
}

type attrSpec struct {
	kind     kind
	enum     []string
	ref      bool // czy dopuszcza {Nazwa}
	required bool
}

type elemSpec struct {
	attrs    map[string]attrSpec
	children []string
	text     bool
}

var (
	textLit = attrSpec{kind: kindText}
	textRef = attrSpec{kind: kindText, ref: true}
	boolLit = attrSpec{kind: kindBool}
	boolRef = attrSpec{kind: kindBool, ref: true}
	intLit  = attrSpec{kind: kindInt}
	name    = attrSpec{kind: kindName}
	event   = attrSpec{kind: kindEvent}
)

func enum(values ...string) attrSpec { return attrSpec{kind: kindEnum, enum: values} }

func required(a attrSpec) attrSpec { a.required = true; return a }

func attrs(groups ...map[string]attrSpec) map[string]attrSpec {
	out := map[string]attrSpec{}
	for _, g := range groups {
		for k, v := range g {
			out[k] = v
		}
	}
	return out
}

// Stan wspólny każdej kontrolki i kontenera.
var stateAttrs = map[string]attrSpec{"name": name, "visible": boolRef}

// Wskazówki układu: opt-in, tylko nazwane wartości (ustalenia, pkt 4).
var hints = map[string]attrSpec{"width": enum("narrow", "wide"), "grow": boolLit}

// Atrybuty wspólne kontrolek z wartością.
var valueControl = attrs(stateAttrs, hints, map[string]attrSpec{
	"label":    textRef,
	"enabled":  boolRef,
	"readonly": boolRef,
	"required": boolLit,
	"update":   enum("commit", "typing"),
	"onchange": event,
})

var controls = []string{"edit", "number", "date", "check", "choice"}

var flow = append([]string{"tabs", "fields", "panels", "group", "row", "buttons", "note", "button", "table"}, controls...)

// Nazwane formaty (ustalenia, pkt 21). Lista zamknięta; walidację robi program, nie formularz.
var formats = []string{"email", "iban", "nip", "pesel", "postal-code-pl", "regon"}

var vocabulary = map[string]elemSpec{
	"form": {
		attrs: map[string]attrSpec{
			"name": required(name), "caption": textRef, "onshow": event, "update": enum("commit", "typing"),
		},
		children: flow,
	},
	"tabs":    {attrs: stateAttrs, children: []string{"tab"}},
	"tab":     {attrs: attrs(stateAttrs, map[string]attrSpec{"caption": required(textRef)}), children: flow},
	"fields":  {attrs: attrs(stateAttrs, map[string]attrSpec{"columns": intLit}), children: append([]string{"row"}, controls...)},
	"group":   {attrs: attrs(stateAttrs, map[string]attrSpec{"caption": textRef}), children: flow},
	"panels":  {attrs: stateAttrs, children: []string{"group"}},
	"row":     {attrs: attrs(stateAttrs, map[string]attrSpec{"label": textRef}), children: append([]string{"button"}, controls...)},
	"buttons": {attrs: stateAttrs, children: []string{"button"}},
	"note":    {attrs: stateAttrs, text: true},
	"button": {attrs: attrs(stateAttrs, map[string]attrSpec{
		"caption": required(textRef), "enabled": boolRef, "default": boolLit, "cancel": boolLit, "onclick": event,
	})},
	"edit": {attrs: attrs(valueControl, map[string]attrSpec{
		"value": textRef, "placeholder": textRef, "maxlength": intLit, "lines": intLit,
		"format": enum(formats...), "mask": textLit, "secret": boolLit,
	})},
	"number": {attrs: attrs(valueControl, map[string]attrSpec{
		"value": {kind: kindNumber, ref: true}, "min": {kind: kindNumber, ref: true},
		"max": {kind: kindNumber, ref: true}, "decimals": intLit,
	})},
	"date": {attrs: attrs(valueControl, map[string]attrSpec{
		"value": {kind: kindDate, ref: true}, "min": {kind: kindDate, ref: true},
		"max": {kind: kindDate, ref: true}, "precision": enum("day", "month", "year"),
	})},
	"check": {attrs: attrs(valueControl, map[string]attrSpec{"value": boolRef})},
	"choice": {
		attrs: attrs(valueControl, map[string]attrSpec{
			"value": textRef, "as": enum("dropdown", "radio", "list"), "source": {kind: kindSource},
		}),
		children: []string{"item"},
	},
	"item": {attrs: map[string]attrSpec{"value": required(textLit), "label": textLit}},
	// Tabela: wiersze należą do pola o nazwie tabeli; nazwy kontrolek w kolumnach to pola wiersza.
	"table": {
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"name": required(name), "caption": textRef, "enabled": boolRef, "readonly": boolRef, "onchange": event,
		}),
		children: []string{"column"},
	},
	"column": {
		attrs:    attrs(hints, map[string]attrSpec{"label": textRef, "visible": boolRef}),
		children: controls,
	},
}
