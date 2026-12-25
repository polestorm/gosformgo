package main

import (
	"bytes"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/polestorm/gosformgo/sform/styles"
)

// Każdy krój z listy demo jest w pakiecie stylów, a jego pliki demo podaje pod adresami z arkusza (pliki,
// licencje i pochodzenie sprawdza sam pakiet: sform/styles).
func TestFonts(t *testing.T) {
	handler := playHandler("")
	css := fontsCSS()
	for _, m := range regexp.MustCompile(`url\("/play/fonts/([^"]+)"\)`).FindAllStringSubmatch(css, -1) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/play/fonts/"+m[1], nil))
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "font/woff2" {
			t.Errorf("%s: %d", m[1], rec.Code)
		}
	}
	for _, f := range demoFonts {
		if !slices.Contains(styles.FontFamilies(), f.family) || !strings.Contains(css, `"`+f.family+`"`) {
			t.Errorf("%s: not in sform/styles", f.family)
		}
	}
	// Kroje stylów w podglądzie: arkusz wskazuje style/…, a demo podaje je pod tym adresem.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/play/run/1/style/encode-sans-latin.woff2", nil))
	if rec.Code != 200 || !bytes.HasPrefix(rec.Body.Bytes(), []byte("wOF2")) {
		t.Errorf("a style font in the preview: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/play/fonts/", nil))
	if n := strings.Count(rec.Body.String(), "<article"); n != len(demoFonts) || !strings.Contains(rec.Body.String(), demoFonts[0].about) {
		t.Errorf("the page compares %d fonts", n)
	}
}
