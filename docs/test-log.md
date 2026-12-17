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
