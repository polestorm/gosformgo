package mdedit

import (
	"regexp"
	"strconv"
	"strings"
)

// Splitting the source into blocks by the strategy from the appendix to the CommonMark specification, with GFM
// tables. Every line first matches the open containers from the root down, then may start new blocks, and what is
// left is the content of the last open block. The result is a tree with line ranges; parse.go decides what of it
// the editor can change.

type nodeKind int

const (
	rootNode nodeKind = iota
	quoteNode
	listNode
	itemNode // last container
	paraNode
	tableNode
	headingNode   // from # characters
	underlineNode // underlined
	ruleNode
	fenceNode
	codeNode // made only by indentation
	htmlNode
)

type node struct {
	kind        nodeKind
	open        bool
	up          *node
	kids        []*node
	depth       int
	first, last int // lines of the source; last is the last non-empty one

	text   []string // paragraph: lines without indentation; code block: lines of code
	indent int      // item: indentation of the content; code block: indentation of the fence

	marker  byte // list and item: the character after the number, or the marker alone
	ordered bool
	number  int

	fence  string // the fence characters alone
	info   string
	shut   bool     // the fence is closed
	ending []string // HTML ending at one of these strings, and without them at an empty line
}

func (n *node) container() bool { return n.kind <= itemNode }

// tail is the last block inside, if it is still open.
func (n *node) tail() *node {
	if k := len(n.kids); k > 0 && n.kids[k-1].open {
		return n.kids[k-1]
	}
	return nil
}

// maxNest limits the nesting of containers: nobody writes a deeper document by hand, and the time grows with the
// depth.
const maxNest = 100

type outline struct {
	root *node
	tip  *node // the deepest open block
	n    int   // current line
	deep bool  // maxNest exceeded: the tree must not be used
}

// blocksOf reads the blocks; ok is false when the nesting exceeds maxNest.
func blocksOf(lines []string) (root *node, ok bool) {
	p := &outline{root: &node{open: true}}
	p.tip = p.root
	for i, line := range lines {
		p.n = i
		p.line(line)
		if p.deep {
			return nil, false
		}
	}
	p.closeTo(p.root)
	return p.root, true
}

// add appends an open block; a list that cannot contain it ends.
func (p *outline) add(at *node, n *node) *node {
	for (at.kind == listNode) != (n.kind == itemNode) {
		p.closeTo(at.up)
		at = at.up
	}
	n.open, n.up, n.depth, n.first, n.last = true, at, at.depth+1, p.n, p.n
	p.deep = p.deep || n.depth > maxNest
	at.kids = append(at.kids, n)
	p.tip = n
	return n
}

// closeTo closes everything below n.
func (p *outline) closeTo(n *node) {
	for p.tip != n {
		t := p.tip
		t.open = false
		t.up.last = max(t.up.last, t.last)
		p.tip = t.up
	}
}

