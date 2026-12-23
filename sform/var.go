package sform

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Jedna reguła dla atrybutów (ADR 0043): atrybut zapisany w pliku jest stały, chyba że plik wymieni go w var
// (na elemencie albo na kontenerze nad nim) albo poda w klamrach. Stałe zawsze są tylko name, type i multiple
// (tożsamość i typ pola programu). Wartość ustawiona przez program żyje w egzemplarzu okna: Runtime ma własną
// kopię drzewa formularza, gdy formularz cokolwiek zmienia.

// fixedAttrs nie zmieniają się nigdy: nazwa to tożsamość, a od type i multiple zależy typ pola w programie.
var fixedAttrs = map[string]bool{"name": true, "type": true, "multiple": true, "var": true}

// valueKinds to rodzaje atrybutów, które przyjmują klamrę: wartość, nie nazwa pola, źródła ani procedury.
var valueKinds = map[kind]bool{kindText: true, kindBool: true, kindInt: true, kindNumber: true, kindDate: true, kindEnum: true}

// braceable: czy atrybut przyjmuje wartość od programu w klamrach.
func braceable(key string, as attrSpec) bool {
	return as.ref || (!fixedAttrs[key] && valueKinds[as.kind])
}

// attrDefault to wartość atrybutu, którego plik nie podaje; pusta znaczy „zachowanie wbudowane elementu”.
func attrDefault(key string, as attrSpec) string {
	if as.kind != kindBool {
		return ""
	}
	if key == "visible" || key == "enabled" {
		return "true"
	}
	return "false"
}

// specsOf to wszystkie atrybuty, które element danego rodzaju może mieć (z wariantami zależnymi od innego).
func specsOf(kind string) map[string]attrSpec {
	specs, _ := variants(vocabulary[kind])
	return specs
}

// readVar czyta listę var elementu; nazwy sprawdza checkVars, gdy znane są elementy w środku.
func (p *parser) readVar(n *Node, raw string) {
	names := strings.Fields(raw)
	if len(names) == 0 {
		p.fail(n.Line, CodeBadValue, `var=%q: expected attribute names separated by spaces, or "all"`, raw)
		return
	}
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			p.fail(n.Line, CodeConflict, "var repeats %q", name)
			continue
		}
		seen[name] = true
		if name == "all" && len(names) > 1 {
			p.fail(n.Line, CodeConflict, `var="all" stands alone: it already covers every attribute`)
		}
		if fixedAttrs[name] {
			p.fail(n.Line, CodeConflict, "%s cannot be in var: %s never changes while the form is open (%s)", name, name, fixedWhy(name))
		}
	}
	n.vars = names
}

func fixedWhy(name string) string {
	if name == "name" {
		return "it is the control's identity"
	}
	return "the program's field has a fixed type"
}

// checkVars sprawdza, że każda nazwa z var jest atrybutem elementu albo choć jednego elementu w środku.
func (p *parser) checkVars(n *Node) (inside map[string]bool) {
	inside = map[string]bool{}
	for key := range specsOf(n.Kind) {
		inside[key] = true
	}
	if vocabulary[n.Kind].container {
		for key := range inheritable() {
			inside[key] = true
		}
	}
	for _, ch := range n.Children {
		maps.Copy(inside, p.checkVars(ch))
	}
	for _, name := range n.vars {
		if name == "all" || fixedAttrs[name] || inside[name] {
			continue
		}
		if len(n.Children) == 0 {
			p.fail(n.Line, CodeUnknownAttribute, "<%s> has no attribute %q to make variable", n.Kind, name)
		} else {
			p.fail(n.Line, CodeUnknownAttribute, "nothing in <%s> has an attribute %q to make variable", n.Kind, name)
		}
	}
	return inside
}

// Variable reports whether the program may change the attribute of the element while the form is open:
// the attribute is named in var on the element or on a container above it, or its value is a name in braces.
func (f *Form) Variable(n *Node, attr string) bool {
	if fixedAttrs[attr] {
		return false
	}
	if v, ok := n.attrs[attr]; ok && v.Ref {
		return true
	}
	for m := n; m != nil; m = f.parent[m] {
		for _, name := range m.vars {
			if name == attr || name == "all" {
				return true
			}
		}
	}
	return false
}

// variableAttrs to zmienne atrybuty elementu: wymienione w var (jego albo kontenerów) i podane w klamrach.
func (f *Form) variableAttrs(n *Node) []string {
	var out []string
	for key, as := range specsOf(n.Kind) {
		if !fixedAttrs[key] && (valueKinds[as.kind] || as.kind == kindName || as.kind == kindEvent || as.kind == kindSource) && f.Variable(n, key) {
			out = append(out, key)
		}
	}
	if vocabulary[n.Kind].container {
		for key := range inheritable() {
			if !slices.Contains(out, key) && f.Variable(n, key) {
				out = append(out, key)
			}
		}
	}
	slices.Sort(out)
	return out
}

