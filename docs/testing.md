# Measurements

Dated, with the commit and the method of measurement. Entries are appended.

## 2026-12-14: background for the choice of approach (before the repository was created)

- Binary overhead measurement, 2026-12-14, Go 1.26.6, darwin/arm64, `-trimpath -ldflags="-s -w"`, a minimal window
  with one label: "hello world" 1.64 MB, Gio v0.10.3 6.20 MB (+4.56 MB), Fyne v2.8.4 22.74 MB (+21.10 MB).
  Gio on windows/amd64 without cgo: 6.72 MB. Fyne does not cross-build without cgo. The measurement sources were
  in the session's temporary directory and are not kept.
- Gio and Fyne do not require a browser; Wails requires the system WebView.
- ksefbridge uses a local server and a browser in app mode (`--app=`), pages from `html/template`
  and a few kilobytes of plain JS; it builds without cgo for three systems (about 15 MB).
- Go has no mature form designer at the level of Delphi.
- Rejected approaches: our own library of native controls in the LCL style (too expensive), Lazarus as the designer
  with `.lfm` files (layout in pixels, controls outside the list, a `.pas` stub), plain HTML as the format
  (gives no typed tree of controls and no replaceable renderer).

## 2026-12-15: state of the tests when the repository was created

Go 1.26.6, darwin/arm64, working tree before the first commit. `gofmt -l .` no output, `go vet ./...` clean,
`go test -race -count=1 ./...` passes. The contractor and invoice forms checked by hand in Chrome through
`cmd/sformdemo` (the run is described in `docs/roadmap.md`). Panels checked on screenshots at widths of 1300,
800 and 520 px.

## 2026-12-15: rebuild into elements in separate files (step 2)

Go 1.26.6, darwin/arm64, working tree at commit 6eba435. The HTML golden files of the contractor and invoice forms
unchanged to the byte (test without `-update`); the stylesheet, after splitting into fragments, has the same rules
(comparison of sorted lines with the version from 6eba435). `go test -race -count=1 ./...` passes; 23 requirements
accepted.

## 2026-12-15: decimal number and date (step 2a)

Go 1.26.6, darwin/arm64, working tree at commit f68ed4d. `go test -race -count=1 ./...` passes;
24 requirements accepted. The invoice from `cmd/sformdemo` checked in Chrome: 2 × 1500,5 gives the value 3001,00, VAT
690,23 and gross 3691,23; 3 × 0,1 gives 0,30 (in `float64` 0,30000000000000004); „drogo” in the price leaves 1500,50
with the message „Wpisz liczbę”; the rate „4,3” comes back as „4,3000”; dates pass as `time.Time`.

## 2026-12-15: password, file, longer text (step 3)

Go 1.26.6, darwin/arm64, working tree at commit 7e92670. `go test -race -count=1 ./...` passes;
27 requirements accepted. The certificate form from `cmd/sformdemo` checked in Chrome: a file of the wrong type gives
a message, two PEM files unlock „Sprawdź”, a missing password with an encrypted key gives an error at the field,
the typed password does not appear in the page code after the field is refreshed, „Zapomnij” clears the files and
the password. The invoice after the grid script was split out: pointing at a row, adding an item with the cursor
moving and deleting work; console without errors.

## 2026-12-15: a program with many forms, modal windows, progress, themes (step 3a)

Go 1.26.6, darwin/arm64, working tree at commit 59d7af9. `go test -race -count=1 ./...` passes
(the tests with goroutines repeated three times with `-race`). `cmd/sformdemo -theme coffee` in Chrome: the main
address leads to the main form in the theme; „Wyślij” opens the question as a modal window; after „Tak” the page
comes back, shows the intermediate state, and the bar grows during the procedure (readings 4, 7, 9 of 20); „Przerwij”
ends it after 13 of 20; without interruption it ends at 20 of 20. Console without errors. The `Open`/`Close`
transitions were not clicked in the browser (they are covered by HTTP-level tests; the same page mechanism as for the
modal window).

## 2026-12-15: form instances (step 3b, ADR 0011)

Go 1.26.6, darwin/arm64, working tree at commit f4f196f. `go test -race -count=1 ./...` passes (the package
tests repeated three times with `-race`); 38 requirements accepted. `cmd/sformdemo` in Chrome: the main address
leads to an instance of the menu; „Faktura” opens a new instance at its own address; „Od nowa” after typing
text asks, and after „Tak” the same address shows a fresh form; the same address opened in a second tab immediately
disables the first with the message „Formularz jest otwarty w innym oknie”; „Wyślij” shows the `Ask` question window,
and „Nie” returns to the menu without sending. Console without errors. Not checked in the browser: the warning before
expiry, the page after expiry and the work of two owners (these are covered by HTTP-level tests).

## 2026-12-15: browse grid (step 4a, ADR 0012)

Go 1.26.6, darwin/arm64, working tree at commit 7838706. `go test -race -count=1 ./...` passes (the package
tests repeated twice with `-race`); 39 requirements accepted. The invoice register from `cmd/sformdemo` (47 rows,
10 per page) viewed on a screenshot from headless Chrome (`--headless --screenshot`): initial order from the file,
numbers right-aligned with a comma, „tak/nie”, the „Wyślij” action disabled for sent ones. Clicking was checked in headless Chrome driven through the debugging port (the Chrome extension did not respond):
sorting by clicking the header ascending and descending with the `aria-sort` marker, going to page 2
and back, the „Wyślij” action (the row changes to „tak”, the button goes dim, the row is pointed at), arrow
down (the cursor and the pointer move to the next row), „Usuń” with the question window (47 → 46 rows, return
to the same instance), Enter on a row (opens the invoice form). Double click was not checked; it goes the
same way as Enter.

## 2026-12-15: grid filter (step 4b, first part)

Go 1.26.6, darwin/arm64, working tree at commit 07a9a4c. `go test -race -count=1 ./...` passes;
40 requirements accepted. The invoice register from `cmd/sformdemo` in headless Chrome driven through the debugging
port: „zawiera” on the buyer (7 of 47, the cursor returns to the filter field), the change of condition kind to „≥”
stays before a value is typed, amount ≥ 5000 (2 rows), text instead of a number („Wpisz liczbę”, the typed text
stays), „Wyczyść filtry”, the tak/nie list (15 sent), a date range with one end. The look of the filter row viewed on
a screenshot. Not checked: leaving the field with the Tab key (the `change` event was sent by a script) or a screen
reader.

## 2026-12-15: column layout, settings store, pin (step 4b, second part)

Go 1.26.6, darwin/arm64, working tree at commit d9452da. `go test -race -count=1 ./...` passes;
41 requirements accepted. The invoice register from `cmd/sformdemo -settings <katalog>` in headless Chrome driven
through the debugging port: dragging the header edge narrows a column to 59 px and widens another to 214 px (actual
width equal to the requested one), the „Kolumny” list hides a column and moves it with an arrow while staying open,
dragging the „Data” header onto „Numer” swaps them, the pin, once switched on, carries the order and the filter
to a new instance together with the layout, „Ustawienia domyślne” restore the layout from the file and empty the
store. Pointer and drag events were sent by a script, not a real mouse. Not checked: touch, a screen
reader, Firefox and Safari.

## 2026-12-15: a page for trying out the format

Working tree at commit d9452da. `go test -race -count=1 ./...` passes. `sformdemo`, address `/play/`, in
headless Chrome driven through the debugging port: the „Klient” example draws on opening (14 fields, 22
contract lines), clicking „Zapisz” gives in the log „program wywołałby SaveClick()”, an unknown element gives
an error with a line, and clicking the error selects that line in the editor, the `{Show}` and `{Ready}` switches
hide a field and disable a button, the „Lista faktur” example draws grid headers without rows. Not checked: typing
with a real keyboard (the text was inserted by a script), a narrow window.

## 2026-12-15: editing in the grid (step 4c)

Go 1.26.6, darwin/arm64, working tree at commit 273fe34. `go test -race -count=1 ./...` passes;
42 requirements accepted. `cmd/sformdemo` in headless Chrome driven through the debugging port. The invoice register
(`row` mode): F2 turns the row into fields and the cursor goes to the first one, Enter with an empty required field
gives „Wypełnij to pole”, Enter after the fix commits and the cursor returns to the row, double click starts editing,
Esc restores the row, an error from `onpost` leaves the row in editing and holds back sorting, „Anuluj” restores it.
The invoice (`always` mode): „Dodaj” adds a row with default values and the cursor goes to the name, a price change
recomputes the net value, „Usuń” deletes the row. Bug found and fixed: the „Anuluj” button in the row had
the same attribute as the progress interrupt button (`data-sf-cancel`) and the page called the wrong event; the
program-level test did not see this. Keys and clicks were sent by a script. Not checked: the Insert
and Delete keys, the form button with a row in error (program test only), a screen reader.

## 2026-12-15: column editor in notation C

Working tree at commit 8f135ba. `go test -race -count=1 ./...` passes; golden file `invoice.golden.html`
unchanged after rewriting the file in the new notation. The invoice and the register from `cmd/sformdemo` in
headless Chrome: number fields with three and two places, lists from a source, a required field with an asterisk,
editing the buyer with `maxlength`.

## 2026-12-15: summary and selecting many rows (step 4d)

Working tree at commit 6b779d5. `go test -race -count=1 ./...` passes; 44 requirements accepted.
`cmd/sformdemo` in headless Chrome. The invoice register: a footer with the gross total of all 47 invoices (not just
the page), the „Wyślij zaznaczone” button disabled with no selection, it enables after two rows are selected, after
the click the selection disappears; the field in the header selects 10 of 10 rows of the page. The invoice: the total
of net values in the footer changes after the quantity and price change. Clicks were sent by a script. Noticed, not
fixed: at a window width of 1300 px the row buttons in the register go outside the grid frame (the selection column
and the „Edytuj” button widened it).

