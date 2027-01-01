# Test log

One entry per release: release date and commit, then every fuzzing campaign and every run of the test corpora.
Entries are appended, never edited.

No release yet. One fuzzer so far, `FuzzRoundTrip` (the rich-text editor); the form parser and the event server have none
(see `docs/roadmap.md`, criterion K6).

## Releases

| Version | Date | Library code | Depends on |
|---|---|---|---|
| v0.1.0 | 2026-12-30 | commit `f60f97b`; `62a1c2c` only translates comments (the same tokens), and the later commits up to the tagged one change only tests, the demo, `.gitattributes` and documents | `github.com/polestorm/godecimalgo` v0.1.1 |
| v0.2.0 | 2027-01-01 | commit `be091d8`; the later commits up to the tagged one change only documents | `github.com/polestorm/godecimalgo` v0.1.1 |

Fuzzing of this code: every fuzzer has 24 core hours without findings, `FuzzForm` on f60f97b, `FuzzRoundTrip` on
5c85563 (its code has not changed since), `FuzzEvent`, `FuzzFormats` and `FuzzData` on 1cc7a3a (the code of f60f97b);
the entries are below. CI on 8310f1a passed on Ubuntu, macOS and Windows with Go 1.26 and stable, the race step
included.

## Before the first release

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | Findings |
|---|---|---|---|---|---|---|---|
| `FuzzRoundTrip` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | 2026-12-16 23:54 – 2026-12-17 04:42 | 4.8 h | 10 | 24 (5 cores counted) | 515.6 million | none |

The code is commit 37a8aa7 with the fixes committed together with this entry. The shorter rounds before it, which ended at
their first finding, are in `docs/testing.md`.

2026-12-17: the form parser and the event server got fuzzers, `FuzzForm` and `FuzzEvent` (package `sform`). No campaign yet.

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzForm` | M5 Pro (darwin/arm64, Apple M5 Pro) | 2026-12-17 08:44 – 12:44 | 4.0 h | 6 | 24 (4 h × 6) | 909.7 million | 818 | none |
| `FuzzEvent` | M5 Pro (darwin/arm64, Apple M5 Pro) | 2026-12-17 08:44 – 12:44 | 4.0 h | 6 | 24 (4 h × 6) | 25.2 million | 2631 | none |

Commit 8ed7cb1, both fuzzers at once (12 processes), binaries built on the station with `-fuzz` (coverage instrumentation,
`gathering baseline coverage` at the start of both logs), Go 1.26.6; job `gosformgo/gosformgo-8ed7cb1`. No failing input, so
no new seeds in `testdata/fuzz`; the job's fuzz cache was removed afterwards. Not in this campaign: `FuzzFormats` (field
formats, present in 8ed7cb1) and `FuzzRoundTrip`. The code has changed since 8ed7cb1 (spelling, inherited attributes, text
renderer, copy events), so these hours count for that commit only.

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzForm` | M5 Pro (darwin/arm64, Apple M5 Pro) | 2026-12-17 16:45 – 17:37 | 0.9 h | 4 | 3.4 (51 min × 4) | 75.0 million | 811 | 1 (below) |
| `FuzzFormats` | M5 Pro (darwin/arm64, Apple M5 Pro) | 2026-12-17 16:45 – 22:45 | 6.0 h | 4 | 24 (6 h × 4) | 897.7 million | 289 | none |
| `FuzzEvent` | M5 Pro (darwin/arm64, Apple M5 Pro) | 2026-12-17 16:45 – 22:45 | 6.0 h | 4 | 24 (6 h × 4) | 24.2 million | 2908 | none |

