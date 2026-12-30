# Code review: duplicates and small fixes (2026-12-23)

An external review of the gosformgo Go code (~43 thousand lines, of which the `sform/` core is ~24.4 thousand lines
outside tests) with respect to the DRY principle and maintainability. The review is at the disposal of the code's
author: please respond to each point (S1–S22) — **adopt / reject with a reason / defer** — in the table "Author's
answers" at the end.

Baseline before the changes: `go vet ./...` clean, `gofmt -l` clean, `go test ./...` passes (sform package
~21 s). Overall assessment: exemplary code — an element registry instead of `switch` statements, consistent error
codes, proper security caution (token, index bounds, `localRequest`). The review does not touch the architecture.

Methodology: the reviewer read the core (sform.go, element.go, html.go, text.go, app.go, runtime.go, data.go),
two agents searched the whole tree (the sform package and the smaller packages), and **each point below was
verified in the code by the reviewer** — the ✓ marks mean confirmation line by line. A few patterns that look like
duplicates were deliberately left out (section "What I would deliberately not touch").

---

## 1. Hot path and security properties (first)

### S1: parsing the event argument index — 11 calls, 9 of the same pattern (✓)

`strconv.Atoi` + bounds `[0, count)` rewritten in 8 files:

- `lookup.go:284-287`, `:369-373`, `:403-405`, `grid_browse.go:472-475`, `:501`, `grid_edit.go:470-471`,
  `tree.go:333-335`, `calendar.go:213-215` and `:240-243`, `files.go:128-131`, `viewer.go:102-106`.

```go
i, err := strconv.Atoi(rest)
if err != nil || i < 0 || i >= t.rowsValue().Len() {
    return // the page chooses only among the records the program showed it
}
```

This is a security property ("the page chooses only among what was shown") and it lies on the path of every
element event. The copies already differ in the shape of the condition (`err != nil || i < 0 || …` versus
`err == nil && row >= 0 && …`), and the canonical helper `actArg` (parts.go:50-66) exists, but with different
semantics (`verb:index`). Proposed: one `eventIndex(s string, count int) (int, bool)` used everywhere;
two variants with other bounds (pages, `p <= pages`) may stay, because the bound is different — but let the
reading pattern be one.

### S2: the `visible`/`enabled`/`clickable` triple — 9 renders + 5 variants (✓)

The canonical one (together with the caption block) is `partOpen` (parts.go:11-23), but the triple:

```go
visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
r.snap.clickable[n.Key] = c.shown && visible && enabled
```

stands separately in `button.go:38-40`, `grid_browse.go:531-533`, `calendar.go:268-269`, `lifecycle.go:92-94`,
`tree.go:366-367`, `menu.go:158` and `:179`, `toolbar.go:111-112`, `wizard.go:191-192`, `viewer.go:126-128`
(plus the variants `usable`/`ct.enabled && !ct.readonly`: causes.go:137, lookup.go:423, checklist.go:234,
files.go:146, measurements.go:254). This is the other side of S1: `prev.clickable` in runtime.go decides whether
an event from the page is accepted. A divergence means that a new element may forget to record the state, and events
will be silently rejected (or accepted inconsistently with what was drawn). Proposed:
`r.clickableState(n, c) (enabled bool)`, which reads both attributes and records `snap.clickable`/`snap.shown`.

### S3: the caption/aria block from `partOpen` rewritten in 5 renders (✓)

`history.go:69-76`, `diff.go:197-205`, `viewer.go:137-145`, `lifecycle.go:95-102`, `stages.go:69-75`
rewrite a fragment of `partOpen` (parts.go:11-23): `textProp(n, "caption")`, `role="group"`,
`aria-labelledby`/`aria-label`, `sf-part-label`. The copies differ subtly: history/diff/stages do **not**
record `snap.clickable`, viewer takes aria from `f.Name` instead of from a message. Consolidation therefore requires
extending `partOpen` with a flag "element without events" (skips `snap.clickable`) and the aria code as a parameter —
a plain replacement with a call without the flag would change the semantics. Benefit: new elements "with a caption"
will no longer be able to forget the screen reader side.

### S4: mdedit — `NewReplacer` in every `Parse` and a double `ahead(start)` (✓)

