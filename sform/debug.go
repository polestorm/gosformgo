package sform

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// Element <debug>: miejsce dziennika debugowania wersji deweloperskiej (ADR 0051). Plik mówi tylko, gdzie dziennik
// stoi i ile wierszy widać (lines); wygląd (ciemne tło, pismo o stałej szerokości) daje odbiorca. Element istnieje na
// stronie tylko wtedy, gdy program włączył debugowanie (App.Debug, podgląd); inaczej nie zajmuje miejsca, więc ten
// sam plik służy wersji deweloperskiej i produkcyjnej. Wiersze dopisuje program przez Window.Debug.

//go:embed assets/debug.css
var debugCSS string

//go:embed assets/debug.js
var debugJS string

const (
	debugLinesDefault = 8
	// maxLines to najwięcej wierszy pola i dziennika: rysunek tekstowy powtarza każdy wiersz, a wyższego pola
	// i tak nie widać na ekranie (ADR 0042 pkt 9).
	maxLines  = 100
	debugKept = 500 // tyle ostatnich wierszy trzyma okno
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
		// Dziennik zwija się do jednego wiersza z ostatnim wpisem; okno pamięta, czy jest zwinięty (open.go).
		opens: func(_ *Node, value string) bool { return value == "true" || value == "false" },
	})
}

// debugLog to wiersze dziennika okna; ma własną blokadę, bo program może pisać także poza zdarzeniem.
type debugLog struct {
	mu    sync.Mutex
	on    bool
	lines []string
}

// add dopisuje tekst; każdy wiersz tekstu to wiersz dziennika, a najstarsze ponad debugKept odpadają.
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

// shown daje wiersze do narysowania; ok == false, gdy debugowanie jest wyłączone.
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
	// Zwijany jak grupa: <details>, rozwinięty, dopóki użytkownik go nie zwinie. Zwinięty to jeden wiersz z nazwą
	// i ostatnim wpisem.
	r.tag("details", a("class", "sf-debug"), a("data-sf-node", n.Key), on("open", r.st.opened(n) != "false"))
	r.tag("summary", a("class", "sf-debug-head"))
	r.tag("span", a("class", "sf-debug-title"))
	r.esc(label)
	r.end("span")
	r.tag("span", a("class", "sf-debug-last"))
	r.esc(last)
	r.end("span")
	r.end("summary")
	// role="log": czytnik ekranu odczytuje nowe wiersze; tabindex, żeby dało się przewijać klawiaturą.
	r.tag("pre", a("class", "sf-debug-log"), a("role", "log"), a("tabindex", "0"), a("aria-label", label),
		a("data-sf-lines", strconv.Itoa(debugLines(n))))
	r.esc(strings.Join(lines, "\n"))
	r.b.WriteString("</pre>")
	r.end("details")
}

// textDebug: ostatnie wiersze dziennika, każdy przycięty do szerokości.
func textDebug(t *texter, n *Node, w int, c textCtx) block {
	rt, ok := t.st.(*Runtime)
	if !ok {
		return nil
	}
	lines, on := rt.debug.shown()
	if !on {
		return nil
	}
	if t.st.opened(n) == "false" { // zwinięty: jeden wiersz z ostatnim wpisem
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
