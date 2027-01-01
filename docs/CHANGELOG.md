# Changelog

## Unreleased

## v0.2.0 (2027-01-01)

- A grid whose columns the program gives while the window is open (ADR 0068): `<grid columns="program">` and
  `Window.SetColumns` with `Column{Name, Caption, Type, Width}`. Such a grid is read-only and its layout is not
  saved. A row may have no key. `SetColumns` starts sorting, filters and the page again; there are limits of
  500 columns and 4096 lists of column types.
- A grid of a program without `<column>` and without `columns="program"` is now an error when the form is added;
  before, it showed only the hidden key of the rows.

## v0.1.0 (2026-12-30)

The first release. Release tags are signed from this one on.

- `godecimalgo` v0.1.1: `Mul`, `Quo` and `Round` panic on a scale that does not fit an `int` and on an unknown
  rounding; form numbers of up to 200 digits never reach either. A program that builds a number with
  `NewDecimal` and an extreme scale, or passes a value outside the `Rounding` constants, can reach them.
- The text of a `<number>` whose unit is wider than the field cuts the unit, so the line keeps its width (found by
  `FuzzForm`). Rewriting a numbered list from 999999999 no longer numbers later points past nine digits, which
  turned them into a paragraph (found by `FuzzRoundTrip`).
- A text line ending in a bare backslash is no longer taken as the header of a table under it, as in gomdgo; the
  table that followed it was rewritten as a list (found by `FuzzRoundTrip` on 312145b).
- `lines` on `<edit>` and `<debug>` is at most 100, and `decimals` on `<number>`, a grid column and
  `<measurements>` at most 200; a larger value is `sform.bad-value` with its line. Before, a large `lines` kept the
  text view busy for seconds (found by `FuzzForm` on 312145b). `AttributeInfo.Max` gives the bound of an integer
  attribute, and the schemas carry it as `maxInclusive` (ADR 0042 point 9).
- A button caption no longer breaks on its own: a button short of room moves to the next line whole. A `|` in
  the caption breaks it where the author wants and `||` is a `|` itself; a caption from the program is shown as it
  is (ADR 0041 point 10).
- Fuzzer `FuzzData`: any form data document (`*.sdata.xml`) on every gallery form. A document either fails with
  coded errors and lines, or writes back to a document that reads and writes again byte for byte, and loads into
  the form without a panic (SAFE-003). The demo binary is no longer kept in git.
- `Window.Get` and `Window.Set` read and set the file of a `<file>` field and of a `<viewer>` as a
  `sform.Attachment`; nil is no file. A viewer with `from` shows the user's choice and refuses `Set` with
  `sform.conflict` (ADR 0047 point 4).
- `<viewer>` shows SVG pictures as images. Opened on its own, an SVG file is served with a sandboxing
  `Content-Security-Policy`, so a script in it does not run (ADR 0032 point 3).
- **`sform.Decimal` is now the type of `github.com/polestorm/godecimalgo`**, the first dependency of the core
  (a released, signed tag). A number holds up to 200 digits (`sform.MaxDigits`) instead of 18, multiplication is
  exact, and only division by zero panics. Breaking: `Quo` and `Round` take a rounding, e.g.
  `d.Round(2, sform.HalfAway)`, which gives what the old type did. `==` on a `Decimal`, and on a struct holding
  one, no longer compiles; compare with `Equal` or `Cmp`. A `Decimal` is written to JSON as text (ADR 0067).
- A program result with more decimal places than its `<number>` field is rounded in the field itself: at once
  by `Window.Set`, so `Get` in the same event returns the rounded value, and before drawing for a value written
  straight to `Number.Value`. The program reads back what the user sees (ADR 0067 point 6).
- A `<button cancel="true">` without an icon shows the cancel icon, as the safe answer of a question window does
  (ADR 0041 point 9).
- `ElementInfo.Category` gives the group of an element in the palette of an editor, one of `sform.Categories`
  (`fields`, `layout`, `actions`, `views`, `records`, `window`); parts of other elements have none (ADR 0042
  point 8).
- **Styles are whole and live in the package `sform/styles`**: colours, fonts and the files they point to.
  `styles.Install(app)` adds all of them; `sform.Style` and `App.Styles` are the mechanism. The core keeps only
  the basic look (system, light, dark): `coffee`, `rainy-day`, `storm`, `graphite` and `laboratory` moved to the
  package, so a program that used them adds `styles.Install`. The fonts moved from the demonstration program into
  the package. Seven new styles: `red-herring`, `white-elephant`, `silver-lining`, `blue-sky`, `rose-coloured`,
  `red-tape`, `smoke-and-mirrors`. Every style passes a WCAG 2.2 contrast test (ADR 0066).
- `<note format="mermaid">` shows a Mermaid diagram without Markdown around it. The program's Markdown converter
  draws it as a mermaid code block, so no new hook is needed (ADR 0021 point 9).
- **One call for every question of a program: `Window.Ask(Question) Response`.** It replaces `Window.Ask(text,
  answers...)`, `Window.Confirm`, `Window.Choose` and `Window.AskReason`, which are gone. `Question` gains
  `Choices` (own answers, up to four, the last one safe) and `Reason` (a required reason field); `Response` holds
  `Reply`, `Choice` and `Reason`. The safe answer is now always the last button and the one Esc gives, also with
  own answers: the old `Ask` gave the first one. The reason window has a title, a kind and button icons like the
  question window (ADR 0040 point 24).