- `internal/mdedit/parse.go:29`: `strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(src)` builds a
  Replacer on every `Parse` call (the markdown editing path): hoist it to a package variable.
- `internal/mdedit/write.go:527`: `web.MatchString(ahead(start)[:min(len(ahead(start)), i-start)])` computes
  `ahead(start)` twice for every `~` character: `t := ahead(start)` once.

---

## 2. Two authorities — risk of diverging semantics

### S5: attribute value validation written twice (✓)

- `sform.go:470-517` (`parser.value`, branches kindBool/kindInt/kindNumber/kindDate/kindEnum/kindList/kindName),
- `var.go:276-315` (`checkValue`, comment: "the same rules as in the file").

The same rules must agree and **have already diverged**: the messages ("a name such as IssueDate (letters and
digits, starting with a capital letter)" versus "a name such as IssueDate") and the handling of the empty string
(`checkValue` lets `""` through for number/date, the parser does not). Proposed: one `validate(as attrSpec, raw
string) (want string, ok bool)`; the parser layer makes its own message from `want`, and the different treatment of
the empty string stays an explicit decision (a parameter or a separate branch), not an accident of two copies.

### S6: mdedit — two link label grammars in one package (✓)

- `internal/mdedit/parse.go:12-13` (`defStart`, `defAnywhere`): the label may contain `[`,
- `internal/mdedit/blocks.go:377` (`definition`): the label may **not** contain `[`.

The first decide "this paragraph is a definition, it stays Raw", the second "these lines are definitions, so `-` may
be a setext heading" — they may rule differently about the same paragraph. A shared label subpattern or
`matchLabel(s string) (rest string, ok bool)`.

### S7: the "collect" protocol (data-sf-text) kept in three copies on both sides (✓)

- accept: `causes.go:106-110`, `measurements.go:146-150`, `checklist.go:192-196` (variant matrix.go:234-244):
  `raw, ok := values[n.Key].(string)` + `json.Unmarshal` into `map[string]string` + the `seen.editable` guard,
- render: `causes.go:143-155`, `measurements.go:255-259`, `checklist.go:235-247`: building the map, `json.Marshal`,
  `a("data-sf-text", …)` + `a("data-sf-collect", "")`.

This is the page↔program contract; drift in any copy breaks it silently (the page sends nothing, the program reads
nothing). Proposed: `decodeSent(values, n, seen, &sent) bool` and `r.collectAttrs(ct, payload)`.

### S8: line ending normalisation in three variants (✓)

- `internal/mdedit/parse.go:29`: `NewReplacer("\r\n", "\n", "\r", "\n")` — handles a lone `\r`,
- `sform/text.go:265` and `sform/note.go:121`: `strings.ReplaceAll(s, "\r\n", "\n")` — does not replace a lone
  `\r` (the line is glued together, which looks bad in text drawn with characters).

A shared `normalizeEOL` (when mdedit goes into a separate library — then in it; today it can be a tiny
`internal/textutil`; the decision belongs to the author).

---

## 3. Mechanical repetitions

### S9: the `bindX` "missing field" skeleton — 6 nearly identical bodies (✓)

`lookup.go:187-203`, `grid.go:459-489`, `calendar.go:120-140`, `tree.go:286-296` and `:298-316` (two variants
in one function), `chart.go:125-146`. Each builds `missing` differently, and the messages are an interface for the
programmer — they should be uniform. A shared helper that takes a `want` list, the interface assertion and the
check of the record fields.

### S10: getters `xxxOf(st state, n *Node)` — 8 functions + ~20 inline copies (✓)

`causes.go:87-92`, `links.go:58-63`, `tiles.go:65-70`, `lifecycle.go:71-76`, `wizard.go:89-94`,
`comments.go:84-89`, `diff.go:188-193`, `measurements.go:114-119` — all of them are the same:

```go
if rt, ok := st.(*Runtime); ok {
    return rt.bound[n.Key].ext.(*Causes)
}
return &Causes{}
```

plus the same two lines inline (files.go:142/189, viewer.go:131/213, checklist.go:228/332, calendar.go:274/393,
signature.go:130/199, transfer.go:150/197, sortlist.go:173/242, matrix.go:262/350, history.go:65/170…).
A generic `func of[T any](st state, n *Node) T` will replace 8 functions and most of the inline ones (zero value
semantics for pointer types: `var z T; return z` — to be checked during the change).

