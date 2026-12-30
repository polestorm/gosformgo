# 0056 Controls for QMS.Studio: first those that follow directly from the standard (survey)

Status: **survey, steps 1–9 implemented for approval** · 2026-12-21 (Michał's request in the SFORM session). All
points are **[P]** until Michał approves the examples. Element names are working names and name the meaning, not the
look (ADR 0002).

## Context

Michał (2026-12-21): „Zaproponuj kontrolki, które przydałyby się, gdybyśmy projektowali QMS.Studio” ("Propose
controls that would be useful if we were designing QMS.Studio"), and then: write down in an ADR the part „Najpierw:
wynikają wprost z normy” ("First: they follow directly from the standard"). Sources: `QMS.Studio/README.md` (QMS
according to ISO 13485 and MDR), `docs/scope-modules.md` (modules DOC, ORG, TRN, EQP, VAL, SUP, PRD, NC, CMP, CAPA,
CHG, AUD, MRV, RSK, RPT, CFG) and `docs/building-blocks.md` (goauditgo, gosigngo, goworkflowgo, godiffgo, goformgo,
gochartgo, gobarcodego).

sform already has quite a lot for quality: `<history>` (changes with the value before and after) and `<signature>`
(ADR 0030), `<matrix>` (ADR 0031), `<stages>` (ADR 0028), `<checklist>` (ADR 0029), `<viewer>` (ADR 0032), questions
with a reason (`Ask`, ADR 0011), `<calendar>` (ADR 0016) and `<grid>` with filters (ADR 0012). Below is what is
missing and appears in almost every module, and cannot be put together well from the existing controls.

## First: they follow directly from the standard

1. **`<links>` — links between records.** A list of records linked to the current one: kind, number, title and
   state, each with a link to open it. Adding with a kind of link („przyczyna” – "cause", „działanie” – "action",
   „zmiana” – "change"); the program chooses the record to add (resolved during implementation, below). Modules:
   NC→CAPA→CHG, CMP→NC, RSK↔CHG, DOC↔TRN; traceability according to ISO 13485 clauses 4.1.4, 8.3 and 8.5.
   Today every window builds this anew from a grid and buttons.
2. **`<lifecycle>` — the record's workflow.** The current state, the allowed transitions as buttons („Do
   zatwierdzenia” – "For approval", „Zamknij” – "Close") and below them who changed the state, when and for what
   reason. The program gives the transitions (e.g. from goworkflowgo); the control does not know the workflow rules,
   it only shows them. It joins into one what today is spread over `<stages>` (only shows the stage), `confirm` and
   `<history>`.
3. **`<measurements>` — a measurement table with limits.** A row is a characteristic, nominal value, limits, unit and
   result; the assessment "within limits" or "outside" is computed by itself, with a tone and a message at the cell.
   Modules: goods receipt (SUP, 7.4.3), in-production inspection (PRD, 8.2.6), calibration (EQP, 7.6). goformgo in
   `building-blocks.md` has this as a separate field type („tabela pomiarów” – "measurement table").
4. **`<diff>` — differences between two versions.** Text (a document's Markdown) or record fields: inserted and
   deleted fragments, inline or side by side. Modules: DOC (4.2.4, identification of changes in a document), CHG,
   review before approval. The program computes the differences (godiffgo), the control shows them, like
   `App.Markdown` for a note.
5. **Due date on a date.** A date with how much time is left („za 3 dni” – "in 3 days", „po terminie 12 dni” – "12
   days overdue") and a tone: a warning before the due date, an error after it. Modules: periodic document review,
   calibration, training validity, CAPA due date. An attribute on `<date>` and on a grid column (e.g. `due="14"`: a
   warning 14 days before) will probably be enough instead of a new element.

These five are worth doing first: they appear in most QMS modules and follow from the requirements of the standard
(traceability, change control, acceptance criteria, identification of changes, due dates).

## Implementation plan (2026-12-21)

Michał (2026-12-21): „opracuj plan wdrożenia kilku pierwszych, wdroż i daj mi do zatwierdzenia w przykładach”
("work out an implementation plan for the first few, implement them and give them to me for approval in examples").
Order from smallest to largest; each step ends with an example on `/play/` in the group „QMS: do zatwierdzenia”
("QMS: for approval") (files `cmd/sformdemo/gallery/qms-*.sform.xml`), a test with a requirement and a text golden
file.

| Step | What | State | Requirement |
|---|---|---|---|
| 1 | due date: attribute `duedays="N"` on `<date>` (`due.go`) | done, awaiting approval | CTL-060 |
| 2 | `<links>` (`links.go`) | done, awaiting approval | CTL-061 |
| 3 | `<lifecycle>` (`lifecycle.go`, stages shared with `<stages>`) | done, awaiting approval | CTL-062 |
| 4 | `<diff>` (`diff.go`) | done, awaiting approval | CTL-063 |
| 5 | `<measurements>` (`measurements.go`) | done, awaiting approval | CTL-064 |
| 6 | `duedays` on a `type="date"` column in `<grid>` (`due.go`, `cellDue`) | done, awaiting approval | CTL-060 |
| 7 | `<tiles>`, indicators (`tiles.go`) | done, awaiting approval | CTL-065 |
| 8 | `<comments>`, reviewers' remarks (`comments.go`) | done, awaiting approval | CTL-066 |
| 9 | `<causes>`, 5 × why (`causes.go`) | done, awaiting approval; Ishikawa later | CTL-067 |

Resolutions adopted during implementation (**[P]**, for approval together with the examples):

- **Due date** is an attribute, not an element: `duedays="N"` (warning days, 0 = only after the due date; until
  2026-12-21 `due="N"`, renamed by Michał's decision [U], because `due` alone does not show that the unit is days;
  `due="7d"` rejected: a separate small syntax, and warning windows in QMS are counted in days). The text stands after
  the field like a unit and a screen reader reads it together with the field; tone: normal, a warning within the
  window of N days (also "today"), an error after the due date. It does not go with `as="time"` or with `precision`.
  The day is counted by the library clock, so the preview in tests is fixed, and in the demo the example "ages" with
  the days.
- **`<links>`** gets a list from the program (`Links.Items`: kind, number, title, state, tone). Opening a record calls
  `onopen` with the record's position in the list in `Links.Chosen` (index in `Links.Items` from 0; the record number
  is `Items[Chosen].Number`; no row number in the procedure, so as not to tie the element to the scope of a grid
  row); „Dodaj powiązanie” ("Add link") calls `onadd`, and the program chooses the record (a window, a choice list).
- **`<lifecycle>`**: stages from the file (`<item>`) or from the program (`source`), the current one in
  `Lifecycle.State`, transitions allowed now in `Lifecycle.Moves`. Clicking a transition the program does not allow
  does nothing. The program handles the reason for the change and the history entry (`Window.Ask`, `<history>`); in
  the example the history stands below the workflow. Answer to open question no. 1: the program gives the
  transitions, as `Moves`, not a service called by the library.
- **`<diff>`** computes the differences in the library (longest common subsequence of words; when the product of the
  lengths exceeds 4 million, line by line, and beyond that the whole text as a replacement), instead of calling
  godiffgo: the library has no dependencies (K8). `as="inline"` or `as="split"`.
- **`<measurements>`** is a separate element, not a `<grid>` option: the program gives the rows (characteristic,
  nominal, limits, unit), the user enters the result, the library computes the assessment on the server after every
  change (one place for the rule, no copy in JavaScript). A result outside the limits is not a field error but a
  record of nonconformity (`Measurements.Out`); an error is an entry that is not a number, and with `required` a
  missing result (pointed out by the default button, like `<checklist>`). The fields are collected by the shared
  `data-sf-collect`/`data-sf-part` in `sform.js`.
- **Due date in a grid column**: `duedays` on a `type="date"` column, the text in the cell after the date, the same
  function as in the field (`dueText`).
- **`<tiles>`**: the value comes from the program already as text (the program knows how to round it and whether it
  is a percentage), and so do the tone and the direction of change (`up`, `down`); a click calls `onopen` with the
  tile's position in `Tiles.Chosen` (index in `Tiles.Items` from 0).
- **`<comments>`**: the draft of a new remark in `Comments.Draft`; „Dodaj uwagę” ("Add remark") calls `onadd` only
  with a non-empty draft, the program records the remark (author, time). „Oznacz jako załatwioną” ("Mark as
  resolved") calls `onresolve` with the remark's position in `Comments.Chosen` (index from 0). There are no replies
  to remarks (threads) for now.
- **`<causes>`** is only 5 × why: the problem from the program, the next question after an answer, `steps` from 2 to
  20, the last answer is the root cause (`Causes.Root`). An Ishikawa diagram (causes in categories) is a separate
  element, when it is needed. Known: after an answer and Tab a new field appears, but the cursor does not move into
  it.
- **DRY**: the box with a title, the empty-list text, the element's event button and the call of the procedure from
  an attribute are in `parts.go` (`partOpen`, `partNone`, `actButton`, `callOn`, `actArg`); `<links>`, `<tiles>` and
  `<comments>` are built on them. Computing differences stays in `diff.go` until a second user outside sform appears.
- A button inside an element calls the element's event through the shared `data-sf-act` and `data-sf-arg` in
  `sform.js` (instead of a separate script for each element).

## Further (from the same survey, outside the scope of this ADR)

- A great convenience in several modules: a competence matrix (people × procedures; rather a `<grid>` with columns
  from data than a `<matrix>`), an annual plan (`<plan>`: objects × months), cause analysis (`<causes>`: 5 × why,
  Ishikawa), dashboard indicators (`<tiles>`), charts and control charts (`<chart>`, the drawing from the program
  through an `App` hook, gochartgo).
- Single modules or an attribute of an existing control: reviewers' remarks (`<comments>`), a scanner field
  (`<scan>`, UDI and GS1 through gobarcodego), copy markings in `<viewer>` („kopia niekontrolowana” – "uncontrolled
  copy", version, effective date), confirmation of having read a document as a meaning of the signature in
  `<signature>`.
- The competence matrix, the annual plan and the indicators need columns or elements created from data at run time;
  this is the same gap in the core as frames (ADR 0054, gap A).

## Open questions

- Should `<lifecycle>` call goworkflowgo through the program (as `App.Markdown` today), or get the list of
  transitions with a field value in braces?
- Is the due date an attribute (`due`) on `<date>` and the column, or a separate element?
- Order: start with `<links>` and the due date (small, in every module), or with `<measurements>` (a goods receipt
  card as a trial, like the nonconformity report in K9)?