- `Question.Kind` `"delete"` asks before something is removed: a warning with a bin on the consent, and the
  question ("Delete?") and the answers ("Delete", "Keep") filled in when left empty. `Question.Subject` names the
  thing in its own line. `confirmdelete` of a form file uses the same kind, so without own texts it now answers
  "Delete" and "Keep" instead of "Yes" and "No" (ADR 0040 point 25).
- Pages say when their script is blocked or did not load: a bar asks to allow scripts and reload, and the form
  fades (ADR 0010 point 11).
- `App.ModalOverForm` shows modal windows over a still picture of the form that opened them, under a light shade
  set by `--sf-modal-shade` (ADR 0010 point 10).

- Clean-up after the external DRY review (`docs/external/code-review-dry-2026-12-23.md`), batch A: shared helpers
  for duplicated code (a data field read twice, grid sorting, the grid and tree message row, the HTTP answers
  "busy", JSON and the stylesheet, the changed fields of a signature), a dead condition removed and the Markdown
  editor's line ending replacer built once. `sform render` and `sform text` with `-o` now open the output file
  before reading the form, like the other commands. No other change in behaviour.
- Batch B of the same review: one reader of the position numbers a page sends with an element event (only digits
  within what the program showed: a sign or `+` that `strconv.Atoi` let through is now refused), one place that
  records whether an element's events are accepted, one frame with a title for elements without events, and one
  pair of functions for the state that elements made of several fields send back (`data-sf-text`).
- Batch C: the file and `Control.Set` check an attribute value with one set of rules, so `Set` now reports a bad
  name with the same longer message as the file; an empty number or date still clears the attribute in `Set`. The
  Markdown editor reads a link label the CommonMark way everywhere: a label with an unescaped `[` is not a link
  definition, so such a line is now an ordinary paragraph. A lone CR in a note or in text drawn with characters
  ends the line, like CRLF.
- Batch D: the "missing field" messages for a grid, lookup, calendar, tree and chart have one shape, `missing
  field: Rows sform.Grid[R], where the struct R has the fields: …`; the rest is internal (one generic accessor
  and binder for controls, one call of event procedures, one drawing of check boxes and radio buttons, one way of
  naming types in the data schema). Radio buttons, check boxes and matrix headings write the item hint the same way.
- `Control.Set` and `Window.Set` on an attribute the control keeps in a program field now change that field, so
  the window shows it: `text` and `tone` of a status cell, `down` of a toolbar button and `pagesize` of a grid;
  `Get` gives what the field holds (ADR 0043 point 11).
