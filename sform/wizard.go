package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strconv"
)

// Element <wizard> i jego kroki <page> (nazwa <step> należy do stopni skali w <matrix>) (ADR 0057): kreator jest jedyną treścią okna, stoi prawie na cały ekran na
// szarym tle jak okno modalne. Części stałe rysuje biblioteka, tak samo w każdym kreatorze: licznik „Krok 2 z 4”
// i ścieżkę etapów (to samo stageList co <stages>), tytuł, opis i ikonę kroku, obszar kroku, stopkę z nazwą
// i wersją programu, odnośnikiem i przyciskami Wstecz, Dalej, Zakończ, Anuluj.
//
// Na stronie stoją wszystkie widoczne kroki, a bieżący jest jedynym nieukrytym: przejście to zwykła zmiana
// widoczności kontenera, a pól innych kroków nie widać, więc nie są sprawdzane ani zmieniane. Każdy krok niesie
// swój nagłówek i stopkę, żeby po przejściu nic poza widocznością nie musiało się zmieniać. Dalej sprawdza pola
// bieżącego kroku, Zakończ też, i dopiero wtedy woła program.

//go:embed assets/wizard.css
var wizardCSS string

// Wizard is the program side of <wizard>. Step is the name of the current <page>; "" means the first visible
// one. Before the wizard moves, To holds the step it is about to show and onstep is called: the program may
// change To to go elsewhere, such as past a step that does not apply, or set it to "" to stay.
type Wizard struct {
	Step string
	To   string
	Control
}

// WebLink is an address with the text to show for it.
type WebLink struct {
	URL, Caption string
}

func init() {
	register("wizard", &element{
		doc: "A wizard: steps the user goes through one at a time with Back, Next, Finish and Cancel. It is the only content of its window.",
		docs: map[string]string{
			"onstep":      "The procedure called before the wizard moves to another step; the program may send it elsewhere or keep it.",
			"onfinish":    "The procedure called when the user finishes, after the fields of the last step are checked.",
			"oncancel":    "The procedure called when the user cancels; without it the window closes.",
			"link":        "An address shown in the footer of every step, such as the help page.",
			"linkcaption": "The text of the link; the address when not given.",
		},
		attrs: map[string]attrSpec{"name": required(name), "onstep": event, "onfinish": event, "oncancel": event,
			"link": textRef, "linkcaption": textRef, "enabled": lock(boolRef), "readonly": lock(boolRef)},
		formAsserts: []AssertInfo{{Test: `not(wizard) or count(*[namespace-uri() != 'urn:polestorm:sform:data']) = 1`, Code: CodeConflict, Message: `<wizard> fills its window: it must be the only element of the form`}},
		children:    []string{"page"}, window: true, container: true,
		check: func(p *parser, n *Node) {
			if len(n.Children) < 2 {
				p.fail(n.Line, CodeMissingAttribute, "a <wizard> needs at least two <page> elements")
			}
		},
		asserts: []AssertInfo{{Test: `count(page) >= 2`, Code: CodeMissingAttribute, Message: `a <wizard> needs at least two <page> elements`}},
		goType:  reflect.TypeFor[Wizard](),
		bind:    func(field any) *binding { p := field.(*Wizard); return &binding{ctl: &p.Control, ext: p} },
		preview: func(*previewer, *Node) any { return &Wizard{} },
		event:   wizardEvent,
		render:  renderWizard, drawText: textWizard, css: wizardCSS,
	})
	register("page", &element{
		doc: "One step of a wizard; its caption is the title of the step.",
		docs: map[string]string{
			"caption": "The title of the step.",
			"hint":    "A sentence under the title that says what the step is for.",
			"icon":    "The meaning of the picture shown with the title of the step.",
		},
		attrs:    attrs(iconAttr, layoutAttrs, map[string]attrSpec{"name": required(name), "caption": required(textRef), "hint": textRef, "visible": boolRef}),
		children: []string{"@flow"}, container: true, region: true,
		goType: panelType, bind: bindPanel,
		render:   func(r *renderer, n *Node, c ctx) { r.arrange(n, c) }, // krok rysuje kreator; sam nie stoi nigdzie indziej
		drawText: func(t *texter, n *Node, w int, _ textCtx) block { return t.arrange(n, w) },
	})
}

// steps to kroki, które program w tej chwili pokazuje, w kolejności pliku.
func wizardSteps(st state, n *Node) []*Node {
	var out []*Node
	for _, s := range n.Children {
		if st.boolProp(s, "visible", true) {
			out = append(out, s)
		}
	}
	return out
}

