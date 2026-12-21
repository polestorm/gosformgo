package sform

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Settings keeps what a user has set up in a form: the layout of its grids and, when the user pinned the
// form, the state of its view (ADR 0011, points 15 and 16). A program gives one to App.Settings; without it
// such settings live only as long as the instance of the form.
//
// owner is the key App.Owner returned and form is the name of the form. The data is opaque to the program.
type Settings interface {
	// Load returns what Save stored, or nil when there is nothing.
	Load(owner, form string) ([]byte, error)
	// Save stores the data in place of the previous one; empty data means that the settings are forgotten.
	Save(owner, form string, data []byte) error
}

// FileSettings keeps settings in files under dir: a directory for every owner and a file for every form.
// The directories are created when they are first needed.
func FileSettings(dir string) Settings { return fileSettings(dir) }

type fileSettings string

// Klucz właściciela bywa dowolnym tekstem (adres e-mail, numer), więc nazwą katalogu jest jego skrót.
func (d fileSettings) path(owner, form string) string {
	sum := sha256.Sum256([]byte(owner))
	return filepath.Join(string(d), hex.EncodeToString(sum[:16]), form+".json")
}

func (d fileSettings) Load(owner, form string) ([]byte, error) {
	data, err := os.ReadFile(d.path(owner, form))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func (d fileSettings) Save(owner, form string, data []byte) error {
	path := d.path(owner, form)
	if len(data) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Zapis przez plik tymczasowy: przerwany zapis nie zostawia połowy ustawień.
	tmp, err := os.CreateTemp(filepath.Dir(path), form+".*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// storedSettings to zapis ustawień jednego formularza dla jednego właściciela. Układ (layout) jest
// zapamiętywany zawsze, stan widoku (view) tylko przy włączonej pinezce.
type storedSettings struct {
	Pin      bool                       `json:"pin,omitempty"`
	Layout   map[string]json.RawMessage `json:"layout,omitempty"`
	View     map[string]json.RawMessage `json:"view,omitempty"`
	Spelling map[string]bool            `json:"spelling,omitempty"` // wybór użytkownika, zawsze (spelling.go)
}

// remembers mówi, czy jest co zapamiętać: ustawienia elementów albo wybór sprawdzania pisowni.
func (rt *Runtime) remembers() bool {
	return rt.settable() || rt.settingsStore() != nil && spellingSwitch(rt.form)
}

func (rt *Runtime) settingsStore() Settings {
	if rt.app == nil {
		return nil
	}
	return rt.app.Settings
}

// settable mówi, czy formularz ma pinezkę i ustawienia domyślne: jest magazyn, formularz z nich nie
// zrezygnował i jest w nim element, w którym użytkownik ma co ustawić.
func (rt *Runtime) settable() bool {
	if rt.settingsStore() == nil || rt.form.Root.attrs["pin"].Raw == "false" {
		return false
	}
	for _, n := range rt.form.byKey {
		if e := vocabulary[n.Kind]; e.keep != nil && (e.settable == nil || e.settable(n)) {
			return true
		}
	}
	return false
}

func (rt *Runtime) settingsOwner() string {
	if rt.app != nil && rt.app.SettingsOwner != nil {
		if key := rt.app.SettingsOwner(rt.owner.value); key != "" {
			return key
		}
	}
	if rt.owner.key == "" {
		return "local"
	}
	return rt.owner.key
}

func (rt *Runtime) formName() string { return rt.form.Root.attrs["name"].Raw }

// loadSettings przywraca ustawienia użytkownika po utworzeniu egzemplarza.
func (rt *Runtime) loadSettings() {
	if !rt.remembers() {
		return
	}
	data, err := rt.settingsStore().Load(rt.settingsOwner(), rt.formName())
	var s storedSettings
	if err != nil || len(data) == 0 || json.Unmarshal(data, &s) != nil {
		return
	}
	rt.stored = data
	if spellingSwitch(rt.form) {
		rt.spell = s.Spelling
	}
	if !rt.settable() {
		return
	}
	rt.pin = s.Pin
	for key, n := range rt.form.byKey {
		if e := vocabulary[n.Kind]; e.restore != nil {
			var view json.RawMessage
			if s.Pin {
				view = s.View[key]
			}
			e.restore(rt, n, rt.bound[key], s.Layout[key], view)
		}
	}
}

// saveSettings zapisuje ustawienia, jeśli zdarzenie je zmieniło.
func (rt *Runtime) saveSettings() {
	if !rt.remembers() {
		return
	}
	s := storedSettings{Pin: rt.pin, Layout: map[string]json.RawMessage{}, View: map[string]json.RawMessage{}, Spelling: rt.spell}
	for key, n := range rt.form.byKey {
		if !rt.settable() {
			break
		}
		e := vocabulary[n.Kind]
		if e.keep == nil {
			continue
		}
		layout, view := e.keep(rt, n, rt.bound[key])
		if layout != nil {
			s.Layout[key], _ = json.Marshal(layout)
		}
		if view != nil && rt.pin {
			s.View[key], _ = json.Marshal(view)
		}
	}
	var data []byte
	if s.Pin || len(s.Layout) > 0 || len(s.Spelling) > 0 {
		data, _ = json.Marshal(s)
	}
	if bytes.Equal(data, rt.stored) {
		return
	}
	if rt.settingsStore().Save(rt.settingsOwner(), rt.formName(), data) == nil {
		rt.stored = data
	}
}

// viewEvent obsługuje przyciski nagłówka formularza: pinezkę i ustawienia domyślne. Strona po nich
// rysuje się od nowa, bo przyciski nagłówka nie należą do treści formularza.
func (rt *Runtime) viewEvent(name string) {
	if !rt.settable() {
		return
	}
	switch name {
	case "pin":
		rt.pin = !rt.pin
	case "defaults":
		rt.pin = false
		for key, n := range rt.form.byKey {
			if e := vocabulary[n.Kind]; e.restore != nil {
				e.restore(rt, n, rt.bound[key], nil, nil)
			}
		}
	default:
		return
	}
	rt.st.Lock()
	if rt.nav == "" {
		rt.nav = rt.base + rt.path
	}
	rt.st.Unlock()
}
