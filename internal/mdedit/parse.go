package mdedit

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	headingLine = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	ruleLine    = regexp.MustCompile(`^ {0,3}(?:(?:-[ \t]*){3,}|(?:_[ \t]*){3,}|(?:\*[ \t]*){3,})$`)
	fenceLine   = regexp.MustCompile("^ {0,3}(`{3,}[^`]*|~{3,}.*)$")
	quoteLine   = regexp.MustCompile(`^ {0,3}>`)
	htmlLine    = regexp.MustCompile(`^ {0,3}<(?:[a-zA-Z/?]|!(?:--|[a-zA-Z]|\[CDATA\[))`)
	// Dwa początki bloku HTML ze specyfikacji CommonMark: znacznik z listy i dowolny cały znacznik sam w wierszu.
	htmlBlock   = regexp.MustCompile(`(?i)^ {0,3}</?(?:address|article|aside|base|basefont|blockquote|body|caption|center|col|colgroup|dd|details|dialog|dir|div|dl|dt|fieldset|figcaption|figure|footer|form|frame|frameset|h[1-6]|head|header|hr|html|iframe|legend|li|link|main|menu|menuitem|nav|noframes|ol|optgroup|option|p|param|search|section|summary|table|tbody|td|tfoot|th|thead|title|tr|track|ul)(?:[ \t]|/?>|$)`)
	htmlAlone   = regexp.MustCompile("^ {0,3}<(?:[a-zA-Z][a-zA-Z0-9-]*(?:[ \\t]+[a-zA-Z_:][a-zA-Z0-9_.:-]*(?:[ \\t]*=[ \\t]*(?:[^ \\t\"'=<>`]+|'[^']*'|\"[^\"]*\"))?)*[ \\t]*/?|/[a-zA-Z][a-zA-Z0-9-]*[ \\t]*)>[ \\t]*$")
	defLine     = regexp.MustCompile(`^ {0,3}\[[^\]]+\]:`)
	defAnywhere = regexp.MustCompile(`(?m)^[ \t>*+\-0-9.)]*\[(?:[^\]\\]|\\(?s:.))*\]:`)
	setextLine  = regexp.MustCompile(`^ {0,3}(?:=+|-+)[ \t]*$`)
	tableLine   = regexp.MustCompile(`^ {0,3}\|?[ \t]*:?-+:?[ \t]*(?:\|[ \t]*:?-+:?[ \t]*)*\|?[ \t]*$`)
	itemLine    = regexp.MustCompile(`^( *)([-*+]|[0-9]{1,9}[.)])(?:( +)(.*)|[ \t]*)$`)
	itemTab     = regexp.MustCompile(`^ {0,3}(?:[-*+]|[0-9]{1,9}[.)]) *\t`)
	taskText    = regexp.MustCompile(`^\[([ xX])\](?:[ \t]+|$)`)
)

// special: wiersz zaczyna coś, czego edytor nie zmienia.
func special(line string) bool {
	return ruleLine.MatchString(line) || fenceLine.MatchString(line) || quoteLine.MatchString(line) || htmlLine.MatchString(line)
}

// ruled: wiersz kresek pod nagłówkiem tabeli.
func ruled(line string) bool { return tableLine.MatchString(line) && strings.ContainsAny(line, "|:") }

// underlined: wiersz j podkreśla nagłówek zaczęty w wierszu i. Kreska pod tekstem z „|” może być też tabelą z jedną
// kolumną, a tekst od „[” definicją odnośnika, pod którą nie ma czego podkreślać.
func underlined(lines []string, i, j int) bool {
	return setextLine.MatchString(lines[j]) && !strings.Contains(lines[j-1], "|") && strings.TrimLeft(lines[i], " ")[0] != '['
}

func blank(line string) bool { return strings.Trim(line, " \t") == "" }

// hasRefs: w źródle może być definicja odnośnika albo przypisu, więc sam nawias kwadratowy może coś znaczyć.
func hasRefs(src string) bool { return defAnywhere.MatchString(src) }

