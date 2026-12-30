# 0058. Signing in with the program's own window

Date: 2026-12-21. Status: accepted as [P] (SLOGIC request based on Michał's decision for slogic, slogic ADR 0001
point 150: `login [Okno];` in `app.slogic`, the commands `login`/`logout` in the script).

## Context

Until now the owner of windows was given only by `App.Owner`, and a request without an owner went to `App.Login`,
i.e. to an address outside sform. A program that signs a person in with **its own form** (the sign-in window is an
ordinary application form, and the script checks the password) needs:

- instances for a guest (the sign-in window),
- settings that follow the person, not the browser session,
- a guard that, without knowing the sform address layout, says "this window is not allowed, go there",
- a move "close everything and start from the beginning" called from a procedure, after signing in and after
  signing out.

## Decision

1. **[P] The owner is the browser session.** A program with its own sign-in window always answers `ok == true` in
   `App.Owner`: the key is its session (e.g. from a cookie), the value is that session, a guest or a person. The sform
   model does not change: instances belong to the key, so signing out in one browser does not close the windows of
   the same person in another. `App.Login` stays for programs that sign in outside sform.
2. **[P] `App.Guard func(owner any, form string) (instead string)`.** An empty result lets in, a form name leads to it
   instead of the requested one. It is asked when a form is opened from an address (also `/` through the main form)
   and at every request of an open window: the page moves by a redirect, an event gets a move (`go`), and the page's
   resources (stylesheet, script) go without asking. A result equal to the name of the requested form, or unknown, is
   treated as consent, so that a program error does not loop the redirects. The guard does not check windows opened
   by a procedure (`Open`, `ShowModal`): the program decides about them.
3. **[P] `App.SettingsOwner func(owner any) string`.** The settings key (`App.Settings`, the chosen style, the "do not
   ask again" questions) for the owner value; asked at every read and write, so changing a guest into a person works
   at once. An empty result or no function: the key from `App.Owner`, as before.
4. **[P] `Window.Restart()`.** Closes all windows of this window's owner, including it, and leads the browser to the
   start of the application, where `Guard` decides: after signing in the main form, after signing out the sign-in
   window. This one call handles both cases. With `App.QuitCloses` the move goes through `location.replace` like any
   other.
4a. **[P] `Window.Owner()`** gives the value from `App.Owner` for the window's owner, like `Create.Owner` in the
   constructor (nil without owners): a program without a Go struct (`App.AddProgram`) reaches its session through it
   (SLOGIC request).
5. **[P] Session fixation.** The instance identifier is random (96 bits) and answers only to its own owner key, and
   `Restart` closes all instances from before the change. Exchanging the session key at sign-in belongs to the program
   (the cookie is its own); sform does not have to exchange anything itself.
6. The person's name in `<appbar>` is given as before by `App.User(owner)`; after `Restart` the page loads anew, so
   the bar already shows the new name.

## Requirement

APP-018, test `TestSignInWithOwnWindow`.
