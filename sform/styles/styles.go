// Package styles holds the named looks of sform, each one whole: its colours, its fonts and the files its style
// sheet points to. The core package sform has only the basic look (following the system, light and dark); a
// program that wants the others adds them with one call:
//
//	styles.Install(app)
//
// A user then chooses among them with <themes> in the <appbar>, and app.Theme can name one as the default. A
// preview without an App gets them with rt.Styles = styles.All(). The fonts are files of the program, so a page
// never asks another server for them. Their licences are in the folder fonts (SIL Open Font License 1.1) and their
// sources, with checksums, in fonts/SOURCES.tsv.
package styles

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/polestorm/gosformgo/sform"
)

// The styles package (ADR 0066): every style is one entry in looks — names, colours, the typeface of text and
// figures — and the fonts lie once in fonts/ and are shared by the styles. A page gets @font-face only for the
// fonts of its style, and the browser downloads a file only when the font is used.

//go:embed fonts/*.woff2 fonts/OFL-*.txt fonts/SOURCES.tsv
var files embed.FS

// Fonts holds the font files of the styles (*.woff2), their licences (OFL-*.txt) and their sources
// (SOURCES.tsv), for a program that shows the fonts on a page of its own; FontFaces gives the rules for them.
var Fonts fs.FS = mustSub(files, "fonts")

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

// font is a typeface with files: slug is the start of the file names, weights are the weights (one file per weight
// or one variable file for the whole range).
type font struct {
	family string
	files  []fontFile
}

type fontFile struct{ slug, weight string }

// fonts: the package's fonts in the order of the comparison page in the demo.
var fonts = []font{
	{"Inter", []fontFile{{"inter", "400 700"}}},
	{"IBM Plex Sans", []fontFile{{"ibm-plex-sans", "400 700"}}},
	{"Source Sans 3", []fontFile{{"source-sans-3", "400 700"}}},
	{"Atkinson Hyperlegible Next", []fontFile{{"atkinson-hyperlegible-next", "400 700"}}},
	{"Public Sans", []fontFile{{"public-sans", "400 700"}}},
	{"Figtree", []fontFile{{"figtree", "400 700"}}},
	{"Rubik", []fontFile{{"rubik", "400 700"}}},
	{"Nunito Sans", []fontFile{{"nunito-sans", "400 700"}}},
	{"Encode Sans", []fontFile{{"encode-sans", "400 700"}}},
	{"Encode Sans Condensed", []fontFile{{"encode-sans-condensed", "400"}}},
	{"Noto Sans", []fontFile{{"noto-sans", "400 700"}}},
	{"Lato", []fontFile{{"lato-400", "400"}, {"lato-700", "700"}}},
	{"Literata", []fontFile{{"literata", "400 700"}}},
	{"Source Serif 4", []fontFile{{"source-serif-4", "400 700"}}},
}

// Character ranges of the Google Fonts subsets: latin-ext (Polish letters) and latin.
const (
	latinExt = "U+0100-02BA, U+02BD-02C5, U+02C7-02CC, U+02CE-02D7, U+02DD-02FF, U+0304, U+0308, U+0329, U+1D00-1DBF, U+1E00-1E9F, U+1EF2-1EFF, U+2020, U+20A0-20AB, U+20AD-20C4, U+2113, U+2C60-2C7F, U+A720-A7FF"
	latin    = "U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD"
)

// face: the @font-face rules of a font; base is the address of the directory with the files, ending with a slash.
func (f font) face(b *strings.Builder, base string) {
	for _, file := range f.files {
		for _, sub := range []struct{ name, ranges string }{{"latin-ext", latinExt}, {"latin", latin}} {
			fmt.Fprintf(b, "@font-face { font-family: %q; font-weight: %s; font-display: swap; src: url(\"%s%s-%s.woff2\") format(\"woff2\"); unicode-range: %s; }\n",
				f.family, file.weight, base, file.slug, sub.name, sub.ranges)
		}
	}
}

// FontFaces returns the @font-face rules of all the fonts of the styles, with the files under base, such as
// "/fonts/" (ending with a slash), for a program that serves Fonts there itself.
func FontFaces(base string) string {
	var b strings.Builder
	for _, f := range fonts {
		f.face(&b, base)
	}
	return b.String()
}

// FontFamilies returns the names of the fonts of the styles, in a fixed order.
func FontFamilies() []string {
	out := make([]string, 0, len(fonts))
	for _, f := range fonts {
		out = append(out, f.family)
	}
	return out
}

// look is one style as a whole: name, captions, whether it is dark, the package fonts it uses, and the --sf-*
// variables.
type look struct {
	name     string
	en, pl   string
	dark     bool
	families []string // fonts from fonts that the style points to in --sf-font or --sf-figures
	vars     string
}

// All returns every style of the package, in the order of the list a user sees.
func All() []sform.Style {
	out := make([]sform.Style, 0, len(looks))
	for _, l := range looks {
		var b strings.Builder
		for _, family := range l.families {
			for _, f := range fonts {
				if f.family == family {
					f.face(&b, "style/")
				}
			}
		}
		fmt.Fprintf(&b, "[data-sf-theme=%q] {\n%s\n}\n", l.name, strings.TrimSpace(l.vars))
		out = append(out, sform.Style{Name: l.name, Captions: map[string]string{"en": l.en, "pl": l.pl}, Dark: l.dark, CSS: b.String(), Files: Fonts})
	}
	return out
}

// Install adds every style of the package to the program, after the ones it already has.
func Install(a *sform.App) { a.Styles = append(a.Styles, All()...) }
