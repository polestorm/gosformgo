# 0017 Cursor after opening and a preview working without a program

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

Michał asked for a way to point to the field in which the cursor stands after the form starts (in Delphi
`ActiveControl`), with the question whether this is a setting of the engine or of the template, and for a page
showing all controls, with the source file next to it and a theme switch. The existing preview `/play/` drew the
form without a program: grids were empty, and the tree, the month plan and the record choice did not work.

## Decision

1. **[U] The form file records the cursor after opening**: `<form focus="NIP">`. This is the behaviour of the form,
   not appearance, so it does not belong to the theme; the program may change it.
2. **[P] The name must point to a control that can have the cursor** (field, button, grid, tree, plan);
   another name is a file error. The tab and the collapsed group in which the control stands open by themselves.
   Without `focus` nothing changes: the cursor stands nowhere (Delphi would choose the first control).
3. **[P] In the program `f.NIP.SetFocus()`**, as in Delphi: the cursor moves after the procedure ends, the last call
   wins, and a call before the window is shown takes precedence over `focus` from the file. It also works
   after `Ask` and `ShowModal`: the cursor goes to the page that loads after the window closes; without a
   call it returns to the button from which the window was opened.
4. **[P] `sform.Preview` runs the form without a program** in an ordinary window of the same engine. The contract
   says what is missing: rows and lists get sample data, and every procedure exists and only reports
   that it was called. `ondelete` additionally removes the row, because in a program it is the one that decides
   about it. `sform.Vocabulary` gives the elements and attributes. Both are also to serve the designer (ADR 0006).
5. **[P] A record shown in a cell** may have a field with the tag `sform:"text"` instead of a `String()` method.
6. **[U] The controls page** (`sformdemo`, address `/play/`): a list of all elements, the form file to
   change, a working preview in a frame, theme choice, a call log, a list of attributes. A test makes sure the
   gallery shows every element of the vocabulary.
7. **[U] The source is coloured by `gohighlightgo`** (Michał, 2026-12-15). **[P]** `cmd/sformdemo` is therefore a
   separate module with its own `go.mod` (`replace` to `../..`), and the library and `cmd/sform` stay without
   dependencies (K8). The editor is coloured text under a field with transparent letters; the program computes the
   colours after every change, and until its response the changed lines are visible as plain text.

## What is not there

- highlighting with colour the field in which the cursor stands: postponed by Michał, the style sheet is enough for
  that;
- values with a dot (`{Selected.Name}`) in the preview, as in binding with a program.