var (
	ruleLine   = regexp.MustCompile(`^(?:(?:-[ \t]*){3,}|(?:_[ \t]*){3,}|(?:\*[ \t]*){3,})$`)
	fenceLine  = regexp.MustCompile("^(?:(`{3,})([^`]*)|(~{3,})(.*))$")
	headLine   = regexp.MustCompile(`^#{1,6}(?:[ \t]|$)`)
	setextLine = regexp.MustCompile(`^(?:=+|-+)[ \t]*$`)
	itemMark   = regexp.MustCompile(`^(?:[-*+]|([0-9]{1,9})[.)])(?:[ \t]|$)`)
	tableRule  = regexp.MustCompile(`^\|?[ \t]*:?-+:?[ \t]*(?:\|[ \t]*:?-+:?[ \t]*)*\|?[ \t]*$`)

	htmlText  = regexp.MustCompile(`(?i)^<(?:pre|script|style|textarea)(?:[ \t>]|$)`)
	htmlOther = regexp.MustCompile(`(?i)^</?(?:pre|script|style|textarea)(?:[ \t/>]|$)`)
	htmlBlock = regexp.MustCompile(`(?i)^</?(?:address|article|aside|base|basefont|blockquote|body|caption|center|col|colgroup|dd|details|dialog|dir|div|dl|dt|fieldset|figcaption|figure|footer|form|frame|frameset|h[1-6]|head|header|hr|html|iframe|legend|li|link|main|menu|menuitem|nav|noframes|ol|optgroup|option|p|param|search|section|summary|table|tbody|td|tfoot|th|thead|title|tr|track|ul)(?:[ \t]|/?>|$)`)
	htmlAlone = regexp.MustCompile("^<(?:[a-zA-Z][a-zA-Z0-9-]*(?:[ \\t]+[a-zA-Z_:][a-zA-Z0-9_.:-]*(?:[ \\t]*=[ \\t]*(?:[^ \\t\"'=<>`]+|'[^']*'|\"[^\"]*\"))?)*[ \\t]*/?|/[a-zA-Z][a-zA-Z0-9-]*[ \\t]*)>[ \\t]*$")
)

// htmlStart: the seven starts of an HTML block from the specification. The last one, any complete tag alone on a
// line, does not interrupt a paragraph.
func htmlStart(s string, inText bool) (ending []string, ok bool) {
	switch {
	case htmlText.MatchString(s):
		return []string{"</pre>", "</script>", "</style>", "</textarea>"}, true
	case strings.HasPrefix(s, "<!--"):
		return []string{"-->"}, true
	case strings.HasPrefix(s, "<?"):
		return []string{"?>"}, true
	case strings.HasPrefix(s, "<![CDATA["):
		return []string{"]]>"}, true
	case len(s) > 2 && s[1] == '!' && (s[2]|0x20) >= 'a' && (s[2]|0x20) <= 'z':
		return []string{">"}, true
	case htmlBlock.MatchString(s):
		return nil, true
	}
	return nil, !inText && htmlAlone.MatchString(s) && !htmlOther.MatchString(s)
}

func (p *outline) html(n *node, line string) {
	n.last = p.n
	line = strings.ToLower(line)
	for _, end := range n.ending {
		if strings.Contains(line, strings.ToLower(end)) {
			p.closeTo(n.up)
			return
		}
	}
}

