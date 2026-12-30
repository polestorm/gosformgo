# 0031 Matrix

Status: control accepted (Michał, 2026-12-16), details [P]

## Context

An assessment of risk, priority or the severity of a nonconformity comes from two scales at once, e.g. likelihood and
impact. Two separate lists do not show what follows from such a pair, and a procedure usually gives exactly that as a
coloured grid.

## Decision

1. **[P] Element `<matrix>`**, in the program `sform.Matrix` with fields `Row` and `Column`. Choosing one cell sets both
   values.
2. **[P] The scales have their own nodes**: `<columns label>` and `<rows label>`, inside them steps
   `<step value label hint>`. Unlike in `<choice>` or `<checklist>`, the grouping node means something here: it carries
   the name of the scale. The order of steps is the order from the file. (`<row>` and `<column>` are taken: layout and
   table.)
3. **[P] The file describes what follows from a pair**: `<level value label tone>` names a level and its meaning, and
   `levels` on a row step gives the levels of the successive columns. The number of levels must match the number of
   columns. Without `<level>` the matrix only collects the pair.
4. **[P] The library computes the level** (`Matrix.Level()`); the program does not repeat the table on its side and
   does not keep it as a separate value.
5. **[P] Colour alone does not carry the meaning**: a cell has the name of the level, the selected cell a check mark,
   and under the grid stands a full sentence, e.g. "Duże (Prawdopodobieństwo: Częste, Skutek: Poważny)" ("High
   (Likelihood: Frequent, Impact: Serious)"). A screen reader reads the same text, and it goes into the change history.
6. **[P] Keyboard**: arrows move over the grid in both directions, Delete and × withdraw the choice.

## What this does not cover

- A matrix set by the program (e.g. from the company configuration): for now the grid is in the form file.
- Showing many risks at once on one grid: that is a chart, not a field.
