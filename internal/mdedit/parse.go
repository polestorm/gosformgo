package mdedit

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// linkLabel is the label of a link definition by CommonMark: in square brackets, without an unescaped square
// bracket inside. One for all places that ask whether a line is a definition.
const linkLabel = `\[(?:[^\[\]\\]|\\(?s:.))*\]`

var (
	defStart    = regexp.MustCompile(`^` + linkLabel + `:`)
	defAnywhere = regexp.MustCompile(`(?m)^[ \t>*+\-0-9.)]*` + linkLabel + `:`)
	noteLine    = regexp.MustCompile(`(?m)^\[\^[^\] \t\[]+\]:`)
	taskText    = regexp.MustCompile(`^\[([ xX])\](?:[ \t]+|\n|$)`)
)

// hasRefs: the source may contain a link or footnote definition, so a square bracket alone may mean something.
func hasRefs(src string) bool { return defAnywhere.MatchString(src) }

// eol converts CRLF line endings and lone CRs to LF; one replacer for the whole package.
var eol = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// reader converts the tree of blocks (blocks.go) into the editor's document.
type reader struct {
	lines []string
	refs  bool
}

// Parse splits markdown into blocks. It never fails: what the editor cannot change becomes a Raw block.
func Parse(src string) []Block {
	src = eol.Replace(src)
	r := reader{strings.Split(src, "\n"), hasRefs(src)}
	root, ok := blocksOf(r.lines)
	if !ok { // nested without limit: the whole document is left alone
		whole := &node{kind: htmlNode, last: len(r.lines) - 1}
		for blank(r.lines[whole.first]) {
			whole.first++
		}
		for blank(r.lines[whole.last]) {
			whole.last--
		}
		root = &node{kids: []*node{whole}}
	}
	read := make([][]Block, len(root.kids))
	for i, n := range root.kids {
		read[i] = r.blocks(n)
	}
	// Adjacency that cannot be kept after the block is written anew. From the end, because it also depends on whether
	// the next list is read.
	for i := len(root.kids) - 1; i >= 0; i-- {
		n := root.kids[i]
		if n.kind != listNode {
			// A table header right under a paragraph: separated by an empty line it could start a list or code.
			if n.kind == paraNode && i+1 < len(root.kids) && root.kids[i+1].kind == tableNode && root.kids[i+1].first == n.last+1 {
				read[i] = nil
			}
			continue
		}
		if i+1 < len(root.kids) {
			next := root.kids[i+1]
			// An indented block next to a list: written with a narrower gap, the list would pull it into an item.
			if width, _ := (&cursor{s: r.lines[next.first]}).indent(); width > 1 && !(next.kind == listNode && read[i+1] != nil) {
				read[i] = nil
			}
		}
		if twins(root.kids, i) {
			read[i] = nil
		}
	}
	var doc []Block
	for i, n := range root.kids {
		blocks := read[i]
		if blocks == nil {
			blocks = []Block{{Kind: Raw, Src: r.source(n.first, n.last)}}
		}
		next := len(r.lines)
		if i+1 < len(root.kids) {
			next = root.kids[i+1].first
		}
		blocks[len(blocks)-1].Gap = gap(r.lines, n.last+1, next)
		for _, b := range blocks {
			b.Index = len(doc) + 1
			doc = append(doc, b)
		}
	}
	return doc
}

func (r *reader) source(first, last int) string { return strings.Join(r.lines[first:last+1], "\n") }

// gap is the gap between blocks to the character: the end of line end-1 and the empty lines up to next.
func gap(lines []string, end, next int) string {
	text := strings.Join(lines[end:next], "\n")
	if end < next {
		text = "\n" + text
	}
	if next < len(lines) {
		text += "\n"
	}
	return text
}

// twins: next to it stands a second list of the same kind, separated only by a change of marker. This boundary is
// not visible on the page.
func twins(kids []*node, i int) bool {
	for _, k := range []int{i - 1, i + 1} {
		if k >= 0 && k < len(kids) && kids[k].kind == listNode && kids[k].ordered == kids[i].ordered {
			return true
		}
	}
	return false
}