## 2026-12-15: hints and disabled items

Working tree at commit 2c2d7f4. `go test -race -count=1 ./...` passes; 45 requirements accepted.
Golden file `invoice.golden.html` unchanged (the new attributes are opt-in). A screenshot of the invoice from
`cmd/sformdemo` in headless Chrome: a hint under the „Termin płatności” field.

## 2026-12-15: additions to the controls (date with time, unit, multiple choice, collapsible group, status badge)

Working tree at commit 86a4b63. `go test -race -count=1 ./...` passes; 46 requirements accepted. Golden file
`invoice.golden.html` unchanged. A trial form (outside the repository) in headless Chrome: a group with `collapsed`
starts collapsed and expands after clicking the title, the selection of two list items goes to the program
and the group stays expanded after the response, a disabled item is inactive, the status badge has the warning colour,
the unit stands after the field. Clicks were sent by a script. Not checked: the dark theme, a screen reader,
typing a date with time from the keyboard.

## 2026-12-15: record choice `<lookup>`

Working tree at commit 4dc78da. `go test -race -count=1 ./...` passes; 47 requirements accepted. The invoice
from `cmd/sformdemo` (buyer from 12 records, columns name, NIP, city) in headless Chrome: typing „gda” shows
two records and the cursor stays in the field, an added character goes to the next search, the arrows point at a row,
Enter chooses, Esc closes the list and restores the previous choice, leaving an empty field removes the choice, arrow
down in an empty field shows all records, choosing with the mouse works. Bug found and fixed: Esc with the list open
also triggered the form's „Anuluj” button; the core now skips a key that the element handled itself. Keys
and clicks were sent by a script. Not checked: a screen reader, a list longer than the window, a slow search.

## 2026-12-15: `<lookup>` in the grid, attachments `<files>`, tree `<tree>`

Working tree at commit b10bf02. `go test -race -count=1 ./...` passes; 49 requirements accepted. A tree
of 20 000 levels and loops in the data do not hang the program. `cmd/sformdemo` in headless Chrome:

- invoice, goods chosen in a cell: searching, choosing with the key and the mouse, Esc, price and unit from the goods,
  the list is not clipped by the grid, a new row starts at the goods field;
- invoice, attachments: of three files chosen at once two accepted, `program.exe` rejected with a reason,
  opening a file returns its content, deleting works;
- „Struktura organizacji”: pointing, collapsing with the mouse and the arrows, four quick arrows in a row, adding
  a unit and changing its name in the field next to it, visible in the tree.

Keys, clicks and file choice were sent by a script. Not checked: the system file chooser window, large
files in the browser, a screen reader, the dark theme.

## 2026-12-15: month plan `<calendar>`

Working tree at commit d576da3. `go test -race -count=1 ./...` passes; 50 requirements accepted. The form
„Plan audytów” from `cmd/sformdemo` in headless Chrome, this time with browser clicks and keys, not
events from a script: pointing at an entry fills the fields, double click and Enter on a day add an entry, three quick
arrows from 31 December land on 3 January, PageDown twice on 3 March, „Dziś” returns to December. The double click
in the tree was checked the same way. Not checked: a screen reader, the dark theme, a narrow screen.

## 2026-12-15: cursor after opening, preview without a program, controls page

Working tree at commit 84b1271. `go test -race -count=1 ./...` passes; 52 requirements accepted. The page
`/play/` in headless Chrome: 16 control examples and 7 program forms start without errors; `focus` puts
the cursor in the field, also on the second tab, which then opens; typing in the editor does not lose the cursor when
the preview refreshes; an error in the file gives the line and keeps the last correct preview; themes change without
restarting the form; searching in `<lookup>`, adding a row and changing the month work on the sample
data. The contractor form: `SetFocus` puts the cursor in the field with an error. Not checked: other
browsers, a screen reader, a narrow screen.

## 2026-12-15: undoing a row, leaving a choice field, colours in the page editor

Working tree at commit 84b1271. `go test -race -count=1 ./...` passes in both modules. Headless Chrome, browser mouse
and keys: a new row with an empty required field is undone with the button; „Kod 1” and Tab keep
the choice, also when Tab comes before the program's response; „Usuń” clicked straight from a changed cell works; a list
with 20 records scrolls along with the arrow and fits in the window; in none of the 23 examples does a field go outside
its group (window 1600 px); the invoice totals come back after an item is undone. Editor: the coloured text equals the
field's text right after a character is typed. Not checked: Safari and Firefox.

Addition on the same day: in a grid with columns of all kinds (text, number, list, date, record choice,
yes/no) and with a program action, the position and size of every cell and button before entering editing and after it
are the same (Chrome, rounded to the pixel). An error message makes the row taller, it does not change the width.

Captions: in none of the 23 examples does the middle of a caption deviate from the middle of the field's first line by
more than 2 px, also with a hint under the field (Chrome).

## 2026-12-15: icons

Working tree at commit a08b5ae. `go test -race -count=1 ./...` passes in both modules; 53 requirements accepted.
The „Ikony” form in Chrome shows all meanings; tabs, buttons, groups and actions viewed on screenshots.

Remarks after viewing the demo, headless Chrome, real mouse and key events: the middle of a check box and the middle
of the capital letters next to it differ by at most 0.02 px (system font, Georgia, Optima, Verdana); `dragselect`
downwards, with going back and deselecting upwards; `nextonenter` in both editing modes, in row editing also with an
error; double click in an empty choice field opens the list, in a field with text it selects a word. Safari and Firefox
not checked.

Arrows at a number (`as="spinner"`), in a form and in a grid column: click, hold, keys, stopping
at `min` and `max`. Bug found and fixed along the way: the total and the undo icon did not refresh when the typed
value was already in the target notation (`TestChangedCellRefreshesTable`).
Row icons got fixed identifiers: after a value is typed and with quick Tabs the cursor is not lost when the grid
refreshes.

The „Dodaj” icon in the header and the pinned button column viewed in Chrome (window 1500 and 700 px). The „Kontrahent”
form in the running program: changing the kind to a natural person hides NIP and shows PESEL after 12 ms (on the same
machine).

## 2026-12-15: field checks

Working tree at commit 2344953; 54 requirements accepted. Headless Chrome, real keys: in the „Sprawdzanie pól” example
seven formats typed with dashes, spaces and brackets, messages after Tab, Enter with errors does not call `SaveClick`
and puts the cursor in the first field with an error, „Anuluj” works with errors. „Klient”: a wrong phone on the second
tab holds back saving and opens that tab. „Faktura”: a missing buyer and missing goods in an item hold back saving.
The controls page opens program forms as working ones; after the source changes it shows a preview of the file.

## 2026-12-15: lists for ordering

Working tree at commit 9b4a89a; 56 requirements accepted. Headless Chrome, real mouse and keys: dragging
one and several items, Esc during it, Alt with an arrow, double click, Enter, Delete, selecting with Shift and Ctrl,
buttons, a narrow space (panels one under the other), `required` and „Zapisz”. Not checked: a touch screen, a screen
reader, Safari and Firefox.

The search field in `<transfer filterable="true">` (commit b8ad3f6 and working changes), Chrome, real keys: words
in a different order, „lodz” finds „Łódź”, Enter moves, Esc clears, arrow down and Ctrl+A take only the visible items.

`<note format="markdown">` (commit 3f760aa and working changes, gomdgo v0.1.1 in the demo): the „Tekst markdown”
example in Chrome, list, table, quote, task fields, a link in a new tab; `<script>` in the source is seen as text.

## 2026-12-15: nonconformity report

Working tree at commit 78f907c, the form `cmd/sformdemo/nonconformity.sform.xml` according to the process description
in QMS.Studio (only the process and the terminology, not its code). Headless Chrome, real mouse: the whole path
reported → held → after decision → closed, with gaps at the first two stages, too large a quantity, the rule about the
corrective action and the question before an irreversible step. Found and fixed: a lost click after a message
disappeared, a lost cursor and `Window.Open` after `Ask`, a hang at the third `Ask` in a procedure, values instead of
labels in cells. Not checked: Safari, Firefox, a touch screen, a screen reader.

## 2026-12-16: dialog windows

Working tree at commit 0a13583, 58 requirements accepted. Headless Chrome, real mouse and keys: approving a decision
with empty fields, with a wrong password (Enter), going back with Esc, approving, then closing the record with the
password alone; the reason is in the record's history. After returning, the cursor stands on the button that opened the
window.

Tabs and collapsible groups (commit 61e7a11 and working changes, 59 requirements accepted), Chrome, mouse and keys,
nonconformity report: the chosen tab and the collapsed instruction stay after the approval window is closed with Esc
and after the page is refreshed, also after the tab is changed with an arrow.

Amounts and quantities (commit c98d441 and working changes, 60 requirements accepted), Chrome: the invoice list with a
total and an invoice in which typing `12345,6` and `1 250` gives `12 345,60`, `1 250` and recomputed totals with the
currency. The English and German notation are checked by tests.
A measurement in Chrome detected clipping of the amount `12 345,60` in an `editing="always"` grid (field 67 px, text
77 px); after the fix the field is 77 px, and a field with `15 432 000,00` fits the whole amount. The grid is then wider
than the form (731 px against 702) and scrolls sideways.

Hidden columns (commit 30d9714 and working changes, 61 requirements accepted), headless Chrome, widths 1300, 660, 500
and 420 px: a shadow and an arrow on the invoice list and in the month plan, neither in the tree, which fits; scrolling
with the arrow (mouse and Enter), kept after sorting and changing the page. Safari, Firefox and a touch screen not
checked.