func (p *outline) line(s string) {
	c := &cursor{s: s}

	// 1. The open containers the line belongs to.
	at := p.root
	next := at.tail()
	for next != nil && next.container() && p.continues(next, c) {
		at, next = next, next.tail()
	}

	// para is a paragraph or a table whose continuation the line may be; lazy: despite the missing container marker.
	var para *node
	lazy := false
	switch {
	case next == nil:
	case next.container():
		if p.tip.kind == paraNode && !c.blank() {
			para, lazy = p.tip, true
		}
	case next.kind == fenceNode || next.kind == codeNode || next.kind == htmlNode:
		if p.takes(next, c) {
			return
		}
	case !c.blank():
		para = next
	}
	start := func(n *node) *node {
		p.closeTo(at)
		para, lazy = nil, false
		at = p.add(at, n)
		return at
	}

	// 2. Starts of new blocks.
	for !p.deep {
		indent, j := c.indent()
		if j == len(s) {
			break
		}
		if indent >= 4 {
			if para != nil {
				break
			}
			start(&node{kind: codeNode})
			return
		}
		rest := s[j:]
		inText := para != nil && !lazy
		if rest[0] == '>' {
			start(&node{kind: quoteNode})
			c.skip(indent)
			c.advance(1)
			c.skip(1)
			continue
		}
		if headLine.MatchString(rest) {
			start(&node{kind: headingNode})
			p.closeTo(at.up)
			return
		}
		if m := fenceLine.FindStringSubmatch(rest); m != nil {
			start(&node{kind: fenceNode, fence: m[1] + m[3], info: strings.Trim(m[2]+m[4], " \t"), indent: indent})
			return
		}
		if rest[0] == '<' {
			if ending, ok := htmlStart(rest, para != nil); ok {
				p.html(start(&node{kind: htmlNode, ending: ending}), rest)
				return
			}
		}
		if inText && para.kind == paraNode {
			if p.table(para, rest) {
				return
			}
			if setextLine.MatchString(rest) {
				if definitions(para.text) < len(para.text) {
					para.kind, para.last = underlineNode, p.n
					p.closeTo(para.up)
					return
				}
				// Link definitions alone have nothing to underline; the dashes start something new.
				p.closeTo(at)
				para, inText = nil, false
			}
		}
		if ruleLine.MatchString(rest) {
			start(&node{kind: ruleNode})
			p.closeTo(at.up)
			return
		}
		if m := itemMark.FindStringSubmatch(rest); m != nil {
			width := len(m[1]) + 1
			empty := blank(rest[width:])
			item := node{kind: itemNode, marker: rest[width-1], ordered: m[1] != ""}
			item.number, _ = strconv.Atoi(m[1])
			if inText && (empty || item.ordered && item.number != 1) {
				break // such an item does not interrupt a paragraph
			}
			if at.kind != listNode || at.ordered != item.ordered || at.marker != item.marker {
				list := item
				list.kind = listNode
				start(&list)
			}
			c.skip(indent)
			c.advance(width)
			gap, _ := c.indent()
			if empty || gap > 4 {
				gap = 1
			}
			c.skip(gap)
			item.indent = indent + width + gap
			start(&item)
			continue
		}
		break
	}

	// 3. An empty line, a continuation of text or a new paragraph.
	if c.blank() {
		p.closeTo(at)
		return
	}
	if para == nil {
		para = start(&node{kind: paraNode})
	}
	para.text = append(para.text, strings.TrimLeft(c.rest(), " \t"))
	para.last = p.n
}

// continues: whether the line belongs to an open container; it consumes the quote marker or the indentation.
func (p *outline) continues(n *node, c *cursor) bool {
	indent, j := c.indent()
	empty := j == len(c.s)
	switch n.kind {
	case quoteNode:
		if empty || indent > 3 || c.s[j] != '>' {
			return false
		}
		c.skip(indent)
		c.advance(1)
		c.skip(1)
		n.last = p.n
	case itemNode:
		if empty {
			return len(n.kids) > 0 // an item may start with at most one empty line
		}
		if indent < n.indent {
			return false
		}
		c.skip(n.indent)
	}
	return true
}

// takes appends a line to an open code or HTML block; false means that the block ended earlier.
func (p *outline) takes(n *node, c *cursor) bool {
	indent, j := c.indent()
	empty := j == len(c.s)
	switch n.kind {
	case codeNode:
		if !empty && indent < 4 {
			return false
		}
	case htmlNode:
		if n.ending == nil && empty {
			return false
		}
		if !empty {
			p.html(n, c.rest())
		}
		return true
	case fenceNode:
		if t := strings.TrimRight(c.s[j:], " \t"); indent < 4 && len(t) >= len(n.fence) && strings.Trim(t, n.fence[:1]) == "" {
			n.last, n.shut = p.n, true
			p.closeTo(n.up)
			return true
		}
		c.skip(n.indent)
		n.text = append(n.text, c.rest())
	}
	if !empty {
		n.last = p.n
	}
	return true
}

// table: a line of dashes under a text that has the same number of cells turns the last line of text into a table
// header.
func (p *outline) table(para *node, rest string) bool {
	k := len(para.text) - 1
	if !tableRule.MatchString(rest) || !strings.Contains(rest+para.text[k], "|") || cells(rest) != cells(para.text[k]) ||
		openEscape(para.text[k]) {
		return false
	}
	if k == 0 {
		para.kind, para.last = tableNode, p.n
		return true
	}
	para.text, para.last = para.text[:k], p.n-2
	p.closeTo(para.up)
	n := p.add(para.up, &node{kind: tableNode})
	n.first--
	return true
}

