# 0064 Printing: a third form renderer and PDF through gopdfgo as an opt-out module (proposal)

Status: **proposal [P]** · 2026-12-22. Michał's request: „Zaproponuj [wydruk]. Żeby np. można było wykorzystać nasz
*pdf (kompilować opcjonalnie, żeby było jako opt-out); jak by to wyglądało w programach, jaka kontrolka lub feature
(printable="yes"? output="print"?)” ("Propose [printing]. So that e.g. our *pdf can be used (compiled optionally, so
that it is opt-out); how it would look in programs, what control or feature (printable="yes"? output="print"?)").
After that, report controls (for viewing, not for entry).

## Context

QMS.Studio needs a printout of every record (ADR 0010 and 0029 there): a "card" (one record), a "sheet" (many records
as rows, the counterpart of a paper register) and an "empty form" (with a number and an issue, to be filled in on the
shop floor), to PDF with a header (number, version, state, signatures). sform has no print channel today. It does,
however, have two renderers with one layout (`arrange.go`): HTML and text (ADR 0035), so printing is a third renderer,
not a separate mechanism.

`gopdfgo` (`htmlpdf.Render`) prints HTML + CSS to PDF in pure Go; the same input file gives the same PDF to the byte;
it supports `@page`, margins, page headers and footers, "page X of Y", PDF/A and PDF/UA. It does not read fonts
itself: the caller provides them.

## Proposal

### 1. Printing is a renderer, not an attribute

Every form can be printed without any attribute: the library draws it with a third renderer, **HTML for print** (A4
pages, CSS Paged Media), from the same layout as the screen. Controls are not printed as fields to fill in, but as
their value: a text field is the caption and the text, a choice is the item's caption, `<check>` is "yes/no", a grid
is a table with all rows, `<signature>` is who, when and in what meaning, `<history>` is the list of changes. Buttons,
menus, toolbars and the wizard footer are not printed at all.

Every element provides a `drawPrint` hook in the registry (like `drawText`, ADR 0035), and a test checks that every
element has it (`TestPrintDrawsEveryElement`). Print golden files of the whole gallery are in `sform/testdata/print`
(K2: the same file and values give the same HTML for print).

Therefore **no `printable="yes"`**: printability is a property of the kind of control (the registry), not an option in
the file. The attribute `output="print"` also drops out, because the program chooses the channel at the moment of
printing, not the file.

### 2. One attribute in the file: `print`

Opt-in, only when the default behaviour does not fit, with a value from a list (intent, not look):

| Value | Meaning | Example |
|---|---|---|
| `hide` | on screen yes, in print no | a helper field, a list filter, a file preview |
| `only` | only in print | a place for a handwritten signature, an instruction on an empty form |

Inherited downwards through containers (ADR 0034, mode `down`), so `print="hide"` on a group hides the whole group.

### 3. Three print modes (QMS.Studio: card, blank, sheet)

| Mode | What it prints | Where the data comes from |
|---|---|---|
| `card` (default) | the window values | the window state |
| `blank` | the form without values, with room to fill in (lines, choice boxes, empty grid rows) | none |
| `sheet` | many records of the same form as rows of one table | a list of data documents (`[]*Data`, ADR 0061) |

`sheet` uses the data in XML: the program gives the records as data documents, and the library assembles a sheet from
them; the columns are the controls with a value in file order, `print="hide"` skips them.

### 4. How it looks in a program

In the form file: a standard action (ADR 0041), no code in the program.

```xml
<toolbar>
  <tool caption="Drukuj" icon="print" type="print"/>
  <tool caption="Pusty formularz" icon="print" type="printblank"/>
</toolbar>
<note print="only">Wypełnić długopisem. Poprawki skreślać jedną linią z podpisem i datą.</note>
```

In Go, when the program wants to do it itself (e.g. a printout for the archive or a sheet from the database):

```go
doc, err := w.Print(sform.PrintOptions{
    Mode:      sform.PrintCard,              // PrintCard, PrintBlank, PrintSheet
    Title:     "Karta niezgodności NC/2026/014",
    Reference: "F-31 wyd. 3",                // in the header of every page
    Marks:     []string{"Kopia niekontrolowana"},
    Footer:    "Wydrukował: Jan Nowak, 2026-12-22 14:05",
})
// doc.HTML always; doc.PDF when the program has turned PDF on (point 5)
```

The action `type="print"` calls the same with data from `App` (`App.PrintHeader func(w *Window) PrintOptions`, so that
the form number and issue and the person come from the program) and sends the result to the browser: PDF to a new
tab, and without PDF an HTML page for print, which the browser prints itself (Ctrl+P). The text renderer gets the same
printout as text.

The page header and footer are the `@page` margins (gopdfgo and browsers know them): title, form number and issue,
"page X of Y", markings, who printed and when. The look (fonts, colours, logo) comes from the theme (ADR 0052), not
from the file.

### 5. PDF: module `gosformgo/pdf`, on by default in programs (opt-out)

