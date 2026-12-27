package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Element <viewer>: pokazuje plik w formularzu (ADR 0032). PDF rysuje przeglądarka, obraz ta kontrolka.

//go:embed assets/viewer.css
var viewerCSS string

//go:embed assets/viewer.js
var viewerJS string

//go:embed assets/sample.pdf
var samplePDF []byte

//go:embed assets/sample.png
var samplePNG []byte

func sampleFiles() []Attachment {
	return []Attachment{{Name: "sample.pdf", Data: samplePDF}, {Name: "sample.png", Data: samplePNG}, {Name: "sample.txt", Data: []byte("sform\n")}}
}

// Viewer is the program side of <viewer>. File is the file on the page. With "from" in the form file the user
// chooses it from that list, and it starts with the first one; without it the program sets File. The content
// is read only when the browser asks for it.
//
// A file with Load is told apart from the previous one by its Name and Size.
type Viewer struct {
	File Attachment
	Control

	source  func() []Attachment // lista, z której wybiera użytkownik; nil, gdy plik podaje program
	shown   Attachment
	version int // numer w adresie pliku: zmienia się razem z plikiem, więc strona przeładowuje tylko inny plik
}

func sameFile(a, b Attachment) bool {
	return a.Name == b.Name && a.size() == b.size() && (a.Data == nil) == (b.Data == nil) && (len(a.Data) == 0 || &a.Data[0] == &b.Data[0])
}

// current podaje plik do pokazania. Plik usunięty z listy znika też z podglądu.
func (v *Viewer) current() Attachment {
	if v.source != nil {
		files := slices.DeleteFunc(v.source(), func(f Attachment) bool { return f.Name == "" })
		if !slices.ContainsFunc(files, func(f Attachment) bool { return sameFile(f, v.File) }) {
			v.File = Attachment{}
			if len(files) > 0 {
				v.File = files[0]
			}
		}
	}
	if !sameFile(v.File, v.shown) {
		v.shown = v.File
		v.version++
	}
	return v.File
}

