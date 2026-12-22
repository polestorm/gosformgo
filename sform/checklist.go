package sform

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Element <checklist>: pytania, każde z tym samym zestawem odpowiedzi, i komentarz (ADR 0029).

//go:embed assets/checklist.css
var checklistCSS string

//go:embed assets/checklist.js
var checklistJS string

// Checklist is the program side of <checklist>. Answers holds what the user has answered so far, by the value
// of the question; a question without an entry is still open. The map is replaced, never changed in place, so
// the program may keep a copy of the field.
type Checklist struct {
	Answers map[string]Answer
	Control
}

// Answer is the answer to one question of a <checklist>: the value of the chosen <answer> and the comment.
// Without <answer> elements in the form file the values are "yes", "no" and "na".
type Answer struct {
	Value   string
	Comment string
}

func init() {
	register("checklist", &element{
		doc: "Questions answered from the same set of answers, each with a comment.",
		docs: map[string]string{
			"source": "The name of the list of questions the program supplies, instead of items written in the file.",
			"icons":  "Whether the answers show the icon of their tone beside the text.",
		},
		attrs:    attrs(valueControl, map[string]attrSpec{"source": {kind: kindSource}, "icons": boolLit}),
		children: []string{"answer", "item"},
		flow:     true, control: true, leaf: true, noCell: true,
		check:  checkChecklist,
		goType: reflect.TypeFor[Checklist](),
		bind:   func(field any) *binding { p := field.(*Checklist); return &binding{ctl: &p.Control, ext: p} },
		accept: acceptChecklist,
		// Braki wytyka dopiero przycisk domyślny: w połowie listy komunikat „brakuje 20 odpowiedzi” tylko by
		// przeszkadzał. Wytknięte, są liczone na bieżąco, aż znikną.
		problem: func(rt *Runtime, n *Node, _ string) string {
			if b := rt.bound[n.Key]; b.ctl.owns() {
				return openQuestions(rt, n, b)
			}
			return ""
		},
		empty: func(*binding) bool { return false },
		complete: func(rt *Runtime, n *Node, b *binding) bool {
			msg := openQuestions(rt, n, b)
			b.ctl.setOwn(msg)
			return msg == ""
		},
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			got, all := b.ext.(*Checklist).Answers, answers(n, rt.locale())
			var values, texts []string
			for _, it := range rt.items(questionNode(n)) {
				g := got[it.Value]
				if g == (Answer{}) {
					continue
				}
				text := g.Value
				for _, x := range all {
					if x.value == g.Value {
						text = x.label
					}
				}
				if g.Comment != "" {
					text += " (" + strings.Join(strings.Fields(g.Comment), " ") + ")"
				}
				values = append(values, fmt.Sprintf("%q", []string{it.Value, g.Value, g.Comment}))
				texts = append(texts, it.Caption+" "+text)
			}
			return SnapshotField{strings.Join(values, "\n"), strings.Join(texts, "\n")}, true
		},
		input: inputChecklist, drawTextInput: textChecklist,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   checklistCSS, js: checklistJS,
	})
	register("answer", &element{attrs: map[string]attrSpec{"value": required(textLit), "caption": textLit,
		"tone": enum(tones...), "comment": enum("none", "optional", "required")},
		doc: "One answer of a checklist, the same for every question.",
		docs: map[string]string{
			"value":            "The value the program gets for the answer.",
			"caption":          "The text of the answer; the value when not given.",
			"tone":             "The meaning of the answer, such as success for Yes and danger for No; the theme gives the colour.",
			"comment":          "Whether this answer asks for a comment.",
			"comment=none":     "No comment field.",
			"comment=optional": "A comment the user may give.",
			"comment=required": "A comment the user must give, such as why the answer is No.",
		},
	})
}

// checkAnswer to jedna z odpowiedzi do wyboru.
type checkAnswer struct{ value, label, tone, comment string }

// toneIcons to ikony znaczeń: plik podaje tylko tone, a ikonę dobiera silnik (program może ją podmienić w App.Icons).
var toneIcons = map[string]string{"neutral": "neutral", "info": "info", "success": "success", "warning": "warning", "danger": "error"}

// questionNode zwraca element z samymi pytaniami, żeby służyły mu pomocnicy zwykłych pozycji.
func questionNode(n *Node) *Node {
	q := *n
	q.Children = slices.DeleteFunc(slices.Clone(n.Children), func(c *Node) bool { return c.Kind == "answer" })
	return &q
}

