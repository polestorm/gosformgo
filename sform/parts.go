package sform

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

// Części wspólne elementów, które pokazują listę od programu i wołają własne zdarzenia (powiązania, wskaźniki,
// uwagi): obudowa z tytułem, napis pustej listy, przycisk zdarzenia elementu (data-sf-act) i wywołanie
// procedury z atrybutu. Każdy następny taki element składa się z tych samych części.

// of to wartość kontrolki n w oknie, a w podglądzie bez programu pusta wartość tego typu (nigdy nil), więc
// rysowanie i tekst nie muszą sprawdzać, czy okno ma program.
func of[T any](st state, n *Node) *T {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*T)
	}
	return new(T)
}

// boundField daje pole programu jako B (wskaźnik na pole albo interfejs elementu z wierszami); pole, którego nie
// ma albo którego nie da się wskazać, daje false.
func boundField[B any](field reflect.Value) (B, bool) {
	var zero B
	if !field.IsValid() || !field.CanAddr() {
		return zero, false
	}
	b, ok := field.Addr().Interface().(B)
	return b, ok
}

// missingField to komunikat dla programisty o polu elementu z wierszami, którego brak albo ma zły typ wiersza:
// jeden kształt dla tabeli, listy z wyszukiwaniem, kalendarza, drzewa i wykresu; has mówi, czego wymaga R.
func missingField(name, goType, has string) string {
	return "missing field: " + name + " sform." + goType + ", where the struct R has " + has
}

// clickable czyta widoczność i dostępność elementu i zapisuje w obrazie strony, czy wolno przyjąć jego zdarzenia:
// tylko gdy był pokazany, widoczny i dostępny. Każdy element ze zdarzeniami rysuje się przez to miejsce (albo przez
// partOpen), żeby to, co strona może kliknąć, zgadzało się z tym, co narysowano.
func (r *renderer) clickable(n *Node, c ctx) (visible, enabled bool) {
	visible, enabled = r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	return visible, enabled
}

// partOpen otwiera obudowę elementu z tytułem z caption (albo nazwą dla czytnika z komunikatu aria) i mówi, czy
// element jest dostępny. Zdarzenia elementu przyjmuje rdzeń tylko wtedy, gdy element był widoczny i dostępny.
func (r *renderer) partOpen(n *Node, c ctx, class, aria string) bool {
	_, enabled := r.clickable(n, c)
	r.partBox(n, class, r.id(n), r.message(aria))
	return enabled
}

// partBox otwiera obudowę elementu bez własnych zdarzeń (role="group") z tytułem z caption, a bez niego z nazwą
// dla czytnika aria; id może być puste, gdy identyfikator nosi lista w środku. Mówi, czy jest tytuł.
func (r *renderer) partBox(n *Node, class, id, aria string, extra ...attr) bool {
	label, hasLabel := r.st.textProp(n, "caption")
	attrs := append([]attr{a("class", class), opt("id", id), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)),
		a("role", "group"), when(hasLabel, a("aria-labelledby", r.id(n)+"-label")), when(!hasLabel, opt("aria-label", aria))}, extra...)
	r.tag("div", attrs...)
	if hasLabel {
		r.partLabel(n, label)
	}
	return hasLabel
}

// partLabel pisze tytuł elementu, na który wskazuje aria-labelledby obudowy albo listy.
func (r *renderer) partLabel(n *Node, label string) {
	r.tag("div", a("class", "sf-part-label"), a("id", r.id(n)+"-label"))
	r.esc(label)
	r.end("div")
}

// partNone pisze napis pustej listy.
func (r *renderer) partNone(class, msg string) {
	r.tag("div", a("class", class))
	r.esc(r.message(msg))
	r.end("div")
}

// Protokół „collect”: element z kilku pól nosi w data-sf-text stan jako JSON, strona przysyła ten sam kształt
// z wpisanymi zmianami (data-sf-collect składa go z pól data-sf-part; bez niego składa go skrypt elementu).
// Obie strony kontraktu stoją tutaj: sentOpen przy rysowaniu, decodeSent przy odbiorze.

// sentOpen otwiera obudowę elementu z kilku pól ze stanem sent w data-sf-text.
func (r *renderer) sentOpen(class string, ct control, sent any, collect bool) {
	text, _ := json.Marshal(sent)
	r.tag("div", a("class", class), a("id", ct.id), a("role", "group"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), a("data-sf-text", string(text)), when(collect, a("data-sf-collect", "")))
	r.b.WriteString("\n")
}

// decodeSent czyta stan przysłany przez stronę w kształcie z sentOpen; tylko od elementu, który narysowano jako
// edytowalny. Inny kształt albo element tylko do odczytu daje false.
func decodeSent[T any](values map[string]any, n *Node, seen *snapshot) (sent T, ok bool) {
	raw, ok := values[n.Key].(string)
	if !ok || !seen.editable[n.Key] || json.Unmarshal([]byte(raw), &sent) != nil {
		return sent, false
	}
	return sent, true
}

// messageRow to wiersz tabeli z jednym komunikatem na całą szerokość, zamiast wierszy danych: brak wierszy
// (sf-empty) albo błąd źródła (sf-error, ogłaszany czytnikom ekranu jako alert).
func (r *renderer) messageRow(class string, span int, text string) {
	r.tag("tr")
	if class == "sf-error" {
		r.tag("td", a("colspan", strconv.Itoa(span)), a("class", class), a("role", "alert"))
	} else {
		r.tag("td", a("colspan", strconv.Itoa(span)), a("class", class))
	}
	r.esc(text)
	r.b.WriteString("</td></tr>\n")
}

// actButton to przycisk, który woła zdarzenie elementu n z treścią arg.
func (r *renderer) actButton(n *Node, class, arg, icon, text string, enabled bool) {
	r.tag("button", a("type", "button"), a("class", class), a("data-sf-act", n.Key), a("data-sf-arg", arg), on("disabled", !enabled))
	r.icon(icon)
	r.esc(text)
	r.end("button")
}

// callOn woła procedurę z atrybutu zdarzenia, gdy plik ją podaje.
func callOn(rt *Runtime, n *Node, attr string) bool {
	h, ok := n.attrs[attr]
	if ok {
		rt.call(h.Raw)
	}
	return ok
}

// actArg rozdziela treść zdarzenia elementu: "open:3" daje "open" i 3; indeks spoza [0, count) daje -1.
func actArg(arg string, count int) (string, int) {
	verb, rest, _ := strings.Cut(arg, ":")
	if i, ok := eventIndex(rest, count); ok {
		return verb, i
	}
	return verb, -1
}

// eventIndex czyta numer pozycji przysłany przez stronę: same cyfry (bez znaku, spacji i „+”, które przepuszcza
// strconv.Atoi) i tylko z [0, count). Strona wybiera wyłącznie spośród pozycji, które program jej pokazał,
// więc każde zdarzenie elementu z numerem wiersza, pliku albo zapisu czyta go tędy.
func eventIndex(s string, count int) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' || n > count {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, n < count
}