// changes: czy formularz cokolwiek zmienia w czasie pracy, więc okno potrzebuje własnej kopii drzewa.
func (f *Form) changes() bool {
	for _, n := range f.order {
		if len(n.vars) > 0 {
			return true
		}
		for key, v := range n.attrs {
			if v.Ref && !specsOf(n.Kind)[key].ref && !(vocabulary[n.Kind].container && inheritable()[key].ref) {
				return true
			}
		}
	}
	return false
}

// clone kopiuje drzewo formularza dla jednego okna; kontrakt jest wspólny.
func (f *Form) clone() *Form {
	var copyNode func(n *Node) *Node
	copyNode = func(n *Node) *Node {
		c := *n
		c.attrs = maps.Clone(n.attrs)
		c.Children = make([]*Node, len(n.Children))
		for i, ch := range n.Children {
			c.Children[i] = copyNode(ch)
		}
		return &c
	}
	g := &Form{Root: copyNode(f.Root), Contract: f.Contract}
	g.index()
	return g
}

// lateRef to klamra na atrybucie, który biblioteka czyta wprost z drzewa: okno wpisuje do swojej kopii
// wartość od programu przed każdym rysowaniem.
type lateRef struct {
	n           *Node
	key, method string
	as          attrSpec
}

func (rt *Runtime) findLateRefs() {
	for _, n := range rt.form.order {
		specs := specsOf(n.Kind)
		if vocabulary[n.Kind].container {
			for key, as := range inheritable() {
				if _, own := specs[key]; !own {
					specs[key] = as
				}
			}
		}
		for _, key := range slices.Sorted(maps.Keys(n.attrs)) {
			if v := n.attrs[key]; v.Ref && !specs[key].ref {
				rt.late = append(rt.late, lateRef{n, key, v.Raw, specs[key]})
			}
		}
	}
}

// settle przygotowuje okno do rysowania: wartości z klamer na atrybutach czytanych wprost i pilnowanie stanu,
// który program zmienił poza var.
func (rt *Runtime) settle() {
	for name, b := range rt.bound { // program mógł wyzerować całą strukturę (*f = Form{})
		b.ctl.rt, b.ctl.key = rt, name
	}
	for _, l := range rt.late {
		raw := attrText(rt.call(l.method), rt.locale())
		if checkValue(l.as, raw) == nil {
			l.n.attrs[l.key] = Value{Raw: raw}
		}
	}
	if rt.state == nil {
		rt.state = map[string][3]bool{}
		for _, n := range rt.form.order {
			if b := rt.bound[n.Key]; b != nil {
				rt.state[n.Key] = [3]bool{b.ctl.Visible, b.ctl.Enabled, b.ctl.ReadOnly}
			}
		}
		return
	}
	for _, n := range rt.form.order {
		b := rt.bound[n.Key]
		if b == nil {
			continue
		}
		was := rt.state[n.Key]
		now := [3]bool{b.ctl.Visible, b.ctl.Enabled, b.ctl.ReadOnly}
		fields := []*bool{&b.ctl.Visible, &b.ctl.Enabled, &b.ctl.ReadOnly}
		for i, key := range [3]string{"visible", "enabled", "readonly"} {
			if now[i] == was[i] || vocabulary[n.Kind].ownsState || rt.form.Variable(n, key) {
				continue
			}
			*fields[i] = was[i]
			now[i] = was[i]
			rt.notVariable(n, key)
		}
		rt.state[n.Key] = now
	}
}

// notVariable zapisuje próbę zmiany atrybutu spoza var; zmiana się nie odbywa.
func (rt *Runtime) notVariable(n *Node, key string) {
	msg := fmt.Sprintf("%s: the program changed %s of %s, which the form does not name in var; the change was undone",
		CodeNotVariable, key, n.Key)
	if !slices.Contains(rt.warns, msg) {
		rt.warns = append(rt.warns, msg)
	}
}

// attrText zamienia wartość od programu na zapis atrybutu.
func attrText(v reflect.Value, loc locale) string {
	if !v.IsValid() {
		return ""
	}
	switch out := v.Interface().(type) {
	case string:
		return out
	case bool:
		return strconv.FormatBool(out)
	case time.Time:
		if out.IsZero() {
			return ""
		}
		return out.Format("2006-01-02")
	case Decimal:
		return out.String()
	case float64:
		return strconv.FormatFloat(out, 'f', -1, 64)
	case int:
		return strconv.Itoa(out)
	}
	return fmt.Sprint(v.Interface())
}

