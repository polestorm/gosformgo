package sform

import (
	"fmt"
	"go/format"
	"strings"
)

// Skeleton returns Go source for the program side of a form: a struct with a field for every named control
// and an empty method for everything the form requires. It is a starting point to be edited by hand.
func (c Contract) Skeleton(pkg string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport \"github.com/polestorm/gosformgo/sform\"\n\n", pkg)
	fmt.Fprintf(&b, "// %s is the program side of the form %s.\ntype %s struct {\n", c.FormName, c.FormName, c.FormName)
	for _, f := range c.Fields {
		spec := vocabulary[f.Element]
		var typ string
		if spec.fieldType != nil {
			typ = spec.fieldType(c.FormName, f.Name)
		} else {
			typ = "sform." + spec.goType.Name()
		}
		fmt.Fprintf(&b, "\t%s %s\n", f.Name, typ)
	}
	b.WriteString("}\n")
	for _, t := range c.Tables {
		fmt.Fprintf(&b, "\n// %s%sRow is one row of the table %s.\ntype %s%sRow struct {\n", c.FormName, t.Name, t.Name, c.FormName, t.Name)
		for _, col := range t.Columns {
			fmt.Fprintf(&b, "\t%s %s\n", col.Name, cellType(col.Element))
		}
		b.WriteString("}\n")
	}
	for _, h := range c.Handlers {
		args := ""
		if h.Row {
			args = "row int"
		}
		fmt.Fprintf(&b, "\n// %s handles %s.\nfunc (f *%s) %s(%s) {}\n", h.Name, h.Event, c.FormName, h.Name, args)
	}
	for _, v := range c.Values {
		typ, zero := "string", `""`
		switch v.Type {
		case "bool":
			typ, zero = "bool", "false"
		case "number":
			typ, zero = "float64", "0"
		}
		fmt.Fprintf(&b, "\n// %s supplies {%s} (%s).\nfunc (f *%s) %s() %s { return %s }\n", v.Name, v.Name, v.Type, c.FormName, v.Name, typ, zero)
	}
	for _, s := range c.Sources {
		fmt.Fprintf(&b, "\n// %s supplies the items of the source %s.\nfunc (f *%s) %s() []sform.Item { return nil }\n", s, s, c.FormName, s)
	}
	out, err := format.Source([]byte(b.String()))
	return string(out), err
}
