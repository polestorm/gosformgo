package sform

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"go/token"
	"io"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Form data separate from the template (ADR 0061): a *.sdata.xml file with a <data> element in the namespace
// DataNamespace. The document knows only names and values; the kind of control and the type of value come from the
// form. A value is text, a list of <item>, a record with <field> fields or a list of <row> rows; a tree row keeps
// its children as <row> inside. The file content lies at the end of the document in <content id>, and the value
// points to it with the contentref attribute and gives the size in size (ADR 0061 point 13): the part read by a
// human stays compact.

// DataNamespace is the namespace of a form data document (*.sdata.xml): its root <data> and everything in it.
const DataNamespace = "urn:polestorm:sform:data"

// Error codes of form data documents.
const (
	CodeData        = "sform.data"         // the data document is not well-formed or breaks its own rules
	CodeDataName    = "sform.data-name"    // a value names nothing the form has
	CodeDataValue   = "sform.data-value"   // a value does not fit the type the form gives it
	CodeDataTooDeep = "sform.data-too-big" // the document is larger, or nested deeper, than the limits
)

const (
	maxDataBytes = 8 << 20
	maxDataDepth = 32
)

// Data holds the values of one form: what the user typed and what the program supplies, by name. Which kind
// of control a name is and the type of its value come from the form; see ReadData, Window.Data and
// Window.LoadData.
type Data struct {
	// Form is the name of the form the values belong to; empty when the document does not say.
	Form string
	// At is the moment the values hold for; empty when the document does not say. A preview counts
	// deadlines and shows the calendar from it, so an example looks the same on any day.
	At     time.Time
	Values []DataValue
}

// DataValue is one value. A plain value is Text; a list of plain values is Items; a record (the fields of a
// struct, a chosen record of a lookup) is Fields; a list of records (the rows of a grid, the items of a list) is
// Rows, and a row of a tree holds its children in its own Rows; the content of a file is Bytes. Name is empty for
// a row. Line is the line in the document, 0 for a value made by the program.
type DataValue struct {
	Name   string
	Text   string
	Items  []string
	Fields []DataValue
	Rows   []DataValue
	// Bytes is the content of a file. The document keeps it at its end, in <content id="…">, and the value
	// points to it with contentref and gives its size; the same content is kept once.
	Bytes []byte
	Line  int

	ref  string // contentref before resolving
	size int64
}

// Value returns the value of the given name, or nil; a nil Data has no values.
func (d *Data) Value(name string) *DataValue {
	if d == nil {
		return nil
	}
	for i := range d.Values {
		if d.Values[i].Name == name {
			return &d.Values[i]
		}
	}
	return nil
}

// Field returns the field of the given name, or nil. Names match exactly, as in the data schema.
func (v *DataValue) Field(name string) *DataValue {
	for i := range v.Fields {
		if v.Fields[i].Name == name {
			return &v.Fields[i]
		}
	}
	return nil
}

// ReadData reads a form data document. Problems come as Errors with stable codes and lines.
func ReadData(r io.Reader) (*Data, error) {
	src, err := io.ReadAll(io.LimitReader(r, maxDataBytes+1))
	if err != nil {
		return nil, err
	}
	if len(src) > maxDataBytes {
		return nil, Errors{{Code: CodeDataTooDeep, Line: 1, Message: fmt.Sprintf("the data document is larger than %d bytes", maxDataBytes)}}
	}
	rd := &dataReader{dec: xml.NewDecoder(bytes.NewReader(src)), src: src}
	d := rd.read()
	if len(rd.errs) > 0 {
		return nil, rd.errs
	}
	return d, nil
}

type dataReader struct {
	dec      *xml.Decoder
	src      []byte
	errs     Errors
	contents map[string]*dataContent
	order    []*dataContent
}

func (r *dataReader) line() int { return 1 + bytes.Count(r.src[:r.dec.InputOffset()], []byte("\n")) }

func (r *dataReader) fail(line int, code, format string, args ...any) {
	r.errs = append(r.errs, &Error{Code: code, Line: line, Message: fmt.Sprintf(format, args...)})
}

// dataNode is an element of a data document before it is recognised what it is.
type dataNode struct {
	name     string // element name: data, value, field, row, item
	attrs    map[string]string
	text     strings.Builder
	children []*dataNode
	line     int
}

