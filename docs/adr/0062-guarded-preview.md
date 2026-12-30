# 0062 Preview behind the caller's guard: `Preview.Guarded`

Status: **accepted [U]** (Michał, 2026-12-22: „ok” – "ok" to the proposal for the preview only) · implemented
2026-12-22.

## Context

K5 (ADR 0001): the event server answers only locally and only to a page with a token. A `Runtime` without `App` (the
preview, `sform.Preview`) and an `App` without `Owner` check the host name (`localRequest`) and under a public name
answer 403.

The hosted version of the `gostudiogo` editor (`studio -serve`, eventually under a public name) embeds the form
preview under `/preview/{id}/` behind the editor's account session. sform refused, so STUDIO temporarily replaced the
host name with `localhost` before passing on the request (gostudiogo ADR 0002 point 9). That is how the library's
protection gets bypassed; STUDIO asked for an explicit option (report of 2026-12-22, earlier in `open-questions.md`).

## Decision

1. **[U] Field `Guarded bool` in `sform.Preview`.** The caller says explicitly that it guards access itself; the
   preview then does not check the host name. By default (`false`) everything stays as it was.
2. **[U] Preview only.** An `App` without `Owner` still answers only locally; a program with accounts already has
   `App.Owner`, which says who is allowed. The variant "also `App` without accounts" was rejected as broader than
   needed.
3. **[U] The token stays** (Michał, 2026-12-22: „ok” – "ok"). Every event still requires the token from the page, so a
   foreign page will not send an event with someone else's cookies. sform does not check the `Origin` header (neither
   before nor after this change); files have `Cross-Origin-Resource-Policy: same-origin`.
4. **[U] The caller's responsibility** (Michał, 2026-12-22: „zrób wersję prostszą” – "do the simpler version") is
   written in the field's comment: whoever sets `Guarded` and exposes the handler without their own sign-in shows the
   preview to everyone. The preview shows sample values or those from `Data`, and the program's procedures do not run
   in it.
   Rejected stronger variant: instead of `Guarded bool`, a function that says for each request whether it is allowed
   (like `App.Owner`); the program could not be opened to everyone by mistake, but that is more code at the caller.

## Consequences

- K5 has one explicit exception, chosen by the caller and checked by a test (`TestPreviewGuarded`, SAFE-004); the test
  `TestOnlyLocalHost` guards the default behaviour.
- STUDIO removes the host name replacement and sets `Guarded` in the hosted preview.
- The counterpart in goslogicgo: `Program.EveryBrowser` (SLOGIC, `4d9ca2d`).
