package sform

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

// Common parts of elements that show a list from the program and call their own events (links, indicators,
// remarks): a casing with a title, the empty-list caption, the element's event button (data-sf-act) and the call of
// the procedure from the attribute. Every further such element is made of the same parts.

// of is the value of control n in the window, and in a preview without a program an empty value of this type (never
// nil), so drawing and text need not check whether the window has a program.
func of[T any](st state, n *Node) *T {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*T)
	}
	return new(T)
}

// boundField gives the program field as B (a pointer to the field or the interface of an element with rows); a field
// that does not exist or cannot be pointed to gives false.
func boundField[B any](field reflect.Value) (B, bool) {
	var zero B
	if !field.IsValid() || !field.CanAddr() {
		return zero, false
	}
	b, ok := field.Addr().Interface().(B)
	return b, ok
}

// missingField is the message for the programmer about a field of an element with rows that is missing or has a wrong
// row type: one shape for the grid, the list with search, the calendar, the tree and the chart; has says what R requires.
func missingField(name, goType, has string) string {
	return "missing field: " + name + " sform." + goType + ", where the struct R has " + has
}

// clickable reads the visibility and availability of an element and records in the page snapshot whether its events
// may be accepted: only when it was shown, visible and available. Every element with events is drawn through this
// place (or through partOpen), so that what the page can click agrees with what was drawn.
func (r *renderer) clickable(n *Node, c ctx) (visible, enabled bool) {
	visible, enabled = r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	return visible, enabled
}

// partOpen opens the casing of an element with the title from caption (or a name for the reader from the aria
// message) and tells whether the element is available. The core accepts the element's events only when the element
// was visible and available.
func (r *renderer) partOpen(n *Node, c ctx, class, aria string) bool {
	_, enabled := r.clickable(n, c)
	r.partBox(n, class, r.id(n), r.message(aria))
	return enabled
}

// partBox opens the casing of an element without its own events (role="group") with the title from caption, and
// without it with an aria name for the reader; id may be empty when the list inside carries the identifier. It tells
// whether there is a title.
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

// partLabel writes the element title that aria-labelledby of the casing or of the list points to.
func (r *renderer) partLabel(n *Node, label string) {
	r.tag("div", a("class", "sf-part-label"), a("id", r.id(n)+"-label"))
	r.esc(label)
	r.end("div")
}

// partNone writes the empty-list caption.
func (r *renderer) partNone(class, msg string) {
	r.tag("div", a("class", class))
	r.esc(r.message(msg))
	r.end("div")
}

// The "collect" protocol: an element made of several fields carries its state as JSON in data-sf-text, the page sends
// back the same shape with the typed changes (data-sf-collect assembles it from the data-sf-part fields; without it the
// element's script assembles it). Both sides of the contract stand here: sentOpen when drawing, decodeSent when
// receiving.

// sentOpen opens the casing of an element made of several fields with the sent state in data-sf-text.
func (r *renderer) sentOpen(class string, ct control, sent any, collect bool) {
	text, _ := json.Marshal(sent)
	r.tag("div", a("class", class), a("id", ct.id), a("role", "group"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), a("data-sf-text", string(text)), when(collect, a("data-sf-collect", "")))
	r.b.WriteString("\n")
}

// decodeSent reads the state sent by the page in the shape from sentOpen; only from an element drawn as
// editable. Another shape or a read-only element gives false.
func decodeSent[T any](values map[string]any, n *Node, seen *snapshot) (sent T, ok bool) {
	raw, ok := values[n.Key].(string)
	if !ok || !seen.editable[n.Key] || json.Unmarshal([]byte(raw), &sent) != nil {
		return sent, false
	}
	return sent, true
}

// messageRow is a table row with one message across the whole width, instead of data rows: no rows
// (sf-empty) or a source error (sf-error, announced to screen readers as an alert).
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

// actButton is a button that calls the event of element n with the content arg.
func (r *renderer) actButton(n *Node, class, arg, icon, text string, enabled bool) {
	r.tag("button", a("type", "button"), a("class", class), a("data-sf-act", n.Key), a("data-sf-arg", arg), on("disabled", !enabled))
	r.icon(icon)
	r.esc(text)
	r.end("button")
}

// callOn calls the procedure from the event attribute, when the file gives one.
func callOn(rt *Runtime, n *Node, attr string) bool {
	h, ok := n.attrs[attr]
	if ok {
		rt.call(h.Raw)
	}
	return ok
}

// actArg splits the content of an element event: "open:3" gives "open" and 3; an index outside [0, count) gives -1.
func actArg(arg string, count int) (string, int) {
	verb, rest, _ := strings.Cut(arg, ":")
	if i, ok := eventIndex(rest, count); ok {
		return verb, i
	}
	return verb, -1
}

// eventIndex reads the position index sent by the page: digits only (without a sign, a space and "+", which
// strconv.Atoi lets through) and only from [0, count). The page chooses only among the positions the program showed
// it, so every element event with a row, file or record index reads it this way.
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