func (r *dataReader) read() *Data {
	var stack []*dataNode
	var root *dataNode
	for {
		line := r.line()
		tok, err := r.dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			var se *xml.SyntaxError
			if errors.As(err, &se) {
				line = se.Line
			}
			r.fail(line, CodeData, "malformed XML: %v", err)
			return nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(stack) >= maxDataDepth {
				r.fail(line, CodeDataTooDeep, "data is nested deeper than %d levels", maxDataDepth)
				return nil
			}
			if t.Name.Space != DataNamespace {
				r.fail(line, CodeData, "<%s> is not in the namespace %s", t.Name.Local, DataNamespace)
				return nil
			}
			n := &dataNode{name: t.Name.Local, attrs: map[string]string{}, line: line}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || a.Name.Space == "" && a.Name.Local == "xmlns" {
					continue
				}
				if a.Name.Space != "" {
					r.fail(line, CodeData, "<%s> has an unknown attribute %s:%s", n.name, a.Name.Space, a.Name.Local)
					continue
				}
				n.attrs[a.Name.Local] = a.Value
			}
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				top.children = append(top.children, n)
			} else if root == nil {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write(t)
			}
		}
	}
	if root == nil {
		r.fail(1, CodeData, "the document has no <data> element")
		return nil
	}
	if root.name != "data" {
		r.fail(root.line, CodeData, "the root element must be <data>, found <%s>", root.name)
		return nil
	}
	r.attrs(root, "form", "at")
	r.contents = map[string]*dataContent{}
	d := &Data{Form: root.attrs["form"]}
	if at, ok := root.attrs["at"]; ok {
		dv := DataValue{Text: at, Line: root.line}
		if err := decodeData(&dv, reflect.ValueOf(&d.At).Elem(), "the attribute at"); err != nil {
			r.errs = append(r.errs, err.(*Error))
		}
	}
	seen := map[string]bool{}
	r.noText(root)
	for _, ch := range root.children {
		if ch.name == "content" {
			r.content(ch)
			continue
		}
		if ch.name != "value" {
			r.fail(ch.line, CodeData, "<data> holds only <value> and <content>, found <%s>", ch.name)
			continue
		}
		if len(r.contents) > 0 {
			r.fail(ch.line, CodeData, "<value> must stand before every <content>")
		}
		v := r.value(ch, true)
		if seen[v.Name] {
			r.fail(ch.line, CodeData, "the value %q is given twice", v.Name)
		}
		seen[v.Name] = true
		d.Values = append(d.Values, v)
	}
	r.resolve(d.Values)
	for _, c := range r.order {
		if !c.used {
			r.fail(c.line, CodeData, "the content %q is not used by any value", c.id)
		}
	}
	return d
}

// dataContent is the content of a file from <content id> at the end of the document.
type dataContent struct {
	id    string
	bytes []byte
	line  int
	used  bool
}

func (r *dataReader) content(n *dataNode) {
	r.attrs(n, "id")
	id := n.attrs["id"]
	switch {
	case id == "":
		r.fail(n.line, CodeData, "<content> needs an id")
		return
	case r.contents[id] != nil:
		r.fail(n.line, CodeData, "the content %q is given twice", id)
		return
	case len(n.children) > 0:
		r.fail(n.line, CodeData, "<content> holds only base64 text")
		return
	}
	b, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(n.text.String()), ""))
	if err != nil {
		r.fail(n.line, CodeDataValue, "the content %q is not base64: %v", id, err)
	}
	c := &dataContent{id: id, bytes: b, line: n.line, used: err != nil}
	r.contents[id] = c
	r.order = append(r.order, c)
}

// resolve puts the content of files into the values that point to it.
func (r *dataReader) resolve(vs []DataValue) {
	for i := range vs {
		v := &vs[i]
		if v.ref != "" {
			c := r.contents[v.ref]
			switch {
			case c == nil:
				r.fail(v.Line, CodeData, "the content %q is not in the document", v.ref)
			case int64(len(c.bytes)) != v.size:
				r.fail(v.Line, CodeDataValue, "the size says %d bytes, the content %q has %d", v.size, v.ref, len(c.bytes))
			default:
				v.Bytes = append([]byte{}, c.bytes...)
			}
			if c != nil {
				c.used = true
			}
			v.ref, v.size = "", 0
		}
		r.resolve(v.Fields)
		r.resolve(v.Rows)
	}
}

