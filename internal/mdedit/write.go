package mdedit

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Markdown assembles the source. Blocks with their Src come back unchanged, and changed ones are written
// uniformly.
func Markdown(doc []Block) string {
	doc = slices.DeleteFunc(slices.Clone(doc), func(b Block) bool { return b.Kind == Para && b.Src == "" && len(tidy(b.Spans)) == 0 })
	refs := slices.ContainsFunc(doc, func(b Block) bool { return b.Kind == Raw && hasRefs(b.Src) })
	var out strings.Builder
	for i := 0; i < len(doc); {
		end := i + 1
		kept := doc[i].Src != ""
		if doc[i].list() {
			for end < len(doc) && doc[end].list() {
				end++
			}
			kept = keptList(doc[i:end])
		}
		switch {
		case kept:
			for k := i; k < end; k++ {
				out.WriteString(doc[k].Src)
				if k+1 < end {
					out.WriteString(doc[k].Gap)
				}
			}
		case doc[i].list():
			writeList(&out, doc[i:end], refs)
		case doc[i].Kind == Fenced:
			out.WriteString(fenced(doc[i]))
		case doc[i].Kind == Table:
			out.WriteString(table(doc[i], refs))
		case doc[i].heading() > 0:
			text := inline(flat(doc[i].Spans), refs)
			if strings.HasSuffix(text, "#") && !strings.HasSuffix(text, `\#`) {
				text = text[:len(text)-1] + `\#`
			}
			out.WriteString(strings.TrimRight(strings.Repeat("#", doc[i].heading())+" "+text, " "))
		default:
			out.WriteString(inline(doc[i].Spans, refs))
		}
		last := doc[end-1]
		if end < len(doc) {
			out.WriteString(gapBetween(last, doc[end], kept))
		} else if last.Index > 0 {
			out.WriteString(last.Gap)
		}
		i = end
	}
	return out.String()
}

// fenced: the fence is longer than every run of the same character in the code.
func fenced(b Block) string {
	text, sign, info := b.Text(), "`", strings.TrimSpace(b.Info)
	if strings.Contains(info, "`") {
		sign = "~"
		if info[0] == '~' {
			info = " " + info
		}
	}
	size := 3
	for i := 0; i < len(text); i++ {
		if text[i] == sign[0] {
			n := runLen(text, i)
			size = max(size, n+1)
			i += n - 1
		}
	}
	if text != "" {
		text += "\n"
	}
	fence := strings.Repeat(sign, size)
	return fence + info + "\n" + text + fence
}

// table: the first row is the header, because the syntax requires it, and shorter rows get empty cells.
func table(b Block, refs bool) string {
	var out strings.Builder
	columns := b.columns()
	for i, row := range b.Rows {
		if i > 0 {
			out.WriteString("\n")
		}
		for j := range columns {
			text := ""
			if j < len(row) {
				spans := flat(row[j])
				odd := strings.Contains(Block{Spans: spans}.Text(), `\|`)
				for k := range spans {
					spans[k].Link = strings.ReplaceAll(spans[k].Link, "|", "%7C")
					if odd {
						spans[k].Marks &^= Code // a bar after a backslash in code would split the cell
					}
				}
				text = inlineIn(spans, refs, true)
			}
			out.WriteString(strings.TrimRight("| "+text, " ") + " ")
		}
		out.WriteString("|")
		if i == 0 {
			out.WriteString("\n" + strings.Repeat("| --- ", columns) + "|")
		}
	}
	return out.String()
}

func flat(spans []Span) []Span {
	out := slices.Clone(spans)
	for i := range out {
		out[i].Text = strings.ReplaceAll(out[i].Text, "\n", " ")
	}
	return out
}

// gapBetween: neighbours from the source keep their gap, provided that without an empty line they would still be
// separate blocks.
func gapBetween(a, b Block, kept bool) string {
	if a.Index > 0 && b.Index == a.Index+1 && a.Gap != "" {
		// The item „- |” right under a changed paragraph could become the line of dashes under a table header.
		if first, _, _ := strings.Cut(b.Src, "\n"); !kept && a.Kind == Para && strings.Contains(first, "|") && tableRule.MatchString(strings.TrimLeft(first, " ")) {
			return "\n\n"
		}
		if strings.Count(a.Gap, "\n") > 1 || kept && b.Src != "" || a.heading() > 0 || a.Kind == Fenced || a.Kind == Para && b.Kind == Fenced || a.Kind == Para && (b.heading() > 0 || b.Kind == Bullet || b.Kind == Task) && strings.TrimSpace(b.Text()) != "" {
			return a.Gap
		}
	}
	return "\n\n"
}

