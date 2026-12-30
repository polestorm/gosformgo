package sform

import (
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The text renderer (ADR 0035): the same form drawn with ASCII or Unicode characters. The core does not know the
// elements, like html.go; an element draws itself through the hook drawText (the whole element) or drawTextInput
// (just the control's field with its value; the core adds the label, hint and error).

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
	maxTextWidth     = 400 // width from the page's address: beyond this it is no longer a preview but work for the server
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

// texter prepares the drawing: it sets the width in o (default, smallest) and the character set.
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

// output joins the lines into text: without spaces at the ends, with highlights as ANSI codes or without them. We
// trim spaces together with the highlight markers, because a space before an end marker would remain only in the
// text with colours (ansi closes the highlight afterwards).
func (t *texter) output(lines block, color bool) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString(ansi(strings.TrimRightFunc(line, func(r rune) bool { return r == ' ' || isStyle(r) }), color))
		out.WriteByte('\n')
	}
	return out.String()
}

// Highlight markers: Unicode "noncharacters" (reserved for internal use), of zero width, so they do not change
// the layout. At the end they become ANSI codes or disappear.
const (
	styleStrong = '\uFDD0'
	styleDanger = '\uFDD1'
	styleMuted  = '\uFDD2'
	styleEnd    = '\uFDD3'
)

var ansiCodes = map[rune]string{styleStrong: "\x1b[1m", styleDanger: "\x1b[31m", styleMuted: "\x1b[2m", styleEnd: "\x1b[0m"}

// ansi turns the highlight markers in a line into ANSI codes or removes them. A cut string may have lost its end
// marker, so a line with an open highlight always ends with a return to normal type.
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

// paint highlights a string when the result has colours; cutting has to happen before, not after.
func (t *texter) paint(style rune, s string) string {
	if !t.color || s == "" {
		return s
	}
	return string(style) + s + string(styleEnd)
}

// paintAll highlights every line of the block.
func (t *texter) paintAll(style rune, b block) block {
	for i := range b {
		b[i] = t.paint(style, b[i])
	}
	return b
}

// langState is the state of the file with the language of the library's strings (TextOptions.Lang).
type langState struct {
	staticState
	lang string
}

func (s langState) loc() locale { return locale{lang: s.lang} }

// block is a rectangle of lines; no line is wider than the width the element got.
type block []string

// textCtx tells the element where it stands, like ctx in the HTML renderer.
type textCtx struct {
	fields bool // in a field grid: the grid draws the label
	row    bool // in a row: the field has its natural width
	fill   bool // in a row: the field with width="fill" got the free space and takes all of w
}

type texter struct {
	st   state
	g    *glyphs
	page int   // width of the whole result: on it depends whether labels go above the fields
	root *Node // the <form> element
	f    *Form

	// Footnotes (ADR 0035 point 8): a value that does not fit in the field ends with an ellipsis and a number, and the
	// full text stands under the form. noted remembers the element's number when it is drawn a second time.
	notes   []footnote
	noted   map[string]int
	color   bool // ANSI highlights (TextOptions.Color)
	allTabs bool // a copy of the whole form: all tabs in order, not only the open one
}

type footnote struct{ path, text string }

