package sform

import (
	"encoding/json"
	"encoding/xml"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// Rejestr elementów formatu. Każdy element (kontrolka albo kontener) opisuje się sam w swoim pliku i wpisuje
// tu przez register; rdzeń (parser, odbiorca HTML, wiązanie, szkielet) zna tylko ten opis i nie wymienia
// żadnego elementu z nazwy poza <form> (ADR 0004 pkt 19a). Docelowo słownik ma też postać schematu XSD (pkt 22).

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
	kindList               // lista nazwanych wartości rozdzielonych spacjami, każda najwyżej raz; pusta też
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
	inherit  inheritMode // czy kontener przekazuje atrybut w dół (inherit.go)
	max      int         // największa liczba całkowita (kindInt); 0 to bez górnej granicy
}

// labelMode mówi, jak kontrolka z wartością nosi etykietę.
type labelMode int

const (
	labelFor   labelMode = iota // <label for="…"> przy kontrolce
	labelOwn                    // kontrolka sama niesie etykietę
	labelGroup                  // grupa pól: nazwa grupy jako tekst z identyfikatorem
)

// element to wszystko, co rdzeń wie o jednym elemencie formatu. Pola funkcyjne są opcjonalne: brak znaczy
// „zachowanie wspólne”. To odpowiednik klasy bazowej z metodami wirtualnymi, tyle że w drugą stronę: rdzeń
// woła element, a element korzysta z pomocników rdzenia.
type element struct {
	// Format.
	attrs     map[string]attrSpec
	container bool     // przekazuje w dół atrybuty dziedziczone (inherit.go) i sam je przyjmuje
	children  []string // nazwy elementów; "@flow", "@control", "@top", "@bottom" i "@window" oznaczają grupy
	// root: plik zaczyna się od tego elementu (formularz).
	root bool
	// ownsState: biblioteka sama zmienia widoczność elementu (pasek postępu), więc nie pilnuje jej var.
	ownsState bool
	// top: element stoi na samej górze formularza, przed resztą treści, najwyżej raz (menu, pasek narzędzi).
	top bool
	// masthead: element stoi nad tytułem formularza, jako pierwszy na stronie (pasek aplikacji).
	masthead bool
	// bottom: element stoi na samym dole formularza, po całej treści, najwyżej raz (pasek stanu).
	bottom bool
	text   bool // element ma treść tekstową
	flow   bool // może stać wprost w formularzu, zakładce i grupie
	window bool // wypełnia okno sam: jedyne dziecko formularza (kreator, ADR 0057)
	// domain: kontrolka dziedzinowa (np. "qms"), nie ogólna (ADR 0059). Rdzeń jej nie zna, a ona korzysta tylko
	// z zestawu pomocników, który byłby API modułu dziedziny (TestDomainBoundary); pusty to słownik podstawowy.
	domain string
	// category: grupa elementu w palecie edytora (categories, ADR 0042 pkt 8); pusta dla części innych elementów
	// (kolumna, pozycja, strona kreatora) i dla formularza.
	category string
	control  bool // kontrolka z wartością
	rowScope bool // nazwy w środku należą do wiersza, a procedura dostaje numer wiersza
	// plainEvents: procedury elementu z rowScope, które nie dostają numeru wiersza.
	plainEvents []string
	// dialogs rejestruje okna, które element otwiera sam (przeglądanie listy wyboru), gdy formularz trafia do App.
	dialogs func(a *App, form *Form, n *Node, b *binding) error
	// innerNames: nazwy w środku nie należą ani do formularza, ani do wiersza tabeli (kolumny listy zapisów).
	innerNames bool
	// rowFields: pola, które szkielet dopisuje do struktury wiersza poza kolumnami.
	rowFields string
	// record: wartością pola wiersza jest zapis (struktura), a nie tekst, liczba czy data.
	record bool
	check  func(p *parser, n *Node)
	// asserts: reguły elementu w XPath 2.0 dla schematu XSD 1.1 (assert.go); te same, które sprawdza check.
	// formAsserts: reguły formularza (np. najwyżej jeden <debug>), stawiane na elemencie głównym.
	asserts, formAsserts []AssertInfo
	// doc: opis elementu dla edytorów i schematu (po angielsku, jedno–dwa zdania, bez znaczników); docs: opisy
	// atrybutów własnych elementu i doprecyzowania wspólnych (klucz "atrybut" albo "atrybut=wartość"), ważniejsze
	// niż opis wspólny z attrDocs (docs.go).
	doc  string
	docs map[string]string
	// defaults: wartość atrybutu z listy, gdy plik jej nie podaje (as="field"); tylko do opisu w słowniku, zachowanie
	// ustala kod elementu. Atrybut dziedziczony ma ją tylko na elemencie głównym: niżej brak znaczy „jak kontener”.
	defaults map[string]string

	// Strona programu.
	goType    reflect.Type             // typ pola w strukturze programu; nil, gdy element nie ma nazwy
	boolValue bool                     // wartość to prawda/fałsz, w pozostałych kontrolkach tekst
	cell      *cellCodec               // wartość jako pole wiersza, gdy nie jest tekstem
	bind      func(field any) *binding // field to wskaźnik na pole typu goType
	bindField func(field reflect.Value, name string, c Contract) (*binding, string)
	fieldType func(c Contract, name string) string // typ pola w szkielecie, gdy nie wynika z goType
	init      func(b *binding, n *Node, s staticState)
	// Atrybut, którego kopię init kładzie w polu programu (tekst komórki paska, wciśnięcie przycisku paska):
	// setAttr przenosi tam zmianę z Control.Set, a getAttr oddaje Control.Get to, co pole trzyma teraz, bo
	// program w Go zmienia pole wprost.
	setAttr func(b *binding, attr, raw string)
	getAttr func(b *binding, attr string) (string, bool)
	attach  func(rt *Runtime, n *Node, b *binding)        // po związaniu: element dostaje dostęp do okna
	valid   func(rt *Runtime, n *Node, value string) bool // czy program przyjmie taką wartość ze strony
	// Sprawdzanie wartości: problem dostaje niepusty zapis wartości, empty mówi o wartości, która nie jest
	// tekstem, a complete o elemencie złożonym (tabela) przed przyciskiem domyślnym.
	problem  func(rt *Runtime, n *Node, value string) string
	empty    func(b *binding) bool
	need     string // kod komunikatu o braku wartości; pusty: „Wypełnij to pole”
	complete func(rt *Runtime, n *Node, b *binding) bool
	// Tekst w komórce: tidy zamienia wpis na to, co dostaje program, pretty odwrotnie.
	tidy   func(n *Node, raw string) string
	pretty func(n *Node, value string) string
	// title podaje nazwę, pod którą użytkownik zna wartość (etykieta pozycji); pokazuje ją komórka poza edycją.
	title func(rt *Runtime, n *Node, value string) string
	// said podaje wartość do migawki (snapshot.go), gdy nie jest zwykłym tekstem; false: nie porównuje się jej.
	said func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool)
	// refs to nazwy kontrolek i części formularza, do których element się odwołuje; muszą w nim być.
	refs   func(n *Node) []string
	refTo  []string // rodzaje elementów, na które wolno wskazać; puste: dowolny
	accept func(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change
	event  func(rt *Runtime, n *Node, b *binding, arg string) // zdarzenie własne elementu (kind "element")
	// Ustawienia użytkownika (ADR 0011 pkt 15–16): keep oddaje układ i stan widoku do zapamiętania, restore
	// je przywraca (bez układu: wraca do pliku), settable mówi, czy w tym elemencie jest co ustawić.
	keep     func(rt *Runtime, n *Node, b *binding) (layout, view any)
	restore  func(rt *Runtime, n *Node, b *binding, layout, view json.RawMessage)
	settable func(n *Node) bool
	// Element, który pokazuje tylko część treści (zakładki, zwijana grupa): opens mówi, czy taki stan jest
	// możliwy, a reveal podaje stan, w którym widać dane dziecko.
	opens  func(n *Node, value string) bool
	reveal func(n, child *Node) string
	// Układ (ADR 0046): region staje w trybie auto obok innych takich, compound to pole złożone z kilku kontrolek
	// (stoi w kolumnie tytułów), a tabBody rysuje treść elementu jako kartę, bez własnej ramki i tytułu.
	region      bool
	compound    bool
	tabBody     func(r *renderer, n *Node, c ctx)
	tabBodyText func(t *texter, n *Node, w int) block
	// attrsFor zastępuje attrs, gdy lista atrybutów zależy od wartości innego atrybutu (rodzaj edytora
	// kolumny); attrHint dopowiada, czego brakuje, gdy atrybut nie jest dozwolony.
	attrsFor func(raw []xml.Attr) map[string]attrSpec
	attrHint func(key string) string
	// after działa po procedurach zmian i przed kliknięciem przycisku; false wstrzymuje kliknięcie.
	after     func(rt *Runtime, n *Node, b *binding, click bool) bool
	aside     bool // nazwany element w tabeli, który nie jest polem wiersza
	clickable bool // kliknięcie woła onclick
	// ownEventsOnly: element ma tylko własne zdarzenia, bez wspólnych z ADR 0045 (menu, pasek narzędzi i stanu, akcja wiersza).
	ownEventsOnly bool
	// press działa po kliknięciu dostępnego elementu, przed onclick (np. przycisk przełączany zmienia stan).
	press  func(rt *Runtime, n *Node, b *binding)
	noCell bool // kontrolka nie może stać w kolumnie tabeli
	// upload przyjmuje plik przysłany razem ze zdarzeniem zmiany; false znaczy, że plik odrzucono.
	upload func(b *binding, n *Node, name string, data []byte, loc locale) bool
	// download oddaje i-ty plik elementu, gdy użytkownik go otwiera.
	download func(b *binding, i int) (Attachment, bool)
	// getValue i setValue to wartość dla Window.Get i Window.Set (atrybut "value"), gdy nie jest polem Value
	// ani Text (np. plik jako Attachment); nil znaczy brak wartości.
	getValue func(b *binding) any
	setValue func(b *binding, n *Node, value any) error

	// preview zwraca wskaźnik na pole z przykładowymi danymi, gdy formularz działa bez programu (Preview).
	preview func(p *previewer, n *Node) any

	// Odbiorca HTML.
	leaf   bool // HTML elementu jest jednostką, którą serwer zdarzeń podmienia
	render func(r *renderer, n *Node, c ctx)
	input  func(r *renderer, ct control) // sam element z wartością; etykietę i błąd dokłada rdzeń
	label  func(r *renderer, n *Node) (mode labelMode, top bool)
	css    string
	js     string // fragment skryptu strony; korzysta z window.sform

	// Odbiorca tekstowy (text.go, ADR 0035): drawText rysuje cały element w szerokości w, drawTextInput samo
	// pole kontrolki z wartością (etykietę, podpowiedź i błąd dokłada rdzeń).
	drawText      func(t *texter, n *Node, w int, c textCtx) block
	drawTextInput func(t *texter, ct control, w int, c textCtx) block
}

