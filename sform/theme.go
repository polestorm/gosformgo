package sform

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// Style programu (ADR 0052, 0066). Rdzeń ma wygląd podstawowy (assets/themes.css: systemowy, jasny, ciemny); style
// nazwane dokłada program przez App.Styles (style.go). Program wybiera domyślny (App.Theme) i te, które użytkownik
// może wybrać w <themes> (App.Themes). Wybór użytkownika obowiązuje we wszystkich
// jego oknach: App trzyma go w pamięci, a przy magazynie ustawień także na następne uruchomienia (klucz appSettings).

//go:embed assets/themes.css
var themesCSS string

// builtinThemes: nazwy w kolejności listy; "" to wygląd biblioteki, który idzie za ustawieniem systemu.
var builtinThemes = []string{"", "light", "dark"}

// appSettings to nazwa „formularza” w magazynie ustawień, pod którą leżą ustawienia całej aplikacji.
const appSettings = "~app"

// Themes returns the looks with their captions in the language, in the order of the list a user sees: first the
// built-in ones of the library (the empty name follows the light or dark setting of the system, then "light" and
// "dark"), then the given styles. Any of them can be App.Theme or one of App.Themes.
func Themes(lang string, styles ...Style) []Item {
	loc := locale{lang: lang}
	names := append(slices.Clone(builtinThemes), styleNames(styles)...)
	out := make([]Item, 0, len(names))
	for _, name := range names {
		out = append(out, Item{Value: name, Caption: loc.themeCaption(styles, name)})
	}
	return out
}

// themeCaption: podpis wyglądu wbudowanego albo stylu programu; styl spoza obu (z samego App.CSS) nazywa się
// swoją nazwą.
func (l locale) themeCaption(styles []Style, name string) string {
	for _, s := range styles {
		if s.Name == name {
			return s.caption(l.lang)
		}
	}
	if !slices.Contains(builtinThemes, name) {
		return name
	}
	if name == "" {
		name = "system"
	}
	return l.msg("theme-" + name)
}

// offeredThemes: style do wyboru; bez App.Themes wbudowane i wszystkie z App.Styles. Domyślny jest na liście zawsze.
func (a *App) offeredThemes() []string {
	list := a.Themes
	if len(list) == 0 {
		list = append(slices.Clone(builtinThemes), styleNames(a.Styles)...)
	}
	if !slices.Contains(list, a.Theme) {
		list = append([]string{a.Theme}, list...)
	}
	return list
}

type storedApp struct {
	Theme   *string  `json:"theme,omitempty"`
	Skipped []string `json:"skipped,omitempty"` // pytania, na które właściciel zgodził się na stałe (confirm.go)
}

// appOf: ustawienia aplikacji właściciela, wczytane z magazynu przy pierwszym użyciu; bez magazynu żyją tyle co
// program. Wołać pod a.mu.
func (a *App) appOf(owner string) *storedApp {
	if s, ok := a.stored[owner]; ok {
		return s
	}
	s := &storedApp{}
	if a.Settings != nil {
		if data, err := a.Settings.Load(owner, appSettings); err == nil && json.Unmarshal(data, s) != nil {
			s = &storedApp{}
		}
	}
	if a.stored == nil {
		a.stored = map[string]*storedApp{}
	}
	a.stored[owner] = s
	return s
}

// keepApp zapisuje ustawienia aplikacji właściciela w magazynie, jeśli program go ma. Wołać pod a.mu.
func (a *App) keepApp(owner string, s *storedApp) {
	if a.Settings != nil {
		data, _ := json.Marshal(s)
		a.Settings.Save(owner, appSettings, data)
	}
}

// themeOf: styl właściciela; bez jego wyboru (albo gdy wybranego nie ma już na liście) domyślny.
func (a *App) themeOf(owner string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s := a.appOf(owner); s.Theme != nil && slices.Contains(a.offeredThemes(), *s.Theme) {
		return *s.Theme
	}
	return a.Theme
}

// chooseTheme zapamiętuje wybór właściciela; styl spoza listy nic nie zmienia.
func (a *App) chooseTheme(owner, theme string) {
	if !slices.Contains(a.offeredThemes(), theme) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.appOf(owner)
	s.Theme = &theme
	a.keepApp(owner, s)
}
