package sform

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// Element <debug>: the place of the debugging log of a development build (ADR 0051). The file says only where the
// log stands and how many lines are visible (lines); the look (dark background, fixed-width font) comes from the
// renderer. The element exists on the page only when the program turned debugging on (App.Debug, preview);
// otherwise it takes no room, so the same file serves the development and the production build. Lines are added
// by the program through Window.Debug.

//go:embed assets/debug.css
var debugCSS string

//go:embed assets/debug.js
var debugJS string

const (
	debugLinesDefault = 8
	// maxLines is the most lines of a field and of a log: the text drawing repeats every line, and a taller field is
	// not visible on the screen anyway (ADR 0042 point 9).
	maxLines  = 100
	debugKept = 500 // the window keeps this many last lines
)

func init() {
	register("debug", &element{
		category: "window",
		doc:      "The place of the debugging log of a development build. It takes no room unless the program turns debugging on, so one file serves both builds.",
		docs:     map[string]string{"lines": "The number of log lines the user sees at once; 8 when not given."},
		formAsserts: []AssertInfo{
			{Test: `count(.//debug) le 1`, Code: CodeConflict, Message: `a form has at most one <debug>`},
		},
		attrs: map[string]attrSpec{"lines": intUpTo(maxLines)},
		flow:  true, leaf: true, css: debugCSS, js: debugJS,
		check: func(p *parser, n *Node) {
			p.positive(n, "lines", 0)
			if p.singles["debug"] {
				p.fail(n.Line, CodeConflict, "a form has at most one <debug>")
			}
			if p.singles == nil {
				p.singles = map[string]bool{}
			}
			p.singles["debug"] = true
		},
		render: renderDebug, drawText: textDebug,
		// The log collapses to one line with the last entry; the window remembers whether it is collapsed (open.go).
		opens: func(_ *Node, value string) bool { return value == "true" || value == "false" },
	})
}

// debugLog is the lines of the window's log; it has its own lock, because the program may write outside an event
// too.
type debugLog struct {
	mu    sync.Mutex
	on    bool
	lines []string
}

// add appends text; every line of the text is a line of the log, and the oldest beyond debugKept are dropped.
func (d *debugLog) add(text string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on {
		return
	}
	d.lines = append(d.lines, strings.Split(strings.TrimRight(text, "\n"), "\n")...)
	if over := len(d.lines) - debugKept; over > 0 {
		d.lines = append([]string(nil), d.lines[over:]...)
	}
}

// shown gives the lines to draw; ok == false when debugging is off.
func (d *debugLog) shown() (lines []string, ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.lines...), d.on
}

// Debug adds text to the debugging log of the window, shown where the form has <debug>. Every line of the text is a
// line of the log; the window keeps the last 500. It does nothing unless debugging is on (App.Debug). Lines added
// outside an event show with the answer to the next one.
func (w *Window) Debug(text string) {
	if w.rt != nil {
		w.rt.debug.add(text)
	}
}

func debugLines(n *Node) int {
	if v, err := strconv.Atoi(n.attrs["lines"].Raw); err == nil && v > 0 {
		return v
	}
	return debugLinesDefault
}

func renderDebug(r *renderer, n *Node, c ctx) {
	rt, ok := r.st.(*Runtime)
	if !ok {
		return
	}
	lines, enabled := rt.debug.shown()
	if !enabled {
		return
	}
	label := r.message("debug")
	last := ""
	if len(lines) > 0 {
		last = lines[len(lines)-1]
	}
	// Collapsible like a group: <details>, expanded until the user collapses it. Collapsed it is one line with the
	// name and the last entry.
	r.tag("details", a("class", "sf-debug"), a("data-sf-node", n.Key), on("open", r.st.opened(n) != "false"))
	r.tag("summary", a("class", "sf-debug-head"))
	r.tag("span", a("class", "sf-debug-title"))
	r.esc(label)
	r.end("span")
	r.tag("span", a("class", "sf-debug-last"))
	r.esc(last)
	r.end("span")
	r.end("summary")
	// role="log": a screen reader reads new lines; tabindex, so that it can be scrolled with the keyboard.
	r.tag("pre", a("class", "sf-debug-log"), a("role", "log"), a("tabindex", "0"), a("aria-label", label),
		a("data-sf-lines", strconv.Itoa(debugLines(n))))
	r.esc(strings.Join(lines, "\n"))
	r.b.WriteString("</pre>")
	r.end("details")
}

// textDebug: the last lines of the log, each cut to the width.
func textDebug(t *texter, n *Node, w int, c textCtx) block {
	rt, ok := t.st.(*Runtime)
	if !ok {
		return nil
	}
	lines, on := rt.debug.shown()
	if !on {
		return nil
	}
	if t.st.opened(n) == "false" { // collapsed: one line with the last entry
		head := t.g.h + " " + t.msg("debug")
		if len(lines) > 0 {
			head += ": " + lines[len(lines)-1]
		}
		return block{t.cut(head, w)}
	}
	if k := debugLines(n); len(lines) > k {
		lines = lines[len(lines)-k:]
	}
	out := block{t.cut(t.g.h+" "+t.msg("debug")+" "+t.g.h, w)}
	for _, l := range lines {
		out = append(out, t.cut(l, w))
	}
	return out
}
