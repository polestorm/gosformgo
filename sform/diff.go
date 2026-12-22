package sform

import (
	_ "embed"
	"reflect"
	"strings"
	"unicode"
)

// Element <diff>: różnice dwóch wersji tekstu (ADR 0056 pkt 4), np. treści procedury przed zmianą i po niej.
// Program daje obie wersje; różnice słowo po słowie liczy biblioteka (najdłuższy wspólny podciąg), a przy bardzo
// długich tekstach wiersz po wierszu. as="inline" (domyślnie) pokazuje jeden tekst z usuniętym i wstawionym,
// as="split" dwie kolumny: dawny tekst i nowy.

//go:embed assets/diff.css
var diffCSS string

// Diff is the program side of <diff>: two versions of a text. The page shows what was removed from Old and
// what was added in New.
type Diff struct {
	Old, New string
	Control
}

func init() {
	register("diff", &element{
		doc: "The differences between two versions of a text, word by word, such as a procedure before and after a change.",
		docs: map[string]string{
			"as":        "How the differences are shown.",
			"as=inline": "One text with the removed and the added words marked.",
			"as=split":  "Two columns: the old text and the new one.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef, "as": enum("inline", "split")}),
		flow:  true, leaf: true, css: diffCSS,
		goType: reflect.TypeFor[Diff](),
		bind:   func(field any) *binding { p := field.(*Diff); return &binding{ctl: &p.Control, ext: p} },
		preview: func(*previewer, *Node) any {
			return &Diff{
				Old: "The quality inspector takes a sample once a shift and writes the result on the measurement sheet.",
				New: "The operator takes a sample every two hours and writes the result on the measurement sheet; the quality inspector checks the sheet once a shift.",
			}
		},
		render: renderDiff, drawText: textDiff,
	})
}

// diffOp to kawałek tekstu: wspólny (0), usunięty (-1) albo wstawiony (1).
type diffOp struct {
	kind int
	text string
}

// diffTokens dzieli tekst na słowa i odstępy; znak interpunkcji to osobny kawałek.
func diffTokens(s string) []string {
	var out []string
	start, class := 0, -1
	kind := func(r rune) int {
		switch {
		case unicode.IsSpace(r):
			return 0
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return 1
		}
		return 2
	}
	for i, r := range s {
		k := kind(r)
		if i > 0 && (k != class || k == 2) {
			out = append(out, s[start:i])
			start = i
		}
		class = k
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// diffLines dzieli tekst na wiersze razem ze znakiem końca wiersza.
func diffLines(s string) []string {
	var out []string
	for _, l := range strings.SplitAfter(s, "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// diffLimit to największy iloczyn długości, dla którego liczymy podciąg słowo po słowie (pamięć i czas).
const diffLimit = 4_000_000

// textDiff liczy różnice; przy zbyt długich tekstach przechodzi na wiersze, a przy zbyt wielu wierszach
// pokazuje całość jako zamianę.
func textDiffOps(old, new string) []diffOp {
	a, b := diffTokens(old), diffTokens(new)
	if len(a)*len(b) > diffLimit {
		a, b = diffLines(old), diffLines(new)
	}
	if len(a)*len(b) > diffLimit {
		return []diffOp{{-1, old}, {1, new}}
	}
	// lcs[i][j]: długość wspólnego podciągu a[i:] i b[j:].
	lcs := make([][]int32, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int32, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []diffOp
	add := func(kind int, s string) {
		if n := len(out); n > 0 && out[n-1].kind == kind {
			out[n-1].text += s
			return
		}
		out = append(out, diffOp{kind, s})
	}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			add(0, a[i])
			i, j = i+1, j+1
		case lcs[i+1][j] >= lcs[i][j+1]:
			add(-1, a[i])
			i++
		default:
			add(1, b[j])
			j++
		}
	}
	for ; i < len(a); i++ {
		add(-1, a[i])
	}
	for ; j < len(b); j++ {
		add(1, b[j])
	}
	return tidyDiff(out)
}

// tidyDiff skleja krótkie odstępy między zmianami z nimi, żeby „usunięto a b, wstawiono c d” nie rozpadało się
// na słowa przeplatane spacjami.
func tidyDiff(ops []diffOp) []diffOp {
	var out []diffOp
	for k := 0; k < len(ops); k++ {
		op := ops[k]
		if op.kind == 0 && strings.TrimSpace(op.text) == "" && k > 0 && k+1 < len(ops) && ops[k-1].kind != 0 && ops[k+1].kind != 0 {
			// Odstęp między dwiema zmianami należy do obu stron.
			out = append(out, diffOp{-1, op.text}, diffOp{1, op.text})
			continue
		}
		out = append(out, op)
	}
	// Po wstawieniu odstępów: usunięte razem, wstawione razem w każdym ciągu zmian.
	var merged []diffOp
	for k := 0; k < len(out); {
		if out[k].kind == 0 {
			merged = append(merged, out[k])
			k++
			continue
		}
		var del, ins strings.Builder
		for ; k < len(out) && out[k].kind != 0; k++ {
			if out[k].kind < 0 {
				del.WriteString(out[k].text)
			} else {
				ins.WriteString(out[k].text)
			}
		}
		if del.Len() > 0 {
			merged = append(merged, diffOp{-1, del.String()})
		}
		if ins.Len() > 0 {
			merged = append(merged, diffOp{1, ins.String()})
		}
	}
	return merged
}

func diffOf(st state, n *Node) *Diff {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Diff)
	}
	return &Diff{}
}

func renderDiff(r *renderer, n *Node, _ ctx) {
	d := diffOf(r.st, n)
	label, hasLabel := r.st.textProp(n, "caption")
	split := r.lit(n, "as") == "split"
	r.tag("div", a("class", "sf-diff"), a("id", r.id(n)), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)),
		a("role", "group"), when(hasLabel, a("aria-labelledby", r.id(n)+"-label")), when(!hasLabel, a("aria-label", r.message("diff"))))
	if hasLabel {
		r.tag("div", a("class", "sf-part-label"), a("id", r.id(n)+"-label"))
		r.esc(label)
		r.end("div")
	}
	if d.Old == d.New {
		r.tag("div", a("class", "sf-diff-same"))
		r.esc(r.message("no-diff"))
		r.end("div")
		if d.Old != "" {
			r.tag("div", a("class", "sf-diff-text"))
			r.esc(d.Old)
			r.b.WriteString("</div>")
		}
		r.end("div")
		return
	}
	ops := textDiffOps(d.Old, d.New)
	side := func(class, title string, keep int) {
		r.tag("div", a("class", class))
		if title != "" {
			r.tag("div", a("class", "sf-diff-side"))
			r.esc(title)
			r.end("div")
		}
		r.tag("div", a("class", "sf-diff-text"))
		for _, op := range ops {
			switch {
			case op.kind == 0:
				r.esc(op.text)
			case op.kind < 0 && keep <= 0:
				r.b.WriteString("<del>")
				r.esc(op.text)
				r.b.WriteString("</del>")
			case op.kind > 0 && keep >= 0:
				r.b.WriteString("<ins>")
				r.esc(op.text)
				r.b.WriteString("</ins>")
			}
		}
		r.b.WriteString("</div>") // bez końca wiersza: tekst ma white-space: pre-wrap
		r.end("div")
	}
	if split {
		r.tag("div", a("class", "sf-diff-split"))
		side("sf-diff-old", r.message("diff-old"), -1)
		side("sf-diff-new", r.message("diff-new"), 1)
		r.end("div")
	} else {
		side("sf-diff-inline", "", 0)
	}
	r.end("div")
}

// textDiff: usunięte w [-…-], wstawione w {+…+}, jak w narzędziach do porównywania tekstu.
func textDiff(t *texter, n *Node, w int, c textCtx) block {
	d := diffOf(t.st, n)
	var out block
	if d.Old == d.New {
		out = block{t.cut(t.msg("no-diff"), w)}
		for _, l := range wrap(d.Old, w) {
			out = append(out, l)
		}
		return t.partLabel(n, "caption", w, out)
	}
	var b strings.Builder
	for _, op := range textDiffOps(d.Old, d.New) {
		switch op.kind {
		case 0:
			b.WriteString(op.text)
		case -1:
			b.WriteString("[-" + op.text + "-]")
		default:
			b.WriteString("{+" + op.text + "+}")
		}
	}
	for _, l := range wrap(b.String(), w) {
		out = append(out, l)
	}
	return t.partLabel(n, "caption", w, out)
}
