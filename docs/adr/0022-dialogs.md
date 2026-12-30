# 0022 Dialog windows and the button result

Status: direction accepted (Michał, 2026-12-16: „coś uniwersalnego, do użycia w wielu sytuacjach” – "something
universal, to be used in many situations"), details [P]

## Context

The nonconformity report needs approval with a reason and a password. `Ask` returns only the chosen answer. An own
modal form was possible, but required a constructor, passing an argument, a procedure for each button and a way back
for the typed values.

## Decision

1. **[P] `result` on `<button>`**, the equivalent of `ModalResult`: after the click the form closes with this result.
   The value is text or `{Name}`. It works in every form, so „Zamknij” ("Close") needs no procedure.
2. **[P] Order as with `onclick`**: the default button first checks the fields (ADR 0019), then `onclick` runs,
   and at the end the form closes. When the program set a message at a field or in a cell, the form stays open,
   and the cursor goes to that field. The cancel button always closes.
3. **[P] `RegisterDialog[T]`**: a form without a constructor. The procedure creates `*T`, writes initial values, calls
   `ShowModal(name, d)` and reads from `d` what the user typed. A zero value starts from the one in the file.
   `Visible`, `Enabled` and `ReadOnly` are given by the file, so `{Name}` decides about visibility.
   The same for the `Register` constructor (since 2026-12-21, after a report from STUDIO): a non-zero value it wrote
   into a control takes precedence over the file; earlier the file overwrote it and the program had to set it in
   `oncreate`.
4. **[P] The waiting procedure resumes after the end of the event that closed the window**, so it reads finished
   values.
5. **[P] `Ask` is built on the same blocks** and has no procedures of its own.
6. **[U] The library has a ready window for a reason, but not for a password** (Michał, 2026-12-18).
   `Window.AskReason(question)` shows the question and a required field „Powód” ("Reason") with „OK” and „Anuluj”
   ("Cancel") (like `Ask`, on the same blocks) and returns the typed reason and `ok`. The password window (field,
   limits, check) stays with the program, because it is a separate responsibility. Model to copy:
   `cmd/sformdemo/approval.*`, one window for all forms of the program.

## Rejected

- A window built in Go from a list of fields (like `InputQuery`): a second, poorer form description next to the file.
- A window as an element inside a form: it cannot be used from several forms.

## What this does not give

An electronic signature in the legal sense: the window collects a reason and a password, and identity, the limit of
attempts and recording the trail belong to the program.
