package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strconv"
	"time"
)

// Element <history>: co, kiedy i kto zrobił z zapisem (ADR 0030).

//go:embed assets/history.css
var historyCSS string

// History is the program side of <history>: the life of one record. Entries go from the oldest to the newest;
// the page shows the newest first. The library neither stores nor protects them.
type History struct {
	Entries []Entry
	Control
}

// Entry is one event in the life of a record.
type Entry struct {
	At      time.Time
	Who     string
	What    string // what happened, in a few words
	Note    string // a reason or a comment
	Tone    string // neutral, info, success, warning or danger; optional
	Changes []Change
}

// Add appends an entry; an entry without a time happens now.
func (h *History) Add(e Entry) {
	if e.At.IsZero() {
		e.At = clock()
	}
	h.Entries = append(h.Entries, e)
}

// historyRecent to liczba wpisów widocznych od razu; starsze są zwinięte.
const historyRecent = 20

func init() {
	register("history", &element{
		doc:   "What was done with the record, when and by whom, newest first.",
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef}),
		flow:  true, leaf: true, css: historyCSS,
		goType: reflect.TypeFor[History](),
		bind:   func(field any) *binding { p := field.(*History); return &binding{ctl: &p.Control, ext: p} },
		preview: func(p *previewer, _ *Node) any {
			day := time.Date(p.now.Year(), p.now.Month(), p.now.Day(), 9, 40, 0, 0, time.Local)
			return &History{Entries: []Entry{
				{At: day.Add(-26 * time.Hour), Who: "Anna Wilk", What: "Created"},
				{At: day, Who: "Jan Kos", What: "Edited", Changes: []Change{{"Quantity", "120", "140"}, {"Severity", "", "Major"}}},
				{At: day.Add(95 * time.Minute), Who: "Ewa Sowa", What: "Approved", Note: "Measured again, the result is the same.", Tone: "success"},
			}}
		},
		render: renderHistory, drawText: textHistory,
	})
}

func renderHistory(r *renderer, n *Node, _ ctx) {
	var entries []Entry
	if rt, ok := r.st.(*Runtime); ok {
		entries = slices.Clone(rt.bound[n.Key].ext.(*History).Entries)
	}
	slices.Reverse(entries)
	label, hasLabel := r.st.textProp(n, "caption")
	r.tag("div", a("class", "sf-history"), a("id", r.id(n)), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)),
		a("role", "group"), when(hasLabel, a("aria-labelledby", r.id(n)+"-label")), when(!hasLabel, a("aria-label", r.message("history"))))
	if hasLabel {
		r.tag("div", a("class", "sf-part-label"), a("id", r.id(n)+"-label"))
		r.esc(label)
		r.end("div")
	}
	if len(entries) == 0 {
		r.tag("div", a("class", "sf-history-none"))
		r.esc(r.message("no-entries"))
		r.end("div")
	}
	recent := min(len(entries), historyRecent)
	r.entries(entries[:recent])
	if older := entries[recent:]; len(older) > 0 {
		r.tag("details")
		r.tag("summary")
		r.esc(r.message("older") + ": " + strconv.Itoa(len(older)))
		r.end("summary")
		r.entries(older)
		r.end("details")
	}
	r.end("div")
}

// entries rysuje wpisy dzień po dniu.
func (r *renderer) entries(list []Entry) {
	loc := r.st.loc()
	day := ""
	for _, e := range list {
		if d := e.At.Format("2006-01-02"); d != day {
			if day != "" {
				r.end("ol")
			}
			day = d
			r.tag("div", a("class", "sf-history-day"))
			r.esc(e.At.Format(loc.dateLayout()))
			r.end("div")
			r.tag("ol")
		}
		class := "sf-moment"
		if slices.Contains(tones, e.Tone) {
			class += " sf-tone-" + e.Tone
		}
		r.tag("li", a("class", class))
		r.tag("time", a("datetime", e.At.Format(time.RFC3339)))
		r.esc(e.At.Format("15:04"))
		r.end("time")
		r.tag("div")
		r.tag("span", a("class", "sf-moment-what"))
		r.esc(e.What)
		r.end("span")
		r.tag("span", a("class", "sf-moment-who"))
		r.esc(e.Who)
		r.end("span")
		if e.Note != "" {
			r.tag("div", a("class", "sf-moment-note"))
			r.esc(e.Note)
			r.end("div")
		}
		if len(e.Changes) > 0 {
			r.tag("ul", a("class", "sf-changes"))
			for _, c := range e.Changes {
				r.change(c)
			}
			r.end("ul")
		}
		r.end("div")
		r.end("li")
	}
	if day != "" {
		r.end("ol")
	}
}

func (r *renderer) change(c Change) {
	side := func(tag, text string) {
		if text == "" {
			r.tag("span", a("class", "sf-change-none"))
			r.esc("(" + r.message("op-empty") + ")")
			r.end("span")
			return
		}
		r.tag(tag)
		r.esc(text)
		r.end(tag)
	}
	r.tag("li")
	r.tag("span", a("class", "sf-change-field"))
	r.esc(c.Field + ":")
	r.end("span")
	side("del", c.From)
	r.b.WriteString(`<span aria-hidden="true">→</span>`)
	side("ins", c.To)
	r.end("li")
}

// textHistory: wpisy od najnowszego, pogrupowane w dni; starsze zwinięte jak na stronie.
func textHistory(t *texter, n *Node, w int, c textCtx) block {
	var entries []Entry
	if rt, ok := t.st.(*Runtime); ok {
		entries = slices.Clone(rt.bound[n.Key].ext.(*History).Entries)
	}
	slices.Reverse(entries)
	var out block
	if len(entries) == 0 {
		out = block{t.cut(t.msg("no-entries"), w)}
	}
	recent := min(len(entries), historyRecent)
	day := ""
	for _, e := range entries[:recent] {
		if d := e.At.Format(t.st.loc().dateLayout()); d != day {
			day = d
			out = append(out, t.cut(d, w))
		}
		line := e.At.Format("15:04") + "  " + e.What
		if e.Who != "" {
			line += " (" + e.Who + ")"
		}
		for i, l := range wrap(line, w-2) {
			if i > 0 {
				l = "       " + l
			}
			out = append(out, "  "+t.cut(l, w-2))
		}
		if e.Note != "" {
			for _, l := range wrap(e.Note, w-9) {
				out = append(out, "         "+l)
			}
		}
	}
	if older := len(entries) - recent; older > 0 {
		out = append(out, t.cut(t.g.collapsed+" "+t.msg("older")+": "+strconv.Itoa(older), w))
	}
	return t.partLabel(n, "caption", w, out)
}
