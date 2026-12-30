package sform

import "strconv"

// The browser does the spell checking (ADR 0033), with the dictionary of the page's language. The form says
// whether it is on (spelling) and whether the user may switch it (spellingswitch); a field may opt out of it
// (spelling="false"), and a formatted field, a password and a search are never checked. The instance remembers
// the user's choice, and with a settings store the next openings as well. The key "" is the whole form, the key of
// a control is one field with a toolbar.

// spellingSwitch reports whether the user gets a switch.
func spellingSwitch(f *Form) bool { return f.Root.attrs["spellingswitch"].Raw == "true" }

func (rt *Runtime) spelling(key string) (on, set bool) {
	on, set = rt.spell[key]
	return on, set
}

func (staticState) spelling(string) (on, set bool) { return false, false }

// formSpelling is the state of the whole form: the user's choice or the attribute.
func formSpelling(st state, root *Node) bool {
	if on, set := st.spelling(""); set {
		return on
	}
	return root.attrs["spelling"].Raw == "true"
}

// fieldSpelling is the spellcheck attribute of a text field; empty when the field inherits the form's state.
func fieldSpelling(st state, n *Node) string {
	if format := n.attrs["format"].Raw; format != "" && format != "markdown" || n.attrs["secret"].Raw == "true" || n.attrs["spelling"].Raw == "false" {
		return "false"
	}
	if on, set := st.spelling(n.Key); set {
		return strconv.FormatBool(on)
	}
	return ""
}

// spellingEvent saves the user's choice. The page switches itself, at once; the program draws nothing.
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