// keptList: nobody touched any item and none is missing.
func keptList(items []Block) bool {
	for i, b := range items {
		if b.Src == "" || i > 0 && b.Index != items[i-1].Index+1 {
			return false
		}
		if starts := b.Edge&1 != 0; i == 0 && !starts {
			return false
		}
		// Two lists from the source may stand side by side; each must be whole.
		if i+1 < len(items) && (b.Edge&2 != 0) != (items[i+1].Edge&1 != 0) {
			return false
		}
	}
	return items[len(items)-1].Edge&2 != 0
}

func writeList(out *strings.Builder, items []Block, refs bool) {
	type level struct {
		kind, marker string
		number       int
		content      int // the column at which the item's content starts
	}
	var levels []level
	items = slices.Clone(items)
	for i := range items { // the level may not jump by two, and an empty item may not have a sublist
		deepest := 0
		if i > 0 {
			deepest = items[i-1].Depth
			if len(tidy(items[i-1].Spans)) > 0 {
				deepest++
			}
		}
		items[i].Depth = min(items[i].Depth, deepest)
	}
	spread(items)
	for i, b := range items {
		depth := b.Depth
		kind := b.Kind
		if kind == Task {
			kind = Bullet // tasks and items may stand in one list
		}
		if depth < len(levels) {
			levels = levels[:depth+1]
		}
		if depth == len(levels) || levels[depth].kind != kind {
			marker := b.Marker
			if kind == Ordered && marker != ")" {
				marker = "."
			} else if kind == Bullet && (marker == "" || !strings.Contains("-*+", marker)) {
				marker = "-"
			}
			lv := level{kind: kind, marker: marker, number: max(b.Start, 1)}
			if depth == len(levels) {
				levels = append(levels, lv)
			} else {
				levels[depth] = lv
			}
		} else if levels[depth].number < maxListNumber {
			// A number longer than nine digits is no longer a list item; only the number of the first item counts.
			levels[depth].number++
		}
		lv := &levels[depth]
		indent := 0
		if depth > 0 {
			indent = levels[depth-1].content
		}
		sign := lv.marker
		if kind == Ordered {
			sign = strconv.Itoa(lv.number) + sign
		}
		lv.content = indent + len(sign) + 1
		text := inline(b.Spans, refs)
		if i > 0 {
			out.WriteString("\n")
			prev := items[i-1]
			nested := prev.Depth < b.Depth
			// An empty item and a list starting from a number other than 1 will not start right under the text of the item
			// above.
			if nested && (prev.Loose || text == "" || kind == Ordered && lv.number != 1) || !nested && b.Loose {
				out.WriteString("\n")
			}
		}
		pad := strings.Repeat(" ", indent)
		box := ""
		if b.Kind == Task && text != "" { // markdown does not know an empty task
			box = map[bool]string{false: "[ ] ", true: "[x] "}[b.Done]
		}
		text = strings.ReplaceAll(text, "\n", "\n"+strings.Repeat(" ", lv.content))
		out.WriteString(strings.TrimRight(pad+sign+" "+box+text, " "))
	}
}

type cell struct {
	r     rune
	marks int
	link  string
}

// inline writes the text of a block. The rules of markers are intricate (an asterisk inside a word, before a
// bracket, next to another one), so we read the result back and, when it does not match what it was meant to
// mean, try a more careful notation. When there is none, the emphasis is lost, never the text.
func inline(spans []Span, refs bool) string { return inlineIn(spans, refs, false) }

// inlineIn: in a table cell a bar has a backslash also in code; splitting the row into cells removes it.
func inlineIn(spans []Span, refs, table bool) string {
	for _, marks := range []int{Bold | Italic | Strike | Code, Bold | Italic | Code, Bold | Code, Code, 0} {
		plain := slices.Clone(spans)
		for i := range plain {
			plain[i].Marks &= marks
		}
		cells := tidy(plain)
		want := render(cells)
		attempts := 16
		if len(cells) > longText {
			attempts = 1
		}
		for attempt := range attempts {
			w := writer{cells: cells, refs: refs, table: table, under: attempt&1 != 0, guard: attempt&2 != 0, inner: attempt&4 != 0, heavy: attempt&8 != 0}
			text := w.write()
			read := text
			if table {
				read = strings.ReplaceAll(text, `\|`, "|")
			}
			if got, ok := parseInline(read, false); ok && slices.Equal(got, want) {
				return text
			}
		}
	}
	w := writer{cells: tidy([]Span{{Text: Block{Spans: spans}.Text()}}), table: table, heavy: true}
	return w.write()
}

func render(cells []cell) (spans []Span) {
	for _, c := range cells {
		spans = appendSpan(spans, Span{string(c.r), c.marks, c.link})
	}
	return spans
}

