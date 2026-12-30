package sform

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// The program's styles (ADR 0052, 0066). The core has the basic look (assets/themes.css: system, light, dark); the
// program adds named styles through App.Styles (style.go). The program chooses the default one (App.Theme) and the
// ones the user may choose in <themes> (App.Themes). The user's choice applies in all of their windows: App keeps it
// in memory, and with a settings store also for the next runs (key appSettings).

//go:embed assets/themes.css
var themesCSS string

// builtinThemes: names in the order of the list; "" is the library's look, which follows the system setting.
var builtinThemes = []string{"", "light", "dark"}

// appSettings is the name of the „formularz” ("form") in the settings store under which the settings of the whole
// application lie.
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

// themeCaption: the caption of a built-in look or of a program style; a style outside both (from App.CSS alone) is
// called by its name.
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

// offeredThemes: the styles to choose from; without App.Themes the built-in ones and all from App.Styles. The
// default one is always on the list.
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
	Skipped []string `json:"skipped,omitempty"` // questions the owner agreed to permanently (confirm.go)
}

// appOf: the owner's application settings, loaded from the store at first use; without a store they live as long
// as the program. Call under a.mu.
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

// keepApp saves the owner's application settings in the store, if the program has one. Call under a.mu.
func (a *App) keepApp(owner string, s *storedApp) {
	if a.Settings != nil {
		data, _ := json.Marshal(s)
		a.Settings.Save(owner, appSettings, data)
	}
}

// themeOf: the owner's style; without their choice (or when the chosen one is no longer on the list) the default.
func (a *App) themeOf(owner string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s := a.appOf(owner); s.Theme != nil && slices.Contains(a.offeredThemes(), *s.Theme) {
		return *s.Theme
	}
	return a.Theme
}

// chooseTheme remembers the owner's choice; a style outside the list changes nothing.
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