// openEscape reports whether the line ends with a backslash that precedes nothing. Such a line is not a table
// header, as in gomdgo: the line `a\` above `-|` stays a paragraph.
func openEscape(line string) bool {
	line = strings.TrimRight(line, " \t")
	n := len(line) - len(strings.TrimRight(line, "\\"))
	return n%2 == 1
}

// cells counts the cells of a table row; the outer bars are optional, and a bar after a backslash does not split.
func cells(line string) int {
	line = strings.TrimPrefix(strings.Trim(line, " \t"), "|")
	count, pending := 0, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '|':
			count, pending = count+1, false
			continue
		case '\\':
			i++
		}
		pending = true
	}
	if pending {
		count++
	}
	return count
}

var definition = regexp.MustCompile(`^` + linkLabel + `:[ \t]*\n?[ \t]*(<(?:[^<>\n\\]|\\.)*>|[^\x00-\x20\x7f<][^\x00-\x20\x7f]*)` +
	`(?:(?:[ \t]+|[ \t]*\n[ \t]*)(?:"(?:[^"\\]|\\(?s:.))*"|'(?:[^'\\]|\\(?s:.))*'|\((?:[^()\\]|\\(?s:.))*\)))?[ \t]*(?:\n|$)`)

// definitions says how many lines from the start of the paragraph the link definitions take.
func definitions(text []string) int {
	lines := 0
	for rest := strings.Join(text, "\n"); rest != ""; {
		m := definition.FindStringSubmatchIndex(rest)
		if m == nil || !balanced(rest[m[2]:m[3]]) {
			break
		}
		label := rest[1:strings.Index(rest[:m[2]], "]:")]
		if strings.Trim(label, " \t\n") == "" || len(label) > 999 {
			break
		}
		lines += strings.Count(rest[:m[1]], "\n")
		if rest = rest[m[1]:]; rest == "" {
			return len(text)
		}
	}
	return lines
}

// balanced: an address without angle brackets must have its parentheses in pairs.
func balanced(address string) bool {
	depth := 0
	for i := 0; i < len(address) && address[0] != '<' && depth >= 0; i++ {
		switch address[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			depth--
		}
	}
	return depth == 0
}

// cursor is a place in the line counted in columns: a tab reaches to the next column divisible by 4, and when the
// structure consumes only part of it, the rest stays as spaces (pad).
type cursor struct {
	s            string
	at, col, pad int
}

// indent gives the width of the whitespace before the content and the position of its first character.
func (c *cursor) indent() (width, next int) {
	width, col := c.pad, c.col
	for next = c.at; next < len(c.s); next++ {
		step := 1
		if c.s[next] == '\t' {
			step = 4 - col%4
		} else if c.s[next] != ' ' {
			break
		}
		width, col = width+step, col+step
	}
	return width, next
}

func (c *cursor) blank() bool {
	_, next := c.indent()
	return next == len(c.s)
}

// skip consumes at most this many columns of whitespace.
func (c *cursor) skip(columns int) {
	for ; columns > 0; columns-- {
		if c.pad == 0 {
			if c.at == len(c.s) || c.s[c.at] != ' ' && c.s[c.at] != '\t' {
				return
			}
			c.pad = 1
			if c.s[c.at] == '\t' {
				c.pad = 4 - c.col%4
			}
			c.col += c.pad
			c.at++
		}
		c.pad--
	}
}

// advance consumes characters that are not whitespace.
func (c *cursor) advance(n int) { c.at, c.col = c.at+n, c.col+n }

func (c *cursor) rest() string { return strings.Repeat(" ", c.pad) + c.s[c.at:] }

func blank(line string) bool { return strings.Trim(line, " \t") == "" }
