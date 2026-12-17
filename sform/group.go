package sform

import _ "embed"

//go:embed assets/group.js
var groupJS string

func init() {
	register("group", &element{
		attrs:    attrs(stateAttrs, iconAttr, map[string]attrSpec{"caption": textRef, "hint": textRef, "collapsible": boolLit, "collapsed": boolLit, "copyable": boolLit}),
		children: []string{"@flow"}, flow: true, container: true,
		check: func(p *parser, n *Node) {
			_, collapsed := n.attrs["collapsed"]
			if collapsed && n.attrs["collapsible"].Raw != "true" {
				p.fail(n.Line, CodeConflict, `<group collapsed> needs collapsible="true"`)
			}
			if _, ok := n.attrs["caption"]; !ok && n.attrs["collapsible"].Raw == "true" {
				p.fail(n.Line, CodeMissingAttribute, "a collapsible <group> needs a caption to click")
			}
			if _, ok := n.attrs["caption"]; !ok && n.attrs["icon"].Raw != "" {
				p.fail(n.Line, CodeMissingAttribute, "the icon of a <group> needs a caption to stand next to")
			}
		},
		goType: panelType, bind: bindPanel, render: renderGroup, js: groupJS, drawText: textGroup,
		opens:  func(n *Node, value string) bool { return collapsible(n) && (value == "true" || value == "false") },
		reveal: func(*Node) string { return "true" },
		keep:   keepOpened, restore: restoreOpened, settable: collapsible,
	})
}

func collapsible(n *Node) bool { return n.attrs["collapsible"].Raw == "true" }

// groupOpen mówi, czy zwijana grupa jest rozwinięta: collapsed mówi, od czego zaczyna, a potem decyduje użytkownik.
func groupOpen(st state, n *Node) bool {
	if was := st.opened(n); was != "" {
		return was == "true"
	}
	return n.attrs["collapsed"].Raw != "true"
}

// textGroup: ramka z podpisem w górnej krawędzi; zwinięta grupa to sam podpis.
func textGroup(t *texter, n *Node, w int, c textCtx) block {
	caption := t.text(n, "caption")
	if collapsible(n) {
		if !groupOpen(t.st, n) {
			if tag, _ := groupState(t, n); tag != "" {
				caption += " " + tag
			}
			return block{t.paint(styleStrong, t.cut(t.g.collapsed+" "+caption, w))}
		}
		caption = t.g.expanded + " " + caption
	}
	var hint block
	if h := t.text(n, "hint"); h != "" {
		hint = wrap(h, w-4)
	}
	tag, dashed := groupState(t, n)
	return t.framed(stack(hint, t.flow(n.Children, w-4)), w, caption, tag, dashed)
}

func renderGroup(r *renderer, n *Node, c ctx) {
	caption := r.text(n, "caption")
	at, visible := r.container(n)
	if r.lit(n, "collapsible") == "true" {
		// Zwijanie robi przeglądarka (details/summary): działa z klawiatury i bez skryptu. collapsed mówi
		// tylko, od czego grupa zaczyna.
		r.tag("details", with(at, a("class", "sf-group sf-collapsible"), on("open", groupOpen(r.st, n)))...)
		r.tag("summary")
		r.icon(r.lit(n, "icon"))
		r.esc(caption)
		r.copyButton(n, caption)
		r.end("summary")
		if hint := r.text(n, "hint"); hint != "" {
			r.tag("p", a("class", "sf-hint"))
			r.esc(hint)
			r.end("p")
		}
		r.flow(n.Children, ctx{fallback: caption, shown: c.shown && visible})
		r.end("details")
		return
	}
	r.tag("fieldset", with(at, a("class", "sf-group"))...)
	if caption != "" {
		r.tag("legend")
		r.icon(r.lit(n, "icon"))
		r.esc(caption)
		r.end("legend")
	}
	r.copyButton(n, caption)
	if hint := r.text(n, "hint"); hint != "" {
		r.tag("p", a("class", "sf-hint"))
		r.esc(hint)
		r.end("p")
	}
	r.flow(n.Children, ctx{fallback: caption, shown: c.shown && visible})
	r.end("fieldset")
}

// groupState: grupa wyłączona albo tylko do odczytu (własnym atrybutem albo przez kontener wyżej) ma ramkę
// przerywaną i znacznik stanu po prawej; wyłączenie wygrywa, jak w polach (ADR 0035 pkt 7).
func groupState(t *texter, n *Node) (tag string, dashed bool) {
	switch {
	case !t.st.boolProp(n, "enabled", true):
		return t.g.tagOff, true
	case t.st.boolProp(n, "readonly", false):
		return t.g.tagReadOnly, true
	}
	return "", false
}
