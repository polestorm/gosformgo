package sform

import (
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Odbiorca tekstowy (ADR 0035): ten sam formularz narysowany znakami ASCII albo Unicode. Rdzeń nie zna
// elementów, jak html.go; element rysuje się sam przez zaczep drawText (cały element) albo drawTextInput
// (samo pole kontrolki z wartością; etykietę, podpowiedź i błąd dokłada rdzeń).

// TextOptions says how to draw a form as text.
type TextOptions struct {
	// Width is the width of the whole result in characters; 0 means 80. Groups stand side by side when they
	// fit in it and one under another when they do not, as on a page.
	Width int
	// Unicode draws frames and marks with Unicode characters; otherwise only ASCII is used for them. Text
	// from the form and from the program is never changed.
	Unicode bool
	// Lang is the language of the library's own words in the picture ("No files", "Not signed"), for
	// example "pl"; empty means English. A window uses its own language.
	Lang string
	// Color adds ANSI colour codes: titles and captions in bold, errors in red, disabled controls dimmed.
	// For a terminal only; never for the clipboard or a file, where the codes are noise.
	Color bool
}

const (
	defaultTextWidth = 80
	minTextWidth     = 20
	maxTextWidth     = 400 // szerokość z adresu strony: dalej to już nie podgląd, tylko praca dla serwera
)

// Text writes the form as plain text: a picture of the form with the values from v, without behaviour.
func (f *Form) Text(w io.Writer, v *Values, o TextOptions) error {
	if v == nil {
		v = &Values{}
	}
	var st state = staticState{v, f}
	if o.Lang != "" {
		st = langState{staticState{v, f}, o.Lang}
	}
	_, err := io.WriteString(w, f.text(st, o))
	return err
}

func (f *Form) text(st state, o TextOptions) string {
	t := f.texter(st, &o)
	return t.output(stack(t.form(f.Root, o.Width), t.footnotes(o.Width)), o.Color)
}

// texter przygotowuje rysowanie: ustala szerokość w o (domyślna, najmniejsza) i zestaw znaków.
func (f *Form) texter(st state, o *TextOptions) *texter {
	if o.Width <= 0 {
		o.Width = defaultTextWidth
	}
	o.Width = max(o.Width, minTextWidth)
	g := &asciiGlyphs
	if o.Unicode {
		g = &unicodeGlyphs
	}
	return &texter{st: st, g: g, page: o.Width, root: f.Root, f: f, noted: map[string]int{}, color: o.Color}
}

// output składa wiersze w tekst: bez spacji na końcach, z wyróżnieniami jako kody ANSI albo bez nich. Spacje
// obcinamy razem ze znacznikami wyróżnień, bo spacja przed znacznikiem końca zostałaby tylko w tekście z kolorami
// (wyróżnienie zamyka potem ansi).
func (t *texter) output(lines block, color bool) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString(ansi(strings.TrimRightFunc(line, func(r rune) bool { return r == ' ' || isStyle(r) }), color))
		out.WriteByte('\n')
	}
	return out.String()
}

// Znaczniki wyróżnień: znaki „nie-znaki” Unicode (zarezerwowane do użytku wewnętrznego), o zerowej szerokości,
// więc nie zmieniają układu. Na końcu stają się kodami ANSI albo znikają.
const (
	styleStrong = '\uFDD0'
	styleDanger = '\uFDD1'
	styleMuted  = '\uFDD2'
	styleEnd    = '\uFDD3'
)

var ansiCodes = map[rune]string{styleStrong: "\x1b[1m", styleDanger: "\x1b[31m", styleMuted: "\x1b[2m", styleEnd: "\x1b[0m"}

// ansi zamienia znaczniki wyróżnień w wierszu na kody ANSI albo je usuwa. Ucięty napis mógł zgubić znacznik
// końca, więc wiersz z otwartym wyróżnieniem kończy się zawsze powrotem do zwykłego pisma.
func ansi(line string, color bool) string {
	if !strings.ContainsFunc(line, isStyle) {
		return line
	}
	var b strings.Builder
	open := false
	for _, r := range line {
		if !isStyle(r) {
			b.WriteRune(r)
			continue
		}
		if color {
			b.WriteString(ansiCodes[r])
			open = r != styleEnd
		}
	}
	if open {
		b.WriteString(ansiCodes[styleEnd])
	}
	return strings.TrimRight(b.String(), " ")
}

