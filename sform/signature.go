package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Element <signature>: miejsce na podpis osoby pod treścią formularza (ADR 0030). Kto podpisuje, sprawdza
// program; biblioteka pilnuje kompletu pól i tego, czy podpisana treść się nie zmieniła.

//go:embed assets/signature.css
var signatureCSS string

//go:embed assets/signature.js
var signatureJS string

// Signature is the program side of <signature>: who signed, when and what it means. The procedure named by
// onsign checks the person, for example by asking for a password in a dialog, and calls Sign. To show a
// signature kept elsewhere set the fields directly.
//
// This is not an electronic signature in the sense of the law on its own: identity, storage and protection
// belong to the program.
type Signature struct {
	By      string // the name of the person; empty means that nobody has signed
	Role    string // optional, such as a position
	At      time.Time
	Meaning string // the statement that was signed
	// Content holds the covered values as they were when the person signed. When they change, the signature
	// stops being valid; when they come back, it is valid again.
	Content Snapshot
	Control

	statement func() string
	parts     []string
	rt        *Runtime
}

// Sign signs now, with the statement and the covered content as the form shows them. It panics when the
// covered part has a grid with a Source: the form holds one page of it, so the rest could change unnoticed.
func (s *Signature) Sign(by, role string) {
	s.By, s.Role, s.At = by, role, clock()
	if s.rt != nil {
		s.Meaning, s.Content = s.statement(), nil
		if s.parts != nil {
			for _, n := range s.rt.compared(s.parts) {
				if b := s.rt.bound[n.Key]; b != nil {
					if t, ok := b.ext.(gridBinding); ok && t.hasSource() {
						panic("sform: a signature cannot cover the grid " + n.Key + ", because it has a Source")
					}
				}
			}
			s.Content = s.rt.take(s.parts)
		}
	}
}

// Clear removes the signature.
func (s *Signature) Clear() {
	s.By, s.Role, s.Meaning, s.At, s.Content = "", "", "", time.Time{}, nil
}

// Valid reports whether someone has signed and the covered content is still the same.
func (s *Signature) Valid() bool { return s.By != "" && len(s.Changes()) == 0 }

// Changes returns what has changed in the covered content since it was signed.
func (s *Signature) Changes() []Change {
	if s.By == "" || s.rt == nil || s.parts == nil {
		return nil
	}
	return s.rt.changes(s.Content, s.parts)
}

// covered to nazwy części formularza, pod którymi stoi podpis.
func covered(n *Node) []string {
	raw, ok := n.attrs["covers"]
	if !ok {
		return nil
	}
	out := strings.Split(raw.Raw, ",")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}

func init() {
	base := attrs(valueControl, map[string]attrSpec{"name": required(name), "meaning": textRef, "covers": textLit, "onsign": required(event)})
	for _, key := range []string{"update", "onchange"} {
		delete(base, key)
	}
	register("signature", &element{
		doc: "A place for one person's signature under the content of the form. The program checks who signs.",
		docs: map[string]string{
			"meaning": "The statement the person signs, such as Approved.",
			"covers":  "The names of the parts of the form the signature stands under, separated by spaces. When their content changes, the signature is no longer valid.",
			"onsign":  "The procedure called when the user signs.",
		},
		attrs: base,
		flow:  true, control: true, leaf: true, noCell: true,
		refs:   covered,
		goType: reflect.TypeFor[Signature](),
		bind:   func(field any) *binding { p := field.(*Signature); return &binding{ctl: &p.Control, ext: p} },
		attach: func(rt *Runtime, n *Node, b *binding) {
			p := b.ext.(*Signature)
			p.rt, p.parts = rt, covered(n)
			p.statement = func() string { text, _ := rt.textProp(n, "meaning"); return text }
		},
		empty: func(b *binding) bool { return !b.ext.(*Signature).Valid() },
		need:  "missing-signature",
		said:  func(*Runtime, *Node, *binding) (SnapshotField, bool) { return SnapshotField{}, false }, // podpis nie jest treścią
		event: func(rt *Runtime, n *Node, b *binding, _ string) {
			// Podpisuje się komplet: pola sprawdza to samo, co przycisk domyślny. Inne podpisy nie przeszkadzają.
			if b.ext.(*Signature).Valid() || !rt.complete(rt.render(), func(m *Node) bool { return m.Kind != n.Kind }) {
				return
			}
			rt.call(n.attrs["onsign"].Raw)
		},
		input: inputSignature, drawTextInput: textSignature,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, false },
		css:   signatureCSS, js: signatureJS,
	})
}

