# Plan

Order and scope: ADR 0001. We update the column "State" after every step.

| Step | Scope | State |
|---|---|---|
| 0 | prototype: parser, HTML renderer, events through the local server, temporary table, panels | done 2026-12-14 and 2026-12-15 |
| 1 | repository in the family layout, ADRs, requirements with a coverage test | done 2026-12-15 |
| 2 | controls in separate areas (point 19a) | done 2026-12-15 |
| 2a | number and date types on the program side (ADR 0008) | done 2026-12-15 |
| 3 | password, file choice, longer text (ADR 0009) | done 2026-12-15 |
| 3a | transitions between forms, modal windows, progress, themes (ADR 0010) | done 2026-12-15 |
| 3b | form instances with an identifier, owner, limits, `Ask`, "start over" (ADR 0011) | done 2026-12-15; pin and user settings together with step 4 |
| 4a | browse grid: sources, opt-in columns, selection, actions, pages, sorting (ADR 0012) | done 2026-12-15 |
| 4b | column filter; settings store (`App.Settings`), user columns, pin and default settings | done 2026-12-15 |
| 4b+ | controls page (`sformdemo`, address `/play/`): index, file editor, working preview, themes (ADR 0017) | done 2026-12-15 |
| 4c | editing in the grid: `editable`, `insertable`, `deletable`, modes `row` and `always`; end of the temporary notation | done 2026-12-15 |
| 4d | summary row (`summary`) and selecting many rows (`multiselect`); CSV export and a list of values in the filter postponed beyond step 5 | done 2026-12-15 |
| 4e | nonconformity report according to QMS in `sformdemo`: one record, four stages; gaps of the format in `open-questions.md` | done 2026-12-15 |
| 5 | trial on ksefbridge: settings, certificate, invoice list | abandoned 2026-12-15, replaced by step 4e |
| 6 | ASCII/Unicode text renderer (ADR 0035): stage 1 core and basic elements; stages 2–4: the rest of the elements, `/play/` and `sform text`, copying to the clipboard | stages 1–4 done 2026-12-17 |
| before v0.1.0 | window menu `<menu>` with shortcuts (ADR 0037) | done 2026-12-17; waiting for Michał's trial of the shortcuts on `/play/keys` (Mac, Windows) |
| before v0.1.0 | `sform schema`: XSD derived from the registry, with a currency test (ADR 0004 point 22) | — |
| before v0.1.0 | toolbar `<toolbar>` (ADR 0038) | done 2026-12-17 |
| before v0.1.0 | window split `<split>` and status bar `<status>` (ADR 0039) | done 2026-12-17 |
| before v0.1.0 | browsing a lookup list in a window, `<lookup browse="dialog">` (ADR 0013 point 9) | done 2026-12-18 |
| before v0.1.0 | confirmation question `confirm`, `confirmdelete` (ADR 0040) | done 2026-12-18 |
| before v0.1.0 | standard actions `type` and the method `Action` (ADR 0041, SLOGIC's request) | done 2026-12-18 |
| before v0.1.0 | XSD schema from the registry `sform schema` and the vocabulary description with events (ADR 0042) | done 2026-12-18 |
| before v0.1.0 | reason window `AskReason` (ADR 0022 point 6) | done 2026-12-18; since 2026-12-23 `Window.Ask` with `Reason` (ADR 0040 point 24) |
| before v0.1.0 | one rule for attributes: `var`, `Set`/`Get` (ADR 0043) | done 2026-12-18 |
| before v0.1.0 | `<grid>` instead of `<table>`, `Grid[R]` instead of `Table[R]` (ADR 0044, SLOGIC's request) | done 2026-12-19 |
| before v0.1.0 | shared events `onclick`, `onenter`, `onexit`, `onhover` and the container in the contract (ADR 0045, Michał's request through SLOGIC) | done 2026-12-19 |
| before v0.1.0 | layout `layout`/`fixed`/`captions`, `<group as>`, `caption` instead of `label`, without `panels`/`tabs`/`tab`/`fields` (ADR 0046) | done 2026-12-20 |
| before v0.1.0 | program without a Go struct (ADR 0047): step 1 — `Program`, `Listens`, `Handle`, `Window.Get`/`Set`, check at start; steps 2–4 — windows in two steps and the result in its type, grids, finders and braces | steps 1–4 done 2026-12-20 |
| before v0.1.0 | field tools `tools="copy clear"` on `<edit>` (ADR 0048); later the same tools for `number`, `date` and other fields | done 2026-12-20 (`<edit>`) |
| before v0.1.0 | form data `*.sdata.xml` (ADR 0061): step 1 — reading, writing, `Window.Data`/`LoadData`, `Preview.Data`, data files of the gallery and the tab „Dane” (Data) on `/play/`, XSD 1.1 schema of the data from the form, `sform data`/`dataschema`/`check` with data; next `<data>` in the form file | step 1 done 2026-12-22 |
| after v0.1.0 | an initial sform from a Go struct, one-off, and functions copying between the model and the form (ADR 0003 points 11–12), one tool | — |
| v0.1.0 | fuzzing (24 core hours per fuzzer) and the release | done 2026-12-30 |
| after v0.1.0 | a grid whose columns the program gives, `columns="program"` and `Window.SetColumns` (ADR 0068, for slogic browsing a database it does not know) | done 2026-12-31; fuzzed and released in v0.2.0 on 2027-01-01 |
| later | after the release the designer as a design mode in the HTML renderer, keeping the comments and formatting of the file (ADR 0006 point 29) | — |

## State of the MVP criteria (ADR 0001)

| # | State on 2026-12-15 |
|---|---|
| K1 | met in the prototype (`TestErrors`) |
| K2 | met for the customer and invoice forms |
| K3 | met; binding through reflection at start, not at compile time (ADR 0003 point 10, decision of 2026-12-17) |
| K4 | met for controls and cells of the temporary table |
| K5 | met |
| K6 | in progress (2026-12-17): limits in the parser, fuzzers `FuzzForm` and `FuzzEvent`, tests of random forms and events; a 24 core-hour campaign on `8ed7cb1` for `FuzzForm` and `FuzzEvent` with no findings (`docs/test-log.md`); missing: `FuzzFormats` and a campaign on the current code; met on 2026-12-30: all five fuzzers have 24 core hours without findings on the released code (`docs/test-log.md`) |
| K7 | met (`TestCoreNamesNoElement`); the stylesheet and the script have fragments of elements |
| K8 | met |
| K9 | met (2026-12-16): the record passes all stages in `sformdemo`, with approval by a reason and a password (ADR 0022) |
| K10 | README in the family layout (2026-12-17): weaker sides, a program example checked by running it, Status with fuzzing, test corpus, no comparison with a pointer to the methodology; waiting for Michał's review |

## Code layout (since 2026-12-15)

Package `sform`. The core does not name any element; it reads the registry.

- core: `element.go` (registry, element description, shared attributes), `sform.go` (parser, contract), `html.go`
  (HTML renderer: page skeleton, label, error, control wrapper), `runtime.go` (binding, events,
  local server), `skeleton.go`, `controls.go` (`Control`, `Panel`), `errors.go`, `assets/sform.css`, `assets/sform.js`;
- an element in its own file: `edit.go`, `number.go`, `date.go`, `check.go`, `choice.go`, `button.go`, `note.go`,
  containers `tabs.go`, `fields.go`, `group.go`, `panels.go`, `row.go`, `buttons.go`, and `grid.go`
  (temporary table) and `file.go`; fragments of the stylesheet and the script in `assets/` under the element's name.

A new element is a new file with `register(...)`; files of the core and of other elements do not change. An element's
script (`assets/grid.js`, `assets/file.js`) uses `window.sform`, which the core exposes.

## What the prototype contains

- `vocabulary.go`: the vocabulary of elements and attributes in a Go table (instead of the XSD from point 22). It covers `form`, `tabs`,
  `tab`, `fields`, `group`, `row`, `buttons`, `note`, `button`, `edit`, `number`, `date`, `check`, `choice`, `item`,
  `grid`, `column`. Actions, menu, toolbar, status bar and splitter are outside the vocabulary, so form
  9.3 is still rejected; the invoice form 9.2 passes.
- `sform.go`: `Parse` returns the tree and the contract (fields, event procedures, values and sources required from the program);
  errors have a fixed code and a line number.
- `html.go`, `assets/sform.css`: the renderer and the only stylesheet. Without values from the program it gives a preview (point 6).
- `cmd/sform`: `check`, `contract`, `render [-data wartości.json] [-o plik.html]`.
- `testdata/`: forms 9.1 and 9.2, sample values, golden HTML.

Events through the local server (added 2026-12-14):

- `controls.go`: types of the program side (`Edit`, `Number`, `Date`, `Check`, `Choice`, `Button`, `Note`, `Panel`),
  each with the state `Visible`, `Enabled`, `ReadOnly`, `Error`. Code is written as in Delphi: `f.NIP.Value`,
  `f.Name.Error = "…"`, `f.Status.Visible = true`.
- `runtime.go`: `Bind(form, &struktura)` checks at start whether the struct has a field for every name and a method
  for every procedure, values in braces and sources; it reports all the gaps at once. `Handler()` serves the page,
  the stylesheet, the script and the event endpoint; it answers only on a local address, and an event requires a token from the page.
- Course of an event: the page sends the current values of all controls and the state number; the program accepts
  the values (it rejects a change of a hidden, disabled or read-only control and an item outside the list), calls `onchange`
  for every changed control, then `onclick`, and sends back the HTML of only those controls that changed, and
  the changes of container visibility. An outdated state number and a failure of a procedure end with the whole form being sent.
- `assets/sform.js` (about 150 lines): collects values, sends events in turn, inserts the HTML it receives and
  restores the focus. It draws nothing itself. Modes `commit` and `typing`, Enter runs the default button, Esc
  the cancel button, a busy indicator after 0.25 s, only the clicked button is blocked (points 23, 24, 27).
- `skeleton.go`, `sform skeleton`: prints a Go struct and empty methods from the form's contract (the seed of point 10).
- `cmd/sformdemo`: the customer and invoice forms with procedures in Go; `go run -C cmd/sformdemo .`, then
  http://127.0.0.1:8765/. Checked in Chrome: switching company/person, tidying and checking the NIP,
  an error at a field, saving with Enter; in the invoice selecting a row, recalculating the value of lines and the summary,
  adding and removing lines, an error in a cell, the appearance of the rate and the split payment panel.

What the prototype still does not do: binding is through reflection and checked at start, not at compile time
(point 10 assumes a generated interface); masks `mask` are not supported yet (the remaining checks: ADR 0019); there are no
actions, menus, modal windows or opening of a form from a form; one program is one window
and one state (reloading the page shows the same state).