func isStyle(r rune) bool { return r >= styleStrong && r <= styleEnd }

// paint wyróżnia napis, gdy wynik ma kolory; ucinać trzeba przed, nie po.
func (t *texter) paint(style rune, s string) string {
	if !t.color || s == "" {
		return s
	}
	return string(style) + s + string(styleEnd)
}

// paintAll wyróżnia każdy wiersz bloku.
func (t *texter) paintAll(style rune, b block) block {
	for i := range b {
		b[i] = t.paint(style, b[i])
	}
	return b
}

// langState to stan pliku z językiem napisów biblioteki (TextOptions.Lang).
type langState struct {
	staticState
	lang string
}

func (s langState) loc() locale { return locale{lang: s.lang} }

// block to prostokąt wierszy; żaden wiersz nie jest szerszy niż szerokość, którą element dostał.
type block []string

// textCtx mówi elementowi, gdzie stoi, jak ctx w odbiorcy HTML.
type textCtx struct {
	fields bool // w siatce pól: etykietę rysuje siatka
	row    bool // w wierszu: pole ma naturalną szerokość
	fill   bool // w wierszu: pole z width="fill" dostało wolne miejsce i zajmuje całe w
}

type texter struct {
	st   state
	g    *glyphs
	page int   // szerokość całego wyniku: od niej zależy, czy etykiety idą nad pola
	root *Node // element <form>
	f    *Form

	// Przypisy (ADR 0035 pkt 8): wartość, która nie mieści się w polu, kończy się wielokropkiem i numerem,
	// a pełny tekst stoi pod formularzem. noted pamięta numer elementu, gdy rysuje się go drugi raz.
	notes   []footnote
	noted   map[string]int
	color   bool // wyróżnienia ANSI (TextOptions.Color)
	allTabs bool // kopia całego formularza: wszystkie zakładki po kolei, nie tylko otwarta
}

type footnote struct{ path, text string }

// glyphs to znaki według znaczenia (ADR 0035 pkt 6–7); kontrolka nie wybiera znaku sama.
type glyphs struct {
	h, v, tl, tr, bl, br        string // ramka
	dh, dv                      string // ramka przerywana (wyłączone, tylko do odczytu); dh to wzór powtarzany
	offTrack                    string // tor wyłączonego suwaka
	tagOff, tagReadOnly         string // znacznik stanu kontenera po prawej w górnej ramce
	cross, teeDown, teeUp       string // skrzyżowania linii tabeli: ┼ ┬ ┴
	teeRight, teeLeft           string // ├ ┤
	bullet                      string // pozycja listy
	span                        string // zakres liczb: 1–6
	date, time                  string // znacznik pola daty i godziny
	barOn, barOff               string // pasek postępu
	done                        string // etap zakończony
	stageOpen, stageShut        string // etap bieżący: nawiasy
	twigMid, twigEnd, twigPass  string // gałęzie drzewa: ├─ └─ │
	tabOpen, tabShut            string // otwarta zakładka
	open, shut, fill            string // pole w jednym wierszu
	offOpen, offShut, offFill   string // pole wyłączone
	drop                        string // znacznik listy rozwijanej
	check, checked              string // pole wyboru
	offCheck, offChecked        string
	radio, chosen               string // wybór jednego
	offRadio, offChosen         string
	button, buttonEnd           string
	primary, primaryEnd         string // przycisk domyślny
	offButton, offButtonEnd     string
	title                       string // podkreślenie tytułu formularza
	err                         string // przed komunikatem błędu
	more                        string // wielokropek: tekst ucięty
	track, knob, trackL, trackR string // suwak
	collapsed, expanded         string // grupa zwijana
	pick                        string // pozycja wybrana na liście otwartej
	path                        string // między częściami ścieżki w przypisie
	pm, ge, le, upTo, sep       string // wymaganie pomiaru: ± ≥ ≤ …, i odstęp między częściami licznika
	up, down                    string // kierunek zmiany wskaźnika
}

