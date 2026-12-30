# Requirements: safety

Status: accepted

| Id | Requirement |
|---|---|
| SAFE-001 | The module depends only on the Go standard library and on modules of the go*go family from a released tag (ADR 0067), and builds with `CGO_ENABLED=0` (K8). |
| SAFE-002 | The event server answers only on a local address, and an event requires a token from the page (K5). |
| SAFE-004 | A preview with `Preview.Guarded` (the caller guards access, ADR 0062) also answers under a public name, and an event still requires a token; without this option a public name is refused. |

Status: draft

| Id | Requirement |
|---|---|
| SAFE-003 | Hostile input (an sform file, a data document `*.sdata.xml`, the content of an event) ends with an error code without panic; there are limits of size and nesting; every fuzzer ran for at least 24 core hours (K6). |