// Parse dzieli markdown na bloki. Nigdy nie zawodzi: co niejasne, staje się blokiem Raw.
func Parse(src string) []Block {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(src, "\n")
	refs := hasRefs(src)
	var doc []Block
	add := func(bs ...Block) {
		for _, b := range bs {
			b.Index = len(doc) + 1
			doc = append(doc, b)
		}
	}
	for i := 0; i < len(lines); {
		if blank(lines[i]) {
			i++
			continue
		}
		end, blocks := chunk(lines, i, refs)
		if blocks == nil {
			blocks = []Block{{Kind: Raw, Src: strings.Join(lines[i:end], "\n")}}
		}
		next := end
		for next < len(lines) && blank(lines[next]) {
			next++
		}
		blocks[len(blocks)-1].Gap = gap(lines, end, next)
		add(blocks...)
		i = next
	}
	return doc
}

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

// htmlEnd: koniec bloku HTML od wiersza i. Komentarz, deklaracja i kilka znaczników mogą mieć w środku puste wiersze.
// first: nad wierszem nie ma tekstu, więc sam znacznik zaczyna tu blok.
func htmlEnd(lines []string, i int, first bool) int {
	t := strings.ToLower(strings.TrimLeft(lines[i], " "))
	for _, pair := range [][2]string{{"<!--", "-->"}, {"<![cdata[", "]]>"}, {"<!", ">"}, {"<?", "?>"}, {"<pre", "</pre>"}, {"<script", "</script>"}, {"<style", "</style>"}, {"<textarea", "</textarea>"}} {
		if strings.HasPrefix(t, pair[0]) {
			for j := i; j < len(lines); j++ {
				if strings.Contains(strings.ToLower(lines[j]), pair[1]) {
					return j + 1
				}
			}
			return len(lines)
		}
	}
	// Niedomknięty znacznik jest zwykłym tekstem, a pod nim może zacząć się następny blok HTML albo blok kodu.
	alone := htmlAlone.MatchString(lines[i])
	html, item := htmlBlock.MatchString(lines[i]) || first && alone, false
	for i++; i < len(lines) && !blank(lines[i]); i++ {
		if htmlLine.MatchString(lines[i]) {
			i = htmlEnd(lines, i, false) - 1
			continue
		}
		if !html && fenceLine.MatchString(lines[i]) && (!item || lines[i][0] != ' ') {
			if alone {
				return len(lines) // zależy od tego, co jest wyżej: nie zgadujemy, reszta zostaje bez zmian
			}
			return i
		}
		item = item || itemLine.MatchString(lines[i])
	}
	return i
}

// listRest: koniec listy, której nie czytamy, gdy wiersze przed end już do niej należą. Dochodzą dalsze wcięte akapity.
func listRest(lines []string, end int) int {
	for next := end; next < len(lines); next++ {
		if blank(lines[next]) {
			continue
		}
		if blank(lines[next-1]) && !strings.HasPrefix(lines[next], " ") && !strings.HasPrefix(lines[next], "\t") {
			break
		}
		if fenceLine.MatchString(lines[next]) && lines[next][0] != ' ' {
			break // niewcięty blok kodu nie należy już do punktu
		}
		end = next + 1
	}
	return end
}

