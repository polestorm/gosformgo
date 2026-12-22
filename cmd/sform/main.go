// Command sform checks StormForm files, lists what they require from the program and renders them to HTML or
// to plain text.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/polestorm/gosformgo/sform"
)

const usage = `usage:
  sform check    FILE.sform.xml [DATA.sdata.xml]      validate the file and its <data>, or a data document against it
  sform data     [-o F.sdata.xml] FILE.sform.xml      print the data a preview makes up, as a data document
  sform dataschema [-o F.xsd] FILE.sform.xml          print the XML Schema 1.1 of the form's data documents
  sform schema   [-xsd11] [-o sform.xsd]              print the XML Schema of the format, for editors;
                                                      -xsd11: XML Schema 1.1 with the rules as assertions
  sform vocabulary                                    print the elements, attributes and events as JSON
  sform contract FILE.sform.xml                       list the names the program has to provide
  sform skeleton [-package main] FILE.sform.xml       print Go source for the program side of the form
  sform render   [-data VALUES.json] [-lang pl] [-o OUT.html] FILE.sform.xml
  sform text     [-data VALUES.json] [-lang pl] [-width N] [-unicode] [-color] [-o OUT.txt] FILE.sform.xml
                                                      draw the form with characters; -width defaults to
                                                      $COLUMNS, else 80; -color is for a terminal only
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cmd string, args []string, out io.Writer) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	data := fs.String("data", "", "JSON file with values supplied by the program")
	lang := fs.String("lang", "pl", "language of the form's texts")
	output := fs.String("o", "", "output file (default: standard output)")
	pkg := fs.String("package", "main", "package name of the generated Go source")
	width := fs.Int("width", columns(), "width of the text in characters")
	unicode := fs.Bool("unicode", false, "draw frames and marks with Unicode characters")
	color := fs.Bool("color", false, "add ANSI colours (for a terminal)")
	xsd11 := fs.Bool("xsd11", false, "write the XML Schema 1.1, with assertions")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *output != "" && (cmd == "schema" || cmd == "vocabulary" || cmd == "data" || cmd == "dataschema") {
		f, err := os.Create(*output)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}
	switch cmd {
	case "schema":
		if *xsd11 {
			return sform.Schema11(out)
		}
		return sform.Schema(out)
	case "vocabulary":
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(sform.Vocabulary())
	}
	if fs.NArg() != 1 && !(cmd == "check" && fs.NArg() == 2) {
		return fmt.Errorf("%s", usage)
	}
	form, err := parseFile(fs.Arg(0))
	if err != nil {
		return err
	}

	switch cmd {
	case "check":
		if fs.NArg() == 2 {
			if err := checkData(form, fs.Arg(1)); err != nil {
				return err
			}
			fmt.Fprintf(out, "%s: ok\n", fs.Arg(1))
			return nil
		}
		if form.Data() != nil { // dane w pliku formularza sprawdza się według niego samego
			if _, err := (sform.Preview{}).Run(form); err != nil {
				return fmt.Errorf("%s:\n%w", fs.Arg(0), err)
			}
		}
		fmt.Fprintf(out, "%s: ok\n", fs.Arg(0))
	case "data":
		d, err := sform.Preview{}.SampleData(form)
		if err != nil {
			return err
		}
		_, err = d.WriteTo(out)
		return err
	case "dataschema":
		return sform.DataSchema(out, form)
	case "contract":
		printContract(out, form.Contract)
	case "skeleton":
		src, err := form.Contract.Skeleton(*pkg)
		if err != nil {
			return err
		}
		fmt.Fprint(out, src)
	case "render", "text":
		var vals *sform.Values
		if *data != "" {
			if vals, err = loadValues(*data); err != nil {
				return err
			}
		}
		if *output != "" {
			f, err := os.Create(*output)
			if err != nil {
				return err
			}
			defer f.Close()
			out = f
		}
		if cmd == "text" {
			return form.Text(out, vals, sform.TextOptions{Width: *width, Unicode: *unicode, Lang: *lang, Color: *color})
		}
		return form.Page(out, vals, *lang)
	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	return nil
}

// checkData sprawdza dokument danych według formularza: wczytuje go do podglądu, jak strona /play/.
func checkData(form *sform.Form, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	d, err := sform.ReadData(f)
	if err == nil {
		_, err = sform.Preview{Data: d}.Run(form)
	}
	if err != nil {
		return fmt.Errorf("%s:\n%w", path, err)
	}
	return nil
}

func parseFile(path string) (*sform.Form, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	form, err := sform.Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s:\n%w", path, err)
	}
	return form, nil
}

func printContract(out io.Writer, c sform.Contract) {
	fmt.Fprintf(out, "form %s\n", c.FormName)
	fmt.Fprintln(out, "\nfields (declared by the form):")
	for _, f := range c.Fields {
		in := ""
		if f.Parent != "" {
			in = " in " + f.Parent
		}
		fmt.Fprintf(out, "  %-16s %s%s\n", f.Name, f.Element, in)
	}
	for _, t := range c.Grids {
		fmt.Fprintf(out, "\nrow of grid %s:\n", t.Name)
		for _, col := range t.Columns {
			fmt.Fprintf(out, "  %-16s %s\n", col.Name, col.Element)
		}
	}
	fmt.Fprintln(out, "\nevent procedures (required from the program):")
	for _, h := range c.Handlers {
		event := h.Event
		if h.Row {
			event += " (row)"
		}
		fmt.Fprintf(out, "  %-16s %s\n", h.Name, event)
	}
	fmt.Fprintln(out, "\nvalues (required from the program):")
	for _, v := range c.Values {
		fmt.Fprintf(out, "  %-16s %s\n", v.Name, v.Type)
	}
	fmt.Fprintln(out, "\nsources of items (required from the program):")
	for _, s := range c.Sources {
		fmt.Fprintf(out, "  %s\n", s)
	}
	fmt.Fprintln(out, "\nvariable attributes (the program may change them; everything else is fixed):")
	for _, v := range c.Variables {
		fmt.Fprintf(out, "  %-16s %s\n", v.Name, strings.Join(v.Attributes, " "))
	}
}

// loadValues czyta płaski plik JSON: nazwa → wartość logiczna, tekst, liczba albo lista pozycji
// ({"value": …, "caption": …} lub sam tekst). Zastępuje program, którego prototyp jeszcze nie ma.
func loadValues(path string) (*sform.Values, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var flat map[string]any
	if err := json.Unmarshal(raw, &flat); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	v := &sform.Values{Bools: map[string]bool{}, Texts: map[string]string{}, Sources: map[string][]sform.Item{}}
	for name, val := range flat {
		switch t := val.(type) {
		case bool:
			v.Bools[name] = t
		case string:
			v.Texts[name] = t
		case float64:
			v.Texts[name] = strconv.FormatFloat(t, 'f', -1, 64)
		case []any:
			items := []sform.Item{}
			for _, e := range t {
				switch it := e.(type) {
				case string:
					items = append(items, sform.Item{Value: it, Caption: it})
				case map[string]any:
					value, _ := it["value"].(string)
					label, ok := it["caption"].(string)
					if !ok {
						label = value
					}
					items = append(items, sform.Item{Value: value, Caption: label})
				default:
					return nil, fmt.Errorf("%s: %q: an item must be a text or {\"value\", \"label\"}", path, name)
				}
			}
			v.Sources[name] = items
		default:
			return nil, fmt.Errorf("%s: %q: unsupported value", path, name)
		}
	}
	return v, nil
}

// columns to szerokość terminala, którą podaje powłoka w $COLUMNS; bez niej 80.
func columns() int {
	if n, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && n > 0 {
		return n
	}
	return 80
}
