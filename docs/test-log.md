# Test log

One entry per release: release date and commit, then every fuzzing campaign and every run of the test corpora.
Entries are appended, never edited.

No release yet. One fuzzer so far, `FuzzRoundTrip` (the rich-text editor); the form parser and the event server have none
(see `docs/roadmap.md`, criterion K6).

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