The core stays with the standard library (K8): it draws HTML for print and has a hook `App.PDF func(html []byte)
([]byte, error)`, like `App.Markdown`. The hook is filled by a **separate module `gosformgo/pdf`** (its own `go.mod`,
like `xsdcheck`), depending on `gopdfgo` only at a released, signed tag (the family's rule "I"):

```go
import sformpdf "github.com/polestorm/gosformgo/pdf"

sformpdf.Use(app)                          // fonts built into the module
sformpdf.Use(app, sformpdf.Fonts(myFonts)) // or your own
```

**Opt-out** concerns programs, not the library: the program template (`cmd/sformdemo`, examples, the STUDIO generator)
turns PDF on in a separate file

```go
//go:build !nopdf

package main

import sformpdf "github.com/polestorm/gosformgo/pdf"

func init() { enablePDF = sformpdf.Use }
```

so a plain `go build` gives a program with PDF, and `go build -tags nopdf` a program without gopdfgo (a smaller
binary, printing as HTML for print through the browser). The `sform` library imports nothing, so a program that does
not want PDF does not have to turn anything off.

The module embeds one font with Polish characters under a licence that allows embedding (entry in `NOTICE`); the
program may provide its own. PDF/A-2b as an option (`sformpdf.Archive()`), because QMS records go to an archive.

### 5a. What QMS.Studio prints: the whole record and selected parts

QMS.Studio's documents (ADR 0010 there, `scope-modules.md` point 0) give two different kinds of printout:

1. **The whole record, usually without clicking.** The copy of a record and of a document is a PDF: it is created by
   itself at signing, at document issue and for the archive, and its hash goes into the audit trail; the user also
   prints it by hand or sends it by e-mail. This concerns **every record form** and is called by the program
   (`Window.Print` in `onsign`), not by a button on the page. QMS requirement: the copy can be reproduced to the byte
   from the same version of the record and the program, so the print renderer must be deterministic (K2), and gopdfgo
   is as well.
2. **Selected parts of the page**: lists („każdy zapis i lista do PDF i CSV” – "every record and list to PDF and CSV"),
   summaries, indicators, the management review report. Here the pattern from xml.pro fits (below).

**The pattern from xml.pro** (`@pdfExport` in templ and `internal/server/pdfexport.js`): it wraps any section of the
page, adds a PDF icon next to it, and a click returns a PDF file of just that section (with a name from the template
`%pagetitle% %date%`, behind a "working…" window). At the moment of drawing the page, the server stores the section's
HTML in a store with a token (12 h), and headless Chrome makes the PDF from it. Used for reports: statistics, reports,
comparisons, source lists; not for entry forms.

**In sform** the same, more simply: the word `print` in the `tools` attribute (ADR 0048, list of tools, inherited
downwards) on a container, a grid or a report control:

```xml
<grid name="OpenCapas" tools="print"> … </grid>
<group caption="Wskaźniki miesiąca" tools="print"> … </group>
```

A printer icon appears at the element; a click prints **only this element and what is in it**, with the same print
renderer (`card`, and a grid with all rows, not only those of the current list page). No store with a token is needed:
the server holds the window state anyway (K4), so the printout is created from the current values at the moment of the
click. Without the PDF module the same icon opens an HTML page for print. File name: the element's title, the window
name and the date.

Summary: **the whole form** prints without any attribute (a `type="print"` button or the program), **selected
elements** get `tools="print"`.

### 5b. Empty fields in the printout of a filled-in record

**[U] Shown** (Michał, 2026-12-23: „B (A jako opcja, ale może być po prostu opcją w kodzie lub ustawieniach, żebyśmy
mogli kiedyś ją włączyć) a w samym programie może być arbitralnie B” – "B (A as an option, but it can simply be an
option in code or settings, so that we can turn it on some day) and in the program itself it can be B by fiat"). In
`card` mode a field without a value stands in the printout with its caption and a dash („—”), so every copy of the form
has the same layout, and a missing value is visible directly (an auditor tells "not entered" from "there was no
field"). Skipping empty fields (the variant from ADR 0029 point 3 in QMS.Studio) stays **only as an option in code**:
the field `PrintOptions.SkipEmpty` (default `false`), without an attribute in the form file and without a switch for
the user; programs, e.g. QMS.Studio, print with empty fields. `blank` mode always shows all fields with room to fill
in.

### 6. Order

1. The "HTML for print" renderer in the core: the `drawPrint` hook for every element, `card` mode, gallery golden
   files. It works in the browser at once (Ctrl+P on the print page).
2. The action `type="print"`, `Window.Print`, `App.PrintHeader`, the `print` attribute, the tool `tools="print"` on an
   element.
3. The module `gosformgo/pdf` on gopdfgo `v0.2.0` (signed tag at `a6f8907`, released 2026-12-22 at SFORM's request;
   signature checked with `git tag -v`).
4. The `blank` and `sheet` modes.
5. Report controls (below).

## Later: report controls (for viewing)

When printing works, the same renderer will handle controls that only show data, on screen and on paper (a separate
ADR). Candidates from QMS.Studio's needs (RPT, MRV, reviews, registers):

- **summary** (`<report>`?): a read-only table with grouping, subtotals and page breaks (the table header repeated on
  every page), data from the program through `Query` as in `<grid>`;
- **chart** (`<chart>`): trend, bars, control chart with limits; an SVG drawing from the program (gochartgo), which
  prints the same as on screen;
- **matrix from data** (people × trainings, objects × months): columns created at run time (gap A from ADR 0054);
- **indicators** (`<tiles>` already exists) in a print version.

## To be decided

1. ~~Empty fields in `card` mode~~ Resolved (above, "Empty fields").
2. Names: `print="hide|only"`, `type="print"`/`"printblank"`, `PrintOptions`.
3. Which font to embed in `gosformgo/pdf` and whether PDF/A should be the default.
4. Whether `sheet` gets the data as `[]*Data` or through `Query` like `<grid>` (for thousands of records from a
   database).
