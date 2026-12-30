# 0036 Form procedures in Pascal (gopasgo)

Status: **abandoned** · 2026-12-30 (point 16: Michał, „tak, to obecnie porzucona ścieżka” – "yes, it is an abandoned
path now"; window programs are written in slogic). Before that: **proposal** · 2026-12-17 (Michał chose the way
„spisać w ADR i ustalić wspólnie z sesją PASCAL” – "write it down in an ADR and settle it together with the PASCAL
session"; the shape agreed with the PASCAL session the same day; Michał took three decisions on the gopasgo side the
same day; points 1–7 waited for confirmation at the first trial)

## Context

Michał wants to write a window's program as in Delphi: a `*.sform.xml` file in the role of `.dfm` and Pascal code in
the role of `.pas`, run by `gopasgo` (a Pascal interpreter in pure Go, without objects; the PASCAL session). The sform
format is not tied to Go (ADR 0002), and the file contains no logic, so the code does not go into a `<script>` in the
XML.

State of `gopasgo` (2026-12-17, according to the PASCAL session): a host unit `pascal.NewUnit(name, interface text)`
with procedures bound in Go (`u.Bind`), scalar and enumerated parameters, `var`/`out`; records with methods (gopasgo
ADR 0006, step 1). Not there yet: variables in the host unit, host records with methods in Go, calling script
procedures from Go many times, `property`, dates and `Currency`.

## Proposal

1. **[P] Two files, as in Delphi:** `DateForm.sform.xml` and `DateForm.pas`. The Pascal file is a `unit` without a
   main program, with procedures named after the sform file (`procedure SaveClick;`, `procedure UnitSelect(Row:
   Integer);`).
2. **[P] Controls by name, without objects, as host records.** From the form's contract the bridge builds the text of
   a host unit, e.g. `type TDateControl = record strict private FHandle: Int64; public function Value: string;
   procedure SetValue(const V: string); ... end; var Day, Moment: TDateControl;`. Go provides the method bodies
   (`u.Bind("TDateControl.Value", …)`), and the control's handle is a `strict private` field the script does not see.
   A typo in a control or method name is a compile error of the script (gopasgo compiles before running), which is
   more than the check at start-up in Go (ADR 0003 point 10). Until `property`, writing is `Day.SetValue(…)` and
   reading `Day.Value` (a function without parentheses); after `property`, `Day.Value := …`. Note: `Day := Moment`
   copies the handle, as any record assignment in Delphi does; a ban can be added later.
