package sform

import (
	_ "embed"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// Ikony (ADR 0018): plik formularza podaje znaczenie z zamkniętej listy, a rysunek należy do silnika
// i programu. Lista i rysunki są w assets/icons.txt, po jednym znaczeniu w wierszu.

//go:embed assets/icons.txt
var iconsText string

// icons to rysunki według znaczeń: treść elementu svg w polu 24 na 24.
var icons = func() map[string]string {
	out := map[string]string{}
	for line := range strings.Lines(iconsText) {
		if meaning, rest, ok := strings.Cut(strings.TrimSpace(line), " "); ok && meaning != "#" {
			_, out[meaning], _ = strings.Cut(rest, " ")
		}
	}
	return out
}()

// iconAttr to atrybut icon elementu, który pokazuje ikonę obok swojego podpisu.
var iconAttr = map[string]attrSpec{"icon": enum(IconNames()...)}

// actionIconAttr to atrybut icon przycisku i pozycji menu: obok znaczeń także none, bo przycisk czynności
// standardowej dostaje ikonę sam (actionIcons), a autor może ją zdjąć.
var actionIconAttr = map[string]attrSpec{"icon": enum(append(IconNames(), noIcon)...)}

const noIcon = "none"

// actionIcons: ikona, którą przycisk, pozycja menu i przycisk paska narzędzi z czynnością standardową (type,
// ADR 0041) mają bez atrybutu icon (ADR 0041 pkt 7).
var actionIcons = map[string]string{
	"save": "save", "delete": "delete", "new": "add", "cancel": "cancel",
	"first": "first", "prior": "left", "next": "right", "last": "last", askAgainAction: "refresh",
}

// buttonIconer: formularz biblioteki, który sam wybiera ikony swoich przycisków (okno pytania: według roli
// odpowiedzi). Metoda nieeksportowana, więc program jej nie poda.
type buttonIconer interface{ buttonIcon(name string) string }

// iconOf to ikona klikanego elementu: z atrybutu icon, od formularza biblioteki, z czynności standardowej albo
// z roli przycisku anulowania (cancel="true"); pusta przy icon="none".
func (r *renderer) iconOf(n *Node) string {
	icon := r.lit(n, "icon")
	if icon == "" {
		if rt, ok := r.st.(*Runtime); ok && rt.value.IsValid() && rt.value.CanInterface() {
			if f, ok := rt.value.Interface().(buttonIconer); ok {
				icon = f.buttonIcon(n.attrs["name"].Raw)
			}
		}
	}
	if icon == "" {
		icon = actionIcons[r.lit(n, "type")]
	}
	if icon == "" && r.lit(n, "cancel") == "true" {
		icon = "cancel" // przycisk pod Esc ma rolę anulowania, jak w oknie pytania (ADR 0041 pkt 9)
	}
	if icon == noIcon {
		return ""
	}
	return icon
}

// IconNames returns the meanings an icon attribute may name, in alphabetical order.
func IconNames() []string { return slices.Sorted(maps.Keys(icons)) }

// icon rysuje ikonę o podanym znaczeniu. Nie ma nazwy dla czytnika ekranu, bo zawsze stoi przy tekście albo
// w przycisku, który ma własną.
func (r *renderer) icon(meaning string) {
	if meaning == "" {
		return
	}
	drawing := icons[meaning]
	if rt, ok := r.st.(*Runtime); ok && rt.Icons[meaning] != "" {
		drawing = rt.Icons[meaning]
	}
	r.b.WriteString(`<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">` + drawing + `</svg>`)
}

// serveIcon oddaje rysunek znaczenia jako plik SVG (icon/info.svg) dla arkusza, który bierze go przez url():
// strona nie wpuszcza obrazów data: (Content-Security-Policy default-src 'self'). Kolor daje arkusz (maska).
func (rt *Runtime) serveIcon(w http.ResponseWriter, r *http.Request) {
	meaning, ok := strings.CutSuffix(r.PathValue("file"), ".svg")
	drawing := icons[meaning]
	if rt.Icons[meaning] != "" {
		drawing = rt.Icons[meaning]
	}
	if !ok || drawing == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="black" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`+drawing+`</svg>`)
}
