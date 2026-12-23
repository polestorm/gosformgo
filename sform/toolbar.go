package sform

import (
	_ "embed"
	"reflect"
	"strconv"
	"strings"
)

// Element <toolbar>: pasek narzędzi jak TToolBar w Delphi (ADR 0038). Jeden rząd przycisków z samymi ikonami
// na górze formularza, pod menu; za wąski zawija się do następnego rzędu. W nim <tool> (przycisk paska, jak
// TToolButton) i <separator>. Przycisk działa jak <button>: to samo zdarzenie click i ta sama dostępność.

//go:embed assets/toolbar.css
var toolbarCSS string

//go:embed assets/toolbar.js
var toolbarJS string

// ToolButton is the program side of a named <tool>. Down is the state of a toggle tool (toggle="true"):
// a click flips it before the click procedure runs, and the program can set it, like Down in Delphi.
type ToolButton struct {
	Control
	Down bool
}

func init() {
	register("toolbar", &element{
		doc:      "A row of buttons with icons under the menu, for the most used commands.",
		attrs:    map[string]attrSpec{"caption": textLit},
		children: []string{"tool", "separator"},
		top:      true, leaf: true, container: true,
		check: func(p *parser, n *Node) {
			if !hasKind(n.Children, "tool") {
				p.fail(n.Line, CodeMissingAttribute, "<toolbar> needs at least one <tool>")
			}
		},
		render: renderToolbar, drawText: textToolbar,
		css: toolbarCSS, js: toolbarJS,
	})
	register("tool", &element{
		doc: "A button of the toolbar; it works like a button and shows its icon.",
		docs: map[string]string{
			"caption": "The name of the tool, shown as its tooltip and read by screen readers.",
			"toggle":  "Whether the tool stays pressed after a click until the next click, such as Bold.",
			"down":    "Whether a toggle tool is pressed when the form opens.",
		},
		ownEventsOnly: true,
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"icon": required(enum(IconNames()...)), "caption": required(textRef), "enabled": lock(boolRef),
			"onclick": event, "toggle": boolLit, "down": boolLit,
		}, confirmAttrs, actionAttr),
		clickable: true,
		check: func(p *parser, n *Node) {
			toggle := n.attrs["toggle"].Raw == "true"
			if _, named := n.attrs["name"]; toggle && !named {
				p.fail(n.Line, CodeMissingAttribute, "<tool toggle=\"true\"> needs a name: the program keeps whether it is down")
			}
			if _, down := n.attrs["down"]; down && !toggle {
				p.fail(n.Line, CodeBadValue, "down= is only for a tool with toggle=\"true\"")
			}
		},
		goType: reflect.TypeFor[ToolButton](),
		bind: func(field any) *binding {
			t := field.(*ToolButton)
			return &binding{ctl: &t.Control, check: &t.Down}
		},
		init: func(b *binding, n *Node, s staticState) { *b.check = s.boolProp(n, "down", false) },
		setAttr: func(b *binding, attr, raw string) {
			if attr == "down" {
				*b.check = raw == "true"
			}
		},
		getAttr: func(b *binding, attr string) (string, bool) {
			if attr == "down" {
				return strconv.FormatBool(*b.check), true
			}
			return "", false
		},
		press: func(rt *Runtime, n *Node, b *binding) {
			if n.attrs["toggle"].Raw == "true" {
				*b.check = !*b.check
			}
		},
	})
}

// hasKind mówi, czy wśród dzieci jest element danego rodzaju.
func hasKind(list []*Node, kind string) bool {
	for _, n := range list {
		if n.Kind == kind {
			return true
		}
	}
	return false
}

// toolDown: wciśnięcie przycisku przełączanego; w oknie od programu, bez programu z pliku.
func toolDown(st state, n *Node) bool {
	if n.attrs["toggle"].Raw != "true" {
		return false
	}
	if rt, ok := st.(*Runtime); ok {
		if b := rt.bound[n.Key]; b != nil {
			return *b.check
		}
	}
	return st.boolProp(n, "down", false)
}

func renderToolbar(r *renderer, n *Node, c ctx) {
	label := r.lit(n, "caption")
	if label == "" {
		label = r.message("tools")
	}
	r.tag("div", a("class", "sf-toolbar"), a("role", "toolbar"), a("data-sf-node", n.Key), a("aria-label", label))
	for _, ch := range n.Children {
		if ch.Kind == "separator" {
			r.tag("span", a("class", "sf-tool-separator"), a("role", "separator"), a("aria-orientation", "vertical"))
			r.end("span")
			continue
		}
		visible, enabled := r.st.boolProp(ch, "visible", true), r.st.boolProp(ch, "enabled", true)
		r.snap.clickable[ch.Key] = c.shown && visible && enabled
		caption := r.text(ch, "caption")
		toggle := ch.attrs["toggle"].Raw == "true"
		pressed := ""
		if toggle {
			pressed = "false"
			if toolDown(r.st, ch) {
				pressed = "true"
			}
		}
		r.tag("button", a("type", "button"), a("class", "sf-tool"), a("id", r.id(ch)), a("data-sf-node", ch.Key),
			a("data-sf-button", ch.Key), a("title", caption), a("aria-label", caption), opt("aria-pressed", pressed),
			a("tabindex", "-1"), on("disabled", !enabled), on("hidden", !visible))
		r.icon(r.iconOf(ch))
		r.end("button")
	}
	r.end("div")
}

// textToolbar: podpisy w nawiasach (w tekście nie ma ikon), wciśnięty jak przycisk domyślny, grupy rozdziela
// kreska; za długi pasek zawija się jak na stronie.
func textToolbar(t *texter, n *Node, w int, c textCtx) block {
	var out block
	line := ""
	put := func(part string) {
		if line != "" && cells(line)+1+cells(part) > w {
			out = append(out, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += part
	}
	for _, ch := range n.Children {
		if ch.Kind == "separator" {
			put(t.g.v)
			continue
		}
		if !t.st.boolProp(ch, "visible", true) {
			continue
		}
		enabled := t.st.boolProp(ch, "enabled", true)
		open, shut := t.g.button, t.g.buttonEnd
		switch {
		case !enabled:
			open, shut = t.g.offButton, t.g.offButtonEnd
		case toolDown(t.st, ch):
			open, shut = t.g.primary, t.g.primaryEnd
		}
		part := t.cut(open+t.text(ch, "caption")+shut, w)
		if !enabled {
			part = t.paint(styleMuted, part)
		}
		put(part)
	}
	if line != "" {
		out = append(out, line)
	}
	return append(out, strings.Repeat(t.g.h, w))
}
