package sform

import (
	"cmp"
	_ "embed"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
)

// Element <appbar>: the app bar at the very top of the window (ADR 0052). On the left the name and version of the
// application, given by the program (App.Name, App.Version) and by the build (commit); on the right the elements
// written by the author, in the author's order: <user/> (the signed-in person, App.User), <themes/> (style choice)
// and <close/> (closing the application). The file shows nothing by itself: content and behaviour come from the
// library together with the program, so all applications look the same.

//go:embed assets/appbar.css
var appbarCSS string

//go:embed assets/appbar.js
var appbarJS string

func init() {
	register("appbar", &element{
		category: "window",
		doc:      "The application bar at the top of the window: the name and version of the application on the left, the elements written inside it on the right. The library draws it the same way in every application.",
		attrs:    map[string]attrSpec{},
		children: []string{"user", "themes", "close"},
		top:      true, masthead: true, leaf: true, container: true,
		check: func(p *parser, n *Node) {
			seen := map[string]bool{}
			for _, ch := range n.Children {
				if seen[ch.Kind] {
					p.fail(ch.Line, CodeMisplacedElement, "<%s> can appear only once in <appbar>", ch.Kind)
				}
				seen[ch.Kind] = true
			}
		},
		render: renderAppbar, drawText: textAppbar, css: appbarCSS, js: appbarJS,
	})
	register("user", &element{attrs: map[string]attrSpec{},
		doc: "The person signed in to the application, as the program gives it."})
	register("themes", &element{attrs: map[string]attrSpec{},
		doc: "The choice of the style of the application; the user's choice is kept in the application settings."})
	register("close", &element{attrs: confirmAttrs, // confirmation question before closing as on a button (ADR 0052 point 9)
		doc:  "The button that closes the application.",
		docs: map[string]string{"confirm": "A question the user must accept before the application closes. The default answer is no."}})
}

// buildCommit: short commit (4 characters) the program was built from, with a plus for changes outside the
// commit. go run does not record it, so then it is empty.
var buildCommit = sync.OnceValue(func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	var rev, dirty string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "+"
			}
		}
	}
	if len(rev) > 4 {
		rev = rev[:4]
	}
	if rev == "" {
		return ""
	}
	return rev + dirty
})

// BuildCommit returns what the app bar shows after the version: the first four characters of the commit the
// program was built from, in brackets, with "+" when the tree had changes outside it, such as "[af35+]". It is
// empty when the build recorded no commit, as with go run.
func BuildCommit() string { return versionText("", buildCommit()) }

// appIdentity: name and version to show; without a program (preview) the word „Aplikacja” ("Application").
func appIdentity(st state) (name, version string) {
	rt, ok := st.(*Runtime)
	if !ok || rt.app == nil {
		return st.loc().msg("app-name"), ""
	}
	name = rt.app.Name
	if name == "" {
		name = st.loc().msg("app-name")
	}
	return name, versionText(rt.app.Version, buildCommit())
}

// versionText: version and short commit in brackets, e.g. "1.0 [af35]" (Michał, 2026-12-20, via SLOGIC).
func versionText(version, commit string) string {
	if commit != "" {
		commit = "[" + commit + "]"
	}
	return strings.TrimSpace(version + " " + commit)
}

// appUser: the signed-in person according to App.User; empty when the program does not give one.
func appUser(st state) string {
	rt, ok := st.(*Runtime)
	if !ok || rt.app == nil || rt.app.User == nil {
		return ""
	}
	return rt.app.User(rt.owner.value)
}

// appTheme: styles to choose from and the current one; without a program the built-in ones and the default look.
func appTheme(st state) (list []string, current string) {
	rt, ok := st.(*Runtime)
	if !ok || rt.app == nil {
		var styles []Style
		if ok {
			styles = rt.Styles
		}
		return append(slices.Clone(builtinThemes), styleNames(styles)...), ""
	}
	return rt.app.offeredThemes(), rt.app.themeOf(rt.settingsOwner())
}

// stylesOf: styles of the window's program; without a window (the file alone) none.
func stylesOf(st state) []Style {
	if rt, ok := st.(*Runtime); ok {
		return rt.Styles
	}
	return nil
}

