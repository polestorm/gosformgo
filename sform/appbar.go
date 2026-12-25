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

// Element <appbar>: pasek aplikacji na samej górze okna (ADR 0052). Po lewej nazwa i wersja aplikacji, które daje
// program (App.Name, App.Version) i kompilacja (commit); po prawej elementy wpisane przez autora, w jego kolejności:
// <user/> (zalogowana osoba, App.User), <themes/> (wybór stylu) i <close/> (zamknięcie aplikacji). Plik niczego
// nie pokazuje sam: treść i działanie daje biblioteka razem z programem, więc wszystkie aplikacje wyglądają tak samo.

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
	register("close", &element{attrs: confirmAttrs, // pytanie przed zamknięciem jak na przycisku (ADR 0052 pkt 9)
		doc:  "The button that closes the application.",
		docs: map[string]string{"confirm": "A question the user must accept before the application closes. The default answer is no."}})
}

// buildCommit: skrót commitu (4 znaki), z którego zbudowano program, z plusem przy zmianach poza commitem. go run
// go nie zapisuje, więc wtedy jest pusty.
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

// appIdentity: nazwa i wersja do pokazania; bez programu (podgląd) słowo „Aplikacja”.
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

// versionText: wersja i skrót commitu w nawiasie, np. „1.0 [af35]” (Michał, 2026-12-20, przez SLOGIC).
func versionText(version, commit string) string {
	if commit != "" {
		commit = "[" + commit + "]"
	}
	return strings.TrimSpace(version + " " + commit)
}

// appUser: zalogowana osoba według App.User; pusta, gdy program jej nie podaje.
func appUser(st state) string {
	rt, ok := st.(*Runtime)
	if !ok || rt.app == nil || rt.app.User == nil {
		return ""
	}
	return rt.app.User(rt.owner.value)
}

// appTheme: style do wyboru i bieżący; bez programu wbudowane i wygląd domyślny.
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

// stylesOf: style programu okna; bez okna (sam plik) żadnych.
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

// textAppbar: nazwa i wersja po lewej, po prawej osoba, styl i przycisk zamknięcia, w jednym wierszu z kreską pod.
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

// quitEvent: <close> z paska aplikacji. Z confirm najpierw pyta (ADR 0052 pkt 9); zgoda zamyka aplikację jeszcze
// w zdarzeniu odpowiedzi, więc odpowiedź dostaje strona okna pytania, a ta, która pytała, już się nie ładuje.
// Pytanie z confirmskip jest jedno dla całej aplikacji, nie dla każdego formularza z paskiem.
func (rt *Runtime) quitEvent() {
	if rt.app == nil {
		return
	}
	for _, n := range rt.form.order {
		if _, ok := n.attrs["confirm"]; ok && n.Kind == "close" {
			q, skip := rt.question(n, "confirm")
			if skip != "" {
				skip = "~appbar" + strings.TrimPrefix(skip, rt.formName()) // zamiast nazwy formularza (ta nie zaczyna się od ~)
			}
			if !rt.askThen(q, skip, rt.quit) {
				return // odmowa albo zgoda obsłużona w oknie pytania
			}
		}
	}
	rt.quit(rt)
}

// quit zamyka wszystkie okna użytkownika i woła App.Quit; page (strona, która dostanie odpowiedź) przechodzi na
// stronę „aplikacja zamknięta” albo, z App.QuitCloses, zamyka okno.
func (rt *Runtime) quit(page *Runtime) {
	a := rt.app
	a.CloseOwner(rt.owner.key)
	if a.Quit != nil {
		go a.Quit(rt.owner.value) // po odpowiedzi: program może np. zatrzymać serwer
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

// closedPath to adres strony po zamknięciu aplikacji, względem korzenia programu.
const closedPath = "~closed/"

// serveClosed: strona po zamknięciu aplikacji, z przyciskiem, który otwiera ją od nowa.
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
