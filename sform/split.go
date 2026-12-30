package sform

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

// The <split> element: two parts side by side with a boundary the user moves, like TSplitter in Delphi (ADR 0039).
// The typical layout „lista po lewej, szczegóły po prawej” ("list on the left, details on the right"). The instance
// remembers where the boundary stands with the same mechanism as the open tab (ADR 0023), so with the pin and a
// settings store it carries over to the next openings as well. In a narrow window the parts stand one under the
// other.

//go:embed assets/split.css
var splitBaseCSS string

//go:embed assets/split.js
var splitJS string

// The boundary stands in percent of the width, every splitStep, from splitMin to 100-splitMin.
const (
	splitMin  = 20
	splitStep = 5
)

// splitStarts are the start positions from the file: how much of the width the first part gets.
var splitStarts = map[string]int{"narrow": 30, "half": 50, "wide": 70}

func init() {
	register("split", &element{
		category: "layout",
		doc:      "Two parts side by side with a border the user moves, such as a list on the left and details on the right. In a narrow window the parts stand one under the other.",
		docs: map[string]string{
			"first":        "How much of the width the first part gets when the form opens; the user's own choice wins.",
			"first=narrow": "About a third.",
			"first=half":   "Half.",
			"first=wide":   "About two thirds.",
		},
		attrs:    attrs(stateAttrs, map[string]attrSpec{"first": enum("narrow", "half", "wide")}),
		children: []string{"@flow"},
		flow:     true, container: true,
		check: func(p *parser, n *Node) {
			if len(n.Children) != 2 {
				p.fail(n.Line, CodeMisplacedElement, "<split> holds exactly two parts, found %d", len(n.Children))
			}
		},
		goType: panelType, bind: bindPanel,
		opens: func(_ *Node, value string) bool {
			v, err := strconv.Atoi(value)
			return err == nil && v >= splitMin && v <= 100-splitMin && v%splitStep == 0
		},
		keep: keepOpened, restore: restoreOpened,
		render: renderSplit, drawText: textSplit,
		css: splitCSS(), js: splitJS,
	})
}

// splitAt: percent of the width of the first part; the user takes precedence over the file.
func splitAt(st state, n *Node) int {
	if v, err := strconv.Atoi(st.opened(n)); err == nil {
		return v
	}
	if v, ok := splitStarts[n.attrs["first"].Raw]; ok {
		return v
	}
	return splitStarts["half"]
}

func renderSplit(r *renderer, n *Node, c ctx) {
	at, visible := r.container(n)
	size := splitAt(r.st, n)
	class := "sf-split"
	if fixedOf(n) {
		class += " sf-fixed"
	}
	r.tag("div", with(at, a("class", class), a("data-sf-node", n.Key), a("data-sf-split", n.Key), a("data-sf-size", strconv.Itoa(size)))...)
	r.b.WriteString("\n")
	for i, ch := range n.Children {
		if i == 1 {
			// Boundary: an element to move with the mouse and the keyboard (ARIA pattern „window splitter”).
			r.tag("div", a("class", "sf-split-bar"), a("role", "separator"), a("tabindex", "0"),
				a("aria-orientation", "vertical"), a("aria-valuemin", strconv.Itoa(splitMin)),
				a("aria-valuemax", strconv.Itoa(100-splitMin)), a("aria-valuenow", strconv.Itoa(size)),
				a("aria-label", r.message("split")))
			r.end("div")
		}
		r.tag("div", a("class", "sf-split-part"))
		r.arrangeAs(n, []*Node{ch}, layoutVertical, ctx{fallback: c.fallback, shown: c.shown && visible})
		r.end("div")
	}
	r.end("div")
}

// splitCSS: widths for every boundary position. The page may not have style in an attribute (CSP), so the
// position carries data-sf-size, and the style sheet knows all allowed values.
func splitCSS() string {
	var b strings.Builder
	b.WriteString(splitBaseCSS)
	for v := splitMin; v <= 100-splitMin; v += splitStep {
		fmt.Fprintf(&b, ".sf-split[data-sf-size=\"%d\"] { grid-template-columns: minmax(0, %dfr) auto minmax(0, %dfr); }\n", v, v, 100-v)
	}
	return b.String()
}

// textSplit: parts side by side in the proportion of the boundary, when both fit the smallest panel column width;
// otherwise one under the other, as in a narrow window.
func textSplit(t *texter, n *Node, w int, c textCtx) block {
	var parts []*Node
	for _, ch := range n.Children {
		if t.st.boolProp(ch, "visible", true) {
			parts = append(parts, ch)
		}
	}
	gap := 3
	if len(parts) == 2 && w-gap >= 2*chars(panelMinRem) {
		left := max(chars(panelMinRem), min((w-gap)*splitAt(t.st, n)/100, w-gap-chars(panelMinRem)))
		widths := []int{left, w - gap - left}
		blocks := []block{t.arrangeAs(n, parts[:1], layoutVertical, widths[0]), t.arrangeAs(n, parts[1:], layoutVertical, widths[1])}
		return t.side(blocks, widths, gap)
	}
	var rows []block
	for _, ch := range parts {
		rows = append(rows, t.arrangeAs(n, []*Node{ch}, layoutVertical, w))
	}
	return stack(rows...)
}
