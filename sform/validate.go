package sform

import (
	"fmt"
	"strings"
)

// Sprawdzanie wartości według pliku formularza (ADR 0005 pkt 26, ADR 0019): pola wymagane, granice, długość
// i nazwane formaty. Rozstrzyga program, jednakowo dla pola i dla komórki tabeli; strona niczego nie zgaduje.

// setOwn ustawia komunikat biblioteki albo, pusty, zdejmuje go. Komunikatu programu nie rusza.
func (c *Control) setOwn(msg string) {
	if c.Error == "" || c.Error == c.own {
		c.Error, c.own = msg, msg
	}
}

// problem mówi, dlaczego wartość kontrolki nie pasuje do pliku formularza; pusty tekst znaczy, że pasuje.
func (rt *Runtime) problem(n *Node, b *binding) string {
	spec := vocabulary[n.Kind]
	value, _ := rt.textProp(n, "value")
	empty, need := strings.TrimSpace(value) == "", "required-cell"
	switch {
	case spec.empty != nil:
		empty = spec.empty(b)
	case b.check != nil:
		empty, need = !*b.check, "required-check"
	}
	if spec.need != "" {
		need = spec.need
	}
	switch {
	case empty && n.attrs["required"].Raw == "true":
		return rt.locale().msg(need)
	case !empty && spec.problem != nil:
		return spec.problem(rt, n, value)
	}
	return ""
}

// validate sprawdza kontrolki, które wskaże which. Kontrolka, której użytkownik nie może teraz zmienić, nie
// ma błędu. W trakcie pisania (typing) błąd może zniknąć, ale nowy nie powstaje.
func (rt *Runtime) validate(snap *snapshot, typing string, which func(n *Node, c *Control) bool) (first *Control) {
	for _, n := range rt.form.order {
		b := rt.bound[n.Key]
		if b == nil || !vocabulary[n.Kind].control || !which(n, b.ctl) {
			continue
		}
		msg := ""
		if snap.editable[n.Key] {
			msg = rt.problem(n, b)
		}
		if msg != "" && n.Key == typing && !b.ctl.owns() {
			continue
		}
		b.ctl.setOwn(msg)
		if msg != "" && first == nil {
			first = b.ctl
		}
	}
	return first
}

// owns: kontrolka pokazuje komunikat biblioteki.
func (c *Control) owns() bool { return c.own != "" && c.Error == c.own }

func ownError(_ *Node, c *Control) bool { return c.owns() }

// complete sprawdza formularz (kontrolki, które wskaże which) przed przyciskiem domyślnym albo podpisem. Gdy czegoś brakuje, kursor idzie do pierwszego
// takiego miejsca w kolejności pliku.
func (rt *Runtime) complete(snap *snapshot, which func(n *Node) bool) bool {
	var first *Control
	for _, n := range rt.form.order {
		b := rt.bound[n.Key]
		if b == nil || !which(n) {
			continue
		}
		bad := rt.validate(snap, "", func(m *Node, _ *Control) bool { return m == n })
		if whole := vocabulary[n.Kind].complete; bad == nil && whole != nil && snap.clickable[n.Key] && !whole(rt, n, b) {
			bad = b.ctl
		}
		if first == nil {
			first = bad
		}
	}
	if first != nil {
		first.SetFocus()
	}
	return first == nil
}

// limits porównuje wartość z min i max; less porównuje zapis wartości z zapisem granicy.
func (rt *Runtime) limits(n *Node, value, low, high string, less func(a, b string) bool, show func(string) string) string {
	if lim, ok := rt.textProp(n, "min"); ok && lim != "" && less(value, lim) {
		return fmt.Sprintf(rt.locale().msg(low), show(lim))
	}
	if lim, ok := rt.textProp(n, "max"); ok && lim != "" && less(lim, value) {
		return fmt.Sprintf(rt.locale().msg(high), show(lim))
	}
	return ""
}