Field with markdown text (commit 0f86562 and working changes, 62 requirements accepted), headless Chrome, nonconformity
record: 26 tries of the toolbar buttons with different selections, Enter in a list, Undo, the ⌘B shortcut, preview on
and off, page refresh. It turned out that the preview did not come in the response; fixed, with a test. Safari and
Firefox not checked.

Date and time picker (commit 6a1652b and working changes, 63 requirements accepted), headless Chrome: mouse, a held
arrow, wheel, keyboard, Esc, a click outside (the program gets one change), the invoice list filter, a grid cell, month,
time only, a 15-minute step. The clock columns and the day grid have the same top and bottom (280 and 504 px). Safari,
Firefox and a touch screen not checked.

Writing in formatted text (commit ec9b511 and working changes, 64 requirements accepted). Conversion both ways, checked
with `gomdgo` v0.1.1: 652 CommonMark 0.31.2 examples and 673 GFM 0.29 examples come back to the character, and written
anew they mean the same (2 with a tab at the start skipped); in 370 and 378 of them there is a block that the editor
does not change. 20 000 random documents: the text always matches, in 14 an emphasis was lost. A short local fuzzing run
(`FuzzRoundTrip`, 2 processes): 13 findings (in the converter or in the test itself) saved as seeds, the last two runs of
85 s each clean; there was no campaign on the stations yet. Inputs with a double backtick are skipped, because `gomdgo`
v0.1.1 loses code after an unpaired run (`` ```a ``b`c`` `d` ``).
Headless Chrome, macOS: typing, lists, Tab, Undo, the clipboard inside the editor, character composition, table, task
fields, saving without losing the cursor. Windows, Firefox, Safari, a touch screen and a screen reader not checked.

Code block and reasons for refusal in formatted text (commit b3d1125 and working changes, 65 requirements accepted): the
same 1325 examples without differences, with an untouchable block in 348 and 356; 20 000 random documents, also with
code blocks: the text always matches, in 20 an emphasis was lost. Headless Chrome, macOS: conversion both ways,
indentation, leaving the block, pasting, copying, character composition, three messages.

Pasting in formatted text (commit ebcd7a1 and working changes, 66 requirements accepted): 20 000 random documents, also
with tables: the text always matches, in 29 an emphasis was lost; three `FuzzRoundTrip` runs of 58 s each with no
finding. Headless Chrome, macOS: the clipboard from Word on a Mac (a trial document with a heading, lists, a link and a
table) and hand-written patterns of the clipboard formats of Word, Google Docs, web pages and VS Code. Not checked: Word
and Excel on Windows, Firefox, Safari.

Links in formatted text (commit 18cad7b and working changes, 67 requirements accepted): headless Chrome, macOS: creating,
changing, deleting and Undo, keyboard and mouse, refusal with a wrong address, kept title and relative address, pasting
an address over a selection, closing with a click outside. Not checked: Windows, Firefox, Safari, a screen reader.

## 2026-12-16: styles, fonts and the first runs on a station

Commit 568c372 and working changes. Contrast computed with the WCAG formula for 12 colour pairs per style: storm,
graphite and laboratory have at least 4.5:1 for text and 3:1 for field borders. The current styles do not fully meet
these thresholds: field borders 1.5–1.9:1 (light, dark, coffee, rainy-day), "ok" and "warn" on the page background
3.9–4.1:1 (coffee, rainy-day), helper text on the page background 4.3:1 (rainy-day). Headless Chrome, macOS: 28 font
files loaded, the choice of font and style passes into the frame with the form. Not checked: the look of the fonts on
Windows.

`FuzzRoundTrip` on M6 (darwin/arm64, 6 processes), tries of 20 min, each up to the first finding: 1.1 million executions
(a tab written as a code at the end of the text; test fixed), 15 thousand (the same in the middle of the text; test),
7.7 million (a code block under an unclosed marker; **reading bug, fixed**), 6.8 million (an empty line at the end of
unclosed code in a list item; test). The findings are in `cmd/sformdemo/testdata/fuzz`.

Further tries on the same day (commit 277a7db and working changes), also up to the first finding, from 1.2 to 22.7
million executions: four reading bugs, fixed (a list item with only `[x]`, an emphasis after U+FFFD, a non-breaking
space at the end of a heading, a link definition name broken over two lines), and four inaccuracies of the test with
addresses that become links on their own.

Tries 12–17 (commit 60b27b4 and working changes), from 5.1 to 47.4 million executions: four further reading and writing
bugs, fixed, and two defects of the fixes themselves, caught before the commit.

## 2026-12-16: slider and stage progression

Commit 60f4644 and working changes. `go test -race -count=1 ./...` passes in both modules. Headless Chrome, macOS, real
keys and mouse: the first arrow and click choose the start of the scale, End, Delete, ×, a click on a state's name, a
vertical slider; layout in a 500 px window. The slider line has at least 4.3:1 against the background in all styles
(WCAG formula; the first version had 2.3:1). Not checked: Windows and its high contrast mode, Firefox, Safari, a touch
screen, a screen reader.

## 2026-12-16: checklist and the first clean fuzzing try

Checklist, commit 2ba207e and working changes: `go test -race -count=1 ./...` passes in both modules. Headless Chrome,
macOS, real keys and mouse: choice, arrows, Delete, gaps after the default button, a comment and an immediate click
on the next question, changing an answer with the comment kept, a 480 px window. Not checked: Windows, Firefox, Safari,
a touch screen, a screen reader.

`FuzzRoundTrip`, try 18 on M6 (code as in 60f4644): 20 min, 6 processes, 63.8 million executions, no finding.

## 2026-12-16: history, value changes and signature

Commit 8fdf70a and working changes: `go test -race -count=1 ./...` passes in both modules. Headless Chrome, macOS: the
nonconformity report from the report to an approved decision (a signature with a password, a decision change after
signing, refusal to go further, return to the signed content, history with the changes). Not checked: Windows, Firefox,
Safari, a touch screen, a screen reader.

`FuzzRoundTrip`, a campaign of 24 core hours on M6 (commit 2ba207e): interrupted after 108 s and 3.7 million executions
by a finding that try 18 did not hit (an underscore after U+2029 read as emphasis; **reading bug, fixed**, seed in the
corpus). After the fix two short runs on M4 (60 and 75 s, 2 processes, 1.5 million executions together) with no finding.

## 2026-12-16: disabled, read-only and answer icons

Commit c28b72d and working changes. Invoice golden file changed: read-only fields have the class `sf-readonly` (four
lines). Headless Chrome, macOS: the example „Wyłączone i tylko do odczytu” in the styles light, coffee, graphite,
laboratory, the checklist with icons in light, dark, coffee, storm. Not checked: Windows and its high contrast mode,
Firefox, Safari.

`FuzzRoundTrip`, try 19 on M6 (commit 2ba207e and the U+2029 fix): 13 min, 33.5 million executions to a finding: a
thematic break indented under a list item read as an item; **reading bug, fixed**, seed in the corpus.

Try 20 on M6 (with the thematic break fix): 18 min, 60.7 million executions to a finding: the code `&#150;` read
according to the Windows code page instead of as a control character; **reading bug, fixed** (the paragraph stays
untouched), seed in the corpus.

Try 21 on M6 (with the character code fix): 12 min, 35.3 million executions to a finding: a link definition with a label
over two lines read as a paragraph; **reading bug, fixed** (it stays untouched, also in a list item), seed in the corpus.

Try 22 on M6 (all three fixes): 20 min wall clock, 6 processes, 2 core hours, 68.3 million executions, no findings.

## 2026-12-16: matrix

Commit b8f4037 and working changes. Headless Chrome, macOS: choice with the mouse and the arrows (also at the edge of the
grid), undoing with the Delete key, no choice at the default button, the styles light, dark, coffee, graphite, a
disabled matrix and a window 500 px wide (the grid scrolls). Not checked: Windows and its high contrast mode, a screen
reader, Firefox, Safari, touch.

`FuzzRoundTrip` campaign on M6 (commit b8f4037, 24 core hours planned): interrupted by a finding after 21 min wall clock,
6 processes, 2.1 core hours, 64.2 million executions. An HTML block indented too little to belong to the item `*  0`,
read as part of it; **reading bug, fixed**, together with the same bug for a code block. In the corpus the seed from the
campaign and four related cases.

Try 23 on M6 and short local runs after this fix gave three more arrangements of the same family: text right under an
empty item (`* ` and `0`), an empty `0)` indented under text, and a block after an empty line under an empty item.
**Fixed**: the list ends where the item has no open paragraph, and when this cannot be decided, the rest of the document
stays untouched. Then locally 110 s, 2.0 million executions, no findings.

Try 24 on M6 (commit 4a6a9ca): 83 s, 3.3 million executions to a finding: a line under a code block in an item ends the
list, and the editor read it further. **Fixed with a general rule**: when an unindented line stood under the list, and
an indented code or HTML block starts after it, the rest of the document stays untouched. Then locally 110 s, 1.1 million
executions, no findings, but with stalls of a dozen or so seconds (a Time Machine backup was running on the Mac). The
slowest of the 2477 inputs in the working corpus takes 4.4 ms.

Try 25 on M6: 119 s, 5.6 million executions to a finding: code indented in an item (`*     0`) has no unindented
continuation either. **Fixed**, together with an empty item after a line of which it is not known whether it still
belongs to the list. There were no stalls on M6, so those from the local run do not come from the editor. Then locally
110 s, 1.6 million executions, no findings.

Try 26 on M6: 222 s, 10.9 million executions to a finding: an item marker indented by four spaces next to an item is a
continuation of the text, not a new item. **Fixed**. Then locally 110 s, 1.5 million executions, no findings.

Try 27 on M6: 168 s, 7.4 million executions to a finding: after an empty line, text indented too little to belong to the
item ends the list. **Fixed**.

## 2026-12-16: file preview