// glyphs are characters by meaning (ADR 0035 points 6–7); a control does not choose a character itself.
type glyphs struct {
	h, v, tl, tr, bl, br        string // frame
	dh, dv                      string // dashed frame (disabled, read-only); dh is the repeated pattern
	offTrack                    string // track of a disabled slider
	tagOff, tagReadOnly         string // state mark of a container on the right in the top frame
	cross, teeDown, teeUp       string // crossings of grid lines: ┼ ┬ ┴
	teeRight, teeLeft           string // ├ ┤
	bullet                      string // list item
	span                        string // number range: 1–6
	date, time                  string // mark of a date and time field
	barOn, barOff               string // progress bar
	done                        string // finished stage
	stageOpen, stageShut        string // current stage: brackets
	twigMid, twigEnd, twigPass  string // tree branches: ├─ └─ │
	tabOpen, tabShut            string // open tab
	open, shut, fill            string // single-line field
	offOpen, offShut, offFill   string // disabled field
	drop                        string // mark of a drop-down list
	check, checked              string // checkbox
	offCheck, offChecked        string
	radio, chosen               string // single choice
	offRadio, offChosen         string
	button, buttonEnd           string
	primary, primaryEnd         string // default button
	offButton, offButtonEnd     string
	title                       string // underline of the form's title
	err                         string // before an error message
	more                        string // ellipsis: text cut
	track, knob, trackL, trackR string // slider
	collapsed, expanded         string // collapsible group
	pick                        string // item chosen in an open list
	path                        string // between the parts of a path in a footnote
	pm, ge, le, upTo, sep       string // measurement requirement: ± ≥ ≤ …, and the gap between the parts of a counter
	up, down                    string // direction of the indicator's change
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

// --- character width and text ---

// cells is the width of a string in characters of a fixed-width font: combining characters 0, wide ones 2
// (approximation, ADR 0035 „Konsekwencje” – "Consequences").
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

// eol converts CRLF line endings and lone CRs to LF.
var eol = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// normalizeEOL is the one place in the core that unifies the line endings of text from a file or the program
// (mdedit has its own, because it does not know sform).
func normalizeEOL(s string) string { return eol.Replace(s) }

// clean replaces control characters with spaces; a newline stays.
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

// pad fills the string with spaces up to width w; it cuts a longer one.
func (t *texter) pad(s string, w int) string {
	s = t.cut(s, w)
	return s + spaces(w-cells(s))
}

// cut cuts the string to width w, with an ellipsis at the end.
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

// wrap breaks text into lines of width at most w: by words, it splits a word that is too long.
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
				if head == "" { // a character wider than the whole line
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

// --- assembling blocks ---

func width(b block) int {
	w := 0
	for _, l := range b {
		w = max(w, cells(l))
	}
	return w
}

// side puts blocks side by side; the i-th gets width widths[i], and between them there are gap spaces.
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

// stack puts blocks one under another, with an empty line between them; it skips empty blocks.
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

// inline arranges short pieces like words: side by side, and what does not fit, on the next line.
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

// frame outlines the lines with a frame of width w, with a caption in the top edge.
func (t *texter) frame(lines block, w int, caption string, dashed bool) block {
	return t.framed(lines, w, caption, "", dashed)
}

// framed outlines the lines with a frame of width w: the caption on the left in the top edge, the mark (tag) on the
// right; a dashed frame repeats the pattern dh. When there is no room, first the caption is shortened, then the
// mark disappears.
func (t *texter) framed(lines block, w int, caption, tag string, dashed bool) block {
	w = max(w, 4)
	h, v := t.g.h, t.g.v
	if dashed {
		h, v = t.g.dh, t.g.dv
	}
	run := func(n int) string { // a line segment of length n; the dashed pattern runs from the left corner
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

// --- form and elements ---

func (t *texter) form(n *Node, w int) block {
	top, body := splitMasthead(n)
	var head block
	if title, _ := t.st.textProp(n, "caption"); title != "" {
		head = wrap(title, w)
		head = t.paintAll(styleStrong, append(head, strings.Repeat(t.g.title, width(head))))
	}
	return stack(t.flow(top, w), head, t.arrange(body, w))
}

// flow draws the elements one under another, like a page.
func (t *texter) flow(children []*Node, w int) block {
	var parts []block
	for _, ch := range children {
		parts = append(parts, t.node(ch, w, textCtx{}))
	}
	return stack(parts...)
}

// node draws the element the way it described itself; the shared field wraps a control with a value.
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
	return block{t.cut("<"+n.Kind+">", w)} // element without a hook; TestTextDrawsEveryElement does not allow one
}

// html gives the HTML renderer with the same state: the label hooks ask it for attributes.
func (t *texter) html() *renderer { return &renderer{st: t.st, root: t.root, tree: t.f} }

func (t *texter) text(n *Node, key string) string {
	s, _ := t.st.textProp(n, key)
	return s
}

// label is the label drawn by the field grid or the field; empty when the control carries it itself.
func (t *texter) label(n *Node) string {
	spec := vocabulary[n.Kind]
	if spec.render != nil { // a container in the field grid (row): its own caption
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

// body is the control's field with the hint and the error under it, without the label.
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

// field draws a control with its label outside the field grid: in a row beside the field, in a block above it.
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

// fieldWidth is the width of a single-line field: in the field grid and in a block the whole space, in a row the
// natural one.
func (t *texter) fieldWidth(n *Node, w int, c textCtx) int {
	switch {
	case n.attrs["width"].Raw == "narrow":
		return min(chars(narrowRem), w)
	case c.row && !c.fill:
		return min(chars(10), w)
	}
	return w
}

// box draws a single-line field of width w; right: text to the right (numbers); mark stands at the right edge
// (drop-down list). A read-only field is just the text.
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
	style := styleEnd // without highlight
	if !ct.enabled {
		style = styleMuted
	}
	if right {
		return t.paintIf(style, open+rest+text+mark+shut)
	}
	return t.paintIf(style, open+text+rest+mark+shut)
}

// area draws a multi-line field: a frame, and in it the text wrapped to lines lines.
func (t *texter) area(ct control, text string, lines, w int) block {
	lines, room := max(lines, 1), w-4
	if ct.readonly && ct.enabled {
		room = w
	}
	inner := wrap(text, room)
	if len(inner) > lines { // there is more text than the field shows: ellipsis, number and footnote
		inner = inner[:lines]
		t.note(ct.n, text) // first the whole value: fit below gets only the last line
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

// mark is the mark of a checkbox or a single choice.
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

// fit cuts the value to width w; when it does not fit, it ends it with an ellipsis and the footnote number, and the
// full text goes under the form. A password is not in the footnotes.
func (t *texter) fit(n *Node, text string, w int) string { return t.fitAt(n, "", text, w) }

// fitAt is fit for a part of an element (a grid cell): sub is appended to the footnote's path.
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

// note records the element's footnote and returns its number; a second drawing of the same element gets the same
// one.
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

// where is the element's path made of the captions the user sees: the form's title, the captions of containers
// and the field's label (version „a”, Michał 2026-12-17). It skips a container without a caption.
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

// footnotes are the footnotes under the form: number, path, and below the full text in quotes, indented.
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

// tabulate draws a table: a header (there may be none) and rows. The columns have the width of their content, and
// when the whole does not fit, the widest narrow down to at most a few characters; columns that do not fit even
// then are left out. cell draws a cell of a row in a given width (e.g. with a footnote); align: a number column to
// the right, yes/no in the centre. none is the string in an empty table.
// cellAlign is the alignment of a table column in text.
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
	cols = min(cols, max((w-1)/4, 1)) // every column is at least one character of content, two spaces and a bar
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
		widths[j] = min(widths[j], max(room, 1)) // a long value does not lengthen the loop below
	}
	for sum(widths) > room { // narrows the widest column until the whole fits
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

// msg is a string of the library in the window's language.
func (t *texter) msg(code string) string { return t.st.loc().msg(code) }

// partLabel is the caption of an element that is not a field (history, file preview, grid): a separate line above
// it.
func (t *texter) partLabel(n *Node, key string, w int, b block) block {
	if label := t.text(n, key); label != "" {
		return append(block(wrap(label, w)), b...)
	}
	return b
}

// paintIf is paint in which styleEnd means „bez wyróżnienia” ("no highlight").
func (t *texter) paintIf(style rune, s string) string {
	if style == styleEnd {
		return s
	}
	return t.paint(style, s)
}
