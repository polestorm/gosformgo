package main

import (
	"fmt"
	"strings"

	"github.com/polestorm/gosformgo/sform"
)

// Próba skrótów (ADR 0037): formularz z menu, w którym każda pozycja ma innego kandydata na skrót. Na stronie
// /play/keys naciska się skróty i patrzy w dziennik: skrót, który dotarł, woła procedurę; skrótu zabranego
// przez przeglądarkę albo system w dzienniku nie ma. Kandydatów odsiewa sam parser sform, więc lista zakazanych
// skrótów jest tylko w bibliotece.
var keysForm = func() []byte {
	var letters, shifted, function []string
	for c := 'A'; c <= 'Z'; c++ {
		letters = append(letters, "Ctrl+"+string(c))
		shifted = append(shifted, "Ctrl+Shift+"+string(c))
	}
	for n := 1; n <= 12; n++ {
		function = append(function, fmt.Sprintf("F%d", n), fmt.Sprintf("Shift+F%d", n), fmt.Sprintf("Ctrl+F%d", n))
	}
	function = append(function, "Ctrl+Delete", "Ctrl+Insert", "Ctrl+Shift+Delete")
	var b strings.Builder
	b.WriteString(`<form name="KeysForm" caption="Próba skrótów">` + "\n  <menu>\n")
	for _, group := range []struct {
		caption string
		keys    []string
	}{{"Ctrl + litera", letters}, {"Ctrl + Shift + litera", shifted}, {"Klawisze F", function}} {
		fmt.Fprintf(&b, "    <submenu caption=%q>\n", group.caption)
		for _, keys := range group.keys {
			if accepted(keys) {
				fmt.Fprintf(&b, "      <menuitem caption=%q shortcut=%q onclick=%q/>\n", keys, keys, "Key"+strings.ReplaceAll(keys, "+", ""))
			}
		}
		b.WriteString("    </submenu>\n")
	}
	b.WriteString(`  </menu>
  <note>Naciśnij skrót i spójrz w dziennik pod formularzem: dotarł, jeśli pojawiła się procedura z jego nazwą,
na przykład KeyCtrlS. Na Macu Ctrl z pliku to Cmd. Skrótów, które sform odrzuca (np. Ctrl+W, Ctrl+T, F5),
w menu nie ma. Kursor może stać w polu niżej: skróty mają działać także tam.</note>
  <fields><edit name="Text" label="Pole do pisania"/></fields>
</form>
`)
	return []byte(b.String())
}()

// accepted mówi, czy parser sform przyjmuje skrót.
func accepted(keys string) bool {
	_, err := sform.Parse(strings.NewReader(`<form name="F"><menu><menuitem caption="A" shortcut="` + keys + `"/></menu></form>`))
	return err == nil
}
