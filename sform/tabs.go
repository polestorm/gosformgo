package sform

import (
	_ "embed"
	"strconv"
)

//go:embed assets/tabs.css
var tabsCSS string

func init() {
	register("tabs", &element{
		attrs: stateAttrs, children: []string{"tab"}, flow: true,
		goType: panelType, bind: bindPanel, render: renderTabs, css: tabsCSS,
	})
	register("tab", &element{
		attrs:    attrs(stateAttrs, iconAttr, map[string]attrSpec{"caption": required(textRef)}),
		children: []string{"@flow"}, goType: panelType, bind: bindPanel,
	})
}

func renderTabs(r *renderer, n *Node, c ctx) {
	at, visible := r.container(n)
	r.tag("div", with(at, a("class", "sf-tabs"))...)
	r.b.WriteString("\n")
	chosen := false
	for i, tab := range n.Children {
		id := r.id(n) + "-" + strconv.Itoa(i)
		caption := r.text(tab, "caption")
		tabAt, tabVisible := r.container(tab)
		checked := tabVisible && !chosen
		chosen = chosen || checked
		// Zakładki bez skryptu: pole radiowe, jego etykieta i panel; resztę robi arkusz.
		r.tag("input", with(tabAt, a("type", "radio"), a("class", "sf-tab-radio"), a("name", r.id(n)), a("id", id), on("checked", checked))...)
		r.tag("label", with(tabAt, a("class", "sf-tab-label"), a("for", id))...)
		r.icon(r.lit(tab, "icon"))
		r.esc(caption)
		r.end("label")
		r.tag("div", with(tabAt, a("class", "sf-tab-panel"))...)
		r.b.WriteString("\n")
		r.flow(tab.Children, ctx{fallback: caption, shown: c.shown && visible && tabVisible})
		r.end("div")
	}
	r.end("div")
}
