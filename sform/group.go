package sform

func init() {
	register("group", &element{
		attrs:    attrs(stateAttrs, iconAttr, map[string]attrSpec{"caption": textRef, "hint": textRef, "collapsible": boolLit, "collapsed": boolLit}),
		children: []string{"@flow"}, flow: true,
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
		goType: panelType, bind: bindPanel, render: renderGroup,
	})
}

func renderGroup(r *renderer, n *Node, c ctx) {
	caption := r.text(n, "caption")
	at, visible := r.container(n)
	if r.lit(n, "collapsible") == "true" {
		// Zwijanie robi przeglądarka (details/summary): działa z klawiatury i bez skryptu. Stan otwarcia
		// należy do strony; collapsed mówi tylko, od czego grupa zaczyna.
		r.tag("details", with(at, a("class", "sf-group sf-collapsible"), on("open", r.lit(n, "collapsed") != "true"))...)
		r.tag("summary")
		r.icon(r.lit(n, "icon"))
		r.esc(caption)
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
	if hint := r.text(n, "hint"); hint != "" {
		r.tag("p", a("class", "sf-hint"))
		r.esc(hint)
		r.end("p")
	}
	r.flow(n.Children, ctx{fallback: caption, shown: c.shown && visible})
	r.end("fieldset")
}
