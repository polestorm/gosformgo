# gosformgo — instructions for Claude Code

Project: user interfaces of Go programs designed like Delphi forms. A form is described in its own XML format
**sform** (StormForm, files `*.sform.xml`): controls, nesting, order, names and event procedures, with no
look and no logic. `gosformgo` is the Go implementation: a parser with a contract, an HTML renderer, binding to
the program's struct by name, and an event server for a local window. Pure Go: the standard library and one family module, `godecimalgo` (ADR 0067).

Repository created 2026-12-15 (Michał's decision). **State: prototype, steps 1 and 2 of the plan done** (family layout,
ADRs, requirements; every element in its own file with an entry in the registry, `docs/roadmap.md`). A number is `sform.Decimal`, a type alias from `godecimalgo` (ADR 0067: 200 digits, `Quo`/`Round` with `HalfAway`, no `==`, a program result rounded to the field's places by the hook `fit`), a date is `time.Time` (ADR 0008).
Step 3 (password, file, longer text; ADR 0009) done;
step 3a (`App`, modal windows, progress, themes; ADR 0010) and 3b (form instances, owner, `Ask`; ADR 0011) too.
Step 4a (browse grid, ADR 0012) done.
Step 4b done: column filter, settings store `App.Settings`, user column layout, pin (ADR 0012
points 16–20).
`cmd/sformdemo` is a separate module (it depends on `gohighlightgo`): `go run -C cmd/sformdemo .`, and tests and `go vet` have
to be run in it as well, because `./...` from the root directory does not cover it.
Controls page: `sformdemo`, address `/play/` (a working preview through `sform.Preview`, ADR 0017); a new element
must have an example in `cmd/sformdemo/gallery/` (a test checks this) and, when it has its own field type, a `preview` hook.
Step 4c (editing in the grid, ADR 0012 points 21–28) done; column editor in notation C (`type` on the column, point 27).
Step 4d (summary and selecting many rows, points 29–30) done; CSV export postponed.
The trial on ksefbridge was abandoned 2026-12-15 (a program of pages, not forms; it takes its settings from a schema); it was replaced by
the nonconformity report according to QMS (`cmd/sformdemo/nonconformity.*`, step 4e, new K9). Added: `hint`, disabled items, date with time, `unit`, `multiple`,
collapsible group, status badge (ADR 0004 points 19b–19c), `<lookup>`, also as a column editor (ADR 0013; the browse window `browse="dialog"` in `lookup_browse.go`, registered by the hook `dialogs`),
`<files>` (ADR 0014), `<tree>` (ADR 0015). `<calendar>` (month plan, ADR 0016). Icons by meaning: `icon`,
the list in `sform/assets/icons.txt`, drawings from Lucide (ADR 0018); add a new meaning to the gallery too (`22-icons`).
Field checks (ADR 0019): `formats.go`, `validate.go`; a new element with a value provides a `problem` or `empty` hook.
`<sortlist>` and `<transfer>` (ADR 0020). `<note format="markdown">`: the program provides the converter (ADR 0021); `format="mermaid"` is the diagram alone, handed to that converter as a mermaid block (point 9).
Dialog windows: `RegisterDialog` and `result` on a button (ADR 0022); `Ask` is built on them.
Open tab and collapsed group: `open.go`, hooks `opens` and `reveal` (ADR 0023).
Layout without coordinates (ADR 0046): `arrange.go` splits a container's children into runs (fields in a caption column, groups in a row, tabs) in the same way for HTML and text; attributes `layout`, `fixed`, `captions`, `<group as="family|area">`; the text naming an element is always `caption` (`label` does not exist); there are no `fields`, `panels`, `tabs`, `tab`.
Numbers: `format="money|quantity"` names the meaning; writing and reading follow the language in `controls.go` (ADR 0024).
Field with formatting: `<edit lines format="markdown">`, `markdown.go` (ADR 0025). Field tools `tools="copy clear"` (`tools.go`, ADR 0048): an attribute with a list of words (`kindList`, in the vocabulary `names`), inherited downwards. A column without `type` with `format`/`decimals` shows a number (ADR 0049, `Field.Number`). An empty number or date cell is a `nil` pointer in the row (`grid_empty.go`, ADR 0050). The log `<debug>` (`debug.go`, ADR 0051) only with `App.Debug`. The application bar `<appbar>` and styles (`appbar.go`, `theme.go`, ADR 0052): the core has only the basic look (`assets/themes.css`), named styles as a whole (colours, fonts) are in the package `sform/styles` (`looks.go`, `fonts/`), switched on by `styles.Install(app)`, the mechanism `sform.Style`/`App.Styles` in `style.go` (ADR 0066); a new style passes `TestContrast`.
Date and time picker: `picker.go`, the program switches it on through `App.DatePicker` (ADR 0026).
Writing in formatted text (prototype): `rich.go`, `internal/mdedit`, the program switches it on through `App.RichText` (ADR 0027).
Slider `as="slider"` (`slider.go`, shared by `<number>` and `<choice>`) and `<stages>` (ADR 0028). Checklist `<checklist>` (ADR 0029). Matrix `<matrix>` (ADR 0031).
Spelling checked by the browser, opt-in (`spelling`, `spellingswitch`, `spelling.go`, ADR 0033).
Attributes inherited through containers (`inherit.go`, ADR 0034): mode `down` (options) or `lock` (state) on the attribute in the vocabulary;
a new container gets `container: true`, and state is read through `boolProp` (with containers), not `ownBool`.
Program without a Go struct (`program.go`, ADR 0047): `App.AddProgram`, `Program.Listens`/`Handle`, window state in sform, `Window.Get`/`Set`, windows in two steps (`Create`, `Show`, `ShowAndWait`, `CloseWithValue`, the result of a modal window through `closing`), `Validate`, grids (`program_grid.go`: `GridProgram`, a row with a hidden key `Key_`, `programGrid` like the preview grid, `SetRow`/`SetCell`/`Refresh`; columns from the program: `columns="program"`, `Window.SetColumns`, fields `C0`, `C1`… of a row type shared by lists of the same column types, names mapped at the API, ADR 0068), lookup, braces and lists (`program_find.go`: `FinderProgram`, `ValueProgram`, `ItemProgram`, `programLookup`), `UserError.Element`, `destroy`; the window gets a struct from the contract like the preview, and the listened events get procedures `~key~event` in the class's copy of the tree. Text renderer (`text.go`, `layout.go`, ADR 0035): an element draws itself with the hook `drawText` or `drawTextInput` (required of
every element, `TestTextDrawsEveryElement`), golden files of the whole gallery in `sform/testdata/text`; layout numbers shared with the stylesheet are in `layout.go`. File preview `<viewer>` (ADR 0032); `refTo` in the registry says which elements may be pointed to in `refs`.
Window menu `<menu>` (`menu.go`, ADR 0037): group `@top` in the registry, shortcuts as in Delphi, forbidden ones in `reservedShortcuts`, trial on `/play/keys`. Toolbar `<toolbar>` (`toolbar.go`, ADR 0038), hook `press` before `onclick`. The shared events `onclick`/`onenter`/`onexit`/`onhover` are added by the registry (`events.go`, ADR 0045); the page sends only listened ones (`data-sf-on`). A table on screen is `<grid>` and `Grid[R]` (files `grid*.go`, ADR 0044; `table` stays for the database, the HTML tag in the output is still `<table>`). One rule for attributes (`var.go`, ADR 0043): fixed, unless `var` or braces; a window that changes attributes has its own copy of the tree (`Form.clone`), `Control.Set`/`Get`, state checks in `settle` before drawing. Descriptions of elements and attributes in English (`doc`/`docs` at `register`, shared ones in `docs.go`, `TestVocabularyDocs`, ADR 0042 point 7): a new element gets a description. The vocabulary description `Vocabulary` and the schema `schema/sform.xsd` (`vocabulary.go`, `schema.go`, ADR 0042; after a registry change `go test ./sform -run TestSchemaIsCurrent -update`, validation in the separate module `tools/schemacheck`). XSD 1.1 schema with rules (`assert.go`, fields `asserts`/`formAsserts` in `register`, `schema/sform11.xsd`) and checking with it opt-in in the separate module `xsdcheck` (`Enable`, hook `UseSchemaChecker`, ADR 0055); a new parser rule gets an assertion and a case in `xsdcheck`, and tests and `go vet` have to be run in `xsdcheck` too. Standard actions `type` (`action.go`, method `Action`, ADR 0041). Confirmation question `confirm`/`confirmdelete`: `confirm.go`, `Runtime.confirmed` (ADR 0040); `confirmskip` (the field „Nie pokazuj więcej” – "Don't show again", consent in the application settings `~app`, `theme.go`) and the library action `type="askagain"`; answers `confirmanswers`, `confirmyes`, `confirmno`; the same from the program with one call `Window.Ask(Question) Response` (point 24: sets `Answers`, own `Choices`, field `Reason`, `Skip`; the safe answer last, default and under Esc; `Kind: "delete"` with `Subject` and library texts, point 25). Closing the last page: `App.LastPageClosed`, presence stream `~presence` (`presence.go`, one connection per browser through Web Locks in `window.js`, ADR 0053). `App.QuitCloses`: `quit` closes the browser window (`close` in the response, navigation through `location.replace`, ADR 0052 point 8); `<close confirm>` asks, and consent closes in the answer event of the question window (hook `answered`, `askThen`, point 9). Preview under a public name only with an explicit `Preview.Guarded` (the caller guards access, an exception to K5, ADR 0062). Sign-in with the program's own window: `App.Guard`, `App.SettingsOwner`, `Window.Restart` (ADR 0058). Split `<split>` (`split.go`, the position of the boundary through the `open` mechanism) and status bar `<status>` (`status.go`, group `@bottom`), ADR 0039.
QMS controls (ADR 0056, awaiting approval): deadline `due` on `<date>` (`due.go`), `<links>`, `<lifecycle>` (stages shared with `<stages>`: `stageList`, `stagePath`), `<diff>` (word-by-word differences in the library), `<measurements>` (the result is judged on the server, `rt.force` after a change), `due` on a date column, `<tiles>`, `<comments>`, `<causes>` (shared parts of lists with event buttons in `parts.go`); wizard `<wizard>`/`<page>` (`wizard.go`, ADR 0057, approved: the only content of the window through `window` in the registry, steps switched by visibility, step header and footer as parts replaced separately by `renderer.part`, `closeWith`, Cancel with data entered asks first); examples `cmd/sformdemo/gallery/qms-*` in a separate group of `/play/`; a button inside an element calls its event through `data-sf-act`/`data-sf-arg`, an element made of several fields assembles its value through `data-sf-collect`/`data-sf-part`. Preview data is written in ASCII (`TestRandomForms`). A scrolled area has a permanent scrollbar and a shadow at the edge (ADR 0060, end of `sform.css`): add a new area to the list there, without `scrollbar-color`/`scrollbar-width`. Domain controls (`<measurements>`, `<causes>`) have `domain: "qms"` in the registry, sit in their own file and reach the core only through the list `sform/testdata/domain-api.txt` (`TestDomainBoundary`, ADR 0059); a new domain control also gets `domain`.
Form data `*.sdata.xml` (`data.go`, `data_window.go`, ADR 0061): `<data xmlns="urn:polestorm:sform:data" at>` with `<value name>`, file contents at the end in `<content id>` with the reference `contentref` and `size`; the shape of a value follows from the control's Go field (lookup, rows, one value or lower-case fields), so a new control needs nothing; every gallery example has a `.sdata.xml` file (checked by `TestGalleryDataRoundTrip`: the data comes back byte for byte; starting point from the preview: `go run ./cmd/sform data PLIK.sform.xml`); a preview without data draws from `Preview.SampleData` (`preview` hooks invent the data as a document, point 17), `/play/` shows it in the tab „Dane” (Data); the data schema from the form `DataSchema` (`data_schema.go`, test in `xsdcheck`). Chart `<chart>` (`chart.go`, ADR 0065): columns as in `<calendar>` (the first gives labels, the rest are number series, `Number` is set by `checkChart`), the value as in a grid through `rowsValue`; step 1 is a substitute table, the hook `App.Chart` only in step 3.
`<history>`, `<signature>` and value changes (`snapshot.go`, ADR 0030): a new control whose value is not plain
text provides a `said` hook. Shared parts of elements in `parts.go` (after the DRY review, `docs/external/code-review-dry-2026-12-23.md`): a number from the page only through `eventIndex`, the "accepted events" notation through `r.clickable`/`partOpen`, a box with a title `partBox`, the state of composite fields `sentOpen`/`decodeSent`, a control's value `of[T]`, binding `bindCtl[T]`/`bindExt[T]` (`controls.go`), a field with rows `boundField` and `missingField`. Start with `docs/adr/README.md`,
`docs/adr/0001-scope-and-acceptance.md`, `docs/roadmap.md`, `docs/examples.md`, `docs/adr/open-questions.md`.

