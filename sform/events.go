package sform

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Zdarzenia wspólne (ADR 0045): kliknięcie, zatrzymanie myszy, wejście kursora i wyjście, jak OnClick, OnEnter
// i OnExit w Delphi. Element ich nie wymienia: dopisuje je register według rodzaju elementu, więc słownik,
// schemat i opis dla slogic biorą je z jednego miejsca. Strona wysyła takie zdarzenie tylko wtedy, gdy program
// go słucha, bo każde przejście kursora i każde zatrzymanie myszy to wymiana z programem.

// sharedEvents to zdarzenia wspólne w stałej kolejności: atrybut i przyrostek procedury z events="by-name".
var sharedEvents = []struct{ attr, suffix string }{
	{"onclick", "Click"}, {"onenter", "Enter"}, {"onexit", "Exit"}, {"onhover", "Hover"},
}

// focusable: element może dostać kursor (pole, przycisk, siatka, drzewo, kalendarz).
func (e *element) focusable() bool { return e.control || e.clickable || e.event != nil }

// passive: element pokazuje coś, ale kursora nie dostaje (notatka, postęp, historia); ma kliknięcie i najechanie.
func (e *element) passive() bool { return !e.container && !e.focusable() }

// sharedFor podaje zdarzenia wspólne elementu: kontener ma wejście i wyjście, element, który dostaje kursor,
// wszystkie cztery, a element bez kursora kliknięcie i najechanie. Nic nie dostaje element bez nazwy, formularz,
// paski na górze i na dole ani elementy z samymi zdarzeniami własnymi (menu, pasek narzędzi, akcja wiersza).
func sharedFor(e *element) []string {
	if _, named := e.attrs["name"]; !named || e.root || e.top || e.bottom || e.ownEventsOnly {
		return nil
	}
	switch {
	case e.container:
		return []string{"onenter", "onexit"}
	case e.passive():
		return []string{"onclick", "onhover"}
	}
	return []string{"onclick", "onenter", "onexit", "onhover"}
}

// addSharedEvents dopisuje zdarzenia wspólne do atrybutów elementu. Mapa atrybutów bywa wspólna dla kilku
// elementów (stateAttrs), więc element dostaje własną kopię. Zdarzenia elementu z wierszami nie dostają numeru
// wiersza.
func addSharedEvents(e *element) {
	events := sharedFor(e)
	if len(events) == 0 {
		return
	}
	e.attrs = maps.Clone(e.attrs)
	for _, key := range events {
		if _, own := e.attrs[key]; !own {
			e.attrs[key] = event
		}
		if e.rowScope && !slices.Contains(e.plainEvents, key) {
			e.plainEvents = append(e.plainEvents, key)
		}
	}
}

// isShared: atrybut to zdarzenie wspólne.
func isShared(key string) bool {
	return slices.ContainsFunc(sharedEvents, func(s struct{ attr, suffix string }) bool { return s.attr == key })
}

// listens zbiera zdarzenia wspólne, których słucha program: procedury z atrybutów i, przy events="by-name",
// metody {Name}Click, {Name}Enter, {Name}Exit i {Name}Hover, jeśli program je ma. Metoda o takiej nazwie z inną
// sygnaturą jest błędem, jak przy kliknięciu przycisku (ADR 0004 pkt 18). Kliknięcie elementu, który i tak je
// zgłasza (przycisk), zostaje przy swojej dotychczasowej drodze.
func (rt *Runtime) listens(find func(string) reflect.Value) (problems []string) {
	byName := rt.form.Root.attrs["events"].Raw == "by-name"
	for _, n := range rt.form.order {
		spec := vocabulary[n.Kind]
		name, named := n.attrs["name"]
		for _, s := range sharedEvents {
			if !slices.Contains(sharedFor(spec), s.attr) || (s.attr == "onclick" && spec.clickable) {
				continue
			}
			method := ""
			if h, ok := n.attrs[s.attr]; ok {
				method = h.Raw
			} else if byName && named && !inRow(rt.form, n) {
				if m := find(name.Raw + s.suffix); m.IsValid() {
					if m.Type().NumIn() != 0 || m.Type().NumOut() != 0 {
						problems = append(problems, "missing method: func "+name.Raw+s.suffix+"() (events=\"by-name\")")
						continue
					}
					method = name.Raw + s.suffix
				}
			}
			if method == "" {
				continue
			}
			if rt.listen == nil {
				rt.listen = map[string]map[string]string{}
			}
			if rt.listen[n.Key] == nil {
				rt.listen[n.Key] = map[string]string{}
			}
			rt.listen[n.Key][strings.TrimPrefix(s.attr, "on")] = method
		}
	}
	return problems
}

// inRow: element stoi w wierszu (kolumna siatki), gdzie nazwy należą do wiersza.
func inRow(f *Form, n *Node) bool {
	for m := f.parent[n]; m != nil; m = f.parent[m] {
		if vocabulary[m.Kind].rowScope {
			return true
		}
	}
	return false
}

// listenJSON to mapa dla strony: klucz elementu → zdarzenia, których słucha program, w stałej kolejności.
func (rt *Runtime) listenJSON() string {
	if len(rt.listen) == 0 {
		return ""
	}
	out := map[string][]string{}
	for key, evs := range rt.listen {
		out[key] = slices.Sorted(maps.Keys(evs))
	}
	b, _ := json.Marshal(out) // klucze map JSON są sortowane, więc wynik jest stały
	return string(b)
}

// sharedEvent wykonuje zdarzenie wspólne przysłane przez stronę. Wejście, kliknięcie i najechanie wymagają
// elementu widocznego i dostępnego; wyjście przychodzi zawsze, bo użytkownik już wyszedł.
func (rt *Runtime) sharedEvent(kind, key string) {
	method := rt.listen[key][kind]
	n := rt.form.byKey[key]
	if method == "" || n == nil {
		return
	}
	if kind != "exit" && !(rt.onScreen(n) && rt.boolProp(n, "enabled", true)) {
		return
	}
	rt.call(method)
}

// onScreen: element i wszystkie kontenery nad nim są widoczne.
func (rt *Runtime) onScreen(n *Node) bool {
	for m := n; m != nil; m = rt.form.parent[m] {
		if !rt.boolProp(m, "visible", true) {
			return false
		}
	}
	return true
}