var vocabulary = map[string]*element{}

func register(name string, e *element) {
	if _, dup := vocabulary[name]; dup {
		panic("sform: element registered twice: " + name)
	}
	addSharedEvents(e)
	vocabulary[name] = e
}

// allows mówi, czy element może zawierać element child.
func (e *element) allows(child string) bool {
	ch := vocabulary[child]
	for _, c := range e.children {
		if c == child || (c == "@flow" && ch.flow) || (c == "@control" && ch.control) || (c == "@top" && ch.top) || (c == "@bottom" && ch.bottom) || (c == "@window" && ch.window) {
			return true
		}
	}
	return false
}

// fragments składa fragmenty arkusza albo skryptu elementów w stałej kolejności.
func fragments(pick func(*element) string) string {
	var names []string
	for name, e := range vocabulary {
		if pick(e) != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	out := ""
	for _, name := range names {
		out += "\n" + pick(vocabulary[name])
	}
	return out
}

func elementCSS() string { return fragments(func(e *element) string { return e.css }) }
func elementJS() string  { return fragments(func(e *element) string { return e.js }) }

var (
	textLit = attrSpec{kind: kindText}
	textRef = attrSpec{kind: kindText, ref: true}
	boolLit = attrSpec{kind: kindBool}
	boolRef = attrSpec{kind: kindBool, ref: true}
	intLit  = attrSpec{kind: kindInt}
	name    = attrSpec{kind: kindName}
	event   = attrSpec{kind: kindEvent}
)

// intUpTo to liczba całkowita z górną granicą: atrybut, którego wartość rysunek powtarza (wiersze, miejsca po
// przecinku), nie może kazać serwerowi pracować bez końca.
func intUpTo(max int) attrSpec { return attrSpec{kind: kindInt, max: max} }

func enum(values ...string) attrSpec { return attrSpec{kind: kindEnum, enum: values} }

// names to atrybut z listą wartości z values, np. tools="copy clear".
func names(values ...string) attrSpec { return attrSpec{kind: kindList, enum: values} }

// badNames sprawdza listę wartości atrybutu names; pusty wynik znaczy, że lista jest dobra.
func badNames(as attrSpec, raw string) string {
	seen := map[string]bool{}
	for _, w := range strings.Fields(raw) {
		if !slices.Contains(as.enum, w) || seen[w] {
			return "values from: " + strings.Join(as.enum, ", ") + ", separated by spaces, each at most once"
		}
		seen[w] = true
	}
	return ""
}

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
var hints = map[string]attrSpec{"width": enum("narrow", "wide", "fill")}

// Atrybuty wspólne kontrolek z wartością.
var valueControl = attrs(stateAttrs, hints, map[string]attrSpec{
	"caption":  textRef,
	"hint":     textRef,
	"enabled":  lock(boolRef),
	"readonly": lock(boolRef),
	"required": boolLit,
	"update":   down(enum("commit", "typing")),
	"onchange": event,
	"captions": captionsAttr,
})

// Typ wspólny nazwanych kontenerów po stronie programu.
var panelType = reflect.TypeFor[Panel]()

func bindPanel(field any) *binding { return &binding{ctl: &field.(*Panel).Control} }

func init() {
	register("form", &element{
		defaults: map[string]string{"update": "commit", "layout": "auto"},
		doc:      "The root of a form file: one window of the program with its controls.",
		docs: map[string]string{
			"caption":        "The title of the window.",
			"oncreate":       "The procedure called once, after the form is loaded, to fill it.",
			"onshow":         "The procedure called every time the window is shown.",
			"startover":      "Whether the form is made anew every time it opens, forgetting what the user typed, instead of keeping its state after closing.",
			"pin":            "Whether the window has the pin that keeps the user's column layout and similar settings; set false to leave it out.",
			"focus":          "The name of the control that has the cursor when the window opens.",
			"width":          "How wide the form is.",
			"width=wide":     "Room for a wide table.",
			"width=full":     "The whole width of the window; the fields keep their own widths.",
			"events":         "How the form finds the procedures of elements that do not name them.",
			"events=by-name": "An element without onclick calls the procedure named after it, such as SaveClick; the program decides which ones it has.",
			"spellingswitch": "Whether the user gets a switch in the window header that turns spell checking on and off.",
			"copyable":       "Whether the user can copy the whole form as text, with an icon in its header.",
		},
		attrs: map[string]attrSpec{
			"name": required(name), "caption": textRef, "oncreate": event, "onshow": event, "update": down(enum("commit", "typing")),
			"startover": boolLit, "pin": boolLit, "focus": textLit, "spelling": boolLit, "spellingswitch": boolLit,
			"width":    enum("wide", "full"), // wide: miejsce na szeroką tabelę; full: cała szerokość okna (pola zachowują swoją)
			"copyable": boolLit,
			"events":   enum("by-name"), // brak onclick znaczy {Name}Click (opt-in)
			"layout":   enum(layouts...), "fixed": fixedAttr, "captions": captionsAttr,
		},
		children: []string{"@top", "@flow", "@bottom", "@window"}, container: true, root: true,
		check: func(p *parser, n *Node) {
			for _, ch := range n.Children {
				if vocabulary[ch.Kind].window && len(n.Children) > 1 {
					p.fail(n.Line, CodeConflict, "<%s> fills its window: it must be the only element of the form", ch.Kind)
				}
			}
		},
	})
}

// splitMasthead oddziela elementy znad tytułu od reszty dzieci formularza; reszta to płytka kopia węzła.
func splitMasthead(n *Node) (head []*Node, rest *Node) {
	cp := *n
	cp.Children = nil
	for _, ch := range n.Children {
		if vocabulary[ch.Kind].masthead {
			head = append(head, ch)
		} else {
			cp.Children = append(cp.Children, ch)
		}
	}
	return head, &cp
}
