package sform

import (
	_ "embed"
	"reflect"
	"strings"
)

// Element <menu>: menu okna jak TMainMenu w Delphi (ADR 0037). Stoi na samej górze formularza; w nim
// <submenu> (lista rozwijana, może się zagnieżdżać), <menuitem> (polecenie z onclick, jak TMenuItem bez akcji)
// i <separator>. Pozycja menu działa jak przycisk: to samo zdarzenie click, ta sama dostępność.

//go:embed assets/menu.css
var menuCSS string

//go:embed assets/menu.js
var menuJS string

// MenuItem is the program side of a named <menuitem>: hide or disable it like a button. A disabled item
// is greyed in the menu and its shortcut does nothing.
type MenuItem struct {
	Control
}

func init() {
	register("menu", &element{
		doc: "The menu bar of the window, at the very top of the form.",
		asserts: []AssertInfo{
			{Test: `count(.//@shortcut) = count(distinct-values(.//@shortcut/string()))`, Code: CodeConflict, Message: `a shortcut is used twice in the menu`},
		},
		attrs:    map[string]attrSpec{"caption": textLit},
		children: []string{"submenu", "menuitem"},
		top:      true, leaf: true, container: true,
		check:  checkMenu,
		render: renderMenu, drawText: textMenu,
		css: menuCSS, js: menuJS,
	})
	register("submenu", &element{
		doc: "A list of commands that opens from the menu bar or from another list.",
		docs: map[string]string{
			"caption": "The text of the list in the menu.",
		},
		ownEventsOnly: true,
		attrs:         attrs(stateAttrs, iconAttr, map[string]attrSpec{"caption": required(textRef), "enabled": lock(boolRef)}),
		children:      []string{"submenu", "menuitem", "separator"},
		container:     true,
		goType:        reflect.TypeFor[Panel](),
		bind:          func(field any) *binding { return &binding{ctl: &field.(*Panel).Control} },
	})
	register("menuitem", &element{
		doc: "A command of the menu; it works like a button.",
		docs: map[string]string{
			"caption": "The text of the command.",
		},
		ownEventsOnly: true,
		attrs: attrs(stateAttrs, actionIconAttr, map[string]attrSpec{
			"caption": required(textRef), "enabled": lock(boolRef), "onclick": event, "shortcut": textLit,
		}, confirmAttrs, actionAttr),
		clickable: true,
		check: func(p *parser, n *Node) {
			if s, ok := n.attrs["shortcut"]; ok {
				if why := shortcutProblem(s.Raw); why != "" {
					p.fail(n.Line, CodeBadValue, "shortcut=%q: %s", s.Raw, why)
				}
			}
		},
		goType: reflect.TypeFor[MenuItem](),
		bind:   func(field any) *binding { return &binding{ctl: &field.(*MenuItem).Control} },
	})
	register("separator", &element{attrs: map[string]attrSpec{},
		doc: "A line that divides commands of a menu or tools of a toolbar into groups."})
}

// checkMenu: menu nie jest puste, a skrót nie powtarza się w całym menu.
func checkMenu(p *parser, n *Node) {
	if len(n.Children) == 0 {
		p.fail(n.Line, CodeMissingAttribute, "<menu> needs at least one <submenu> or <menuitem>")
	}
	seen := map[string]bool{}
	var walk func(list []*Node)
	walk = func(list []*Node) {
		for _, ch := range list {
			if s, ok := ch.attrs["shortcut"]; ok {
				if seen[s.Raw] {
					p.fail(ch.Line, CodeConflict, "shortcut=%q is used twice in the menu", s.Raw)
				}
				seen[s.Raw] = true
			}
			walk(ch.Children)
		}
	}
	walk(n.Children)
}

// Skrót zapisuje się jak w Delphi: Ctrl, potem Shift, potem klawisz, np. Ctrl+S, Ctrl+Shift+E, F9, Shift+F2.
// Na Macu strona czyta Ctrl jako Cmd. Alt odpada: na Windows otwiera menu przeglądarki, a Ctrl+Alt (AltGr)
// i Option na Macu piszą polskie litery. Odpadają też skróty, których przeglądarka nie oddaje stronie, i te,
// które przeglądarka czy system zwykle wykonują same; lista jest z wiedzy, a nie z pomiaru, i rośnie z próbami
// na stronie /play/keys demo (ADR 0037).
var reservedShortcuts = map[string]string{
	"Ctrl+N": "a new window", "Ctrl+T": "a new tab", "Ctrl+W": "closing the tab", "Ctrl+Q": "quitting the browser (macOS)",
	"Ctrl+H": "hiding the application (macOS)", "Ctrl+M": "minimising the window (macOS)",
	"Ctrl+Shift+N": "a private window", "Ctrl+Shift+T": "reopening a closed tab", "Ctrl+Shift+W": "closing the window",
	"Ctrl+Shift+Q": "logging out (macOS)", "Ctrl+Shift+I": "developer tools", "Ctrl+Shift+J": "developer tools",
	"Ctrl+Shift+C": "developer tools", "Ctrl+Shift+B": "the bookmarks bar", "Ctrl+Shift+Delete": "clearing browsing data",
	"Ctrl+F4": "closing the tab (Windows)", "F1": "help", "F5": "reloading the page", "Shift+F5": "reloading the page",
	"Ctrl+F5": "reloading the page", "Ctrl+Shift+F5": "reloading the page", "F6": "the address bar",
	"Shift+F6": "the address bar", "F11": "full screen", "F12": "developer tools",
}