func (r *dataReader) attrs(n *dataNode, allowed ...string) {
	for name := range n.attrs {
		if !slices.Contains(allowed, name) {
			r.fail(n.line, CodeData, "<%s> has an unknown attribute %s", n.name, name)
		}
	}
}

func (r *dataReader) noText(n *dataNode) {
	if strings.TrimSpace(n.text.String()) != "" {
		r.fail(n.line, CodeData, "<%s> holds text where only elements may stand", n.name)
	}
}

// value reads <value>, <field> or <row>: text or children of one kind.
func (r *dataReader) value(n *dataNode, named bool) DataValue {
	v := DataValue{Line: n.line}
	if named {
		r.attrs(n, "name", "contentref", "size")
		name, ok := n.attrs["name"]
		if !ok || name == "" {
			r.fail(n.line, CodeData, "<%s> needs a name", n.name)
		}
		v.Name = name
	} else {
		r.attrs(n)
	}
	ref, hasRef := n.attrs["contentref"]
	size, hasSize := n.attrs["size"]
	switch {
	case hasRef != hasSize:
		r.fail(n.line, CodeData, "<%s> gives contentref and size together", n.name)
	case hasRef:
		got, err := strconv.ParseInt(size, 10, 64)
		if err != nil || got < 0 {
			r.fail(n.line, CodeData, "<%s> has a size that is not a byte count: %q", n.name, size)
		}
		if ref == "" {
			r.fail(n.line, CodeData, "<%s> has an empty contentref", n.name)
		}
		if len(n.children) > 0 || strings.TrimSpace(n.text.String()) != "" {
			r.fail(n.line, CodeData, "<%s> with contentref holds nothing; the content is in <content>", n.name)
		}
		v.ref, v.size = ref, got
		return v
	}
	if len(n.children) == 0 {
		v.Text = n.text.String()
		return v
	}
	r.noText(n)
	kind := n.children[0].name
	seen := map[string]bool{}
	for _, ch := range n.children {
		if ch.name != kind {
			r.fail(ch.line, CodeData, "<%s> holds either <field>, <row> or <item> elements, not a mix", n.name)
			return v
		}
		switch kind {
		case "item":
			r.attrs(ch)
			if len(ch.children) > 0 {
				r.fail(ch.line, CodeData, "<item> holds only text")
			}
			v.Items = append(v.Items, ch.text.String())
		case "field":
			v.Fields = append(v.Fields, r.field(ch, seen))
		case "row":
			v.Rows = append(v.Rows, r.rowOf(ch))
		default:
			r.fail(ch.line, CodeData, "<%s> holds <field>, <row> or <item>, found <%s>", n.name, ch.name)
			return v
		}
	}
	return v
}

// field reads a field of a compound value or of a row; a name repeated in the same place is an error.
func (r *dataReader) field(n *dataNode, seen map[string]bool) DataValue {
	f := r.value(n, true)
	if seen[f.Name] {
		r.fail(n.line, CodeData, "the field %q is given twice", f.Name)
	}
	seen[f.Name] = true
	return f
}

// rowOf reads a row: the fields and, in a tree, the child rows after the fields.
func (r *dataReader) rowOf(n *dataNode) DataValue {
	r.attrs(n)
	r.noText(n)
	v := DataValue{Line: n.line}
	seen := map[string]bool{}
	for _, ch := range n.children {
		switch ch.name {
		case "field":
			v.Fields = append(v.Fields, r.field(ch, seen))
		case "row":
			v.Rows = append(v.Rows, r.rowOf(ch))
		default:
			r.fail(ch.line, CodeData, "<row> holds <field> and <row>, found <%s>", ch.name)
		}
	}
	return v
}