3. **[P] The form lives longer than an event:** the script is compiled once, and each event calls its procedure in
   the same instance (the script's global variables persist). Sketch of the API on the gopasgo side:
   `prog.NewInstance`, `inst.Call(ctx, "SaveClick")`, `inst.Call(ctx, "UnitSelect", 3)`. An instance is not safe for
   many goroutines, but the events of one form come one after another anyway (one lock). The step limit counts per
   call.
4. **[P] A modal window and questions** (`Ask`, `ShowModal`) are host calls that wait for the user; gopasgo already
   allows this, and the Go code listens to `ctx.Done()`.
5. **[P] Dates and amounts:** `TDateTime` (a Double, as in Delphi), `Now` from the host's clock. An amount
   `sform.Decimal` passes as `Currency` when it has at most 4 places and fits the range; losing digits is an error,
   not silent rounding; greater precision passes as a `string`. We do not create a new decimal type in Pascal.
6. **[P] Rows of grids and trees** later, as arrays of host records (a mechanism shared with point 2).
7. **[U] The bridge is a separate project, and sform and gopasgo stay independent of each other** (Michał's decision
   of 2026-12-17: „sform mógł działać z samym Go bez podłączania *pas, oraz *pas mógł działać sam, np. jako programy
   w terminalu, czyli to byłby osobny projekt łączący oba” – "sform could work with Go alone without connecting *pas,
   and *pas could work on its own, e.g. as terminal programs, so it would be a separate project connecting both").
   Neither project depends on the other or knows its types; sform has nothing for Pascal in its API, and gopasgo
   nothing for sform: the bridge uses only their public APIs. When the bridge needs sform to bind a target whose
   fields and procedures are not a Go struct, sform gets a general mechanism, not a Pascal one. The bridge is a
   separate repository (not a module in gosformgo), depending on released, signed tags of `gosformgo` and `gopasgo`
   (the family's rule "I"). Work after sform v0.1.0; gopasgo needs its first release for it.
8. **[U] Files only from a designated directory** (Michał's decision of 2026-12-17 in the PASCAL session:
   „uruchamiamy kompilator interpreter w jakimś katalogu i poza niego nie może wyjść, albo jako parametr” – "we run
   the compiler-interpreter in some directory and it cannot go outside it, or as a parameter"; it applies to the
   bridge too). The bridge opens one directory through `os.OpenRoot(dir).FS()` (neither `..` nor a link gets outside
   it) and reads both `*.pas` and `*.sform.xml` from it; the directory is the program's directory or one given as a
   parameter; an `embed.FS` can be given too. The `sform` library reads nothing from disk (`Parse` gets an
   `io.Reader`), so this rule concerns the bridge, not sform; gopasgo describes it in its ADR 0007 point 2.

## Decisions on the gopasgo side (Michał, passed to the PASCAL session)

- **[U] `unit` files with procedures called from Go (point 3), now** (Michał's decision of 2026-12-17, passed to the
  PASCAL session): „jeśli będzie wiele form i każda będzie miała swój *.pas, to widać, że bez unit i uses się nie
  obejdzie” – "if there are many forms and each has its own *.pas, it is clear that it cannot be done without unit
  and uses"; also `uses` between script units (a helper unit shared by several forms); on the gopasgo side this is
  described by their ADR 0007 (`unit … interface … implementation … initialization … finalization`, the host gives
  the units' sources through a name→text function, an instance holds the global variables and calls procedures from
  the interface of the main unit; the PASCAL session will give the API names before the bridge starts depending on
  them);
- **[U] step 2 of gopasgo ADR 0006: `property` (point 2), after the other work** (Michał's decision of 2026-12-17,
  passed to the PASCAL session): until then `Day.SetValue(…)` and `Day.Value`; after `property` both notations work;
- **[U] the order of work in gopasgo** (Michał's decision of 2026-12-17, passed to the PASCAL session): host records
  and arrays (points 2, 6), then `unit` with procedures called from Go (point 3), then dates and `Currency` (point 5),
  then `property`. The first trial of the bridge after the first two steps, on text fields and buttons.

## What is not there

- code in the sform file (`<script>`): the file contains no logic;
- selectors in strings (`E('.Day')`): names are declarations, checked by the script's compiler;
- objects and classes: gopasgo does not have them and does not plan them.

## Addendum 2026-12-18: do forms need a language of their own

A record of Michał's conversation with Claude (a general session, outside the GUI and PASCAL sessions). Everything
below is **[P]**, except point 9, which Michał chose in the conversation.

9. **[U] Order: host units in gopasgo first, a new language only after a trial** (Michał, 2026-12-18: „dodajmy
   łączenie z bazami i z sform jako zewnętrzne moduły […] a gdy to będzie za mało, użyjmy nowego języka” – "let us add
   connecting to databases and to sform as external units […] and when that is not enough, let us use a new
   language"). A separate small scripting language for sform was considered (syntax from C/PHP, variables with `$`,
   no types). It was postponed, because its core (variables, conditions, loops, functions, expressions) would be the
   same size as the slice of Pascal in use, and a new language would have no reference compiler (gopasgo K3). No
   types was rejected: one of the goals is safety through types.
10. **[P] A database like controls: through a generated host unit.** The bridge generates records from the database
    schema or from named queries, so `R.Price` is checked by the script's compiler. Queries only with parameters, no
    gluing of strings. The thinnest layer is matching names: `Db.Load(…, Form)` on opening and `Db.Save(…, Form)` on
    saving (the same idea as ADR 0003 point 11 for a model in Go). We do not imitate Delphi's `FieldByName('…')`.
11. **[P] An empty value is a property of the field, not of the type,** as in Delphi's `TField`: the control record
    and the row fields have `IsNull` and `Clear`, and reading `Value` of an empty field is a run-time error with a
    fixed code (or an explicit `ValueOr(default)`). We use neither `nil` (that is a missing address, not a missing
    value) nor `Null` variants (variants are outside gopasgo's scope and do away with types). Copying form ↔ database
    by names carries emptiness by itself.
12. **[P] Amounts beyond 4 places:** a host record `TDecimal` with operators (`class operator`), if gopasgo gets them
    (question 8 in `gopasgo/docs/adr/open-questions.md`); until then as in point 5.
13. **[P] Form profile:** the bridge gives gopasgo a list of allowed constructs and units, the rest is rejected with a
    fixed code; the bridge can also add the `unit` skeleton, so that the author writes only the procedures (line
    numbers in messages must then point to the author's file).
14. **[P] When to come back to a language of its own.** After a trial on 2–3 real forms with a database, when: (a)
    emptiness or amounts need permanent workarounds despite points 11 and 12; (b) a person from outside Delphi cannot
    fix a simple script; (c) a needed convenience requires a departure from Delphi that gopasgo ADR 0001 point 1 does
    not allow. (a) and (c) speak for a new language, (b) only for a second syntax (braces) over the same machine, types
    and host units.
15. **[U] Change the same day: a separate language `slogic`** (Michał, 2026-12-18, after a further conversation: sform
    and gopasgo „były tworzone do innych celów i trochę przypadkowo się spotkały” – "were made for other purposes and
    met somewhat by chance"; the combination would be correct, but not a good fit). `../goslogicgo` is created: a small
    language with strict types, with the empty value at its base, with types taken from the form file and the database
    schema. This replaces points 9 and 14; points 10–13 pass as requirements to `goslogicgo` (ADR 0001 there). slogic
    depends on `gosformgo`, sform does not know about it; there is no separate bridge. sform will need a general
    binding of a target that is not a Go struct (as in point 7). The fate of the bridge to gopasgo (points 1–8) is
    open: Michał's decision whether it stays as a second path or is abandoned.

## Decision 2026-12-30

16. **[U] The bridge to gopasgo is abandoned** (Michał, 2026-12-30, in the SFORM session: „tak, to obecnie porzucona
    ścieżka” – "yes, it is an abandoned path now"). This settles the question left open by point 15 and by ADR 0054
    ("Proposed order", point 1). Window programs are written in slogic, on `App.AddProgram` (ADR 0047); points 1–8 and
    10–14 stay here as a record of the idea. Nothing in sform was built for Pascal, so nothing is removed.