- The demonstration draws Mermaid diagrams in Markdown notes: its converter hands ```mermaid blocks to gomermaidgo
  v0.3.3 through gomdgo's code block hook, and the sample "Diagram" shows a flowchart and a state diagram. The
  library itself gains no dependency (ADR 0021 point 8).
- Buttons drawn by controls show the icon of their action too: Remove and Add files of `<files>`, Clear filters of a
  grid, Stop of a progress bar, Open and Download of a viewer (ADR 0041 point 8).
- Every question window has a copy button in its top right corner: it puts the title, the question, the file name
  and the answers on the clipboard as text (ADR 0040 point 23).
- Buttons, menu items and toolbar buttons with a standard action (`type`) show its icon without an `icon`
  attribute: `save`, `delete`, `new`, `cancel`, `prior`, `next`, `first`, `last` (two new drawings) and `askagain`.
  An own `icon` wins and `icon="none"` takes it away (ADR 0041 point 7). The buttons of a question window show the
  icon of their role: consent, refusal, cancelling, and a bin for consent to a removal (ADR 0040 point 22).
- Every question window shows the picture of its kind: `confirm` is a question, `confirmdelete` a warning, and an
  empty or unknown `Question.Kind` (also in `Window.Ask`) is a question, or information for a message with one
  button (ADR 0040 point 21).
- `confirmdelete` on `<files>` now shows the name of the file to be removed under the question, so the user sees
  which file the question is about (ADR 0040 point 20). A kept "Don't show again" consent still covers the whole list.
- `Window.Choose(Question) Reply` and the new `Question` fields `Title`, `Kind` (`info`, `warning`, `error`,
  `question`) and `Cancel`, with the answer sets `ok` and `yesnocancel`; the reply is `ReplyYes`, `ReplyNo` or
  `ReplyCancel`. Esc now presses the default, safe answer of every question window (ADR 0040 point 19).
- `<chart>` and `sform.Chart[R]` (ADR 0065, step 1): a chart of rows whose first column labels the axis and whose
  other columns are series of numbers; `kind` is `bars`, `line`, `trend` or `control`, a control chart has one series
  and the limits `center`, `lower` and `upper`. Its value has the shape of a grid value, so it is saved and read in
  `*.sdata.xml`. Until a program draws charts it shows the same data as a read-only table, on the page and in text,
  with values outside the limits marked.
- `Preview.SampleData` makes up the sample values a preview shows without a data document, as a `Data` that can be
  saved as a form's first `*.sdata.xml`. `Preview.Run` without `Data` now runs on exactly these values, so a preview
  always draws from a data document (ADR 0061 point 17). `sform data` uses `SampleData`.
- Loading data matches the names of values and fields exactly, as the data schema does: `action` for the field
  `Action` is an error with the code `sform.data-name`, and so is the name of the Go field.
- `Preview.Guarded`: a caller that guards access itself, such as an editor behind its own accounts, lets the
  preview answer under a public host name. Without it a preview still serves only the local machine; the page
  token is still needed for every event (ADR 0062).
- `<wizard>`: Cancel asks "Discard what was entered?" first when the user has entered something; No, the default,
  keeps the wizard open (ADR 0057, now approved).
- Descriptions in the vocabulary: `ElementInfo.Doc`, `AttributeInfo.Doc` and `AttributeInfo.ValueDocs`, in
  English, for editors that explain attributes as they are typed; the XML schemas carry the same text as
  `xs:documentation`. Every element and every attribute is described. `AttributeInfo.Default` now also gives the default
  of some listed values, such as `as="field"` and `editing="row"`.
- Form data documents (`*.sdata.xml`, ADR 0061): the values of a form kept apart from the form, in XML in the
  namespace `urn:polestorm:sform:data`. `<value name="…">` holds a plain value, a list of `<item>`, a record of
  `<field name="…">` or rows (`<row>`; a tree nests its rows). `ReadData` reads one, `Data.WriteTo` writes it in a
  fixed layout, `Window.Data` takes the values from a window and `Window.LoadData` puts them back; `Preview.Data`
  runs a preview on given values instead of made-up ones, including values in braces, lists and the records a lookup
  finds. `at` on `<data>` is the moment the values hold for: a preview counts deadlines from it. Errors have the
  codes `sform.data`, `sform.data-name`, `sform.data-value` and `sform.data-too-big`. The content of a file is kept
  once at the end of the document, in `<content id="…">` (base64); the value points to it with `contentref` and
  gives its `size`, so the values stay short to read. Loading data refuses a value that is not one of the items
  written in the form, as the data schema does.
- `DataSchema` and `sform dataschema` write the XML Schema 1.1 of a form's data documents: every value and every
  field of a row gets the type of its name. `sform data` prints the data a preview makes up, and
  `sform check FORM DATA` checks a data document against its form; `Runtime.Data` gives the values of a form run
  without an App.
- Every sample of the gallery has its data file, and `/play/` shows the form and its data in two tabs; a change in
  either runs the preview again.
- `App.AddProgram` adds forms handled by a program without a Go struct for each form, such as an interpreter
  (ADR 0047, step 1): `Program.Listens` lists the events it handles, `Program.Handle` receives them, and
  `Window.Get` and `Window.Set` read and change the state of a window by name. `UserError` is a message shown to the
  user as it is.
- `Window.Create`, `Show`, `ShowAndWait`, `CloseWithValue` and `Validate` (ADR 0047, step 2): a program makes a window,
  sets its values before it is shown and gets its result in its own type; a window that disappears without the
  user's decision gives the error code `sform.window-gone`.
- Grids for a program without a Go struct (ADR 0047, step 3): `GridProgram` gives the types of columns and pages of
  `Row`s for a `Query`; row events carry the row's key and values; `Window.SetRow`, `SetCell` and `Refresh`.
- Lookups, values in braces and lists for a program without a Go struct (ADR 0047, step 4): `FinderProgram`,
  `ValueProgram`, `ItemProgram`; the value of a lookup is a `Row`. `UserError.Element` puts a message next to a
  field or a cell, and the event `destroy` tells the program that a window is gone.
- Field tools (ADR 0048): `tools="copy clear"` on `<edit>`, a container or the form gives a field buttons that copy
  its whole value or clear it; the library does both, and clearing is a plain change for the program. Attributes can
  now hold a list of words (`names` in the vocabulary, `xs:list` in the schema).
- A placeholder in an empty field is lighter than typed text, so the field no longer looks filled in.
- In a grid, a yes/no column stands in the middle, under the middle of its caption, also while a row is edited
  and in the text view; dates have digits of equal width, like numbers.
- A grid column without `type` takes `format="money|quantity"` and `decimals`, like `<number>` (ADR 0049): an amount
  always shows two decimal places. `Field.Number` marks such a column in the contract; its field has to be a number.
- A grid row may hold a pointer to a number or a date (`*sform.Decimal`, `*int64`, `*time.Time`): `nil` is an empty
  cell, not 0 (ADR 0050). A program without a Go struct gets and gives `nil` for an empty number or date.
- `<appbar>` is the bar of the application at the top of a window (ADR 0052): the name and version from
  `App.Name` and `App.Version` with the commit of the build in brackets ("Invoices 1.0 [af35]"), and on the right `<user>` (`App.User`), `<themes>`
  (choosing a look) and `<close>` (closing the application, `App.Quit`). The built-in looks (light, dark, coffee,
  rainy day, storm, graphite, laboratory) are part of the library; `Themes` lists them and `App.Themes` limits the
  choice. A user's choice holds in all their windows and, with `App.Settings`, next time too.
  `BuildCommit` gives the commit as the bar shows it, for a page of the program's own.
- Number and date cells of a grid take their font from `--sf-figures` when a look sets it (the demonstration uses
  Encode Sans Condensed, as xml.pro does), so dates and amounts need less width.
- Digits in number and date cells of a grid have one width in every built-in look: the coffee look, whose font
  has digits of different widths, takes the system font for them.
- Esc presses the cancel button also when nothing in the form has the focus.
- Fixed: the cells of `<row>` had the style of the status bar (`overflow: hidden`, a line between them), which cut
  the focus ring of their fields; the status bar's cells are now `sf-status-cell`.
- Fixed: `<debug>` had no gap above it.
- `<debug lines="N">` marks where the debugging log of a development build goes (ADR 0051): it shows only with
  `App.Debug`, and `Window.Debug` adds lines to it. The user can fold it to one line with the last entry.
- A grid column with `type="lookup"` may leave out `source` (ADR 0013): the file passes `sform check` and the contract
  lists the finder with an empty name, for a program outside Go to supply; a Go program gets the same error at start.
- **Breaking:** layout without coordinates (ADR 0046). `<form>` and `<group>` take `layout="auto|vertical|horizontal|tabbed"`
  (default `auto`: controls under each other with captions in one column, consecutive groups side by side when they
  fit), `fixed="true"` (inherited: nothing rearranges in a narrow window, the page scrolls sideways instead) and
  `captions="beside|above"` (inherited; by default multi-line controls have the caption above). `<group as="area">`
  has no frame; `as="family"` (the default) keeps the framed box. A tab can be any element, also a single control,
  and `layout` may change while the form is open (`var`, braces). `<fields>`, `<panels>`, `<tabs>` and `<tab>` are
  gone: their contents go straight into the container, into `<group as="area">` (when named) or into
  `<group layout="tabbed">`. The attribute `label` is gone everywhere: it is `caption`, as on buttons and groups;
  in Go, `Item.Label` and `TreeNode.Label` are `Caption`.
- Shared events (ADR 0045): `onclick`, `onenter`, `onexit` and `onhover` on every named control that takes the
  cursor; `onclick` and `onhover` on notes and other elements without a cursor; `onenter` and `onexit` on containers.
  `onhover` fires once when the mouse rests for half a second. The page sends only the events the program listens
  to (an attribute, or `{Name}Enter` and the like with `events="by-name"`); a changed value arrives before `onexit`.
  `Vocabulary` lists the new events and `Field.Parent` names the container of each control.
- **Breaking:** the browse and edit table is now `<grid>` (ADR 0044), so that `table` keeps meaning a database
  table. `<table>` is an unknown element, with no alias. In Go, `Table[R]` is `Grid[R]`, `TableContract` is
  `GridContract`, `Contract.Tables` is `Contract.Grids` and `Finder.Table` is `Finder.Grid`; on the page, `sf-table*`
  classes are `sf-grid*` and `data-sf-table` is `data-sf-grid`. Behaviour and attributes are unchanged.
- One rule for attributes (ADR 0043): an attribute in the file is fixed unless the file names it in
  `var="…"` (on the element or a container above it) or gives it in braces; only `name`, `type` and `multiple`
  never change. Programs change variable attributes with `Control.Set` and read them with `Control.Get`; a
  change of `Visible`, `Enabled` or `ReadOnly` the form does not allow is undone and reported
  (`sform.not-variable`). Braces now fit every value attribute. The contract, `sform contract`, the
  vocabulary and the schema list what may change.
- XML Schema (ADR 0042): `sform schema` writes an XSD 1.0 made from the registry, kept in `schema/sform.xsd`; a
  form's root may point to it with `xsi:noNamespaceSchemaLocation`. `sform.Vocabulary` now also lists events,
  attributes that depend on another (`When`), text content and the root; `sform vocabulary` prints it as JSON.
- `Window.AskReason` asks a question with a required reason field (ADR 0022).
- Standard actions (ADR 0041): `type="save|delete|new|cancel|first|prior|next|last"` on a button, menu item or toolbar
  button runs the form's method `Action(a sform.Action)`; save runs only on a valid form, cancel checks no fields.
- Confirmation (ADR 0040): `confirm="question"` on a button, menu item or toolbar button and `confirmdelete="question"`
  on a file list or a deletable table ask Yes or No (No by default) before the action, with no code in the program.
- Lookup browse window (ADR 0013): with `browse="dialog"` a `<lookup>` in an App offers "Show all (N)…" when the
  program found more than the list shows, and a "…" button next to its arrow (or Ctrl+Enter) opens a modal window with a browse table (the list's columns,
  sorting, column filters, pages) to choose from. The record already chosen is selected there, on its page, and
  highlighted in a list opened without typing. An optional field with a choice gets "Clear the choice" there.
- Icons: new meaning `clear` (the Lucide 1.92.0 eraser), used by "Clear the choice".
- Split view (ADR 0039): `<split>` puts two parts side by side with a divider the user moves by mouse or keyboard;
  the window remembers where it stands (and, with the pin, the next time). Parts stack in a narrow window.
- Status bar (ADR 0039): `<status>` closes a form, with `<cell>` fields the program fills in through
  `sform.StatusCell` (`Text`, `Tone`); it stays at the bottom of the window while the page scrolls.
  With `anchor="window"` it stands at the bottom of the window under a short form too.
- Text renderer: a line no longer differs between coloured and plain text when a style ends in spaces (found by
  `FuzzForm`).
- `<form events="by-name">` (opt-in): a named button, menu item or tool without `onclick` calls `{Name}Click` when
  the program has it. A missing one is a warning (`Runtime.Warnings`, logged when the form is added to an `App`),
  not an error, so a program can grow method by method; a procedure written in `onclick` still has to exist.
- Toolbar (ADR 0038): `<toolbar>` at the top of a form, with `<tool>` buttons that show only an icon (the caption
  is the tooltip and the accessible name) and `<separator>`. A tool works like a button; `toggle="true"` makes it
  stay down, kept in `sform.ToolButton.Down`. A narrow toolbar wraps to a second row.
- Window menu (ADR 0037): `<menu>` at the top of a form with `<submenu>`, `<menuitem>` and `<separator>`. An item
  works like a button (`onclick`, `sform.MenuItem` for its state). Shortcuts are written as in Delphi (`Ctrl+S`,
  `Ctrl+Shift+E`, `F9`); on a Mac `Ctrl` means `Cmd`. The parser refuses `Alt` and shortcuts the browser or the
  system keeps for itself. The menu works from the keyboard as in a desktop window.
- Fixed trees: `<tree>` can list its nodes in the form file as nested `<node value label collapsed>` elements; the
  program declares `sform.Tree[sform.TreeNode]` and gets them as rows, in the file's order. A node can start
  folded. A file without a program shows the same nodes.
- Trees fold and unfold with motion: a folding branch shrinks before it goes, an unfolding one grows, and the mark
  turns. No motion when the system asks for reduced motion.
- Text renderer (ADR 0035, stage 1): `Form.Text` draws a form as plain text with ASCII or Unicode frames and marks,
  in a given width; groups stand side by side when they fit and labels go above fields in a narrow result, as on a
  page. Stage 1 covers the form, groups, field grids, panels, rows, buttons, text, number, check, choice and note;
  other elements are drawn as a placeholder for now.
- Text renderer, stage 2: every element now draws itself as text. Tables, trees, matrices and calendars are grids;
  tabs show their strip with the open tab's content; checklists, stages, files, viewers, signatures, history,
  progress, dates and lookups have their own pictures. A window draws its current state the same way as a file with
  values. `TextOptions.Lang` sets the language of the library's own words.
- Text renderer, stage 3: `Runtime.Text` and the window's `text` address give a window as text; `sform text` draws a
  form file in a terminal (`-width`, `-unicode`, `-color`); `TextOptions.Color` adds ANSI colours without changing the
  layout. The demo's `/play/` page can show the running form as ASCII or Unicode text in the width of the preview.
- Copy as text (ADR 0035, stage 4): `copyable="true"` on `form`, `group` and `tab` puts a copy button on the container
  in a live window. The program draws the container with the values on the page, in Unicode and in the container's
  width on screen (at most 120 characters), and the page puts it on the clipboard; without clipboard access the text
  stands selected in a small dialog. A copy of the whole form starts with the tab strip, the open tab in brackets,
  and then has every tab in its own frame with its name.
- A disabled group or tab has a greyed caption, also when the program turns it off while the window is open; a
  disabled tab can still be opened. In text, the tab strip shows `[off]` or `[RO]` after the tab's name.
- Text renderer: values never change the shape of the form. A value that does not fit ends with an ellipsis and a
  number, and its whole text stands in a note under the form, with a path of the captions the user sees
  (`[1] Order > Extra > Notes:`).
- Text renderer: a disabled or read-only container has a dashed frame with `[off]` or `[RO]` at the right of its top
  edge; a row narrows its fields before it moves any of them to the next line, as on a page.
- Inherited attributes (ADR 0034): every container (`form`, `group`, `tabs`, `tab`, `panels`, `fields`, `row`, `buttons`) takes
  the attributes the vocabulary marks as inherited. `enabled` and `readonly` lock everything inside, also when the program
  closes a `Panel`; `update` goes down, and the nearest value wins, the control's own first. `AttributeInfo.Inherit` tells
  which is which.
- Spell checking by the browser (ADR 0033), off unless the form asks for it: `spelling="true"` and `spellingswitch="true"`
  on `<form>` (a switch in the window header), `spelling="false"` on `<edit>`. A field with formatting gets its own switch.
  The user's choice is kept by the instance and by `App.Settings`. Fields with a format, passwords and search boxes are never
  checked. **Breaking:** multi-line fields are no longer checked by default.
- Limits on a form file: 1 MiB, 10,000 elements and 50 levels of nesting, with the new code `sform.too-large`.
  Long text split by many comments is no longer read in quadratic time.
- **Breaking:** a control with `name` may not take its `value` in braces (`sform.conflict`); such a file used to
  pass the check and then fail when the page was drawn.
- Fuzzers `FuzzForm` (any form file) and `FuzzEvent` (any events from the page on every gallery form), and tests
  that build random forms from the vocabulary.
- The warning tone is a lighter orange in the light themes, with dark marks on filled fields, so it no longer
  looks like the danger tone; text in the warning tone uses a deeper shade of it.
- The matrix keeps its column widths when a cell is chosen: the tick has its own place at the left.
- "Don't show this message again" stands in a footer under the answers, in smaller text behind a line (ADR 0040,
  point 18).
- `<row>`, `<buttons>`, `<group>` (in each of its forms) and `<split>` carry `data-sf-node` with their key, on the
  element that holds them whole, also when empty, so an editor can find them on the page.
- `<close>` in the `<appbar>` takes `confirm`, `confirmskip`, `confirmanswers`, `confirmyes` and `confirmno` like a
  button, to ask before the application closes; "Don't show this message again" holds for the whole application
  (ADR 0052, point 9).
- `App.QuitCloses` makes `<close>` in the `<appbar>` close the browser window too, for a program in a window of its
  own; where the browser refuses, the page says the window may be closed, with no way back (ADR 0052, point 8).
  With it pages go from form to form without new history entries, as browsers let a page close only such a window.
- The cross of `<close>` in the `<appbar>` is centred again.
- `App.LastPageClosed` tells a program on the user's own machine that the user closed the last page of the
  application, some seconds after it went, so a reload or a modal window does not count (ADR 0053). Pages keep one
  request open to the program per browser; without the function they open nothing.
- `Window.Confirm` asks a `Question` from the program with the same answers, default refusal and "Don't show this
  message again" as `confirm` in a file (ADR 0040, point 15); the caller names the question in `Question.Skip`.
  The default answer of a question window now has the focus when the window opens, so Enter right away refuses.
  `type="askagain"` now tells the user, in a small window with OK, that skipped questions will be asked again.
- A question can have its own answers (ADR 0040, points 12–14): `confirmanswers="okcancel"` offers OK and Cancel
  instead of Yes and No, and `confirmyes` and `confirmno` set the texts, also in braces, such as "Delete table".
  The refusal stays the default answer.
- `confirmskip="true"` next to `confirm` or `confirmdelete` adds "Don't show this message again" to the question
  (ADR 0040, points 6–11). Ticked together with Yes, it remembers the owner's consent in the application settings
  (`App.Settings`). No remembers nothing, and changing the question in the file asks again. The standard action
  `type="askagain"`, `App.AskAgain` and `Window.AskAgain` bring the questions back; the library runs that action
  itself, without `Action`.
- A run of fields where no field has a caption beside it has no caption column (ADR 0046, point 12): a search field
  or a row of check boxes without captions now lines up with what stands below it. A caption that can change (`var`
  or braces) still counts, so the layout does not jump.
- `sform.Error` has a `Column` (characters, from 1; 0 when only the line is known). Text where none is allowed
  (`sform.unexpected-text`) is now reported at the text itself, not at the line of the element that holds it, and
  malformed XML gets a column too.
- XML Schema 1.1 of the format (ADR 0055): `sform.Schema11`, `sform schema -xsd11` and `schema/sform11.xsd` add the
  parser's rules as `xs:assert`, each test starting with an XPath comment that names the parser's code and message
  (`sform.AssertOf` reads it); `ElementInfo.Asserts` lists them. Checking by it is opt-in: the new module
  `github.com/polestorm/gosformgo/xsdcheck` (goxsdgo v0.8.0 with its XSD 1.1 module) gives `Enable`, which
  hooks it into `Parse` through `sform.UseSchemaChecker`, and `Check`. The library itself still has no
  dependencies; a program that does not import the module carries no validator. New error code `sform.schema`.
- `<wizard>` with `<page>` steps fills its window like a dialog almost the size of the screen: step count and path,
  title and description of the step, a footer with the program name, a help link (`App.HelpLink`, or `link` and
  `linkcaption`) and Back, Next, Finish and Cancel. Next checks the fields of the step first; `onstep` may send the
  wizard elsewhere (ADR 0057).
- A wizard page hidden when the window opens and shown later by the program now has its fields and buttons; the step
  count, path and buttons of every page follow such changes without reloading the page.
- A value that the constructor given to `Register` sets in a control is shown to the user, as in a dialog; before,
  the form file overwrote it. A value left at zero still starts as the file says.
- Signing in with a window of the program (ADR 0058): `App.Guard` tells, for an owner and a form, which form an
  address leads to instead; `Window.Restart` closes every window of the owner and goes to the start of the
  application; `App.SettingsOwner` keeps settings under a person rather than under a browser session; `Window.Owner` gives the owner of a window, as `Create.Owner` does.
- Text in the warning tone (deadlines, notes, verdicts, states) is a clear orange in every built-in look, set by
  `--sf-warn-text`, instead of a brownish mix with the text colour that looked close to the red of errors.
- Renamed attributes (ADR 0046 pt 6, ADR 0056): `grow="true"` is now `width="fill"`, and `due="N"` on `<date>` and on
  a date column is now `duedays="N"`. The old names are refused.
- Content out of view is never hidden silently (ADR 0060): every scrolling area of a form keeps its scroll bar in
  sight where the browser allows it, even on macOS, and shows a shade at the edge beyond which there is more.
  `App.SystemScrollbars` leaves the scroll bars to the system.
- `<tiles>` shows indicators from the program, `<comments>` the remarks of reviewers with a box for a new one, and
  `<causes>` a five-whys analysis that marks the last answer as the root cause (ADR 0056).
- `<measurements>`: a table of characteristics with nominal values, limits and units from the program; the user
  enters results and the library marks each one within or outside the limits as it changes (ADR 0056). `due` also
  works on a grid column with `type="date"`.
- `<form width="full">` takes the whole width of the window and grows with it (ADR 0046, point 13): a grid, a split
  and a row of groups fill the room, while the column of fields keeps the width of an ordinary form. The demo's list of
  invoices uses it.
- Controls for quality management (ADR 0056), shown on `/play/` under "QMS": `due="N"` on `<date>` says how many
  days are left before a due date or how late it is, warning N days before and in red after; `<links>` lists related
  records (`Links`, `onopen`, `onadd`); `<lifecycle>` shows the stages of a record with the moves the program allows
  now (`Lifecycle`, `onmove`); `<diff>` shows what changed between two versions of a text, word by word, inline or
  side by side (`Diff`, `as="split"`). A button inside an element can now raise the element's own event
  (`data-sf-act`).
- Both schemas reject a control name used twice in a form (`xs:unique` on `<form>`); names that belong to a grid row
  stay with the parser.

- Prototype: the sform parser with a contract and stable error codes, the HTML renderer with one shared style
  sheet, the event server for a local window, a temporary editable table, side-by-side panels, the `sform`
  command (`check`, `contract`, `skeleton`, `render`) and the demonstration `sformdemo`.
- Repository set up in the layout of the go*go family.
- Every form element in its own file with a registry entry; the core names no element.
- Numbers are exact decimals (`sform.Decimal`) and dates are `time.Time` on the program side, also in table
  cells.
- Password fields that never return their value to the page, the `<file>` control, long read-only text
  (`<note as="document">`), and per-element fragments of the page script.
- `App` with several forms, `Window` (`Open`, `ShowModal`, `Close`, `CloseWith`), the `<progress>` control with
  live updates and a stop request, and themes through `App.Theme` and the `--sf-*` variables.
- Form instances: `Register` and `RegisterSingle` with a constructor, an address per instance, `App.Owner`,
  idle expiry and limits, one active view per instance, `Window.Ask`, the `oncreate` procedure and the
  `startover` attribute. `Window.Open` and `ShowModal` take an optional argument for the constructor.
- Browsing tables: `<column field="…">`, `<action>`, `sortable`, `sorted`, `pagesize`, `onopen`, `onselect`;
  `Table.Source`, `Query`, `SortKey`, `Row`, `Refresh`, `SetSort`, `GoTo`; a row field tagged `sform:"key"`.
  `<table>` without columns is now valid and shows every field of the row.
- Table filters: `filterable` on a table or a column; `Filter`, `FilterOp`, `Query.Filters`, `Table.SetFilter`,
  `ClearFilter`, `Filters`.
- User settings: `App.Settings`, the `Settings` interface and `FileSettings`; `resizable`, `hideable` and
  `movable` on a table or a column; the pin and the default-settings button in the form header; the form
  attribute `pin="false"`.
- Table editing: `editable`, `insertable`, `deletable`, `editing="row|always"`, `onnewrow`, `onpost`,
  `ondelete`; `Table.Insert`, `Edit`, `Post`, `Cancel`, `Editing`, `IsNew`. **Breaking:** a column always names
  a field and holds no control; `type` names its editor and admits that control's options
  (`<column field="Quantity" type="number" decimals="3"/>`).
- Table: `summary` on a column (summary row; `Table.Totals` for tables with a source) and `multiselect`
  (`Table.Checked`, `SetChecked`).
- `hint` on value controls and groups; `<item enabled="false" hint="…">` and `Item.Disabled`, `Item.Hint`.
  **Breaking:** `Item` has more fields, so unkeyed literals no longer compile.
- `<date as="datetime|time">`, `unit` on `<number>`, `<choice multiple="true">` with `Choice.Values`,
  `<group collapsible collapsed>`, `tone` on `<note>` and `<note as="badge">`.
- `<lookup>`: a field that picks one record from a long list, with the columns of its list defined in the
  file and `sform.Lookup[R]` on the program side. `type="lookup"` makes it the editor of a table column;
  `source="FindProducts"` names the program method that searches, checked when the program starts.
- `<files>`: a list of attachments to add, open and remove, with `sform.Files` and `Attachment`.
- `<tree>`: records with a key and a parent key shown as a tree, with columns, and `sform.Tree[R]`.
- `<calendar>`: a month plan with entries in days, also over several days, and `sform.Calendar[R]`.
- Table with `editing="always"`: a new or changed row can be undone (button and Esc); `oncancel` tells the program.
- Row buttons are icons with hints in fixed places, and entering a row does not move columns or rows.
- A yes/no value in a table cell looks like a check box.
- `icon` on tabs, buttons, groups and table actions names a meaning (`data`, `contact`, `save`); `App.Icons` replaces drawings.
- `<number as="spinner" step="0.5">`, also as a column editor: up and down arrows.
- Fixed: totals and the undo icon of a table were not refreshed when a value was typed in its final form.
- Tables: adding a row is an icon in the header of the button column, which stays at the right edge of a wide table.
- Tables: `dragselect` ticks rows by dragging, `nextonenter` moves to the next field with Enter. Both are opt-in.
- `<lookup>`: a double click in an empty field opens the list.
- Dates in tables and lists follow the language, or `App.DateFormat` when the program sets it.
- Labels stand on the text line of their field, also when a hint or an error is shown below it.
- Fixed: a form button worked although an earlier changed row still had an error.
- `<lookup>`: leaving the field keeps text that points at one record; an arrow opens the whole list.
- `cmd/sformdemo` is a separate module; its page colours the source with `gohighlightgo`.
- `<form focus="Name">` and `Control.SetFocus`: where the cursor starts and where a procedure moves it.
- `Preview` runs a form without its program, with sample data; `Vocabulary` lists elements and attributes.
- A record shown in a cell may mark its text with `sform:"text"` instead of having a `String` method.
- `decimals` of a column now also applies to cells that are not being edited and to the summary row.
- The library checks `required`, `min`, `max`, `maxlength` and `format` in fields and table cells: on leaving a field, and
  in the whole form before the default button runs. A cancel button always works and checks nothing.
- `format="phone"`. **Breaking:** with a `format`, `Edit.Value` is the plain form (`5260250274`, `+48601234567`), while
  the field shows a readable one; the `pattern` attribute is gone from the page.
- `cmd/sformdemo`: the controls page shows the program's own forms running, and a preview once their source is edited.
- The unit of a `<number>` is read by screen readers together with the field.
- `<sortlist>`: a list the user puts in order by dragging, with Alt and the arrow keys or with buttons; `sform.SortList`.
- `<transfer>`: two panels, available and chosen items, with `ordered` and `required`; `sform.Transfer`.
- `<sortlist>` and `<transfer>`: the dragged item follows the pointer, with the number of items when there are several.
- `<transfer filterable="true">`: a search field above the available items.
- `<note format="markdown">`: the program plugs in the converter with `App.Markdown`, for example gomdgo.
- `<date as="datetime">` accepts `min` and `max`; a limit covers its whole day.
- `<form width="wide">`: more room for a form with a wide table.
- Table cells show what their editor shows: a `type="choice"` column the label of the item, also for its filter and
  order when the rows are in memory, and a `type="date"` column the day without the time.
- Fixed: after `Ask` or `ShowModal` a procedure lost its `SetFocus` and `Window.Open`, and it hung at the third question.
- Fixed: a click was lost when leaving a field removed a message and moved the button from under the pointer.
- Fixed: notes inside a form had no space above them.
- `cmd/sformdemo`: a nonconformity card that goes through four stages.
- `result` on `<button>`: the button closes its form with that result, like `ModalResult` in Delphi. A default button
  checks the fields first, and a message set by the program keeps the form open.
- `RegisterDialog`: a window that a procedure fills in, shows with `ShowModal` and reads. `Ask` is now built on it.
- `ShowModal` returns after the event that closed the window has ended.
- `cmd/sformdemo`: an approval window with a reason and a password, shared by the steps of the nonconformity card.
- After a modal window the cursor returns to the button that opened it, unless the program moved it.
- The open tab and collapsed groups stay as the user left them after a modal window and after a reload, and with the pin
  also when the form is opened again. `SetFocus` opens the tab of its control; when the open tab disappears, the first
  visible one opens.
- `<number format="money">` and `format="quantity"`, also on a number column: the form says what the number is, and the
  library chooses the decimals, the thousands separator and the decimal sign for the language of the window.
- Fixed: in an English window `1,234.50` was refused and `1,234` was read as 1.234. The same holds for the dot in German,
  Spanish and Italian.
- Fixed: in a table with `editing="always"` a number column grows to fit the number, so a long amount is no longer cut.
- When a table, a tree or a calendar is wider than the form, a shadow and an arrow at the edge show that there are more
  columns; the arrow scrolls and its tooltip names them. The scroll position stays after an answer of the program, and
  the column menu and the pager no longer scroll away with the table.
- `<edit lines="8" format="markdown">`: a toolbar, shortcuts and lists that continue on Enter, with a preview drawn by
  `App.Markdown`. The program gets the Markdown source; a read-only field shows the finished text.
- `App.DatePicker`: the library's own window for dates, times and months, the same in every browser and in the look of the
  program; off by default. `step` on `<date as="datetime">` and `as="time"` says how many minutes apart the choices are.
- `App.RichText` (experimental): `<edit format="markdown">` lets the user write in the formatted text itself, with the source
  one button away. The program still gets Markdown, and blocks nobody changed come back byte for byte.
  Code blocks can be edited, and when a button cannot do its work, the editor says why.
  Pasting from Word, spreadsheets and web pages keeps headings, lists, marks, links and tables, and says what was left out.
  Links are added, changed and removed in a small panel (Ctrl+K), or by pasting an address over selected text.
- Fixed: the hint text of an empty field follows the theme; on a dark background it was hard to read.
- Fixed: in `App.RichText` a code block right under text with an unclosed tag (`<A`) was not recognised, and saving could
  add a backslash to the code.
- Fixed: in `App.RichText` saving could lose a list item that holds only `[x]`, a heading `#` followed by a no-break space,
  or emphasis after the character U+FFFD, and it could show a link definition whose name is broken over two lines.
  The same for asterisks in two adjacent links, an invisible list item right under a paragraph, a code block right under
  an underlined heading, and a nested item under a line with an unclosed tag.
