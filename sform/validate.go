package sform

import (
	"fmt"
	"strings"
)

// Checking values by the form file (ADR 0005 point 26, ADR 0019): required fields, bounds, length and named
// formats. The program decides, the same way for a field and for a grid cell; the page guesses nothing.

// setOwn sets the library's message or, when empty, removes it. It does not touch the program's message.
func (c *Control) setOwn(msg string) {
	if c.Error == "" || c.Error == c.own {
		c.Error, c.own = msg, msg
	}
}

// problem says why the control's value does not fit the form file; an empty text means that it fits.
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

// validate checks the controls which points to. A control the user cannot change now has no error. While the user
// types (typing) an error may disappear, but no new one appears.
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

// owns: the control shows the library's message.
func (c *Control) owns() bool { return c.own != "" && c.Error == c.own }

func ownError(_ *Node, c *Control) bool { return c.owns() }

// complete checks the form (the controls which points to) before the default button or a signature. When
// something is missing, the cursor goes to the first such place in the file's order.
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

// limits compares the value with min and max; less compares the notation of the value with the notation of the
// bound.
func (rt *Runtime) limits(n *Node, value, low, high string, less func(a, b string) bool, show func(string) string) string {
	if lim, ok := rt.textProp(n, "min"); ok && lim != "" && less(value, lim) {
		return fmt.Sprintf(rt.locale().msg(low), show(lim))
	}
	if lim, ok := rt.textProp(n, "max"); ok && lim != "" && less(lim, value) {
		return fmt.Sprintf(rt.locale().msg(high), show(lim))
	}
	return ""
}