// chunk czyta blok od wiersza i; nil zamiast bloków znaczy, że trzeba go zostawić w spokoju.
func chunk(lines []string, i int, refs bool) (end int, blocks []Block) {
	line := lines[i]
	rest := func(stop func(string) bool) int {
		for j := i + 1; j < len(lines); j++ {
			if stop(lines[j]) {
				return j
			}
		}
		return len(lines)
	}
	// untouched: koniec fragmentu, którego nie czytamy. Gdy jest w nim punkt listy, należą do niego także dalsze wcięte
	// akapity.
	ruler := -1 // wiersz kresek pod nagłówkiem tabeli: „-” wygląda jak pusty punkt listy
	untouched := func() int {
		end, item := i, false
		for ; end < len(lines) && !blank(lines[end]); end++ {
			l := lines[end]
			if htmlLine.MatchString(l) {
				end = htmlEnd(lines, end, end == i)
				break
			}
			// Blok kodu zaczyna się zaraz pod cytatem i tabelą; wcięty pod punktem listy należy do punktu.
			if end > i && fenceLine.MatchString(l) && (!item || l[0] != ' ') {
				break
			}
			item = item || end != ruler && itemLine.MatchString(l)
		}
		if !slices.ContainsFunc(lines[max(i, ruler+1):end], itemLine.MatchString) {
			return end
		}
		return listRest(lines, end)
	}
	switch {
	case strings.HasPrefix(line, "    ") || strings.HasPrefix(strings.TrimLeft(line, " "), "\t"):
		return untouched(), nil
	case ruleLine.MatchString(line):
		return i + 1, nil
	case fenceLine.MatchString(line):
		mark := strings.TrimLeft(line, " ")
		size := runLen(mark, 0)
		for j := i + 1; j < len(lines); j++ {
			t := strings.Trim(lines[j], " \t")
			if len(t) >= size && strings.Trim(t, mark[:1]) == "" && len(lines[j])-len(strings.TrimLeft(lines[j], " ")) < 4 && lines[j][0] != '\t' {
				// Wcięcie samego płotu nie należy do kodu.
				indent, text := len(line)-len(mark), make([]string, 0, j-i)
				for _, l := range lines[i+1 : j] {
					cut := 0
					for cut < indent && cut < len(l) && l[cut] == ' ' {
						cut++
					}
					text = append(text, l[cut:])
				}
				code := strings.Join(text, "\n")
				if code == "" && len(text) > 0 {
					return j + 1, nil // jeden pusty wiersz: w edytorze nie różni się od pustego bloku
				}
				return j + 1, []Block{{Kind: Fenced, Info: strings.Trim(mark[size:], " \t"), Spans: appendSpan(nil, Span{Text: code}), Src: strings.Join(lines[i:j+1], "\n")}}
			}
		}
		return len(lines), nil
	case htmlLine.MatchString(line):
		return untouched(), nil
	case quoteLine.MatchString(line) || defLine.MatchString(line):
		return untouched(), nil
	}
	if m := headingLine.FindStringSubmatch(line); m != nil {
		if rest := strings.TrimLeft(line, " ")[len(m[1]):]; strings.Trim(strings.Trim(rest, " \t"), "#") == "" {
			m[2] = "" // „### ###” to pusty nagłówek
		}
		spans, ok := readInline(strings.Trim(m[2], " \t"), refs)
		if !ok {
			return i + 1, nil
		}
		return i + 1, []Block{{Kind: "h" + strconv.Itoa(len(m[1])), Spans: spans, Src: line}}
	}
	if itemTab.MatchString(line) {
		return untouched(), nil
	}
	if itemLine.MatchString(line) {
		return listChunk(lines, i, refs)
	}
	end = rest(func(l string) bool {
		if blank(l) || special(l) && !htmlLine.MatchString(l) || headingLine.MatchString(l) {
			return true
		}
		m := itemLine.FindStringSubmatch(l)
		return m != nil && len(m[1]) < 4 && interrupts(m)
	})
	text := make([]string, 0, end-i)
	for j := i; j < end; j++ {
		if htmlLine.MatchString(lines[j]) {
			return untouched(), nil
		}
		if j > i && underlined(lines, i, j) {
			return j + 1, nil // nagłówek podkreślony kończy się na kreskach
		}
		if j > i && (setextLine.MatchString(lines[j]) || ruled(lines[j])) {
			ruler = j
			return untouched(), nil // tabela
		}
		text = append(text, strings.TrimLeft(lines[j], " \t"))
	}
	// Nagłówek podkreślony kreskami wygląda jak linia pozioma, a wiersz „- |” tabeli jak punkt listy; oba kończą akapit wcześniej.
	if end < len(lines) && underlined(lines, i, end) {
		return end + 1, nil
	}
	if end < len(lines) && (setextLine.MatchString(lines[end]) || ruled(lines[end])) {
		ruler = end
		return untouched(), nil
	}
	joined := strings.TrimRight(strings.Join(text, "\n"), " \t")
	if defLine.MatchString(joined) {
		return end, nil // etykieta definicji odnośnika może mieć kilka wierszy
	}
	spans, ok := readInline(joined, refs)
	if !ok || !slices.ContainsFunc(spans, func(s Span) bool { return strings.TrimSpace(s.Text) != "" }) { // same odstępy zginęłyby przy zapisie
		return end, nil
	}
	return end, []Block{{Kind: Para, Spans: spans, Src: strings.Join(lines[i:end], "\n")}}
}