Commit cb9d356, three fuzzers at once (12 processes), binaries built on the station with `-fuzz` (`gathering baseline
coverage` at the start of each log), Go 1.26.6; job `gosformgo/gosformgo-cb9d356`. `FuzzForm` stopped at its first finding:
a collapsed group with an empty caption ended its text line with a space inside the bold style, so the coloured text
and the plain text differed (the check that colours never change the text). Fixed on 2026-12-17: trailing spaces are now
trimmed together with style markers; the input is a seed in `sform/testdata/fuzz/FuzzForm/9b49a318f46abd0d`. The job's
fuzz cache was removed afterwards.

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzRoundTrip` | M5 Pro (darwin/arm64, Apple M5 Pro) | 2026-12-17 22:45 – 2026-12-18 00:45 | 2.0 h | 12 | 24 (2 h × 12) | 771.0 million | not counted | none |

Commit cb9d356, job `gosformgo/gosformgo-cb9d356-2` (package `cmd/sformdemo`, the rich-text editor), same build as above.
The fuzz cache was removed before its entries were counted.

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzForm` | P16 (linux/amd64, i9-13980HX) | 2026-12-28 12:34 – 17:04 | 4.5 h | 3 | 7.2 (4.5 h × 3 × 8/15) | 151.1 million | 1162 | 1 (below) |
| `FuzzEvent` | P16 (linux/amd64, i9-13980HX) | 2026-12-28 12:34 – 2026-12-29 03:34 | 15.0 h | 3 | 24 (15 h × 3 × 8/15) | 18.4 million | 3455 | none |
| `FuzzFormats` | P16 (linux/amd64, i9-13980HX) | 2026-12-28 12:34 – 2026-12-29 03:34 | 15.0 h | 3 | 24 (15 h × 3 × 8/15) | 744.4 million | 295 | none |
| `FuzzData` | P16 (linux/amd64, i9-13980HX) | 2026-12-28 12:34 – 2026-12-29 03:34 | 15.0 h | 3 | 24 (15 h × 3 × 8/15) | 791.0 million | 1526 | none |
| `FuzzRoundTrip` | P16 (linux/amd64, i9-13980HX) | 2026-12-28 12:34 – 18:09 | 5.6 h | 3 | 8.9 (5.6 h × 3 × 8/15) | 184.9 million | 3692 | 1 (below) |

Commit 8ba70be (a474b81 before the history rewrite of 2026-12-28), all five fuzzers at once (15 processes, 8 fast cores
counted), binaries built on the station with `-fuzz` (`gathering baseline coverage` at the start of each log), Go 1.26.6;
job `gosformgo/gosformgo-a474b81`. `FuzzEvent` ended with Go's end-of-time race (`context deadline exceeded`, no failing
input). Two findings, both fixed on 2026-12-29 and kept as seeds:

- `FuzzForm`: a `<number>` whose `unit` was wider than the field made a text line wider than the page (the box at its
  narrowest plus the unit). The text renderer now cuts the unit to the room left. Seed
  `sform/testdata/fuzz/FuzzForm/c23612b7d2c25eba`.
- `FuzzRoundTrip`: a numbered list starting at 999999999 was rewritten with 1000000000 as its second point, ten digits,
  which CommonMark reads as a paragraph. Points after 999999999 now keep that number (only the first number of a list
  counts). Seed `cmd/sformdemo/testdata/fuzz/FuzzRoundTrip/fa3dc17a6d87d826`.

The job's fuzz cache was removed afterwards. These hours count for 8ba70be only; `FuzzForm` and `FuzzRoundTrip` did not
reach 24 core hours, so a campaign on the fixed code comes before the first release.

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzForm` | P16 (linux/amd64, i9-13980HX) | 2026-12-29 13:31 – 14:49 | 1.3 h | 8 | 5.2 (1.3 h × 8 × 8/16) | 135.7 million | 1101 | 1 (below) |
| `FuzzRoundTrip` | P16 (linux/amd64, i9-13980HX) | 2026-12-29 13:31 – 14:29 | 1.0 h | 8 | 3.9 (1.0 h × 8 × 8/16) | 78.8 million | 3327 | 1 (below) |

Commit 312145b, the two fuzzers that had stopped at a finding on 8ba70be, both at once (16 processes, 8 fast cores
counted), binaries built on the station with `-fuzz` (`gathering baseline coverage` at the start of both logs), Go 1.26.6;
job `gosformgo/gosformgo-312145b`, run by the SLOGIC session. Both stopped at a finding, both fixed on 2026-12-29 and kept
as seeds:

- `FuzzForm`: `<edit lines="166660" format="markdown">` kept one execution busy past Go's limit ("fuzzing process hung").
  Not an endless loop: the text view drew every line, 1.6 s and about 2 GB of allocations for this value, growing
  linearly. `lines` is now at most 100 and `decimals` at most 200 (ADR 0042 point 9). Seed
  `sform/testdata/fuzz/FuzzForm/79ef7e91933b0705`, which now fails at once with `sform.bad-value`; `TestIntegerBounds`
  checks the bounds themselves.
- `FuzzRoundTrip`: a paragraph line ending in a bare backslash (`a\`) was taken as the header of a table, so the table
  after it fell apart into a list when rewritten. gomdgo keeps such a line in the paragraph, and so does the block
  splitter now. Seed `cmd/sformdemo/testdata/fuzz/FuzzRoundTrip/2bb691c774777bf1`.

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzRoundTrip` | M6 (darwin/arm64, Apple M6) | 2026-12-29 14:59 – 18:59 | 4.0 h | 6 | 24 (4 h × 6) | 737.5 million | 4036 | none |
| `FuzzForm` | P16 (linux/amd64, i9-13980HX) | 2026-12-29 15:01 – 18:01 | 3.0 h | 16 | 24 (3 h × 16 × 8/16) | 595.2 million | 1756 | none |