var asciiGlyphs = glyphs{
	h: "-", v: "|", tl: "+", tr: "+", bl: "+", br: "+", dh: ".", dv: ":", offTrack: ".", tagOff: "[off]", tagReadOnly: "[RO]",
	cross: "+", teeDown: "+", teeUp: "+", teeRight: "+", teeLeft: "+", bullet: "-", span: "-", date: "#", time: "#",
	barOn: "#", barOff: "-", done: "", stageOpen: "[", stageShut: "]", twigMid: "+- ", twigEnd: "`- ", twigPass: "|  ",
	tabOpen: "[ ", tabShut: " ]",
	open: "[", shut: "]", fill: "_", offOpen: "[", offShut: "]", offFill: ".", drop: "v",
	check: "[ ]", checked: "[x]", offCheck: "{ }", offChecked: "{x}",
	radio: "( )", chosen: "(*)", offRadio: "{ }", offChosen: "{*}",
	button: "[ ", buttonEnd: " ]", primary: "[[ ", primaryEnd: " ]]", offButton: "[. ", offButtonEnd: " .]",
	title: "=", err: "!", more: "...", track: "-", knob: "O", trackL: "|", trackR: "|",
	collapsed: "[+]", expanded: "[-]", pick: ">", path: " > ", pm: "+/-", ge: ">=", le: "<=", upTo: "..", sep: ", ", up: "^", down: "v",
}

var unicodeGlyphs = glyphs{
	h: "─", v: "│", tl: "┌", tr: "┐", bl: "└", br: "┘", dh: "┄", dv: "┆", offTrack: "┄", tagOff: "[off]", tagReadOnly: "[RO]",
	cross: "┼", teeDown: "┬", teeUp: "┴", teeRight: "├", teeLeft: "┤", bullet: "•", span: "–", date: "▦", time: "◷",
	barOn: "█", barOff: "░", done: "✓ ", stageOpen: "⟦", stageShut: "⟧", twigMid: "├─ ", twigEnd: "└─ ", twigPass: "│  ",
	tabOpen: "⟦ ", tabShut: " ⟧",
	open: "▕", shut: "▏", fill: " ", offOpen: "┆", offShut: "┆", offFill: " ", drop: "▾",
	check: "☐", checked: "☑", offCheck: "⬚", offChecked: "⊠",
	radio: "○", chosen: "◉", offRadio: "◌", offChosen: "◎",
	button: "⟨ ", buttonEnd: " ⟩", primary: "⟪ ", primaryEnd: " ⟫", offButton: "┆ ", offButtonEnd: " ┆",
	title: "═", err: "⚠", more: "…", track: "─", knob: "●", trackL: "├", trackR: "┤",
	collapsed: "▸", expanded: "▾", pick: "▸", path: " › ", pm: "±", ge: "≥", le: "≤", upTo: "…", sep: " · ", up: "↑", down: "↓",
}

// --- szerokość znaków i tekst ---

// cells to szerokość napisu w znakach pisma o stałej szerokości: znaki łączące 0, szerokie 2 (przybliżenie,
// ADR 0035 „Konsekwencje”).
func cells(s string) int {
	n := 0
	for _, r := range s {
		n += runeCells(r)
	}
	return n
}

func runeCells(r rune) int {
	switch {
	case r == 0x200B || isStyle(r) || unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		return 0
	case r >= 0x1100 && r <= 0x115F, r >= 0x2E80 && r <= 0xA4CF && r != 0x303F, r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF, r >= 0xFE30 && r <= 0xFE4F, r >= 0xFF00 && r <= 0xFF60, r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1F64F, r >= 0x1F900 && r <= 0x1F9FF, r >= 0x20000 && r <= 0x3FFFD:
		return 2
	}
	return 1
}

// eol sprowadza końce wierszy CRLF i samotne CR do LF.
var eol = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// normalizeEOL to jedno miejsce w rdzeniu, które ujednolica końce wierszy tekstu od pliku albo programu
// (mdedit ma własne, bo nie zna sform).
func normalizeEOL(s string) string { return eol.Replace(s) }

// clean zamienia znaki sterujące na spacje; nowy wiersz zostaje.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, normalizeEOL(s))
}

func spaces(n int) string { return strings.Repeat(" ", max(n, 0)) }

// pad dopełnia napis spacjami do szerokości w; dłuższy ucina.
func (t *texter) pad(s string, w int) string {
	s = t.cut(s, w)
	return s + spaces(w-cells(s))
}

// cut ucina napis do szerokości w, z wielokropkiem na końcu.
func (t *texter) cut(s string, w int) string {
	s = strings.ReplaceAll(clean(s), "\n", " ")
	if cells(s) <= w {
		return s
	}
	more := t.g.more
	if cells(more) > w {
		more = ""
	}
	return hardCut(s, w-cells(more)) + more
}

