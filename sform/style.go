package sform

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

// Style programu jako całość (ADR 0066): kolory, kroje i pliki, które arkusz wskazuje, w jednym miejscu. Rdzeń ma
// tylko wygląd podstawowy (systemowy, jasny, ciemny); style nazwane przychodzą z App.Styles, zwykle z pakietu
// sform/styles, i trafiają do programu, który je włączył.

// Style is a named look of a program, whole: the variables of the theme, the fonts it uses and any other file
// its style sheet points to. Add styles to App.Styles, usually all of them with styles.Install from the package
// sform/styles; a user then chooses among them with <themes> in the <appbar>, and App.Theme can name one.
type Style struct {
	// Name is the value of the attribute data-sf-theme of a page in this look, such as "storm".
	Name string
	// Captions are the names a user sees, by language, such as {"en": "Storm", "pl": "Burza"}; a language that is
	// missing shows the English one, and without it Name.
	Captions map[string]string
	// Dark is set for a dark look, so that a program can choose matching colours for what it draws itself, such
	// as highlighted code or diagrams.
	Dark bool
	// CSS is the style sheet of the look: rules for [data-sf-theme="Name"] that set the --sf-* variables, and the
	// @font-face rules of its fonts. A url("style/…") in it points to a file in Files.
	CSS string
	// Files holds the files the style sheet points to, such as fonts; each page serves them under style/.
	Files fs.FS
}

// caption: nazwa stylu w języku; bez niej angielska, a bez tej sama nazwa.
func (s Style) caption(lang string) string {
	if c := s.Captions[lang]; c != "" {
		return c
	}
	if c := s.Captions["en"]; c != "" {
		return c
	}
	return s.Name
}

// styleNames: nazwy stylów w kolejności listy.
func styleNames(styles []Style) []string {
	out := make([]string, 0, len(styles))
	for _, s := range styles {
		out = append(out, s.Name)
	}
	return out
}

// fullStylesheet: arkusz biblioteki, potem style programu, na końcu jego własny arkusz (App.CSS), który może je zmienić.
func fullStylesheet(styles []Style, own string) string {
	var b strings.Builder
	b.WriteString(Stylesheet())
	for _, s := range styles {
		b.WriteString("\n")
		b.WriteString(s.CSS)
	}
	if own != "" {
		b.WriteString("\n")
		b.WriteString(own)
	}
	return b.String()
}

// serveStyleFile podaje plik stylu spod style/: pierwszy styl, który go ma. Pliki się nie zmieniają w czasie pracy
// programu, więc przeglądarka może je zatrzymać.
func serveStyleFile(w http.ResponseWriter, r *http.Request, styles []Style) {
	name := r.PathValue("file")
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	for _, s := range styles {
		if s.Files == nil {
			continue
		}
		data, err := fs.ReadFile(s.Files, name)
		if err != nil {
			continue
		}
		kind := mime.TypeByExtension(path.Ext(name))
		if path.Ext(name) == ".woff2" {
			kind = "font/woff2" // nie każdy system zna to rozszerzenie
		}
		if kind == "" {
			kind = "application/octet-stream"
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "max-age=86400")
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
		w.Write(data)
		return
	}
	http.NotFound(w, r)
}
