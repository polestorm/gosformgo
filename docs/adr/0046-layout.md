# 0046 Layout: `layout`, `fixed`, `captions`, `<group as>`; `caption` instead of `label`

Status: accepted [U] · 2026-12-20 · implemented 2026-12-20

## Context

Michał (2026-12-20): today the layout is adaptive only. In a narrow window labels move above the fields, `<panels>`
wraps groups (with three groups in a medium window it comes out as 2 + 1), `<split>` below 48 rem becomes vertical.
Sometimes a fixed layout as in a Delphi `*.dfm` is needed: two panels side by side, and when they do not fit, the
browser gives a scroll bar. Michał cares that the file determines which containers stand side by side and which one
under another; he is not interested in coordinates. A second need: a programmer whose containers do not fit, or are
needlessly visible at once, changes one attribute (e.g. to tabs) instead of reworking the file.

State before the decision: groups in `<panels>` (groups only) and the parts of `<split>` stood side by side; tabs came
from `<tabs>` with `<tab>`; captions in an even column came from `<fields>` (with `columns`); outside `<fields>` the
caption stood above the field. The text naming an element for a human had two names: `label` (controls with a value,
items, columns and others) and `caption` (buttons, groups, tabs, menu, toolbar). A `<group>` without a caption drew a
frame, so there was no transparent container.

## Decision

1. **[U] No coordinates and no dimensions in the file** (Michał, 2026-12-20). The layout says only what stands next to
   what; the rule of ADR 0002 ("named values, never pixels") and the text renderer stay intact.
2. **[U] `caption` is the only name of the text that names an element for a human; `label` disappears from the
   vocabulary entirely** (Michał, 2026-12-20): controls, `<item>`, `<column>`, tree nodes, stages, matrix,
   `<history>`, `<progress>`, `<viewer>`, `<row>`. Every control and every container may have `caption`; it is
   required nowhere. Fixed text without editing (the equivalent of TLabel) is `<note>`.
3. **[U] The layout of children is the container attribute `layout`, not a separate element** (Michał, 2026-12-20,
   following the recommendation). Values:
   - `auto` (the default, Michał 2026-12-20): controls stand one under another, containers side by side if they fit.
     Consecutive controls form one block one under another, consecutive containers one row, which wraps;
   - `vertical`: all children one under another;
   - `horizontal`: all children side by side;
   - `tabbed`: the children are tabs; the tab label is the child's `caption`, empty when there is none. A tab's child
     may be any element, also a single control (e.g. a grid alone).

   The attribute is accepted by every container that arranges arbitrary children: `<form>` and `<group>`. Containers
   with a fixed structure (`<split>`, `<grid>`, `<menu>`, `<toolbar>`, `<status>`, `<buttons>`, `<row>`) do not have
   it. `layout` is not inherited: it applies to the children of its own container.
4. **[U] `layout` may stand in `var` or in braces** (ADR 0043; Michał, 2026-12-20). The change does not change the
   structure or the contract, only the way of showing; the page redraws the container. On switching to `tabbed` the tab
   with the cursor opens when the cursor is in the container, otherwise the last opened one, and when there was none,
   the first. The cursor stays on the same control (the events from ADR 0045 rely on the key, so a redraw does not
   produce an exit).
5. **[U] Fixedness is a separate attribute `fixed="true|false"`, inherited downwards (mode "down", ADR 0034), default
   `false`** (Michał, 2026-12-20, variant B instead of combined values in `layout`). `<form fixed="true">` gives the
   whole form like a DFM; a container lower down can go back with `fixed="false"`. Meaning in each mode:

   | mode | `fixed="true"` | `fixed="false"` |
   |---|---|---|
   | `auto`, `horizontal` | the row holds, horizontal scrolling | the row wraps when a child would drop below about 18 rem |
   | `vertical` and captions `beside` | captions stay next to the controls | in a narrow window captions move above the controls |
   | `tabbed` | tab bar in one line, scrollable | tabs in several lines |
   | `<split>` | stays a split with a boundary | below 48 rem the parts one under another |

   The order "first down, then the next column" (newspaper layout) is postponed; when needed, it will come as another
   value of `layout`.
6. **[U] Widths in a row** (Michał, 2026-12-20): without `width="fill"` the children share the width equally; when one
   of them has `width="fill"`, the others take as much as they need, and the children with `fill` share the rest.
   `width="narrow|wide"` unchanged. **[U] 2026-12-21**: the former attribute `grow="true"` became the value
   `width="fill"` (one list of width values rules out a meaningless `width="narrow" grow="true"`); rejected
   `width="auto"` (in CSS and Delphi it means "as much as the content"), `wide="true"` (confused with `width="wide"`),
   `width="max"` and `width="greedy"` (jargon, and several "greedy" children share the rest equally).
   With `fixed="true"` no child goes below its minimum width.
7. **[U] Caption position: `captions="beside|above"`, inherited downwards like `update`** (Michał, 2026-12-20). The
   meaning is one: "the captions of controls from this place downwards stand here"; on a control it applies to the
   control itself. It does not apply to a container's own caption with a frame (frame, tab). `beside` instead of
   `left`, because in a right-to-left language the caption stands on the right. Without the attribute: single-line
   controls `beside` (the siblings' captions in one even column), controls wide by nature (grid, tree, multi-line
   field, note, checklist, files, calendar…) `above` and the whole line. More positions (`right`, centred) not for
   v0.1.0.
