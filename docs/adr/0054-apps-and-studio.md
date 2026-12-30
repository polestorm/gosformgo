# 0054 Applications in sform and an editor written in sform (survey)

Status: **survey** · 2026-12-21 (Michał's request in the SFORM session). Nothing here is decided; all points are
**[P]**. Questions on the language side were put to the PASCAL session; its answer is in the section "The Pascal
side".

## Context

Michał (2026-12-21): he would like, some day, to develop sform beyond forms, to build web applications. In the
STUDIO session the question came up whether the slogic studio editor (`gostudiogo`) should be written in sform and
slogic, „jak Delphi napisane w Delphi” ("like Delphi written in Delphi"); Michał wants that, but today neither slogic
nor the interface description has the necessary tools and controls (gostudiogo ADR 0001 question 6: „raczej użyjemy
*pas” – "we will rather use *pas"). The question: what to change in gopasgo and in sform so that they work together
as slogic does today, whether objects in Pascal are needed first, and whether the interface description should keep
this syntax or move towards `.dfm`.

Starting point: gosformgo ADR 0036 (the sform–gopasgo bridge, points 1–8, whose fate point 15 left open) and ADR 0047
(program without a Go struct: `App.AddProgram`, `Program.Handle`, `Window.Get`/`Set`). slogic stands on the latter
today; a bridge to Pascal would stand on it the same way, so sform needs nothing Pascal-specific (ADR 0036 point 7).

## What the editor does today and what sform already has of it

The `gostudiogo` editor is a page with its own script (about 1300 lines of JS) and a server in Go. Its parts and
their counterparts in sform:

| Editor part | sform today | Missing |
|---|---|---|
| layout: panels with splitters, hiding panels | `<split>`, `<status>`, `<menu>`, `<toolbar>`, `<appbar>` | hiding a panel by the user |
| project file tree | `<tree>` | context menu, dragging |
| a tab for each open file | `<tabs>` with fixed tabs from the file | **controls created at run time** (A) |
| code editor: colours, line numbers, errors at the line, undo | `<edit lines>`, colours by the program like `App.Markdown` | **code control** (B) |
| live form preview, selecting an element, inserting from a palette | `sform.Preview` (no design mode) | **embedded form in design mode** (C) |
| property list of the tag under the cursor | `<grid>` with an editor per column | **editor per row** (D) |
| errors while typing, log of the running program | event after a change, the `~presence` stream (ADR 0053) | **frequent events and sending from the program** (E) |
| the running program in a panel | — | a frame with the address of another application (F) |
| database window: table of tables, column editor, row preview | editable `<grid>`, `GridProgram` | nothing significant |
| modal windows, questions, confirmations | `ShowModal`, `Confirm`, `confirm` | nothing |
| desktop program: `--app` window, end with the window | `LastPageClosed`, `QuitCloses` | nothing |

The window skeleton is already there. Six things are missing; each will also be useful to ordinary applications,
not only to the editor.

## Gaps in sform, most important first

A. **Fragments created at run time (frames, like `TFrame`).** Today the form tree is fixed: the file says how many
   tabs and fields there are. The editor has as many tabs as open files. Proposal without a template language
   (ADR 0002 rejected mustache and XPath): a fragment is a separate file `EditorFrame.sform.xml` with the root
   `<frame>`, and a container in the form only says which fragments it accepts (`<tabs name="Files"
   of="EditorFrame"/>`). The program adds and removes instances (`Window.AddFrame("Files", key, arg)`,
   `RemoveFrame`), and the key of a control in an instance is `Files[key].Code`. This is the biggest change in the
   core: keys, state, `Get`/`Set`, events and the text renderer must know the instance. The same mechanism gives
   reuse (a shared address block in many forms, DRY) and tab lists in web applications.
B. **Code control `<code>`.** A multi-line field with syntax colours, line numbers, Tab indentation and error
   markers at lines. The program computes the colours through an `App` hook (like `App.Markdown`; in the family
   `gohighlightgo`), because sform does not know languages. The value is text; separately the cursor position and a
   list of problems `(line, column, text, severity)` from the program. The editor's approach (a transparent field
   over the coloured text) can be carried over.
C. **Embedded form in design mode.** A control whose value is the text of another sform form, and the page draws it
   like `Preview`; clicking an element gives an event with its key and line in the file, dropping from the palette
   gives an insertion point. sform does not change the file, only the program does (the editor's principle: the
   text is the single source of truth). Mainly the editor needs this; an ordinary application does not.
D. **Editor per row in a grid (property list).** Today a column has the editor. A property list is two columns,
   name and value, and the kind of editor (yes/no, list, number, text) depends on the row. Either `type` from a row
   field in `<grid>`, or a separate element `<properties>`.
E. **Frequent events and sending from the program.** Errors while typing need an event during typing (with a delay,
   e.g. 300 ms without a key), and the log of a running program needs the program to send a change without a page
   event. The event stream from ADR 0053 can be generalised to sending changes to the page. The other side of this
   point: today the page sends the values of all fields with every event; with several files of a few thousand
   lines each, only the changed ones must be sent.
F. **A frame with another address** (the running program in a panel). Simple: an element with an address from the
   program, local only or from the same origin.

Later, not for the first version: dragging between controls in general, context menus, hiding and docking panels,
form inheritance (like visual inheritance in Delphi).

## Syntax: XML or something like `.dfm`

Proposal: **XML stays**, and frames (A) take from `.dfm` what is really needed in it. Reasons:

- `.dfm` describes objects with properties and coordinates (`Left`, `Top`, `Width`); sform deliberately has no look
  and no coordinates (ADR 0002, 0046), so only the `object … end` syntax would remain of `.dfm`.
- XML has a schema (`schema/sform.xsd`, ADR 0042) that checks the file in any editor, and the editor changes the text
  while keeping comments (gostudiogo ADR 0001 point 1); both work today.
- When forms are written by an editor, the file syntax matters less than when writing by hand.
- A shorter notation can be added some day as a second syntax of the same tree (the parser and the registry are
  shared), if XML turns out to be tiresome. There is no need to do it now.

## The Pascal side (gopasgo)

State according to the repository (2026-12-21): there are records with methods and properties (ADR 0006, 0009),
host modules with methods in Go and `Call.Self`, `unit` with calling procedures from Go (`CompileUnit`, `Module.New`,
`Instance.Call`, ADR 0007), dates and `Currency`. So what ADR 0036 points 2–5 required from gopasgo for the bridge is
already there. Out of scope are classes, pointers, procedural types and variants.

Assessment by the SFORM session (to compare with the PASCAL answer below):

- **Objects are not needed to start.** In Delphi, the editor in Delphi needed classes, because VCL controls are
  classes inherited by the program. Here the controls are in sform (Go), and the script gets them as host records
  with a handle. The editor state (list of open files, drafts, undo history) can be kept in dynamic arrays of
  records. A dictionary and a string list are better as a host module than in the language.
- **Procedural types are not needed,** because events bind by name (`FilesChange`). The frame instance (A) comes as
  an argument (`procedure CodeChange(const Key: string)`).
- **The heavy work is done by host modules in Go:** sform parsing, colouring, program checking, project files. The
  Pascal script is then the interface glue, just as in the Delphi IDE the compiler was a separate library. An editor
  "in Pascal" therefore means: window logic in Pascal, services in Go.
- **The bridge** (ADR 0036 point 7: a separate repository, depending on released tags of both projects) generates a
  host module from the form contract: a record per control, properties `Value`, `Visible`, `Enabled`, procedures
  `ShowModal`, `Confirm`, `Close`.

**The PASCAL session's answer** (2026-12-21, gopasgo state at 3c047f9, no measurements) agrees with this assessment.
Such an editor can be written if Pascal is the glue and the event handling, and text, trees, dictionaries and undo
history live in Go behind handles. As "Delphi in Delphi" with all the state in the script, it is not enough today.

- Arrays of records and indexes are enough. A dictionary should be a host module. File text and undo should be in a
  control on the Go side, because UTF-16 strings with value semantics are costly with MB of text.
- The lack of procedural types does not block controls created at run time, if the event gets the sender's
  identifier (`TabClose(Handle)`). Comparators (Go sorts) and callbacks (instead, the procedure name as a string)
  drop out.
- **PASCAL does not recommend objects today.** A class without inheritance adds little over records with methods and
  properties. Full classes require changing gopasgo ADR 0001 point 7, a heap with `nil`, `Create`/`Free` and
  detection of use after `Free`, `is`/`as`, and in practice also `try`/`finally`. That is a lot of trials on dcc64
  (K3) and the biggest possible step for gopasgo.
- **A long-lived instance** is provided for (`Module.New`, `Instance.Call`, `Steps` per call). Gaps: `Memory` limits a
  single allocation, not the sum of instances; there is no test of a multi-hour session; a run-time error in an event
  can leave the state changed halfway.
- **Gaps for the bridge beyond ADR 0036:**
  - host error handling with the pattern `TryOpen(...): Boolean`, without exceptions (`try`/`except` is
    `syn.unsupported` today);
  - no Go→script calls during a call (the VM is not re-entrant), so events go through a queue. sform works that way
    anyway: events of one window come one after another, and `ShowModal` waits in Go;
  - `Instance.Call` arguments are scalar only;
  - reloading the code ends with a new instance with state from zero;
  - there is no debugger, and an editor written in itself will sooner or later need one.

Each of these gaps needs Michał's decision on the gopasgo side. For the first trial (points 2–3 below) these are
enough: an instance memory limit and, possibly, a record as an `Instance.Call` argument. The frame key (A) will pass
as a string.

## Proposed order

1. **Michał's decision:** whether the bridge to Pascal comes back as a second path next to slogic (ADR 0036 point 15
   left this open). Decided 2026-12-30: no, the bridge is abandoned (ADR 0036 point 16). sform does not have to choose: both languages stand on `AddProgram`.
2. **First trial of the bridge** on text fields and buttons (the plan from ADR 0036), after sform v0.1.0 and the
   first gopasgo release.
3. **sform: A, E and B**, in this order. Each of them will be useful to ordinary applications, and together they are
   enough for a small trial program: a notepad with a file tree, tabs with a code editor, and saving.
4. **sform: C, D and F** and the editor proper.
5. **Objects in Pascal** only if the trial from point 3 shows permanent workarounds (e.g. parallel arrays instead of
   one structure, manual handle counters).

The same thing (A and E, then page addresses and navigation between them) is the first step towards web applications
beyond forms.

## Michał's decision of 2026-12-21

- **[U] We postpone the editor written in sform to the more distant future** („przeniesienie slogic studio zostawię
  na dalszą przyszłość” – "I will leave moving slogic studio for the more distant future").
- **[U] The PASCAL session will estimate the adapters** that would allow the slogic demo programs to be rewritten in
  Pascal, and what is missing for that today (Michał passes on the request).
- **[U] The SFORM session stays with the interface.** Points A–F wait here as a list of possible work, without a
  decision on order and without an assignment.
