package mdedit

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A change of one paragraph does not touch the rest of the source, also what the editor would write differently.
// REQ: CTL-029
func TestOnlyTheChangedBlockIsRewritten(t *testing.T) {
	src := "# Tytuł #\n\n__gruby__ i _pochyły_\n\n* a\n* b\n\n| x |\n|---|\n| 1 |\n\nkoniec __x__\n"
	doc := Parse(src)
	if got := Markdown(doc); got != src {
		t.Fatalf("untouched:\n%q", got)
	}
	kinds := ""
	for _, b := range doc {
		kinds += b.Kind + " "
	}
	if kinds != "h1 p ul ul raw p " {
		t.Fatal(kinds)
	}
	doc[1].Spans[0].Text, doc[1].Src = "nowy", ""
	if got, want := Markdown(doc), strings.Replace(src, "__gruby__ i _pochyły_", "**nowy** i *pochyły*", 1); got != want {
		t.Errorf("%q", got)
	}
	doc[3].Spans[0].Text, doc[3].Src = "c", "" // the list is written whole, but with its own marker
	if table := Parse("|\n- |"); len(table) == 2 {
		if table[0].Src = ""; Markdown(table) != "\\|\n\n- |" {
			t.Errorf("a table out of nothing: %q", Markdown(table))
		}
	} else {
		t.Errorf("%+v", table)
	}
	if got := Markdown(doc); !strings.Contains(got, "\n\n* a\n* c\n\n| x |\n|---|\n| 1 |\n\nkoniec __x__\n") {
		t.Errorf("%q", got)
	}
}

// A code block can be changed: indentation, empty lines and the info string stay, and the fence grows when it is
// itself in the code.
// REQ: CTL-030
func TestCodeBlock(t *testing.T) {
	doc := Parse("a\n```go  x\n\tif a {\n\n  }\n```\nb\n")
	if len(doc) != 3 || doc[1].Kind != Fenced || doc[1].Info != "go  x" || doc[1].Text() != "\tif a {\n\n  }" {
		t.Fatalf("%+v", doc)
	}
	doc[1].Spans[0].Text, doc[1].Src = "\t```\n", ""
	if got := Markdown(doc); got != "a\n````go  x\n\t```\n\n````\nb\n" {
		t.Errorf("%q", got)
	}
	if doc := Parse("> cytat\n```\na\n\nb\n```\n"); len(doc) != 2 || doc[0].Kind != Raw || doc[1].Text() != "a\n\nb" {
		t.Errorf("under a quote: %+v", doc)
	}
	for src, kind := range map[string]string{"```\nx": Raw, "```\n\n```": Raw, "    x": Raw, "```\n```": Fenced, "~~~ a`b\nx\n~~~": Fenced} {
		if doc := Parse(src); len(doc) != 1 || doc[0].Kind != kind || Markdown(doc) != src {
			t.Errorf("%q: %+v", src, doc)
		}
	}
}

// A table pasted from Word or a spreadsheet is written as a table, also with a bar in a cell and a shorter row.
// REQ: CTL-031
func TestPastedTable(t *testing.T) {
	doc, err := Decode([]byte(`[{"k":"p","t":[{"t":"a"}]},{"k":"table","r":[[[{"t":"Poz."}],[{"t":"Kwota"}]],[[{"t":"a|b","m":1},{"t":"\n"},{"t":"x|y","m":8}]],[[],[{"t":"z","a":"http://a.pl/?x|y"}]]]},{"k":"p","t":[{"t":"b"}]}]`))
	if err != nil {
		t.Fatal(err)
	}
	want := "a\n\n| Poz. | Kwota |\n| --- | --- |\n| **a\\|b** `x\\|y` | |\n| | [z](http://a.pl/?x%7Cy) |\n\nb"
	got := Markdown(doc)
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if back := Parse(got); len(back) != 3 || back[1].Kind != Raw || Markdown(back) != want {
		t.Errorf("%+v", back)
	}
	for _, bad := range []string{`[{"k":"table"}]`, `[{"k":"table","r":[[]]}]`, `[{"k":"p","r":[[[]]]}]`, `[{"k":"table","r":[[[{"t":"x","a":"a\nb"}]]]}]`} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// Whatever we read must be possible to send back: control characters in the code info string, old line endings,
// nesting without limit.
// REQ: CTL-029
func TestParsedIsDecodable(t *testing.T) {
	deep := "a\n\n" + strings.Repeat("> ", 2*maxNest) + "b\n\nc"
	for src, want := range map[string]string{"```go\tx\na\n```\n": "", "a\rb\r\rc\r\n": "a\nb\n\nc\n", "- [ ] \n": "", deep + "\n\n": "", "a\n \n": ""} {
		if want == "" {
			want = src
		}
		data, _ := json.Marshal(Parse(src))
		doc, err := Decode(data)
		if err != nil {
			t.Errorf("%q: %v", src, err)
		} else if got := Markdown(doc); got != want {
			t.Errorf("%q: %q", src, got)
		}
	}
	if doc := Parse(deep); len(doc) != 1 || doc[0].Kind != Raw {
		t.Errorf("deep nesting: %d blocks", len(doc))
	}
}

func TestDecodeRefuses(t *testing.T) {
	for _, s := range []string{``, `{}`, `[{"k":"x"}]`, `[{"k":"h7"}]`, `[{"k":"raw"}]`, `[{"k":"ul","d":-1}]`, `[{"k":"p","g":"x"}]`, `[{"k":"ul","c":"x"}]`, `[{"k":"code","f":"a\nb"}]`, `[{"k":"p","t":[{"t":"a","a":"b)\nc"}]}]`} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Errorf("%s was accepted", s)
		}
	}
}

// Malicious input does not stop the program: the time limit is loose, without the limits a run took half a
// minute.
// REQ: CTL-029
func TestLongInput(t *testing.T) {
	start := time.Now()
	for _, piece := range []string{"*a ", "a* ", "*a*b", "*a _b ~~c ", "[a", "[a](b)", "`a``", "**a", "> a\n", "- a\n", "  - a\n", "&amp;", "> ", "- ", "\n", "<!-- ", "[a]: b\n", "a | b\n--|--\n"} {
		for _, size := range []int{longText - 100, 200000} {
			doc := Parse(strings.Repeat(piece, size/len(piece)))
			for i := range doc {
				if doc[i].Kind != Raw {
					doc[i].Src = ""
				}
			}
			Markdown(doc)
		}
	}
	if took := time.Since(start); took > 20*time.Second*raceSlowdown {
		t.Errorf("long input took %v", took)
	} else {
		t.Log(took)
	}
}

// The label of a link definition may not contain an unescaped square bracket (CommonMark), so such a line is an
// ordinary paragraph; with the escape it is a definition and stays untouched.
// REQ: CTL-029
func TestLinkLabelFollowsCommonMark(t *testing.T) {
	for src, kind := range map[string]string{"[a[b]: /url\n": Para, "[a\\[b]: /url\n": Raw, "[ab]: /url\n": Raw} {
		if doc := Parse(src); len(doc) != 1 || doc[0].Kind != kind || Markdown(doc) != src {
			t.Errorf("%q: %v", src, doc)
		}
	}
}
