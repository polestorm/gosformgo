package main

import (
	"encoding/json"
	"fmt"
	"html"
	"math/rand/v2"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/polestorm/gomdgo/markdown"
	"github.com/polestorm/gosformgo/internal/mdedit"
)

var tagPattern = regexp.MustCompile(`<(/?)([a-z0-9]+)([^>]*)>`)

// edge is the spaces at the end of a line.
var edge = regexp.MustCompile(`(?:[\pZ\t];|\n)+$`)

// look is the appearance of the document: block by block, and in it each character with its marks and link. It reads
// the HTML from gomdgo, so it does not depend on our understanding of markdown.
func look(htmlText string) []string {
	var out []string
	var lists []string
	count := map[string]int{}
	href, item := "", ""
	open := false // the first paragraph of a list item belongs to the item
	block := func(name string) { out = append(out, name+":") }
	text := func(t string) {
		for _, r := range html.UnescapeString(t) {
			if (r == '\n' || r == '\t') && count["pre"] == 0 { // a tab written as a code becomes a space
				r = ' '
			}
			if unicode.IsControl(r) && r != '\n' && r != '\t' {
				continue // the editor does not carry control characters
			}
			if len(out) == 0 {
				if r == ' ' {
					continue
				}
				block("?")
			}
			last := &out[len(out)-1]
			if unicode.IsSpace(r) && r != '\n' && count["code"] == 0 && (strings.HasSuffix(*last, ":") || strings.HasSuffix(*last, "\n") || strings.HasSuffix(*last, " ;")) {
				continue
			}
			marks := ""
			for _, m := range []string{"strong", "em", "del", "code"} {
				if count[m] > 0 && !unicode.IsSpace(r) {
					marks += "⟨" + m[:1] + "⟩"
				}
			}
			if unicode.IsSpace(r) && count["code"] > 0 {
				marks = "⟨c⟩"
			}
			at := ""
			if !unicode.IsSpace(r) {
				at = href
			}
			*last += string(r) + marks + at + ";"
		}
	}
	for htmlText != "" {
		m := tagPattern.FindStringSubmatchIndex(htmlText)
		if m == nil {
			text(htmlText)
			break
		}
		text(htmlText[:m[0]])
		end, tag, attrs := m[3] > m[2], htmlText[m[4]:m[5]], htmlText[m[6]:m[7]]
		htmlText = htmlText[m[1]:]
		switch tag {
		case "ul", "ol":
			if end {
				lists, open = lists[:len(lists)-1], false
			} else {
				lists = append(lists, tag)
				if attrs != "" && tag == "ol" {
					item = attrs
				}
			}
		case "li":
			if !end {
				block(fmt.Sprintf("%s%d%s", lists[len(lists)-1], len(lists)-1, item))
				item, open = "", true
			} else {
				open = false
			}
		case "input":
			out[len(out)-1] = fmt.Sprintf("task%d%v:", len(lists)-1, strings.Contains(attrs, "checked"))
		case "p":
			if !end && !open {
				block("p")
			}
			open = false
		case "br":
			if last := edge.ReplaceAllString(out[len(out)-1], ""); !strings.HasSuffix(last, ":") {
				out[len(out)-1] = last + "\n"
			}
		case "a":
			inner, _, _ := strings.Cut(htmlText, "</a>")
			inner = html.UnescapeString(tagPattern.ReplaceAllString(inner, ""))
			address, shown := unescaped(html.UnescapeString(attrs)), unescaped(inner)
			if href = attrs; strings.Contains(attrs, "mailto:") || strings.HasPrefix(inner, "www.") && address == ` href="http://`+shown+`"` || strings.HasPrefix(inner, "http") && address == ` href="`+shown+`"` {
				href = "" // an address typed in the text becomes a link by itself
			}
		case "em", "strong", "del", "code", "pre":
			if tag == "pre" && !end {
				block("pre")
			}
			if end {
				count[tag]--
			} else {
				count[tag]++
			}
		default:
			if !end {
				block(tag)
			}
		}
	}
	for i := range out {
		out[i] = edge.ReplaceAllString(out[i], "")
	}
	return out
}

// unescaped turns %XX codes into characters and leaves a lone % as it is.
func unescaped(address string) string {
	return percent.ReplaceAllStringFunc(address, func(code string) string { c, _ := url.PathUnescape(code); return c })
}

var percent = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

func meaning(src string) string {
	blocks := look(string(markdown.Render([]byte(src))))
	blocks = slices.DeleteFunc(blocks, func(b string) bool { return b == "p:" }) // a paragraph of spaces only
	return strings.Join(blocks, "\n")
}