Commit 4a6a9ca and working changes. Headless Chrome, macOS: a PDF in an `object` element with `default-src 'self'`,
typing in another field does not reload the document (the same element on the page), choosing a file from the list,
rotation and full size of an image, deleting the shown file. Not checked: Edge and Firefox on Windows, Safari, a browser
with the PDF preview turned off, photos from a phone, touch.

Try 28 of `FuzzRoundTrip` on M6: 491 s, 19.4 million executions to a finding: code indented in the second line of an
empty item has no unindented continuation either. **Fixed**.
The local fuzzer stalls are the Mac sleeping with the lid closed (the `pmset` log), not slow inputs.

Try 29 on M6: 955 s, 57.1 million executions to a finding: a paragraph of only the U+2029 character disappeared on
writing and joined two lists. **Fixed**: such a paragraph stays untouched.

Try 30 on M6: 2 s to a finding: `&nbsp0;` is plain text, and the `html` package reads its start as a non-breaking space.
**Fixed**.

Try 31 on M6 (commit c998035): interrupted by a finding: an empty item after an item with a heading that ended the list.
The last bug of the old recognition of the end of a list; seed `heading-under-item`.

## 2026-12-16: blocks in the editor according to the CommonMark algorithm

Commit c998035 and working changes (ADR 0027 point 14). Examples from the specification (652 CommonMark 0.31.2, 673 GFM
0.29): all match, as before; with a block that the editor does not change: 346 and 353 (previously 349 and 357). A corpus
of 61 hard cases: matches. New `TestRandomSources`: 100 thousand sources made only of block starts, also with only one
block changed; on the first run with 800 thousand sources, no findings. Along the way it found a paragraph right above a
table and a tab in a code block's info string, because of which the document could not be sent back (a bug also in the
old code). **Fixed**.

