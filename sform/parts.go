package sform

import (
	"strconv"
	"strings"
)

// Części wspólne elementów, które pokazują listę od programu i wołają własne zdarzenia (powiązania, wskaźniki,
// uwagi): obudowa z tytułem, napis pustej listy, przycisk zdarzenia elementu (data-sf-act) i wywołanie
// procedury z atrybutu. Każdy następny taki element składa się z tych samych części.

// partOpen otwiera obudowę elementu z tytułem z caption (albo nazwą dla czytnika z komunikatu aria) i mówi, czy
// element jest dostępny. Zdarzenia elementu przyjmuje rdzeń tylko wtedy, gdy element był widoczny i dostępny.
func (r *renderer) partOpen(n *Node, c ctx, class, aria string) bool {
	visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	label, hasLabel := r.st.textProp(n, "caption")
	r.tag("div", a("class", class), a("id", r.id(n)), a("data-sf-node", n.Key), on("hidden", !visible), a("role", "group"),
		when(hasLabel, a("aria-labelledby", r.id(n)+"-label")), when(!hasLabel, a("aria-label", r.message(aria))))
	if hasLabel {
		r.tag("div", a("class", "sf-part-label"), a("id", r.id(n)+"-label"))
		r.esc(label)
		r.end("div")
	}
	return enabled
}

// partNone pisze napis pustej listy.
func (r *renderer) partNone(class, msg string) {
	r.tag("div", a("class", class))
	r.esc(r.message(msg))
	r.end("div")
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
	i := -1
	if rest != "" {
		n := 0
		for _, c := range rest {
			if c < '0' || c > '9' || n > count {
				return verb, -1
			}
			n = n*10 + int(c-'0')
		}
		if n < count {
			i = n
		}
	}
	return verb, i
}
