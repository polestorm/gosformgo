package sform

import (
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
)

// The data schema of one form (ADR 0061 points 5 and 15): XSD 1.1, in which <value> gets a type by name
// (xs:alternative with a test on @name), and the fields of records the same way by their names. The types follow
// from the Go fields of the controls just like the writing in data_window.go, so the schema and Window.Data say
// the same.

// DataSchema writes the XML Schema 1.1 of the data documents of the form: every value, and every field of a
// record or a row, gets the type of its name, and a name the form does not have is an error. Names match
// exactly, while ReadData also takes a field whose name differs only in case.
func DataSchema(w io.Writer, form *Form) error {
	rt, err := Preview{}.Run(form)
	if err != nil {
		return err
	}
	g := &dataSchema{seen: map[string]string{}}
	var alts strings.Builder
	alt := func(name, typ string) {
		fmt.Fprintf(&alts, "        <xs:alternative test=\"@name = %s\" type=\"d:%s\"/>\n", xpathString(name), typ)
	}
	c := form.Contract
	for _, f := range c.Fields {
		ctl := rt.value.Elem().FieldByName(f.Name)
		if !ctl.IsValid() || !ctl.CanAddr() {
			continue
		}
		if typ := g.control(ctl, form.byKey[f.Name]); typ != "" {
			alt(f.Name, typ)
		}
	}
	for _, s := range c.Values {
		kind := map[string]string{"bool": "bool", "date": "moment", "number": "decimal"}[s.Type]
		if kind == "" {
			kind = "text"
		}
		alt(s.Name, g.simple(kind, nil))
	}
	for _, s := range c.Sources {
		alt(s, g.typeOf(reflect.TypeFor[[]Item](), nil))
	}
	target := rt.value.Elem()
	for _, f := range c.Finders {
		if name := finderData(f); name != "" {
			if rec := recordType(target, f); rec != nil {
				alt(name, g.typeOf(reflect.SliceOf(rec), nil))
			}
		}
	}
	fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<!-- The data documents of the form %s (ADR 0061). Made by sform; do not edit. -->
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:vc="http://www.w3.org/2007/XMLSchema-versioning"
    xmlns:d="%s" targetNamespace="%s" elementFormDefault="qualified" vc:minVersion="1.1">
  <xs:element name="data">
    <xs:complexType>
      <xs:sequence>
        <xs:element name="value" minOccurs="0" maxOccurs="unbounded">
%s        <xs:alternative type="xs:error"/>
        </xs:element>
        <xs:element name="content" minOccurs="0" maxOccurs="unbounded">
          <xs:complexType><xs:simpleContent><xs:extension base="xs:base64Binary"><xs:attribute name="id" type="xs:string" use="required"/></xs:extension></xs:simpleContent></xs:complexType>
        </xs:element>
      </xs:sequence>
      <xs:attribute name="form" type="xs:string" fixed="%s"/>
      <xs:attribute name="at" type="d:moment"/>
    </xs:complexType>
    <xs:unique name="value-names">
      <xs:selector xpath="d:value"/>
      <xs:field xpath="@name"/>
    </xs:unique>
    <xs:key name="contents">
      <xs:selector xpath="d:content"/>
      <xs:field xpath="@id"/>
    </xs:key>
    <xs:keyref name="content-refs" refer="d:contents">
      <xs:selector xpath=".//d:value|.//d:field"/>
      <xs:field xpath="@contentref"/>
    </xs:keyref>
  </xs:element>
  <xs:simpleType name="text"><xs:restriction base="xs:string"/></xs:simpleType>
  <xs:simpleType name="bool"><xs:restriction base="xs:string"><xs:pattern value="(true|false)?"/></xs:restriction></xs:simpleType>
  <xs:simpleType name="integer"><xs:restriction base="xs:string"><xs:pattern value="(-?[0-9]+)?"/></xs:restriction></xs:simpleType>
  <xs:simpleType name="decimal"><xs:restriction base="xs:string"><xs:pattern value="(-?[0-9]+(\.[0-9]+)?)?"/></xs:restriction></xs:simpleType>
  <xs:simpleType name="moment"><xs:restriction base="xs:string"><xs:pattern value="([0-9]{4}-[0-9]{2}-[0-9]{2}(T[0-9]{2}:[0-9]{2}(:[0-9]{2})?)?)?"/></xs:restriction></xs:simpleType>
  <xs:complexType name="binary">
    <xs:attribute name="name" type="xs:string"/>
    <xs:attribute name="contentref" type="xs:string"/>
    <xs:attribute name="size" type="xs:nonNegativeInteger"/>
    <xs:assert test="exists(@contentref) = exists(@size)"/>
  </xs:complexType>
%s</xs:schema>
`, escapeData(c.FormName), DataNamespace, DataNamespace, alts.String(), escapeAttr(c.FormName), g.types.String())
	return nil
}

func escapeAttr(s string) string { return strings.ReplaceAll(escapeData(s), `"`, "&quot;") }

// xpathString writes text as an XPath literal in an attribute; an apostrophe in a name requires concat.
func xpathString(s string) string {
	if !strings.Contains(s, "'") {
		return "'" + escapeAttr(s) + "'"
	}
	parts := strings.Split(s, "'")
	for i, p := range parts {
		parts[i] = "'" + escapeAttr(p) + "'"
	}
	return "concat(" + strings.Join(parts, `, &quot;'&quot;, `) + ")"
}

type dataSchema struct {
	types strings.Builder
	seen  map[string]string // type description → name
	n     int
}

// intern gives the name of the type with description key: one written earlier or a new one (fresh), which the
// caller adds to the schema. The name comes before the description, so a type can refer to itself (a tree row).
func (g *dataSchema) intern(key string) (name string, fresh bool) {
	if name, ok := g.seen[key]; ok {
		return name, false
	}
	g.n++
	name = fmt.Sprintf("t%d", g.n)
	g.seen[key] = name
	return name, true
}

// named adds a complex type with a name attribute (required when named) or returns the one already written with
// this description.
func (g *dataSchema) named(key, body string) string {
	name, fresh := g.intern(key)
	if !fresh {
		return name
	}
	fmt.Fprintf(&g.types, "  <xs:complexType name=\"%s\"%s\n  </xs:complexType>\n", name, body)
	return name
}

// simple is a simple value with a name attribute; enum restricts it to the values of the items from the file.
func (g *dataSchema) simple(kind string, enum []string) string {
	key := "simple " + kind + " " + strings.Join(enum, "\x00")
	if len(enum) == 0 {
		return g.named(key, fmt.Sprintf(">\n    <xs:simpleContent><xs:extension base=\"d:%s\"><xs:attribute name=\"name\" type=\"xs:string\"/></xs:extension></xs:simpleContent>", kind))
	}
	var b strings.Builder
	b.WriteString(">\n    <xs:simpleContent><xs:restriction base=\"d:" + g.simple(kind, nil) + "\">")
	for _, v := range append([]string{""}, enum...) {
		b.WriteString(`<xs:enumeration value="` + escapeAttr(v) + `"/>`)
	}
	b.WriteString("</xs:restriction></xs:simpleContent>")
	return g.named(key, b.String())
}

// simpleKind is the kind of simple value of a Go type, or empty.
func simpleKind(t reflect.Type) string {
	switch {
	case t == decimalType:
		return "decimal"
	case t == timeType:
		return "moment"
	case t == byteSliceType:
		return "binary"
	}
	switch t.Kind() {
	case reflect.String:
		return "text"
	case reflect.Bool:
		return "bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	}
	return ""
}

// control is the type of a control's value, like controlData.
func (g *dataSchema) control(ctl reflect.Value, n *Node) string {
	switch b := ctl.Addr().Interface().(type) {
	case lookupBinding:
		return g.typeOf(b.rowType(), nil)
	case treeBinding:
		rec := b.rowsValue().Type().Elem()
		return g.rows(rec, b.state().parent)
	case rowsHolder:
		if n.attrs["columns"].Raw == "program" {
			return g.givenRows()
		}
		return g.typeOf(b.rowsValue().Type(), nil)
	}
	if plainControl(ctl) {
		f, ok := dataValueField(ctl, n)
		if !ok {
			return ""
		}
		var enum []string
		for _, it := range staticItems(n) {
			enum = append(enum, it.Value)
		}
		return g.typeOf(f.Type(), enum)
	}
	for i := range ctl.NumField() {
		if _, ok := dataName(ctl.Type(), ctl.Type().Field(i)); ok {
			return g.typeOf(ctl.Type(), nil)
		}
	}
	return "" // button, group: a control without a value
}

// typeOf is the type of a Go value, like encodeData.
func (g *dataSchema) typeOf(t reflect.Type, enum []string) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if kind := simpleKind(t); kind == "binary" {
		return "binary" // the file content is in <content>, the value has only a reference and the size
	} else if kind != "" {
		return g.simple(kind, enum)
	}
	switch t.Kind() {
	case reflect.Slice:
		if t.Elem().Kind() == reflect.String {
			item := "d:text"
			if len(enum) > 0 {
				item = "d:" + g.enumText(enum)
			}
			return g.named("items "+item, ">\n    <xs:sequence><xs:element name=\"item\" type=\""+item+"\" minOccurs=\"0\" maxOccurs=\"unbounded\"/></xs:sequence>\n    <xs:attribute name=\"name\" type=\"xs:string\"/>")
		}
		return g.rows(t.Elem(), -1)
	case reflect.Struct:
		return g.record(t)
	case reflect.Map:
		if t.Key().Kind() == reflect.String {
			elem := g.typeOf(t.Elem(), nil)
			return g.named("map "+elem, ">\n    <xs:sequence><xs:element name=\"field\" type=\"d:"+elem+"\" minOccurs=\"0\" maxOccurs=\"unbounded\"/></xs:sequence>\n    <xs:attribute name=\"name\" type=\"xs:string\"/>")
		}
	}
	return g.simple("text", nil)
}

// enumText is a simple type with the values of the items, for <item> without a name attribute.
func (g *dataSchema) enumText(enum []string) string {
	name, fresh := g.intern("enum " + strings.Join(enum, "\x00"))
	if !fresh {
		return name
	}
	var b strings.Builder
	for _, v := range enum {
		b.WriteString(`<xs:enumeration value="` + escapeAttr(v) + `"/>`)
	}
	fmt.Fprintf(&g.types, "  <xs:simpleType name=\"%s\"><xs:restriction base=\"xs:string\">%s</xs:restriction></xs:simpleType>\n", name, b.String())
	return name
}

// fields is the <field> declaration with a type by the name of the struct field; skip is the number of the field
// that is absent (the parent in a tree).
func (g *dataSchema) fields(t reflect.Type, skip int) string {
	var alts []string
	for i := range t.NumField() {
		name, ok := dataName(t, t.Field(i))
		if !ok || i == skip {
			continue
		}
		alts = append(alts, fmt.Sprintf("<xs:alternative test=\"@name = %s\" type=\"d:%s\"/>", xpathString(name), g.typeOf(t.Field(i).Type, nil)))
	}
	slices.Sort(alts)
	return "<xs:element name=\"field\" minOccurs=\"0\" maxOccurs=\"unbounded\">" + strings.Join(alts, "") + "<xs:alternative type=\"xs:error\"/></xs:element>"
}

// record is a record: fields by name.
func (g *dataSchema) record(t reflect.Type) string {
	name, fresh := g.intern(fmt.Sprintf("record %v", t))
	if !fresh {
		return name
	}
	fmt.Fprintf(&g.types, "  <xs:complexType name=\"%s\">\n    <xs:sequence>%s</xs:sequence>\n    <xs:attribute name=\"name\" type=\"xs:string\"/>\n  </xs:complexType>\n", name, g.fields(t, -1))
	return name
}

// givenRows are the rows of a grid whose columns the program gives (ADR 0068): fields of any name, each with a value
// as text, because the form does not know the columns.
func (g *dataSchema) givenRows() string {
	field := g.named("given field", ">\n    <xs:simpleContent><xs:extension base=\"xs:string\"><xs:attribute name=\"name\" type=\"xs:string\" use=\"required\"/></xs:extension></xs:simpleContent>")
	row := g.named("given row", ">\n    <xs:sequence><xs:element name=\"field\" type=\"d:"+field+"\" minOccurs=\"0\" maxOccurs=\"unbounded\"/></xs:sequence>\n    <xs:attribute name=\"name\" type=\"xs:string\"/>")
	return g.named("rows "+row, ">\n    <xs:sequence><xs:element name=\"row\" type=\"d:"+row+"\" minOccurs=\"0\" maxOccurs=\"unbounded\"/></xs:sequence>\n    <xs:attribute name=\"name\" type=\"xs:string\"/>")
}

// rows is a list of rows; parent ≥ 0 is a tree: a row has fields without the parent and child rows after them.
func (g *dataSchema) rows(rec reflect.Type, parent int) string {
	var row string
	if parent >= 0 {
		var fresh bool
		if row, fresh = g.intern(fmt.Sprintf("tree row %v", rec)); fresh {
			// The type of a tree row refers to itself: the name is known before its description is made.
			fmt.Fprintf(&g.types, "  <xs:complexType name=\"%s\">\n    <xs:sequence>%s<xs:element name=\"row\" type=\"d:%s\" minOccurs=\"0\" maxOccurs=\"unbounded\"/></xs:sequence>\n  </xs:complexType>\n", row, g.fields(rec, parent), row)
		}
	} else {
		row = g.record(rec)
	}
	return g.named("rows "+row, ">\n    <xs:sequence><xs:element name=\"row\" type=\"d:"+row+"\" minOccurs=\"0\" maxOccurs=\"unbounded\"/></xs:sequence>\n    <xs:attribute name=\"name\" type=\"xs:string\"/>")
}
