package sform

import (
	_ "embed"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

// Element <causes>: analiza przyczyn metodą 5 × dlaczego (ADR 0056, „Dalej”). Program podaje problem
// (Causes.Problem, np. opis niezgodności), użytkownik odpowiada na kolejne „Dlaczego?”. Następne pytanie pojawia
// się, gdy poprzednie ma odpowiedź, najwyżej steps razy (domyślnie 5); ostatnia odpowiedź to przyczyna
// źródłowa, którą element tak oznacza. Wartość to lista odpowiedzi w kolejności (Causes.Whys).

//go:embed assets/causes.css
var causesCSS string

// Causes is the program side of <causes>. Problem is what happened, shown above the questions; Whys holds the
// answers to the questions "Why?" in order. The last answer is the root cause.
type Causes struct {
	Problem string
	Whys    []string
	Control
}

// Root returns the root cause: the last answer, or "" while there is none.
func (c *Causes) Root() string {
	for i := len(c.Whys) - 1; i >= 0; i-- {
		if s := strings.TrimSpace(c.Whys[i]); s != "" {
			return s
		}
	}
	return ""
}

func init() {
	register("causes", &element{
		doc: "An analysis of causes by asking why five times: each answer opens the next question, and the last one is the root cause.",
		docs: map[string]string{
			"steps": "The largest number of questions; 5 when not given.",
		},
		domain: "qms",
		attrs:  attrs(valueControl, map[string]attrSpec{"steps": intLit}),
		flow:   true, control: true, leaf: true, noCell: true,
		goType: reflect.TypeFor[Causes](),
		bind:   func(field any) *binding { p := field.(*Causes); return &binding{ctl: &p.Control, ext: p} },
		preview: func(*previewer, *Node) any {
			return &Causes{Problem: "Housing cracked in the drop test", Whys: []string{
				"The wall is thinner than drawn at the corner",
				"The mould wears at the corner",
				"The mould is not in the maintenance plan",
			}}
		},
		check: func(p *parser, n *Node) {
			if v, ok := n.attrs["steps"]; ok {
				if k, _ := strconv.Atoi(v.Raw); k < 2 || k > 20 {
					p.fail(n.Line, CodeBadValue, "<causes> steps must be from 2 to 20")
				}
			}
		},
		accept: acceptCauses,
		empty:  func(b *binding) bool { return b.ext.(*Causes).Root() == "" },
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			var lines []string
			for i, s := range b.ext.(*Causes).Whys {
				if s = strings.TrimSpace(s); s != "" {
					lines = append(lines, strconv.Itoa(i+1)+". "+s)
				}
			}
			text := strings.Join(lines, "\n")
			return SnapshotField{text, text}, true
		},
		input: inputCauses, drawTextInput: textCauses,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   causesCSS,
	})
}

func steps(n *Node) int {
	if k, err := strconv.Atoi(n.attrs["steps"].Raw); err == nil {
		return k
	}
	return 5
}

func causesOf(st state, n *Node) *Causes {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Causes)
	}
	return &Causes{}
}

// asked to liczba pytań na stronie: odpowiedziane i jedno puste za nimi, najwyżej steps.
func asked(c *Causes, n *Node) int {
	filled := len(c.Whys)
	for filled > 0 && strings.TrimSpace(c.Whys[filled-1]) == "" {
		filled--
	}
	return min(filled+1, steps(n))
}