func hardCut(s string, w int) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		c := runeCells(r)
		if n+c > w {
			break
		}
		b.WriteRune(r)
		n += c
	}
	return b.String()
}

// wrap łamie tekst na wiersze szerokości najwyżej w: po słowach, za długie słowo dzieli.
func wrap(text string, w int) []string {
	w = max(w, 1)
	var out []string
	for _, para := range strings.Split(clean(text), "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			for cells(word) > w {
				if line != "" {
					out, line = append(out, line), ""
				}
				head := hardCut(word, w)
				if head == "" { // znak szerszy niż cały wiersz
					head = string([]rune(word)[:1])
				}
				out, word = append(out, head), word[len(head):]
			}
			switch {
			case word == "":
			case line == "":
				line = word
			case cells(line)+1+cells(word) <= w:
				line += " " + word
			default:
				out, line = append(out, line), word
			}
		}
		out = append(out, line)
	}
	return out
}

// --- składanie bloków ---

func width(b block) int {
	w := 0
	for _, l := range b {
		w = max(w, cells(l))
	}
	return w
}

// side stawia bloki obok siebie; i-ty dostaje szerokość widths[i], a między nimi jest gap spacji.
func (t *texter) side(blocks []block, widths []int, gap int) block {
	height := 0
	for _, b := range blocks {
		height = max(height, len(b))
	}
	out := make(block, height)
	for y := range out {
		parts := make([]string, len(blocks))
		for i, b := range blocks {
			line := ""
			if y < len(b) {
				line = b[y]
			}
			parts[i] = t.pad(line, widths[i])
		}
		out[y] = strings.Join(parts, spaces(gap))
	}
	return out
}

// stack stawia bloki jeden pod drugim, z pustym wierszem między nimi; puste bloki pomija.
func stack(blocks ...block) block {
	var out block
	for _, b := range blocks {
		if len(b) == 0 {
			continue
		}
		if out != nil {
			out = append(out, "")
		}
		out = append(out, b...)
	}
	return out
}

