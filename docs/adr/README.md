# Decisions

The agreed decisions from the owner's conversation with Claude (session "GUI", 2026-12-14 and 2026-12-15) were first one file
with points numbered from 1 to 29. When the repository was created (2026-12-15), the file was split into ADRs without changing
the content; the point numbers stayed, because the code, the tests and the decisions themselves refer to them.

| ADR | Topic | Points |
|---|---|---|
| [0001](0001-scope-and-acceptance.md) | scope, plan, MVP readiness criteria | — |
| [0002](0002-format.md) | format: its own XML without a look, the name | 1–5 |
| [0003](0003-form-and-program.md) | the form and the program: names as a contract | 6–13a |
| [0004](0004-vocabulary-and-syntax.md) | vocabulary and syntax; grid (19), controls as subprojects (19a), panels (19b) | 14–22 |
| [0005](0005-behaviour.md) | write-back, validation, delay, our own script | 23–27a |
| [0006](0006-designer.md) | graphical designer | 28–29 |
| [0007](0007-gogridgo.md) | GoGridGo and the sform grid | — |
| [0008](0008-decimal-and-time.md) | decimal number and date on the program side | — |
| [0009](0009-secret-file-document.md) | password, file choice, longer text; script fragments | — |
| [0010](0010-app-windows-progress-themes.md) | program with many forms, modal windows (opt-in `App.ModalOverForm`: a window over an image of the form), progress, themes | — |
| [0011](0011-sessions.md) | form instances with an identifier; many users, `Ask`, "start over" | — |
| [0012](0012-grid-component.md) | grid component: notation, attribute names, contract, stages | 19 |
| [0013](0013-lookup.md) | lookup `<lookup>`: list columns in the file, `Lookup[R]`, behaviour | 6 |
| [0014](0014-files.md) | attachments `<files>`: file list, opening, removing | 6 |
| [0015](0015-tree.md) | tree `<tree>`: key and parent, `Tree[R]`, bad data | 6 |
| [0016](0016-calendar.md) | month plan `<calendar>`: entries in days, `Calendar[R]`, day and entry events | 6 |
| [0017](0017-focus-and-preview.md) | cursor after opening (`focus`, `SetFocus`), preview without a program, controls page | 6 |
| [0018](0018-icons.md) | icons given by meaning, drawings from the Lucide set | 6 |
| [0019](0019-validation.md) | value checks: when, formats, messages, default button and cancelling | 9 |
| [0020](0020-lists.md) | list to arrange `<sortlist>` and two panels `<transfer>` | 8 |
| [0021](0021-markdown-note.md) | Markdown in a note, the program plugs in the converter; diagram `format="mermaid"` through the same converter (point 9) | 7 |
| [0022](0022-dialogs.md) | dialog windows `RegisterDialog`, `result` on a button | 6 |
| [0023](0023-opened-parts.md) | open tab and collapsed group: the instance's memory and the pin | 6 |
| [0024](0024-number-meaning.md) | meaning of a number: `format="money"` and `format="quantity"` | 6 |
| [0025](0025-markdown-field.md) | text field with formatting: bar and Markdown preview | 8 |
| [0026](0026-date-picker.md) | own date and time picker, switched on by the program | 8 |
| [0027](0027-rich-text.md) | writing in formatted text, source on request (prototype) | 8 |
| [0028](0028-slider-and-stages.md) | slider `as="slider"` and course of stages `<stages>` | 8 |
| [0029](0029-checklist.md) | checklist `<checklist>`: answers and comments | 8 |
| [0030](0030-history-and-signature.md) | record history, value changes (`Snapshot`, `Changes`) and signature | 8 |
| [0031](0031-matrix.md) | matrix `<matrix>`: rating from two scales, levels and their meaning | 6 |
| [0032](0032-viewer.md) | file preview `<viewer>`: PDF, image, text | 5 |
| [0033](0033-spelling.md) | spell checking by the browser, opt-in, user switch | 7 |
| [0034](0034-inherited-attributes.md) | attributes inherited through containers: options downwards, state locks | 5 |
| [0035](0035-text-renderer.md) | text renderer: ASCII and Unicode, responsive layout, copying (stages) | 10 |
| [0036](0036-pascal-procedures.md) | form procedures in Pascal (gopasgo): two files as in Delphi, host records; abandoned 2026-12-30, window programs are written in slogic | 7 |
| [0037](0037-menu.md) | window menu `<menu>`/`<submenu>`/`<menuitem>`, shortcuts as in Delphi (Ctrl is ⌘ on a Mac), forbidden shortcuts, trial `/play/keys` | 9 |
| [0038](0038-toolbar.md) | toolbar `<toolbar>`/`<tool>`: icons only, wrapping, only at the top, toggle button | 8 |
| [0039](0039-split-and-status.md) | window split `<split>` with a movable boundary and status bar `<status>`/`<cell>` | 7 |
| [0040](0040-confirm.md) | confirmation question: `confirm` on a button, menu item and toolbar item, `confirmdelete` on a file list and a grid; one question call in the program `Window.Ask(Question)` (point 24), question about removal `Kind: "delete"` with `Subject` (point 25) | 7 |
| [0041](0041-standard-actions.md) | standard actions: `type="save|delete|new|cancel|first|prior|next|last"` on a button, menu item and toolbar item, method `Action` | 3, 7 |
| [0042](0042-vocabulary-and-schema.md) | public description of the vocabulary `Vocabulary` (events, attribute conditions, palette group `Category`, point 8) and XSD schema `schema/sform.xsd` | 1, 8 |
| [0043](0043-var.md) | one rule for attributes: fixed, unless `var="…"` or braces | 1, 3, 4 |
| [0044](0044-grid.md) | `<grid>` instead of `<table>`: one word for a table on screen, `table` stays for the database | 19 |
| [0045](0045-shared-events.md) | shared events `onclick`, `onenter`, `onexit`, `onhover`; the page sends only listened ones, container in the contract | 18 |
| [0046](0046-layout.md) | layout: `layout`, `fixed`, `captions`, `<group as="family\|area">`; `caption` instead of `label`; without `panels`, `tabs`, `fields` | 2, 4, 19b |
| [0047](0047-dynamic-program.md) | program without a Go struct (slogic, *pas): `App.AddProgram`, `Program.Listens`/`Handle`, window state in sform, `Window.Get`/`Set`, windows in two steps, grids (`GridProgram`), lookup, braces, lists, `UserError.Element`, `destroy` | 13, 45 |
| [0048](0048-field-tools.md) | field tools `tools="copy clear"`: the library does the copying and clearing, inherited through containers and `<form>` | 4, 34 |
| [0049](0049-column-number-format.md) | number in a column without `type`: `format="money\|quantity"` and `decimals`, without look patterns; the column requires a number | 4, 24 |
| [0050](0050-empty-cells.md) | empty number and date cells: a pointer in the row, `nil` means empty; a program without a Go struct gets and gives `nil` | 12, 47 |
| [0051](0051-debug-log.md) | debug log `<debug lines>`: only with `App.Debug`, lines through `Window.Debug` | 4, 17 |
| [0052](0052-appbar-themes.md) | application bar `<appbar>` (name, version, `<user>`, `<themes>`, `<close>`), styles built into the library (since ADR 0066 in the package `sform/styles`) | 4, 17 |
| [0053](0053-last-page-closed.md) | `App.LastPageClosed`: the program learns that the last page of the application was closed | 17 |
| [0054](0054-apps-and-studio.md) | survey: applications in sform and an editor written in sform with Pascal (frames, code, preview, property list) | — |
| [0055](0055-xsd11-schema-check.md) | XSD 1.1 schema with the parser's rules (`schema/sform11.xsd`) and checking with it as opt-in in the separate module `xsdcheck` | 1, 8 |
| [0056](0056-qms-controls.md) | controls for QMS.Studio: deadline `due`, `<links>`, `<lifecycle>`, `<diff>` (awaiting approval); further measurements | 1 |
| [0057](0057-wizard.md) | wizard `<wizard>` with steps `<page>`: the only content of the window on a grey background, progress, footer with `App.HelpLink`; approved 2026-12-22 | 1 |
| [0058](0058-sign-in-window.md) | sign-in with the program's own window: `App.Guard`, `App.SettingsOwner`, `Window.Restart`; a SLOGIC order | 1 |
| [0059](0059-domain-controls.md) | domain controls: the field `domain` and a boundary test now, modules, an extension API and namespaces once the condition is met | 1 |
| [0060](0060-hidden-content.md) | content outside the view: scrollbar always visible (`App.SystemScrollbars` switches it off) and a shadow at the edge | 1 |
| [0061](0061-form-data.md) | form data in XML (`*.sdata.xml`, `<value name>`), separate from the template; step 1: reading, writing, preview and gallery | 1 |
| [0062](0062-guarded-preview.md) | `Preview.Guarded`: preview under a public name when the caller guards access (an exception to K5, preview only) | 1 |
| [0063](0063-file-browser.md) | own file and directory choice window with `io/fs.FS` adapters; survey, postponed | 1 |
| [0064](0064-print.md) | print as a third renderer (HTML for printing), attribute `print`, modes card/blank/sheet, PDF through the module `gosformgo/pdf` (gopdfgo), opt-out in programs; proposal | 1 |
| [0065](0065-chart.md) | chart `<chart>`: values as in `<grid>` from `*.sdata.xml`, a chart from the rows of a grid (`source`, to be assessed), drawing through `App.Chart`, without it a table; accepted, step 1 implemented | 1 |
| [0066](0066-styles-package.md) | styles as a whole in the package `sform/styles` (colours, fonts, icons), `styles.Install`, `sform.Style` and `App.Styles`; the core with the basic look; 7 new styles | 1 |
| [0067](0067-godecimalgo.md) | `sform.Decimal` is the type from `godecimalgo` v0.1.1 (up to 200 digits, `Quo`/`Round` with a rounding mode, no `==`), the core's first dependency; a program result rounded to the field's places | 1 |
| [0068](0068-program-columns.md) | a grid whose columns the program gives at run time: `columns="program"`, `Window.SetColumns`, read-only, no saved layout, rows without keys allowed, limits 500 columns and 4096 type lists; accepted, implemented 2026-12-31 | 1 |

Questions without a decision: [open-questions.md](open-questions.md). Form examples: [../examples.md](../examples.md).