// normal is the source without what reading normalises: line endings and empty lines at the very start.
func normal(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	for {
		line, rest, more := strings.Cut(src, "\n")
		if strings.Trim(line, " \t") != "" {
			return src
		}
		if !more {
			return ""
		}
		src = rest
	}
}

// checkRoundTrip: an untouched document comes back character for character, and one written anew means the same.
func checkRoundTrip(src string, same func(string) string) string {
	doc := mdedit.Parse(src)
	data, err := json.Marshal(doc)
	if err != nil {
		return err.Error()
	}
	if doc, err = mdedit.Decode(data); err != nil {
		return err.Error()
	}
	if got := mdedit.Markdown(doc); got != normal(src) {
		return "kept: " + got
	}
	edited := false
	for i := range doc {
		if doc[i].Kind != mdedit.Raw {
			doc[i].Src, edited = "", true
		}
	}
	if !edited {
		return ""
	}
	if got := mdedit.Markdown(doc); same(meaning(got)) != same(meaning(src)) {
		return "rewritten: " + got + "\nwant " + meaning(src) + "\ngot  " + meaning(got)
	}
	return ""
}

// REQ: CTL-029
func TestSpecExamples(t *testing.T) {
	dir, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/polestorm/gomdgo").Output()
	files, _ := filepath.Glob(filepath.Join(strings.TrimSpace(string(dir)), "testdata/spec/*-0*.txt"))
	if err != nil || len(files) == 0 {
		t.Skip("the examples of gomdgo are not here")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fence := strings.Repeat("`", 32)
		bad, raw, count := 0, 0, 0
		for _, part := range strings.Split(string(data), "\n"+fence+" example")[1:] {
			_, part, _ = strings.Cut(part, "\n")
			src, _, ok := strings.Cut("\n"+part, "\n.\n")
			if !ok {
				t.Fatalf("%s: example %d", f, count+1)
			}
			src = strings.ReplaceAll(strings.TrimPrefix(src, "\n"), "→", "\t")
			count++
			if src == "&#9;foo" || strings.HasPrefix(src, "\\\t") {
				continue // a tab becomes a space
			}
			if msg := checkRoundTrip(src, strings.Clone); msg != "" {
				bad++
				t.Errorf("%d %q\n%s", count, src, msg)
			}
			for _, b := range mdedit.Parse(src) {
				if b.Kind == mdedit.Raw {
					raw++
					break
				}
			}
		}
		t.Logf("%s: %d examples, %d bad, %d with a raw block", filepath.Base(f), count, bad, raw)
		if count == 0 {
			t.Error("no examples")
		}
	}
}

// shows: the block has something visible; spaces count only in code.
func shows(b mdedit.Block) bool {
	for _, sp := range b.Spans {
		if strings.TrimSpace(sp.Text) != "" || sp.Marks&mdedit.Code != 0 && strings.Trim(sp.Text, "\n") != "" {
			return true
		}
	}
	return false
}

// htmlOf is the editor document as it is seen on the page.
func htmlOf(doc []mdedit.Block) string {
	var out strings.Builder
	depth := -1
	var kinds []string
	doc = slices.DeleteFunc(slices.Clone(doc), func(b mdedit.Block) bool { return b.Kind == mdedit.Para && !shows(b) })
	for i, b := range doc {
		list := b.Kind == mdedit.Bullet || b.Kind == mdedit.Ordered || b.Kind == mdedit.Task
		if !list {
			for ; depth >= 0; depth-- {
				out.WriteString("</" + kinds[depth] + ">")
			}
			kinds = nil
			if b.Kind == mdedit.Fenced {
				text := b.Text()
				if text != "" {
					text += "\n"
				}
				out.WriteString("<pre><code>" + html.EscapeString(text) + "</code></pre>")
				continue
			}
			if b.Kind == mdedit.Table {
				out.WriteString("<table><thead>")
				for i, row := range b.Rows {
					cell := map[bool]string{true: "th", false: "td"}[i == 0]
					if i == 1 {
						out.WriteString("<tbody>")
					}
					out.WriteString("<tr>")
					for j := range b.Rows[0] {
						out.WriteString("<" + cell + ">")
						if j < len(row) {
							out.WriteString(strings.ReplaceAll(spansHTML(row[j]), "<br>", " "))
						}
						out.WriteString("</" + cell + ">")
					}
				}
				continue
			}
			out.WriteString("<" + b.Kind + ">")
		} else {
			kind := map[bool]string{true: "ol", false: "ul"}[b.Kind == mdedit.Ordered]
			d := min(b.Depth, depth+1)
			if i > 0 && depth >= 0 && !shows(doc[i-1]) {
				d = min(d, depth)
			}
			for ; depth > d || depth == d && kinds[depth] != kind; depth-- {
				out.WriteString("</" + kinds[depth] + ">")
				kinds = kinds[:depth]
			}
			if depth < d {
				start := ""
				if kind == "ol" && b.Start > 1 {
					start = fmt.Sprintf(" start=\"%d\"", b.Start)
				}
				out.WriteString("<" + kind + start + ">")
				kinds = append(kinds, kind)
				depth++
			}
			out.WriteString("<li>")
			if b.Kind == mdedit.Task && shows(b) {
				out.WriteString("<input" + map[bool]string{true: " checked"}[b.Done] + ">")
			}
		}
		text := spansHTML(b.Spans)
		if b.Kind[0] == 'h' {
			text = strings.ReplaceAll(text, "<br>", " ")
		}
		out.WriteString(text)
	}
	return out.String()
}

