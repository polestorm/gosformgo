# 0053 Closing the application's last page: `App.LastPageClosed`

Status: proposal [P] · 2026-12-21 (SLOGIC request for `runmode window;`, goslogicgo ADR 0001 point 147)

## Context

A slogic program started in an Edge/Chrome application window (`--app=`) should end when the user closes that
window, like a desktop program after its last window is closed. Until now the program learned about the end only
through `<close>` in the app bar (`App.Quit`, ADR 0052) or after instances expired (30 minutes). There was no
channel from the page to the program saying "the page is still here" (ADR 0011: the channel from the program to the
page is pending). The host should not inject its own script into sform pages.

## Decision

1. **`App.LastPageClosed func(owner any)`**, opt-in. Without it pages open nothing, and the stream address does not
   exist (404): a multi-user server application pays nothing. The function is called in a separate goroutine; sform
   ends nothing, the host decides that.
2. **Presence through an open request.** A page with the function gets `data-sf-presence` with the address
   `~presence` (relative to the program root) and opens an `EventSource` there. The program counts open streams by
   owner key. Closing the window breaks the connection at once, so the program knows without polling. Polling every
   few seconds was rejected: Chrome throttles timers in hidden tabs and minimised windows (once a minute), so a
   minimised program would count as closed.
3. **A 5-second delay.** When an owner's counter drops to zero, the program waits 5 s; a new stream in that time
   (reload, moving to a modal window or to another application window, which in sform is a navigation of the same
   tab) cancels the call. The stream starts with `retry: 1000`, so a broken connection (e.g. after the computer
   sleeps, or from the server's `WriteTimeout`) comes back after a second, within the delay. Every 30 s an empty
   comment goes out for intermediaries. There is one call for each drop to zero; after it a new page is counted from
   the start.
4. **One connection per browser.** A browser keeps at most 6 HTTP/1.1 connections to one server; a stream in every
   tab would block the program with several windows. So pages share a Web Locks lock (named with the full stream
   address): only the page that holds it opens the stream, and when it disappears, the next one takes over the lock
   and the stream. Without Web Locks (a page outside a secure context; `localhost` and `127.0.0.1` are secure
   contexts) every page connects.
5. **Pages without the form script** (the "application closed" page, the expiry message) do not count. So after
   `<close>` the program first gets `App.Quit`, and after the delay also `LastPageClosed`.
6. **With no pages since start** there is no call: only a drop to zero counts. A host that wants to end the program
   when the browser never opened measures that itself.

## Consequences

- `Server.Shutdown` waits for open streams; the host gives it a deadline or calls `Server.Close` (field
  description).
- It has not been checked how Edge's "sleeping tabs" and Chrome's memory saver behave with a window hidden for a long
  time: a tab discarded from memory breaks the stream like a closed one. An `--app=` application window is a window,
  not a background tab, so this usually does not apply.
- The stream carries no events today; later it may serve as the channel from the program to the page (ADR 0011
  point 13).