- `cmd/sformdemo`: three more styles (storm, graphite, laboratory), 13 embedded fonts to choose from, and a page that
  compares them (`/play/fonts/`).
- `as="slider"` on `<number>` (with `ticks`) and on `<choice>` (named stops instead of numbers), lying or `vertical`. A slider
  nobody has moved has no value: the page says so, the program gets an empty field and `required` refuses it.
- `<stages>`: where a record stands in its process, with done, current, coming and skipped stages; `sform.Stages`.
- `<checklist>`: questions with one set of answers and a comment that some answers require; `sform.Checklist` and `Answer`.
- `Window.Snapshot` and `Window.Changes`: what has changed in a form, in the words the user knows.
- `<history>`: the life of a record with the changes of every step; `sform.History`, `Entry` and `Change`.
- `<signature>`: a place for a signature that stops being valid when the content it `covers` changes; `sform.Signature`. The
  program checks the person in `onsign`. On its own this is not an electronic signature in the sense of the law.
- Fixed: in `App.RichText` an underscore after a rare separator character (U+2028, U+2029, U+0085) was read as emphasis. A horizontal line inside a
  list item (`* **` indented by four spaces) was read as a nested item.
  A paragraph with a character code from 128 to 159 (`&#150;`) is left as it is,
  and so is a link definition whose label spans lines, and a list
  followed by indented HTML or code that stands beside the item, not in it.
- `icons="true"` on `<checklist>`: every answer shows the icon of its `tone`. New icon meaning `neutral`.
- Disabled controls now fade together with their label in every theme, also a disabled default button, and read-only ones
  keep the normal text colour. Themes may set `--sf-off` and `--sf-off-line`.
- `<matrix>`: one choice on two scales, such as risk from probability and severity; `sform.Matrix` with `Row`, `Column` and
  `Level()`. The form file names the levels and what they mean.
- The chosen answer of a `<checklist>` with icons stays visible in the high contrast mode of Windows (not yet checked there).
- `<viewer>`: shows a PDF, an image or a text next to the fields, from a list of attachments or given by the program; `sform.Viewer`.
  The browser draws the PDF.
- `App.RichText` recognises blocks with the line-by-line algorithm of the CommonMark specification instead of rules that
  guessed where a list ends. Fixed on the way: a tab in the info string of a code block (```` ```go<TAB>x ````) made the
  whole document impossible to save.
- Fixed: in `App.RichText` a space written as a character code at the end of a line (`&#32;`) was read as a line break, a
  paragraph with only a control code (`&#1;`) disappeared on saving, and an edited paragraph right above a list item `- |`
  could turn into a table.
