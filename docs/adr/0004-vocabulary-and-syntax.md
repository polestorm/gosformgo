# 0004 Vocabulary and syntax; controls as subprojects; grid; panels

Status: **accepted** · 2026-12-14, extended until 2026-12-15 (conversation between the owner and Claude, session "GUI")

Markers: **[U]** agreed with the owner, **[P]** Claude's proposal without explicit confirmation,
**[O]** open. Point numbers are shared by ADR 0002–0006 and come from the original record of the agreements
(`docs/adr/README.md`); a reference to "point 19" means the same in every file.

## Decisions

13. **[U] Element or attribute.** An element name denotes a control type on the Go side (kind of value, state
    fields, events); an attribute is an option within the same type. Examples: mask, password, multiple lines
    are attributes of `edit`; date and number are separate elements `date` and `number`; choosing several items is
    a separate element. Rejected: `<control type="edit">` (a schema will not validate type-dependent attributes)
    and `<maskedit>` (options combine, elements do not).
14. **[U] Elements name the intent, not the control.** Choosing one item is `choice`, regardless of whether
    the renderer shows a drop-down list, radio buttons or a list. Opt-in hint: `as="dropdown|radio|list"`,
    which the renderer may ignore. Model and possible source of the vocabulary: W3C XForms (`select1`, `select`,
    `appearance`).
15. **[U] Choice items as child elements `<item value="…" label="…"/>`,** one canonical form.
    The selected item is `value` on the control, not `default` on the item. Items from the program:
    `source="Countries"`.
16. **[U] Boolean attributes with a value:** `required="true"` (the attribute alone without a value is not valid XML).
17. **Vocabulary used in the examples:** `form`, `tabs`/`tab`, `fields`, `group`, `row`, `split`, `buttons`,
    `edit`, `number`, `date`, `check`, `choice`, `button`, `note`, `output`, `grid`/`column`,
    `actions`/`action`, `menu`/`submenu`/`menuitem`, `toolbar`, `separator`, `status`.
    Layout hints that were enough in three examples: `as`, `width`, `grow`, `columns`, `lines` (`grow` has been
    `width="fill"` since 2026-12-21, ADR 0046 point 6).
    Michał's rulings of 2026-12-17: **[U] menu yes, before v0.1.0** (`menu`/`submenu`/`menuitem`, `separator`;
    done, ADR 0037), **[U] toolbar `toolbar`** right after the menu (done, ADR 0038); **[U] `split` and `status`**
    before v0.1.0 (done, ADR 0039); `output` without a decision (today `readonly` and messages replace it).
