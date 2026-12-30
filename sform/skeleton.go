package sform

import (
	"fmt"
	"go/format"
	"slices"
	"strings"
)

// Skeleton returns Go source for the program side of a form: a struct with a field for every named control
// and an empty method for everything the form requires. It is a starting point to be edited by hand.
func (c Contract) Skeleton(pkg string) (string, error) {
	var b strings.Builder
	imports := "\"github.com/polestorm/gosformgo/sform\""
	needsTime := slices.ContainsFunc(c.Fields, func(f Field) bool { return strings.Contains(vocabulary[f.Element].rowFields, "time.") })
	for _, t := range c.Grids {
		for _, col := range t.Columns {
			needsTime = needsTime || strings.HasPrefix(cellType(col.Element), "time.")
		}
	}
	if needsTime {
		imports = "\"time\"\n\n" + imports
	}
	fmt.Fprintf(&b, "package %s\n\nimport (\n%s\n)\n\n", pkg, imports)
	fmt.Fprintf(&b, "// %s is the program side of the form %s.\ntype %s struct {\n", c.FormName, c.FormName, c.FormName)
	for _, f := range c.Fields {
		spec := vocabulary[f.Element]
		var typ string
		if spec.fieldType != nil {
			typ = spec.fieldType(c, f.Name)
		} else {
			typ = "sform." + spec.goType.Name()
		}
		fmt.Fprintf(&b, "\t%s %s\n", f.Name, typ)
	}
	if !slices.ContainsFunc(c.Fields, func(f Field) bool { return f.Name == "Window" }) {
		b.WriteString("\n\tWindow sform.Window // Open, ShowModal, Close; works when the form is part of an App\n")
	}
	b.WriteString("}\n")
	for _, t := range c.Grids {
		fmt.Fprintf(&b, "\n// %s%sRow is one row of the grid %s.\ntype %s%sRow struct {\n", c.FormName, t.Name, t.Name, c.FormName, t.Name)
		for _, f := range c.Fields {
			if f.Name == t.Name {
				b.WriteString(vocabulary[f.Element].rowFields)
			}
		}
		for _, col := range t.Columns {
			typ := cellType(col.Element)
			if col.Number {
				typ = cellType("number")
			}
			if vocabulary[col.Element].record {
				typ = c.FormName + t.Name + col.Name
			}
			fmt.Fprintf(&b, "\t%s %s\n", col.Name, typ)
		}
		b.WriteString("}\n")
		for _, col := range t.Columns {
			if !vocabulary[col.Element].record {
				continue
			}
			typ, text := c.FormName+t.Name+col.Name, `""`
			fmt.Fprintf(&b, "\n// %s is the record chosen in the column %s; String is what the cell shows.\ntype %s struct {\n", typ, col.Name, typ)
			for i, f := range col.Columns {
				fmt.Fprintf(&b, "\t%s string\n", f.Name)
				if i == 0 {
					text = "r." + f.Name
				}
			}
			fmt.Fprintf(&b, "}\n\nfunc (r %s) String() string { return %s }\n", typ, text)
		}
	}
	for _, h := range c.Handlers {
		args := ""
		if h.Row {
			args = "row int"
		}
		if h.Action {
			args = "a sform.Action"
		}
		fmt.Fprintf(&b, "\n// %s handles %s.\nfunc (f *%s) %s(%s) {}\n", h.Name, h.Event, c.FormName, h.Name, args)
	}
	for _, v := range c.Values {
		typ, zero := "string", `""`
		switch v.Type {
		case "bool":
			typ, zero = "bool", "false"
		case "number":
			typ, zero = "sform.Decimal", "sform.Decimal{}"
		}
		fmt.Fprintf(&b, "\n// %s supplies {%s} (%s).\nfunc (f *%s) %s() %s { return %s }\n", v.Name, v.Name, v.Type, c.FormName, v.Name, typ, zero)
	}
	for _, s := range c.Sources {
		fmt.Fprintf(&b, "\n// %s supplies the items of the source %s.\nfunc (f *%s) %s() []sform.Item { return nil }\n", s, s, c.FormName, s)
	}
	written := map[string]bool{}
	for _, s := range c.Finders {
		if s.Name == "" {
			continue // without source: a Go program gets an error at start anyway
		}
		if written[s.Name] {
			continue
		}
		written[s.Name] = true
		typ := c.FormName + s.Field + "Row"
		if s.Grid != "" {
			typ = c.FormName + s.Grid + s.Field
		}
		fmt.Fprintf(&b, "\n// %s finds the records that match what the user typed, best first.\nfunc (f *%s) %s(text string) []%s { return nil }\n", s.Name, c.FormName, s.Name, typ)
	}
	out, err := format.Source([]byte(b.String()))
	return string(out), err
}
