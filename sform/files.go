package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Element <files>: lista załączników. Użytkownik dokłada pliki (kilka naraz), otwiera je i usuwa.

//go:embed assets/files.css
var filesCSS string

//go:embed assets/files.js
var filesJS string

// Attachment is one file of <files>. A file the user has just added has its content in Data. A program that
// shows files kept elsewhere sets Name, Size and Load instead, and the content is read only when the user
// opens the file.
type Attachment struct {
	Name string // base name, without a path
	Data []byte
	Size int64 // shown when Data is nil
	Load func() ([]byte, error)
}

func (f Attachment) size() int64 {
	if f.Data != nil {
		return int64(len(f.Data))
	}
	return f.Size
}

// Files is the program side of <files>: a list of attachments. Nothing is written to disk by the library.
type Files struct {
	Items []Attachment
	Control

	ownError string
}

func init() {
	base := attrs(valueControl, map[string]attrSpec{"accept": textLit}, confirmDeleteAttrs)
	delete(base, "update")
	delete(base, "required") // przeglądarka nie zna listy, a program sam wie, ilu plików potrzebuje
	register("files", &element{
		doc: "A list of attached files: the user adds several at once, opens them and removes them.",
		docs: map[string]string{
			"accept":        "The file extensions the list takes, without dots and separated by commas, such as pdf,png.",
			"confirmdelete": "A question the user must accept before a file is removed.",
		},
		attrs: base,
		flow:  true, control: true, leaf: true, noCell: true,
		check:  checkAccept,
		goType: reflect.TypeFor[Files](),
		bind:   func(field any) *binding { p := field.(*Files); return &binding{ctl: &p.Control, ext: p} },
		upload: uploadToFiles,
		said: func(_ *Runtime, _ *Node, b *binding) (SnapshotField, bool) {
			return saidFiles(b.ext.(*Files).Items), true
		},
		preview: func(p *previewer, n *Node) any {
			return &Files{Items: sampleFiles()}
		},
		event:    filesEvent,
		download: func(b *binding, i int) (Attachment, bool) { return b.ext.(*Files).at(i) },
		input:    inputFiles, drawTextInput: textFiles,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   filesCSS, js: filesJS,
	})
}

// saidFiles to nazwy i rozmiary plików. Treści nie porównujemy: program może ją trzymać gdzie indziej.
func saidFiles(files []Attachment) SnapshotField {
	var values, texts []string
	for _, f := range files {
		if f.Name != "" {
			values = append(values, fmt.Sprintf("%q %d", f.Name, f.size()))
			texts = append(texts, f.Name+" ("+byteSize(int(f.size()))+")")
		}
	}
	return SnapshotField{strings.Join(values, "\n"), strings.Join(texts, "\n")}
}

func (f *Files) at(i int) (Attachment, bool) {
	if i < 0 || i >= len(f.Items) {
		return Attachment{}, false
	}
	return f.Items[i], true
}

// refuse dopisuje powód odmowy; przy kilku plikach naraz zostają wszystkie powody.
func (f *Files) refuse(message string) {
	if f.Error == f.ownError && f.ownError != "" {
		message = f.ownError + "; " + message
	}
	f.ownError, f.Error = message, message
}

func (f *Files) forgive() {
	if f.Error == f.ownError {
		f.Error = ""
	}
	f.ownError = ""
}

func uploadToFiles(b *binding, n *Node, name string, data []byte, loc locale) bool {
	p := b.ext.(*Files)
	if problem := wrongType(n, name, loc); problem != "" {
		p.refuse(name + ": " + problem)
		return false
	}
	p.Items = append(p.Items, Attachment{Name: name, Data: data})
	return true
}

