package sform

import (
	"encoding/xml"
	"reflect"
	"strconv"
	"strings"
)

// Browsing a picker list in a window (ADR 0013 point 9, opt-in browse="dialog"). The drop-down list shows at most
// 20 records; when the program found more, "Pokaż wszystkie (N)…" (show all) stands at its end, and the "…" button
// next to the arrow (or Ctrl+Enter) opens the window at once. The window is an ordinary form from RegisterDialog (like
// Ask), with a browse grid with the list's columns: the grid does the sorting, the column filters and the pages. The
// element registers them itself when the form reaches App; without App (preview, Bind alone) the field works as without
// browse.

// browsePage is the number of rows per page of the grid in the window.
const browsePage = 15

// lookupBrowser is the browse window for record R.
type lookupBrowser[R any] struct {
	Rows                  Grid[R]
	Choose, Cancel, Clear Button
	Window

	caption, choose, cancel, clear string
	clearable                      bool
}

func (b *lookupBrowser[R]) Caption() string    { return b.caption }
func (b *lookupBrowser[R]) ChooseText() string { return b.choose }
func (b *lookupBrowser[R]) CancelText() string { return b.cancel }
func (b *lookupBrowser[R]) ClearText() string  { return b.clear }
func (b *lookupBrowser[R]) Clearable() bool    { return b.clearable }
func (b *lookupBrowser[R]) Picked() bool       { return b.Rows.Current() != nil }

// Show: the window opens on the page of the selected row (a page set earlier would go back to the first one when
// the grid layout is restored).
func (b *lookupBrowser[R]) Show() {
	if b.Rows.Selected >= 0 {
		b.Rows.GoTo(b.Rows.Selected/browsePage + 1)
	}
}

// RowsOpen: a double click or Enter in a row chooses it at once.
func (b *lookupBrowser[R]) RowsOpen(row int) {
	b.Rows.Selected = row
	b.Window.CloseWith("ok")
}

func (l *Lookup[R]) registerBrowser(a *App, form *Form) error {
	return RegisterDialog[lookupBrowser[R]](a, form)
}

func (l *Lookup[R]) browser(rows reflect.Value, caption string, required bool, loc locale) any {
	found, _ := rows.Interface().([]R)
	d := &lookupBrowser[R]{Rows: Grid[R]{Rows: found, Selected: -1}, caption: caption, choose: loc.msg("browse-choose"),
		cancel: loc.msg("browse-cancel"), clear: loc.msg("browse-clear"), clearable: l.Chosen && !required}
	// The record already chosen is selected, and the grid opens on its page.
	d.Rows.Selected = chosenIndex(rows, reflect.ValueOf(&l.Row).Elem(), l.Chosen)
	return d
}

func (l *Lookup[R]) browsed(d any) (reflect.Value, bool) {
	cur := d.(*lookupBrowser[R]).Rows.Current()
	if cur == nil {
		return reflect.Value{}, false
	}
	return reflect.ValueOf(cur).Elem(), true
}

// browseName is the name of a field's browse window: separate for each field, because the columns are its own.
func browseName(form *Form, n *Node) string {
	return "SformBrowse" + form.Contract.FormName + n.attrs["name"].Raw
}

