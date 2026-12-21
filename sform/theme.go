package sform

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// Style programu (ADR 0052). Wbudowane style żyją w bibliotece (assets/themes.css); program wybiera domyślny
// (App.Theme) i te, które użytkownik może wybrać w <themes> (App.Themes). Wybór użytkownika obowiązuje we wszystkich
// jego oknach: App trzyma go w pamięci, a przy magazynie ustawień także na następne uruchomienia (klucz appSettings).

//go:embed assets/themes.css
var themesCSS string

// builtinThemes: nazwy w kolejności listy; "" to wygląd biblioteki, który idzie za ustawieniem systemu.
var builtinThemes = []string{"", "light", "dark", "coffee", "rainy-day", "storm", "graphite", "laboratory"}

// appSettings to nazwa „formularza” w magazynie ustawień, pod którą leżą ustawienia całej aplikacji.
const appSettings = "~app"

// Themes returns the built-in looks with their captions in the language, in the order of the list a user sees:
// the empty name is the default look of the library, which follows the light or dark setting of the system.
// Any of them can be App.Theme or one of App.Themes.
func Themes(lang string) []Item {
	loc := locale{lang: lang}
	out := make([]Item, 0, len(builtinThemes))
	for _, name := range builtinThemes {
		out = append(out, Item{Value: name, Caption: loc.themeCaption(name)})
	}
	return out
}

// themeCaption: podpis stylu wbudowanego; styl programu (z App.CSS) nazywa się swoją nazwą.
func (l locale) themeCaption(name string) string {
	if !slices.Contains(builtinThemes, name) {
		return name
	}
	if name == "" {
		name = "system"
	}
	return l.msg("theme-" + name)
}

// offeredThemes: style do wyboru; bez App.Themes wszystkie wbudowane. Domyślny jest na liście zawsze.
func (a *App) offeredThemes() []string {
	list := a.Themes
	if len(list) == 0 {
		list = builtinThemes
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