The two fuzzers again, each on the commit with its fix: `FuzzRoundTrip` on 5c85563 (job `gosformgo/gosformgo-5c85563`),
`FuzzForm` on f60f97b (job `gosformgo/gosformgo-f60f97b`); both run by the SLOGIC session, binaries built on the station
with `-fuzz` (`gathering baseline coverage` at the start of both logs), Go 1.26.6. No failing input, so no new seeds; the
fuzz caches of both jobs were removed afterwards. Each fuzzer now has a run of 24 core hours without findings, though
not on one commit: `FuzzEvent`, `FuzzFormats` and `FuzzData` on 8ba70be, `FuzzRoundTrip` on 5c85563, `FuzzForm` on
f60f97b. The package `sform` changed after 8ba70be (the unit of `<number>` in text, the bounds of `lines` and
`decimals`).

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzEvent` | P16 (linux/amd64, i9-13980HX) | 2026-12-29 19:07 – 2026-12-30 04:07 | 9.0 h | 5 | 24 (9 h × 5 × 8/15) | 16.2 million | 3540 | none |
| `FuzzFormats` | P16 (linux/amd64, i9-13980HX) | 2026-12-29 19:07 – 2026-12-30 04:07 | 9.0 h | 5 | 24 (9 h × 5 × 8/15) | 580.4 million | 279 | none |
| `FuzzData` | P16 (linux/amd64, i9-13980HX) | 2026-12-29 19:07 – 2026-12-30 04:07 | 9.0 h | 5 | 24 (9 h × 5 × 8/15) | 545.1 million | 1607 | none |

Commit 1cc7a3a (its Go code is that of f60f97b), the three fuzzers at once (15 processes, 8 fast cores counted), binaries
built on the station with `-fuzz` (`gathering baseline coverage` at the start of each log), Go 1.26.6; job
`gosformgo/gosformgo-1cc7a3a`, run by the SLOGIC session. No failing input, so no new seeds; the job's fuzz cache was
removed afterwards. Together with `FuzzRoundTrip` on 5c85563 (the editor and its package `internal/mdedit` have not
changed since) and `FuzzForm` on f60f97b, every fuzzer has 24 core hours without findings on the current code.

## After v0.1.0

| Fuzzer | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|
| `FuzzForm` | pgx1 (linux/arm64, GB10) | 2026-12-31 22:30 – 2027-01-01 05:42 | 7.2 h | 6 | 24 (7.2 h × 6 × 10/18) | 975.2 million | 1882 | none |
| `FuzzEvent` | pgx1 (linux/arm64, GB10) | 2026-12-31 22:30 – 2027-01-01 05:42 | 7.2 h | 6 | 24 (7.2 h × 6 × 10/18) | 23.1 million | 3657 | none |
| `FuzzData` | pgx1 (linux/arm64, GB10) | 2026-12-31 22:30 – 2027-01-01 05:42 | 7.2 h | 6 | 24 (7.2 h × 6 × 10/18) | 1243.4 million | 1424 | none |

Commit be091d8 (grids with columns from the program, ADR 0068), the three fuzzers at once (18 processes, 10 fast cores
counted), binaries built on the station with `-fuzz` (`gathering baseline coverage` at the start of each log), Go 1.27.5;
job `gosformgo/gosformgo-be091d8`, no pause. No failing input, so no new seeds; the job's fuzz cache was removed
afterwards. `FuzzFormats` and `FuzzRoundTrip` were not in this campaign: be091d8 does not change field formats or the
editor (`internal/mdedit`, `cmd/sformdemo` editor code), so their runs on 1cc7a3a and 5c85563 still cover that code.

Release v0.2.0 (2027-01-01): `FuzzForm`, `FuzzEvent` and `FuzzData` have 24 core hours without findings on be091d8
(the campaign above); `FuzzFormats` and `FuzzRoundTrip` keep their runs on 1cc7a3a and 5c85563, because their code
has not changed since v0.1.0. CI on be091d8 passed on Ubuntu,
macOS and Windows with Go 1.26 and stable (run 53035738221), the race step included.