// interrupts: punkt może stać zaraz pod tekstem, bez pustego wiersza.
func interrupts(m []string) bool {
	if m[4] == "" {
		return false
	}
	n, err := strconv.Atoi(m[2][:len(m[2])-1])
	return len(m[2]) == 1 || err == nil && n == 1
}

// itemContent: kolumna, w której zaczyna się tekst punktu listy.
func itemContent(line string) int {
	m := itemLine.FindStringSubmatch(line)
	space := len(m[3])
	if m[4] == "" || space > 4 {
		space = 1
	}
	return len(m[1]) + len(m[2]) + space
}

func emptyItem(line string) bool {
	m := itemLine.FindStringSubmatch(line)
	return m != nil && m[4] == ""
}

// notText: wiersz, po odjęciu znaków punktu, zaczyna coś innego niż zwykły tekst.
func notText(line string) bool {
	t := strings.TrimLeft(line, " ")
	for m := itemLine.FindStringSubmatch(t); m != nil && !ruleLine.MatchString(t); m = itemLine.FindStringSubmatch(t) {
		if len(m[3]) > 4 {
			return true
		}
		t = strings.TrimLeft(m[4], " ")
	}
	return t != "" && (special(t) || headingLine.MatchString(t) || setextLine.MatchString(t) || tableLine.MatchString(t))
}

// closed: wiersz zaczyna punkt, po którym niewcięty tekst nie może być dalszym ciągiem: pusty albo z samym nagłówkiem,
// linią czy początkiem bloku kodu.
func closed(line string) bool {
	m := itemLine.FindStringSubmatch(line)
	if m == nil {
		return false
	}
	text := m[4]
	if len(m[3]) > 4 {
		return true // kod wcięty
	}
	return text == "" || ruleLine.MatchString(line) || ruleLine.MatchString(text) || headingLine.MatchString(text) || fenceLine.MatchString(text) || closed(text)
}