// answers zwraca odpowiedzi z pliku, a gdy ich nie ma: tak, nie, nie dotyczy.
func answers(n *Node, loc locale) []checkAnswer {
	var out []checkAnswer
	for _, c := range n.Children {
		if c.Kind == "answer" {
			label := c.attrs["caption"].Raw
			if label == "" {
				label = c.attrs["value"].Raw
			}
			out = append(out, checkAnswer{c.attrs["value"].Raw, label, c.attrs["tone"].Raw, c.attrs["comment"].Raw})
		}
	}
	if out == nil {
		return []checkAnswer{{"yes", loc.msg("answer-yes"), "success", ""}, {"no", loc.msg("answer-no"), "danger", "optional"},
			{"na", loc.msg("answer-na"), "neutral", ""}}
	}
	return out
}

func checkChecklist(p *parser, n *Node) {
	q := questionNode(n)
	checkItems(p, q)
	uniqueItems(p, q)
	seen := map[string]bool{}
	for _, c := range n.Children {
		if c.Kind != "answer" {
			continue
		}
		v := c.attrs["value"].Raw
		if v == "" {
			p.fail(c.Line, CodeBadValue, "<answer> needs a value that is not empty")
		}
		if seen[v] {
			p.fail(c.Line, CodeConflict, "<answer> value %q is repeated", v)
		}
		seen[v] = true
	}
	if len(seen) == 1 {
		p.fail(n.Line, CodeConflict, "<checklist> needs at least two different <answer> elements")
	}
}

// gap mówi, czego brakuje w odpowiedzi na pytanie: odpowiedzi ("value"), komentarza ("comment") albo niczego.
func gap(n *Node, it Item, got Answer, all []checkAnswer) string {
	i := slices.IndexFunc(all, func(x checkAnswer) bool { return x.value == got.Value })
	switch {
	case it.Disabled: // pytanie, którego tym razem się nie zadaje
	case i < 0 && n.attrs["required"].Raw == "true":
		return "value"
	case i >= 0 && all[i].comment == "required" && strings.TrimSpace(got.Comment) == "":
		return "comment"
	}
	return ""
}

func openQuestions(rt *Runtime, n *Node, b *binding) string {
	all, got := answers(n, rt.locale()), b.ext.(*Checklist).Answers
	count := map[string]int{}
	for _, it := range rt.items(questionNode(n)) {
		count[gap(n, it, got[it.Value], all)]++
	}
	var out []string
	for _, what := range []string{"value", "comment"} {
		if count[what] > 0 {
			out = append(out, fmt.Sprintf(rt.locale().msg("missing-"+what), count[what]))
		}
	}
	return strings.Join(out, " ")
}

// acceptChecklist przyjmuje odpowiedzi ze strony: {"pytanie": ["odpowiedź", "komentarz"]}. Pytania spoza
// listy i pominięte oraz odpowiedzi spoza zestawu nie przechodzą.
func acceptChecklist(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	raw, ok := values[n.Key].(string)
	var sent map[string][2]string
	if !ok || !seen.editable[n.Key] || json.Unmarshal([]byte(raw), &sent) != nil {
		return nil
	}
	p, all := b.ext.(*Checklist), answers(n, rt.locale())
	next := maps.Clone(p.Answers)
	if next == nil {
		next = map[string]Answer{}
	}
	for _, it := range rt.items(questionNode(n)) {
		v, ok := sent[it.Value]
		if !ok || it.Disabled {
			continue
		}
		if v[0] != "" && !slices.ContainsFunc(all, func(x checkAnswer) bool { return x.value == v[0] }) {
			continue
		}
		if got := (Answer{v[0], v[1]}); got == (Answer{}) {
			delete(next, it.Value)
		} else {
			next[it.Value] = got
		}
	}
	if maps.Equal(next, p.Answers) {
		return nil
	}
	p.Answers = next
	touched[n.Key] = true
	return []change{{n: n, row: -1}}
}