// inline układa krótkie kawałki jak słowa: obok siebie, a co się nie mieści, w następnym wierszu.
func (t *texter) inline(pieces []string, w, gap int) block {
	var out block
	line := ""
	for _, p := range pieces {
		p = t.cut(p, w)
		switch {
		case line == "":
			line = p
		case cells(line)+gap+cells(p) <= w:
			line += spaces(gap) + p
		default:
			out, line = append(out, line), p
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

// frame obrysowuje wiersze ramką szerokości w, z podpisem w górnej krawędzi.
func (t *texter) frame(lines block, w int, caption string, dashed bool) block {
	return t.framed(lines, w, caption, "", dashed)
}

// framed obrysowuje wiersze ramką szerokości w: podpis po lewej w górnej krawędzi, znacznik (tag) po prawej;
// ramka przerywana powtarza wzór dh. Gdy miejsca brak, najpierw skraca się podpis, potem znika znacznik.
func (t *texter) framed(lines block, w int, caption, tag string, dashed bool) block {
	w = max(w, 4)
	h, v := t.g.h, t.g.v
	if dashed {
		h, v = t.g.dh, t.g.dv
	}
	run := func(n int) string { // odcinek linii długości n; wzór przerywany biegnie od lewego rogu
		return hardCut(strings.Repeat(h, n), n)
	}
	part := func(s string) string {
		if s == "" {
			return ""
		}
		return " " + s + " "
	}
	if tag != "" && w-4-cells(part(tag)) < 0 {
		tag = ""
	}
	if caption != "" {
		room := w - 6 - cells(part(tag))
		if room < 1 {
			caption = ""
		} else {
			caption = t.cut(caption, room)
		}
	}
	middle := part(caption)
	rest := w - 4 - cells(middle) - cells(part(tag))
	mark := ""
	if tag != "" {
		mark = " " + t.paint(styleMuted, tag) + " "
	}
	if caption != "" {
		middle = " " + t.paint(styleStrong, caption) + " "
	}
	top := t.g.tl + run(1) + middle + run(rest) + mark + run(1) + t.g.tr
	out := block{top}
	for _, l := range lines {
		out = append(out, v+" "+t.pad(l, w-4)+" "+v)
	}
	return append(out, t.g.bl+run(w-2)+t.g.br)
}

// --- formularz i elementy ---

func (t *texter) form(n *Node, w int) block {
	top, body := splitMasthead(n)
	var head block
	if title, _ := t.st.textProp(n, "caption"); title != "" {
		head = wrap(title, w)
		head = t.paintAll(styleStrong, append(head, strings.Repeat(t.g.title, width(head))))
	}
	return stack(t.flow(top, w), head, t.arrange(body, w))
}

// flow rysuje elementy jeden pod drugim, jak strona.
func (t *texter) flow(children []*Node, w int) block {
	var parts []block
	for _, ch := range children {
		parts = append(parts, t.node(ch, w, textCtx{}))
	}
	return stack(parts...)
}

// node rysuje element tak, jak on sam to opisał; kontrolkę z wartością opakowuje wspólne field.
func (t *texter) node(n *Node, w int, c textCtx) block {
	if !t.st.boolProp(n, "visible", true) {
		return nil
	}
	spec := vocabulary[n.Kind]
	switch {
	case spec.drawText != nil:
		return spec.drawText(t, n, w, c)
	case spec.render == nil:
		return t.field(n, w, c)
	case spec.container:
		return t.flow(n.Children, w)
	}
	return block{t.cut("<"+n.Kind+">", w)} // element bez zaczepu; TestTextDrawsEveryElement nie dopuszcza takiego
}

// html daje odbiorcę HTML z tym samym stanem: zaczepy etykiety pytają przez niego o atrybuty.
func (t *texter) html() *renderer { return &renderer{st: t.st, root: t.root, tree: t.f} }

func (t *texter) text(n *Node, key string) string {
	s, _ := t.st.textProp(n, key)
	return s
}

// label to etykieta, którą rysuje siatka pól albo pole; pusta, gdy kontrolka niesie ją sama.
func (t *texter) label(n *Node) string {
	spec := vocabulary[n.Kind]
	if spec.render != nil { // kontener w siatce pól (wiersz): jego własny podpis
		return t.text(n, "caption")
	}
	if spec.label != nil {
		if mode, _ := spec.label(t.html(), n); mode == labelOwn {
			return ""
		}
	}
	label := t.text(n, "caption")
	if label != "" && n.attrs["required"].Raw == "true" {
		label += " *"
	}
	return label
}

// body to pole kontrolki z podpowiedzią i błędem pod nim, bez etykiety.
func (t *texter) body(n *Node, w int, c textCtx) block {
	spec := vocabulary[n.Kind]
	if spec.render != nil {
		return t.node(n, w, c)
	}
	ct := readControl(t.st, n)
	var b block
	if spec.drawTextInput != nil {
		b = spec.drawTextInput(t, ct, w, c)
	} else {
		b = block{t.box(ct, ct.value, t.fieldWidth(n, w, c), false, "")}
	}
	if hint := t.text(n, "hint"); hint != "" {
		b = append(b, wrap(hint, w)...)
	}
	if ct.err != "" {
		b = append(b, t.paintAll(styleDanger, wrap(t.g.err+" "+ct.err, w))...)
	}
	return b
}

// field rysuje kontrolkę z etykietą poza siatką pól: w wierszu obok pola, w bloku nad nim.
func (t *texter) field(n *Node, w int, c textCtx) block {
	label := t.label(n)
	if c.row && label != "" {
		lw := min(cells(label), w/2)
		b := t.body(n, w-lw-1, c)
		return t.side([]block{wrap(label, lw), b}, []int{lw, width(b)}, 1)
	}
	b := t.body(n, w, c)
	if label == "" {
		return b
	}
	return append(block(wrap(label, w)), b...)
}

// fieldWidth to szerokość pola w jednym wierszu: w siatce pól i w bloku całe miejsce, w wierszu naturalna.
func (t *texter) fieldWidth(n *Node, w int, c textCtx) int {
	switch {
	case n.attrs["width"].Raw == "narrow":
		return min(chars(narrowRem), w)
	case c.row && !c.fill:
		return min(chars(10), w)
	}
	return w
}

// box rysuje pole w jednym wierszu szerokości w; right: tekst do prawej (liczby); mark stoi przy prawej
// krawędzi (lista rozwijana). Pole tylko do odczytu to sam tekst.
func (t *texter) box(ct control, text string, w int, right bool, mark string) string {
	if ct.readonly && ct.enabled {
		return t.fit(ct.n, text, w)
	}
	open, shut, fill := t.g.open, t.g.shut, t.g.fill
	if !ct.enabled {
		open, shut, fill = t.g.offOpen, t.g.offShut, t.g.offFill
	}
	if mark != "" {
		mark = " " + mark
	}
	inner := max(w-cells(open)-cells(shut)-cells(mark), 1)
	text = t.fit(ct.n, text, inner)
	rest := strings.Repeat(fill, inner-cells(text))
	style := styleEnd // bez wyróżnienia
	if !ct.enabled {
		style = styleMuted
	}
	if right {
		return t.paintIf(style, open+rest+text+mark+shut)
	}
	return t.paintIf(style, open+text+rest+mark+shut)
}

// area rysuje pole na kilka wierszy: ramka, a w niej tekst zawinięty do lines wierszy.
func (t *texter) area(ct control, text string, lines, w int) block {
	lines, room := max(lines, 1), w-4
	if ct.readonly && ct.enabled {
		room = w
	}
	inner := wrap(text, room)
	if len(inner) > lines { // tekstu jest więcej, niż pole pokazuje: wielokropek, numer i przypis
		inner = inner[:lines]
		t.note(ct.n, text) // najpierw cała wartość: fit niżej dostaje już tylko ostatni wiersz
		inner[lines-1] = t.fit(ct.n, inner[lines-1]+strings.Repeat(" ", room), room)
	}
	if ct.readonly && ct.enabled {
		if len(inner) == 1 && inner[0] == "" {
			return nil
		}
		return inner
	}
	for len(inner) < lines {
		inner = append(inner, "")
	}
	return t.frame(inner, w, "", !ct.enabled)
}

// mark to znacznik pola wyboru albo wyboru jednego.
func (t *texter) mark(radio, on, enabled bool) string {
	switch {
	case radio && enabled && on:
		return t.g.chosen
	case radio && enabled:
		return t.g.radio
	case radio && on:
		return t.g.offChosen
	case radio:
		return t.g.offRadio
	case enabled && on:
		return t.g.checked
	case enabled:
		return t.g.check
	case on:
		return t.g.offChecked
	}
	return t.g.offCheck
}

// fit ucina wartość do szerokości w; gdy się nie mieści, kończy ją wielokropkiem z numerem przypisu, a pełny
// tekst trafia pod formularz. Hasła nie ma w przypisach.
func (t *texter) fit(n *Node, text string, w int) string { return t.fitAt(n, "", text, w) }

// fitAt to fit dla części elementu (komórka tabeli): sub dopisuje się do ścieżki przypisu.
func (t *texter) fitAt(n *Node, sub, text string, w int) string {
	flat := strings.ReplaceAll(clean(text), "\n", " ")
	if cells(flat) <= w || n.attrs["secret"].Raw == "true" {
		return t.cut(text, w)
	}
	tail := t.g.more + "[" + strconv.Itoa(t.noteAt(n, sub, text)) + "]"
	if cells(tail) > w {
		return hardCut(tail, w)
	}
	return hardCut(flat, w-cells(tail)) + tail
}

// note zapisuje przypis elementu i zwraca jego numer; drugi rysunek tego samego elementu dostaje ten sam.
func (t *texter) note(n *Node, text string) int { return t.noteAt(n, "", text) }

func (t *texter) noteAt(n *Node, sub, text string) int {
	key := n.Key + "\x00" + sub
	if i, ok := t.noted[key]; ok {
		return i
	}
	path := t.where(n)
	if sub != "" {
		path += t.g.path + sub
	}
	t.notes = append(t.notes, footnote{path, text})
	t.noted[key] = len(t.notes)
	return len(t.notes)
}

// where to ścieżka elementu z podpisów, które widzi użytkownik: tytuł formularza, podpisy kontenerów
// i etykieta pola (wersja „a”, Michał 2026-12-17). Kontener bez podpisu pomija.
func (t *texter) where(n *Node) string {
	var parts []string
	for x := n; x != nil; x = t.f.parent[x] {
		if s := t.text(x, "caption"); s != "" {
			parts = append(parts, s)
		} else if x == n {
			parts = append(parts, n.attrs["name"].Raw)
		}
	}
	slices.Reverse(parts)
	return strings.Join(parts, t.g.path)
}

// footnotes to przypisy pod formularzem: numer, ścieżka, a niżej pełny tekst w cudzysłowie, z wcięciem.
func (t *texter) footnotes(w int) block {
	var out block
	for i, fn := range t.notes {
		head := "[" + strconv.Itoa(i+1) + "] "
		out = append(out, t.paintAll(styleStrong, wrap(head+fn.path+":", w))...)
		for _, l := range wrap("\""+fn.text+"\"", w-len(head)) {
			out = append(out, spaces(len(head))+l)
		}
	}
	return out
}

// tabulate rysuje tabelę: nagłówek (może go nie być) i wiersze. Kolumny mają szerokość treści, a gdy całość się
// nie mieści, najszersze zwężają się do najwyżej kilku znaków; kolumn, które nie zmieszczą się nawet wtedy,
// nie ma. cell rysuje komórkę wiersza w danej szerokości (np. z przypisem); align: kolumna liczb do prawej, tak/nie
// na środku. none to napis w pustej tabeli.
// cellAlign to wyrównanie kolumny tabeli w tekście.
type cellAlign int

const (
	alignLeft cellAlign = iota
	alignRight
	alignCenter
)

func (t *texter) tabulate(head []string, rows [][]string, align []cellAlign, none string, w int, cell func(row, col int, width int) string) block {
	cols := len(head)
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	if cols == 0 {
		return nil
	}
	cols = min(cols, max((w-1)/4, 1)) // każda kolumna to co najmniej znak treści, dwie spacje i kreska
	widths := make([]int, cols)
	for j := range cols {
		if j < len(head) {
			widths[j] = cells(head[j])
		}
		for _, r := range rows {
			if j < len(r) {
				widths[j] = max(widths[j], cells(strings.ReplaceAll(clean(r[j]), "\n", " ")))
			}
		}
		widths[j] = max(widths[j], 1)
	}
	room := w - 1 - 3*cols
	for j := range widths {
		widths[j] = min(widths[j], max(room, 1)) // długa wartość nie wydłuża pętli niżej
	}
	for sum(widths) > room { // zwęża najszerszą kolumnę, aż całość się zmieści
		k := 0
		for j := range widths {
			if widths[j] > widths[k] {
				k = j
			}
		}
		if widths[k] <= 1 {
			break
		}
		widths[k]--
	}
	line := func(l, m, r string) string {
		parts := make([]string, cols)
		for j, cw := range widths {
			parts[j] = strings.Repeat(t.g.h, cw+2)
		}
		return l + strings.Join(parts, m) + r
	}
	row := func(texts []string) string {
		parts := make([]string, cols)
		for j, cw := range widths {
			s := ""
			if j < len(texts) {
				s = texts[j]
			}
			gap := cw - cells(s)
			switch {
			case j < len(align) && align[j] == alignRight:
				parts[j] = " " + spaces(gap) + s + " "
			case j < len(align) && align[j] == alignCenter:
				parts[j] = " " + spaces(gap/2) + s + spaces(gap-gap/2) + " "
			default:
				parts[j] = " " + s + spaces(gap) + " "
			}
		}
		return t.g.v + strings.Join(parts, t.g.v) + t.g.v
	}
	out := block{line(t.g.tl, t.g.teeDown, t.g.tr)}
	if len(head) > 0 {
		texts := make([]string, cols)
		for j := range cols {
			if j < len(head) {
				texts[j] = t.cut(head[j], widths[j])
			}
		}
		out = append(out, row(texts), line(t.g.teeRight, t.g.cross, t.g.teeLeft))
	}
	for i, r := range rows {
		texts := make([]string, cols)
		for j := range cols {
			if j < len(r) {
				texts[j] = cell(i, j, widths[j])
			}
		}
		out = append(out, row(texts))
	}
	if len(rows) == 0 && none != "" {
		inner := sum(widths) + 3*cols - 1
		out = append(out, t.g.v+" "+t.pad(none, inner-2)+" "+t.g.v)
		return append(out, t.g.bl+strings.Repeat(t.g.h, inner)+t.g.br)
	}
	return append(out, line(t.g.bl, t.g.teeUp, t.g.br))
}

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// msg to napis biblioteki w języku okna.
func (t *texter) msg(code string) string { return t.st.loc().msg(code) }

// partLabel to podpis elementu, który nie jest polem (historia, podgląd pliku, tabela): osobny wiersz nad nim.
func (t *texter) partLabel(n *Node, key string, w int, b block) block {
	if label := t.text(n, key); label != "" {
		return append(block(wrap(label, w)), b...)
	}
	return b
}

// paintIf to paint, w którym styleEnd znaczy „bez wyróżnienia”.
func (t *texter) paintIf(style rune, s string) string {
	if style == styleEnd {
		return s
	}
	return t.paint(style, s)
}
