# 0035 Text renderer: a form in ASCII or Unicode characters

Status: direction accepted (Michał, 2026-12-17: „to samo źródło, inne wyjście; obie wersje, ASCII i Unicode” – "the
same source, a different output; both versions, ASCII and Unicode"; „układ responsywny jak w HTML” – "a responsive
layout as in HTML"), details [P]

## Context

The end user must be able to copy a form or a part of it to the clipboard as text (mail, ticket, terminal). First a
renderer is needed that draws the form with characters: for now as a static picture, without behaviour. The format
assumes an exchangeable renderer (ADR 0002), so this is a second renderer next to HTML, not an export from HTML.

## Decision

1. **[U] A second renderer from the same source.** The text renderer asks for state through the same interface as the
   HTML renderer (`state`): a file with values from the program gives a static picture, and a working window (stage 4)
   a picture of what the user typed. The value, state and error of a control are collected by one function shared by
   both renderers.
2. **[U] Two character sets, one table.** A control asks for a character by meaning ("checked box", "frame corner"),
   and the table gives it in ASCII or in Unicode. There are no two renderers and no parallel logic. "ASCII" applies to
   frames and markers; text from the form and from the user stays unchanged (Polish letters too). Icons: skipped in
   ASCII, in Unicode only those that have a sensible substitute (stage 2).
3. **[U] A responsive layout like the page.** The width is the width of the whole output in characters
   (`TextOptions.Width`; when not given, 80). Blocks are drawn from the innermost: an element gets the available width
   and returns a rectangle of lines, and a container composes the children's rectangles below or beside each other.
   Panels stand side by side when each gets at least the minimum column width (the same number as in the stylesheet:
   18rem), otherwise one under another; a field grid has a label column as wide as the longest label, and with a narrow
   output (below 34rem, as in the stylesheet) labels go above the fields. A row (`row`) moves cells that do not fit to
   the next line.
4. **[P] Converting rem to characters:** 1rem is 2 characters of a monospaced font (a character is about 0.5–0.6 em).
   The layout numbers that the stylesheet knows are written once in Go (`layout.go`), and a test checks that the
   stylesheet has the same ones.
5. **[P] The core does not know elements** (`text.go`, like `html.go`; `TestCoreNamesNoElement`). An element draws
   itself through the hook `text`; a control with a value provides only the hook `textInput` (the field itself), and
   the core adds the label, hint and error, as in HTML. An element without a hook: a container draws its children one
   under another, a control shows its value as text in a field frame (stage 1); from stage 2 the test requires a hook
   from every element.
6. **[P] Characters** (ASCII / Unicode):

   | Meaning | ASCII | Unicode |
   |---|---|---|
   | text field | `[Kaniula 18G_______]`, empty `[__________]` | `▕Kaniula 18G       ▏` |
   | number | `[_______120] szt.` (right-aligned) | `▕       120▏ szt.` |
   | drop-down list | `[Wyrób      v]` | `▕Wyrób      ▾▏` |
   | single choice | `(*) Mała  ( ) Duża` | `◉ Mała  ○ Duża` |
   | checkbox | `[x] Pilne`, `[ ] Pilne` | `☑ Pilne`, `☐ Pilne` |
   | slider | `0 |----O-----| 10  4` | `0 ├────●─────┤ 10  4` |
   | button | `[ Zamknij ]`, default `[[ Zapisz ]]` | `⟨ Zamknij ⟩`, default `⟪ Zapisz ⟫` |
   | group frame | `+- Partia ----+` | `┌─ Partia ────┐` |
   | error, required | `! Wypełnij to pole`, `Nazwa *` | `⚠ Wypełnij to pole`, `Nazwa *` |

7. **[P] States without colour.** Read-only: the value alone, without the field frame (the state exists for reading).
   Disabled: a frame of dots in ASCII (`[nieaktywne........]`, `[. Zapisz .]`) and a dashed one in Unicode
   (`┆nieaktywne┆`, `┆ Zapisz ┆`). Disabled checkboxes and single-choice fields: `{x}`, `{ }`, `{*}` in ASCII and `⊠`,
   `⬚`, `◎`, `◌` in Unicode; "read-only" looks like disabled for them, as on the page. **[U] A container** that is
   disabled or read-only (by its own attribute or through a container above) has a dashed frame (`┄ ┆`, in ASCII the
   dots `.` and `:`) and a state marker on the right in the top edge, opposite the caption: `[off]` or `[RO]`; disabled
   wins (Michał, 2026-12-17). A collapsed group has a marker after the caption. ANSI colours only
   as an option of the terminal command (stage 3), never in the clipboard or in a file: they are control sequences,
   which outside a terminal are garbage in the text.
8. **[U] One mode: the shape as with an empty form, footnotes below it** (Michał, 2026-12-17; replaces the two modes
   "shape" and "whole"). Typed text does not enlarge the form. A value that does not fit in the field (also in a
   multi-line field and in a read-only field) ends with an ellipsis with a number (`...[1]`, in Unicode `…[1]`), and the
   full text stands below the form:
   `[1] Zamówienie > Dodatkowe > Uwagi:` and below it the value in quotation marks, indented and with the line breaks
   from the field. The path is the captions visible to the user (form title, container captions, field label; a
   container without a caption is skipped, a field without a label by its name), variant "a" (Michał, 2026-12-17:
   „napisy zrozumiałe” – "understandable captions"). Only values (from the user or the program) get a footnote, not a
   password; captions and labels from the file are cut without a footnote (cutting too long labels: postponed).
9. **[P] The static picture shows the open tab** and collapsed groups as the header alone; a copy of the whole form
   takes all tabs in turn (stages 2 and 4).
10. **[P] Copying** (stage 4): the attribute `copyable="true"` on `form`, `group` and `tab`, not inherited. The icon
    stands on the right in the top frame of the group (opposite the title), and for the form in the window header. The
    server composes the text with the current page values; the page hands it to the clipboard still within the click
    (`ClipboardItem` with a promise), and without clipboard access (plain `http` from outside this computer) it shows
    the text selected for copying. The width of the copy is the width of the block on screen converted to characters,
    at most 120.

## Stages

| Stage | Scope |
|---|---|
| 1 | core (blocks, frames, character width), character table, `form`, `group`, `fields`, `panels`, `row`, `buttons`, `button`, `edit`, `number`, `check`, `choice`, `note`; `Form.Text`; golden files in both sets |
| 2 | remaining elements (grid, tabs, tree, checklist, matrix, files, calendar…); hook required from every element; **done 2026-12-17** (point 11) |
| 3 | `/play/`: HTML, ASCII and Unicode preview with width; `sform text`; ANSI colours in the terminal; **done 2026-12-17** (point 12) |
| 4 | live window and a part of it, `copyable`, clipboard; **done 2026-12-17** (point 13) |

## Consequences

- Every new element gets a text hook and an example in the text golden files.
- Character width is computed by our own short list of ranges (combining characters 0, wide East Asian characters and
  emoji 2), without Unicode tables in the repository; it is an approximation, sufficient for form text.
- Text golden files (`sform/testdata/text/`) are changed by `go test ./sform -update`, like the HTML golden files.

## 11. Stage 2: drawings of the remaining elements [P] (2026-12-17)

Every element of form content or control has a hook (`TestTextDrawsEveryElement`, TXT-007). The drawing takes the same
state as the page; where both renderers needed the same computation, it is one function (`lookupShown`, `readControl`,
`groupOpen`). Drawing decisions:

- **cell grid** (`grid`, core): table, tree, matrix and calendar. A column has the width of its content; when the whole
  does not fit, the widest one narrows. Numbers right-aligned. In a table a truncated value has a footnote with the
  path "table caption › row number › column"; below the table the row range of the page ("1–6 z 16" – "1–6 of 16"),
  when there are more pages;
- **table**: columns in the user's order, without hidden ones; yes/no as a checkbox marker;
- **tree**: branches `├─ └─ │` (ASCII `+- `` `- `` |`), a collapse marker as in a collapsible group, the children of a
  collapsed node are absent;
- **calendar**: a title with the month, seven equal columns; in a day the number and the first entry, "+n" for further
  ones, and when an entry does not fit, an asterisk after the number;
- **tabs**: a bar of names, the open one in brackets `⟦ ⟧` (ASCII `[ ]`), below it a frame with the content of the open
  tab only; a disabled or read-only tab has a dashed frame and a marker like a group (point 7);
- **stages**: in a line, separated by a path character; the current one in brackets, a finished one with a check mark
  (Unicode), a skipped one in tildes;
- **checklist**: the question, below it the answers as switches in a line, a comment with a footnote, an answer
  counter;
- **matrix**: a grid with the names of both scales, in a cell the switch and the level, below the grid a verbal
  description of the choice;
- **sort list** and **two panels**: frames with items, the selected ones numbered when the order matters; two panels
  side by side, when they fit, of equal height;
- **files**, **file viewer**, **signature**, **history**, **progress**, **date**, **lookup**: file names and sizes, a
  frame with the file name instead of the content, the meaning of the signature with the person and date or a button,
  entries from the newest by day, a bar with a percentage, a field with a calendar (clock) or list marker.

Library captions ("Brak plików" – "No files", "Podpisz" – "Sign") are in the window language; `TextOptions.Lang` gives
it to a picture from a file. The library clock (`clock`) is one for the preview, the calendar, the history and the
signature, so that text golden files can use a fixed instant. The golden files cover the whole gallery with preview
data (`/play/`): 31 examples × 80 and 48 characters × ASCII and Unicode.

## 12. Stage 3: preview, command and colours [P] (2026-12-17)

- **Window as text**: `Runtime.Text` (from a procedure or outside an event) and the address `text?width=N&unicode=1` in
  the window handler. The address works like the form page: only for this machine, without a token (it changes
  nothing, and a foreign page will not read the response), in the window's event queue; the width from the address is
  at most 400 characters. There are no colours here.
- **`/play/`**: the "Widok" (View) choice: HTML, ASCII text, Unicode text. The text view shows the same working form
  (from the gallery or from the program) in a frame in the background, so what was typed in HTML is visible after
  switching. By default the width follows the width of the preview (the measured width of a monospaced character), also
  while dragging the splitter; the "Znaków" (Characters) field fixes it.
- **`sform text`** draws a file with values from JSON (like `render`): `-width` (default `$COLUMNS`, otherwise 80),
  `-unicode`, `-lang`, `-color`.
- **ANSI colours** (`TextOptions.Color`): form title, container captions, footnote headers and the default button in
  bold; errors red; disabled fields, buttons and the `[off]`/`[RO]` markers dimmed. The highlight is an invisible
  marker (characters U+FDD0–FDD3, reserved by Unicode for internal use) of zero width, so it does not change the
  layout; at the end it becomes an ANSI code or disappears. A line with an open highlight (a truncated caption) ends
  with a return to normal type.

## 13. Stage 4: copying to the clipboard [P] (2026-12-17)

- **`copyable="true"`** on `form`, `group` and `tab` (not inherited, as in point 10). A button with the icon `copy` (it
  is in the icon set) stands on the right in the top edge of the container; for the form in the top right corner, next
  to the title; in a collapsible group in its header, and clicking it does not collapse the group. The caption for a
  screen reader: "Kopiuj jako tekst: <container caption>" ("Copy as text: …"). The button is only in a live window
  (`Form.Page` without a program does not have it).
- **The `copy` event** goes through the ordinary event queue, with the page values: the program accepts them as with
  any event (also change procedures), and the response has a `text` field with the container's text, composed while
  the window lock is still held. A container without `copyable` or an invisible one gives empty text.
- **Text**: the container alone as it stands in the form (a group with a frame and caption, a tab as a frame with its
  caption), below it the footnotes; the whole form with the title and all tabs in turn (point 9). **[U] Unicode**
  always, without colours (Michał, 2026-12-17: „kopia w Unicode zostaje, potwierdzam” – "the copy stays in Unicode, I
  confirm"): the copy
  goes into mail, tickets and editors, which show frame characters, and ASCII would be worse for everybody. The width
  is the width of the container on screen in characters (1rem = 2 characters, point 4), at most 120.
- **Clipboard**: the page calls `navigator.clipboard.write` with a `ClipboardItem` whose content is a promise of the
  response, still within the click (the browser allows writing to the clipboard only in response to a user gesture);
  without `ClipboardItem`, `writeText` after the response. A successful copy: the button briefly in the accent colour
  and the message "Skopiowano" (Copied) in the status bar. Without clipboard access (e.g. plain `http` from another
  machine) a small window with the selected text and a hint of the shortcut.

## 14. Tabs in the copy and a disabled container (2026-12-17)

- **[U] Which tab was open** (Michał, 2026-12-17: „na samym początku wypisać w poziomie te zakładki i jedną otoczyć” –
  "at the very beginning write out these tabs horizontally and surround one"): a copy of the whole form first has one
  tab bar, the open one in brackets `⟦ ⟧` as in the ordinary picture, and below it each tab in its own frame with its
  name in the top edge.
- **[P] A disabled tab in text**: in the bar after the name the same marker as at a container frame, `Kontakt [off]`
  (or `[RO]`). The tilde is dropped, because it already means a skipped stage (`<stages>`).
- **[P] A disabled container in HTML**: the group caption and the tab name dimmed (`data-sf-off`, colour `--sf-off`),
  like the caption of `TGroupBox` in Delphi; a disabled tab can still be opened, because the content may be viewed (in
  the VCL `TTabSheet.Enabled` disables the controls, and the tab can be selected; dimming the name depends on the style
  there). The state arrives together with the container's hide patch, so it changes at once when the program switches
  `enabled`, also through a container above.
