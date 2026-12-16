package mdedit

import (
	"strings"
	"testing"
	"time"
)

// Zmiana jednego akapitu nie rusza reszty źródła, także tego, co edytor zapisałby inaczej.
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
	doc[3].Spans[0].Text, doc[3].Src = "c", "" // lista zapisuje się w całości, ale swoim znakiem
	if got := Markdown(doc); !strings.Contains(got, "\n\n* a\n* c\n\n| x |\n|---|\n| 1 |\n\nkoniec __x__\n") {
		t.Errorf("%q", got)
	}
}

func TestDecodeRefuses(t *testing.T) {
	for _, s := range []string{``, `{}`, `[{"k":"x"}]`, `[{"k":"h7"}]`, `[{"k":"raw"}]`, `[{"k":"ul","d":-1}]`, `[{"k":"p","g":"x"}]`, `[{"k":"ul","c":"x"}]`, `[{"k":"p","t":[{"t":"a","a":"b)\nc"}]}]`} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Errorf("%s was accepted", s)
		}
	}
}

// Złośliwe wejście nie zatrzymuje programu: limit czasu jest luźny, bez ograniczeń przebieg trwał pół minuty.
// REQ: CTL-029
func TestLongInput(t *testing.T) {
	start := time.Now()
	for _, piece := range []string{"*a ", "a* ", "*a*b", "*a _b ~~c ", "[a", "[a](b)", "`a``", "**a", "> a\n", "- a\n", "  - a\n", "&amp;"} {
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
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("long input took %v", took)
	} else {
		t.Log(took)
	}
}