// tidy removes what markdown will not carry: emphasis of mere spaces at the edge and spaces at the ends of lines.
func tidy(spans []Span) []cell {
	var cells []cell
	for _, sp := range spans {
		for _, r := range sp.Text {
			c := cell{r, sp.Marks, sp.Link}
			if r == '\n' {
				c.marks, c.link = c.marks&^Code, ""
			}
			cells = append(cells, c)
		}
	}
	plain := func(c cell) bool { return unicode.IsSpace(c.r) && c.marks&Code == 0 }
	var out []cell
	for _, c := range cells {
		if c.r == '\n' {
			for len(out) > 0 && plain(out[len(out)-1]) && out[len(out)-1].r != '\n' {
				out = out[:len(out)-1]
			}
		}
		if c.r != '\n' && plain(c) && (len(out) == 0 || out[len(out)-1].r == '\n') {
			continue
		}
		if c.r == '\n' && len(out) == 0 {
			continue
		}
		out = append(out, c)
	}
	for len(out) > 0 && plain(out[len(out)-1]) {
		out = out[:len(out)-1]
	}
	for i := 0; i < len(out); { // a link without visible text has nothing to show
		j, shown := i, false
		for ; j < len(out) && out[j].link == out[i].link; j++ {
			shown = shown || !unicode.IsSpace(out[j].r)
		}
		for ; !shown && i < j; i++ {
			out[i].link = ""
		}
		i = j
	}
	for _, mark := range []int{Bold, Italic, Strike} {
		for i := range out {
			if plain(out[i]) && out[i].marks&mark != 0 && (i == 0 || out[i-1].marks&mark == 0) {
				out[i].marks &^= mark
			}
		}
		for i := len(out) - 1; i >= 0; i-- {
			if plain(out[i]) && out[i].marks&mark != 0 && (i+1 == len(out) || out[i+1].marks&mark == 0) {
				out[i].marks &^= mark
			}
		}
	}
	return out
}

type writer struct {
	cells []cell
	refs  bool
	table bool // table cell
	inner bool // bold inside italics instead of italics inside bold
	under bool // italics with underscores
	guard bool // a character next to a marker written as a number, when otherwise the marker would not work
	heavy bool // every punctuation character with a backslash
	out   strings.Builder
}

func (w *writer) sign(mark int) string {
	switch mark {
	case Bold:
		return "**"
	case Strike:
		return "~~"
	}
	if w.under {
		return "_"
	}
	return "*"
}

func (w *writer) write() string {
	var open []int
	link, outside := "", 0           // outside: how many open emphases stand before the link's bracket
	until := func(i, mark int) int { // how far the emphasis reaches
		j := i
		for j < len(w.cells) && w.cells[j].marks&mark != 0 {
			j++
		}
		return j
	}
	closeTo := func(n int) {
		for len(open) > n {
			w.out.WriteString(w.sign(open[len(open)-1]))
			open = open[:len(open)-1]
		}
	}
	for i := 0; i <= len(w.cells); {
		var c cell
		if i < len(w.cells) {
			c = w.cells[i]
		}
		keep := 0
		for keep < len(open) && c.marks&open[keep] != 0 {
			keep++
		}
		if link != "" && (c.link != link || keep < outside) {
			closeTo(outside)
			w.out.WriteString("](" + link + ")")
			link = ""
			keep = min(keep, outside)
		}
		closed := keep < len(open)
		closeTo(keep)
		if i == len(w.cells) {
			break
		}
		linkEnd := i
		for c.link != "" && linkEnd < len(w.cells) && w.cells[linkEnd].link == c.link {
			linkEnd++
		}
		bracket := func() {
			w.out.WriteString("[")
			link, outside = c.link, len(open)
		}
		var fresh []int
		for _, mark := range []int{Bold, Italic, Strike} {
			if c.marks&mark != 0 && !slices.Contains(open, mark) {
				fresh = append(fresh, mark)
			}
		}
		if w.inner {
			slices.Reverse(fresh)
		}
		slices.SortStableFunc(fresh, func(a, b int) int { return until(i, b) - until(i, a) })
		for _, mark := range fresh {
			if c.link != link && until(i, mark) < linkEnd {
				bracket() // the emphasis ends inside the link, so it must start in it
			}
			w.out.WriteString(w.sign(mark))
			open = append(open, mark)
		}
		if c.link != link {
			bracket()
		}
		if c.marks&Code != 0 {
			j := i
			var code strings.Builder
			for j < len(w.cells) && w.cells[j].marks == c.marks && w.cells[j].link == c.link {
				code.WriteRune(w.cells[j].r)
				j++
			}
			span := codeSpan(code.String())
			if w.table {
				span = strings.ReplaceAll(span, "|", `\|`)
			}
			w.out.WriteString(span)
			i = j
			continue
		}
		next := i+1 < len(w.cells) && (w.cells[i+1].marks != c.marks || w.cells[i+1].link != c.link)
		if w.guard && (next && isSpace(c.r) && c.r != '\n' || (next && w.opensAt(i+1) || closed || len(open) == 0 && next) && !isSpace(c.r) && !isPunct(c.r)) {
			fmt.Fprintf(&w.out, "&#%d;", c.r)
		} else {
			w.out.WriteString(w.escape(i))
		}
		i++
	}
	return w.out.String()
}