func renderAppbar(r *renderer, n *Node, c ctx) {
	name, version := appIdentity(r.st)
	r.tag("header", a("class", "sf-appbar"), a("data-sf-node", n.Key))
	r.tag("span", a("class", "sf-appbar-name"))
	r.esc(name)
	r.end("span")
	if version != "" {
		r.tag("span", a("class", "sf-appbar-version"))
		r.esc(version)
		r.end("span")
	}
	r.tag("span", a("class", "sf-appbar-tools"))
	for _, ch := range n.Children {
		switch ch.Kind {
		case "user":
			if u := appUser(r.st); u != "" {
				r.tag("span", a("class", "sf-appbar-user"), a("data-sf-node", ch.Key))
				r.icon("person")
				r.esc(u)
				r.end("span")
			}
		case "themes":
			list, current := appTheme(r.st)
			label := r.message("theme")
			r.tag("select", a("class", "sf-appbar-themes"), a("data-sf-theme-choice", ""), a("aria-label", label),
				a("title", label), a("data-sf-node", ch.Key))
			for _, t := range list {
				r.tag("option", a("value", t), on("selected", t == current))
				r.esc(r.st.loc().themeCaption(stylesOf(r.st), t))
				r.end("option")
			}
			r.end("select")
		case "close":
			label := r.message("quit")
			r.tag("button", a("type", "button"), a("class", "sf-appbar-close"), a("data-sf-quit", ""),
				a("title", label), a("aria-label", label), a("data-sf-node", ch.Key))
			r.icon("close")
			r.end("button")
		}
	}
	r.end("span")
	r.end("header")
}

// textAppbar: name and version on the left, on the right the person, style and close button, in one line with a
// rule below.
func textAppbar(t *texter, n *Node, w int, c textCtx) block {
	name, version := appIdentity(t.st)
	left := name
	if version != "" {
		left += " " + version
	}
	var right []string
	for _, ch := range n.Children {
		switch ch.Kind {
		case "user":
			if u := appUser(t.st); u != "" {
				right = append(right, u)
			}
		case "themes":
			_, current := appTheme(t.st)
			right = append(right, t.msg("theme")+": "+t.st.loc().themeCaption(stylesOf(t.st), current))
		case "close":
			right = append(right, t.g.button+t.msg("quit")+t.g.buttonEnd)
		}
	}
	line := left
	if r := strings.Join(right, "  "); r != "" {
		if gap := w - cells(left) - cells(r); gap >= 2 {
			line = left + strings.Repeat(" ", gap) + r
		} else {
			line = left + "  " + r
		}
	}
	return block{t.cut(line, w), strings.Repeat(t.g.h, w)}
}

// quitEvent: <close> from the app bar. With confirm it asks first (ADR 0052 point 9); consent closes the
// application still in the answer event, so the answer goes to the page of the confirmation window, and the page
// that asked does not load any more. The question with confirmskip is one for the whole application, not for each
// form with a bar.
func (rt *Runtime) quitEvent() {
	if rt.app == nil {
		return
	}
	for _, n := range rt.form.order {
		if _, ok := n.attrs["confirm"]; ok && n.Kind == "close" {
			q, skip := rt.question(n, "confirm")
			if skip != "" {
				skip = "~appbar" + strings.TrimPrefix(skip, rt.formName()) // instead of the form name (that one does not start with ~)
			}
			if !rt.askThen(q, skip, rt.quit) {
				return // refusal or consent handled in the confirmation window
			}
		}
	}
	rt.quit(rt)
}

// quit closes all the user's windows and calls App.Quit; page (the page that gets the answer) goes to the
// "application closed" page or, with App.QuitCloses, closes the window.
func (rt *Runtime) quit(page *Runtime) {
	a := rt.app
	a.CloseOwner(rt.owner.key)
	if a.Quit != nil {
		go a.Quit(rt.owner.value) // after the answer: the program may e.g. stop the server
	}
	to := "../../" + closedPath
	if page.id == "" {
		to = "../" + closedPath
	}
	var bye *closeNotice
	if a.QuitCloses {
		to, bye = "", &closeNotice{Title: cmp.Or(a.Name, a.locale().msg("app-name")), Text: a.locale().msg("app-closed-window")}
	}
	page.st.Lock()
	page.nav, page.bye = to, bye
	page.st.Unlock()
}

// closedPath is the address of the page after the application is closed, relative to the program root.
const closedPath = "~closed/"

// serveClosed: the page after the application is closed, with a button that opens it again.
func (a *App) serveClosed(w http.ResponseWriter, rest string) {
	if rest == "sform.css" {
		serveStylesheet(w, a.Styles, a)
		return
	}
	title := a.Name
	if title == "" {
		title = a.locale().msg("app-name")
	}
	a.messagePage(w, "../", http.StatusOK, title, a.locale().msg("app-closed"))
}