// blocks reads a top-level block; nil means that it has to be left alone.
func (r *reader) blocks(n *node) []Block {
	b := Block{Src: r.source(n.first, n.last)}
	ok := false
	switch n.kind {
	case headingNode:
		line := strings.TrimLeft(b.Src, " ")
		level := runLen(line, 0)
		text := strings.Trim(line[level:], " \t")
		// # characters at the end close the heading when whitespace stands before them or there is nothing.
		if t := strings.TrimRight(text, "#"); t == "" || t != strings.TrimRight(t, " \t") {
			text = strings.TrimRight(t, " \t")
		}
		b.Kind = "h" + strconv.Itoa(level)
		b.Spans, ok = readInline(text, r.refs)
	case fenceNode:
		code := strings.Join(n.text, "\n")
		b.Kind, b.Info, b.Spans = Fenced, n.info, appendSpan(nil, Span{Text: code})
		// One empty line in the editor does not differ from an empty block, and Decode will not accept a tab in the info
		// string.
		ok = n.shut && (code != "" || len(n.text) == 0) && !strings.ContainsFunc(n.info, unicode.IsControl)
	case paraNode:
		b.Kind = Para
		b.Spans, ok = r.text(strings.Join(n.text, "\n"))
	case listNode:
		items, starts, ok := r.items(n, 0, nil, nil)
		if !ok {
			return nil
		}
		for k := range items {
			stop := n.last + 1
			if k+1 < len(items) {
				stop = starts[k+1]
			}
			last := stop - 1
			for blank(r.lines[last]) {
				last--
			}
			items[k].Src, items[k].Gap = r.source(starts[k], last), gap(r.lines, last+1, stop)
		}
		items[0].Edge |= 1
		items[len(items)-1].Edge |= 2
		return items
	}
	if !ok {
		return nil
	}
	return []Block{b}
}

// text reads a paragraph. A link definition stays unchanged, and so does a footnote definition, which some readers
// do not know and which interrupts a paragraph for others, and a text made only of whitespace and control
// characters that would be lost when writing.
func (r *reader) text(s string) ([]Span, bool) {
	if defStart.MatchString(s) || noteLine.MatchString(s) {
		return nil, false
	}
	spans, ok := readInline(strings.TrimRight(s, " \t"), r.refs)
	return spans, ok && slices.ContainsFunc(spans, func(s Span) bool { return strings.TrimSpace(clean(s.Text, false)) != "" })
}

// items appends the list items together with sublists and the first lines of those items. An item that has more
// than one paragraph and the lists under it leaves the whole list alone.
func (r *reader) items(list *node, depth int, out []Block, starts []int) ([]Block, []int, bool) {
	if depth >= maxDepth || list.ordered && list.kids[0].number == 0 { // a list starting from zero cannot be written in the document
		return nil, nil, false
	}
	loose := spaced(list.kids)
	for _, item := range list.kids {
		loose = loose || spaced(item.kids)
	}
	for i, item := range list.kids {
		b := Block{Kind: Bullet, Depth: depth, Marker: string(item.marker), Loose: loose}
		if list.ordered {
			b.Kind = Ordered
			if i == 0 && item.number != 1 {
				b.Start = item.number
			}
		}
		if len(item.kids) > 0 {
			if item.kids[0].kind != paraNode { // also a sublist under an empty item, which cannot be written after a change
				return nil, nil, false
			}
			text, ok := strings.Join(item.kids[0].text, "\n"), false
			if m := taskText.FindStringSubmatch(text); m != nil && len(text) > 3 {
				if list.ordered || strings.HasSuffix(m[0], "\n") {
					return nil, nil, false
				}
				b.Kind, b.Done, text = Task, m[1] != " ", text[len(m[0]):]
			}
			if b.Spans, ok = r.text(text); !ok {
				return nil, nil, false
			}
		}
		out, starts = append(out, b), append(starts, item.first)
		for k, kid := range item.kids {
			if k == 0 {
				continue
			}
			ok := kid.kind == listNode && !twins(item.kids, k)
			if ok {
				out, starts, ok = r.items(kid, depth+1, out, starts)
			}
			if !ok {
				return nil, nil, false
			}
		}
	}
	return out, starts, true
}

// spaced: there is an empty line between neighbouring blocks.
func spaced(kids []*node) bool {
	for i := 1; i < len(kids); i++ {
		if kids[i].first > kids[i-1].last+1 {
			return true
		}
	}
	return false
}

// sibling returns the previous item of the same list as the item of level depth appended at the end, or -1.
func sibling(before []Block, depth int) int {
	for i := len(before) - 1; i >= 0 && before[i].Depth >= depth; i-- {
		if before[i].Depth == depth {
			return i
		}
	}
	return -1
}

// spread extends the gaps to the whole list: one is enough to make the whole list loose.
func spread(items []Block) {
	same := func(i int) int {
		k := sibling(items[:i], items[i].Depth)
		if k >= 0 && (items[k].Kind == Ordered) != (items[i].Kind == Ordered) {
			return -1
		}
		return k
	}
	for i := range items {
		if k := same(i); k >= 0 && items[k].Loose {
			items[i].Loose = true
		}
	}
	for i := len(items) - 1; i >= 0; i-- {
		if k := same(i); k >= 0 && items[i].Loose {
			items[k].Loose = true
		}
	}
}
