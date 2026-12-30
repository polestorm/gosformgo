package sform

import (
	_ "embed"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
)

//go:embed assets/progress.css
var progressCSS string

//go:embed assets/progress.js
var progressJS string

// Progress is the program side of <progress>: the progress of a long event procedure. The procedure calls
// Start, then Report as it goes, and Done at the end; the window follows while the procedure is still
// running. When the user asks to stop, Cancelled becomes true and the procedure decides what to do.
type Progress struct {
	Value int
	Max   int // 0 means the length is unknown
	Text  string
	Control

	running   bool
	cancelled atomic.Bool
	publish   func()
}

// Start shows the progress as running from zero; max is the number of steps, or 0 when it is unknown.
func (p *Progress) Start(max int, text string) {
	p.cancelled.Store(false)
	p.Value, p.Max, p.Text, p.running, p.Visible = 0, max, text, true, true
	p.show()
}

// Report sets how many steps are done and the text shown with the bar.
func (p *Progress) Report(value int, text string) {
	p.Value, p.Text = value, text
	p.show()
}

// Done ends the run; the bar stays as it is until the program hides it.
func (p *Progress) Done() {
	p.running = false
	p.show()
}

// Cancelled reports whether the user asked to stop since the last Start.
func (p *Progress) Cancelled() bool { return p.cancelled.Load() }

func (p *Progress) show() {
	if p.publish != nil {
		p.publish()
	}
}

func (p *Progress) requestCancel() { p.cancelled.Store(true) }

func init() {
	register("progress", &element{
		category: "views",
		doc:      "A progress bar of a long task the program runs; it shows itself only while the task runs.",
		attrs:    attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef}),
		flow:     true, leaf: true, ownsState: true,
		goType: reflect.TypeFor[Progress](),
		bind:   bindExt[Progress],
		attach: func(rt *Runtime, n *Node, b *binding) {
			b.ext.(*Progress).publish = func() { rt.publish(n) }
		},
		preview: func(*previewer, *Node) any {
			return &Progress{Value: 40, Max: 100, Text: "40 / 100"}
		},
		render: renderProgress, drawText: textProgress,
		css: progressCSS, js: progressJS,
	})
}

// progressState is the question about the run; a preview without a program shows an empty bar.
type progressState interface {
	progress(n *Node) (value, max int, text string, running, cancelling bool)
}

func (rt *Runtime) progress(n *Node) (int, int, string, bool, bool) {
	p := rt.bound[n.Key].ext.(*Progress)
	return p.Value, p.Max, p.Text, p.running, p.cancelled.Load()
}

func renderProgress(r *renderer, n *Node, c ctx) {
	value, max, text, running, cancelling := 0, 0, "", false, false
	if st, ok := r.st.(progressState); ok {
		value, max, text, running, cancelling = st.progress(n)
	}
	label := r.text(n, "caption")
	r.tag("div", a("class", "sf-progress"), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)))
	r.tag("div", a("class", "sf-progress-text"), a("id", r.id(n)+"-text"), a("aria-live", "polite"))
	if label != "" && text != "" {
		r.esc(label + ": " + text)
	} else {
		r.esc(label + text)
	}
	r.end("div")
	r.tag("div", a("class", "sf-progress-row"))
	// Without max the bar is "indeterminate": the browser shows movement without a percentage.
	r.tag("progress", a("id", r.id(n)), a("aria-labelledby", r.id(n)+"-text"),
		when(max > 0, a("value", strconv.Itoa(min(value, max)))), when(max > 0, a("max", strconv.Itoa(max))),
		when(max == 0 && !running, a("value", "0")))
	r.b.WriteString("</progress>")
	if running {
		r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-cancel", n.Key), on("disabled", cancelling))
		r.icon("cancel")
		r.esc(r.message("stop"))
		r.b.WriteString("</button>")
	}
	r.end("div")
	r.end("div")
}

// textProgress: the caption with the state description, under it the bar and the percentage.
func textProgress(t *texter, n *Node, w int, c textCtx) block {
	value, top, text := 0, 0, ""
	if st, ok := t.st.(progressState); ok {
		value, top, text, _, _ = st.progress(n)
	}
	label := t.text(n, "caption")
	if label != "" && text != "" {
		label += ": " + text
	} else {
		label += text
	}
	var out block
	if label != "" {
		out = wrap(label, w)
	}
	size := min(max(w-cells(t.g.open)-cells(t.g.shut)-5, 1), chars(15))
	full, tail := 0, ""
	if top > 0 {
		value = min(max(value, 0), top)
		full, tail = size*value/top, " "+strconv.Itoa(100*value/top)+"%"
	}
	bar := t.g.open + strings.Repeat(t.g.barOn, full) + strings.Repeat(t.g.barOff, size-full) + t.g.shut
	return append(out, t.cut(bar+tail, w))
}