func inputSignature(r *renderer, ct control) {
	n := ct.n
	s := &Signature{}
	if rt, ok := r.st.(*Runtime); ok {
		s = rt.bound[n.Key].ext.(*Signature)
	}
	changes := s.Changes()
	signed, valid := s.By != "", s.By != "" && len(changes) == 0
	usable := ct.enabled && !ct.readonly && !valid
	r.snap.clickable[n.Key] = usable && r.snap.shown[n.Key]
	class := "sf-signature"
	if signed && !valid {
		class += " sf-signature-void"
	}
	r.tag("div", a("class", class), a("id", ct.id), a("role", "group"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()))
	meaning := s.Meaning
	if !signed {
		meaning = r.text(n, "meaning")
	}
	if meaning != "" {
		r.tag("div", a("class", "sf-signature-meaning"))
		r.esc(meaning)
		r.end("div")
	}
	if signed {
		// Po podpisaniu przycisk znika; jego identyfikator dostaje podpis, więc kursor zostaje w tym miejscu.
		r.tag("div", a("class", "sf-signature-by"), when(!usable, a("id", ct.id+"-sign")), when(!usable, a("tabindex", "-1")))
		r.tag("span", a("class", "sf-signature-name"))
		r.esc(s.By)
		r.end("span")
		if s.Role != "" {
			r.tag("span")
			r.esc(s.Role)
			r.end("span")
		}
		r.tag("time", a("datetime", s.At.Format(time.RFC3339)))
		r.esc(s.At.Format(r.st.loc().dateLayout() + " 15:04"))
		r.end("time")
		r.end("div")
	}
	if signed && !valid {
		r.tag("div", a("class", "sf-signature-why"))
		r.esc(r.message("signature-void") + ": " + strings.Join(changedFields(changes), ", "))
		r.end("div")
	}
	if usable {
		text := "sign"
		if signed {
			text = "sign-again"
		}
		r.tag("button", a("type", "button"), a("class", "sf-button"), a("id", ct.id+"-sign"), a("data-sf-sign", n.Key), when(ct.err != "", a("aria-invalid", "true")))
		r.esc(r.message(text))
		r.end("button")
	} else if !signed {
		r.tag("div", a("class", "sf-signature-none"))
		r.esc(r.message("not-signed"))
		r.end("div")
	}
	r.end("div")
}

// textSignature: znaczenie podpisu, a pod nim kto i kiedy podpisał, dlaczego podpis jest nieważny albo przycisk.
func textSignature(t *texter, ct control, w int, c textCtx) block {
	n := ct.n
	s := &Signature{}
	if rt, ok := t.st.(*Runtime); ok {
		s = rt.bound[n.Key].ext.(*Signature)
	}
	changes := s.Changes()
	signed, valid := s.By != "", s.By != "" && len(changes) == 0
	meaning := s.Meaning
	if !signed {
		meaning = t.text(n, "meaning")
	}
	var out block
	if meaning != "" {
		out = wrap(meaning, w)
	}
	if signed {
		who := []string{s.By}
		if s.Role != "" {
			who = append(who, s.Role)
		}
		who = append(who, s.At.Format(t.st.loc().dateLayout()+" 15:04"))
		out = append(out, wrap(strings.Join(who, ", "), w)...)
	}
	if signed && !valid {
		out = append(out, t.paintAll(styleDanger, wrap(t.g.err+" "+t.msg("signature-void")+": "+strings.Join(changedFields(changes), ", "), w))...)
	}
	switch {
	case ct.enabled && !ct.readonly && !valid && signed:
		out = append(out, t.cut(t.g.button+t.msg("sign-again")+t.g.buttonEnd, w))
	case ct.enabled && !ct.readonly && !valid:
		out = append(out, t.cut(t.g.button+t.msg("sign")+t.g.buttonEnd, w))
	case !signed:
		out = append(out, t.cut(t.msg("not-signed"), w))
	}
	return out
}

// changedFields to nazwy pól zmienionych od podpisu, każda raz, w kolejności zmian.
func changedFields(changes []Change) []string {
	var names []string
	for _, c := range changes {
		if !slices.Contains(names, c.Field) {
			names = append(names, c.Field)
		}
	}
	return names
}
