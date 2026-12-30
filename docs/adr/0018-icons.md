# 0018 Icons given by meaning

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

Michał wants icons in various elements, e.g. on the tabs „Dane” ("Data") and „Kontakt” ("Contact"), given by meaning
instead of by drawing. The form file contains no appearance (ADR 0002), so the name of an image file is out of the
question.

## Decision

1. **[U] The attribute `icon` gives the meaning**: `<tab caption="Kontakt" icon="contact">`. The list of meanings is
   closed; a name outside it is a file error with the list of allowed ones.
2. **[U] The drawings come from the Lucide set** (release 1.92.0, ISC licence, part of the drawings MIT after the
   Feather project; `NOTICE`). They lie in `sform/assets/icons.txt`: meaning, name in Lucide, drawing unchanged.
3. **[P] 56 meanings to start with** (55 drawings: `cancel` and `close` share one), not 128: a name is hard to change
   later, and adding a new one is easy.
   (2026-12-18: `clear` was added, the eraser `eraser` from the same Lucide version, for „Wyczyść wybór” ("Clear
   choice") in the list browse window, ADR 0013 point 9; Michał chose to stay with Lucide.) A name is one
   English word that says what the element concerns or what it does, not what is seen (`delete`, not `trash`).
4. **[P] Elements with an icon**: tab, button, group (only with a caption) and an action in a grid. The icon stands
   before the caption, never instead of it, and has no name for the screen reader. The grid row buttons (ADR 0012)
   take drawings from the same set.
5. **[P] The program may replace the drawings**: `App.Icons`, a map meaning → content of an `svg` element. This does
   not change the forms. New meanings are not added this way, because the form file would stop being checkable
   without the program.
6. **[P] An icon cannot come from the program** (`icon="{…}"`); when the need arises, it will be added separately.

## What is not there

- icons in fields, the tree, grid cells and the month plan.
