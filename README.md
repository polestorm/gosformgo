# gosformgo

Program windows designed the way Delphi forms are, for programs written in Go. A form is described in its own
XML format, **sform** (StormForm, files `*.sform.xml`): which controls it has, how they are nested and in what
order, what they are called and which event procedures they use. The file says nothing about appearance and
contains no logic. `gosformgo` reads such a file, checks it without the program, binds it to a Go struct by
name and draws it; today in a browser window served from the program itself. Pure Go: no cgo, no dependencies
outside the standard library.

**Status: prototype. The format, the API and the layout of the code will change; there is no release yet.**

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
  <fields>
    <edit name="Name" label="Name" required="true"/>
    <edit name="NIP" label="Tax number" format="nip"/>
  </fields>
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

func (f *CustomerForm) SaveClick() {
	// Runs only when the name is filled in and the tax number is correct.
	if taken(f.NIP.Value) {
		f.NIP.Error = "There already is such a customer"
	}
}
```

The names in the file are a contract: at start the library reports every field and procedure the program lacks.

Where it is weaker, by design or for now: no layout in pixels and no colours or fonts in a form; no expressions
in the file (a condition is a value the program supplies); only the HTML renderer exists; the table is a
temporary stand-in for a separate component; character masks are not supported yet and the named formats are mostly
Polish (tax, personal and company numbers, post codes); there has been no fuzzing campaign yet.

## Contents

- `sform/`: the library: parser and contract, HTML and plain-text renderers, binding and the event server;
- `cmd/sform`: `check`, `contract`, `skeleton`, `render` (HTML) and `text` (ASCII or Unicode, optionally with
  terminal colours) for a form file;
- `cmd/sformdemo`: example forms with their procedures and a page showing every control next to its source; a
  separate module, because it uses `gohighlightgo` for colours, while the library has no dependencies.

## Usage

```
go run ./cmd/sform check    sform/testdata/customer.sform.xml
go run ./cmd/sform contract sform/testdata/invoice.sform.xml
go run ./cmd/sform skeleton sform/testdata/invoice.sform.xml
go run ./cmd/sform text -unicode -color cmd/sformdemo/gallery/00-overview.sform.xml
go run -C cmd/sformdemo .   # then open http://127.0.0.1:8765/ or http://127.0.0.1:8765/play/
```

## Status

Prototype, see [docs/roadmap.md](docs/roadmap.md). No release and no fuzzing campaign yet
([docs/test-log.md](docs/test-log.md)).

## Documentation

- [docs/examples.md](docs/examples.md): three example forms (in Polish);
- [docs/errors.md](docs/errors.md): error codes;
- [docs/adr/](docs/adr/README.md): design decisions (in Polish);
- [docs/provenance.md](docs/provenance.md): what the code is written from.

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