8. **[U] `<group as="family|area">`, default `family`** (Michał, 2026-12-20; `frame="true|false"` rejected as an
   exception to the rule "meaning, not look"). `family`: the elements belong together; the HTML renderer draws a frame
   with the caption in the frame, a screen reader announces the group. `area`: only a division of space, without a
   frame. Collapsing (`collapsible`) works in both; with `area` one clicks the header. A screen reader announces the
   group when it has a caption, in both forms. In a parent with `tabbed` the caption goes onto the tab regardless of
   `as`.
9. **[P] The caption of an `area` outside tabs stands as a header above the content.** One field composed of several
   controls under one caption in the caption column is still `<row>`.
10. **[U] `<panels>`, `<tabs>`, `<tab>` and `<fields>` disappear; `<row>` and `<split>` stay** (Michał, 2026-12-20;
    `<row>`: „zostawmy, może się przyda” – "let's keep it, it may come in handy"). Translation:
    - `<panels>` → an ordinary `<group>` (mode `auto` puts groups side by side) or `<group as="area">`;
    - `<tabs>`/`<tab caption>` → `<group layout="tabbed">` with children with `caption`; the container with `tabbed`
      remembers and switches the open tab with the same mechanism as today (ADR 0023);
    - `<fields>` → the ordinary content of a container (captions `beside` in an even column); `<fields name="X">` →
      `<group as="area" name="X">`; `<fields columns="2">` → `<group as="area" layout="horizontal">` with two groups
      `as="area"`. The loss: each column aligns its captions separately.
11. **[U] With `fixed="true"` the text renderer adapts to the terminal width** (Michał, 2026-12-20, variant A): what
    does not fit, it draws one under another. A terminal has no convenient horizontal scrolling, and a scattered
    drawing is worse than a changed layout.
12. **[U] A run of fields without any caption has no caption column** (Michał through SLOGIC, 2026-12-21). A search
    field without `caption` and a `<row>` with checkboxes stood indented by the column gap relative to the grid below
    them. The rule (`arrange.go`, `titled`): a field needs the column when it has a caption beside it, fixed and
    non-empty or variable (`var`, braces), also empty at the moment, so that the layout does not jump while working. A
    field with a caption above it and a control that carries its caption itself (checkbox) do not need the column;
    hiding the field does not matter. A run without such a field gets the class `sf-untitled` (one column) and has no
    empty caption cells. A mixed run unchanged: a field without a caption stands in the control column. The text
    renderer already drew it this way (the column width is the longest caption). CSS alone with `:has` was rejected: it
    would work only in the browser and leave empty captions in the HTML.
13. **[U] `<form width="full">`: the whole width of the window** (Michał through SLOGIC, 2026-12-21: the invoice list
    window in a desktop program took up „raptem 1/3 szerokości” – "a mere 1/3 of the width"). A third level next to the
    default (44rem) and `wide` (62rem): a form without a limit, with a 1.5rem margin on the sides, grows with the
    window. Only what benefits from it grows (a grid with a `width="fill"` column, a split, a row of groups, a
    calendar); the field column (`.sf-fields`) keeps the limit of an ordinary form (42rem), because an edit field across
    the whole width of a wide screen is hard to read. The window toolbar and the message stand in the same line as the
    form; the application bar has the whole width anyway. In a modal window: the window width minus 3rem.
    A limit depending on the content (e.g. `:has(.sf-grid)` alone) was rejected: it would change the layout when the
    program shows or hides the grid, and the name states the intent of the form author. The text renderer unchanged (it
    takes the terminal width anyway).

## Consequences

- A breaking change for files (acceptable before v0.1.0, like ADR 0044): the gallery, the nonconformity report, the
  HTML and text golden files, the XSD schema, the contract (`Contract`: a tab becomes a group), slogic examples
  (`<fields>`, `<row label>`). The SLOGIC session got the plan on 2026-12-20.
- State inheritance (ADR 0034: `enabled`, `readonly` in mode "lock") covers `<group>` in both forms; the list of
  containers in ADR 0034 point 1 becomes shorter.
- Forms without `<fields>` change their look: captions of single-line fields move from above the field to the side;
  consecutive groups on a wide screen stand side by side.
- Implementation: one step, one commit, with a working demo.

## Implementation (2026-12-20)

- Code: `sform/arrange.go` (splitting children into runs, shared by the HTML and text renderers), `<group>` in
  `group.go` (with `as`, tabs and the hooks `tabBody`/`tabBodyText` in the registry), the flags `region` (group) and
  `compound` (`<row>`). Removed `panels.go`, `tabs.go`, `fields.go`; the tab stylesheet (`tabs.css`, `tabs.js`) moved to
  the group.
- In Go, `Item.Label` and `TreeNode.Label` are now also `Caption` (one name, point 2).
- The group remembers the child in which the cursor stands (`SetFocus`, `focus`), also when it is not tabs; so after
  `layout` changes to `tabbed` the tab with the cursor opens (point 4).
- **[P] Deviations for now:** `fixed="true"` does not yet change the tab bar on the page (labels wrap as without it); a
  tab with a single control shows its caption twice (on the tab and at the field). The text renderer splits a row into
  columns of at least 18 rem regardless of `width="fill"`.