// WriteTo writes the document in a fixed layout: the same values give the same bytes.
func (d *Data) WriteTo(w io.Writer) (int64, error) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<data xmlns="` + DataNamespace + `"`)
	if d.Form != "" {
		b.WriteString(` form="` + escapeData(d.Form) + `"`)
	}
	if at, _ := dataText(reflect.ValueOf(d.At)); at != "" {
		b.WriteString(` at="` + at + `"`)
	}
	if len(d.Values) == 0 {
		b.WriteString("/>\n")
	} else {
		b.WriteString(">\n")
		dw := &dataWriter{b: &b, ids: map[string]string{}}
		for _, v := range d.Values {
			dw.value("value", v, 1)
		}
		for i, c := range dw.contents {
			// 76 characters per line, as in mail (RFC 2045); spaces are skipped when reading.
			fmt.Fprintf(&b, "  <content id=\"c%d\">\n", i+1)
			s := base64.StdEncoding.EncodeToString(c)
			for len(s) > 76 {
				b.WriteString("    " + s[:76] + "\n")
				s = s[76:]
			}
			b.WriteString("    " + s + "\n  </content>\n")
		}
		b.WriteString("</data>\n")
	}
	n, err := io.WriteString(w, b.String())
	return int64(n), err
}

// escapeData writes text in XML; a line end stays a plain line end, so that a longer text can be read in the file.
// Invalid XML characters are replaced with U+FFFD, like encoding/xml.
func escapeData(s string) string {
	var b bytes.Buffer
	for _, line := range strings.SplitAfter(s, "\n") {
		body, nl := strings.CutSuffix(line, "\n")
		xml.EscapeText(&b, []byte(body))
		if nl {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// dataWriter writes the values and collects the file contents at the end of the document: numbers c1, c2… in the
// order of first use, the same content once.
type dataWriter struct {
	b        *strings.Builder
	ids      map[string]string
	contents [][]byte
}

// ref is the attributes of a reference to a file content.
func (w *dataWriter) ref(content []byte) string {
	id, ok := w.ids[string(content)]
	if !ok {
		w.contents = append(w.contents, content)
		id = "c" + strconv.Itoa(len(w.contents))
		w.ids[string(content)] = id
	}
	return ` contentref="` + id + `" size="` + strconv.Itoa(len(content)) + `"`
}

func (w *dataWriter) value(tag string, v DataValue, depth int) {
	b := w.b
	indent := strings.Repeat("  ", depth)
	b.WriteString(indent + "<" + tag)
	if tag != "row" {
		b.WriteString(` name="` + escapeData(v.Name) + `"`)
	}
	switch {
	case v.Bytes != nil:
		b.WriteString(w.ref(v.Bytes) + "/>\n")
	case len(v.Items) > 0:
		b.WriteString(">\n")
		for _, it := range v.Items {
			b.WriteString(indent + "  <item>" + escapeData(it) + "</item>\n")
		}
		b.WriteString(indent + "</" + tag + ">\n")
	case len(v.Fields) > 0 || len(v.Rows) > 0:
		// A row with simple fields only fits in one line of the file.
		flat := tag == "row" && len(v.Rows) == 0
		for _, f := range v.Fields {
			flat = flat && len(f.Fields) == 0 && len(f.Rows) == 0 && len(f.Items) == 0 && !strings.Contains(f.Text, "\n")
		}
		if flat {
			b.WriteString(">")
			for _, f := range v.Fields {
				if f.Bytes != nil {
					b.WriteString(`<field name="` + escapeData(f.Name) + `"` + w.ref(f.Bytes) + "/>")
					continue
				}
				b.WriteString(`<field name="` + escapeData(f.Name) + `">` + escapeData(f.Text) + "</field>")
			}
			b.WriteString("</row>\n")
			return
		}
		b.WriteString(">\n")
		for _, f := range v.Fields {
			w.value("field", f, depth+1)
		}
		for _, r := range v.Rows {
			w.value("row", r, depth+1)
		}
		b.WriteString(indent + "</" + tag + ">\n")
	case v.Text == "":
		b.WriteString("/>\n")
	default:
		b.WriteString(">" + escapeData(v.Text) + "</" + tag + ">\n")
	}
}

// Converting Go values to the written form and back. Record fields match by name or by the sform tag (date,
// until); service fields with an underscore at the end (row key, parent) do not go into the written form.

var byteSliceType = reflect.TypeFor[[]byte]()

// dataName is the name of a struct field in the written form: a library field is written in lower case like an
// attribute, a field of a program or file record as it is named; a service field by the name of its tag or not at
// all.
func dataName(t reflect.Type, f reflect.StructField) (string, bool) {
	if !f.IsExported() || f.Anonymous || f.Type.Kind() == reflect.Func || f.Type.Kind() == reflect.Chan {
		return "", false
	}
	if strings.HasSuffix(f.Name, "_") {
		switch tag := f.Tag.Get("sform"); tag {
		case "date", "until":
			return tag, true
		}
		return "", false
	}
	if t.PkgPath() == reflect.TypeFor[Data]().PkgPath() && token.IsExported(t.Name()) {
		return strings.ToLower(f.Name[:1]) + f.Name[1:], true
	}
	return f.Name, true
}

// encodeData writes a Go value; false when it is empty.
func encodeData(v reflect.Value) (DataValue, bool) {
	switch {
	case v.Kind() == reflect.Pointer:
		if v.IsNil() {
			return DataValue{}, false
		}
		return encodeData(v.Elem())
	case v.Kind() == reflect.Interface:
		return DataValue{}, false
	case v.Type() == byteSliceType:
		if v.Len() == 0 {
			return DataValue{}, false
		}
		return DataValue{Bytes: slices.Clone(v.Bytes())}, true
	}
	if s, ok := dataText(v); ok {
		return DataValue{Text: s}, s != ""
	}
	switch v.Kind() {
	case reflect.Slice:
		if v.Len() == 0 {
			return DataValue{}, false
		}
		if v.Type().Elem().Kind() == reflect.String {
			out := DataValue{}
			for i := range v.Len() {
				out.Items = append(out.Items, v.Index(i).String())
			}
			return out, true
		}
		out := DataValue{}
		for i := range v.Len() {
			row, _ := encodeData(v.Index(i))
			row.Text, row.Items = "", nil
			out.Rows = append(out.Rows, row)
		}
		return out, true
	case reflect.Struct:
		out := DataValue{}
		t := v.Type()
		for i := range t.NumField() {
			name, ok := dataName(t, t.Field(i))
			if !ok {
				continue
			}
			if f, ok := encodeData(v.Field(i)); ok {
				f.Name = name
				out.Fields = append(out.Fields, f)
			}
		}
		return out, len(out.Fields) > 0
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String || v.Len() == 0 {
			return DataValue{}, false
		}
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		out := DataValue{}
		for _, k := range keys {
			if f, ok := encodeData(v.MapIndex(k)); ok {
				f.Name = k.String()
				out.Fields = append(out.Fields, f)
			}
		}
		return out, len(out.Fields) > 0
	}
	return DataValue{}, false
}

// dataText writes a simple value: text, yes/no, a number, Decimal, a date.
func dataText(v reflect.Value) (string, bool) {
	switch {
	case v.Type() == decimalType:
		return v.Interface().(Decimal).String(), true
	case v.Type() == timeType:
		t := v.Interface().(time.Time)
		switch {
		case t.IsZero():
			return "", true
		case t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0:
			return t.Format("2006-01-02"), true
		case t.Second() == 0:
			return t.Format("2006-01-02T15:04"), true
		}
		return t.Format("2006-01-02T15:04:05"), true
	}
	switch v.Kind() {
	case reflect.String:
		return v.String(), true
	case reflect.Bool:
		if v.Bool() {
			return "true", true
		}
		return "", true // false is an empty value
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() == 0 {
			return "", true
		}
		return strconv.FormatInt(v.Int(), 10), true
	}
	return "", false
}

// plainDecimal: a number written in digits with a point, without spaces and commas (ADR 0061 point 4).
func plainDecimal(s string) bool {
	s = strings.TrimPrefix(s, "-")
	whole, frac, dot := strings.Cut(s, ".")
	digits := func(p string) bool {
		return p != "" && strings.Trim(p, "0123456789") == ""
	}
	return digits(whole) && (!dot || digits(frac))
}

// decodeData puts the written form into a Go value.
func decodeData(dv *DataValue, v reflect.Value, what string) error {
	bad := func(format string, args ...any) error {
		return &Error{Code: CodeDataValue, Line: dv.Line, Message: what + ": " + fmt.Sprintf(format, args...)}
	}
	if v.Kind() == reflect.Pointer {
		p := reflect.New(v.Type().Elem())
		if err := decodeData(dv, p.Elem(), what); err != nil {
			return err
		}
		v.Set(p)
		return nil
	}
	plain := len(dv.Items) == 0 && len(dv.Fields) == 0 && len(dv.Rows) == 0
	if dv.Bytes != nil && v.Type() != byteSliceType {
		return bad("the content of a file fits only a file")
	}
	switch {
	case v.Type() == byteSliceType:
		if !plain || strings.TrimSpace(dv.Text) != "" {
			return bad("expected the content of a file, given with contentref")
		}
		v.SetBytes(dv.Bytes)
		return nil
	case v.Type() == decimalType:
		if !plain {
			return bad("expected a number")
		}
		s := strings.TrimSpace(dv.Text)
		if s == "" {
			v.SetZero()
			return nil
		}
		d, err := ParseDecimal(s)
		if err != nil || !plainDecimal(s) {
			return bad("%q is not a number written with a dot", dv.Text)
		}
		v.Set(reflect.ValueOf(d))
		return nil
	case v.Type() == timeType:
		if !plain {
			return bad("expected a date")
		}
		s := strings.TrimSpace(dv.Text)
		if s == "" {
			v.SetZero()
			return nil
		}
		for _, layout := range []string{"2006-01-02", "2006-01-02T15:04", "2006-01-02T15:04:05"} {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				v.Set(reflect.ValueOf(t))
				return nil
			}
		}
		return bad("%q is not a date in ISO 8601 (2006-01-02, 2006-01-02T15:04)", dv.Text)
	}
	switch v.Kind() {
	case reflect.String:
		if !plain {
			return bad("expected text")
		}
		v.SetString(dv.Text)
	case reflect.Bool:
		switch strings.TrimSpace(dv.Text) {
		case "true":
			v.SetBool(true)
		case "false", "":
			v.SetBool(false)
		default:
			return bad("%q is neither true nor false", dv.Text)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		s := strings.TrimSpace(dv.Text)
		if s == "" {
			v.SetInt(0)
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || v.OverflowInt(n) {
			return bad("%q is not a whole number", dv.Text)
		}
		v.SetInt(n)
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.String {
			if len(dv.Fields) > 0 || len(dv.Rows) > 0 {
				return bad("expected a list of <item>")
			}
			v.Set(reflect.ValueOf(slices.Clone(dv.Items)).Convert(v.Type()))
			return nil
		}
		if len(dv.Items) > 0 || len(dv.Fields) > 0 || strings.TrimSpace(dv.Text) != "" {
			return bad("expected a list of <row>")
		}
		out := reflect.MakeSlice(v.Type(), len(dv.Rows), len(dv.Rows))
		for i := range dv.Rows {
			if err := decodeData(&dv.Rows[i], out.Index(i), fmt.Sprintf("%s, row %d", what, i+1)); err != nil {
				return err
			}
		}
		v.Set(out)
	case reflect.Struct:
		if len(dv.Items) > 0 || strings.TrimSpace(dv.Text) != "" {
			return bad("expected <field> elements")
		}
		return decodeFields(dv, v, what)
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String || len(dv.Items) > 0 || len(dv.Rows) > 0 || strings.TrimSpace(dv.Text) != "" {
			return bad("expected <field> elements")
		}
		m := reflect.MakeMapWithSize(v.Type(), len(dv.Fields))
		for i := range dv.Fields {
			e := reflect.New(v.Type().Elem()).Elem()
			if err := decodeData(&dv.Fields[i], e, what+", "+dv.Fields[i].Name); err != nil {
				return err
			}
			m.SetMapIndex(reflect.ValueOf(dv.Fields[i].Name).Convert(v.Type().Key()), e)
		}
		v.Set(m)
	default:
		return bad("a value of this kind cannot be written in data")
	}
	return nil
}

// decodeFields puts the fields of a record into a struct; a field the struct does not have is an error.
func decodeFields(dv *DataValue, v reflect.Value, what string) error {
	t := v.Type()
	for i := range dv.Fields {
		f := &dv.Fields[i]
		at := fieldIndex(t, f.Name)
		if at < 0 {
			return &Error{Code: CodeDataName, Line: f.Line, Message: fmt.Sprintf("%s has no field %q", what, f.Name)}
		}
		if err := decodeData(f, v.Field(at), what+", "+f.Name); err != nil {
			return err
		}
	}
	return nil
}

// fieldIndex looks up a field by name in the written form, exactly as Window.Data writes it and the data schema
// describes it (ADR 0061 point 15, Michał 2026-12-22); a different case or the name of a Go field is an error.
func fieldIndex(t reflect.Type, name string) int {
	for i := range t.NumField() {
		if got, ok := dataName(t, t.Field(i)); ok && got == name {
			return i
		}
	}
	return -1
}
