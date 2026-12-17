package sform

import (
	_ "embed"
	"slices"
	"strconv"
)

//go:embed assets/tabs.css
var tabsCSS string

//go:embed assets/tabs.js
var tabsJS string

func init() {
	register("tabs", &element{
		attrs: stateAttrs, children: []string{"tab"}, flow: true, container: true,
		goType: panelType, bind: bindPanel, render: renderTabs, css: tabsCSS, js: tabsJS,
		opens: hasChild, reveal: func(tab *Node) string { return tab.Key },
		keep: keepOpened, restore: restoreOpened, drawText: textTabs,
	})
	register("tab", &element{
		attrs:    attrs(stateAttrs, iconAttr, map[string]attrSpec{"caption": required(textRef), "copyable": boolLit}),
		children: []string{"@flow"}, container: true, goType: panelType, bind: bindPanel,
	})
}

func renderTabs(r *renderer, n *Node, c ctx) {
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", "sf-tabs"))...)
	r.b.WriteString("\n")
	chosen := false
	// Zakładka otwarta przez użytkownika, a gdy jej nie ma albo jest ukryta, pierwsza widoczna.
	open := r.st.opened(n)
	if !slices.ContainsFunc(n.Children, func(tab *Node) bool { return tab.Key == open && r.st.boolProp(tab, "visible", true) }) {
		open = ""
	}
	for i, tab := range n.Children {
		id := r.id(n) + "-" + strconv.Itoa(i)
		caption := r.text(tab, "caption")
		tabAt, tabVisible := r.container(tab)
		checked := tabVisible && !chosen && (open == "" || tab.Key == open)
		chosen = chosen || checked
		// Zakładki bez skryptu: pole radiowe, jego etykieta i panel; resztę robi arkusz.
		r.tag("input", with(tabAt, a("type", "radio"), a("class", "sf-tab-radio"), a("name", r.id(n)), a("id", id), on("checked", checked))...)
		r.tag("label", with(tabAt, a("class", "sf-tab-label"), a("for", id))...)
		r.icon(r.lit(tab, "icon"))
		r.esc(caption)
		r.end("label")
		r.tag("div", with(tabAt, a("class", "sf-tab-panel"))...)
		r.b.WriteString("\n")
		r.copyButton(tab, caption)
		r.flow(tab.Children, ctx{fallback: caption, shown: c.shown && visible && tabVisible})
		r.end("div")
	}
	r.end("div")
}

// textTabs: pasek nazw zakładek (otwarta w nawiasach), pod nim ramka z treścią otwartej zakładki.
func textTabs(t *texter, n *Node, w int, c textCtx) block {
	open := t.st.opened(n)
	var shown []*Node
	for _, tab := range n.Children {
		if t.st.boolProp(tab, "visible", true) {
			shown = append(shown, tab)
		}
	}
	if len(shown) == 0 {
		return nil
	}
	at := slices.IndexFunc(shown, func(tab *Node) bool { return tab.Key == open })
	at = max(at, 0)
	one := func(at int) block {
		var pieces []string
		for i, tab := range shown {
			caption := t.text(tab, "caption")
			if i == at {
				caption = t.g.tabOpen + caption + t.g.tabShut
			} else {
				caption = "  " + caption + "  "
			}
			pieces = append(pieces, caption)
		}
		tab := shown[at]
		tag, dashed := groupState(t, tab)
		return stack(t.inline(pieces, w, 0), t.framed(t.flow(tab.Children, w-4), w, "", tag, dashed))
	}
	if !t.allTabs {
		return one(at)
	}
	var all []block // kopia całego formularza: każda zakładka po kolei, z paskiem, w którym jest otwarta
	for i := range shown {
		all = append(all, one(i))
	}
	return stack(all...)
}