func (w *writer) opensAt(i int) bool { return w.cells[i].marks&^w.cells[i-1].marks != 0 }

func codeSpan(s string) string {
	longest := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '`' {
			n := runLen(s, i)
			longest = max(longest, n)
			i += n - 1
		}
	}
	fence := strings.Repeat("`", longest+1)
	if longest > 0 && (s[0] == '`' || s[len(s)-1] == '`') || len(s) > 2 && s[0] == ' ' && s[len(s)-1] == ' ' && strings.Trim(s, " ") != "" {
		s = " " + s + " "
	}
	return fence + s + fence
}

// maxListNumber is the largest list item number in CommonMark (nine digits, as in numbered).
const maxListNumber = 999999999

var (
	lineStart = regexp.MustCompile(`^(?:#{1,6}(?:[ \n]|$)|[-+*](?:[ \n]|$)|>|[-=:|]|\+|_(?: *_){2}|~{3})`)
	numbered  = regexp.MustCompile(`^[0-9]{1,9}[.)](?:[ \n]|$)`)
	web       = regexp.MustCompile(`(?:https?://|www\.)\S*$`)
)

// escape writes the character i, with a backslash only where without it it would have a meaning.
func (w *writer) escape(i int) string {
	r := w.cells[i].r
	if r == '\n' {
		return "\\\n"
	}
	s := string(r)
	if r >= utf8.RuneSelf || !asciiPunct(byte(r)) {
		return s
	}
	if w.heavy || w.table && r == '|' {
		return `\` + s
	}
	start := i
	for start > 0 && w.cells[start-1].r != '\n' {
		start--
	}
	ahead := func(from int) string {
		var b strings.Builder
		for j := from; j < len(w.cells) && j < from+40 && w.cells[j].marks&Code == 0; j++ {
			b.WriteRune(w.cells[j].r)
		}
		return b.String()
	}
	if i == start && lineStart.MatchString(ahead(i)) {
		return `\` + s
	}
	if (r == '.' || r == ')') && i-start <= 9 {
		if line := ahead(start); numbered.MatchString(line) && strings.IndexAny(line, ".)") == i-start {
			return `\` + s
		}
	}
	space := func(j int) bool { return j < 0 || j >= len(w.cells) || isSpace(w.cells[j].r) }
	word := func(j int) bool {
		return j >= 0 && j < len(w.cells) && (unicode.IsLetter(w.cells[j].r) || unicode.IsDigit(w.cells[j].r)) && w.cells[j].marks == w.cells[i].marks
	}
	switch r {
	case '\\':
		if i+1 == len(w.cells) || w.cells[i+1] != (cell{w.cells[i+1].r, w.cells[i].marks, w.cells[i].link}) || w.cells[i+1].r == '\n' || w.cells[i+1].r < utf8.RuneSelf && asciiPunct(byte(w.cells[i+1].r)) {
			return `\\`
		}
	case '`', '[', ']':
		if r == '`' || w.refs || w.cells[i].link != "" {
			return `\` + s
		}
		if text := ahead(i); r == '[' && (i == start || strings.Contains(text, "](") || strings.HasPrefix(text, "[^") || strings.HasPrefix(text, "[[")) || r == ']' && strings.HasPrefix(text, "](") {
			return `\` + s
		}
	case '*':
		if !(space(i-1) && space(i+1)) {
			return `\*`
		}
	case '_':
		if !(space(i-1) && space(i+1)) && !(word(i-1) && word(i+1)) {
			return `\_`
		}
	case '~':
		if t := ahead(start); !(space(i-1) && space(i+1)) && !web.MatchString(t[:min(len(t), i-start)]) {
			return `\~`
		}
	case '<':
		if t := ahead(i + 1); t != "" && (strings.ContainsRune("/!?", rune(t[0])) || unicode.IsLetter(rune(t[0]))) || t == "" && i+1 < len(w.cells) {
			return `\<`
		}
	case '!':
		if i+1 < len(w.cells) && (w.cells[i+1].r == '[' || w.cells[i+1].link != w.cells[i].link) {
			return `\!`
		}
	case '&':
		if entity.MatchString(ahead(i)) {
			return `\&`
		}
	}
	return s
}