18. **[U] No actions like `TActionList`, for now and perhaps never** (Michał's decision of 2026-12-17; the proposal:
    caption, shortcut and availability once in `actions`, used in the menu and on the toolbar through `action="…"`).
    A menu item and a button therefore have their own `onclick`, caption, shortcut and availability, like a
    `TMenuItem` without an action; the program handles the same command in two places separately.
    **[U] No default procedure names** (Michał's decision of 2026-12-17): an element without `onclick` calls nothing;
    the procedure name stands explicitly in the file, like `OnClick = NewClick` in `.dfm`. A default `{Name}Click`
    only when the method exists would hide a typo (`SaevClick` looks like a different method, so the mismatch cannot
    be detected). Tools suggest the name: `sform skeleton`, later the designer.
    **[U] Opt-in `<form events="by-name">`** (Michał's decision of 2026-12-17, for now only the click): a named
    button, menu item and toolbar button without `onclick` call `{Name}Click`, **if the program has it**
    (Michał's clarification of 2026-12-17: the program grows method by method, and missing further ones is a
    transitional stage). The rule stands in the file, so a missing method of that kind is not a mismatch (K3): the
    program starts, the click calls nothing, and the gap goes to the warnings (`Runtime.Warnings`, the log when the
    form is added to `App`) as a list of things to write.
    A method with that name and a different signature is an error. An explicit `onclick="…"` without a method still
    stops the start: someone wrote that name into the file, so it is a mistake. The end user does not see a message
    about the gap. Exceptions: a button with only `result`
    and elements in a grid row (there the procedure gets the row number). Other events (`onchange` → `{Name}Change`)
    later, by a separate decision.
    [U] Since 2026-12-19 (ADR 0045) `events="by-name"` also covers the shared events: `{Name}Click` of a field or a
    note, `{Name}Enter`, `{Name}Exit`, `{Name}Hover`; their absence does not go to the warnings, because the program
    listens only to what it has.
19. **[U] The grid is a separate component and a separate project** (owner's decision of 2026-12-15): it is an
    order of magnitude harder than any other control and we do not treat it as another edit field. The form only
    embeds it (name, possibly columns), and a specialised component handles the rest. The component edits
    and browses (ADR 0012); GoGridGo stays a separate project, and browsing is done by `<grid>` (ADR 0007; until
    2026-12-19 `<table>`, ADR 0044).

    **[U] Columns are opt-in, as in TDBGrid** (decision of 2026-12-15):
    - without columns (`<grid name="Salaries"/>`) the grid shows everything the source gives, in its order
      and with its titles;
    - with columns the form lists them by name and gives only the presentation: order, title, width,
      visibility (`<column name="Id" label="Nr" width="narrow"/>`);
    - **the form is right about presentation, the source about data.** We do not write the column type in the
      form, because the source knows it, and writing it in two places leads to divergence;
    - a column listed in the form that the source does not have: an error with a fixed code when binding the form
      to the program (not an empty column for the user). When the source learns its columns only after running
      a query, the error appears at the first data load;
    - a source column not listed in the form: it is not shown, and that is not an error;
    - the equivalent of Delphi's design time: a command like `sform columns` that asks the source and prints
      ready `<column>` elements; later the designer does the same;
    - the end user's changes in the running program (widths, order) are user settings,
      not form settings, and do not go into the sform file.

20. **[U] Date:** `min` and `max` as for `number`, literals always in ISO (`2026-01-01`). The display format
    is not an attribute of the control but a setting of the whole application (confirmed 2026-12-14).
    **[P]** Precision as a meaning property, e.g. `precision="month"`.
21. **[U] Named formats instead of character masks** (confirmed 2026-12-14) wherever possible: `format="nip"`,
    `format="iban"`; validation in Go, the same in every renderer. The attribute `mask` remains possible.
22. **[U] XSD schema derived from the registry** (Michał's decision of 2026-12-17, variant 1 of three: XSD from the
    registry / XSD as the source / no XSD). The source of the list of elements, attributes and nesting stays the
    registry in Go; `sform schema` prints `sform.xsd` from it, kept in the repository, and a test makes sure it is
    current and that the gallery examples pass through `goxsdgo`. The schema serves suggestions in XML editors, and
    later the designer's palette and inspector; rules that XSD cannot express (e.g. "columns or nodes", uniqueness)
    are still guarded only by the parser.
    The original proposal (XSD as the single source) rejected: two places to maintain. Done 2026-12-18 (ADR 0042):
    `schema/sform.xsd`, checked by `goxsdgo` in the separate module `tools/schemacheck`.

19b. **[U] Panels: groups side by side or one below the other** **[U] Replaced by ADR 0046 (2026-12-20):** `<panels>`
    is gone, groups stand side by side by themselves in `layout="auto"` mode; below is the state before the change.
    (owner's wish of 2026-12-15; equivalent of TPanel
    and TGroupBox). A group with a title is the existing `<group caption="…">`. **[P]** A new container `<panels>`
    contains only groups and says only that they belong together; the file gives no number of columns or widths.
    The HTML renderer places them side by side when the window is wide enough (about 18 rem per group), and
    otherwise one below the other; the terminal renderer may always place them vertically. In the prototype since
    2026-12-15; the name `panels` is a proposal.

19a. **[U] Each control is a separate subproject in one repository** (owner's decision of 2026-12-15).
    A control is developed only in its area, without touching the others; the grid is the first such
    subproject. Capabilities are added like properties in Delphi: as opt-in attributes that change nothing
    until they are used (e.g. a number field with up/down buttons).
    Consistency with point 1 and the layout hints: a new attribute names a **function or intent** with a value from
    a named list, not the appearance. Allowed: `as="spinner"`, `step="1"`, `<note tone="warning">`. Not allowed:
    `color="#c00"`, `font-size="14"`; the colour and typeface for a given intent are chosen by the renderer's
    shared style sheet.
    **[P] Shape in the code:** a control's area contains its vocabulary entry, check rules, type on the Go
    side, drawing in each renderer, and its own piece of style and script; the core knows only the shared interface
    and the control registry. The prototype does not look like this (the vocabulary and the HTML renderer are
    shared files); the rebuild is a separate task.

19b. **[U] Hint below a field and an item disabled with a reason** (Michał's decision of 2026-12-15, after reviewing
    the ksefbridge settings screen, where 10 fields have help text and a few options carry the note „wkrótce”
    ("coming soon")). `hint` on a control with a value and on `<group>` is help text (a literal or `{Name}`);
    `<item enabled="false" hint="wkrótce">` shows an item that cannot be chosen. [P] An item from the program's
    source has the same possibilities in `Item.Disabled` and `Item.Hint`. The page cannot choose a disabled item,
    the program can set it (a value saved earlier). In a drop-down list the reason stands in brackets after the
    item name, because the item has no room for a separate element. A grid column has no `hint`: the cell has no
    room for it.

19c. **[U] Additions to existing controls** (agreed with Michał on 2026-12-15 while assessing QMS as a consumer):
    - `<date as="datetime|time">`: date with time or time only, to the minute. [P] No `precision`; `min`
      and `max` exist only for date with time, and the bound is a whole day; time only lies in `time.Time` on the
      zero date.
    - `unit` on `<number>`: a fixed unit label after the field („kg”). A selectable unit is `<number>` and
      `<choice>` in one `<row>`, without a new attribute.
    - [P] `<form width="wide">`: a form with a wide grid gets more room (nonconformity report).
    - `<choice multiple="true">`: a list of checkboxes (in Delphi `TCheckListBox`); on the program side
      `Choice.Values`. [P] No `as`, `value` and `required`. A grid with `multiselect` remains for items with several
      columns.
    - `<group collapsible="true">` with optional `collapsed="true"` (initial state; Michał's addition).
      [P] The browser does the collapsing (`details`/`summary`), and what the user
      left open is remembered by the instance (ADR 0023).
    - `tone` on `<note>` (`neutral`, `info`, `success`, `warning`, `danger`; a literal or `{Name}`) and
      `as="badge"`, i.e. a state badge in the form. The theme chooses the colour. **A badge in a grid column is not
      made this way**: Michał pointed out that in a grid the right place is conditional formatting or a
      cell drawing procedure (like `OnCustomDrawCell`, e.g. turning a number into SVG); both are in the open
      questions.
    - `<number as="spinner" step="0.5">`: up/down arrows next to a number (in Delphi `TSpinEdit`), following the
      example in point 19a. This is a form of the number, not a separate element nor a kind of column, so in a grid
      one writes `type="number" as="spinner"`. [P] The default step is 1; click, hold and the up/down keys do not go
      beyond `min` and `max`; the program gets one change, on release. The field still accepts typed text.
    Separate controls, not done yet: `<lookup>` (like `TDBLookupComboBox`), `<files>`, `<tree>` (rows
    with a key and a parent, after reading `gotreego`), calendar.
