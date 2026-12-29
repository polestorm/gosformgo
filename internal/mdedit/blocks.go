package mdedit

import (
	"regexp"
	"strconv"
	"strings"
)

// Podział źródła na bloki według strategii z dodatku do specyfikacji CommonMark, z tabelami GFM. Każdy wiersz najpierw dopasowuje otwarte kontenery od korzenia w dół, potem może zacząć nowe bloki,
// a to, co zostanie, jest treścią ostatniego otwartego bloku. Wynik to drzewo z zakresami wierszy; co z niego umie
// zmieniać edytor, rozstrzyga parse.go.

type nodeKind int

const (
	rootNode nodeKind = iota
	quoteNode
	listNode
	itemNode // ostatni kontener
	paraNode
	tableNode
	headingNode   // od znaków #
	underlineNode // podkreślony
	ruleNode
	fenceNode
	codeNode // z samego wcięcia
	htmlNode
)

type node struct {
	kind        nodeKind
	open        bool
	up          *node
	kids        []*node
	depth       int
	first, last int // wiersze źródła; last to ostatni niepusty

	text   []string // akapit: wiersze bez wcięcia; blok kodu: wiersze kodu
	indent int      // punkt: wcięcie treści; blok kodu: wcięcie płotu

	marker  byte // lista i punkt: znak po numerze albo sam znak
	ordered bool
	number  int

	fence  string // same znaki płotu
	info   string
	shut   bool     // płot jest domknięty
	ending []string // HTML kończący się na jednym z tych napisów, a bez nich pustym wierszem
}

func (n *node) container() bool { return n.kind <= itemNode }

// tail to ostatni blok w środku, jeśli jest jeszcze otwarty.
func (n *node) tail() *node {
	if k := len(n.kids); k > 0 && n.kids[k-1].open {
		return n.kids[k-1]
	}
	return nil
}

// maxNest ogranicza zagnieżdżenie kontenerów: głębszego dokumentu nikt nie pisze ręcznie, a czas rośnie z głębokością.
const maxNest = 100

type outline struct {
	root *node
	tip  *node // najgłębszy otwarty blok
	n    int   // bieżący wiersz
	deep bool  // przekroczone maxNest: drzewa nie wolno używać
}

// blocksOf czyta bloki; ok jest fałszem, gdy zagnieżdżenie przekracza maxNest.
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

// add dopisuje otwarty blok; lista, która nie może go zawierać, kończy się.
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

// closeTo zamyka wszystko poniżej n.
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

// htmlStart: siedem początków bloku HTML ze specyfikacji. Ostatni, dowolny cały znacznik sam w wierszu, nie przerywa
// akapitu.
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

	// 1. Otwarte kontenery, do których wiersz należy.
	at := p.root
	next := at.tail()
	for next != nil && next.container() && p.continues(next, c) {
		at, next = next, next.tail()
	}

	// para to akapit albo tabela, których wiersz może być dalszym ciągiem; lazy: mimo braku znaku kontenera.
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

	// 2. Początki nowych bloków.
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
				// Same definicje odnośników nie mają czego podkreślać; kreski zaczynają coś nowego.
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
				break // taki punkt nie przerywa akapitu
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

	// 3. Pusty wiersz, dalszy ciąg tekstu albo nowy akapit.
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

// continues: czy wiersz należy do otwartego kontenera; zużywa znak cytatu albo wcięcie.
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
			return len(n.kids) > 0 // punkt może zacząć się najwyżej jednym pustym wierszem
		}
		if indent < n.indent {
			return false
		}
		c.skip(n.indent)
	}
	return true
}

// takes dopisuje wiersz do otwartego bloku kodu albo HTML; fałsz znaczy, że blok skończył się wcześniej.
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

// table: wiersz kresek pod tekstem, który ma tyle samo komórek, zamienia ostatni wiersz tekstu w nagłówek tabeli.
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

// openEscape mówi, czy wiersz kończy się ukośnikiem, który niczego nie poprzedza. Taki wiersz nie jest nagłówkiem
// tabeli, tak jak w gomdgo: wiersz `a\` nad `-|` zostaje akapitem.
func openEscape(line string) bool {
	line = strings.TrimRight(line, " \t")
	n := len(line) - len(strings.TrimRight(line, "\\"))
	return n%2 == 1
}

// cells liczy komórki wiersza tabeli; skrajne kreski są opcjonalne, a kreska po ukośniku nie dzieli.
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

// definitions mówi, ile wierszy od początku akapitu zajmują definicje odnośników.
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

// balanced: adres bez nawiasów kątowych musi mieć nawiasy okrągłe do pary.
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

// cursor to miejsce w wierszu liczone w kolumnach: tabulator sięga do następnej kolumny podzielnej przez 4, a gdy
// struktura zużyje tylko jego część, reszta zostaje jako odstępy (pad).
type cursor struct {
	s            string
	at, col, pad int
}

// indent podaje szerokość odstępów przed treścią i miejsce jej pierwszego znaku.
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

// skip zużywa najwyżej tyle kolumn odstępu.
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

// advance zużywa znaki, które nie są odstępem.
func (c *cursor) advance(n int) { c.at, c.col = c.at+n, c.col+n }

func (c *cursor) rest() string { return strings.Repeat(" ", c.pad) + c.s[c.at:] }

func blank(line string) bool { return strings.Trim(line, " \t") == "" }
