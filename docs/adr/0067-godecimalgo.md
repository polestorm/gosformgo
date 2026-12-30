# 0067 A number from the module `godecimalgo`

Status: **[U] accepted** (Michał, 2026-12-27: „tak, potwierdzam przejście na godecimalgo po v0.1.0” – "yes, I confirm
the move to godecimalgo after v0.1.0"; earlier consent to a shared number module for the family: „jeżeli to pomoże
w spełnieniu DRY oraz zmniejszy podatność na błędy to tak, wprowadź” – "if it helps meet DRY and reduces
susceptibility to errors, then yes, introduce it"). Details below **[P]**.

## Context

Until 2026-12-27 `sform.Decimal` was the core's own type with an `int64` coefficient, i.e. at most 18 digits (ADR 0008
point 3). `goslogicgo` (up to 200 digits), `goeinvoicego` and `gonbpratesgo` (18 each) also have their own decimal
type. A slogic rule dividing 10000000000 by 7 gave 1428571428.5714285714, i.e. 20 digits. The result did not fit in
the field, and the event stopped. Every passage of a number between two types is a place for an error, and the same
arithmetic existed in the family four times. The SLOGIC session created a shared module
`github.com/polestorm/godecimalgo` (package `decimal`, pure Go, no dependencies). Version v0.1.0 has a signed tag and
24 core hours of fuzzing for each of its two fuzzers, with no findings.

## Decision

1. **[U] `sform.Decimal` is an alias of `decimal.Decimal`** from `godecimalgo` (since 2026-12-29 v0.1.1; earlier
   v0.1.0). The core depends on this one family module, at a released, signed tag. This is an exception to K8 ("only
   the standard library"), allowed by the letter "I" of ROADIE for go*go modules. `TestDependencies` guards the list of
   allowed modules and that the version is a tag, not a pseudo-version. `go.sum` is in the root directory.
2. **[P] The core imports the module only in `decimal.go`.** `NewDecimal` and `ParseDecimal` stay there (the comma,
   grouping spaces and the length limit are form rules), and also `Rounding` with `HalfAway`, `HalfEven` and
   `Truncate`, so that the program does not have to import the module.
3. **[P] The 200-digit limit (`MaxDigits`)** covers the digits before and after the point together, as in goslogicgo.
   Text longer than a sign, a point and 200 digits is not read. So the field accepts every result of a slogic rule.
   The `decimals` attribute has at most that many places.
4. **[P] `Quo` and `Round` get a rounding mode:** `d.Round(2, sform.HalfAway)`. `HalfAway` gives what the old type
   gave. This is a breaking change for programs.
5. **[P] `==` on `Decimal` does not compile** (a `[0]func()` field in the module). Previously 1.5 and 1.50 were
   different under `==` without a warning. Now comparison is done with `Equal` or `Cmp`. Structs with a `Decimal` field
   also stop being comparable. The key of a grid (`sform:"key"`, ADR 0012) and of a tree (ADR 0015) has to be text or
   an integer anyway.
6. **[U] A program result is rounded to the field's places** (Michał's condition; goslogicgo decision 114: when the
   value enters the field). `Window.Set` rounds at once, so `Get`, rules and saving in the same event see the field
   value. For Go programs that write directly to `Number.Value`, `settle` does the same before drawing (the binding's
   `fit` hook). A value from the program also replaces text that could not be read. In both cases a `Number.Value`
   with more places than the field (`decimals`, and with `format="money"` two) is rounded half away from zero. The
   program then reads what the user sees. A field without a number of places keeps all digits. This does not concern
   grid cells: they show the rounding, and the row stays as the program gave it.
7. **[P] Multiplication is exact.** Previously a result longer than 18 digits lost its last places, and an integer
   part over 18 digits ended in a panic. Now only division by zero panics.
8. **[P] JSON:** `Decimal` is written as text (`MarshalText`). Previously it came out as `{}`.

## Consequences

- Requirement CTL-077, tests `TestProgramResultIsRoundedToTheFieldPlaces` and `TestDecimalTakesTheDigitsOfARule`.
- `NOTICE` lists the module. The modules `cmd/sformdemo`, `xsdcheck` and `tools/schemacheck` get it through `go.sum`.
- ADR 0008 point 3 and K8 in ADR 0001 get a reference here.