### S11: one-line `bind:` — 35 occurrences in 33 files (✓)

Two shapes: `&binding{ctl: &field.(*X).Control}` and `&binding{ctl: &p.Control, ext: p}`. A generic
`bindControl[T any](field any) *binding` (possibly two: with `ext` and without) shortens the registrations to
`bind: bindControl[Tile]`; the custom binds (check, note, edit, date, number) stay.

### S12: calling a procedure from an event attribute — 5 copies despite the canonical `callOn` (✓)

Canonical `callOn` (parts.go:41-47); copies: `sortlist.go:84-88` (`rt.changed`, the same task 1:1),
`lookup.go:246-250` (closure `changed`), `calendar.go:198-202` (`call` with arguments), `tree.go:337-341`
(`call` with a row), `grid_edit.go:206-215` (`gridCall` with a row). A variadic `callOn(rt, n, attr, args …)`
plus possibly `rowOn` for procedures with a row number.

### S13: `inputChoice` — checkbox and radio, two bodies of ~25 lines each (✓)

`choice.go:174-201` versus `:202-225`: the same `sf-radios` wrapper, the same loop, the same hint block;
they differ in `type`/`name`/`data-sf-multi`/the source of the selection/`required`. The `sf-item-hint` block stands
in 4 places (choice.go:192-196 and :216-220, sortlist.go:220-224, matrix.go:293-297). One `renderChecks(…, radio bool,
checked func(Item) bool)` and `r.itemHint(it)`.

### S14: type interning in `data_schema.go` — 4 copies (✓)

`data_schema.go:123-132` (`named`), `:232-246` (`enumText`), `:264-274` (`record`), `:277-294` (`rows`):
the same pattern `g.seen[key]` → `g.n++` → `fmt.Sprintf("t%d", g.n)`. One `func (g *dataSchema) intern(key
string) (name string, fresh bool)`; the differences remain only in the XML written out.

### S15: data.go — the "field given twice" block duplicated 1:1 (✓)

`data.go:355-361` (`value`) and `:380-386` (`rowOf`): an identical set of five lines. One
`r.field(v *DataValue, seen map[string]bool, line int)`.

### S16: copy-paste variants within one file (✓)

- `grid_browse.go:493-494` and `:497-498`: two lines `desc := …; st.sort, st.page, st.loaded = …` in both
  `case "sort"` branches — `setSort(rest, desc)`,
- `grid_edit.go:402-407`: two consecutive `if` conditions, the second of which repeats the `readonly/enabled`
  check already in `e.allowed` and recomputes `gridEditors(...)` — merge them into one,
- `signature.go:169-174` and `:221-226`: an identical loop collecting the changed fields — `changedFields(changes)`.

### S17: the `sf-error`/`sf-empty` table message row — 3 copies (✓)

`grid_browse.go:728-732` and `:733-737`, `tree.go:399-403`: `tr` + `td colspan` + class + `esc` + closing.
`r.messageRow(class, colspan, text)` next to the existing `partNone` (parts.go:26-30), which does the same for a div.

### S18: HTTP snippets (✓)

- "the form is busy" ×4: `runtime.go:949`, `:1015`, `:1249`, `app.go:662` — `busy(w)`,
- `Content-Type: application/json` + `json.NewEncoder(w).Encode(x)` ×5: `runtime.go:1165-1166`, `:1189-1190`,
  `:1224-1225`, `app.go:589-590`, `:615-616` — `writeJSON(w, v)`,
- serving the stylesheet in two variants (✓): `runtime.go:904-909` (`Stylesheet()`; `app.CSS` only when `rt.app
  != nil`, via `fmt.Fprint(w, "\n", …)`) versus `appbar.go:243-246` (`Stylesheet() + "\n" + a.CSS` always) —
  one `serveStylesheet(w, css)`.

### S19: cmd/sform — the `-o` block duplicated (✓)

`cmd/sform/main.go:56-63` and `:117-124`: identical 7 lines `os.Create` + `defer f.Close()` + `out = f`.
One `openOutput(path)` called once before the switch.