Comparison on local files (private data, not reproducible from outside): 3428 `.md` files, 28.9 MB, both parsers return
each one to the character; unchanged 10.38 MB (previously 10.39 MB); reading time 0.72 s (previously 0.99 s; one run,
the owner's Mac).

A bug found in gomdgo v0.1.1 (reported): a table row ending with a backslash loses its last cell. Until the fix the tests
skip lines with `|` ending with a backslash. Locally `FuzzRoundTrip` 110 s, 537 thousand executions, no findings.

Commit 37a8aa7 and working changes, a copy of gomdgo 8bf5046 (fixed table row and inline code) without either skip in
the tests: `TestRandomSources` on 2 million sources. Finding: a changed paragraph `|` right above an item `- |` became a
table. **Fixed**, no findings after the fix.

Try 32 on M6 (editor from 37a8aa7): 2995 s, 6 processes, 189.8 million executions to a finding: a paragraph of only
`&#1;` disappeared on writing and joined two lists. **Fixed**: it stays untouched, like U+2029. Nothing was found in the
block recognition.

Try 33 (working code after try 32) on E16 (linux/amd64, Core Ultra 7 155H, WSL2), 24 core hours planned: 4315 s, 10
processes, 132.3 million executions to a finding: a space written as a code (`&#10;`, `&#32;`) at the end of a line
counted as a space and turned the line end into a hard break. **Fixed**.

Try 34 on E16 (linux/amd64, Core Ultra 7 155H, WSL2), 2026-12-16 23:54 to 2026-12-17 04:42: 4.8 h wall clock, 10
processes, 24 core hours, 515.6 million executions, **no findings**. Code: 37a8aa7 with the fixes after tries 32 and 33,
committed together with this entry. The tests still skipped the double backtick and lines with `|` ending with a
backslash (gomdgo v0.1.1 bugs).

## 2026-12-17: fuzzers of the form parser and the event server (K6)

Working changes after 5b57b90. The parser has limits (1 MiB, 10 thousand elements, 50 levels; `sform.too-large`) and no
longer joins text in quadratic time. New `FuzzForm` (any file: errors with a code and a line, or repeatable, safe HTML and
a program skeleton) and `FuzzEvent` (any events on the gallery forms through `Preview`: a response without a panic, a
control that cannot be edited does not change its value, the page agrees with the state, safe HTML). `TestRandomForms`
assembles forms from the vocabulary (attribute values according to kind, elements only where they may stand) and plays
random events on them, `TestRandomEvents` plays random events on the gallery forms.

The first run (60 thousand tries, the owner's Mac) found: a control with `name` and `value="{…}"` passed the check, and
the page crashed on opening (a panic in `boolProp`). **Fixed**: the parser reports `sform.conflict` (ADR 0003 point 8).
After the fix 60 thousand random forms (10.8 thousand valid, 34 of 38 elements) and 6 thousand event scenarios on the
gallery forms with no findings; coverage of the `sform` package by the random tests alone 73.7%.

Short local runs (`-parallel 2`): `FuzzForm` 45 s, 1.19 million executions; `FuzzEvent` 30 s, 20 thousand executions; no
findings in the library (the first two findings were bugs of the checker: the text " on…" in an attribute value and a
file without a name, fixed). `FuzzEvent` is slow (about 50–350 executions/s), and Go minimises each new interesting input
for up to 60 s, during which the counter stands still; this is not a hang.

## 2026-12-17: text renderer, stage 1 (ADR 0035)

Base commit `53aca48` plus the stage 1 changes. Golden files: 7 gallery examples × width 80 and 48 × ASCII and Unicode
(`sform/testdata/text`, 28 files). `checkText` (every line at most the given width, in ASCII non-ASCII characters only
from the form's text, a repeatable result) runs in `checkForm`, so `FuzzForm` and `TestRandomForms` cover it. The owner's
Mac: 30 thousand random forms with no findings (7 s); `FuzzForm` 60 s, `-parallel 2`, 1.0 million executions, no
findings. `TestTextWidth` draws a form with wide characters, combining characters and long words at all widths 1–130.
Footnotes (ADR 0035 point 8): `TestTextFootnotes` checks that long values do not change the shape of the form (widths of
all lines as with an empty one), each truncated value has one footnote with a path, and the footnote of a multi-line
field has the whole value.

## 2026-12-17: text renderer, stage 2 (ADR 0035 point 11)

Base commit `9d1f1f5` plus the stage 2 changes. `TestTextDrawsEveryElement` (TXT-007): every content element or control
has a text hook. Golden files: the whole gallery (31 examples) with preview data and a fixed instant × width 80 and 48 ×
ASCII and Unicode, 124 files in `sform/testdata/text`; the test also checks the width of every line. `checkText` now also
draws a window with preview data (at odd widths). The owner's Mac: 20 thousand random forms with no findings (5 s);
`FuzzForm` 120 s, `-parallel 2`, 0.9 million executions, no findings. The run revealed quadratic narrowing of grid
columns with a very long value (fixed: the column width is limited to the space right away) and an en dash in the page
range in ASCII output (fixed).

## 2026-12-17: text renderer, stage 3 (ADR 0035 point 12)

Base commit `d91eef7` plus the stage 3 changes. `TestTextColor` (TXT-008): text with colours, after removing the ANSI
codes, is identical to the text without colours, every line with a code ends with a return to the normal font; `checkText`
makes the same comparison (width 61), so `FuzzForm` and the random forms cover it. `TestRuntimeServesText` and
`TestTextCommand` (TXT-009): the window's `text` address (limited width, no colours, 403 for another machine),
`Runtime.Text` and the `sform text` command. `/play/`: a test of the page and of the preview text address; by hand (curl,
port 8766) the text of a live window of the `InvoicesForm` program with data and in Polish. The view in the browser was
not checked (the Chrome extension was not connected); the syntax of `play.js` was checked by the system's JavaScript
engine.
Along the way: `TestProcedureContinuesAfterQuestions` (modal windows, `instances_test.go`) is sometimes unstable and
depends on timing: 300 repetitions gave 5 failures on commit `d91eef7` unchanged and 8 with the stage 3 changes (the page
gets an empty address instead of HubForm after the last answer). The stage 3 changes do not touch modal windows; to be
explained separately.

## 2026-12-17: copying as text, stage 4 (ADR 0035 point 13)

Base commit `d991d09` plus the stage 4 changes. `TestCopyAsText` (TXT-010): buttons only at containers with `copyable`
and only in a live window; the `copy` event with the page's values gives the text of the group alone (with the typed
value, without other groups) in the width from the page, the whole form with both tabs in at most 120 characters and
without colours, the tab alone; an element without `copyable` gives empty text. The gallery text golden files unchanged
(the attribute does not change the drawing). By hand (curl, port 8766): buttons in the `30-layout` preview and the text
of a group with a typed value. The clipboard in the browser was not checked (the Chrome extension was not connected); the
syntax of `sform.js` was checked by the system's JavaScript engine.
`FuzzEvent` now also sends `copy` events (width as a number or as any word) and checks that no line of the copy exceeds
120 characters; locally 90 s, `-parallel 2`, 27 thousand executions, no findings.

## 2026-12-17: tabs in the copy, disabled container (ADR 0035 point 14)

`TestCopyShowsOpenTab`: the copy of the whole form has one bar with the open tab in brackets before the frames of both
tabs. `TestDisabledContainerCaption`: the name of a disabled tab has `data-sf-off`, and switching `enabled` through a
check field gives a patch with `off`; in the text `Kontakt [off]` in the bar. Chrome (port 8766, `31-tabs` with a disabled
tab and `copyable` on the form): the name „Kontakt” dimmed, copy icons at the title and on the tab frame; a click gave the
message „Skopiowano”, and the macOS clipboard (`pbpaste`) had the bar `⟦ Dane ⟧  Kontakt [off]` and both tabs in frames
(width 120).

## 2026-12-17: motion in the tree and the fixed tree (ADR 0015 points 8–9)

Motion: Chrome (port 8766, `42-tree`), height of the row content every few dozen ms: collapsing 22 → 15 → 4 → 0 px,
expanding 7 → 18 → 23 px, twice with the mouse and once with the keyboard; after the motion no animation class remains on
the page.
Fixed tree: `TestTreeNodesFromFile` (nodes in file order, `collapsed` on a node, a procedure with a record number, the
same picture in `Form.HTML` and `Form.Text`, a skeleton with `sform.Tree[sform.TreeNode]` without a row struct),
`TestTreeNodesChecked` (columns and nodes at once, a repeated value, missing `value`, a column in a node, a node outside
the tree, another field type). The example „Węzły w pliku” in `42-tree`; text golden files refreshed. `go test ./...`
passes in both modules; `FuzzForm` 60 s locally (`-parallel 2`) with no findings. `TestProcedureContinuesAfterQuestions`
failed once in a full run (known instability, entry above) and passed in the next one.

## 2026-12-17: unstable `TestProcedureContinuesAfterQuestions` fixed

The cause was in the test, not in the library (a trace of requests in the page handling, 400 runs): after the answer to
a question the form page gets an intermediate state with `data-sf-sync`, and the test, instead of sending `sync` from this
page, opened the address once more. When the procedure managed to finish in the meantime, the reopening itself went to
HubForm, and a `sync` sent from HubForm gave an empty address. The browser does what the test now does: it sends `sync`
from the page it got (the helper `web.client`). Before the fix about 1.5% failures (5–8 in 300), after it 2000 runs
without a failure, 300 with `-race` clean.

## 2026-12-17: window menu (ADR 0037)

`TestMenuItemsRunProcedures` (items call procedures through `click`, a disabled item and an item in a disabled submenu
call nothing, the menu above the fields, the text „Plik  Pomoc”), `TestMenuShortcuts` (good and bad shortcuts, taken
shortcuts, `Alt`, `Cmd`, a repeated shortcut, a menu not at the top, two menus, a separator outside a submenu, a submenu
without a caption). The example `21-menu` in the gallery, text golden files added. Chrome on the Mac (8766): `/play/keys`
with a field in focus: `⌘S`, `F9` and `⌘⇧E` call `KeyCtrlS`, `KeyF9`, `KeyCtrlShiftE`, and control+S nothing (on the Mac
`Ctrl` from the file is `⌘`); in `21-menu` Tab, arrows and Enter open „Plik”, the submenu „Eksport” and run „Do CSV”. A
bug found in Chrome: an item in a closed list was considered unavailable and the shortcut did not work; fixed in
`menu.js`. Shortcuts taken by the browser cannot be checked by the tool (the presses bypass the browser); that trial
belongs to Michał.
Fix after Michał's remark (2026-12-17): with „Edycja” open, hovering over „Pomoc” (an item without a submenu on the bar)
did not close the list. Now hovering over a plain item closes the lists open next to it. Chrome (8766): Edycja → Pomoc
closes the list and turns off the highlight; in „Plik” Eksport → Drukuj closes the submenu.
Michał's second remark (2026-12-17): after passing through „Pomoc” (a command on the bar) returning to „Edycja” did not
open it, and after clicking „Pomoc” hovering over „Edycja” did not either. Added an "active menu" state as in Windows
(`data-sf-active`): from a click on the bar until a click outside, Esc, running a command from a list or clicking the open
item again. Chrome (8766): Plik → Edycja → Pomoc → Edycja opens „Edycja”; a click on „Pomoc” calls `HelpClick`, then
hovering over „Edycja” opens it; after Esc hovering over „Plik” opens nothing.

## 2026-12-17: toolbar (ADR 0038)

`TestToolbarRunsProcedures` (buttons call procedures, a toggle one changes `Down` before the procedure, a disabled one
calls nothing, `down="true"` at the start, the toolbar under the menu and above the fields, text), `TestToolbarChecked`
(an empty toolbar, a separator alone, missing `icon` or `caption`, a toggle without a name, `down` without `toggle`, a
toolbar not at the top, two toolbars, `<tool>` outside a toolbar; menu and toolbar in both orders). The example `21-menu`
with a toolbar, text golden files refreshed. Chrome (8766): „Filtr” pressed after a click (`aria-pressed="true"`), log
`FilterClick`, `SaveClick`; arrows and End move over the available buttons, skipping the disabled „Eksport”; at a preview
width of 190 px the last two buttons go down to a second row.

## 2026-12-17: `events="by-name"` (ADR 0004 point 18)

`TestEventsByName`: a button, a menu item and a toolbar button without `onclick` call `{Name}Click`, an explicit `onclick`
stays, a button with `result` has no procedure; a missing `CloseClick` from the convention alone: `Bind` passes, one
warning, the click calls nothing, and `SaveClick` works; a missing procedure written in `onclick` stops `Bind`; without
the option the contract has only explicit `onclick`; `events="yes"` is `sform.bad-value`.

## 2026-12-17: window split and status bar (ADR 0039)

`TestSplitKeepsDivider` (the starting position from `first`, `open` with 45 accepted, 47, 85 and "x" skipped, 80
accepted, the stylesheet has widths for every position), `TestStatusBar` (text from the file at the start, `Text` and
`Tone` from the program, a fixed field, the bar at the end, text), `TestSplitAndStatusChecked` (one and three parts, a
wrong `first` value, an empty bar, a field without a name and text, a wrong meaning, content after the bar, two bars, a
bar in a group, `<cell>` outside a bar; menu, toolbar, split and status bar together). The example `33-split` in the
gallery, text golden files added. Chrome (8766, the form in a separate tab): dragging the divider with the mouse, Home →
20%, two arrows → 30%, three more → 45%, and after a page refresh still 45%; in a narrow preview the parts stand one under
the other; with content taller than the window the status bar stands at the bottom of the window (the bar's bottom = the
window height, 836 px).

## 2026-12-18: status bar at the bottom of the window and a fix from fuzzing

`<status anchor="window">`: `TestStatusBar` checks that without the attribute the page does not have it, and with it the
page has `data-sf-anchor` and a rule in the stylesheet; `TestSplitAndStatusChecked` rejects another value. Chrome (8766,
the preview „Podział okna i pasek stanu”): a short form, the bar's bottom at 658.5 px with a window height of 658 px,
without scrolling; with content 2000 px taller and scrolled by 500 px the bar is still at the bottom of the window. A fix
for trailing spaces in text (a bug from the `cb9d356` campaign, `docs/test-log.md`): the seed
`FuzzForm/9b49a318f46abd0d` passes; `FuzzForm` locally 90 s, `-parallel 2`, no errors.

## 2026-12-18: browsing the choice list in a window (ADR 0013 point 9)

`TestLookupBrowsesInDialog`: in an `App` only a field with `browse="dialog"` gets a window; a list cut down to 20 of 30
has „Pokaż wszystkie (30)…”, choosing that row leads to the window (a tab, column captions also with a quotation mark,
15 rows per page), opening a row returns to the form and chooses the record with one `onchange`; `browse:` with text
shows what the program found for the text, and „Anuluj” keeps the choice; without `App` the field has no window.
`TestLookupBrowseChecked`: another `browse` value is `CodeBadValue`, a column without a field in the record stops
`App.Add`. Chrome (8766, the invoice in the demo, a file of 60 buyers): arrow down opens the list with 21 items, the last
one „Pokaż wszystkie (60)…”, Enter on it opens the „Nabywca” window (1–15 of 60, 4 pages); the City filter „Lublin”
leaves 8 rows; pointing at a row enables „Wybierz”, and „Wybierz” returns with „Perła Serwis” in the field; the arrow
button opens the window right away, a double click on a row chooses „Mewa Handel”, the cursor returns to the field.

Addition on the same day (icons and pointing at the chosen record): the test checks that a list opened without typing
points at the chosen record (`sf-lookup-at`, `aria-selected`), and the window for „Firma 20” opens on page 16–30 with
that row pointed at. Chrome (8766, invoice): after choosing „Wisła Rolnictwo” the arrow opens the window on page 4/4 with
it pointed at, the „Anuluj” and „Wybierz” buttons have icons, „Wybierz” is available right away; after choosing „Fregata
s.c.” arrow down opens the list with this record highlighted (`aria-activedescendant` on it).

Second addition (the „…” button and „Wyczyść wybór”): the test checks that a field with `browse` has a „…” button, that
the window in an optional field with a choice shows „Wyczyść wybór”, and hides it without a choice, and that „Wyczyść
wybór” removes the choice with one `onchange`. Chrome (8766, invoice): „…” stands between the text and the arrow,
separated by a line; a click opens the window, in which „Wyczyść wybór” is hidden (a required field); the arrow expands
the list (21 items); after typing „Gda” Ctrl+Enter opens the window with 9 buyers from Gdańsk.

## 2026-12-18: confirmation question (ADR 0040)

`TestConfirmAsksBeforeTheAction` (through `App`): a button with `confirm` moves the page to the question window with
„Tak” and „Nie” („Nie” the default, at the end); „Nie” does not call `onclick`, „Tak” calls it; a menu item the same; a
file list with `confirmdelete` keeps the file after „Nie”, after „Tak” deletes the right one; the grid asks with text
from the program (`{RowQuestion}`, the row's name) and after „Tak” deletes the row; without `App` the click goes through
without a question. `TestConfirmChecked`: `confirmdelete` without `deletable` is `CodeConflict`, `confirm` on an edit
field is `CodeUnknownAttribute`. Not checked separately in the browser: the window is `Ask`, checked earlier.

## 2026-12-18: standard actions (ADR 0041)

`TestActionRunsTheStandardAction`: a form with `events="by-name"` and elements with `type` has only the `Action` method
in the contract; `save` with an empty required field does not reach the program, and the field shows an error; `cancel`,
the menu item `new`, the toolbar button `next` and a valid `save` call `Action` with the right action, in order; a field
error set in `Action` is visible on the page; the skeleton has `func (f *ActionForm) Action(a sform.Action) {}`.
`TestActionChecked`: `type` with `onclick` is `CodeConflict`, `type="print"` is `CodeBadValue`, `type` on an edit field is
`CodeUnknownAttribute`, a program without `Action` does not pass `Bind`. The example
`goslogicgo/examples/shop/ProductForm.sform.xml` passes `sform check`. The gallery „Menu i pasek narzędzi” uses
`type="new"` and `type="save"` in the menu and on the toolbar.

## 2026-12-18: XSD schema and vocabulary description (ADR 0042), reason window (ADR 0022 point 6)

`TestSchemaIsCurrent`: `schema/sform.xsd` (918 lines) equal to what `sform schema` writes, and valid as XML.
`tools/schemacheck` (a separate module, `goxsdgo` v0.7.1): the schema compiles, all 44 `*.sform.xml` files of the
repository that the parser accepts are valid according to the schema; an unknown element, an unknown attribute,
`type="print"`, `visible="maybe"`, `<form>` without a name and a file starting with `<fields>` are rejected; the same
`type` passes on a column (`number`) and on a button (`save`). `TestSchemaLocationOnTheRootOnly`:
`xsi:noNamespaceSchemaLocation` only on `<form>`. `TestVocabularyDescribesEvents`: events of a button and of a grid with
a row number (`onselect` yes, `oncancel` no), `decimals` on a column with the condition `type=number`.
`TestAskReasonNeedsAReason`: „OK” with spaces does not close the window, with a reason it returns it without spaces at
the edges, „Anuluj” returns an empty reason and `false`.

## 2026-12-18: one rule for attributes, `var` (ADR 0043)

`TestVarChecked`: `var` with an attribute that the element does not have, with a typo, on a group without an element
with that attribute, with a repetition, with `all` next to other names, with `name` or `multiple`, empty; braces on
`multiple` and on `onclick` are rejected; `var="all"`, `var="deletable"` on a form with a grid and braces on
`deletable`/`editable` pass. `TestVarLetsTheProgramChangeOnlyWhatTheFormNames`: `Set` changes `label` and `deletable`
from `var`, rejects an attribute outside `var`, an attribute with braces, `name` and a wrong value (codes); `Get` gives the
value from the braces and the default; `Visible` in a group with `var="visible"` changes, `Enabled` of a button outside
`var` comes back and goes to `Warnings`; a second window of the same form has its own values (the same text as before the
change); a form without `var` shares the tree. `TestVarInVocabularyAndContract`: `Fixed`, `Default`, `var` with a list of
names in the vocabulary description, the variable attributes in the contract. Schema regenerated (`var` as `xs:list`),
`tools/schemacheck` passes. Demo: five state notes got `var="visible"`; the tests of forms that change state
(`InheritForm`, `MenuForm`, `LiveForm`) got `var`.

## 2026-12-19: `<grid>` instead of `<table>` (ADR 0044)

A rename without a change of behaviour. All tests (the main module, `cmd/sformdemo`, `tools/schemacheck`,
`internal/project`) pass after the rename; the golden file `testdata/invoice.golden.html` differs only in the class
`sf-grid*` and the attribute `data-sf-grid`, the gallery text golden files are the same (only the file names
`40-grid-browse`, `41-grid-edit` changed). Schema regenerated (`grid.type`), all form files of the repository pass
validation. A new case in `TestErrors`: `<table>` gives `sform.unknown-element`.

## 2026-12-19: shared events (ADR 0045)

`TestSharedEventsInTheVocabulary`: a field and a button have four events, a group and a tab enter and exit, a note click
and hover, a menu item and a toolbar button only `onclick`, the form nothing new; grid events without a row number;
`onclick` on a group, `onenter` in a grid column and `onhover` on a menu item are rejected.
`TestSharedEventsCallTheProgram`: the page gets in `data-sf-on` only the listened events; the order enter, click,
change, exit (with the new value), exit from the group, hover, enter with `events="by-name"`, button click; a disabled
field does not report a click, an unlistened hover calls nothing, missing methods with `by-name` give no warnings.
`TestSharedEventByNameWithAWrongSignature`: `PlainExit(int)` is a binding error. `TestContractNamesTheContainer`:
`Field.Parent`. The random events (`TestRandomEvents`, `FuzzEvent`) got the step `h` (enter, exit, hover); the run found a
bug right away (a click on a row action went the new way without a row number), fixed before the commit. The gallery
example `34-events`; in Chrome (the `/play/` preview) the call log showed: enter the group, enter the field, change, exit
the field, click on the second field (without exiting the group), hover over the note, exit the group when moving to the
consent field, change and click of the consent, enter and click OK.
A short `FuzzEvent` locally (60 s, `-parallel 2`): 13 967 executions, 11 new inputs, no error.

## 2026-12-20: layout without coordinates (ADR 0046)

`TestLayoutModes`: `auto` puts fields in a caption column (`sf-fields`), and consecutive groups in a row (`sf-hz`);
`vertical` puts groups one under another; `horizontal` puts fields next to each other, each with its caption in its own
cell, and a field with `grow` takes the rest; `tabbed` makes a tab out of a group (without a frame and legend) and out of
a single control; `fixed` passes down to the caption column, the row and the split; a multi-line field by default has its
caption above it, and `captions="above"` changes every field; `as="area"` gives an area without a frame named by the
caption; `<row>` stands in the caption column.
`TestLayoutFromTheProgram`: `layout="{Mode}"` switches the same container between tabs and the vertical layout.
`TestLayoutErrors`: `<fields>`, `<panels>`, `<tabs>`, the `label` attribute, wrong `layout` and `as`, a collapsible group
with tabs and `layout` on a control are rejected. All forms of the repository, the tests, the gallery and the golden
files moved to the new notation (HTML and text golden files refreshed and reviewed; the examples `30-layout` and `31-tabs`
written anew). In Chrome (the `/play/` preview on a copy of the demo): the groups „Dane osobiste” and „Adres” next to each
other, the search fields in one row with captions above them, a tab opened through `focus`, a tab with only the „Uwagi”
field; with a preview 420 px wide the plain groups stood one under another, and the captions above the fields, the
columns with `fixed="true"` stayed next to each other and the page scrolls sideways (604 px of content). A short
`FuzzEvent` locally (60 s, `-parallel 2`): 30 974 executions, 11 new inputs, no error.

## 2026-12-20: record choice column without `source` (ADR 0013 point 10)

`TestLookupColumnWithoutSource`: the file passes the check; the contract has one finder with an empty name, grid `T`,
field `Product` and a column; the skeleton does not write a method for it; `Bind` of a Go program returns "missing
source: the column Product of the grid T"; the preview without a program opens a list of records in the cell.
`TestLookupColumnContract` no longer expects a file error without `source`.

## 2026-12-20: program without a Go struct, step 1 (ADR 0047)

`program_test.go`, the test program `scripted` (records the calls):
- `TestProgramHandlesEventsAndState`: `create` sets values of four types (text, a number from `int`, true/false,
  date) and the page shows them; a field change, a click and `type="save"` arrive in this order as
  `change`, `click`, `action`; the click reads the number as `Decimal`, increases it and disables the field through
  `var`; the page gets in `data-sf-on` only the listened `exit`; the procedure names `~…` do not reach the page.
- `TestProgramStateErrors`: error codes of `Get`/`Set` (unknown control, a property outside `var`, wrong type, unknown
  attribute, a button without a value); an empty number is `nil`; `enabled` is `bool`.
- `TestProgramErrors`: `UserError` and a plain error come back in the event response, the window stays; an error in
  `create` gives the page „Nie można otworzyć formularza” with the text.
- `TestProgramMismatch`: an unknown element, an unknown event, a procedure from the file that the program does not
  listen to, braces and a grid are `AddProgram` errors; an unhandled `events="by-name"` is not.

## 2026-12-20: program without a Go struct, step 2 (ADR 0047)

`TestProgramCreatesAndWaits`: `Create` calls `create` with an argument (the list `[FV 2026]` arrives unchanged) before
showing, and `Set` on the new window is visible on the page of the modal window; `show` arrives when it opens;
`CloseWithValue(int64(1042))` returns from `ShowAndWait` as `int64`, a button `result="no"` as the text `"no"`;
`CloseOwner` while waiting gives the error `sform.window-gone`; `Show` leads to the new window; `Validate` with an empty
required field gives `false` and marks the field. A run with `-race -count=3` (program tests, `Ask`, dialog windows)
without races.

## 2026-12-20: program without a Go struct, step 3 (ADR 0047)

`TestProgramGrid`, the program `shop` with three records under the keys `FV/1…3`: the first page (`pagesize="2"`)
arrives with `Query{Offset:0, Limit:2}`; sorting arrives as `SortKey{Name}` and the program performs it; a price change
gives `change` with the key `FV/3` and the row's values in their types, and `SetCell` computes the value (900); `post`
hands the row to the program; a refusal to delete (`UserError`) keeps the row and shows the reason, and an accepted delete
removes it; a new row gets in `newrow` the key `new/1` and a quantity through `SetRow`, a `post` error keeps it in
editing, and the corrected one reaches the program under this key; `Refresh` in a field change fetches the page anew.
`TestProgramMismatch`: a grid without `GridProgram` is an add error.

## 2026-12-20: program without a Go struct, step 4 (ADR 0047)

`TestProgramLookupsValuesItems` (the program `crm`): the braces `{Title}` and the list `source="Units"` from the program
on the page; a grid cell shows a record from `Rows` given as `Row`; searching in a field goes to the finder
`FindCustomers`, in a column without `source` to `Lines.Product`; the finder returns more fields than the list shows;
the chosen record comes back in `Get` and in the row's values as `Row` with a key.
`TestProgramFieldMessagesAndDestroy`: `UserError{Element: "Qty"}` is not a window message, it puts a message at the field
and the cursor; a field change removes it; `CloseOwner` gives `destroy`; `UserError{Element: "Items.Price"}` in `post`
keeps the row in editing with a message at the cell. `-race -count=3` (tests of the program, windows, `Ask`) without
races.

## 2026-12-20: field tools (ADR 0048)

`TestFieldTools`: `tools="copy clear"` on `<form>` gives tools to every `<edit>`; a group with `tools=""` and a field
with `tools="copy"` change them; a read-only field only `copy`, a disabled one and a password nothing; an empty value
starts with the tools hidden (`data-sf-empty`); the buttons have `tabindex="-1"`; clearing is an ordinary change; a word
outside the list, a repeated word and `tools` on `<note>` are file errors; the vocabulary gives the type `names` and the
inheritance `down`. The `10-edit` text golden files got a new field from the gallery (without drawing the tools).

## 2026-12-20: yes/no in the middle of the column, dates in digits of equal width

Grid: a `bool` column has the class `sf-mark` in the header, in the cells and in the check field in editing (`text-align:
center`), and in the text renderer the mark stands in the middle of the column (`cellAlign`, golden files `00-overview`
and `41-grid-edit` changed only in this column). A date column has the class `sf-date` (`font-variant-numeric:
tabular-nums`). Chrome, gallery „Tabela: edycja”, dark theme: the middle of the mark 504.16 px, the middle of the header
„Aktywna” 504.17 px, the same in row editing; „Lista faktur”: date cells with `tabular-nums`. The grid tests'
expectations got the new classes.

## 2026-12-20: a number in a column without `type` (ADR 0049)

`TestColumnShowsNumber`: `format="money"` shows 1 234,50 and 3,00 (also the total 1 237,50), `decimals="1"` with `int`
shows 7,0; a text field in such a column is a `Bind` error with the description `Net (number)`, and a program without a
Go struct with the type `text` gets an error at `AddProgram`; `format="nip"` on a column without `type` is a file error.
Vocabulary: `decimals` on every column, `format` as text (other rules with `type="edit"`), `min` only with
`type="number"` or `type="date"`. Gallery `40-grid-browse`: Netto without `type`.

## 2026-12-20: empty number and date cells (ADR 0050)

`TestEmptyCells`: a row with `*Decimal` and `*time.Time`; `nil` without text, after the filled ones in ascending order,
outside the total (2,00); the `number` editor for `*Decimal`; clearing gives `nil`, „3,5” gives a pointer to 3.5.
`TestProgramEmptyCells`: the program gives `nil` in `Rows`, the cell without text; a required empty price does not pass
`post` (a message at the cell), after typing 2,5 the `post` event carries `Decimal` 2.5, and an empty value `nil`.
`-race` (tests of the program and grids) without races.

## 2026-12-20: debug log (ADR 0051)

`TestDebugLog`: without `App.Debug` the page has no `sf-debug`; with it `create` appends 505 lines and a text with two
lines, the page has `role="log"`, `data-sf-lines="3"` and the last lines, the window keeps 500; two `<debug>` are a file
error. The `34-events` text golden files got the log header (the preview has debugging on).
`TestProgramEmptyCells` (addition): after a refusal to save the program writes the price through `SetCell` in the event
of another field; the message „Wypełnij to pole” disappears at once, the price 89 stands in the cell.

## 2026-12-20: font of numbers and dates, Esc, the status bar cell class

Chrome, the demo on 127.0.0.1:8766: the date cells of the invoice list have `"Encode Sans Condensed"` (font loaded);
Esc after a click on the background closes the invoice list; the `<row>` cells have `overflow: visible` and no lines
(previously the status bar's `.sf-cell` rule clipped the focus outline); the status bar in the gallery unchanged;
`<debug>` with the gap `--sf-gap`. `TestFonts` checks the new files, the checksums and the licence.

## 2026-12-20: application bar and styles (ADR 0052)

`TestAppbar`: name and version from the program, without `App.User` without a person, the list of styles only from
`App.Themes`; the choice „burza” goes to the settings store (`~app`), a style outside the list is skipped, the next
window after a "restart" has `data-sf-theme="storm"`; closing leads to `~closed/`, closes the windows and calls
`App.Quit`; two `<close>` are a file error. The `21-menu` text golden files got the bar.

## 2026-12-20: digits in grids in every style

Chrome on macOS, demo `02bcb42`, width of „1111111111” / „8888888888” at 16 px with `tabular-nums` in the style's font:
system, light, dark 97.7 / 97.7; storm 92.5 / 92.5; graphite 96.0 / 96.0; laboratory 84.6 / 84.6; rainy
(Optima) 89.0 / 89.0; coffee (Georgia) 68.8 / 95.4. Coffee and rainy got `--sf-figures` (ADR 0052 point 6a).
Candara and Segoe UI on Windows were not measured (no Windows in this session).

## 2026-12-20: application bar at the top of the page

Chrome, the demo on 127.0.0.1:8766: the bar at the top edge across the whole width, the form under it without
overlapping; with the class `sf-modal` (the look of a modal window) the bar stands above the grey background, the small
window under it; the document height equals the window height (836 px), without scrolling.

## 2026-12-20: collapsible debug log

`TestDebugLog` (addition): the log starts expanded; after the `open` event with `false` the page has `<details>`
without `open` and the last entry in the header. Chrome, gallery „Zdarzenia wspólne”: a collapsed log stays collapsed
after further events and shows the last entry.

## 2026-12-21: a run of fields without captions (ADR 0046 point 12)

`TestLayoutModes` (four new cases): a run without captions has `sf-untitled` and has no empty `sf-label`; a mixed run
unchanged; a caption in braces and in `var` counts as a caption; a caption above the field and the label of a column check
field do not need one. The HTML golden files `customer` and `invoice` and the text golden files `30-layout` reviewed.
Chrome: gallery „Układ”, group „Bez tytułów”: the field and the check fields start where the note under them does.

## 2026-12-21: „Nie pokazuj więcej tego komunikatu” (ADR 0040 points 6–11)

`TestConfirmSkip`: the field only with `confirmskip`; „Nie” with the field checked remembers nothing; „Tak” with the field
remembers the consent in the settings store (it comes back after the App memory is reset); another question still asks;
`askagain` restores the question and does not add `Action` to the contract; a changed fixed question text asks anew.
`TestConfirmChecked`: `confirmskip` without a question is `conflict`. Chrome, a trial program with `App`: the question
window with the field under the question; after checking it and „Tak” the button works without a question, after
`askagain` the question comes back.

## 2026-12-21: chosen answers of a question (ADR 0040 points 12–14)

`TestConfirmAnswers`: own texts (fixed and from braces), `okcancel` with its own consent, `okcancel` on a file list;
the refusal is the default and at the end; changing the answers in the file changes the consent key. `TestConfirmChecked`:
options without a question, a wrong `confirmanswers` value and identical texts are errors.
Chrome, a trial program: a window with „Usuń tabelę” and the default „Anuluj”.

## 2026-12-21: `Window.Confirm` and the information after `askagain` (ADR 0040 points 15–16)

`TestWindowConfirm` (a program without a Go struct): its own consent with `okcancel`, „Anuluj” gives `false`, a permanent
consent gives `true` without a window, `App.AskAgain` restores the question, without `App` `true`. `TestConfirmSkip`:
`askagain` opens a window with „OK” and a sentence about the restored questions.
Chrome, a trial program: after „Przywróć pytania” a window with this sentence and „OK”.
Chrome: the question window opens with the focus on „Anuluj”; Enter without clicking on the page closes it with a refusal.

## 2026-12-21: `App.LastPageClosed` (ADR 0053)

`TestLastPageClosed` (also with `-race`, the delay shortened to 150 ms): two pages of one owner, closing the first calls
nothing; closing the second and a new stream during the delay (a reload) does not either; after the last one is closed
one call with the owner, and a page of another owner counts separately. Without the function the page has no
`data-sf-presence`, and `~presence` gives 404.
Chrome, a trial program: two tabs hold one lock and one stream; after the first is closed the second takes it over, a
reload does not call the function, and after the last tab was closed the program printed the call after about 5 s.

## 2026-12-21: `App.QuitCloses` (ADR 0052 point 8) and a centred close cross on the bar

`TestQuitCloses`: with the option the page has `data-sf-replace`, the response to `quit` has no `go`, it has `close` with
the application name and a text, the windows disappear, `App.Quit` once; without the option as before. Chrome 2026-12-21
in a separate profile with `--app` (driven through DevTools): without `location.replace`, after three transitions
(history 4) `window.close()` did not close the window and the page showed the fallback message without a button, without
any request after the response; a window with one entry closed; with `data-sf-replace`, after three transitions between
forms the history had 1 entry and the window closed. The icon in `.sf-appbar-close` and `.sf-appbar-user` has `margin: 0`
(it was 0.45em from `.sf-svg`).

## 2026-12-21: question before closing from the bar (ADR 0052 point 9)

`TestQuitConfirm` (also with `-race`): `quit` with `<close confirm confirmskip>` opens the question window with the field
„Nie pokazuj więcej”; „Nie” does not close the windows and does not call `App.Quit`; „Tak” with the field gives the
question window `~closed/`, closes the windows and calls `App.Quit`; the next close without a question; after `AskAgain`
and with `QuitCloses` „Tak” gives the question window the closing of the window. `confirmskip` without `confirm` on
`<close>` is an error.
Chrome `--app` (a separate profile, DevTools), a trial program with `QuitCloses` and two forms: the cross opened the
question window with the field; „Nie” returned to the form (history 1 entry); „Tak” with the field closed the window and
the program printed `App.Quit`; in a new window the cross closed it at once, without a question.

## 2026-12-21: the „Nie pokazuj więcej” footer (ADR 0040 point 18)

`go test ./sform` without golden file changes (the question window has no HTML golden file). Chrome, a trial program with
`<close confirm confirmskip>`: the field under the buttons, behind a line across the whole card, in smaller dimmed text.
I did not view windows without `confirmskip` in Chrome; the stylesheet rule then hides the whole field section.

## 2026-12-21: position of superfluous text and the column in `sform.Error`

A STUDIO report (Michał's remark): `sform.unexpected-text` pointed at the line of the parent element. Now the line
and column of the first non-white character of the text (an incremental counter on the raw file, only when the text is
not empty); an XML syntax error has a column too. `TestErrorPosition` (FMT-002) on the STUDIO example with the letter „Ł”
before the text (the column in characters). `go vet ./...`, `go test ./...`, `cmd/sformdemo`, `tools/schemacheck`,
`internal/project` pass; golden files unchanged.

## 2026-12-21: XSD 1.1 schema and checking with it as opt-in (ADR 0055)

The `xsdcheck` module (goxsdgo v0.8.0, goxsdgo/xsd11 v0.8.0, goxpath3go v0.2.0): the 1.1 schema (70 assertions) compiles;
45 `*.sform.xml` files accepted by the parser pass it in 7.5 ms in total; 32 broken rules give the same code
as the parser, on the same line (two form rules on the `<form>` line). The first run caught three
divergences: `starts-with(@value, …)` on a numeric attribute (the value has a type, so `string()` is needed), a test
case that the parser accepts (`decimals` on a column without `type`, ADR 0049), and the line of the form rules.
Size (M4, `-trimpath -ldflags="-s -w"`): a program with only `sform.Parse` 8.93 MB, with `xsdcheck.Enable()` 12.00 MB.
20 runs on `nonconformity.sform.xml`: 0.46 s without, 0.67 s with the schema compiled at every start.
`go vet`, `go test` in the main module, `cmd/sformdemo`, `tools/schemacheck`, `xsdcheck`; `internal/project` passes;
`schema/sform.xsd` unchanged.

## 2026-12-21: `xs:unique` on control names (ADR 0055 point 8)

Both schemas got `xs:unique` on `<form>`. `tools/schemacheck` (goxsdgo v0.7.1, XSD 1.0) rejects the same name
in a field and in a group, and all files of the repository still pass; `xsdcheck` (XSD 1.1): the same case gives
`sform.duplicate-name` on the line of the second name, like the parser (33 cases). The other tests unchanged.

## 2026-12-21: QMS controls for approval (ADR 0056, steps 1–4)

`due` on `<date>`, `<links>`, `<lifecycle>`, `<diff>`. Tests `TestDue`, `TestLinks`, `TestLifecycle`, `TestDiff`
(CTL-060–063); the text golden files of four `qms-*` examples (clock 2026-12-17) reviewed; `xsdcheck` with two new
cases (35); schemas regenerated. The first run of `TestRandomForms` rejected Polish preview data in ASCII text, so the
sample data are in English as in `<history>`. Chrome (dark theme, `/play/` on 8766): four examples in the group „QMS: do
zatwierdzenia”; a due date with three tones, a click on a link calls `OpenRelated`, a transition calls `Move`; in the
inline differences the deleted and the inserted word touched each other, they got a gap. I did not view the light theme.

## 2026-12-21: `<form width="full">` (ADR 0046 point 13)

`TestFullWidthForm` (FMT-010): the class `sf-full`, stylesheet rules. Chrome, a 1456 px window, the demo invoice list with
`width="full"`: the table across the whole width with a margin, the „Nabywca” column (`grow`) takes the rest of the
space, the buttons under the table at the right edge. I did not view a modal window with `full` or the window's toolbars
(the pin). The other tests unchanged.

## 2026-12-21: `<measurements>` and the due date in a column (ADR 0056 steps 5–6)

`TestMeasurements` (CTL-064): requirement descriptions (±, range, ≥, ≤; in ASCII `>=`), assessment, a result out of
limits with a row background and a counter, an entry that is not a number, `required` at the default button, saving
despite a result out of limits. `TestDueColumn` (CTL-060). The first run showed that the page did not get the new
assessment: the core skips the patch of an element that differs only in the value sent by the page, so the element forces
a redraw (`rt.force`) outside typing mode. `TestRandomForms` rejected `±` and `·` in ASCII text: the characters come from
the renderer's set (`glyphs`). Chrome, dark theme: the entry 5,98 with the limit 6,00 gives „Poniżej dolnej granicy”, the
counter 4 / 5 · poza granicami: 2, the cursor moves to the next field; the due date column with three tones.

## 2026-12-21: `<tiles>`, `<comments>`, `<causes>` (ADR 0056 steps 7–9)

`TestTiles`, `TestComments`, `TestCauses` (CTL-065–067); the text golden files of three examples reviewed. `<links>`
moved to the shared parts from `parts.go` without a change in HTML (golden files without differences). Chrome, style
„Laboratorium”: tiles with tones and arrows; comments with a button at an unresolved one (the label „Załatwione” was
confused with the state „Załatwiona”, changed to „Oznacz jako załatwioną”); in 5 × why the numbers disappeared (the row
is a grid), a CSS counter puts them. Typing the fourth answer and Tab: the fifth question appears, the root cause moves
lower, but the cursor lands after the element, not in the new field.

## 2026-12-21: `<wizard>` (ADR 0057)

`TestWizard`, `TestWizardInTheFile` (CTL-068): the counter, the program's link and its replacement by the wizard's label,
Next with an empty required field stays, the program stops the transition, a hidden step skipped, the transition through
visibility patches, Back without checking, Finish only on the last step with the result `finish`, Cancel with `cancel`;
two new cases in `xsdcheck` (first run: the schema reported the rule on the `<form>` line, the parser on the wizard's
line; the parser now reports on the `<form>` line). The first name of the step, `<step>`, clashed with the scale step in
`<matrix>` (a registry panic), hence `<page>`. Chrome, style „Laboratorium”: the window on a grey background in the
preview, Next with an empty „Plik skryptu” shows „Wypełnij to pole”, Enter after typing goes to step 2 (log: `onstep`),
the cursor in the list of tables. I did not view Esc and the last step in the browser (they are in the test).

## 2026-12-22: form data `*.sdata.xml` (ADR 0061)

Commits 9de3a54, 6bb6636, 214709d. `TestGalleryDataRoundTrip` (DATA-001): for 43 gallery examples the data loaded
into the preview come back from `Window.Data` to the byte (search records skipped, because the window does not return
them). `TestReadDataProblems` (DATA-002): 9 kinds of bad document, each with a code. `TestLoadData` (DATA-003): a full
round trip on a form with every kind of value and a three-level tree, six bad values with a code and line 2,
data of another form rejected. `TestEverySampleRuns`, `TestPlayDataProblems` (DATA-004). `TestDataSchema` in
`xsdcheck` (DATA-005): the XSD 1.1 schema generated for each of the 43 forms compiles in goxsdgo and accepts
its data; seven bad documents (an amount with a comma, the date `15.01.2027`, an item outside the list, an unknown name,
an unknown row field, text in a number field, a repeated value) rejected with line 2. `TestDataCommands`
(DATA-006). The first round trip found: the `<transfer>` list (field `Values` without `multiple`), the answer map of
`<checklist>` one level higher than in my file, the amount „1 250,50” accepted by `ParseDecimal` (the data require
digits with a dot). Memory of the preview types (a STUDIO question): `reflect.StructOf` for the same shape 100 000 times
+3 KB of heap, for 100 000 different one-field shapes +38 MB (go 1.26, M4). Chrome on 8766: the „Dane” tab on the
Przegląd page, changing a value in the data changes the preview, „99,50” gives „dane, wiersz 4: … [sform.data-value]”;
Wskaźniki and Plan miesiąca with Polish data from the files.

## 2026-12-28: data document fuzzer `FuzzData` (SAFE-003)

A SLOGIC report before going public: `ReadData` reads files from outside, and it had no fuzzer. `FuzzData`
(`sform/data_fuzz_test.go`) takes any document and one of the gallery forms with its own `.sdata.xml`: the document
either gives errors with a `sform.*` code, a line in the document and a text, or, written with `WriteTo`, reads again
and writes the same to the byte, and loaded into the preview (`Preview{Data}`) gives a safe page and window data that
can be read. The seeds are the gallery data; `TestGalleryDataIsClean` checks them with the same checker. The owner's Mac
(M4), on code `02e8d3f` with the fuzzer: 90 s, `-parallel 2`, 1.08 million executions, 24 new inputs, no findings.
A campaign of 24 core hours for each fuzzer submitted through `fuzzboard submit` (entry in `docs/test-log.md`).

## 2026-12-28: repository history without the demo binary

Michał's decision before going public („tak przepisz aby usunąć” – "yes, rewrite it to remove it"): the binary
`cmd/sformdemo/sformdemo` (23 MB, Mach-O) had been in the history since the old `1947942`.
`git filter-repo --invert-paths --path cmd/sformdemo/sformdemo` rewrote all commits from that point (the first unchanged one: `ab63805`); the file tree of
the last commit is identical to the byte (`1c9ddad` before and after), the repository has 2.8 MB instead of 24 MB. The
commit hashes in the documents were rewritten according to the filter-repo map; the hashes in commit messages were
rewritten by filter-repo itself. Older hashes that are still around: `1947942` → `9de3a54`, `d5a880e` → `02e8d3f`,
`a474b81` → `8ba70be`, `1c8af13` → `39c6935`. The fuzzing campaign submitted before the rewrite runs on P16 in the job
`gosformgo/gosformgo-a474b81`; its code is `8ba70be`.