// listChunk czyta listę, także zagnieżdżoną. Punkt, w którym jest coś więcej niż jeden akapit, zostawia całą listę
// w spokoju.
func listChunk(lines []string, i int, refs bool) (end int, blocks []Block) {
	// Koniec listy: wiersz po pustym, który nie jest wcięty ani nie jest punktem, albo początek innego bloku.
	end = i + 1
	content := itemContent(lines[i]) // od której kolumny wiersz należy do punktu zewnętrznej listy
	outside, starts := true, true    // wiersz: obok zewnętrznego punktu; zaczyna następny taki punkt
	stray := false                   // pod punktem stał niewcięty wiersz: dalszy ciąg tekstu albo już koniec listy
	doubt := notText(lines[i])       // w punkcie jest coś więcej niż tekst, więc niewcięty wiersz mógł listę zakończyć
	bare := emptyItem(lines[i])      // punkt jest pusty i jak dotąd nic pod nim nie stoi
	for j := i + 1; j < len(lines); j++ {
		after, above, started := blank(lines[j-1]), outside, starts
		indent := len(lines[j]) - len(strings.TrimLeft(lines[j], " "))
		if bare && after && !blank(lines[j]) {
			if indent > 3 || !itemLine.MatchString(lines[j]) {
				return end, nil // po pustym wierszu nic już nie wejdzie do pustego punktu
			}
			content = indent + 1 // następny punkt tej samej listy, choć wcięty
		}
		outside = indent < content
		starts = outside && indent < 4 && itemLine.MatchString(lines[j]) // głębiej wcięty jest dalszym ciągiem tekstu albo kodem
		if !blank(lines[j]) {
			bare = starts && emptyItem(lines[j])
		}
		if starts {
			if stray && doubt && !interrupts(itemLine.FindStringSubmatch(lines[j])) {
				return len(lines), nil // taki punkt zaczyna się tylko w liście, a nie wiadomo, czy ona jeszcze trwa
			}
			content, stray, doubt = itemContent(lines[j]), false, notText(lines[j])
		} else if outside && !blank(lines[j]) {
			stray = true
		} else if stray && (htmlLine.MatchString(lines[j]) || fenceLine.MatchString(lines[j])) {
			return len(lines), nil // blok w liście kończy się inaczej niż obok niej, a tego tu nie wiadomo
		}
		if !outside && !blank(lines[j]) && (indent >= content+4 || notText(lines[j])) { // o cztery głębiej bywa kodem
			doubt = true
		}
		switch {
		case blank(lines[j]):
			continue
		case outside && !after && !starts && (started || !above) && closed(lines[j-1]):
			// Punkt nie ma otwartego akapitu, więc wiersz obok niego kończy listę. Wcięty pod tekstem może być tylko
			// jego dalszym ciągiem; wtedy nie zgadujemy i reszta zostaje bez zmian.
			if !above && !blank(lines[j-2]) && !interrupts(itemLine.FindStringSubmatch(lines[j-1])) {
				return len(lines), nil
			}
			return end, nil
		case outside && strings.HasPrefix(lines[j], "  ") && !starts && (after || htmlLine.MatchString(lines[j]) || fenceLine.MatchString(lines[j])):
			// Wcięty blok obok punktu, nie w nim. Listy nie ruszamy, bo zapisana z węższym odstępem wciągnęłaby go do punktu.
			if !after && htmlLine.MatchString(lines[j]) {
				return listRest(lines, htmlEnd(lines, j, false)), nil
			}
			return end, nil
		case itemLine.MatchString(lines[j]) && !ruleLine.MatchString(lines[j]), strings.HasPrefix(lines[j], "  "):
		case !after && htmlLine.MatchString(lines[j]):
			return listRest(lines, htmlEnd(lines, j, false)), nil
		case after || special(lines[j]) || headingLine.MatchString(lines[j]):
			goto found
		}
		end = j + 1
	}
found:
	type level struct{ indent, content int }
	var levels []level
	var texts []string
	var first []int // pierwszy wiersz punktu
	bad := false
	for j := i; j < end && !bad; j++ {
		line := lines[j]
		if blank(line) {
			continue
		}
		m := itemLine.FindStringSubmatch(line)
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if m != nil && len(levels) > 0 && indent >= levels[len(levels)-1].content+4 || strings.Contains(line, "\t") || ruleLine.MatchString(strings.TrimLeft(line, " ")) {
			bad = true
			break
		}
		if m == nil {
			// Dalszy ciąg punktu: tylko zaraz po nim, bez pustego wiersza i bez własnego bloku.
			t := strings.TrimLeft(line, " ")
			if blank(lines[j-1]) || texts[len(texts)-1] == "" || special(t) || headingLine.MatchString(t) || setextLine.MatchString(t) || tableLine.MatchString(t) {
				bad = true
				break
			}
			texts[len(texts)-1] += "\n" + t
			continue
		}
		for len(levels) > 0 && indent < levels[len(levels)-1].content && indent <= levels[len(levels)-1].indent+3 && !(len(levels) == 1) {
			if indent >= levels[len(levels)-1].indent && indent >= levels[len(levels)-2].content {
				break
			}
			levels = levels[:len(levels)-1]
		}
		for len(levels) > 1 && indent < levels[len(levels)-2].content {
			levels = levels[:len(levels)-1]
		}
		space := len(m[3])
		if m[4] == "" {
			space = 1
		}
		if space > 4 || len(levels) == 0 && indent > 3 {
			bad = true
			break
		}
		at := level{indent, indent + len(m[2]) + space}
		if len(levels) == 0 || indent >= levels[len(levels)-1].content {
			levels = append(levels, at)
		} else {
			levels[len(levels)-1] = at
		}
		if n := len(levels); n > 1 && indent-levels[n-2].content > 3 || n == 1 && indent > 3 {
			bad = true
			break
		}
		text := m[4]
		if itemLine.MatchString(text) || special(text) || headingLine.MatchString(text) || defLine.MatchString(text) || len(levels) > maxDepth {
			bad = true
			break
		}
		if k := len(blocks) - 1; k >= 0 && len(levels)-1 > blocks[k].Depth && (texts[k] == "" || !blank(lines[j-1]) && !interrupts(m)) {
			bad = true // podlista pod pustym punktem, której po zmianie nie da się zapisać, albo dalszy ciąg tekstu
			break
		}
		b := Block{Kind: Bullet, Depth: len(levels) - 1, Marker: m[2][len(m[2])-1:]}
		if len(m[2]) > 1 {
			b.Kind = Ordered
			if n, _ := strconv.Atoi(m[2][:len(m[2])-1]); n != 1 && opens(blocks, b) {
				b.Start = n
				if n == 0 {
					bad = true // lista od zera: nie ma jej jak zapisać w dokumencie
				}
			}
		}
		if t := taskText.FindStringSubmatch(text); t != nil {
			alone := text == t[0]
			if b.Kind == Ordered || alone && (len(text) > 3 || j+1 < end && !blank(lines[j+1]) && !itemLine.MatchString(lines[j+1])) {
				bad = true // także puste zadanie: po zmianie nie ma go jak zapisać
				break
			}
			if !alone { // samo „[x]” bez odstępu to zwykły tekst
				b.Kind, b.Done, text = Task, t[1] != " ", text[len(t[0]):]
			}
		}
		if k := sibling(blocks, b.Depth); k >= 0 && (blocks[k].Kind == Ordered) == (b.Kind == Ordered) && blocks[k].Marker != b.Marker {
			bad = true // zmiana znaku zaczyna nową listę, czego na stronie nie widać
			break
		}
		if j > i && blank(lines[j-1]) {
			// Pusty wiersz należy do listy, w której rozdziela punkty, albo do punktu, który ma pod sobą listę.
			if k := len(blocks) - 1; blocks[k].Depth < b.Depth {
				blocks[k].Loose = true
			} else {
				b.Loose = true
			}
		}
		blocks, texts, first = append(blocks, b), append(texts, text), append(first, j)
	}
	if bad {
		return end, nil
	}
	for k := range blocks {
		spans, ok := readInline(strings.TrimRight(texts[k], " "), refs)
		if !ok || defLine.MatchString(texts[k]) {
			return end, nil
		}
		blocks[k].Spans = spans
		stop := end
		if k+1 < len(blocks) {
			stop = first[k+1]
		}
		last := stop
		for blank(lines[last-1]) {
			last--
		}
		blocks[k].Src, blocks[k].Gap = strings.Join(lines[first[k]:last], "\n"), gap(lines, last, stop)
	}
	spread(blocks)
	blocks[0].Edge |= 1
	blocks[len(blocks)-1].Edge |= 2
	return end, blocks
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

// opens: czy punkt b zaczyna nową listę numerowaną na swoim poziomie.
func opens(before []Block, b Block) bool {
	i := sibling(before, b.Depth)
	return i < 0 || before[i].Kind != Ordered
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