### S20: cmd/sformdemo (demo — lowest priority)

- the "lowercase substring" search loop ×3: `invoice.go:33-42`, `:124-133`, `nonconformity.go:108-115` —
  a generic `findByText[T]`,
- the same form XML parsed 3× at startup: `play.go:50`, `play.go:293`, `main.go:48-56` — parse it
  once in `playSample` and share it,
- the sample index guard ×2: `play.go:350-355`, `:360-365`,
- `<option>` builders ×2: `play.go:274-284`, `fonts.go:46-53`.

---

## 4. Small things

### S21: a dead condition in `where()` (✓ reviewer's finding)

`text.go:673-677`:

```go
key := "caption"
if x == n {
    key = "caption"
}
```

The condition changes nothing — a leftover of an earlier version. Keep just `key := "caption"` or
restore the intended difference for the first element of the path.

### S22: two control character sanitisers (✓)

`sform/text.go:256-263` (`clean`: control characters → space, `\r\n` → `\n`) versus
`internal/mdedit/mdedit.go:146-161` (`clean`: control characters removed, UTF-8 repair, a tab flag).
The same task, different semantics — deliberate today (mdedit does not know sform and is meant to be a separate
library), so only a note: when the library is split out, one function, not two.

---

## What I would deliberately not touch

- Two implementations of thousands grouping (`controls.go:114`, `decimal.go:43`) — they work on different formats.
- The page headers `writePage`/`Form.Page`/`messagePage` — different documents, only small things in common.
- The mdedit ⊥ sform boundary ("Does not know sform: a candidate for a separate library") — S8/S22 do not break it, they only note a future point of convergence.
- The element registry and the vocabulary (element.go) — the architecture is good, change nothing here.
- `xsdcheck` — clean (the schema is compiled once via `sync.Once`, the vocabulary is cached); no remarks.

## Summary

Priority: **S1–S3** (security properties and the element wrapper — one source of truth before more
elements arrive), then **S5–S7** (two authorities, the page protocol), **S4** (trivial and risk-free).
The rest is calm housekeeping that can be done in batches. An estimated 300–400 fewer lines and, above
all, one source of truth where drift has already started today (S1, S5, S6). Verification:

```
go vet ./...
go test ./...
```

---

## Author's answers

