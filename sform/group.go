package sform

import _ "embed"

//go:embed assets/group.js
var groupJS string

//go:embed assets/tabs.css
var tabsCSS string

//go:embed assets/tabs.js
var tabsJS string

// The <group> element (ADR 0046): as="family" are elements that belong together (a frame with a title, like
// TGroupBox), as="area" is only a division of space, without a frame (like a TPanel without a border). Both lay out
// their children according to layout; layout="tabbed" turns the children into tabs, and the instance remembers the
// open tab (ADR 0023).
func init() {
	register("group", &element{
		category: "layout",
		defaults: map[string]string{"as": "family", "layout": "auto"},
		doc:      "A container of controls that belong together, or a part of the window.",
		docs: map[string]string{
			"caption":     "The title of the group.",
			"as":          "What the group means.",
			"as=family":   "The children belong together: the group has a frame with its title and screen readers announce it.",
			"as=area":     "Only a part of the room, without a frame.",
			"collapsible": "Whether the user may fold the group to its title.",
			"collapsed":   "Whether the group is folded when the form opens.",
		},
		asserts: []AssertInfo{
			{Test: `not(@collapsed and not(string(@collapsible) = 'true'))`, Code: CodeConflict, Message: `<group collapsed> needs collapsible="true"`},
			{Test: `not(string(@collapsible) = 'true' and not(@caption))`, Code: CodeMissingAttribute, Message: `a collapsible <group> needs a caption to click`},
			{Test: `not(string(@icon) != '' and not(@caption))`, Code: CodeMissingAttribute, Message: `the icon of a <group> needs a caption to stand next to`},
			{Test: `not(string(@collapsible) = 'true' and (string(@layout) = 'tabbed' or starts-with(string(@layout), '{')))`, Code: CodeConflict, Message: `a collapsible <group> cannot have layout="tabbed": a tab strip does not fold`},
		},
		attrs: attrs(stateAttrs, iconAttr, hints, layoutAttrs, map[string]attrSpec{
			"caption": textRef, "hint": textRef, "collapsible": boolLit, "collapsed": boolLit, "copyable": boolLit,
			"as": enum("family", "area"),
		}),
		children: []string{"@flow"}, flow: true, container: true, region: true,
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
			if l := n.attrs["layout"]; collapsible(n) && (l.Ref || l.Raw == layoutTabbed) {
				p.fail(n.Line, CodeConflict, `a collapsible <group> cannot have layout="tabbed": a tab strip does not fold`)
			}
		},
		goType: panelType, bind: bindPanel, render: renderGroup, js: groupJS + tabsJS, css: tabsCSS, drawText: textGroup,
		tabBody: groupTabBody, tabBodyText: groupTabBodyText,
		// A collapsible group remembers whether it is expanded; any other one remembers which of its children is the open
		// tab (also before the program switches it to tabs: then the tab with the cursor opens).
		opens: func(n *Node, value string) bool {
			if collapsible(n) {
				return value == "true" || value == "false"
			}
			return hasChild(n, value)
		},
		reveal: func(n, child *Node) string {
			if collapsible(n) {
				return "true"
			}
			return child.Key
		},
		keep: keepOpened, restore: restoreOpened,
		settable: func(n *Node) bool {
			return collapsible(n) || n.attrs["layout"].Raw == layoutTabbed || n.attrs["layout"].Ref
		},
	})
}

func collapsible(n *Node) bool { return n.attrs["collapsible"].Raw == "true" }

func area(st state, n *Node) bool {
	v, _ := st.textProp(n, "as")
	return v == "area"
}

// groupOpen tells whether a collapsible group is expanded: collapsed says what it starts with, and then the user decides.
func groupOpen(st state, n *Node) bool {
	if was := st.opened(n); was != "" {
		return was == "true"
	}
	return n.attrs["collapsed"].Raw != "true"
}

func renderGroup(r *renderer, n *Node, c ctx) {
	caption := r.text(n, "caption")
	at, visible := r.container(n)
	inner := ctx{fallback: caption, shown: c.shown && visible}
	plain := area(r.st, n)
	if collapsible(n) {
		// The browser does the collapsing (details/summary): it works from the keyboard and without a script. collapsed
		// says only what the group starts with.
		class := "sf-group sf-collapsible"
		if plain {
			class = "sf-area sf-collapsible"
		}
		r.tag("details", with(at, a("class", class), a("data-sf-node", n.Key), on("open", groupOpen(r.st, n)))...)
		r.tag("summary")
		r.icon(r.lit(n, "icon"))
		r.esc(caption)
		r.copyButton(n, caption)
		r.end("summary")
		r.groupHint(n)
		r.arrange(n, inner)
		r.end("details")
		return
	}
	if plain {
		// Area: no frame; the title, if there is one, stands above the content and names the area for screen readers.
		id := r.id(n) + "-caption"
		r.tag("div", with(at, a("class", "sf-area"), a("data-sf-node", n.Key), when(caption != "", a("role", "group")), when(caption != "", a("aria-labelledby", id)))...)
		r.b.WriteString("\n")
		if caption != "" {
			r.tag("div", a("class", "sf-area-caption"), a("id", id))
			r.icon(r.lit(n, "icon"))
			r.esc(caption)
			r.end("div")
		}
		r.copyButton(n, caption)
		r.groupHint(n)
		r.arrange(n, inner)
		r.end("div")
		return
	}
	r.tag("fieldset", with(at, a("class", "sf-group"), a("data-sf-node", n.Key))...)
	if caption != "" {
		r.tag("legend")
		r.icon(r.lit(n, "icon"))
		r.esc(caption)
		r.end("legend")
	}
	r.copyButton(n, caption)
	r.groupHint(n)
	r.arrange(n, inner)
	r.end("fieldset")
}

func (r *renderer) groupHint(n *Node) {
	if hint := r.text(n, "hint"); hint != "" {
		r.tag("p", a("class", "sf-hint"))
		r.esc(hint)
		r.end("p")
	}
}

// groupTabBody: a group as a tab. There is no frame and no title, because the title stands on the tab; copying and the
// tooltip stay.
func groupTabBody(r *renderer, n *Node, c ctx) {
	r.copyButton(n, r.text(n, "caption"))
	r.groupHint(n)
	r.arrange(n, c)
}

// textGroup: a frame with the caption in the top edge; an area without a frame, with the caption above the content;
// a collapsed group is the caption alone.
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
	tag, dashed := groupState(t, n)
	if area(t.st, n) {
		var head block
		if caption != "" {
			if tag != "" {
				caption += " " + tag
			}
			head = t.paintAll(styleStrong, wrap(caption, w))
		}
		return stack(head, groupTabBodyText(t, n, w))
	}
	return t.framed(groupTabBodyText(t, n, w-4), w, caption, tag, dashed)
}

// groupTabBodyText: the tooltip and the content of the group, without a frame and a caption.
func groupTabBodyText(t *texter, n *Node, w int) block {
	var hint block
	if h := t.text(n, "hint"); h != "" {
		hint = wrap(h, w)
	}
	return stack(hint, t.arrange(n, w))
}

// groupState: a disabled or read-only group (by its own attribute or through a container higher up) has a dashed
// frame and a state mark on the right; disabled wins, as in fields (ADR 0035 point 7).
func groupState(t *texter, n *Node) (tag string, dashed bool) {
	switch {
	case !t.st.boolProp(n, "enabled", true):
		return t.g.tagOff, true
	case t.st.boolProp(n, "readonly", false):
		return t.g.tagReadOnly, true
	}
	return "", false
}
