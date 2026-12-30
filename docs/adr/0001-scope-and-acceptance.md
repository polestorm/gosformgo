# 0001 Scope, plan and MVP acceptance criteria

Status: **accepted** · 2026-12-15 (Michał: „zgoda, załóż repozytorium gosformgo i zacznij od kroku 1” – "agreed,
create the gosformgo repository and start with step 1")

## Goal

Design the interfaces of Go programs much as in Delphi: from ready-made controls, in a form file independent of the
code, with event procedures attached by name, and eventually also in a graphical designer. The considerations do not
concern the current projects (ksefbridge etc.).

Note of 2026-12-15: after the MVP, the first trial on a real program is to be ksefbridge, on a separate branch,
without touching `main` (point 5 of the plan).

## Decisions

1. **Names.** The format is called sform (StormForm) and is not tied to Go (ADR 0002 point 3). Its implementation
   in Go is the repository `gosformgo`, module `github.com/polestorm/gosformgo`, in the go*go family: Apache 2.0,
   intended for publication, shared rules from `~/.claude/CLAUDE.md`. The library lives in the package `sform`
   (the root directory holds only four files).
2. **Dependencies:** only the Go standard library, no cgo.
3. **No measured comparison with competitors** (family rule of 2026-12-07): there is no library that does the same
   thing, and measuring the time to draw a form says nothing. The README has a feature table without medals and
   numbers; `docs/methodology.md` says why.
4. **The MVP** is the state in which a nonconformity report according to QMS passes all stages without workarounds
   (Michał's decision of 2026-12-16; earlier: rewriting the ksefbridge settings and certificate screens, a trial
   abandoned on 2026-12-15).
5. **Plan** (order proposed by Claude on 2026-12-15 and accepted):
   1. repository in the family layout, agreements as ADRs, requirements with a coverage test;
   2. rebuild into controls in separate areas (ADR 0004 point 19a) together with the number and date types;
   3. controls needed by ksefbridge: password, file choice, longer text, transitions between forms,
      progress of a long operation;
   4. grid component, first scope: browsing with actions in a row (ADR 0004 point 19, ADR 0007);
   5. trial on a nonconformity report according to QMS (until 2026-12-15: on ksefbridge, abandoned).
   A second renderer (terminal) and the designer (ADR 0006) only after the trial.

## MVP acceptance criteria

| # | Criterion | Where measured | ROADIE |
|---|---|---|---|
| K1 | sform file checked without a program: an error has a fixed code and a line number | tests | R |
| K2 | the same file and the same values give the same HTML byte for byte | golden file tests | D |
| K3 | mismatch between program and form detected at start, all gaps at once | tests | R |
| K4 | the program decides the state: the page will not change a hidden, disabled or read-only control | tests | I |
| K5 | the event server answers only locally and only to a page with the token | tests | I |
| K6 | hostile input (sform file, event): error code, no panic, limits; fuzzing ≥ 24 core hours per fuzzer | tests, fuzzing stations | I |
| K7 | each control in its own area; adding a control does not change other controls' files | review, layout test | E |
| K8 | dependencies: only the standard library and go*go modules from a released tag (since ADR 0067: `godecimalgo`), `CGO_ENABLED=0` | `TestDependencies`, CI | I |
| K9 | a nonconformity report according to QMS passes all stages without workarounds | `sformdemo` (plan, step 4e) | O |
| K10 | README and documentation according to the family rules | review | O |

State of the criteria: `docs/roadmap.md`.
