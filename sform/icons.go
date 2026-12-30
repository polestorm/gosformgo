package sform

import (
	_ "embed"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// Icons (ADR 0018): the form file gives a meaning from a closed list, and the drawing belongs to the engine
// and the program. The list and the drawings are in assets/icons.txt, one meaning per line.

//go:embed assets/icons.txt
var iconsText string

// icons are the drawings by meaning: the content of an svg element in a 24 by 24 box.
var icons = func() map[string]string {
	out := map[string]string{}
	for line := range strings.Lines(iconsText) {
		if meaning, rest, ok := strings.Cut(strings.TrimSpace(line), " "); ok && meaning != "#" {
			_, out[meaning], _ = strings.Cut(rest, " ")
		}
	}
	return out
}()

// iconAttr is the icon attribute of an element that shows an icon next to its caption.
var iconAttr = map[string]attrSpec{"icon": enum(IconNames()...)}

// actionIconAttr is the icon attribute of a button and a menu item: besides the meanings also none, because a
// button with a standard action gets an icon by itself (actionIcons), and the author can remove it.
var actionIconAttr = map[string]attrSpec{"icon": enum(append(IconNames(), noIcon)...)}

const noIcon = "none"

// actionIcons: the icon that a button, a menu item and a toolbar button with a standard action (type,
// ADR 0041) have without the icon attribute (ADR 0041 point 7).
var actionIcons = map[string]string{
	"save": "save", "delete": "delete", "new": "add", "cancel": "cancel",
	"first": "first", "prior": "left", "next": "right", "last": "last", askAgainAction: "refresh",
}

// buttonIconer: a library form that chooses the icons of its buttons itself (the question window: by the role
// of the answer). The method is unexported, so a program cannot provide it.
type buttonIconer interface{ buttonIcon(name string) string }

// iconOf is the icon of a clickable element: from the icon attribute, from the library form, from the standard
// action or from the role of a cancel button (cancel="true"); empty with icon="none".
func (r *renderer) iconOf(n *Node) string {
	icon := r.lit(n, "icon")
	if icon == "" {
		if rt, ok := r.st.(*Runtime); ok && rt.value.IsValid() && rt.value.CanInterface() {
			if f, ok := rt.value.Interface().(buttonIconer); ok {
				icon = f.buttonIcon(n.attrs["name"].Raw)
			}
		}
	}
	if icon == "" {
		icon = actionIcons[r.lit(n, "type")]
	}
	if icon == "" && r.lit(n, "cancel") == "true" {
		icon = "cancel" // the button under Esc has the cancel role, as in the question window (ADR 0041 point 9)
	}
	if icon == noIcon {
		return ""
	}
	return icon
}

// IconNames returns the meanings an icon attribute may name, in alphabetical order.
func IconNames() []string { return slices.Sorted(maps.Keys(icons)) }

// icon draws the icon of the given meaning. It has no name for the screen reader, because it always stands next
// to text or in a button that has its own.
func (r *renderer) icon(meaning string) {
	if meaning == "" {
		return
	}
	drawing := icons[meaning]
	if rt, ok := r.st.(*Runtime); ok && rt.Icons[meaning] != "" {
		drawing = rt.Icons[meaning]
	}
	r.b.WriteString(`<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">` + drawing + `</svg>`)
}

// serveIcon serves the drawing of a meaning as an SVG file (icon/info.svg) for a stylesheet that takes it via url():
// the page does not let in data: images (Content-Security-Policy default-src 'self'). The stylesheet gives the colour
// (mask).
func (rt *Runtime) serveIcon(w http.ResponseWriter, r *http.Request) {
	meaning, ok := strings.CutSuffix(r.PathValue("file"), ".svg")
	drawing := icons[meaning]
	if rt.Icons[meaning] != "" {
		drawing = rt.Icons[meaning]
	}
	if !ok || drawing == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="black" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`+drawing+`</svg>`)
}