func wizardOf(st state, n *Node) *Wizard {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Wizard)
	}
	return &Wizard{}
}

// current daje numer bieżącego kroku wśród widocznych; krok ukryty albo nieznany to pierwszy.
func current(steps []*Node, name string) int {
	return max(slices.IndexFunc(steps, func(s *Node) bool { return s.attrs["name"].Raw == name }), 0)
}

func inside(root, n *Node) bool {
	if root == n {
		return true
	}
	return slices.ContainsFunc(root.Children, func(ch *Node) bool { return inside(ch, n) })
}

// wizardEvent: back, next, finish, cancel, a z klawiatury Enter (Dalej albo Zakończ) i Esc (Anuluj).
func wizardEvent(rt *Runtime, n *Node, b *binding, arg string) {
	w := b.ext.(*Wizard)
	steps := wizardSteps(rt, n)
	at := current(steps, w.Step)
	check := func() bool { return rt.complete(rt.render(), func(m *Node) bool { return inside(steps[at], m) }) }
	switch arg {
	case "back":
		if at > 0 {
			rt.moveWizard(n, w, steps[at-1])
		}
	case "next":
		if at+1 < len(steps) && check() {
			rt.moveWizard(n, w, steps[at+1])
		}
	case "finish":
		if at == len(steps)-1 && check() {
			callOn(rt, n, "onfinish")
			if !rt.wizardBlocked() {
				rt.closeWith("finish")
			}
		}
	case "cancel":
		// Przy wpisanych danych najpierw pytanie (ADR 0057, ADR 0040); odmowa, domyślna, zostawia kreator.
		if rt.dirty.Load() && !rt.ask(Question{Text: rt.locale().msg("discard")}, "") {
			return
		}
		callOn(rt, n, "oncancel")
		rt.closeWith("cancel")
	}
}

// moveWizard pyta program (onstep) i przechodzi do kroku z To, o ile to krok widoczny; kursor staje w pierwszym
// polu nowego kroku.
func (rt *Runtime) moveWizard(n *Node, w *Wizard, to *Node) {
	w.To = to.attrs["name"].Raw
	callOn(rt, n, "onstep")
	steps := wizardSteps(rt, n)
	i := slices.IndexFunc(steps, func(s *Node) bool { return s.attrs["name"].Raw == w.To && w.To != "" })
	w.To = ""
	if i < 0 {
		return
	}
	w.Step = steps[i].attrs["name"].Raw
	for _, m := range rt.form.order {
		if b := rt.bound[m.Key]; b != nil && vocabulary[m.Kind].control && inside(steps[i], m) {
			b.ctl.SetFocus()
			return
		}
	}
}

// wizardBlocked: po onfinish któreś pole ma komunikat programu, więc okno zostaje otwarte.
func (rt *Runtime) wizardBlocked() bool {
	for _, b := range rt.bound {
		if b.ctl != nil && b.ctl.Error != "" {
			return true
		}
	}
	return false
}

// wizardLink: odnośnik kreatora z atrybutów albo, bez nich, odnośnik programu (App.HelpLink).
func wizardLink(st state, n *Node) WebLink {
	var l WebLink
	if rt, ok := st.(*Runtime); ok && rt.app != nil {
		l = rt.app.HelpLink
	}
	if url, ok := st.textProp(n, "link"); ok {
		l.URL = url
	}
	if text, ok := st.textProp(n, "linkcaption"); ok {
		l.Caption = text
	}
	if l.Caption == "" {
		l.Caption = l.URL
	}
	return l
}