| Point | Decision (adopt / reject / defer) | Reason / remarks |
|-------|------------------------------------------|----------------------|
| S1 | adopt | Checked: 34 `strconv.Atoi` calls in the core, some of them are event indices. One `eventIndex(s, count) (int, bool)` on the digit parser from `actArg` (no sign and no `+`, which `Atoi` does not reject); `actArg` will move onto it. The grid pages keep their own bound, but with the same reading. |
| S2 | adopt | One `r.clickable(n, c) (visible, enabled bool)`, which records `snap.clickable`; `partOpen` stands on it. The variants with `readonly` (`usable`) get it explicitly as a second condition, not as a copy. |
| S3 | adopt | With the "no events" flag, as in the review, and the name for the screen reader as a parameter (viewer: the file name). A replacement without the flag would open events to elements that do not have them. |
| S4 | adopt | Trivial. The replacer as a package variable, `ahead(start)` once. |
| S5 | adopt | Confirmed: the messages already differ. One `checkRaw(as, raw) (want string)`; the empty string for `number`/`date` in `Control.Set` is deliberate (it clears the attribute), so it stays an explicit branch on the `Set` side, not a difference between two copies. The longer message, from the parser. |
| S6 | adopt | The CommonMark specification decides: a link label may not contain unescaped square brackets, so `definition` is right. A shared label pattern plus the case from the specification in the tests. |
| S7 | adopt | This is the contract between the page and the program; `decodeSent` on the receiving side and `r.collectAttrs` on the drawing side, with one contract test. |
| S8 | adopt partly | Correction of the description: in `text.go` a lone `\r` does not glue lines, it becomes a space (`clean` replaces control characters); in `note.go` (`dedent`) it stays. In the core one `normalizeEOL` (with a lone `\r`) for `text.go` and `note.go`; mdedit keeps its own, because it does not know sform (the same boundary as S22), convergence when the library is split out. |
| S9 | adopt | The "missing field" messages are an interface for the programmer, so one helper and one message shape; the message golden files in the tests will change once, deliberately. |
| S10 | adopt | A generic `of[T any](st, n) *T`, with `new(T)` outside a window (today also an empty value, not nil, so the semantics do not change). |
| S11 | adopt | Feasible without reflection: the `control()` method on `Control` is promoted through embedding to every control type, so `bindControl[T]` with the constraint `interface{ *T; control() *Control }`. The custom binds stay. |
| S12 | adopt partly | `sortlist` and `lookup` move to `callOn` (a 1:1 task). The calls with arguments (`calendar`, `tree`, `grid_edit`) I defer to `rowOn`, when a fourth such element arrives: today each has a different argument list. |
| S13 | adopt | `renderChecks(…, radio bool, checked)` and `r.itemHint(it)` for the four places. |
| S14 | adopt | `g.intern(key) (name, fresh)`; the different XML stays with the callers. The data schema is checked by a test in `xsdcheck`, so the change is under control. |
| S15 | adopt | One `r.field(…)`. |
| S16 | adopt | Confirmed in `grid_edit.go`: the second condition repeats `readonly`/`enabled` and computes `gridEditors` a second time. Merge; `setSort` and `changedFields` as in the review. |
| S17 | adopt | `r.messageRow(class, colspan, text)` next to `partNone`. |
| S18 | adopt | `busy(w)`, `writeJSON(w, v)` and one `serveStylesheet`; the two stylesheet variants have the same content (the library stylesheet and `App.CSS`, when there is an App), so the difference is only the way of writing. |
| S19 | adopt | `openOutput(path)` once before the switch. |
| S20 | defer | The demo is not the library; I will do the housekeeping at the next change of these files (parsing once in `playSample` first, because it also gives a faster start). |
| S21 | adopt | Confirmed: a leftover from replacing `label` with `caption` (commit 805fdb6). Only `key := "caption"` stays, or rather directly `t.text(x, "caption")`. |
| S22 | defer | Agreed with the review: today the different semantics are deliberate (mdedit does not know sform); one function when mdedit is split out into a separate library. |

Answered by the SFORM session, 2026-12-23. Each point checked in the code before the decision. Execution plan, in
batches, each with full tests (core, `cmd/sformdemo`, `xsdcheck`, `tools/schemacheck`): A — S21, S4, S15, S16, S17,
S18, S19 (mechanical); B — S1, S2, S3, S7 (the contract between the page and the program, with contract tests); C —
S5, S6, S8 (two authorities); D — S9–S14. Execution after Michał's consent, because the review is not his order.

**Execution (2026-12-23, after Michał's consent):** batch A in e7c9ffc, B in b7c8247, C in d4fada4, D in the commit
following this entry; each with full tests. Deviations from the plan: in S2 `menu.go` and `wizard.go` stayed
unchanged (the menu computes both attributes once for all kinds of items, the wizard has no `visible`); in S10
`matrix.go`, `sortlist.go`, `viewer.go`, `calendar.go` and `progress.go` too, because outside the program they have a
default value other than empty, or a read with a side effect; in S12 `files` (onchange) and `grid_edit` (oncancel)
also moved to `callOn`; S19 opens the output file once before the switch also for `render` and `text`
(previously after reading the form), just like `data` and `dataschema`.

---

## Reviewer's corrections (2026-12-23, after verifying the author's answers)

- **S8**: the review's description was imprecise about `text.go`. A lone `\r` there does **not** glue lines: `clean`
  (text.go:254-264), after replacing `\r\n`, maps control characters to spaces, so `\r` becomes a space. The problem
  concerns only `dedent` in `note.go:121` (Split after ReplaceAll, without clean). The conclusion of one
  `normalizeEOL` in the core remains valid; mdedit keeps its own.
- **S6**: the CommonMark specification decides: a link label may not contain unescaped square
  brackets. `definition` (blocks.go) is right, and `defStart`/`defAnywhere` (parse.go) are too lenient
  and they are the ones to be fixed, with the case from the specification in the tests.
- The author's other decisions (including the empty string as a deliberate `Control.Set` branch in S5 and
  `bindControl` without reflection via `interface{ *T; control() *Control }` in S11) — verified, no reservations
  from the reviewer.