func spansHTML(spans []mdedit.Span) string {
	var out strings.Builder
	for _, sp := range spans {
		open, shut := "", ""
		for k, tag := range []string{"strong", "em", "del", "code"} {
			if sp.Marks&(1<<k) != 0 {
				open, shut = open+"<"+tag+">", "</"+tag+">"+shut
			}
		}
		if sp.Link != "" {
			open, shut = open+"<a href=\""+sp.Link+"\">", "</a>"+shut
		}
		out.WriteString(open + strings.ReplaceAll(html.EscapeString(sp.Text), "\n", "<br>") + shut)
	}
	return out.String()
}

func randomDoc(r *rand.Rand) []mdedit.Block {
	words := []string{"a", "słowo", "Ala ma", " ", "  ", "*", "**", "_", "__", "snake_case", "~", "~~", "`", "``", "[", "]", "](x)", "!", "<b>", "<", "&amp;", "&", "\\",
		"#", "# x", "1.", "1. x", "2)", "-", "- x", "+", ">", "|", "\\|", "---", "===", ":", "(", ")", ".", ",", "\n", "http://a.pl/x_y_z", "a@b.pl", "„", "”", "12 345,60", "[x] ", "$", "\"", "'", "żółć", "\u00a0"}
	kinds := []string{"p", "p", "p", "h1", "h3", "ul", "ul", "ol", "task", "code", "table"}
	var doc []mdedit.Block
	for range 1 + r.IntN(4) {
		b := mdedit.Block{Kind: kinds[r.IntN(len(kinds))], Done: r.IntN(2) == 0, Loose: r.IntN(5) == 0}
		if b.Kind == "task" {
			b.Depth = r.IntN(3)
		} else if b.Kind == "ul" || b.Kind == "ol" {
			b.Depth = r.IntN(3)
			if b.Kind == "ol" && r.IntN(4) == 0 {
				b.Start = 1 + r.IntN(20)
			}
		}
		if b.Kind != "task" {
			b.Done = false
		}
		for range 1 + r.IntN(5) {
			sp := mdedit.Span{Text: words[r.IntN(len(words))]}
			if r.IntN(2) == 0 {
				sp.Text += words[r.IntN(len(words))]
			}
			if r.IntN(2) == 0 {
				sp.Marks = r.IntN(16)
			}
			if r.IntN(8) == 0 {
				sp.Link = "http://b.pl/"
			}
			b.Spans = append(b.Spans, sp)
		}
		if b.Kind == mdedit.Fenced {
			b.Info = []string{"", "go", "a`b", "~x", "ą \\"}[r.IntN(5)]
			text := b.Text()
			if strings.Trim(text, "\n") == "" {
				text = "x"
			}
			b.Spans = []mdedit.Span{{Text: text + []string{"", "\n\tif x {", "\n```\n  y", "\n~~~"}[r.IntN(4)]}}
		}
		if b.Kind == mdedit.Table { // the same pieces in two columns, the second row shorter
			if strings.Contains(b.Text(), `\|`) { // in a cell this cannot be written as a code
				for j := range b.Spans {
					b.Spans[j].Marks &^= mdedit.Code
				}
			}
			k := r.IntN(len(b.Spans) + 1)
			b.Rows = [][][]mdedit.Span{{b.Spans[:k], b.Spans[k:]}, {b.Spans}, {nil, b.Spans[k:]}}
			b.Spans = nil
		}
		doc = append(doc, b)
	}
	return doc
}

var markLetters = regexp.MustCompile(`⟨[sedc]⟩`)

// bare is the text alone, without marks.
func bare(s string) string { return markLetters.ReplaceAllString(s, "") }

