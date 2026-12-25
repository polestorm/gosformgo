package main

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"strings"

	"github.com/polestorm/gosformgo/sform/styles"
)

// Kroje do porównania leżą w pakiecie sform/styles (ADR 0066) razem z licencjami i pochodzeniem; demo podaje je
// pod /play/fonts/ dla strony porównania i dla wyboru kroju na formularzach.

// demoFont to krój do wyboru na stronie kontrolek. Slug nazywa go w atrybucie data-demo-font.
type demoFont struct{ slug, family, fallback, about string }

var demoFonts = []demoFont{
	{"inter", "Inter", "sans-serif", "projektowany do ekranu, duże małe litery"},
	{"ibm-plex-sans", "IBM Plex Sans", "sans-serif", "techniczny, wyraźny charakter"},
	{"source-sans-3", "Source Sans 3", "sans-serif", "spokojny, dość wąski"},
	{"atkinson-hyperlegible-next", "Atkinson Hyperlegible Next", "sans-serif", "czytelność ponad wszystko: podobne znaki wyraźnie się różnią"},
	{"public-sans", "Public Sans", "sans-serif", "neutralny, urzędowy"},
	{"figtree", "Figtree", "sans-serif", "lekko geometryczny, przyjazny"},
	{"rubik", "Rubik", "sans-serif", "zaokrąglone narożniki"},
	{"nunito-sans", "Nunito Sans", "sans-serif", "miękki, lekki"},
	{"encode-sans", "Encode Sans", "sans-serif", "dość szeroki, równy rytm"},
	{"noto-sans", "Noto Sans", "sans-serif", "neutralny, najszerszy zestaw znaków"},
	{"lato", "Lato", "sans-serif", "polskiego projektu, ciepły"},
	{"literata", "Literata", "serif", "szeryfowy, do dłuższego czytania"},
	{"source-serif-4", "Source Serif 4", "serif", "szeryfowy, klasyczny"},
}

// fontsCSS: reguły @font-face i wybór kroju atrybutem strony. Podwojony atrybut wygrywa z krojem motywu.
func fontsCSS() string {
	var b strings.Builder
	b.WriteString(styles.FontFaces("/play/fonts/"))
	for _, f := range demoFonts {
		fmt.Fprintf(&b, "[data-demo-font=\"%s\"][data-demo-font] { --sf-font: \"%s\", %s; }\n", f.slug, f.family, f.fallback)
	}
	return b.String()
}

func fontOptions() string {
	var b strings.Builder
	b.WriteString(`<option value="">Według stylu</option>`)
	for _, f := range demoFonts {
		fmt.Fprintf(&b, "<option value=\"%s\">%s</option>", f.slug, html.EscapeString(f.family))
	}
	return b.String()
}

// fontsPage zestawia kroje na tym samym tekście: etykiety, liczby w kolumnie, polskie litery i znaki łatwe do pomylenia.
func fontsPage(themes string) []byte {
	var cards strings.Builder
	for _, f := range demoFonts {
		fmt.Fprintf(&cards, `  <article class="play-font" data-demo-font="%s">
    <header><h2>%s</h2><button type="button" value="%[1]s">Pokaż na formularzach</button></header>
    <p class="play-font-about">%[3]s</p>
    <p>Zażółć gęślą jaźń. <strong>Partii nie wolno użyć</strong> do czasu decyzji.</p>
    <p>ĄĆĘŁŃÓŚŹŻ ąćęłńóśźż „cudzysłów” – 25 °C, ± 0,05 mm, § 12</p>
    <p class="play-font-alike">Il1| O0 B8 S5 rn m</p>
    <table><tr><td>Śruba M8 × 40</td><td>1 284,50</td></tr><tr><td>Nakrętka, partia L-2026/118</td><td>971,15</td></tr><tr><td><strong>Razem</strong></td><td><strong>2 255,65</strong></td></tr></table>
  </article>
`, f.slug, html.EscapeString(f.family), html.EscapeString(f.about))
	}
	page, _ := playFiles.ReadFile("play/fonts.html")
	return []byte(strings.NewReplacer("{{themes}}", themes, "{{fonts}}", cards.String()).Replace(string(page)))
}

// serveFont podaje plik kroju; pliki się nie zmieniają, więc przeglądarka może je zatrzymać.
func serveFont(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	data, err := fs.ReadFile(styles.Fonts, name)
	if err != nil || !bytes.HasPrefix(data, []byte("wOF2")) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "font/woff2")
	w.Header().Set("Cache-Control", "max-age=86400")
	w.Write(data)
}
