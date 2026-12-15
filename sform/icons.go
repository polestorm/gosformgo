package sform

import (
	_ "embed"
	"maps"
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