// shortcutProblem mówi, co jest nie tak ze skrótem; pusty napis: skrót jest dobry.
func shortcutProblem(s string) string {
	parts := strings.Split(s, "+")
	key, mods := parts[len(parts)-1], parts[:len(parts)-1]
	ctrl, shift := false, false
	for i, m := range mods {
		switch {
		case m == "Ctrl" && i == 0:
			ctrl = true
		case m == "Shift" && !shift:
			shift = true
		case m == "Alt" || m == "Option" || m == "Cmd" || m == "Meta":
			return "Alt, Option and Cmd are not used: Alt opens the browser's menu on Windows, Ctrl+Alt and Option type letters such as ą, and Ctrl means Cmd on macOS"
		default:
			return "expected Ctrl, then Shift, then a key, for example Ctrl+S, Ctrl+Shift+E, F9 or Shift+F2"
		}
	}
	letter := len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z'
	function := len(key) >= 2 && len(key) <= 3 && key[0] == 'F' && strings.Trim(key[1:], "0123456789") == "" && key != "F0" &&
		(len(key) == 2 || key[1] == '1' && key[2] <= '2')
	switch {
	case !letter && !function && key != "Delete" && key != "Insert":
		return "the key is a capital letter A–Z, F1–F12, Delete or Insert"
	case !function && !ctrl:
		return "a letter, Delete or Insert needs Ctrl, or it would only type or edit text"
	}
	if what, ok := reservedShortcuts[s]; ok {
		return "the browser or the system keeps it for " + what
	}
	return ""
}

func renderMenu(r *renderer, n *Node, c ctx) {
	label := r.lit(n, "caption")
	if label == "" {
		label = r.st.loc().msg("menu")
	}
	r.tag("nav", a("class", "sf-menu"), a("data-sf-node", n.Key), a("data-sf-menu", ""), a("aria-label", label))
	r.tag("div", a("class", "sf-menu-bar"), a("role", "menubar"))
	r.menuEntries(n.Children, c, true)
	r.end("div")
	r.end("nav")
}

// menuEntries rysuje pozycje jednego poziomu; top: pasek menu, inaczej lista rozwijana.
func (r *renderer) menuEntries(list []*Node, c ctx, top bool) {
	for _, n := range list {
		visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
		switch n.Kind {
		case "separator":
			r.tag("hr", a("class", "sf-menu-separator"), a("role", "separator"))
		case "submenu":
			r.tag("div", a("class", "sf-menu-group"), a("data-sf-node", n.Key), on("hidden", !visible))
			r.tag("button", a("type", "button"), a("class", "sf-menu-head"), a("role", "menuitem"), a("aria-haspopup", "menu"),
				a("aria-expanded", "false"), a("data-sf-menu-open", ""), a("tabindex", "-1"), on("disabled", !enabled))
			r.icon(r.lit(n, "icon"))
			r.tag("span", a("class", "sf-menu-caption"))
			r.esc(r.text(n, "caption"))
			r.end("span")
			if !top {
				r.b.WriteString(`<span class="sf-menu-more" aria-hidden="true"></span>`)
			}
			r.end("button")
			r.tag("div", a("class", "sf-menu-list"), a("role", "menu"), on("hidden", true))
			r.menuEntries(n.Children, ctx{shown: c.shown && visible && enabled}, false)
			r.end("div")
			r.end("div")
		case "menuitem":
			r.snap.clickable[n.Key] = c.shown && visible && enabled
			keys := r.lit(n, "shortcut")
			r.tag("button", a("type", "button"), a("class", "sf-menu-item"), a("role", "menuitem"), a("id", r.id(n)),
				a("data-sf-node", n.Key), a("data-sf-button", n.Key), opt("data-sf-shortcut", keys), a("tabindex", "-1"),
				opt("aria-keyshortcuts", strings.ReplaceAll(keys, "Ctrl", "Control")), on("disabled", !enabled), on("hidden", !visible))
			r.icon(r.iconOf(n))
			r.tag("span", a("class", "sf-menu-caption"))
			r.esc(r.text(n, "caption"))
			r.end("span")
			if keys != "" {
				r.tag("kbd", a("class", "sf-shortcut"))
				r.esc(keys)
				r.end("kbd")
			}
			r.end("button")
		}
	}
}

// textMenu: pasek menu jako wiersz podpisów pod kreską; listy są zamknięte, jak w oknie przed kliknięciem.
func textMenu(t *texter, n *Node, w int, c textCtx) block {
	var heads []string
	for _, ch := range n.Children {
		if !t.st.boolProp(ch, "visible", true) {
			continue
		}
		head := t.text(ch, "caption")
		if !t.st.boolProp(ch, "enabled", true) {
			head = t.paint(styleMuted, head)
		}
		heads = append(heads, head)
	}
	line := t.cut(strings.Join(heads, "  "), w)
	return block{line, strings.Repeat(t.g.h, w)}
}