// browserSource assembles the window's file: a grid with the list's columns and two buttons. A column caption in
// braces belongs to the form's program, not to the window, so the column then gets the field name.
func browserSource(form *Form, n *Node) string {
	attr := func(s string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(s))
		return strings.ReplaceAll(b.String(), `"`, "&#34;")
	}
	var b strings.Builder
	b.WriteString(`<form name="` + browseName(form, n) + `" caption="{Caption}" width="wide" onshow="Show">` + "\n")
	b.WriteString(`  <grid name="Rows" sortable="true" filterable="true" pagesize="` + strconv.Itoa(browsePage) + `" onopen="RowsOpen">` + "\n")
	column := func(field, label string) {
		if label == "" || strings.HasPrefix(label, "{") {
			label = field
		}
		b.WriteString(`    <column field="` + attr(field) + `" caption="` + attr(label) + `"/>` + "\n")
	}
	if len(n.Children) == 0 {
		column(lookupDisplay(n), n.attrs["caption"].Raw)
	}
	for _, col := range n.Children {
		column(col.attrs["field"].Raw, col.attrs["caption"].Raw)
	}
	b.WriteString("  </grid>\n  <buttons>\n")
	b.WriteString(`    <button name="Clear" caption="{ClearText}" icon="clear" result="clear" visible="{Clearable}"/>` + "\n")
	b.WriteString(`    <button name="Cancel" caption="{CancelText}" icon="cancel" result="cancel"/>` + "\n")
	b.WriteString(`    <button name="Choose" caption="{ChooseText}" icon="confirm" result="ok" enabled="{Picked}"/>` + "\n")
	b.WriteString("  </buttons>\n</form>")
	return b.String()
}

// lookupDialogs is the element's dialogs hook: a field with browse="dialog" gets its browse window.
func lookupDialogs(a *App, form *Form, n *Node, b *binding) error {
	if n.attrs["browse"].Raw != "dialog" || b == nil {
		return nil
	}
	lb, ok := b.ext.(lookupBinding)
	if !ok {
		return nil
	}
	browse, err := Parse(strings.NewReader(browserSource(form, n)))
	if err != nil {
		return err
	}
	return lb.registerBrowser(a, browse)
}

// chosenIndex is the index of the chosen record in the list, or -1. We compare the record as a whole, because the
// program knows its type.
func chosenIndex(rows, row reflect.Value, chosen bool) int {
	if !chosen || !rows.IsValid() {
		return -1
	}
	for i := range rows.Len() {
		if reflect.DeepEqual(rows.Index(i).Interface(), row.Interface()) {
			return i
		}
	}
	return -1
}

// canBrowse tells whether the field can open a browse window: it has browse="dialog" and stands in a program window (App).
func canBrowse(s state, n *Node) bool {
	rt, ok := s.(*Runtime)
	return ok && n.attrs["browse"].Raw == "dialog" && rt.app != nil && rt.app.classes[browseName(rt.form, n)] != nil
}

// browseRecords opens the browse window with everything the program found for the text; the selected row chooses
// the record in the field.
func browseRecords(rt *Runtime, n *Node, lb lookupBinding, text string, changed func()) {
	if len(text) > 200 || !canBrowse(rt, n) {
		return
	}
	*lb.state() = lookupState{}
	caption, _ := rt.textProp(n, "caption")
	if caption == "" {
		caption = rt.locale().msg("browse-title")
	}
	d := lb.browser(findRecords(rt, n, text, lb.find), caption, rt.boolProp(n, "required", false), rt.locale())
	result := rt.showModal(browseName(rt.form, n), []any{d})
	if result == "clear" {
		// A non-mandatory field: "Wyczyść wybór" (clear the choice) works like deleting the text in the field.
		if _, was := lb.chosen(); was {
			lb.clear()
			changed()
		}
		return
	}
	if result != "ok" {
		return
	}
	if row, ok := lb.browsed(d); ok {
		lb.pick(row)
		changed()
	}
}

// moreRow appends the "Pokaż wszystkie (N)…" (show all) row at the end of the drop-down list, when the program found
// more than the list shows and the field can open a browse window.
func moreRow(r *renderer, ct control, st lookupState, columns int) {
	if ct.grid != nil || !canBrowse(r.st, ct.n) || st.total <= st.found.Len() {
		return
	}
	r.tag("tr", a("role", "option"), a("class", "sf-lookup-more"), a("id", ct.id+"-opt-all"), a("data-sf-pick", "all"))
	r.tag("td", a("colspan", strconv.Itoa(max(columns, 1))))
	r.esc(strings.Replace(r.st.loc().msg("lookup-all"), "%d", strconv.Itoa(st.total), 1))
	r.b.WriteString("</td></tr>\n")
}
