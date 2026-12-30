package main

import (
	"fmt"
	"strings"

	"github.com/polestorm/gosformgo/sform"
)

// Shortcut trial (ADR 0037): a form with a menu in which each item has a different shortcut candidate. On the page
// /play/keys you press the shortcuts and watch the log: a shortcut that arrived calls the procedure; a shortcut taken
// by the browser or the system is missing from the log. The sform parser itself filters the candidates, so the list
// of forbidden shortcuts is only in the library.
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
  <edit name="Text" caption="Pole do pisania"/>
</form>
`)
	return []byte(b.String())
}()

// accepted tells whether the sform parser accepts the shortcut.
func accepted(keys string) bool {
	_, err := sform.Parse(strings.NewReader(`<form name="F"><menu><menuitem caption="A" shortcut="` + keys + `"/></menu></form>`))
	return err == nil
}