// acceptCauses przyjmuje odpowiedzi ze strony: {"0": "…", "1": "…"}. Odpowiedzi ponad steps nie przechodzą,
// puste na końcu odpadają.
func acceptCauses(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	raw, ok := values[n.Key].(string)
	var sent map[string]string
	if !ok || !seen.editable[n.Key] || json.Unmarshal([]byte(raw), &sent) != nil {
		return nil
	}
	c := b.ext.(*Causes)
	next := make([]string, steps(n))
	for i := range next {
		if s, ok := sent[strconv.Itoa(i)]; ok {
			next[i] = s
		} else if i < len(c.Whys) {
			next[i] = c.Whys[i]
		}
	}
	for len(next) > 0 && strings.TrimSpace(next[len(next)-1]) == "" {
		next = next[:len(next)-1]
	}
	if strings.Join(next, "\x00") == strings.Join(c.Whys, "\x00") {
		return nil
	}
	c.Whys = next
	touched[n.Key] = true
	if n.Key != rt.typing {
		rt.force[n.Key] = true // następne pytanie i oznaczenie przyczyny źródłowej zależą od odpowiedzi
	}
	return []change{{n: n, row: -1}}
}

func inputCauses(r *renderer, ct control) {
	n := ct.n
	c := causesOf(r.st, n)
	r.snap.clickable[n.Key] = ct.enabled && !ct.readonly
	count := asked(c, n)
	root := len(c.Whys) - 1
	for root >= 0 && strings.TrimSpace(c.Whys[root]) == "" {
		root--
	}
	sent := map[string]string{}
	answer := func(i int) string {
		if i < len(c.Whys) {
			return c.Whys[i]
		}
		return ""
	}
	for i := range count {
		sent[strconv.Itoa(i)] = answer(i)
	}
	text, _ := json.Marshal(sent)
	r.tag("div", a("class", "sf-causes"), a("id", ct.id), a("role", "group"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), a("data-sf-text", string(text)), a("data-sf-collect", ""))
	r.b.WriteString("\n")
	if c.Problem != "" {
		r.tag("div", a("class", "sf-causes-problem"))
		r.b.WriteString(`<span class="sf-causes-tag">`)
		r.esc(r.message("problem"))
		r.b.WriteString("</span>")
		r.esc(c.Problem)
		r.end("div")
	}
	r.tag("ol")
	for i := range count {
		id := ct.id + "-" + strconv.Itoa(i)
		class := "sf-why"
		if i == root {
			class += " sf-why-root"
		}
		r.tag("li", a("class", class))
		r.tag("label", a("for", id), a("class", "sf-why-ask"))
		r.esc(r.message("why"))
		r.end("label")
		r.tag("input", a("class", "sf-input"), a("id", id), a("autocomplete", "off"), a("value", answer(i)), a("data-sf-part", strconv.Itoa(i)),
			when(ct.named, a("data-sf-value", ct.key)), on("disabled", !ct.enabled), on("readonly", ct.readonly), opt("data-update", r.lit(n, "update")),
			when(i == root, a("aria-describedby", id+"-root")))
		if i == root {
			r.b.WriteString(`<span class="sf-why-mark sf-tone-warning" id="` + id + `-root">`)
			r.esc(r.message("root-cause"))
			r.b.WriteString("</span>")
		}
		r.end("li")
	}
	r.end("ol")
	r.end("div")
}

// textCauses: problem, potem pytania z numerem i odpowiedzią; przyczyna źródłowa oznaczona w nawiasie.
func textCauses(t *texter, ct control, w int, _ textCtx) block {
	n := ct.n
	c := causesOf(t.st, n)
	var out block
	if c.Problem != "" {
		out = append(out, wrap(t.msg("problem")+": "+c.Problem, w)...)
	}
	root := c.Root()
	for i := range asked(c, n) {
		a := ""
		if i < len(c.Whys) {
			a = strings.TrimSpace(c.Whys[i])
		}
		line := strconv.Itoa(i+1) + ". " + t.msg("why") + " " + a
		if a != "" && a == root && i == len(c.Whys)-1 {
			line += " [" + t.msg("root-cause") + "]"
		}
		for j, s := range wrap(line, w-3) {
			lead := ""
			if j > 0 {
				lead = "   "
			}
			out = append(out, lead+t.cut(s, w-len(lead)))
		}
	}
	return out
}
