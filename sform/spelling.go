package sform

import "strconv"

// Sprawdzanie pisowni (ADR 0033) robi przeglądarka, słownikiem języka strony. Formularz mówi, czy jest włączone
// (spelling) i czy użytkownik może je przełączać (spellingswitch); pole może się z niego wyłączyć (spelling="false"),
// a pole z formatem, hasło i wyszukiwanie nie są sprawdzane nigdy. Wybór użytkownika pamięta egzemplarz, a przy
// magazynie ustawień także następne otwarcia. Klucz "" to cały formularz, klucz kontrolki to jedno pole z paskiem.

// spellingSwitch mówi, czy użytkownik dostaje przełącznik.
func spellingSwitch(f *Form) bool { return f.Root.attrs["spellingswitch"].Raw == "true" }

func (rt *Runtime) spelling(key string) (on, set bool) {
	on, set = rt.spell[key]
	return on, set
}

func (staticState) spelling(string) (on, set bool) { return false, false }

// formSpelling to stan całego formularza: wybór użytkownika albo atrybut.
func formSpelling(st state, root *Node) bool {
	if on, set := st.spelling(""); set {
		return on
	}
	return root.attrs["spelling"].Raw == "true"
}

// fieldSpelling to atrybut spellcheck pola z tekstem; pusty, gdy pole dziedziczy stan formularza.
func fieldSpelling(st state, n *Node) string {
	if format := n.attrs["format"].Raw; format != "" && format != "markdown" || n.attrs["secret"].Raw == "true" || n.attrs["spelling"].Raw == "false" {
		return "false"
	}
	if on, set := st.spelling(n.Key); set {
		return strconv.FormatBool(on)
	}
	return ""
}

// spellingEvent zapisuje wybór użytkownika. Strona przełącza się sama, od razu; program niczego nie rysuje.
func (rt *Runtime) spellingEvent(key, arg string) {
	on, err := strconv.ParseBool(arg)
	if err != nil || !spellingSwitch(rt.form) {
		return
	}
	if key != "" {
		n := rt.form.byKey[key]
		if n == nil || !isMarkdown(n) || fieldSpelling(staticState{}, n) == "false" {
			return
		}
	}
	if rt.spell == nil {
		rt.spell = map[string]bool{}
	}
	rt.spell[key] = on
}
