# 0049 A number in a column without `type`: `format` and `decimals`

Status: accepted [U] · 2026-12-20

## Context

In the slogic example "Produkty" the Netto and Brutto columns showed 12,5 instead of 12,50: a column without `type`
said nothing about the number, so the grid showed the value as it came from the database. It could already be
written as `type="number" format="money"`, but `type` on a column chooses the editor and reads like an announcement
of editing. Michał proposed a pattern like `format="#.#0"`; a pattern describes the look, not the meaning (agreed
decisions, point 4), and the separator in it does not match the page language.

## Decision

1. **[U] A column without `type` accepts `format="money|quantity"` and `decimals="N"`** (Michał, 2026-12-20), the
   same as `<number>` and with the same effect: an amount always has two decimal places and a thousands separator,
   a quantity has no trailing zeros, `decimals` gives the number of places. The way the number is written follows
   the window language. The column summary (`summary`) is shown the same way. A column with `type` takes these
   options from the editor as before.
2. **[U] No look patterns** (`#,##0.00`): the vocabulary of meanings stays.
3. **[U] Such a column requires a number.** The contract has `Field.Number` on the column; the Go program gets, at
   start, a missing field described as `Netto (number)` when the row field is not a number, and a program without a
   Go struct (ADR 0047) gets an error when `Columns` gives neither `int` nor `decimal`. The program skeleton writes
   `sform.Decimal`, the preview gives numbers.
4. **[P] Vocabulary:** `format` on a column has different rules depending on `type` (amount without `type`, NIP with
   `type="edit"`), so `Vocabulary` and the schema give it as text; the parser checks the exact rules. From now on
   the same principle applies to every attribute that a column without `type` and an editor have with different
   rules.

## Consequences

`numberShown`, `showsNumber`, `markNumbers` in `sform/grid.go`, `columnText` in `grid_browse.go`; requirement
CTL-052; gallery `40-grid-browse` shows the form without `type`. The SLOGIC session fixes the slogic example
"Produkty" in its own repository.
