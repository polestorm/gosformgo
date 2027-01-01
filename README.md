# gosformgo

Program windows designed the way Delphi forms are, for programs written in Go. A form is described in its own
XML format, **sform** (StormForm, files `*.sform.xml`): which controls it has, how they are nested and in what
order, what they are called and which event procedures they use. The file says nothing about appearance and
contains no logic. `gosformgo` reads such a file, checks it without the program, binds it to a Go struct by
name and draws it; today in a browser window served from the program itself. Pure Go: no cgo; the only dependency
outside the standard library is `godecimalgo`, the decimal numbers of the go*go family.

**Status: v0.2.0, an early release. The format, the API and the layout of the code may still change between 0.x versions.**

How it differs from other ways of building a user interface in Go:

| | gosformgo | HTML templates with a page script | native toolkit in code (Fyne, Gio) | Delphi or Lazarus form file |
|---|:---:|:---:|:---:|:---:|
| The form is a file separate from the code | yes | yes | no | yes |
| The form can be checked and previewed without the program | yes | no | no | in the designer |
| The file contains no appearance | yes, by design | no | — | no, positions in pixels |
| Event procedures bound by name | yes, checked at start | no | no, by code | yes |
| More than one renderer for the same form | planned; HTML today | no | no | no |
| Visual designer | planned | no | no | yes |
| Runs without a browser | no, not today | no | yes | yes |

The rows say what each approach is built to do. Nothing else does the same job, so there is no measured
comparison ([docs/methodology.md](docs/methodology.md)).

## Why gosformgo

Go has no form designer of the kind Delphi has, and a hand-written web page mixes three things that a Delphi
program keeps apart: what the window contains, how it looks, and what happens on a click. sform keeps them
apart again. The form file names the controls; one shared style sheet decides how every form looks; the logic
is ordinary Go:

```xml
<form name="CustomerForm" caption="Customer" onshow="FormShow">
  <edit name="Name" caption="Name" required="true"/>
  <edit name="NIP" caption="Tax number" format="nip"/>
  <buttons>
    <button name="Save" caption="Save" default="true" onclick="SaveClick"/>
  </buttons>
</form>
```

```go
type CustomerForm struct {
	Name sform.Edit
	NIP  sform.Edit
	Save sform.Button
}

func (f *CustomerForm) FormShow() {
	f.Name.SetFocus()
}

func (f *CustomerForm) SaveClick() {
	// Runs only when the name is filled in and the tax number is correct.
	if taken(f.NIP.Value) {
		f.NIP.Error = "There already is such a customer"
	}
}
```

The names in the file are a contract: at start the library reports every field and procedure the program lacks.

Where it is weaker, by design or for now:

- no layout in pixels and no colours or fonts in a form: a form that must look exactly like a paper original is
  not its job;
- no expressions in the file: a condition is a value the program supplies, so even a small rule needs Go code;
- the window is a page in a browser, served by the program on the local machine; there is no native window yet,
  and the plain-text renderer draws and copies a form but does not take input;
- the event server is for one machine (a local address and a page token), not for a public web site;
- character masks are not supported yet, and the named field formats are mostly Polish (tax, personal and company
  numbers, post codes);
- tested mainly in Chrome; Safari and Firefox get less attention;
- an early release (v0.2.0): tried on our own forms only; each fuzzer has 24 core hours on the released code, the longest run 9 hours wall clock.

## Contents

- `sform/`: the library: parser and contract, HTML and plain-text renderers, binding and the event server. Each
  element lives in its own file and registers itself; the core names none of them. The elements: `form`,
  `group` (a framed family or a plain area; its children stand under each other, side by side or on tabs), `row`,
  `columns`, `buttons`, `split`; `edit` (also multi-line, password and formatted text),
  `number` (also money, quantity and a slider), `date`, `check`, `choice`, `lookup`, `file`, `files`, `note`,
  `progress`, `button`; `grid` (browse, filter, sort, edit, totals), `tree`, `calendar`, `matrix`, `checklist`,
  `stages`, `sortlist`, `transfer`, `viewer`, `history`, `signature`;
- `cmd/sform`: `check`, `contract`, `skeleton`, `render` (HTML) and `text` (ASCII or Unicode, optionally with
  terminal colours) for a form file;
- `cmd/sformdemo`: example forms with their procedures and a page showing every control next to its source; a
  separate module, because it uses `gohighlightgo` for colours, which the library does not need.

## Usage

A form file can point an XML editor to the schema on its root element:
`<form name="CustomerForm" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="schema/sform.xsd">`.
The schema gives hints and basic checks; `sform check` is the full check. `schema/sform11.xsd` (`sform schema -xsd11`)
is the same schema for XML Schema 1.1 with the parser's rules as assertions; the separate module
`github.com/polestorm/gosformgo/xsdcheck` makes `Parse` check by it as well, opt-in, so a program without it carries
no validator.

