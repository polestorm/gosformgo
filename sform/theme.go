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
	Theme *string `json:"theme,omitempty"`
}

// themeOf: styl właściciela; bez jego wyboru domyślny.
func (a *App) themeOf(owner string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if t, ok := a.chosen[owner]; ok {
		return t
	}
	theme := a.Theme
	if a.Settings != nil {
		var s storedApp
		if data, err := a.Settings.Load(owner, appSettings); err == nil && json.Unmarshal(data, &s) == nil &&
			s.Theme != nil && slices.Contains(a.offeredThemes(), *s.Theme) {
			theme = *s.Theme
		}
	}
	if a.chosen == nil {
		a.chosen = map[string]string{}
	}
	a.chosen[owner] = theme
	return theme
}

// chooseTheme zapisuje wybór użytkownika; strona przełączyła się już sama.
func (a *App) chooseTheme(owner, theme string) {
	if !slices.Contains(a.offeredThemes(), theme) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.chosen == nil {
		a.chosen = map[string]string{}
	}
	a.chosen[owner] = theme
	if a.Settings != nil {
		data, _ := json.Marshal(storedApp{Theme: &theme})
		a.Settings.Save(owner, appSettings, data)
	}
}
