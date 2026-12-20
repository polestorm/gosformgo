package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/polestorm/gosformgo/sform"
)

// Każdy krój z listy ma pliki, licencję i zapisane pochodzenie, a arkusz nie odsyła nigdzie na zewnątrz.
func TestFonts(t *testing.T) {
	read := func(name string) string {
		data, err := fontFiles.ReadFile("fonts/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	css, sources := read("fonts.css"), read("SOURCES.tsv")
	if strings.Contains(css, "http") {
		t.Error("the style sheet leads outside the program")
	}
	used := map[string]bool{}
	handler := playHandler("")
	for _, m := range regexp.MustCompile(`url\("/play/fonts/([^"]+)"\)`).FindAllStringSubmatch(css, -1) {
		used[m[1]] = true
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/play/fonts/"+m[1], nil))
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "font/woff2" {
			t.Errorf("%s: %d", m[1], rec.Code)
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(rec.Body.Bytes())); !strings.Contains(sources, m[1]+"\t") || !strings.Contains(sources, sum) {
			t.Errorf("%s: no source or another checksum", m[1])
		}
	}
	files, _ := fs.Glob(fontFiles, "fonts/*.woff2")
	if len(files) != len(used) {
		t.Errorf("%d files, %d used", len(files), len(used))
	}
	for _, f := range demoFonts {
		if !strings.Contains(read("OFL-"+f.slug+".txt"), "SIL OPEN FONT LICENSE") || !strings.Contains(css, `"`+f.family+`"`) {
			t.Errorf("%s: no licence or no files", f.family)
		}
	}
	// Krój nazwany przez styl albo jest wbudowany, albo pochodzi z systemu; nowe style mają wbudowany.
	for _, theme := range []string{"storm", "graphite", "laboratory"} {
		m := regexp.MustCompile(`(?s)"` + theme + `"\] \{.*?--sf-font: "([^"]+)"`).FindStringSubmatch(sform.Stylesheet())
		if m == nil || !strings.Contains(css, `"`+m[1]+`"`) {
			t.Errorf("%s: its font is not in the program", theme)
		}
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/play/fonts/", nil))
	if n := strings.Count(rec.Body.String(), "<article"); n != len(demoFonts) || !strings.Contains(rec.Body.String(), demoFonts[0].about) {
		t.Errorf("the page compares %d fonts", n)
	}
}