```
go run ./cmd/sform check    sform/testdata/customer.sform.xml
go run ./cmd/sform contract sform/testdata/invoice.sform.xml
go run ./cmd/sform skeleton sform/testdata/invoice.sform.xml
go run ./cmd/sform text -unicode -color cmd/sformdemo/gallery/00-overview.sform.xml
go run ./cmd/sform schema      # the XML Schema, also kept in schema/sform.xsd, for hints in XML editors
go run ./cmd/sform vocabulary  # elements, attributes and events as JSON (sform.Vocabulary in Go)
go run -C cmd/sformdemo .   # then open http://127.0.0.1:8765/ or http://127.0.0.1:8765/play/
```

A program with one window, using the form and struct from above (the form file embedded with `go:embed`):

```go
//go:embed customer.sform.xml
var customerFile string

func main() {
	form, err := sform.Parse(strings.NewReader(customerFile))
	if err != nil {
		log.Fatal(err) // the error names the line and a stable code (docs/errors.md)
	}
	rt, err := sform.Bind(form, &CustomerForm{})
	if err != nil {
		log.Fatal(err) // a field or procedure the form needs is missing
	}
	log.Fatal(http.ListenAndServe("127.0.0.1:8765", rt.Handler()))
}
```

A program with many windows registers its forms with `sform.NewApp`, `sform.Register` and
`sform.RegisterDialog`; a procedure opens another window with `Window.Open` or `Window.ShowModal`, or asks a question
with `Window.Ask`. `cmd/sformdemo` shows all of it.

## Status

v0.2.0 (2027-01-01), after v0.1.0 (2026-12-30), the first release; see [docs/roadmap.md](docs/roadmap.md) and [docs/CHANGELOG.md](docs/CHANGELOG.md). The
criteria of the first release are in [ADR 0001](docs/adr/0001-scope-and-acceptance.md); the release and its tests are in
[docs/test-log.md](docs/test-log.md).

Fuzzing so far (details in [docs/test-log.md](docs/test-log.md)): `FuzzForm` (the form parser) and `FuzzEvent`
(the event server), 24 core hours each on commit 8ed7cb1 (4 hours wall clock on 6 cores), no findings;
`FuzzRoundTrip` (the rich-text editor), 24 core hours on commit 37a8aa7. The latest campaign, all five fuzzers on
commit 8ba70be (P16, 15 hours wall clock), gave `FuzzEvent`, `FuzzFormats` and `FuzzData` (form data documents,
`*.sdata.xml`) 24 core hours each without findings; `FuzzForm` and `FuzzRoundTrip` each stopped at a finding after
7.2 and 8.9 core hours, both fixed since. On commit 312145b the two of them found one more case each, after 5.2 and
3.9 core hours, also fixed; after those fixes each ran 24 core hours without findings, `FuzzRoundTrip` on 5c85563
(M6, 4 hours wall clock) and `FuzzForm` on f60f97b (P16, 3 hours wall clock). `FuzzEvent`, `FuzzFormats` and
`FuzzData` then ran 24 core hours each on commit 1cc7a3a (P16, 9 hours wall clock), without findings. For v0.2.0 (grids with columns from the program),
`FuzzForm`, `FuzzEvent` and `FuzzData` ran 24 core hours each on commit be091d8 (pgx1, 7.2 hours wall clock), without
findings; the code of `FuzzFormats` and `FuzzRoundTrip` has not changed since. Every fuzzer thus has 24 core hours
without findings on the current code; the longest of these runs is 9 hours wall clock.

## The test corpus

Everything the tests read is in the repository:

- `sform/testdata/*.sform.xml` with `*.values.json` and `*.golden.html`: forms whose HTML must not change by a
  single byte (criterion K2);
- `cmd/sformdemo/gallery/`: one form for every kind of element (31 files); the tests check that every element has
  one, and `sform/testdata/text/` holds the plain-text picture of each, in ASCII and Unicode at two widths;
- `sform/testdata/fuzz/`: seeds of the fuzzers;
- `requirements/`: the requirements; a test checks that every accepted one is named by a test (`REQ:` comments).

`go test ./...` runs them all; `cmd/sformdemo` is a separate module, so run its tests there as well.

## How the comparison was measured

It was not: no other library does the same job, so the table above lists features, not numbers
([docs/methodology.md](docs/methodology.md)).

## Documentation

- [docs/examples.md](docs/examples.md): three example forms (in Polish);
- [docs/errors.md](docs/errors.md): error codes;
- [docs/CHANGELOG.md](docs/CHANGELOG.md): changes;
- [docs/adr/](docs/adr/README.md): design decisions (in Polish);
- [docs/roadmap.md](docs/roadmap.md), [docs/testing.md](docs/testing.md): plan and dated measurements (in Polish);
- [docs/test-log.md](docs/test-log.md): fuzzing campaigns and corpus runs;
- [docs/provenance.md](docs/provenance.md): what the code is written from.

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