// checkValue sprawdza zapis wartości według rodzaju atrybutu (te same reguły co w pliku).
func checkValue(as attrSpec, raw string) error {
	bad := func(want string) error { return fmt.Errorf("%q: expected %s", raw, want) }
	switch as.kind {
	case kindBool:
		if raw != "true" && raw != "false" {
			return bad(`"true" or "false"`)
		}
	case kindInt:
		if i, err := strconv.Atoi(raw); err != nil || i < 0 {
			return bad("a non-negative whole number")
		}
	case kindNumber:
		if raw == "" {
			return nil
		}
		if _, err := strconv.ParseFloat(raw, 64); err != nil {
			return bad("a number")
		}
	case kindDate:
		if raw == "" {
			return nil
		}
		if _, err := time.Parse("2006-01-02", raw); err != nil {
			return bad("a date such as 2026-01-31")
		}
	case kindEnum:
		if !slices.Contains(as.enum, raw) {
			return bad("one of: " + strings.Join(as.enum, ", "))
		}
	case kindList:
		if why := badNames(as, raw); why != "" {
			return bad(why)
		}
	case kindName, kindEvent, kindSource:
		if !nameRe.MatchString(raw) {
			return bad("a name such as IssueDate")
		}
	}
	return nil
}

// Set changes an attribute of the control while the form is open, such as Set("deletable", false) on a grid
// or Set("caption", "Save draft") on a button. The form file must allow it: the attribute is named in var on
// the control or on a container above it (ADR 0043). An attribute whose value is a name in braces comes from
// the program's method and cannot be set; name, type and multiple never change. The value is a string, bool,
// int, float64, Decimal or time.Time and must fit the attribute as in the file. Call it from an event
// procedure; the change shows when the procedure ends. The error has a stable code (CodeNotVariable,
// CodeUnknownAttribute, CodeBadValue).
func (c *Control) Set(attr string, value any) error {
	rt, n, err := c.node()
	if err != nil {
		return err
	}
	as, ok := specsOf(n.Kind)[attr]
	if !ok && vocabulary[n.Kind].container {
		as, ok = inheritable()[attr]
	}
	switch {
	case !ok:
		return &Error{Code: CodeUnknownAttribute, Message: fmt.Sprintf("<%s> has no attribute %q", n.Kind, attr)}
	case n.attrs[attr].Ref:
		return &Error{Code: CodeNotVariable, Message: fmt.Sprintf("%s of %s comes from {%s} and cannot be set", attr, n.Key, n.attrs[attr].Raw)}
	case !rt.form.Variable(n, attr):
		return &Error{Code: CodeNotVariable, Message: fmt.Sprintf("%s of %s is fixed by the form: name it in var to change it", attr, n.Key)}
	}
	raw := attrText(reflect.ValueOf(value), rt.locale())
	if err := checkValue(as, raw); err != nil {
		return &Error{Code: CodeBadValue, Message: fmt.Sprintf("%s of %s: %v", attr, n.Key, err)}
	}
	if (as.kind == kindEvent || as.kind == kindSource) && !rt.method(raw).IsValid() {
		return &Error{Code: CodeBadReference, Message: fmt.Sprintf("%s of %s: the program has no method %s", attr, n.Key, raw)}
	}
	n.attrs[attr] = Value{Raw: raw}
	if h := vocabulary[n.Kind].setAttr; h != nil && rt.bound[n.Key] != nil {
		h(rt.bound[n.Key], attr, raw)
	}
	switch attr {
	case "visible":
		c.Visible = raw == "true"
	case "enabled":
		c.Enabled = raw == "true"
	case "readonly":
		c.ReadOnly = raw == "true"
	}
	if rt.state != nil {
		rt.state[n.Key] = [3]bool{c.Visible, c.Enabled, c.ReadOnly}
	}
	return nil
}

// Get returns the attribute of the control as it is now, in the notation of the form file, and whether the
// control has it (in the file, from the program or by default).
func (c *Control) Get(attr string) (string, bool) {
	rt, n, err := c.node()
	if err != nil {
		return "", false
	}
	switch attr {
	case "visible":
		return strconv.FormatBool(c.Visible), true
	case "enabled":
		return strconv.FormatBool(c.Enabled), true
	case "readonly":
		return strconv.FormatBool(c.ReadOnly), true
	}
	if h := vocabulary[n.Kind].getAttr; h != nil && rt.bound[n.Key] != nil {
		if v, ok := h(rt.bound[n.Key], attr); ok {
			return v, true
		}
	}
	if v, ok := n.attrs[attr]; ok {
		if v.Ref {
			return attrText(rt.call(v.Raw), rt.locale()), true
		}
		return v.Raw, true
	}
	if as, ok := specsOf(n.Kind)[attr]; ok {
		return attrDefault(attr, as), true
	}
	return "", false
}

func (c *Control) node() (*Runtime, *Node, error) {
	if c.rt == nil {
		return nil, nil, &Error{Code: CodeNotVariable, Message: "the control is not bound to an open form"}
	}
	n := c.rt.form.byKey[c.key]
	if n == nil {
		return nil, nil, &Error{Code: CodeNotVariable, Message: "the control is not in the form"}
	}
	return c.rt, n, nil
}
