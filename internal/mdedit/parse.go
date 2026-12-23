package mdedit

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// linkLabel to etykieta definicji odnośnika według CommonMark: w nawiasach kwadratowych, bez nieucieczonego
// nawiasu kwadratowego w środku. Jedna dla wszystkich miejsc, które pytają, czy wiersz jest definicją.
const linkLabel = `\[(?:[^\[\]\\]|\\(?s:.))*\]`

var (
	defStart    = regexp.MustCompile(`^` + linkLabel + `:`)
	defAnywhere = regexp.MustCompile(`(?m)^[ \t>*+\-0-9.)]*` + linkLabel + `:`)
	noteLine    = regexp.MustCompile(`(?m)^\[\^[^\] \t\[]+\]:`)
	taskText    = regexp.MustCompile(`^\[([ xX])\](?:[ \t]+|\n|$)`)
)

// hasRefs: w źródle może być definicja odnośnika albo przypisu, więc sam nawias kwadratowy może coś znaczyć.
func hasRefs(src string) bool { return defAnywhere.MatchString(src) }

// eol sprowadza końce wierszy CRLF i samotne CR do LF; jeden zamiennik na cały pakiet.
var eol = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// reader zamienia drzewo bloków (blocks.go) na dokument edytora.
type reader struct {
	lines []string
	refs  bool
}

// Parse dzieli markdown na bloki. Nigdy nie zawodzi: czego edytor nie umie zmieniać, staje się blokiem Raw.
func Parse(src string) []Block {
	src = eol.Replace(src)
	r := reader{strings.Split(src, "\n"), hasRefs(src)}
	root, ok := blocksOf(r.lines)
	if !ok { // zagnieżdżone bez umiaru: cały dokument zostaje w spokoju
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
	// Sąsiedztwo, którego nie da się zachować po zapisaniu bloku od nowa. Od końca, bo rozstrzyga o nim także to, czy
	// następna lista jest czytana.
	for i := len(root.kids) - 1; i >= 0; i-- {
		n := root.kids[i]
		if n.kind != listNode {
			// Nagłówek tabeli zaraz pod akapitem: oddzielony pustym wierszem mógłby zacząć listę albo kod.
			if n.kind == paraNode && i+1 < len(root.kids) && root.kids[i+1].kind == tableNode && root.kids[i+1].first == n.last+1 {
				read[i] = nil
			}
			continue
		}
		if i+1 < len(root.kids) {
			next := root.kids[i+1]
			// Wcięty blok obok listy: zapisana z węższym odstępem wciągnęłaby go do punktu.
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

// gap to odstęp między blokami co do znaku: koniec wiersza end-1 i puste wiersze aż do next.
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

// twins: obok stoi druga lista tego samego rodzaju, oddzielona tylko zmianą znaku. Na stronie tej granicy nie widać.
func twins(kids []*node, i int) bool {
	for _, k := range []int{i - 1, i + 1} {
		if k >= 0 && k < len(kids) && kids[k].kind == listNode && kids[k].ordered == kids[i].ordered {
			return true
		}
	}
	return false
}

// blocks czyta blok najwyższego poziomu; nil znaczy, że trzeba go zostawić w spokoju.
func (r *reader) blocks(n *node) []Block {
	b := Block{Src: r.source(n.first, n.last)}
	ok := false
	switch n.kind {
	case headingNode:
		line := strings.TrimLeft(b.Src, " ")
		level := runLen(line, 0)
		text := strings.Trim(line[level:], " \t")
		// Znaki # na końcu zamykają nagłówek, gdy stoi przed nimi odstęp albo nie ma niczego.
		if t := strings.TrimRight(text, "#"); t == "" || t != strings.TrimRight(t, " \t") {
			text = strings.TrimRight(t, " \t")
		}
		b.Kind = "h" + strconv.Itoa(level)
		b.Spans, ok = readInline(text, r.refs)
	case fenceNode:
		code := strings.Join(n.text, "\n")
		b.Kind, b.Info, b.Spans = Fenced, n.info, appendSpan(nil, Span{Text: code})
		// Jeden pusty wiersz w edytorze nie różni się od pustego bloku, a tabulatora w opisie Decode nie przyjmie.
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

// text czyta akapit. Definicja odnośnika zostaje bez zmian, podobnie definicja przypisu, której jedni czytający nie znają,
// a u innych przerywa akapit, i tekst z samych odstępów
// i znaków sterujących, które zginęłyby przy zapisie.
func (r *reader) text(s string) ([]Span, bool) {
	if defStart.MatchString(s) || noteLine.MatchString(s) {
		return nil, false
	}
	spans, ok := readInline(strings.TrimRight(s, " \t"), r.refs)
	return spans, ok && slices.ContainsFunc(spans, func(s Span) bool { return strings.TrimSpace(clean(s.Text, false)) != "" })
}

// items dopisuje punkty listy razem z podlistami i pierwsze wiersze tych punktów. Punkt, w którym jest coś więcej niż
// jeden akapit i listy pod nim, zostawia w spokoju całą listę.
func (r *reader) items(list *node, depth int, out []Block, starts []int) ([]Block, []int, bool) {
	if depth >= maxDepth || list.ordered && list.kids[0].number == 0 { // listy od zera nie ma jak zapisać w dokumencie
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
			if item.kids[0].kind != paraNode { // także podlista pod pustym punktem, której po zmianie nie da się zapisać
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

// spaced: między sąsiednimi blokami jest pusty wiersz.
func spaced(kids []*node) bool {
	for i := 1; i < len(kids); i++ {
		if kids[i].first > kids[i-1].last+1 {
			return true
		}
	}
	return false
}

// sibling zwraca poprzedni punkt tej samej listy co punkt o poziomie depth dopisany na końcu, albo -1.
func sibling(before []Block, depth int) int {
	for i := len(before) - 1; i >= 0 && before[i].Depth >= depth; i-- {
		if before[i].Depth == depth {
			return i
		}
	}
	return -1
}

// spread rozciąga odstępy na całą listę: wystarczy jeden, żeby cała była luźna.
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
