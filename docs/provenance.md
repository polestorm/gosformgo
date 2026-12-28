# Code provenance

`gosformgo` is written from scratch. This file says what we may use and what we may not.

## Sources we write from

- the decisions recorded in [docs/adr/](adr/) and the example forms in [docs/examples.md](examples.md); the
  sform format (elements, attributes, the event protocol between the page and the program) is our own design;
- the HTML Living Standard (WHATWG), CSS specifications of the W3C, WAI-ARIA 1.2 and WCAG 2.2 for the HTML
  renderer and its accessibility;
- the Go standard library (`encoding/xml`, `net/http`, `reflect`), used as documented;
- the public documentation of Delphi and Lazarus (VCL, LCL), as a model of how a form designer and its controls
  behave for the user. No source code of either is read or copied.

The block parser of the rich-text editor (`internal/mdedit/blocks.go`) follows the parsing strategy in the appendix of the
[CommonMark specification](https://spec.commonmark.org/0.31.2/) and the tables of the
[GFM specification](https://github.github.com/gfm/). While writing it we also read the block parser of `gomdgo`, our own
library of the go*go family; the tests compare the result with the output of `gomdgo`, so the two are not independent.

## Implementations we do not read

The source code of form and user-interface libraries: Delphi VCL and FireMonkey, Lazarus LCL, Fyne, Gio, Wails,
HTMX, and form generators for the web. Running them as a black box is allowed.

## Material by other authors

- `sform/assets/icons.txt`: 58 drawings from [Lucide](https://github.com/lucide-icons/lucide), release 1.92.0 (commit
  `bc51ac0a1630`), ISC and MIT licences in `sform/assets/icons-LICENSE.txt`. The shapes are unchanged; only the outer
  `<svg>` element is left out. Each line names the original file. One more drawing, `neutral`
  (a circle with a dash), is our own.
- `sform/assets/sample.pdf` and `sform/assets/sample.png`, the sample files of `<viewer>` in a preview: our own (the PDF
  is two pages written by hand, the picture a grid with a square and a circle); no material by other authors.
- `sform/styles/fonts/` (until 2026-12-25 `cmd/sformdemo/fonts/`): 13 font families from Google Fonts, SIL Open Font License 1.1, for the styles of the package `sform/styles`; the
  library contains no fonts. The files are the WOFF2 subsets `latin` and `latin-ext` as served on 2026-12-16, unchanged;
  `SOURCES.tsv` gives the address and the SHA-256 of each, `OFL-*.txt` the licences.
