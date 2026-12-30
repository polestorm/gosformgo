# 0050 Empty number and date cells

Status: accepted [U] · 2026-12-20

## Context

SLOGIC (2026-12-20) reported that a number cell in a grid of a program without a Go struct (ADR 0047) cannot be
empty: an empty one arrives as 0, and `nil` in `SetRow` gives 0,00, so the script cannot tell an empty price from
zero, and a `required="true"` column lets an empty number through. `sform.Decimal` has no "empty" state, just like
`int64`; a date is empty as a zero `time.Time`, but it came back to the program as `time.Time{}`. Michał assigned
the matter to the SFORM session, and SLOGIC confirmed the plan.

## Decision

1. **[U] A grid row field may be a pointer to a number or a date** (`*sform.Decimal`, `*int64`, `*int`,
   `*float64`, `*time.Time` etc.); `nil` is an empty cell. This is a Go idiom, so we do not add an "empty" state to
   `Decimal`. Plain fields work as before (an empty number is 0).
2. **[U] An empty cell:** has no text (also in the text renderer), in ascending order it stands after the filled
   ones, does not count towards the sum, minimum and maximum, and meets only the filter condition "empty". The
   number or date editor in such a cell turns a cleared field into `nil`; a required column (`required`) with an
   empty cell does not pass row confirmation, because the check looks at the cell text.
3. **[U] A program without a Go struct** gets a row of such fields for the types `int`, `decimal`, `date` and
   `datetime` (also in a column with a number or date editor and in finder records): `Rows`, `SetRow` and `SetCell`
   accept `nil`, and `args["values"]` and rows in events return `nil` for an empty number and date. Empty text is
   still `""`, and yes/no is `false`.
   A cell changed by the program (`SetCell`, `SetRow`) is checked again at once: a library message that is no longer
   true (e.g. „Wypełnij to pole” – "Fill in this field") disappears as after a change by the user (SLOGIC,
   2026-12-20).
4. **[P] The number filter has not yet got the conditions "empty/not empty"**; we will add them when needed.

## Consequences

`sform/grid_empty.go` (`emptiable`, `valueType`, `filled`, `showCell`, `readCell`); changes in `showable`,
`fieldKind`, `showField`, `compareField`, `matches`, the summary, `inferEditor`, cell writing, `assign` and
`programRow`; requirement CTL-053.