## MVP readiness criteria (summary of ADR 0001)

| # | Criterion | Where measured | ROADIE |
|---|---|---|---|
| K1 | file checked without the program, error with a code and a line | tests | R |
| K2 | the same file and values give the same HTML byte for byte | golden-file tests | D |
| K3 | a mismatch between the program and the form detected at start | tests | R |
| K4 | the program decides the state, not the page | tests | I |
| K5 | event server only local and with a token | tests | I |
| K6 | hostile input without panic, limits, fuzzing ≥ 24 core hours per fuzzer | tests, stations | I |
| K7 | every control in its own area | review, layout test | E |
| K8 | standard library and go*go modules from a tag (ADR 0067), no cgo | `TestDependencies`, CI | I |
| K9 | the nonconformity report according to QMS passes all stages without workarounds | `sformdemo` | O |
| K10 | README and documentation according to the family rules | review | O |

After each step add a measurement to `docs/testing.md` and update `docs/roadmap.md`.

## Agreed with Michał — do not change without him

Full text in ADR 0002–0006; the mark **[U]** is an agreed decision, **[P]** a proposal by Claude awaiting confirmation.
The most important:

- the format is its own XML, not HTML; the file contains no look and no expressions; the renderer is replaceable;
- sform does not know Go: the names in the file are a declaration, the program adapts to them; one name (`name`),
  a value from the program in braces;
- an element is a kind of control, an attribute is an option; new attributes are opt-in and name a function or an intent
  with a value from a named list, never a look;
- the program decides the state; the page only inserts the HTML it receives; our own script, no HTMX;
- every control is a separate subproject in this repository; the grid is a separate component (ADR 0012);
- the format is not tied to Go; `gosformgo` is the name of the implementation.

## How we work

- a new element is a new file with `register(...)`; the core does not name any element (`TestCoreNamesNoElement`);
- test first, then code; every accepted requirement in `requirements/` has a test with `REQ:`;
- repository `github.com/polestorm/gosformgo` (private since 2026-12-15); commit and push only at the owner's
  request;
- **the shared rules of the go*go family** are in the global `~/.claude/CLAUDE.md` and are not repeated here;
- no measured comparison with competitors (ADR 0001 point 3);
- HTML golden files in `sform/testdata` are changed with `go test ./sform -update` and a review of the difference;
- the trial on ksefbridge only in a separate git worktree; we do not touch `main` of ksefbridge;
- GoGridGo (`../controls/gogridgo`) and `gosettingsgo/form` we read, we do not change.
