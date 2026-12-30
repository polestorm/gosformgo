package sform

import (
	_ "embed"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed assets/file.css
var fileCSS string

//go:embed assets/file.js
var fileJS string

// File is the program side of <file>: the file the user chose. The program gets its name and content as soon
// as it is chosen; nothing is written to disk by the library.
type File struct {
	Name string // base name of the chosen file, without a path; empty when none
	Data []byte
	Control

	ownError string
}

// Clear forgets the chosen file.
func (f *File) Clear() { f.Name, f.Data = "", nil }

// Empty reports whether no file is chosen.
func (f *File) Empty() bool { return f.Name == "" && len(f.Data) == 0 }

var extensionsRe = regexp.MustCompile(`^[a-z0-9]+(,[a-z0-9]+)*$`)

func init() {
	base := attrs(valueControl, map[string]attrSpec{"accept": textLit})
	delete(base, "update") // the file always goes to the program right after it is chosen
	register("file", &element{
		category: "fields",
		doc:      "A field for choosing one file.",
		docs: map[string]string{
			"accept": "The file extensions the field takes, without dots and separated by commas, such as pdf,png.",
		},
		attrs: base,
		flow:  true, control: true, leaf: true, noCell: true,
		check:  checkAccept,
		goType: reflect.TypeFor[File](),
		bind:   bindExt[File],
		upload: uploadFile,
		said: func(_ *Runtime, _ *Node, b *binding) (SnapshotField, bool) {
			f := b.ext.(*File)
			return saidFiles([]Attachment{{Name: f.Name, Data: f.Data}}), true
		},
		empty: func(b *binding) bool { return b.ext.(*File).Empty() },
		getValue: func(b *binding) any {
			if f := b.ext.(*File); !f.Empty() {
				return Attachment{Name: f.Name, Data: f.Data}
			}
			return nil
		},
		setValue: func(b *binding, n *Node, value any) error {
			f, err := attachmentValue(n, value)
			if err == nil && f.Data == nil && f.Load != nil { // the field holds only the bytes
				f.Data, err = f.Load()
			}
			if err == nil {
				p := b.ext.(*File)
				p.Name, p.Data = f.Name, f.Data
			}
			return err
		},
		input: inputFile, drawTextInput: textFile,
		css: fileCSS, js: fileJS,
	})
}

// attachmentValue reads a file from the program (Window.Set): Attachment or nil, that is no file. Of the name only
// the base name stays, without a path.
func attachmentValue(n *Node, value any) (Attachment, error) {
	switch f := value.(type) {
	case nil:
		return Attachment{}, nil
	case Attachment:
		f.Name = f.Name[strings.LastIndexAny(f.Name, `/\`)+1:]
		return f, nil
	}
	return Attachment{}, &Error{Code: CodeBadValue, Message: fmt.Sprintf("value of %s: a %T, want a sform.Attachment or nil", n.Key, value)}
}

// uploadFile accepts a file. The list of extensions from the form file is checked by the program, not only by the
// choice window.
func uploadFile(b *binding, n *Node, name string, data []byte, loc locale) bool {
	p := b.ext.(*File)
	if p.ownError != "" && p.Error == p.ownError {
		p.Error = ""
	}
	p.ownError = ""
	if p.ownError = wrongType(n, name, loc); p.ownError != "" {
		p.Error = p.ownError
		return false
	}
	p.Name, p.Data = name, data
	return true
}

func checkAccept(p *parser, n *Node) {
	if v, ok := n.attrs["accept"]; ok && !extensionsRe.MatchString(v.Raw) {
		p.fail(n.Line, CodeBadValue, "accept=%q: expected file extensions separated by commas, such as \"pdf,xml\"", v.Raw)
	}
}

// acceptList is the list of extensions in the notation of the file choice window.
func acceptList(n *Node) string {
	if v := n.attrs["accept"].Raw; v != "" {
		return "." + strings.ReplaceAll(v, ",", ",.")
	}
	return ""
}

// wrongType says why a file with such a name does not fit the list of extensions; an empty text: it fits.
func wrongType(n *Node, name string, loc locale) string {
	v, ok := n.attrs["accept"]
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	if !ok || slices.Contains(strings.Split(v.Raw, ","), ext) {
		return ""
	}
	return loc.msg("bad-file-type") + strings.ReplaceAll(v.Raw, ",", ", ")
}

func inputFile(r *renderer, ct control) {
	n := ct.n
	r.tag("span", a("class", "sf-file"))
	// A file field does not carry a value like other controls: the content goes separately, together with the change
	// event.
	r.tag("input", a("type", "file"), a("id", ct.id), when(ct.named, a("data-sf-file", ct.key)),
		opt("accept", acceptList(n)), opt("aria-label", ct.aria), on("disabled", !ct.enabled || ct.readonly),
		when(ct.err != "", a("aria-invalid", "true")), when(ct.err != "", a("aria-describedby", ct.id+"-err")))
	if f, ok := r.st.(fileState); ok {
		if name, size := f.file(n); name != "" {
			r.tag("span", a("class", "sf-file-name"))
			r.esc(name + " (" + byteSize(size) + ")")
			r.b.WriteString("</span>")
		}
	}
	r.end("span")
}

// fileState is the question about a file the program already has; a preview without a program does not know it.
type fileState interface {
	file(n *Node) (name string, size int)
}

func (rt *Runtime) file(n *Node) (string, int) {
	if b := rt.bound[n.Key]; b != nil {
		if p, ok := b.ext.(*File); ok {
			return p.Name, len(p.Data)
		}
	}
	return "", 0
}

func byteSize(n int) string {
	switch {
	case n < 1024:
		return strconv.Itoa(n) + " B"
	case n < 1<<20:
		return strconv.Itoa((n+512)>>10) + " kB"
	}
	return strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) + " MB"
}

// textFile: the name of the chosen file in the field and the choice button; without the possibility of change the
// name alone.
func textFile(t *texter, ct control, w int, c textCtx) block {
	shown := ""
	if f, ok := t.st.(fileState); ok {
		if name, size := f.file(ct.n); name != "" {
			shown = name + " (" + byteSize(size) + ")"
		}
	}
	if !ct.enabled || ct.readonly {
		if shown == "" {
			shown = t.msg("no-files")
		}
		return block{t.fit(ct.n, shown, w)}
	}
	button := t.g.button + t.msg("choose-file") + t.g.buttonEnd
	room := w - cells(button) - 1
	if room < chars(4) {
		return block{t.cut(button, w)}
	}
	return block{t.box(ct, shown, min(room, chars(14)), false, "") + " " + button}
}