func renderWizard(r *renderer, n *Node, c ctx) {
	steps := wizardSteps(r.st, n)
	at := current(steps, wizardOf(r.st, n).Step)
	enabled := r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && enabled
	var items []Item
	for _, s := range steps {
		items = append(items, Item{Value: s.attrs["name"].Raw, Caption: r.text(s, "caption")})
	}
	name, version := appIdentity(r.st)
	link := wizardLink(r.st, n)
	r.tag("div", a("class", "sf-wizard"), a("data-sf-node", n.Key))
	r.b.WriteString("\n")
	// Na stronie stoi każdy krok z pliku, także ten, który program teraz ukrywa: pokaże go później samą zmianą
	// widoczności. Nagłówek (licznik, ścieżka) i stopka (przyciski) zależą od tego, które kroki są widoczne, więc
	// są częściami podmienianymi osobno (part); pola kroku zostają nietknięte.
	for _, s := range n.Children {
		i := slices.Index(steps, s)
		shown := i >= 0 && i == at
		r.snap.hidden[s.Key] = !shown
		id := r.id(s)
		r.tag("section", a("class", "sf-wizard-step"), a("data-sf-vis", s.Key), on("hidden", !shown), a("aria-labelledby", id+"-title"))
		r.part(s, "head", "div", "sf-wizard-head", func() {
			if i < 0 {
				return
			}
			r.tag("div", a("class", "sf-wizard-count"))
			r.esc(r.message("step") + " " + strconv.Itoa(i+1) + " " + r.message("step-of") + " " + strconv.Itoa(len(steps)))
			r.end("div")
			r.tag("div", a("class", "sf-wizard-path"))
			r.stageList(s, items, items[i].Value, "", false)
			r.end("div")
			r.tag("h2", a("class", "sf-wizard-title"), a("id", id+"-title"))
			r.icon(r.lit(s, "icon"))
			r.esc(items[i].Caption)
			r.end("h2")
			if hint := r.text(s, "hint"); hint != "" {
				r.tag("p", a("class", "sf-wizard-hint"))
				r.esc(hint)
				r.end("p")
			}
		})
		r.tag("div", a("class", "sf-wizard-body"))
		r.arrange(s, ctx{fallback: r.text(s, "caption"), shown: c.shown && shown})
		r.end("div")
		r.part(s, "foot", "div", "sf-wizard-foot", func() {
			if i < 0 {
				return
			}
			r.tag("span", a("class", "sf-wizard-app"))
			r.esc(name)
			if version != "" {
				r.b.WriteString(` <span class="sf-wizard-version">`)
				r.esc(version)
				r.b.WriteString("</span>")
			}
			r.end("span")
			if link.URL != "" {
				r.tag("a", a("class", "sf-wizard-link"), a("href", link.URL), a("target", "_blank"), a("rel", "noopener"))
				r.icon("help")
				r.esc(link.Caption)
				r.end("a")
			}
			r.tag("span", a("class", "sf-wizard-buttons"))
			button := func(arg, class, icon, text string, on2 bool, extra ...attr) {
				r.tag("button", with([]attr{a("type", "button"), a("class", class), a("data-sf-act", n.Key), a("data-sf-arg", arg),
					on("disabled", !enabled || !on2)}, extra...)...)
				r.icon(icon)
				r.esc(text)
				r.end("button")
			}
			button("back", "sf-button", "left", r.message("wizard-back"), i > 0)
			if i < len(steps)-1 {
				button("next", "sf-button sf-primary", "right", r.message("wizard-next"), true, a("data-default", ""))
			} else {
				button("finish", "sf-button sf-primary", "success", r.message("wizard-finish"), true, a("data-default", ""))
			}
			button("cancel", "sf-button", "cancel", r.message("wizard-cancel"), true, a("data-cancel", ""))
			r.end("span")
		})
		r.end("section")
	}
	r.end("div")
}

// textWizard: licznik i ścieżka etapów, tytuł i opis kroku, pola bieżącego kroku, stopka z przyciskami.
func textWizard(t *texter, n *Node, w int, _ textCtx) block {
	steps := wizardSteps(t.st, n)
	at := current(steps, wizardOf(t.st, n).Step)
	var items []Item
	for _, s := range steps {
		items = append(items, Item{Value: s.attrs["name"].Raw, Caption: t.text(s, "caption")})
	}
	s := steps[at]
	out := block{t.cut(t.msg("step")+" "+strconv.Itoa(at+1)+" "+t.msg("step-of")+" "+strconv.Itoa(len(steps)), w)}
	out = append(out, t.stagePath(items, items[at].Value, w)...)
	out = append(out, "")
	out = append(out, t.paintAll(styleStrong, wrap(items[at].Caption, w))...)
	if hint := t.text(s, "hint"); hint != "" {
		out = append(out, wrap(hint, w)...)
	}
	out = append(out, "")
	out = append(out, t.arrange(s, w)...)
	out = append(out, "")
	name, version := appIdentity(t.st)
	foot := name
	if version != "" {
		foot += " " + version
	}
	if l := wizardLink(t.st, n); l.URL != "" {
		foot += " | " + l.Caption + ": " + l.URL
	}
	out = append(out, t.cut(foot, w))
	buttons := []string{t.g.button + t.msg("wizard-back") + t.g.buttonEnd}
	if at < len(steps)-1 {
		buttons = append(buttons, t.g.primary+t.msg("wizard-next")+t.g.primaryEnd)
	} else {
		buttons = append(buttons, t.g.primary+t.msg("wizard-finish")+t.g.primaryEnd)
	}
	buttons = append(buttons, t.g.button+t.msg("wizard-cancel")+t.g.buttonEnd)
	return append(out, t.inline(buttons, w, 1)...)
}