// filesEvent: pick: zaczyna nowy wybór (stare komunikaty znikają), remove:<numer>:<nazwa> usuwa plik. Nazwa
// chroni przed usunięciem innego pliku, gdy program zmienił listę, zanim strona się o tym dowiedziała.
func filesEvent(rt *Runtime, n *Node, b *binding, arg string) {
	p := b.ext.(*Files)
	verb, rest, _ := strings.Cut(arg, ":")
	p.forgive()
	if verb != "remove" {
		return
	}
	number, name, _ := strings.Cut(rest, ":")
	i, err := strconv.Atoi(number)
	if f, ok := p.at(i); err != nil || !ok || f.Name != name || !rt.confirmedAbout(n, "confirmdelete", f.Name) {
		return
	}
	p.Items = append(p.Items[:i:i], p.Items[i+1:]...)
	if h, ok := n.attrs["onchange"]; ok {
		rt.method(h.Raw).Call(nil)
	}
}

func inputFiles(r *renderer, ct control) {
	n := ct.n
	loc := r.st.loc()
	var items []Attachment
	if rt, ok := r.st.(*Runtime); ok {
		items = rt.bound[n.Key].ext.(*Files).Items
	}
	usable := ct.enabled && !ct.readonly
	r.snap.clickable[n.Key] = usable
	r.tag("div", a("class", "sf-files"), a("id", ct.id), a("role", "group"), opt("aria-label", ct.aria),
		when(ct.aria == "", a("aria-labelledby", ct.id+"-label")), opt("aria-describedby", ct.describedBy()))
	if len(items) > 0 {
		r.b.WriteString("<ul>\n")
		for i, f := range items {
			r.b.WriteString("<li>")
			r.tag("a", a("href", fmt.Sprintf("file?name=%s&i=%d", n.Key, i)), a("target", "_blank"), a("rel", "noopener"))
			r.esc(f.Name)
			r.b.WriteString("</a> ")
			r.tag("span", a("class", "sf-file-name"))
			r.esc(byteSize(int(f.size())))
			r.b.WriteString("</span>")
			if usable {
				r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-unfile", n.Key), a("data-sf-at", fmt.Sprintf("%d:%s", i, f.Name)),
					a("aria-label", loc.msg("delete-row")+": "+f.Name))
				r.icon("delete") // przyciski kontrolek mają ikony czynności jak type= (ADR 0041 pkt 8)
				r.esc(loc.msg("delete-row"))
				r.b.WriteString("</button>")
			}
			r.b.WriteString("</li>\n")
		}
		r.b.WriteString("</ul>\n")
	} else if !usable {
		r.tag("span", a("class", "sf-file-name"))
		r.esc(loc.msg("no-files"))
		r.b.WriteString("</span>")
	}
	if usable {
		// Pole przeglądarki pokazuje „nie wybrano pliku” także wtedy, gdy lista ma pliki, więc widać tylko napis.
		r.tag("label", a("class", "sf-button sf-add-files"))
		r.icon("upload")
		r.esc(loc.msg("add-files"))
		r.tag("input", a("type", "file"), on("multiple", true), a("id", ct.id+"-add"), when(ct.named, a("data-sf-files", ct.key)),
			opt("accept", acceptList(n)), a("class", "sf-hidden-text"))
		r.b.WriteString("</label>")
	}
	r.end("div")
}

// textFiles: pliki na liście, każdy z rozmiarem, a pod nimi przycisk dodawania.
func textFiles(t *texter, ct control, w int, c textCtx) block {
	var items []Attachment
	if rt, ok := t.st.(*Runtime); ok {
		items = rt.bound[ct.n.Key].ext.(*Files).Items
	}
	usable := ct.enabled && !ct.readonly
	var out block
	for i, f := range items {
		out = append(out, t.g.bullet+" "+t.fitAt(ct.n, strconv.Itoa(i+1), f.Name+" ("+byteSize(int(f.size()))+")", w-cells(t.g.bullet)-1))
	}
	if len(items) == 0 && !usable {
		out = append(out, t.cut(t.msg("no-files"), w))
	}
	if usable {
		out = append(out, t.cut(t.g.button+t.msg("add-files")+t.g.buttonEnd, w))
	}
	return out
}