func init() {
	register("viewer", &element{
		category: "views",
		doc:      "Shows a file in the form: a PDF, a picture or a text.",
		docs: map[string]string{
			"from": "The name of the file field or file list whose file it shows; without it the program gives the file.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef, "from": textLit}),
		flow:  true, leaf: true,
		refs: func(n *Node) []string {
			if from, ok := n.attrs["from"]; ok {
				return []string{from.Raw}
			}
			return nil
		},
		refTo:  []string{"files", "file"},
		goType: reflect.TypeFor[Viewer](),
		bind:   bindExt[Viewer],
		attach: func(rt *Runtime, n *Node, b *binding) {
			from, ok := n.attrs["from"]
			if !ok {
				return
			}
			b.ext.(*Viewer).source = func() []Attachment {
				switch p := rt.bound[from.Raw].ext.(type) {
				case *Files:
					return slices.Clone(p.Items)
				case *File:
					return []Attachment{{Name: p.Name, Data: p.Data}}
				}
				return nil
			}
		},
		// show: numer i nazwa pliku z listy; nazwa chroni przed pokazaniem innego, gdy lista zdążyła się zmienić.
		event: func(_ *Runtime, _ *Node, b *binding, arg string) {
			p := b.ext.(*Viewer)
			number, name, _ := strings.Cut(arg, ":")
			if p.source == nil {
				return
			}
			files := p.source()
			if i, ok := eventIndex(number, len(files)); ok && files[i].Name == name {
				p.File = files[i]
			}
		},
		getValue: func(b *binding) any {
			if f := b.ext.(*Viewer).current(); f.Name != "" {
				return f
			}
			return nil
		},
		setValue: func(b *binding, n *Node, value any) error {
			if from, ok := n.attrs["from"]; ok {
				return &Error{Code: CodeConflict, Message: fmt.Sprintf("<viewer> %s shows the file chosen in %s; the program cannot set it", n.Key, from.Raw)}
			}
			f, err := attachmentValue(n, value)
			if err == nil {
				b.ext.(*Viewer).File = f
			}
			return err
		},
		download: func(b *binding, i int) (Attachment, bool) {
			p := b.ext.(*Viewer)
			f := p.current()
			return f, f.Name != "" && i == p.version
		},
		preview: func(_ *previewer, n *Node) any {
			v := &Viewer{}
			if _, ok := n.attrs["from"]; !ok {
				v.File = sampleFiles()[1]
			}
			return v
		},
		render: renderViewer, drawText: textViewer,
		css: viewerCSS, js: viewerJS,
	})
}

func renderViewer(r *renderer, n *Node, c ctx) {
	visible := r.st.boolProp(n, "visible", true)
	shown := c.shown && visible
	r.snap.shown[n.Key], r.snap.clickable[n.Key] = shown, shown
	var f Attachment
	version := 0
	if rt, ok := r.st.(*Runtime); ok {
		p := rt.bound[n.Key].ext.(*Viewer)
		f = p.current()
		version = p.version
	}
	id := r.id(n)
	from, _ := n.attrs["from"]
	r.partBox(n, "sf-viewer", id, f.Name, opt("data-sf-viewer-from", from.Raw), a("data-sf-viewer", n.Key))
	if f.Name == "" {
		r.tag("div", a("class", "sf-viewer-none"))
		r.esc(r.message("no-files"))
		r.end("div")
		r.end("div")
		return
	}
	url := fmt.Sprintf("file?name=%s&i=%d", n.Key, version)
	typ := inlineType(f.Name)
	image := strings.HasPrefix(typ, "image/")
	r.tag("div", a("class", "sf-viewer-bar"))
	r.tag("span", a("class", "sf-viewer-name"))
	r.esc(f.Name)
	r.end("span")
	r.tag("span", a("class", "sf-file-name"))
	r.esc(byteSize(int(f.size())))
	r.end("span")
	if image {
		r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-image", "full"), a("aria-pressed", "false"))
		r.esc(r.message("full-size"))
		r.end("button")
		r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-image", "turn"))
		r.esc(r.message("turn"))
		r.end("button")
	}
	if typ != "" {
		r.tag("a", a("class", "sf-button"), a("href", url), a("target", "_blank"), a("rel", "noopener"))
		r.icon("open")
		r.esc(r.message("open-file"))
		r.end("a")
	}
	r.tag("a", a("class", "sf-button"), a("href", url), a("download", f.Name))
	r.icon("download")
	r.esc(r.message("download"))
	r.end("a")
	r.end("div")
	sorry := func() {
		r.tag("div", a("class", "sf-viewer-none"))
		r.esc(r.message("no-preview"))
		r.end("div")
	}
	switch {
	case image:
		// Obraz można przewijać klawiaturą, więc pole dostaje kursor.
		r.tag("div", a("class", "sf-viewer-image"), a("tabindex", "0"), a("role", "region"), a("aria-label", f.Name))
		r.tag("div")
		r.tag("img", a("src", url), a("alt", f.Name))
		r.end("div")
		r.end("div")
	case strings.HasPrefix(typ, "text/"):
		r.tag("iframe", a("class", "sf-viewer-page"), a("src", url), a("title", f.Name), a("sandbox", ""))
		r.end("iframe")
	case typ != "":
		// Element object, a nie iframe: przeglądarka, która nie pokazuje PDF, daje treść zastępczą zamiast pobierać plik.
		// navpanes=0: Chrome i Edge nie otwierają bocznego paska stron, który w formularzu zabiera pół miejsca.
		r.tag("object", a("class", "sf-viewer-page"), a("data", url+"#navpanes=0"), a("type", typ), a("aria-label", f.Name))
		sorry()
		r.end("object")
	default:
		sorry()
	}
	r.end("div")
}

// textViewer: ramka z nazwą pliku w krawędzi; treści pliku tekst nie pokazuje.
func textViewer(t *texter, n *Node, w int, c textCtx) block {
	var f Attachment
	if rt, ok := t.st.(*Runtime); ok {
		f = rt.bound[n.Key].ext.(*Viewer).current()
	}
	var out block
	if f.Name == "" {
		out = block{t.cut(t.msg("no-files"), w)}
	} else {
		out = t.frame(wrap(t.msg("no-preview"), w-4), w, f.Name+" ("+byteSize(int(f.size()))+")", false)
	}
	return t.partLabel(n, "caption", w, out)
}
