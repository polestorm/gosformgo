# 0003 Form and program: names as a contract

Status: **accepted** · 2026-12-14, extended until 2026-12-15 (conversation between the owner and Claude, session "GUI")

Markers: **[U]** agreed with the owner, **[P]** Claude's proposal without explicit confirmation,
**[O]** open. Point numbers are shared by ADR 0002–0006 and come from the original record of the agreements
(`docs/adr/README.md`); a reference to "point 19" means the same in every file.

## Decisions

6. **[U] sform does not know Go; Go adapts to sform.** The form comes first and is independent. Names in sform are
   declarations of what the form requires from the program, not references to existing code. A window can be
   designed and displayed without a line of Go code (empty data, default states).
7. **[U] One attribute `name` instead of `id` and `bind`.** At form level `name` is a form field, in a grid row it
   is a field of the row (the grid is the name scope). Names are in English, in Go spelling
   (`IssueDate`); `label` and `caption` are in Polish.
8. **[U] A value supplied by the program: a name in braces,** e.g. `visible="{IsForeignCurrency}"`,
   `max="{MaxDate}"`, `value="{Selected.Address}"`. Inside braces only a name, possibly with a dot.
   Without braces the value is a literal. Attributes that are always names (`name`, events, `source`,
   `action`) do not need braces. The notation `Go:Name` was rejected, because it writes the renderer's technology
   into the form.
   **[P]** (2026-12-17) A control with `name` has no `value` in braces: its value is the form field, and a second
   value from the program would overwrite the user's entry on every drawing. The parser reports `sform.conflict`.
   A value in braces is for a control without a name that only displays. Earlier such a file passed the check,
   and the page crashed on opening (found by the random forms test).
9. **[U] No layer translating names.** `{MaxDate}` in the form is the method `MaxDate` in Go, written once.
10. **[U] Binding by reflection at start, without a generator** (Michał's decision of 2026-12-17, variant 1 of three:
    reflection / generator next to it / generator only). `Bind` compares the program's structure with the file and
    at start reports all gaps; `sform skeleton` prints a skeleton to copy. The original proposal (a file generated
    in full, a method interface, a typo as a compile error) remains possible later as an addition next to
    reflection, without breaking compatibility; we do not do it for v0.1.0.
11. **[U] Copying values only when a separate data model exists.** When there is no model, the form structure
    is the program's data. When the model has the same names, **[U]** a generator gives copy functions
    (one call on opening, one on saving), **after v0.1.0, together with point 12** (Michał's decision
    of 2026-12-17): both read the Go structure, so one tool does them. sform does not reach directly into the
    fields of the domain model.
12. **[U] Start from logic, after v0.1.0** (Michał's decision of 2026-12-17): a tool may once create an initial
    sform from an existing Go structure; after that the source is sform. Not before the release: we will check the
    need on the first real program, and the designer may replace it.

13a. **[U] Reference to a field of the same form** (decision of 2026-12-14). `visible="{Active}"`, where `Active`
    is a checkbox from this form, means "follow that field"; the program supplies nothing. Allowed
    only for a checkbox and only in boolean attributes (`visible`, `enabled`, `readonly`, the value of another
    checkbox). No negation and no comparisons: that is already logic, i.e. a method in Go. The change goes through
    the server by the same channel as any other (one state, needed among others by validation; TUI and Fyne have no
    JS). Switching immediately on the browser side may come later as a speed-up.