// bareOpen also ignores empty lines at the end of code: an unclosed block in a list item takes the space after it.
func bareOpen(s string) string { return codeTail.ReplaceAllString(bare(s), "$1") }

var codeTail = regexp.MustCompile(`(?:\n;)+(\n[a-z]+[0-9]*(?:true|false| [^\n]*)?:|$)`)

// TestRandomDocuments: what someone made in the editor reads the same after saving. The text must always agree;
// a mark may be lost in clusters that markdown cannot write.
// REQ: CTL-029
func TestRandomDocuments(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	total, lost, wrong := 20000, 0, 0
	for n := range total {
		doc := randomDoc(r)
		src := mdedit.Markdown(doc)
		want, got := strings.Join(look(htmlOf(doc)), "\n"), meaning(src)
		if got == want {
			continue
		}
		lost++
		if want, got = bare(want), bare(got); got != want && wrong < 10 {
			wrong++
			k := 0
			for k < len(want) && k < len(got) && want[k] == got[k] {
				k++
			}
			cut := func(s string) string { return s[max(0, min(k, len(s))-30):min(len(s), k+40)] }
			t.Errorf("%d: source %q\nwant …%q\ngot  …%q", n, src, cut(want), cut(got))
		}
	}
	if lost > total/500 {
		t.Errorf("%d of %d documents lost a mark", lost, total)
	}
	t.Logf("%d of %d documents lost a mark", lost, total)
}

// glued: gomdgo v0.1.1 loses the last cell of a table row that ends with a backslash, e.g. "a | b\\" above "--- | ---".
var glued = regexp.MustCompile(`(?m)\|.*\\[ \t]*$`)

// TestRandomSources builds sources from block starts, markers and character codes only, and checks them also when only one block changed,
// and its neighbours come back character for character.
// REQ: CTL-029
func TestRandomSources(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 9))
	pieces := []string{"&#32;", "&#10;", "&nbsp;", "&#1;", "&amp;", "&Tab;", "&NewLine;", "**", "~~", "x*", "](u)", "<http://a>", "http://a.pl ", "!", "\u00a0", "&", ";",
		"a", "b", "- ", "* ", "1. ", "2) ", "10.  ", "0. ", "> ", "#", "# ", "```", "~~~", "---", "-", "===", "|", "| a |", "|---|", "-|-", ":-", "    ", "  ", " ", "   ", "\n", "\n", "\n", "\n\n",
		"<b>", "<div>", "<!--", "-->", "<pre>", "</pre>", "[a]: b", "[^1]: ", "[^1]", "[ ] ", "[x]", "[a]", "\\", "*", "_", "\"t", "\"", "(", ")", "<?", "\t", "[a\nb]:", "\n- ", "\n  ", "\n    "}
	for n, wrong := 0, 0; n < 100000 && wrong < 10; n++ {
		var b strings.Builder
		for range 1 + r.IntN(14) {
			b.WriteString(pieces[r.IntN(len(pieces))])
		}
		src := b.String()
		if glued.MatchString(src) {
			continue
		}
		msg := checkRoundTrip(src, bareOpen)
		data, _ := json.Marshal(mdedit.Parse(src))
		doc, _ := mdedit.Decode(data)
		for i := 0; i < len(doc) && msg == ""; i++ {
			if doc[i].Kind != mdedit.Raw {
				one := slices.Clone(doc)
				one[i].Src = ""
				if got := mdedit.Markdown(one); bareOpen(meaning(got)) != bareOpen(meaning(src)) {
					msg = fmt.Sprintf("block %d rewritten: %s\nwant %s\ngot  %s", i+1, got, meaning(src), meaning(got))
				}
			}
		}
		if msg != "" {
			wrong++
			t.Errorf("%q\n%s", src, msg)
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	for _, s := range []string{"# A\n\ntekst *b* **c**\n\n- x\n  1. y\n", "a\n- b\n\n  c\n", "| a |\n|---|\n", "[x](y \"z\") `k`\\\nq", "a\n~~~go\n\tx\n\n  y\n~~~\n- b\n", "  ~~~\n  a\n b\n  ~~~~\nc"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if !utf8.ValidString(src) || len(src) > 2000 || strings.ContainsFunc(src, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) {
			t.Skip()
		}
		if strings.Contains(src, "``") {
			t.Skip() // gomdgo v0.1.1 loses the code after an unpaired run, e.g. "```a ``b`c`` `d`"
		}
		if glued.MatchString(src) {
			t.Skip()
		}
		if msg := checkRoundTrip(src, bareOpen); msg != "" {
			t.Errorf("%q\n%s", src, msg)
		}
	})
}