func inputChecklist(r *renderer, ct control) {
	n := ct.n
	var got map[string]Answer
	owns := false
	if rt, ok := r.st.(*Runtime); ok {
		b := rt.bound[n.Key]
		got, owns = b.ext.(*Checklist).Answers, b.ctl.owns()
	}
	items, all := r.st.items(questionNode(n)), answers(n, r.st.loc())
	usable := ct.enabled && !ct.readonly
	r.snap.clickable[n.Key] = usable
	sent, asked, done := map[string][2]string{}, 0, 0
	for _, it := range items {
		if it.Disabled {
			continue
		}
		g := got[it.Value]
		sent[it.Value] = [2]string{g.Value, g.Comment}
		asked++
		if g.Value != "" {
			done++
		}
	}
	text, _ := json.Marshal(sent)
	r.tag("div", a("class", "sf-checklist"), a("id", ct.id), a("role", "group"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), a("data-sf-text", string(text)))
	r.b.WriteString("\n")
	for i, it := range items {
		id := ct.id + "-" + strconv.Itoa(i)
		g := got[it.Value]
		lack := ""
		if owns {
			lack = gap(n, it, g, all)
		}
		class := "sf-question"
		if it.Disabled {
			class += " sf-question-off"
		}
		if lack != "" {
			class += " sf-question-open"
		}
		r.tag("div", a("class", class), when(!it.Disabled, a("data-sf-question", it.Value)))
		r.tag("div", a("class", "sf-question-text"))
		r.tag("span", a("id", id+"-q"))
		r.esc(it.Caption)
		r.end("span")
		if it.Hint != "" {
			r.tag("span", a("class", "sf-item-hint"), a("id", id+"-h"))
			r.esc(it.Hint)
			r.end("span")
		}
		r.end("div")
		r.tag("div", a("class", "sf-answers"), a("role", "radiogroup"), a("aria-labelledby", id+"-q"), when(it.Hint != "", a("aria-describedby", id+"-h")))
		for j, x := range all {
			class := "sf-answer"
			if x.tone != "" {
				class += " sf-tone-" + x.tone
			}
			comment := x.comment
			if comment == "none" {
				comment = ""
			}
			icon := ""
			if r.lit(n, "icons") == "true" {
				icon = toneIcons[x.tone]
			}
			if icon != "" {
				class += " sf-answer-icon"
			}
			r.tag("label", a("class", class))
			r.tag("input", a("type", "radio"), a("id", id+"-"+strconv.Itoa(j)), a("name", ct.key+"-"+strconv.Itoa(i)), when(ct.named, a("data-sf-value", ct.key)),
				a("value", x.value), opt("data-comment", comment), on("checked", x.value == g.Value), on("disabled", !usable || it.Disabled),
				when(lack == "value", a("aria-invalid", "true")), opt("data-update", r.lit(n, "update")))
			r.icon(icon)
			r.esc(x.label)
			r.end("label")
		}
		if usable {
			r.tag("button", a("type", "button"), a("class", "sf-answer-clear"), a("aria-label", r.message("clear")), a("title", r.message("clear")), on("disabled", it.Disabled))
			r.esc("×")
			r.end("button")
		}
		r.end("div")
		if !it.Disabled {
			// Pole komentarza jest na stronie zawsze; arkusz pokazuje je, gdy odpowiedź go dopuszcza albo gdy coś w nim jest.
			r.tag("div", a("class", "sf-comment"))
			r.tag("textarea", a("class", "sf-input sf-text"), a("id", id+"-c"), a("rows", "2"), when(ct.named, a("data-sf-value", ct.key)),
				a("placeholder", r.message("comment")), a("aria-label", r.message("comment")+": "+it.Caption), on("disabled", !ct.enabled), on("readonly", ct.readonly),
				when(lack == "comment", a("aria-invalid", "true")), opt("data-update", r.lit(n, "update")))
			r.b.WriteString("\n") // pierwszy znak końca wiersza w textarea przeglądarka pomija
			r.esc(g.Comment)
			r.b.WriteString("</textarea>")
			r.end("div")
		}
		r.end("div")
	}
	r.tag("div", a("class", "sf-checklist-count"))
	r.esc(r.message("answered") + ": ")
	r.tag("span", a("data-sf-answered", ""))
	r.b.WriteString(strconv.Itoa(done) + "</span> / " + strconv.Itoa(asked))
	r.end("div")
	r.end("div")
}

// textChecklist: każde pytanie, pod nim odpowiedzi do wyboru w wierszu i komentarz, na końcu licznik odpowiedzi.
func textChecklist(t *texter, ct control, w int, c textCtx) block {
	n := ct.n
	var got map[string]Answer
	if rt, ok := t.st.(*Runtime); ok {
		got = rt.bound[n.Key].ext.(*Checklist).Answers
	}
	usable := ct.enabled && !ct.readonly
	var out block
	asked, done := 0, 0
	for _, it := range t.st.items(questionNode(n)) {
		g := got[it.Value]
		out = append(out, wrap(it.Caption, w)...)
		var pieces []string
		for _, x := range answers(n, t.st.loc()) {
			pieces = append(pieces, t.mark(true, x.value == g.Value, usable && !it.Disabled)+" "+x.label)
		}
		for _, l := range t.inline(pieces, w-2, 2) {
			out = append(out, "  "+l)
		}
		if it.Disabled {
			continue
		}
		asked++
		if g.Value != "" {
			done++
		}
		if g.Comment != "" {
			out = append(out, "  "+t.fitAt(n, it.Caption, t.msg("comment")+": "+g.Comment, w-2))
		}
	}
	return append(out, t.cut(t.msg("answered")+": "+strconv.Itoa(done)+" / "+strconv.Itoa(asked), w))
}
